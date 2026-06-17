package cli

import (
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type appConfig struct {
	APIKey        string `yaml:"api_key,omitempty"`
	GopassPath    string `yaml:"gopass_path,omitempty"`
	SteamID       string `yaml:"steamid,omitempty"`
	Vanity        string `yaml:"vanity,omitempty"`
	AuthCacheTTL  string `yaml:"auth_cache_ttl,omitempty"`
	GPGKey        string `yaml:"gpg_key,omitempty"`
	LLMBackend    string `yaml:"llm_backend,omitempty"`
	LLMBaseURL    string `yaml:"llm_base_url,omitempty"`
	LLMAPIKey     string `yaml:"llm_api_key,omitempty"`
	LLMModel      string `yaml:"llm_model,omitempty"`
	LLMEmbedModel string `yaml:"llm_embed_model,omitempty"`
}

func (c *appConfig) authCacheTTL() time.Duration {
	if c.AuthCacheTTL != "" {
		if d, err := time.ParseDuration(c.AuthCacheTTL); err == nil && d > 0 {
			return d
		}
	}
	return 30 * time.Minute
}

func (c *appConfig) llmBackend() string {
	if c.LLMBackend == "" {
		return "ollama"
	}
	return c.LLMBackend
}

var cfg appConfig
var loadedConfigPath string

func configFilePath() (string, error) {
	if loadedConfigPath != "" {
		return loadedConfigPath, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".steam-pick.yaml"), nil
}

func writeConfig(path string) error {
	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func loadConfig(cfgFile string) {
	// Determine config file path
	var path string
	if cfgFile != "" {
		path = cfgFile
	} else {
		home, err := os.UserHomeDir()
		if err == nil {
			path = filepath.Join(home, ".steam-pick.yaml")
		}
	}

	// 1. Load file (best-effort)
	if path != "" {
		if data, err := os.ReadFile(path); err == nil {
			_ = yaml.Unmarshal(data, &cfg)
			loadedConfigPath = path
		}
	}

	// 2. Env vars override file
	envOverrides := map[string]*string{
		"STEAM_API_KEY":         &cfg.APIKey,
		"STEAM_GOPASS_PATH":     &cfg.GopassPath,
		"STEAM_STEAMID":         &cfg.SteamID,
		"STEAM_VANITY":          &cfg.Vanity,
		"STEAM_AUTH_CACHE_TTL":  &cfg.AuthCacheTTL,
		"STEAM_GPG_KEY":         &cfg.GPGKey,
		"STEAM_LLM_BACKEND":     &cfg.LLMBackend,
		"STEAM_LLM_BASE_URL":    &cfg.LLMBaseURL,
		"STEAM_LLM_API_KEY":     &cfg.LLMAPIKey,
		"STEAM_LLM_MODEL":       &cfg.LLMModel,
		"STEAM_LLM_EMBED_MODEL": &cfg.LLMEmbedModel,
	}
	for env, field := range envOverrides {
		if v := os.Getenv(env); v != "" {
			*field = v
		}
	}

	// 3. Persistent flags override env (applied in initConfig after flag parsing)
}

func applyFlags() {
	pf := rootCmd.PersistentFlags()

	stringFlags := map[string]*string{
		"api-key":        &cfg.APIKey,
		"gopass-path":    &cfg.GopassPath,
		"steamid":        &cfg.SteamID,
		"vanity":         &cfg.Vanity,
		"gpg-key":        &cfg.GPGKey,
		"llm-backend":    &cfg.LLMBackend,
		"llm-base-url":   &cfg.LLMBaseURL,
		"llm-api-key":    &cfg.LLMAPIKey,
		"llm-model":      &cfg.LLMModel,
		"llm-embed-model": &cfg.LLMEmbedModel,
	}
	for flag, field := range stringFlags {
		if pf.Changed(flag) {
			if v, err := pf.GetString(flag); err == nil {
				*field = v
			}
		}
	}
	if pf.Changed("auth-cache-ttl") {
		if d, err := pf.GetDuration("auth-cache-ttl"); err == nil {
			cfg.AuthCacheTTL = d.String()
		}
	}
}
