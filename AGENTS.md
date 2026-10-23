# AGENTS.md – Quick reference for OpenCode sessions

- **Backlog‑first workflow** – All new work must start with a task in `BACKLOG.md` (or via `steam-pick backlog task create …`). The task must contain acceptance criteria and a test plan.
- **Pre‑commit is mandatory** – The repository ships a pre‑commit hook that runs `golangci‑lint`, the backlog linter, and other checks. Never disable, skip, or use `--no‑verify`. Install the hook after cloning with `pre-commit install`.
- **Tests are mandatory** – Every change needs unit tests (fast, deterministic). If a change is hard to test, add a clear justification and an alternative safeguard.
- **Configuration priority** – Values are resolved in this order: CLI flag ▶ environment variable ▶ gopass path ▶ `$HOME/.steam-pick.yaml`.
- **Required Steam credentials** – The CLI needs a Steam API key. Provide it via `--api-key`, `STEAM_API_KEY`, `--gopass-path`, or the YAML config. Missing the key aborts the command.
- **Cache defaults** – In‑memory HTTP responses are cached for 24 h (games) and 30 min (auth). These TTLs are hard‑coded; adjust only by modifying `internal/cache/cache.go`.
- **Optional GPG‑encrypted cache** – When the `GPG_ENCRYPT` environment variable is set, the filesystem cache encrypts files with the `gpg` binary using the user's existing GPG agent and keyring. Ensure a running GPG agent; otherwise cache writes will fail.
- **Rate‑limit handling is built‑in** – API clients automatically retry (500 ms, 1 s, 1.5 s) and back‑off on HTTP 429. No manual throttling is required.
- **CLI entry point** – `cmd/steam-pick/main.go` wires Cobra sub‑commands (`list`, `pick`, `cache`, `sync`, `enrich`, `profile`, `recommend`, `llm`). Use `steam-pick <subcommand> --help` for detailed flags. There is no `backlog` sub‑command — it was removed (task SP‑019); backlog tasks are plain markdown files under `backlog/tasks/`, managed with the [Backlog.md](https://github.com/MrLesk/Backlog.md) tooling, not the CLI.
- **Common sub‑command quirks**
  - `list` supports `--steamid64`, `--vanity`, `--include-free-games`, and `--gopass-path`.
  - `pick` can be deterministic with `--seed`, and filtered to turn‑based games with `--turn-based-only`.
  - `enrich` defaults to a worker pool; you can control concurrency via `--workers N` or force a full refresh with `--refresh`.
  - `cache` accepts `--clear` to wipe the filesystem cache.
- **Build & test commands** – Use the Makefile:
  - `make all` → `lint → test → build` (stops on first failure).
  - `make lint` runs `golangci-lint`.
  - `make test` runs `go test -v -race -cover ./...`.
  - `make build` produces `bin/steam-pick` with version info injected from Git.
- **Running a single test** – `go test -v -run TestName ./internal/<package>` (replace `<package>` with the target).
- **CI expectations** – `.github/workflows/ci.yml` must pass (`go mod verify` → build → `go test -v -race -cover ./...` → golangci-lint) and `.github/workflows/pre-commit.yml` must pass (`pre-commit run --all-files`). There is no separate backlog linter.
- **Go module cache in constrained CI** – If the home directory is read‑only, set local caches before building:
  ```bash
  export GOMODCACHE="$PWD/.gomodcache"
  export GOCACHE="$PWD/.gocache"
  make build
  ```
- **Documentation updates** – Any code change that alters CLI behavior, config, or defaults must be reflected in `README.md` (or a relevant `.md` file).
- **Copilot behavior** – The repository includes `.github/copilot-instructions.md`; it enforces the same Backlog‑first, pre‑commit, and testing conventions for AI‑generated code.
