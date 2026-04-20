# Forum

A web forum written in Go with a SQLite backend. Supports posts, comments, reactions, notifications, moderation, and OAuth2 login via Google and GitHub.

## Technologies

| | |
|---|---|
| Language | Go 1.25.3 |
| Database | SQLite (pure Go driver) |
| Auth | Session-based + OAuth2 (Google, GitHub) |
| TLS | TLS 1.2+ with strong cipher suites |
| Rate limiting | 20 req/s, burst 50 |
| Container | Docker + Docker Compose |

## Build

```bash
# Clone the repository
git clone https://platform.zone01.gr/git/asofia/forum

# Navigate to the project directory
cd forum
```

```bash
cp .env.example .env
# Fill in Google / GitHub OAuth keys
```

### Generate a self-signed certificate (for local development)

```bash
mkdir -p certs
openssl req -x509 -newkey rsa:4096 -keyout certs/key.pem -out certs/cert.pem \
  -days 365 -nodes -subj "/CN=localhost"
```

## Run

```bash
go build -o forum ./cmd/server
./forum
```


The application listens on `http://localhost:8080` (redirects → HTTPS) and `https://localhost:8443`.

### Docker

```bash
docker-compose up --build


```

## Structure

```
forum/
├── cmd/server/         # main, routes
├── internal/
│   ├── auth/           # session auth, OAuth2 (Google, GitHub)
│   ├── post/           # post creation & display
│   ├── comment/        # comments
│   ├── reaction/       # likes/dislikes
│   ├── notification/   # notifications (SSE hub)
│   ├── moderation/     # content moderation
│   ├── category/       # post categories
│   ├── user/           # users
│   ├── db/             # SQLite initialisation
│   └── middleware/     # rate limiter
└── web/
    ├── templates/      # HTML templates
    └── static/         # CSS, JS, assets
```
