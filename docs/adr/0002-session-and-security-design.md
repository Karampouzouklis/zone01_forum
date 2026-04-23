# ADR 0002: Session and Security Design

- Status: Accepted
- Date: 2026-04-21
- Deciders: Project team

## Context

The security add-on requires HTTPS, encrypted passwords, unique session identifiers, rate limiting, and intentional TLS configuration. Several design choices were made that are worth recording so they are not accidentally reversed.

## Decision

### Sessions

- Session tokens are UUIDs (via `github.com/gofrs/uuid/v5`), stored in SQLite.
- One active session per user is enforced: logging in invalidates any previous session for that user.
- Session cookies are set with `HttpOnly` and `Secure` flags.
- Sessions expire after a fixed duration tracked in the `Sessions` table.

### Passwords

- Passwords are hashed with bcrypt before storage. Plaintext passwords are never persisted.

### TLS

- The server uses TLS 1.2 as the minimum version.
- Only strong cipher suites are configured (ECDHE with AES-GCM and ChaCha20-Poly1305).
- Certificate and key paths are configurable via `CERT_FILE` and `KEY_FILE` env vars; they are not hardcoded.
- If certificate files are absent the server starts in HTTP-only mode rather than failing. This makes local development without certificates straightforward.

### Rate limiting

- Token bucket algorithm, implemented per IP address.
- 20 tokens refilled per second, burst capacity of 50.
- Applied as HTTP middleware before any handler runs.
- Stale visitor entries are cleaned up every 5 minutes.

### OAuth2

- Google and GitHub are supported.
- OAuth buttons and routes are only enabled when the corresponding client ID and secret are configured.
- Provider-created users are stored in the same `Users` table with a `provider` and `provider_id` column. If a provider email matches an existing local account, the local account is reused.

## Consequences

- Developers must generate certificates for local HTTPS. The `./scripts/generate-dev-cert.sh` script handles this.
- Browser trust of the certificate is a separate concern from HTTPS working. A self-signed cert encrypts traffic but browsers will warn. `mkcert` is the recommended path for a trusted local cert.
- CGO is required for `go-sqlite3`, which is also used for session storage.

## Alternatives Considered

- JWT tokens: rejected in favour of server-side sessions stored in SQLite, which allows explicit invalidation on logout and single-session enforcement.
- Pure-Go SQLite for session storage: rejected to stay consistent with the rest of the database layer (see ADR 0001).
- Hardcoded TLS config: rejected; cert paths are env-configurable so the same binary works in development and production.

## Follow-up

- If the project moves to a multi-instance deployment, session storage would need to move out of SQLite.
- Browser-trusted certificates for local development are documented in README but not automated beyond the `mkcert` script.
