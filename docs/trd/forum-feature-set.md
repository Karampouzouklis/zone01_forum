# TRD: Forum Feature Set

- Status: Implemented
- Date: 2026-04-21

## Summary

A web forum with posts, comments, reactions, categories, image uploads, OAuth2 login, moderation roles, real-time notifications, and an activity page. Served over HTTPS with rate limiting and session-based auth.

## Problem

The 01 Edu forum subject requires a full-stack Go forum covering a base feature set plus five add-ons: authentication, image upload, moderation, security, and advanced features.

## Goals

- Deliver all base forum requirements and all five add-ons
- Keep the codebase maintainable and auditable
- Make local development easy to set up from scratch

## Non-Goals

- Frontend framework (React, Vue, Angular)
- External message queues or caches
- Multi-database support

## Users and Use Cases

- Guest: browse posts and comments, filter by category
- User: register, login (local or OAuth), create/edit/delete own posts and comments, react, upload images, request moderator role, receive notifications
- Moderator: all user abilities plus delete any content, report content to admin
- Admin: all moderator abilities plus manage users, approve/reject moderator requests, reply to reports, manage categories

## Requirements

### Functional

- Registration with username, email, password; duplicate rejection
- Login with email/password; session cookie with UUID token; one active session per user
- OAuth2 login via Google and GitHub
- Posts with title, content, optional image (JPEG/PNG/GIF, max 20 MB), one or more categories
- Comments on posts
- Like/dislike reactions on posts and comments; toggle-safe (cannot hold both simultaneously)
- Filter posts by category, by own posts, by liked posts
- Activity page: own posts, liked/disliked posts, own comments
- Edit and delete own posts and comments
- Moderator request flow with admin approval/rejection
- Moderator can delete and report content; admin receives notification
- Admin can reply to reports; moderator receives notification
- Admin can promote/demote users; affected user receives notification
- Notifications for likes, dislikes, comments on own content; delivered via SSE with polling fallback
- Category management by admin

### Operational

- HTTPS with TLS 1.2+, strong cipher suites, server timeouts
- HTTP redirects to HTTPS when certificates are present; HTTP-only fallback otherwise
- Rate limiting: token bucket, 20 req/s refill, burst 50, per IP
- Passwords hashed with bcrypt
- SQLite persistence via `github.com/mattn/go-sqlite3`
- Docker and Docker Compose support
- Bootstrap: categories seeded on startup; admin created from `ADMIN_*` env vars if none exists

## Constraints

- Go backend, no frontend frameworks
- SQLite must use `github.com/mattn/go-sqlite3` (CGO required)
- No `godotenv` or similar auto-loading packages; env vars loaded externally
- Certificates managed outside the binary (env vars point to cert/key paths)

## Proposed Approach

Modular `internal/` packages per domain (auth, post, comment, reaction, notification, moderation, category, user, db, middleware). Single entrypoint in `cmd/server/`. Template-based HTML rendering with `html/template`. SSE hub in `notification` package for real-time delivery.

See [ARCHITECTURE.md](../../ARCHITECTURE.md) for the full structure and request flow.

## Risks

- CGO requirement complicates some CI environments — mitigated by explicit Dockerfile with build-essential and documented setup steps
- Self-signed certificate not trusted by browsers by default — mitigated by `mkcert` workflow documented in README; HTTPS itself works correctly

## Testing Plan

- Unit tests for auth, reactions, notifications, rate limiter, user model, comment and post repositories
- Manual browser verification for all flows (completed)
- `go test ./...` passes

## Rollout Plan

- Run locally with `./scripts/run-dev.sh`
- Docker: `docker compose up --build`
- Bootstrap admin via `ADMIN_*` env vars on first run
- Optional mock data via `./scripts/seed-mock-data.sh`

## Open Questions

- OAuth provider username strategy: currently email-derived; could be changed to display name if preferred
