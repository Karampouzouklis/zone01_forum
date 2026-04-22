# Forum

A web forum written in Go with a SQLite backend. Supports posts, comments, reactions, notifications, moderation, and OAuth2 login via Google and GitHub.

## Technologies

| | |
|---|---|
| Language | Go 1.25.3 |
| Database | SQLite via `github.com/mattn/go-sqlite3` |
| Auth | Session-based + OAuth2 (Google, GitHub) |
| TLS | TLS 1.2+ with strong cipher suites |
| Rate limiting | 20 req/s, burst 50 |
| Container | Docker + Docker Compose |

## SQLite Requirement

This project requires `github.com/mattn/go-sqlite3`.

We are intentionally not standardizing on a pure-Go SQLite driver. A working C toolchain and `CGO_ENABLED=1` are part of the expected development environment.

## Installation Notes

`github.com/mattn/go-sqlite3` requires:

- a C toolchain such as `gcc` or `clang`
- `CGO_ENABLED=1`
- SQLite development headers such as `libsqlite3-dev` on Debian/Ubuntu

For Ubuntu or WSL:

1. Install the toolchain.

```bash
sudo apt update
sudo apt install build-essential libsqlite3-dev
```

2. Make sure Go is configured to build with CGO.

```bash
go env -w CGO_ENABLED=1
```

3. Optionally verify the environment.

```bash
go env CGO_ENABLED GOOS GOARCH CC
which gcc
```

## Build

```bash
# Clone the repository
git clone https://platform.zone01.gr/git/ndoulfis/forum

# Navigate to the project directory
cd forum
```

Copy `.env.example` to `.env` if you want a local reference file for environment values:

```bash
cp .env.example .env
```

Regular email/password auth works without OAuth keys.

Google and GitHub login are optional and only appear when the corresponding keys are configured.

### Bootstrap initial data

The app seeds the default post categories automatically.

If no admin user exists yet, the server can also create one on startup from environment values:

```bash
ADMIN_USERNAME=admin
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=change-me
```

Optional fields:

- `ADMIN_FIRSTNAME`
- `ADMIN_LASTNAME`

This replaces the older "first registered user becomes admin" behavior.

### Generate a development certificate

For warning-free local HTTPS in a browser, prefer `mkcert`.

1. Install `mkcert`.
2. Run `mkcert -install` once on your machine.
3. Generate the cert pair for this repo:

```bash
./scripts/generate-dev-cert.sh
```

The script uses `mkcert` when available and falls back to OpenSSL otherwise.

Important:

- a plain self-signed certificate enables HTTPS encryption, but browsers will still warn unless they trust the issuing CA or certificate
- modern browsers also expect `subjectAltName` entries for `localhost`, `127.0.0.1`, and often `::1`
- the `http: TLS handshake error ... remote error: tls: unknown certificate` log line usually means the browser rejected the presented certificate during the handshake

## Run

For local development, the easiest option is:

```bash
./scripts/run-dev.sh
```

That script loads `.env` if it exists, then runs the server with `go run`.

Runtime behavior depends on whether the TLS files exist:

- if `certs/cert.pem` and `certs/key.pem` exist, the app listens on `http://localhost:8080`, redirects to `https://localhost:8443`, and serves HTTPS there
- if they do not exist, the app stays on plain `http://localhost:8080` and logs that it started in HTTP-only mode

If no admin exists and the `ADMIN_*` bootstrap values are set, the app also creates the initial admin on startup.

You can also build and run directly:

```bash
CGO_ENABLED=1 go build -o forum ./cmd/server
./forum
```

The default local URLs are `http://localhost:8080` and, when TLS is enabled, `https://localhost:8443`.

The SQLite database lives at `data/forum.db`.

### Optional mock data

To populate a local database with sample users, posts, comments, and reactions:

```bash
./scripts/seed-mock-data.sh
```

That command is idempotent, so running it again should not duplicate the demo content.

## Docker

```bash
docker compose up --build
```

Docker Compose mounts:

- `./data` to persist the SQLite database
- `./certs` for TLS certificate files

The app will start without OAuth keys, but OAuth login buttons/routes are only enabled when those values are provided.

## Project Docs

The repo includes a lightweight docs scaffold intended to make human and AI-assisted development safer and more consistent:

- [PROJECT_RECOVERY.md](/home/uadmin/zone01/forum/PROJECT_RECOVERY.md)
- [AGENTS.md](/home/uadmin/zone01/forum/AGENTS.md)
- [CONTRIBUTING.md](/home/uadmin/zone01/forum/CONTRIBUTING.md)
- [ARCHITECTURE.md](/home/uadmin/zone01/forum/ARCHITECTURE.md)
- [docs/adr/README.md](/home/uadmin/zone01/forum/docs/adr/README.md)
- [docs/adr/0000-template.md](/home/uadmin/zone01/forum/docs/adr/0000-template.md)
- [docs/adr/0001-keep-mattn-sqlite3.md](/home/uadmin/zone01/forum/docs/adr/0001-keep-mattn-sqlite3.md)
- [docs/trd/TEMPLATE.md](/home/uadmin/zone01/forum/docs/trd/TEMPLATE.md)
- [docs/delivery/01edu-forum-scope.md](/home/uadmin/zone01/forum/docs/delivery/01edu-forum-scope.md)
- [docs/delivery/01edu-forum-audit-checklist.md](/home/uadmin/zone01/forum/docs/delivery/01edu-forum-audit-checklist.md)
- [docs/delivery/ROADMAP.md](/home/uadmin/zone01/forum/docs/delivery/ROADMAP.md)

## Structure

```text
forum/
├── cmd/server/         # main, routes
├── internal/
│   ├── auth/           # session auth, OAuth2 (Google, GitHub)
│   ├── post/           # post creation & display
│   ├── comment/        # comments
│   ├── reaction/       # likes/dislikes
│   ├── notification/   # notifications
│   ├── moderation/     # content moderation
│   ├── category/       # post categories
│   ├── user/           # users
│   ├── db/             # SQLite initialization and migrations
│   └── middleware/     # rate limiter and related middleware
└── web/
    ├── templates/      # HTML templates
    └── static/         # CSS, JS, assets
```
