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

### Generate a self-signed certificate

```bash
mkdir -p certs
openssl req -x509 -newkey rsa:4096 -keyout certs/key.pem -out certs/cert.pem \
  -days 365 -nodes -subj "/CN=localhost"
```

## Run

For local development, the easiest option is:

```bash
./scripts/run-dev.sh
```

That script loads `.env` if it exists, then runs the server with `go run`.

You can also build and run directly:

```bash
CGO_ENABLED=1 go build -o forum ./cmd/server
./forum
```

The application listens on `http://localhost:8080` and redirects to `https://localhost:8443`.

The SQLite database lives at `data/forum.db`.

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
