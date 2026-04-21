# Architecture

## Status

This repository is currently in a transition phase.

- The checked out local `main` branch contains an early starter implementation.
- Remote branches contain a more complete forum implementation and a later UI-focused pass.
- The recommended continuation baseline is documented in [PROJECT_RECOVERY.md](/home/uadmin/zone01/forum/PROJECT_RECOVERY.md).

## Current Local Structure

The local checkout currently contains:

- `main.go`
- `db/initialize.go`
- `data/`

This is not the full intended long-term architecture of the forum application.

## Intended Direction

The broader project direction, based on the remote branches already analyzed, is:

- a Go forum application
- SQLite via `github.com/mattn/go-sqlite3`
- modular internal packages for auth, posts, comments, reactions, moderation, notifications, and persistence
- template-based web UI
- clearer separation between entrypoint, domain logic, and database initialization

## Documentation Strategy

Use the following docs together:

- `README.md` for setup and local development
- `PROJECT_RECOVERY.md` for branch and recovery context
- `docs/adr/` for durable architectural decisions
- `docs/trd/` for feature-level planning and scope control

## Open Architectural Questions

- Which remote branch becomes the long-term primary integration branch
- Which parts of the UI rewrite should be preserved
- How database initialization and migrations should be standardized once the newer branch is adopted
