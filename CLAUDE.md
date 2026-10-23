# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`steam-pick` is a CLI tool that recommends unplayed Steam games from your library. It integrates with the Steam Web API, SQLite persistence, optional LLM recommendations (Ollama), and GPG-encrypted filesystem caching.

## Dev Environment

A devcontainer is configured in `.devcontainer/devcontainer.json` (Go 1.24, golangci-lint, pre-commit, Claude Code). Open the repo in the container via VS Code's "Reopen in Container" or:

```bash
npx @devcontainers/cli up --workspace-folder .
```

The `postCreateCommand` runs automatically: downloads Go modules, installs golangci-lint, installs pre-commit and registers the hooks. No manual setup needed.

## Commands

Run these inside the devcontainer:

```bash
make all          # lint + test + build (full validation)
make build        # build to bin/steam-pick with version ldflags
make test         # go test -v -race -cover ./...
make lint         # golangci-lint run
make clean        # remove bin/ and dist/
make release-dry  # goreleaser snapshot (dry run)
```

Run a single test:
```bash
go test -v -run TestFunctionName ./internal/packagename/
```

## Architecture

```
cmd/steam-pick/main.go      → calls cli.Execute()
internal/
  cli/          → 9 cobra subcommands (pick, list, sync, enrich, profile,
                  recommend, cache, backlog, llm); root.go resolves config
  steamapi/     → Steam Web API client; caches game list + vanity URL lookups
  storeapi/     → Steam Store API; used for turn-based game tag detection
  pcgw/         → PC Gaming Wiki API client
  db/           → SQLite (owned_games, app_details, taste_profile tables)
  cache/        → generic filesystem cache with TTL + optional GPG encryption
  logic/        → FilterUnplayed(), PickGame(seed) — core selection algorithms
  llm/          → Ollama interface for game explanations/recommendations
  model/        → shared data structs (Game, SteamResponse, AppDetails, etc.)
  backlog/      → Backlog.md task management integration
  version/      → version/commit/date strings injected at build time
```

### Config Resolution (4 priority levels)
CLI flags > env vars (`STEAM_*`) > gopass > `~/.steam-pick.yaml`

### Caching
Two-level: in-memory HTTP response cache in `steamapi`, plus generic filesystem cache in `cache/` (default TTL: 24h for games, 30min for auth). Cache files are optionally GPG-encrypted.

### Database
SQLite at `$XDG_CACHE_HOME/steam-pick/steampick.db`. Tests use `:memory:` DSN. Schema uses UPSERT for idempotent syncs.

### API Resilience
All API clients include exponential backoff retry (up to 2 retries: 500ms, 1s, 1.5s) and handle 429 rate-limit responses.

### Enrichment Concurrency
`enrich` command uses worker pools with `golang.org/x/time/rate` rate limiting when calling the Steam Store API at scale.

## Key Design Patterns

- `SteamClient` and `StoreClient` are interfaces; tests use mock implementations via `httptest.NewServer`
- Factory functions (`NewSteamClient`, `NewStoreClient`) accept functional options for testability
- All API calls accept a `context.Context` for cancellation

## CI

`.github/workflows/ci.yml` runs on push/PR to `main`: `go mod verify` → build → test (race) → golangci-lint.
`.github/workflows/release.yml` triggers goreleaser on `v*` tags, producing tar.gz/zip archives for linux/darwin/windows × amd64/arm64.

## Workflow

### Backlog-first
Before any new work, create or update a task in `BACKLOG.md` (using [Backlog.md](https://github.com/MrLesk/Backlog.md)). Each task needs acceptance criteria and a test plan. Task files live in `backlog/tasks/` with IDs in the `SP-XXX` format.

### Pre-commit Hooks
Install with `make hooks`. The hook runs golangci-lint, backlog-lint, and basic file checks before each commit. Never use `--no-verify` — fix the underlying issue if hooks fail.

## Agent skills

### Issue tracker

Backlog.md, local markdown — tasks are `backlog/tasks/task-SP-<NNN> - <Title>.md`, indexed in `BACKLOG.md`. See `docs/agents/issue-tracker.md`.
