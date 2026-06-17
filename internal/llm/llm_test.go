package llm_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dajoen/steam-pick/internal/llm"
)

// --- factory ---

func TestNewClient_DefaultsToOllama(t *testing.T) {
	c := llm.NewClient(llm.Config{})
	if _, ok := c.(*llm.OllamaClient); !ok {
		t.Fatalf("expected OllamaClient, got %T", c)
	}
}

func TestNewClient_OllamaBackend(t *testing.T) {
	c := llm.NewClient(llm.Config{Backend: "ollama"})
	if _, ok := c.(*llm.OllamaClient); !ok {
		t.Fatalf("expected OllamaClient, got %T", c)
	}
}

func TestNewClient_OpenAIBackend(t *testing.T) {
	c := llm.NewClient(llm.Config{Backend: "openai"})
	if _, ok := c.(*llm.OpenAIClient); !ok {
		t.Fatalf("expected OpenAIClient, got %T", c)
	}
}

// --- OllamaClient ---

func ollamaServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/api/generate", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"response": "pong"})
	})

	mux.HandleFunc("/api/embeddings", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"embedding": []float32{0.1, 0.2, 0.3},
		})
	})

	return httptest.NewServer(mux)
}

func TestOllamaClient_Check(t *testing.T) {
	srv := ollamaServer(t)
	defer srv.Close()

	c := llm.NewOllamaClient(llm.Config{BaseURL: srv.URL})
	if err := c.Check(context.Background()); err != nil {
		t.Fatalf("Check failed: %v", err)
	}
}

func TestOllamaClient_Check_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := llm.NewOllamaClient(llm.Config{BaseURL: srv.URL})
	if err := c.Check(context.Background()); err == nil {
		t.Fatal("expected error for non-200 status")
	}
}

func TestOllamaClient_Generate(t *testing.T) {
	srv := ollamaServer(t)
	defer srv.Close()

	c := llm.NewOllamaClient(llm.Config{BaseURL: srv.URL, Model: "llama3"})
	resp, err := c.Generate(context.Background(), "ping")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if resp != "pong" {
		t.Fatalf("expected 'pong', got %q", resp)
	}
}

func TestOllamaClient_Generate_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := llm.NewOllamaClient(llm.Config{BaseURL: srv.URL, Model: "llama3"})
	if _, err := c.Generate(context.Background(), "ping"); err == nil {
		t.Fatal("expected error for non-200 status")
	}
}

func TestOllamaClient_Embed(t *testing.T) {
	srv := ollamaServer(t)
	defer srv.Close()

	c := llm.NewOllamaClient(llm.Config{BaseURL: srv.URL, EmbedModel: "nomic"})
	vec, err := c.Embed(context.Background(), "hello")
	if err != nil {
		t.Fatalf("Embed failed: %v", err)
	}
	if len(vec) != 3 {
		t.Fatalf("expected 3 floats, got %d", len(vec))
	}
}

// --- OpenAIClient ---

func openaiServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": "pong"}},
			},
		})
	})

	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"embedding": []float32{0.4, 0.5}},
			},
		})
	})

	return httptest.NewServer(mux)
}

func TestOpenAIClient_Check(t *testing.T) {
	srv := openaiServer(t)
	defer srv.Close()

	c := llm.NewOpenAIClient(llm.Config{BaseURL: srv.URL})
	if err := c.Check(context.Background()); err != nil {
		t.Fatalf("Check failed: %v", err)
	}
}

func TestOpenAIClient_Check_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := llm.NewOpenAIClient(llm.Config{BaseURL: srv.URL})
	if err := c.Check(context.Background()); err == nil {
		t.Fatal("expected error for 401")
	}
}

func TestOpenAIClient_Generate(t *testing.T) {
	srv := openaiServer(t)
	defer srv.Close()

	c := llm.NewOpenAIClient(llm.Config{BaseURL: srv.URL, Model: "gpt-4o"})
	resp, err := c.Generate(context.Background(), "ping")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if resp != "pong" {
		t.Fatalf("expected 'pong', got %q", resp)
	}
}

func TestOpenAIClient_Generate_NoChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{}})
	}))
	defer srv.Close()

	c := llm.NewOpenAIClient(llm.Config{BaseURL: srv.URL, Model: "gpt-4o"})
	if _, err := c.Generate(context.Background(), "ping"); err == nil {
		t.Fatal("expected error for empty choices")
	}
}

func TestOpenAIClient_Embed(t *testing.T) {
	srv := openaiServer(t)
	defer srv.Close()

	c := llm.NewOpenAIClient(llm.Config{BaseURL: srv.URL, EmbedModel: "text-embedding-3-small"})
	vec, err := c.Embed(context.Background(), "hello")
	if err != nil {
		t.Fatalf("Embed failed: %v", err)
	}
	if len(vec) != 2 {
		t.Fatalf("expected 2 floats, got %d", len(vec))
	}
}

func TestOpenAIClient_APIKey_Header(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := llm.NewOpenAIClient(llm.Config{BaseURL: srv.URL, APIKey: "sk-test"})
	_ = c.Check(context.Background())

	if gotAuth != "Bearer sk-test" {
		t.Fatalf("expected 'Bearer sk-test', got %q", gotAuth)
	}
}
