# AGENTS.md

This file gives AI coding agents and human contributors a shared operating context for this repository.

## Current State

- The local checkout on `main` is an early starter version of the forum.
- Newer remote branches contain a larger remake and UI work.
- See [PROJECT_RECOVERY.md](/home/uadmin/zone01/forum/PROJECT_RECOVERY.md) before making branch strategy decisions.

## Hard Requirements

- SQLite must use `github.com/mattn/go-sqlite3`.
- Do not replace it with a pure-Go driver unless an ADR is approved.
- Prefer small, reviewable changes over broad rewrites.
- Preserve user changes already present in the worktree.

## Working Agreement For AI-Assisted Changes

- Read the relevant files before editing.
- State assumptions clearly in commit messages or PR notes.
- Update docs when behavior, architecture, workflow, or branch strategy changes.
- If a change is structural, add or update an ADR in `docs/adr/`.
- If a feature is substantial, start from `docs/trd/TEMPLATE.md`.
- Keep generated content concise and specific to this codebase.

## Recommended First Reads

- `README.md`
- `PROJECT_RECOVERY.md`
- `ARCHITECTURE.md`
- `CONTRIBUTING.md`
- `docs/delivery/01edu-forum-scope.md`
- `docs/delivery/01edu-forum-audit-checklist.md`

## Documentation Rules

- ADRs record durable decisions.
- TRDs capture feature intent, scope, constraints, rollout, and acceptance.
- `ARCHITECTURE.md` should stay high-level and current.
- Avoid leaving decisions only in chat history.
