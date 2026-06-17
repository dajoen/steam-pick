package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/dajoen/steam-pick/internal/cache"
	"github.com/spf13/cobra"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "steam-pick",
	Short: "Recommend an unplayed Steam game from your library",
	Long: `steam-pick is a CLI tool that helps you find games in your Steam library
that you haven't played yet (0 minutes playtime).`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.steam-pick.yaml)")
	rootCmd.PersistentFlags().String("api-key", "", "Steam Web API Key")
	rootCmd.PersistentFlags().String("gopass-path", "", "Gopass path to Steam API Key (e.g. steam/api-key)")
	rootCmd.PersistentFlags().Duration("auth-cache-ttl", 30*time.Minute, "Cache TTL for Vanity URL and API Key")
	rootCmd.PersistentFlags().String("gpg-key", "", "GPG Key ID for cache encryption")
	rootCmd.PersistentFlags().String("steamid", "", "SteamID64 (numeric) – alias for --steamid64")
	rootCmd.PersistentFlags().String("vanity", "", "Steam Vanity URL name")
	rootCmd.PersistentFlags().String("llm-backend", "", "LLM backend: 'ollama' or 'openai'")
	rootCmd.PersistentFlags().String("llm-base-url", "", "LLM base URL (default: per-backend)")
	rootCmd.PersistentFlags().String("llm-api-key", "", "LLM API key (required for openai backend)")
	rootCmd.PersistentFlags().String("llm-model", "", "LLM model name for generation")
	rootCmd.PersistentFlags().String("llm-embed-model", "", "LLM model name for embeddings")
}

func initConfig() {
	loadConfig(cfgFile)
	applyFlags()
}

func getAPIKey() (string, error) {
	if cfg.APIKey != "" {
		c, _ := cache.New[string]("steam-pick")
		if c != nil {
			_ = c.Set("gopass_key", cfg.APIKey)
		}
		return cfg.APIKey, nil
	}

	// Try cache
	ttl := cfg.authCacheTTL()
	c, err := cache.New[string]("steam-pick")
	if err == nil {
		if cfg.GPGKey != "" {
			c.WithEncryption(cfg.GPGKey)
		}
		if cached, found, _ := c.Get("gopass_key", ttl); found {
			return *cached, nil
		}
	}

	if cfg.GopassPath != "" {
		if _, err := exec.LookPath("gopass"); err != nil {
			return "", fmt.Errorf("gopass not found in PATH")
		}
		cmd := exec.Command("gopass", "show", "-o", cfg.GopassPath)
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("failed to get key from gopass: %w", err)
		}
		key := strings.TrimSpace(string(out))
		if c != nil {
			_ = c.Set("gopass_key", key)
		}
		return key, nil
	}

	if isInteractive() {
		fmt.Println("No API Key found. Starting login...")
		if err := Login(context.Background()); err != nil {
			return "", err
		}
		return cfg.APIKey, nil
	}

	return "", fmt.Errorf("api key not found (use --api-key, STEAM_API_KEY, --gopass-path, or run 'steam-pick login')")
}

func isInteractive() bool {
	fileInfo, _ := os.Stdin.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
