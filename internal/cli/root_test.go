package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
)

const fakeGopassKey = "fake-key-from-gopass"

// installFakeGopass puts a fake `gopass` executable on PATH that always
// prints fakeGopassKey, so tests don't depend on a real gopass installation.
func installFakeGopass(t *testing.T) {
	t.Helper()
	fakeBinDir := t.TempDir()
	script := "#!/bin/sh\necho " + fakeGopassKey + "\n"
	scriptPath := filepath.Join(fakeBinDir, "gopass")
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake gopass: %v", err)
	}
	t.Setenv("PATH", fakeBinDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestResolveStoredAPIKey_Gopass(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	installFakeGopass(t)

	viper.Set("api_key", "")
	viper.Set("gopass_path", "steam/api-key")
	t.Cleanup(func() {
		viper.Set("api_key", "")
		viper.Set("gopass_path", "")
	})

	key, err := resolveStoredAPIKey()
	if err != nil {
		t.Fatalf("resolveStoredAPIKey() error = %v", err)
	}
	if key != fakeGopassKey {
		t.Errorf("resolveStoredAPIKey() = %q, want %q", key, fakeGopassKey)
	}
}

func TestResolveStoredAPIKey_NoSource(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	viper.Set("api_key", "")
	viper.Set("gopass_path", "")
	t.Cleanup(func() {
		viper.Set("api_key", "")
	})

	key, err := resolveStoredAPIKey()
	if err != nil {
		t.Fatalf("resolveStoredAPIKey() error = %v", err)
	}
	if key != "" {
		t.Errorf("resolveStoredAPIKey() = %q, want empty", key)
	}
}

// TestLogin_UsesGopassPath is a regression test: `login --gopass-path`
// previously ignored gopass_path entirely and always prompted on stdin.
func TestLogin_UsesGopassPath(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	installFakeGopass(t)

	oldFactory := NewSteamClient
	t.Cleanup(func() { NewSteamClient = oldFactory })
	NewSteamClient = func(apiKey string, ttl, vanityTTL, timeout time.Duration) (SteamClient, error) {
		if apiKey != fakeGopassKey {
			t.Errorf("NewSteamClient called with apiKey = %q, want %q", apiKey, fakeGopassKey)
		}
		return &MockSteamClient{}, nil
	}

	viper.Set("api_key", "")
	viper.Set("gopass_path", "steam/api-key")
	viper.Set("steamid64", "76561198000000000")
	t.Cleanup(func() {
		viper.Set("api_key", "")
		viper.Set("gopass_path", "")
		viper.Set("steamid64", "")
	})

	if err := Login(context.Background()); err != nil {
		t.Fatalf("Login() error = %v", err)
	}
}
