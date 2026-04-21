# ADR 0001: Keep github.com/mattn/go-sqlite3

- Status: Accepted
- Date: 2026-04-21
- Deciders: Project team

## Context

During branch recovery and integration planning, one candidate branch switched SQLite drivers from `github.com/mattn/go-sqlite3` to a pure-Go alternative.

The project requirement is to use `github.com/mattn/go-sqlite3`, even though it requires CGO and a native toolchain in the development environment.

## Decision

The project will standardize on `github.com/mattn/go-sqlite3`.

We will not adopt a pure-Go SQLite driver unless this decision is revisited in a future ADR.

## Consequences

- Development environments must provide a C toolchain.
- Setup documentation must keep the CGO requirement explicit.
- Branches that changed SQLite drivers should be normalized back to `github.com/mattn/go-sqlite3` before becoming the long-term baseline.

## Alternatives Considered

- Pure-Go SQLite driver: rejected because it conflicts with the current project requirement.

## Follow-up

- Keep `README.md` explicit about CGO and SQLite headers.
- Treat driver swaps as architectural changes that require review.
