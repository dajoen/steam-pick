# Multi-backend LLM client interface

The LLM layer uses a generic `Client` interface (`Check`, `Generate`, `Embed`) with per-backend implementations (`OllamaClient`, `OpenAIClient`) and a `NewClient(cfg)` factory that dispatches on `cfg.Backend`. This replaces a single `OllamaClient` that was being used for all LLM calls.

The Ollama wire format (`POST /api/generate`, `POST /api/embeddings`) is incompatible with the OpenAI wire format (`POST /v1/chat/completions`, `POST /v1/embeddings`), so a single HTTP client cannot serve both without branching. A separate implementation per backend keeps each one simple and independently testable via `httptest.NewServer`.

## Considered Options

- **Single client with a mode flag** — requires branching inside every method; harder to test; grows worse with each new backend.
- **Per-backend implementations behind a shared interface** — chosen: each client is self-contained, the factory is the only branching point, and new backends are additive.

## Consequences

LLM configuration is now expressed as three orthogonal fields: `llm_backend` (which wire format), `llm_base_url` (optional override), `llm_api_key` (for OpenAI). Per-backend URL defaults live in `NewClient`: Ollama → `http://localhost:11434`, OpenAI → `https://api.openai.com`.
