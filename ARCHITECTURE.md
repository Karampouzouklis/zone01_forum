# Architecture

## Overview

A Go forum application with a SQLite backend, served over HTTPS with session-based and OAuth2 authentication.

## Structure

```text
forum/
├── cmd/
│   ├── server/         # entrypoint: main.go (server setup, TLS, bootstrap) + routes.go
│   └── mockdata/       # standalone tool to seed demo data
├── internal/
│   ├── auth/           # session auth, OAuth2 (Google, GitHub), middleware
│   ├── bootstrap/      # initial data seeding (categories, admin user)
│   ├── category/       # category model and repository
│   ├── comment/        # comment handler and repository
│   ├── db/             # SQLite init and schema migrations
│   ├── middleware/      # rate limiter (token bucket, per IP)
│   ├── moderation/     # roles, moderator requests, reports, admin actions
│   ├── notification/   # SSE hub, notification repository and handler
│   ├── post/           # post handler and repository (includes image upload)
│   ├── reaction/       # like/dislike handler and repository
│   ├── templates/      # template renderer with helper functions
│   ├── testutil/       # shared in-memory SQLite setup for tests
│   └── user/           # user model and repository
└── web/
    ├── static/         # CSS, JS, uploaded images
    └── templates/      # HTML templates (Go html/template)
```

## Key Design Decisions

- SQLite via `github.com/mattn/go-sqlite3` (CGO required). See [docs/adr/0001-keep-mattn-sqlite3.md](docs/adr/0001-keep-mattn-sqlite3.md).
- Session tokens are UUIDs stored in SQLite. One active session per user is enforced on login.
- TLS is optional at runtime: if `certs/cert.pem` and `certs/key.pem` exist the server enables HTTPS and redirects HTTP; otherwise it runs HTTP-only.
- Rate limiting is a token bucket middleware applied per IP (20 req/s, burst 50).
- Notifications are delivered via SSE with a polling fallback.
- Four user roles: guest, user, moderator, admin.

## Request Flow

```
Browser → HTTP :8080 (redirect to HTTPS if TLS enabled)
       → HTTPS :8443
       → RateLimit middleware
       → LoadUser middleware (reads session cookie, sets user in context)
       → ServeMux (routes.go)
       → Handler → Repository → SQLite
                → Template renderer → HTML response
```

## Documentation

- `README.md` — setup and local development
- `CONTRIBUTING.md` — contribution and AI usage guidelines
- `docs/adr/` — durable architectural decisions
- `docs/trd/` — feature-level planning
- `docs/delivery/` — 01 Edu scope, audit checklist, and roadmap
