package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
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
	apiKey := cfg.APIKey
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
	steamID := cfg.SteamID
	vanity := cfg.Vanity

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

	_, err = client.GetOwnedGames(ctx, resolvedID, false)
	if err != nil {
		return fmt.Errorf("failed to verify credentials (could not fetch games): %w", err)
	}

	// 4. Save to in-memory config and persist
	cfg.APIKey = apiKey
	cfg.SteamID = resolvedID
	if vanity != "" {
		cfg.Vanity = vanity
	}

	path, err := configFilePath()
	if err != nil {
		return err
	}

	if err := writeConfig(path); err != nil {
		return fmt.Errorf("failed to write config to %s: %w", path, err)
	}

	fmt.Printf("Login successful! Configuration saved to %s\n", path)
	return nil
}
