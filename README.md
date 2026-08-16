# URL Shortener — Go REST API Microservice

A small, dependency-free REST API for shortening URLs, built with idiomatic
Go (stdlib only — `net/http` with Go 1.22 method+path routing). Containerized
with a multi-stage Docker build. Good portfolio piece for backend/DevOps skills.

## Features

- `POST /api/shorten` — create a short URL (auto-generated or custom code)
- `GET /{code}` — 302 redirect to the original URL, increments click count
- `GET /api/stats/{code}` — view URL + click stats for a code
- `GET /api/urls` — list all shortened URLs (simple admin view)
- `GET /api/health` — health check endpoint
- Thread-safe in-memory store with JSON file persistence (survives restarts)
- Request logging middleware (method, path, status, duration)
- Graceful shutdown on SIGINT/SIGTERM
- Multi-stage Dockerfile → small final image, runs as non-root user
- Zero third-party dependencies — builds with just the Go standard library

## Project structure

```
url-shortener/
├── cmd/server/main.go              # entrypoint, routing, graceful shutdown
├── internal/
│   ├── handlers/handlers.go        # HTTP handlers
│   ├── store/store.go              # thread-safe store + JSON persistence
│   └── shortcode/shortcode.go      # random code generator
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

## Run locally (no Docker)

Requires Go 1.22+.

```bash
cd url-shortener
go run ./cmd/server
# Server listens on :8080
```

Optional environment variables:

| Var         | Default                     | Description                          |
|-------------|------------------------------|---------------------------------------|
| `PORT`      | `8080`                       | Port to listen on                     |
| `BASE_URL`  | `http://localhost:8080`      | Used to build the `short_url` in responses |
| `DATA_FILE` | `data/urls.json`             | Path to the JSON persistence file     |

## Run with Docker

```bash
docker build -t url-shortener .
docker run -p 8080:8080 -v url-data:/app/data url-shortener
```

Or with Docker Compose:

```bash
docker compose up --build
```

## API examples

**Create a short URL (auto-generated code):**

```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://github.com/EtechViral"}'
```

```json
{
  "code": "ZGfITr",
  "short_url": "http://localhost:8080/ZGfITr",
  "url": "https://github.com/EtechViral",
  "created_at": "2026-08-16T12:48:08Z"
}
```

**Create with a custom code:**

```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com","custom_code":"my-portfolio"}'
```

**Visit the short link (redirects):**

```bash
curl -i http://localhost:8080/ZGfITr
```

**Get stats:**

```bash
curl http://localhost:8080/api/stats/ZGfITr
```

**List all:**

```bash
curl http://localhost:8080/api/urls
```

**Health check:**

```bash
curl http://localhost:8080/api/health
```

## Ideas to extend (good for future commits)

- Swap the JSON-file store for Postgres/SQLite behind the same `store.Store` interface
- Add rate limiting per IP
- Add JWT-based auth for creating/deleting links
- Add a `DELETE /api/urls/{code}` endpoint
- Add Prometheus `/metrics` endpoint
- Add unit tests (`go test ./...`) and a GitHub Actions CI workflow
