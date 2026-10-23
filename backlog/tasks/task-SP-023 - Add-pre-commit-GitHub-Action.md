---
id: SP-023
title: Add pre-commit GitHub Action
status: Done
assignee: []
created_date: '2025-12-25 18:57'
updated_date: '2026-10-23 00:00'
labels: []
dependencies: []
---

# Description

Add a GitHub Actions workflow that runs the `pre-commit` framework on push/PR to `main`.

## Acceptance Criteria
- [x] `.github/workflows/pre-commit.yml` exists and runs `pre-commit/action` with `--all-files`.
- [x] Workflow triggers on push and pull_request to `main`.

## Test Plan
- Verify the workflow runs successfully on a PR.
