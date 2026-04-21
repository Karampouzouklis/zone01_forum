# Integration Branch Audit

Branch audited: `integration/forum-baseline`

Audit date: 2026-04-21

Reference checklist:

- [01edu-forum-audit-checklist.md](/home/uadmin/zone01/forum/docs/delivery/01edu-forum-audit-checklist.md)

## Overall Assessment

`integration/forum-baseline` is now the strongest branch candidate for eventual merge into `main`.

The branch:

- includes the major forum feature set
- uses the required `github.com/mattn/go-sqlite3` driver
- passes `go test ./...`
- includes the project docs, ADRs, and 01 Edu scope references

It is not yet fully audit-certified from code inspection alone, because some items require manual runtime verification with a browser, OAuth credentials, TLS certificates, and Docker available on the host.

## Verified From Code Or Tests

### Base forum

- registration asks for email and password
- duplicate email and username are handled
- invalid credentials are rejected
- passwords are hashed with bcrypt
- sessions exist and are stored in SQLite
- one active session per user is enforced by deleting older sessions on login
- guests are blocked from creating posts, comments, and reactions by authenticated routes
- posts and comments support empty-content validation
- posts support one or more categories
- post and comment reactions are toggle-safe
- category and user-based filters exist
- activity page exists
- HTTP method handling is explicit on key routes
- error rendering exists for 400/403/404/500-style flows
- SQLite schema, inserts, and selects are present

### Add-on features

- Google and GitHub OAuth flows are implemented
- image upload supports JPEG, PNG, and GIF
- image size limit is 20 MB
- moderator/admin roles and workflows exist
- notification and activity features exist
- post and comment edit/delete features exist
- HTTPS server, TLS config, timeouts, and rate limiting exist
- certificate file configuration exists through environment variables
- session token uses UUIDs

### Tooling and dependency policy

- branch now uses `github.com/mattn/go-sqlite3`
- disallowed `godotenv` dependency was removed
- Dockerfile was updated to build with CGO enabled for SQLite

## Manual Verification Still Needed

These should be tested interactively before merging to `main`:

### Base forum

- registration/login UX messages behave well in the browser
- cross-browser single-session behavior matches audit expectations
- posts/comments are visible correctly to guests and logged-in users
- category, created-post, and liked-post filters behave correctly end-to-end
- HTTP error pages appear properly in real navigation flows

### OAuth

- Google login works with real credentials
- GitHub login works with real credentials
- OAuth-created users retain normal forum permissions

### Image upload

- uploaded images stay visible after navigation and restart
- oversized files show the expected user-facing message

### Moderation

- moderator request flow works end-to-end
- admin receives and resolves requests/reports correctly
- moderator/admin deletion/report actions behave correctly in UI

### Security

- HTTPS redirect and certificate loading work on the target host
- cookie behavior is correct in browser developer tools
- rate limiting is observable in practice

### Docker

- `docker build` succeeds on a host that actually has Docker installed
- container boot works with mounted certs and env file
- SQLite + CGO build path works in the container environment

## Risks And Notes

### Medium risk

- Docker was not runnable in this environment because `docker` is unavailable in the current WSL distro, so container verification is still pending.
- OAuth and HTTPS need host-level runtime verification, not just code review.

### Low risk

- The branch contains untracked local entries like `data/` and `.codex`, but they are not part of the committed integration work.

## Changes Made During Audit Prep

The following blockers were fixed during this audit pass:

- restored `github.com/mattn/go-sqlite3`
- removed `github.com/joho/godotenv`
- updated Dockerfile to build with CGO enabled

## Merge Readiness

Current recommendation:

- do not merge directly to `main` yet
- first complete a short manual verification pass for OAuth, HTTPS, Docker, and core browser flows

If those checks pass, `integration/forum-baseline` is a reasonable candidate to become the new mainline project branch.
