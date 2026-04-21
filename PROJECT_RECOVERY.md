# Project Recovery Notes

## What exists right now

- Local `main` is at `a3c9399` and is `9` commits behind `origin/main`.
- Your current uncommitted work on local `main` is only:
  - `db/initialize.go`: adds `FillInitialData`
  - `main.go`: calls `db.FillInitialData`
- That local work is already superseded by the newer branches, because the remake seeds categories in `internal/db/migrations/schema.sql`.

## Branch map

- `origin/main` (`a9df2d7`)
  - This is the old starter project plus auth/session/server work merged from `origin/asofia`.
  - It is still a relatively small codebase.

- `origin/sofianna` (`63982e2`)
  - This is a separate remake lineage, not based on current `main` history.
  - It introduces the full forum structure: `cmd/server`, `internal/...`, templates, moderation, notifications, repositories, tests, Docker, OAuth, etc.
  - It also contains committed files under `web/static/uploads/`, which look like runtime upload artifacts and should probably not stay tracked.

- `origin/makisv2` (`e020104`)
  - This is based on modern `origin/main` and is effectively the best integrated version already available.
  - Compared with `sofianna`, it keeps the remake, removes the tracked upload binaries, and adds mostly UI-oriented work plus a few real backend changes.

## What changed in `makisv2` vs `sofianna`

Backend/code changes are limited and appear intentional, not random damage:

- SQLite driver swap:
  - `go-sqlite3` -> `modernc.org/sqlite`
  - Affects `go.mod`, `go.sum`, `internal/db/sqlite.go`, `internal/testutil/db.go`
  - Benefit: pure Go, no CGO requirement

- Home page pagination + stats:
  - `internal/post/handler.go`
  - `internal/post/repository.go`
  - `internal/user/repository.go`
  - Adds paginated index queries and user count for the landing page

- Template helper:
  - `internal/templates/renderer.go`
  - Adds `excerpt` helper for trimmed preview text

- Wiring:
  - `cmd/server/main.go`
  - Passes `userRepo` into the post handler to support the new index stats

Frontend changes are much larger:

- Significant CSS/template rewrite
- Keeps the remake structure
- Removes the committed upload image files from version control

## Verification

I exported snapshots of the remote tips and ran tests there:

- `origin/main`: `go test ./...` passed
- `origin/sofianna`: `go test ./...` passed
- `origin/makisv2`: `go test ./...` passed

## Recommendation

Use `origin/makisv2` as the new continuation baseline.

Why:

- It already includes the big remake from `sofianna`
- It keeps the project on the branch lineage that connects to current `origin/main`
- Its backend changes are small and understandable
- It removes tracked upload binaries
- It passes tests

I would not continue from local old `main`, and I would not use `sofianna` directly unless you specifically want to undo the `makisv2` UI/backend changes.

## Practical next step

Because `.git` is sandboxed read-only in this session, I could not create local branches for you here. I did export your current uncommitted diff to:

- `/tmp/forum-local-main-wip.patch`

Suggested sequence on your machine:

```bash
git status
git switch -c backup/local-main-wip
git add db/initialize.go main.go
git commit -m "Save local starter WIP"

git fetch origin
git switch -c continue/makisv2 origin/makisv2
```

If you do not want to commit the tiny starter WIP, stash it instead:

```bash
git stash push -m "starter-main-wip"
git switch -c continue/makisv2 origin/makisv2
```

## Recommended cleanup after switching

1. Confirm the app boots from `continue/makisv2`.
2. Decide whether the pure-Go SQLite driver is desired long-term. I think keeping it is reasonable.
3. Review the `makisv2` UI/templates with the team.
4. If any visual pieces should be kept but backend changes should be reduced, compare only these files first:
   - `internal/post/handler.go`
   - `internal/post/repository.go`
   - `internal/user/repository.go`
   - `internal/templates/renderer.go`
   - `internal/db/sqlite.go`
   - `cmd/server/main.go`

## Bottom line

The cleanest path forward is:

- preserve your tiny local `main` WIP
- stop treating old `main` as the project base
- continue from `origin/makisv2`

That gives you the remake, the UI refresh, passing tests, and the least messy future history.
