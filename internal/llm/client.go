package llm

import "context"

type Client interface {
	Check(ctx context.Context) error
	Generate(ctx context.Context, prompt string) (string, error)
	Embed(ctx context.Context, text string) ([]float32, error)
}

type Config struct {
	Backend    string // "ollama" (default) or "openai"
	BaseURL    string // overrides per-backend default when set
	APIKey     string // required for openai backend
	Model      string
	EmbedModel string
}

func NewClient(cfg Config) Client {
	if cfg.Backend == "openai" {
		if cfg.BaseURL == "" {
			cfg.BaseURL = "https://api.openai.com"
		}
		return NewOpenAIClient(cfg)
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:11434"
	}
	return NewOllamaClient(cfg)
}
