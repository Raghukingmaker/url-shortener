# URL Shortener Service

A production-ready backend service for shortening URLs, built with Go.

## Features
- Shorten long URLs to unique short codes (max 10 chars)
- Idempotent: same long URL always returns same code
- Redirect short URL to original
- Metadata: created_at, click_count, last_accessed_at
- Rate limiting per IP
- Pagination and analytics for admin
- Redis caching for fast redirects
- API key protection for admin endpoints
- Dockerized with healthchecks

## Project Structure
url-shortener/
├── cmd/
│   └── server/
│       └── main.go
├── handler/
│   └── http.go
├── service/
│   └── shortener.go
├── repository/
│   └── repo.go
├── model/
│   └── models.go
├── util/
│   └── idgen.go
├── cache/
│   └── redis.go
├── migrations/
│   └── 01_initial.up.sql
│   └── 01_initial.down.sql
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── go.mod
└── README.md

## Setup & Run

### Prerequisites
- Go 1.24 or higher
- Docker & docker-compose

### Environment Variables
Copy `.env.example` to `.env` and fill in your values:
```bash
cp .env.example .env
```

### Build & Start (Docker Compose)
```bash
docker-compose up --build
```
This will start Postgres, Redis, and the app. Healthchecks are enabled for all services.

### Healthchecks
- App: `GET /api/v1/health` (returns 200 OK)
- Postgres: `pg_isready`
- Redis: `redis-cli ping`

## API Documentation

### Shorten URL
```bash
curl -X POST http://localhost:8080/api/v1/shorten \
  -H 'Content-Type: application/json' \
  -d '{"url": "https://example.com"}'
```
Response:
```json
{
  "short_url": "http://localhost:8080/abc123",
  "original": "https://example.com",
  "created_at": "2025-10-16T12:00:00Z"
}
```

### Redirect
```bash
curl -v http://localhost:8080/abc123
```

### Admin: List URLs (API key required)
```bash
curl -H "X-API-KEY: your-admin-api-key" http://localhost:8080/api/v1/admin/urls?page=1&per_page=10
```

### Admin: Analytics
```bash
curl -H "X-API-KEY: your-admin-api-key" http://localhost:8080/api/v1/admin/stats?from=2025-10-01T00:00:00Z&to=2025-10-16T00:00:00Z
```

## Architectural Overview
- RESTful API using Gin
- Clean modular structure (handler → service → repository → model)
- PostgreSQL for persistent storage
- Redis for caching and rate limiting
- Environment-based config via `.env`
- Dockerized for easy deployment
- API key middleware for admin endpoints

## Design Decisions
- Redis used for caching and rate limiting to ensure fast redirects and protect against abuse
- API key chosen for admin endpoints for simplicity and security
- Docker Compose used for local development and deployment
- Healthchecks ensure service reliability and readiness

