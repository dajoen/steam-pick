package cli

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAuthCacheTTL_Default(t *testing.T) {
	c := appConfig{}
	if got := c.authCacheTTL(); got != 30*time.Minute {
		t.Fatalf("expected 30m default, got %v", got)
	}
}

func TestAuthCacheTTL_Valid(t *testing.T) {
	c := appConfig{AuthCacheTTL: "1h"}
	if got := c.authCacheTTL(); got != time.Hour {
		t.Fatalf("expected 1h, got %v", got)
	}
}

func TestAuthCacheTTL_Invalid(t *testing.T) {
	c := appConfig{AuthCacheTTL: "notaduration"}
	if got := c.authCacheTTL(); got != 30*time.Minute {
		t.Fatalf("expected 30m fallback for invalid duration, got %v", got)
	}
}

func TestLLMBackend_Default(t *testing.T) {
	c := appConfig{}
	if got := c.llmBackend(); got != "ollama" {
		t.Fatalf("expected 'ollama' default, got %q", got)
	}
}

func TestLLMBackend_Set(t *testing.T) {
	c := appConfig{LLMBackend: "openai"}
	if got := c.llmBackend(); got != "openai" {
		t.Fatalf("expected 'openai', got %q", got)
	}
}

func TestLoadConfig_File(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".steam-pick.yaml")
	if err := os.WriteFile(path, []byte("api_key: test-key\nvanity: testuser\n"), 0600); err != nil {
		t.Fatal(err)
	}

	// Reset global state
	cfg = appConfig{}
	loadedConfigPath = ""

	loadConfig(path)

	if cfg.APIKey != "test-key" {
		t.Errorf("expected api_key 'test-key', got %q", cfg.APIKey)
	}
	if cfg.Vanity != "testuser" {
		t.Errorf("expected vanity 'testuser', got %q", cfg.Vanity)
	}
}

func TestLoadConfig_EnvOverridesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".steam-pick.yaml")
	if err := os.WriteFile(path, []byte("api_key: file-key\n"), 0600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("STEAM_API_KEY", "env-key")

	cfg = appConfig{}
	loadedConfigPath = ""

	loadConfig(path)

	if cfg.APIKey != "env-key" {
		t.Errorf("expected env-key to override file-key, got %q", cfg.APIKey)
	}
}

func TestLoadConfig_MissingFile(t *testing.T) {
	cfg = appConfig{}
	loadedConfigPath = ""

	// Should not panic on missing file
	loadConfig("/nonexistent/path/.steam-pick.yaml")

	if cfg.APIKey != "" {
		t.Errorf("expected empty config for missing file, got %q", cfg.APIKey)
	}
}

func TestWriteConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg = appConfig{APIKey: "written-key", LLMModel: "llama3"}
	loadedConfigPath = path

	if err := writeConfig(path); err != nil {
		t.Fatalf("writeConfig failed: %v", err)
	}

	// Reload and verify
	cfg = appConfig{}
	loadedConfigPath = ""
	loadConfig(path)

	if cfg.APIKey != "written-key" {
		t.Errorf("expected 'written-key', got %q", cfg.APIKey)
	}
	if cfg.LLMModel != "llama3" {
		t.Errorf("expected 'llama3', got %q", cfg.LLMModel)
	}
}
