---
id: SP-017
title: Improve test coverage
status: In Progress
assignee: []
created_date: '2025-12-24 17:30'
updated_date: '2026-10-23 00:00'
labels: []
dependencies: []
---

# Description

Improve test coverage across the codebase, targeting at least 60% overall coverage.
Focus areas:
- `internal/db`: Currently 0%.
- `internal/cli`: Currently 18%.
- `internal/steamapi`: Improve existing tests.

## Acceptance Criteria
- [ ] `internal/db` test coverage is at least 60%.
- [ ] `internal/cli` test coverage is at least 60%.
- [ ] `internal/steamapi` test coverage is at least 70%.
- [ ] Overall coverage reported by `go test -cover ./...` is at least 60%.

## Test Plan
- Run `go test -v -race -cover ./...` and confirm each focus package meets its target above.
- New tests follow existing patterns: `httptest.NewServer` mocks for API clients, `:memory:` SQLite DSN for `internal/db`.
- Confirm `.github/workflows/ci.yml`'s `go test -v -race -cover ./...` step stays green.
