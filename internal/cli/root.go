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
	"github.com/spf13/viper"
)

var (
	cfgFile    string
	apiKey     string
	gopassPath string
)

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
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "Steam Web API Key")
	rootCmd.PersistentFlags().StringVar(&gopassPath, "gopass-path", "", "Gopass path to Steam API Key (e.g. steam/api-key)")
	rootCmd.PersistentFlags().Duration("auth-cache-ttl", 30*time.Minute, "Cache TTL for Vanity URL and API Key")
	rootCmd.PersistentFlags().String("gpg-key", "", "GPG Key ID for cache encryption")

	_ = viper.BindPFlag("api_key", rootCmd.PersistentFlags().Lookup("api-key"))
	_ = viper.BindPFlag("gopass_path", rootCmd.PersistentFlags().Lookup("gopass-path"))
	_ = viper.BindPFlag("auth_cache_ttl", rootCmd.PersistentFlags().Lookup("auth-cache-ttl"))
	_ = viper.BindPFlag("gpg_key", rootCmd.PersistentFlags().Lookup("gpg-key"))
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".steam-pick")
	}

	viper.SetEnvPrefix("STEAM")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		// Config file found and read
		_ = err
	}
}

// resolveStoredAPIKey looks up the API key from the --api-key flag/env var,
// the auth cache, or gopass (in that order), without falling back to the
// interactive login flow. Returns "" with a nil error if none of those
// sources have a key.
func resolveStoredAPIKey() (string, error) {
	key := viper.GetString("api_key")
	if key != "" {
		return key, nil
	}

	// Try cache first
	ttl := viper.GetDuration("auth_cache_ttl")
	gpgKey := viper.GetString("gpg_key")
	c, err := cache.New[string]("steam-pick")
	if err == nil {
		if gpgKey != "" {
			c.WithEncryption(gpgKey)
		}
		if cached, found, _ := c.Get("gopass_key", ttl); found {
			return *cached, nil
		}
	}

	path := viper.GetString("gopass_path")
	if path == "" {
		return "", nil
	}

	// Check if gopass is installed
	if _, err := exec.LookPath("gopass"); err != nil {
		return "", fmt.Errorf("gopass not found in PATH")
	}

	cmd := exec.Command("gopass", "show", "-o", path)
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get key from gopass: %w", err)
	}
	key = strings.TrimSpace(string(out))

	// Save to cache
	if c != nil {
		_ = c.Set("gopass_key", key)
	}

	return key, nil
}

func getAPIKey() (string, error) {
	key, err := resolveStoredAPIKey()
	if err != nil {
		return "", err
	}
	if key != "" {
		return key, nil
	}

	// If interactive, try login
	if isInteractive() {
		fmt.Println("No API Key found. Starting login...")
		if err := Login(context.Background()); err != nil {
			return "", err
		}
		return viper.GetString("api_key"), nil
	}

	return "", fmt.Errorf("api key not found (use --api-key, STEAM_API_KEY, --gopass-path, or run 'steam-pick login')")
}

func isInteractive() bool {
	fileInfo, _ := os.Stdin.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
