package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with Steam and save credentials",
	Run:   runLogin,
}

func init() {
	rootCmd.AddCommand(loginCmd)
}

func runLogin(cmd *cobra.Command, args []string) {
	if err := Login(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "Login failed: %v\n", err)
		os.Exit(1)
	}
}

// Login performs the interactive login flow.
func Login(ctx context.Context) error {
	reader := bufio.NewReader(os.Stdin)

	// 1. API Key
	apiKey, err := resolveStoredAPIKey()
	if err != nil {
		return err
	}
	if apiKey == "" {
		fmt.Print("Enter Steam Web API Key: ")
		input, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("failed to read input: %w", err)
		}
		apiKey = strings.TrimSpace(input)
	}

	if apiKey == "" {
		return fmt.Errorf("API Key is required")
	}

	// 2. User ID
	steamID := viper.GetString("steamid64")
	vanity := viper.GetString("vanity")

	if steamID == "" && vanity == "" {
		fmt.Print("Enter SteamID64 or Vanity URL name: ")
		input, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("failed to read input: %w", err)
		}
		input = strings.TrimSpace(input)

		if _, err := strconv.ParseUint(input, 10, 64); err == nil && len(input) == 17 {
			steamID = input
		} else {
			vanity = input
		}
	}

	// 3. Validate
	fmt.Println("Validating credentials...")
	client, err := NewSteamClient(apiKey, time.Minute, time.Minute, 10*time.Second)
	if err != nil {
		return err
	}

	resolvedID := steamID
	if vanity != "" {
		id, err := client.ResolveVanityURL(ctx, vanity)
		if err != nil {
			return fmt.Errorf("failed to resolve vanity URL: %w", err)
		}
		resolvedID = id
	}

	// Verify by fetching games (lightweight check)
	_, err = client.GetOwnedGames(ctx, resolvedID, false)
	if err != nil {
		return fmt.Errorf("failed to verify credentials (could not fetch games): %w", err)
	}

	// 4. Save
	viper.Set("api_key", apiKey)
	viper.Set("steamid64", resolvedID)
	if vanity != "" {
		viper.Set("vanity", vanity)
	}

	configFile, err := configFilePath()
	if err != nil {
		return err
	}

	if err := viper.WriteConfigAs(configFile); err != nil {
		return fmt.Errorf("failed to write config to %s: %w", configFile, err)
	}

	fmt.Printf("Login successful! Configuration saved to %s\n", configFile)
	return nil
}

func configFilePath() (string, error) {
	if f := viper.ConfigFileUsed(); f != "" {
		return f, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".steam-pick.yaml"), nil
}
