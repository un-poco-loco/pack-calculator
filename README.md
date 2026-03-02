# Pack Calculator

A web application for calculating optimal pack combinations to fulfill customer orders. Given an order quantity and a set of pack sizes, it determines the minimum number of items to ship while using the fewest packs possible.

## How it works

Packs come in fixed sizes — you can't break them open. For a given order, the app finds the combination that:

1. Ships at least the ordered quantity (using whole packs only)
2. Minimizes total items shipped
3. Uses as few packs as possible when items are equal

For example: an order of 251 items with packs [250, 500, 1000, 2000, 5000] ships as 1×500, not 2×250 — same item count, one fewer pack.

Pack sizes are configurable via the UI and persisted in the database. Defaults are [250, 500, 1000, 2000, 5000].

## Quick Start

### With Docker

```bash
docker-compose up
open http://localhost:8080
```

### Without Docker

**Prerequisites:** Go 1.22+, Node.js 20+, PostgreSQL 15+

```bash
cd frontend && npm install && npm run build && cd ..
createdb packdb
export DATABASE_URL="postgres://admin:secret@localhost:5432/packdb?sslmode=disable"
go run ./cmd/api
```

The database schema and default pack sizes are created automatically on first run.

## Stack

- **Backend**: Go, Gin, GORM
- **Frontend**: React, TypeScript, Vite, TailwindCSS
- **Database**: PostgreSQL

## API

Base URL: `http://localhost:8080/api`

| Method | Path | Description |
|--------|------|-------------|
| POST | `/calculate` | Calculate optimal packs |
| GET | `/pack-sizes` | List active pack sizes |
| POST | `/pack-sizes` | Add a pack size |
| DELETE | `/pack-sizes/:size` | Remove a pack size |
| PUT | `/pack-sizes` | Replace all pack sizes |
| POST | `/pack-sizes/reset` | Reset to defaults |
| GET | `/health` | Health check |
| GET | `/health/db` | Database connectivity |

```http
POST /api/calculate
{"orderAmount": 251}

→ {"success": true, "data": {"orderAmount": 251, "totalItems": 500, "totalPacks": 1, "packs": {"500": 1}}}
```

## Development

```bash
make test            # Run tests
make test-coverage   # Run tests with coverage report
make build           # Build Go binary
make run             # Run locally
make dev-frontend    # Frontend dev server (port 3000, hot reload)
make docker-build    # Build Docker image
make docker-run      # Start with docker-compose
make help            # All available targets
```

### Environment Variables

```
PORT=8080
DATABASE_URL=postgres://admin:secret@localhost:5432/packdb?sslmode=disable
ENV=development
FRONTEND_DIR=./frontend/dist
```

## Deployment

Configured for Railway.app — set `DATABASE_URL`, `PORT=8080`, `ENV=production`, and Railway builds from the Dockerfile automatically.
