# URL Shortener

A tiny Go service that turns long URLs into short aliases.

## Features
- POST `/api/v1` – create a short link (optional custom alias, optional expiry)
- GET `/<alias>` – redirects to the original URL (301)
- Rate‑limit per IP (Redis‑backed)
- Domain validation – only allowed domains can be used
- HTTPS enforcement

## Quick start (local)

```bash
cd api
go mod tidy
go run .
```

Set env vars (example):

```bash
export DB_ADDR=localhost
export DB_PASS=secret
export DOMAIN=example.com
export APP_PORT=3000
```

Then:

```bash
curl -X POST http://localhost:3000/api/v1 \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/very/long/url"}'
```

Visit the returned short URL (`http://localhost:3000/<short>`) – it will redirect.

## Docker

```bash
docker compose up --build
```

The service will be reachable on `http://localhost:3000`.

---
