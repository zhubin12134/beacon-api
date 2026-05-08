# MonitorHub Backend

Gin-based API server for monitor control plane and dashboard aggregation.

## Features

- JWT auth middleware (`ENABLE_AUTH=true` to enforce).
- PostgreSQL persistence for tenants, sites, custom metrics, alerts, heartbeats.
- Dashboard aggregation endpoint for frontend.
- Alertmanager webhook ingest endpoint.
- Heartbeat ingest endpoint for site agent.
- Prometheus instant query adapter (`ENABLE_PROM=true`).

## Run

```bash
go mod tidy
go run ./cmd/api
```

## Docker Build

Build image:

```bash
docker build -t monitorhub-backend:latest ./backend
```

Run container:

```bash
docker run --rm -p 8080:8080 \
  -e ENABLE_DB=false \
  -e ENABLE_PROM=false \
  monitorhub-backend:latest
```

## Docker Compose

Start backend + postgres + prometheus:

```bash
docker compose -f ../docker-compose.backend.yml up -d --build
```

Stop:

```bash
docker compose -f ../docker-compose.backend.yml down
```

## Environment

Use `.env.example` as reference:

- `HTTP_ADDR`: API listen address.
- `PG_DSN`: PostgreSQL DSN.
- `JWT_SECRET`: signing secret.
- `ENABLE_AUTH`: enable JWT auth for `/api/*`.
- `ENABLE_DB`: disable to run without PostgreSQL (seed response only).
- `ENABLE_PROM`: enable Prometheus API query.

## API

- `GET /healthz`
- `GET /readyz`
- `GET /api/dev-token`
- `GET /api/dashboard`
- `POST /api/custom-metrics`
- `POST /api/alerts/ack`
- `POST /api/heartbeat`
- `POST /api/alerts/webhook`

## Auth mode

When `ENABLE_AUTH=true`, send:

```text
Authorization: Bearer <jwt>
```

For dev:

1. Call `GET /api/dev-token`.
2. Use returned token in `Authorization` header.
