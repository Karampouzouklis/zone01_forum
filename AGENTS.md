# AGENTS.md

Operating context for AI coding agents and human contributors.

## Project State

Feature-complete Go forum. The codebase in `main` is authoritative. No pending branch recoveries or integrations.

## Hard Constraints

- SQLite must use `github.com/mattn/go-sqlite3`. CGO is required. Do not swap drivers. See [docs/adr/0001-keep-mattn-sqlite3.md](docs/adr/0001-keep-mattn-sqlite3.md).
- No frontend frameworks (React, Vue, Angular).
- No `godotenv` or equivalent auto-loading packages.
- `go test ./...` must pass after every change.

## Codebase Map

```
cmd/server/main.go       — server setup, TLS, bootstrap, wiring
cmd/server/routes.go     — all route registrations in one place
internal/auth/           — session service, OAuth2, middleware, cookie helpers
internal/post/           — post handler (index, create, edit, delete, activity, image upload)
internal/comment/        — comment handler and repository
internal/reaction/       — like/dislike handler, SSE-aware
internal/notification/   — SSE hub (GlobalHub), repository, handler
internal/moderation/     — roles, moderator requests, reports, admin actions
internal/category/       — category model and repository
internal/user/           — user model, repository, OAuth user creation
internal/bootstrap/      — initial data seeding (categories + admin)
internal/db/             — SQLite init, schema at internal/db/migrations/schema.sql
internal/middleware/     — token bucket rate limiter
internal/templates/      — template renderer, fmtTime/fmtDate/excerpt helpers
internal/testutil/       — shared in-memory SQLite for tests
web/templates/           — HTML templates (Go html/template, base.html wraps all pages)
web/static/js/app.js     — reactions (fetch), SSE notifications, toasts
web/static/uploads/      — runtime image uploads (gitignored contents)
```

## Notification Types

All notification types currently in use:

| Type | Recipient | Trigger |
|---|---|---|
| `like_post` | post author | someone likes their post |
| `dislike_post` | post author | someone dislikes their post |
| `comment` | post author | someone comments on their post |
| `like_comment` | comment author | someone likes their comment |
| `dislike_comment` | comment author | someone dislikes their comment |
| `mod_request` | admin | user requests moderator role |
| `mod_request_approved` | user | admin approves their request |
| `mod_request_rejected` | user | admin rejects their request |
| `mod_promoted` | user | admin promotes them directly |
| `mod_demoted` | user | admin demotes them |
| `new_report` | admin | moderator files a report |
| `report_reply` | moderator | admin replies to their report |

When adding a new notification type: create it in the handler via `notifRepo.Create`, push via `notification.GlobalHub.Push`, add a toast entry in `web/static/js/app.js`, and add display text in `web/templates/notifications.html` (and `admin.html` if the recipient is the admin).

## User Roles

`guest` → `user` → `moderator` → `admin`

Role constants are in `internal/user/model.go`. Role checks use `u.IsAdmin()` and `u.IsModerator()` methods. Templates branch on `.User.IsAdmin`, `.User.IsModerator`, and `eq .User.Role "user"`.

## Adding a Route

1. Add the handler method to the relevant `internal/<package>/handler.go`.
2. Register it in `cmd/server/routes.go`. Wrap with `authService.RequireAuth(...)` if login is required.
3. Add the corresponding template if needed.

## Database Changes

Schema lives in `internal/db/migrations/schema.sql`. The schema uses `CREATE TABLE IF NOT EXISTS` so it is safe to re-run. For additive changes (new columns, new tables) add them to the schema file. There is no migration runner — changes apply on next fresh database creation. For existing databases, apply changes manually or drop and recreate `data/forum.db`.

## Working Agreement

- Read the relevant files before editing.
- Make the smallest change that solves the problem.
- Do not remove existing code unless explicitly asked or it is directly blocking the fix.
- Update docs alongside code when behavior or architecture changes.
- Structural decisions go in `docs/adr/`. Feature planning goes in `docs/trd/`.
- State assumptions clearly in commit messages.

## Recommended Reading Order

1. `README.md` — setup and run
2. `ARCHITECTURE.md` — structure and request flow
3. `internal/db/migrations/schema.sql` — data model
4. `cmd/server/routes.go` — all routes at a glance
5. `docs/delivery/01edu-forum-scope.md` — what the project must deliver
6. `docs/delivery/01edu-forum-audit-checklist.md` — how it will be evaluated
