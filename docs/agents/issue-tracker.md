# Issue tracker: Backlog.md (local markdown)

Work for this repo is tracked with [Backlog.md](https://github.com/MrLesk/Backlog.md), not GitHub/GitLab Issues. Config lives in `backlog/config.yml` (statuses: `To Do`, `In Progress`, `Done`).

## Conventions

- One task per file: `backlog/tasks/task-SP-<NNN> - <Title-With-Dashes>.md`. Completed tasks are sometimes archived to `backlog/completed/` instead, but new tasks always start in `backlog/tasks/`.
- The ID is the next integer after the highest existing `SP-<NNN>` across both `backlog/tasks/` and `backlog/completed/` (zero-padded to 3 digits, e.g. `SP-025`). Never reuse or guess an ID — scan both directories first.
- YAML frontmatter:
  ```yaml
  ---
  id: SP-025
  title: <Title>
  status: To Do
  assignee: []
  created_date: 'YYYY-MM-DD HH:MM'
  updated_date: 'YYYY-MM-DD HH:MM'
  labels: []
  dependencies: []
  ---
  ```
- Body sections, in order: `## Description`, `## Acceptance Criteria` (checklist), `## Test Plan`. These two sections are mandatory per `CLAUDE.md`'s backlog-first rule — a task without them is incomplete.
- `BACKLOG.md` is the index: every task gets a `- [ ] SP-<NNN> <Title>` line under `## Now`, `## Next`, or `## Later` (whichever matches current priority). On completion, flip the checkbox to `[x]`, move the line under `## Done`, and set `status: Done` + `updated_date` in the task's frontmatter.

## When a skill says "publish to the issue tracker"

1. Compute the next `SP-<NNN>` ID (see above).
2. Write `backlog/tasks/task-SP-<NNN> - <Title>.md` with the frontmatter and sections above.
3. Add the task to `BACKLOG.md` under the right section.

One task per file, same as the local-markdown default — never combine multiple tasks into one file.

## When a skill says "fetch the relevant ticket"

Read the file at `backlog/tasks/task-SP-<NNN> - *.md` (check `backlog/completed/` too if not found). The user will normally pass the SP number or path directly.

## Blocking relationships

Use the frontmatter `dependencies:` field (a list of `SP-<NNN>` IDs) instead of a separate "Blocked by" line. A task is unblocked once every ID in `dependencies` has `status: Done`.

## Wayfinding operations

Used by `/wayfinder`.

- **Map**: `BACKLOG.md` (the Now / Next / Later / Done sections).
- **Child ticket**: `backlog/tasks/task-SP-<NNN> - <Title>.md`. `status: To Do` = open, `status: In Progress` = claimed, `status: Done` = resolved.
- **Blocking**: the `dependencies:` frontmatter field. A ticket is unblocked when every ID it lists has `status: Done`.
- **Frontier**: scan `backlog/tasks/` for files with `status: To Do` and all `dependencies` resolved; lowest SP number wins.
- **Claim**: set `status: In Progress` and `updated_date`, save before any work.
- **Resolve**: check off remaining Acceptance Criteria boxes, set `status: Done` and `updated_date`, then update `BACKLOG.md` per the "publish" rule above.
