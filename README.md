# Mampu Digital Wallet

A small backend service for a digital wallet. It does two things: check a user's balance and withdraw money from it. That's it. Nothing fancy.

Built with Go, PostgreSQL, and Docker.

## What it does

- **GET balance** for a user
- **Withdraw** from a user's balance (with pessimistic locking so concurrent requests don't cause race conditions)

The withdrawal uses `SELECT ... FOR UPDATE` inside a transaction to make sure two requests hitting the server at the same time won't overdraw the account.

## Tech stack

- **Go** with [Echo](https://echo.labstack.com/) as the HTTP framework
- **PostgreSQL 16** for storage
- **GORM** as the ORM
- **Docker Compose** to run everything together

## Project structure

```
cmd/server/main.go                    -- entry point, wiring, routes, graceful shutdown
internal/
  config/config.go                    -- reads env vars
  database/database.go                -- postgres connection with retry, auto-migrate
  model/user.go                       -- User struct (identity only)
  model/wallet.go                     -- Wallet struct (balance, belongs to a user)
  repository/user_repository.go       -- user lookups
  repository/wallet_repository.go     -- wallet queries (including SELECT FOR UPDATE)
  service/user_service.go             -- business logic (balance check, withdrawal)
  handler/handler.go                  -- HTTP handlers (thin layer over the service)
  handler/response.go                 -- JSON response helpers, custom error handler
```

User and Wallet are separate models — one user has one wallet. The user holds identity info, the wallet holds the balance. This keeps concerns split even though it's a simple 1:1 relationship.

Handlers parse the HTTP request and call the service layer. The service layer contains the actual logic and talks to the repositories. The repositories do the SQL.

## Getting started

### With Docker (recommended)

Copy the example env file:

```
cp .env.example .env
```

Start everything:

```
docker compose up --build
```

This brings up PostgreSQL and the app. The app waits for Postgres to be healthy before starting.

Seed a test user (Rp 1,000,000 balance):

```
docker compose exec app /app/server --seed
```

### Without Docker

You'll need Go and a running PostgreSQL instance. Update `.env` with your database credentials, then:

```
go build -o server ./cmd/server
./server
```

To seed a test user:

```
./server --seed
```

## API

All endpoints are under `/api/v1`.

### Get balance

```
GET /api/v1/users/:id/balance
```

```
curl http://localhost:8080/api/v1/users/1/balance
```

Response:

```json
{
  "success": true,
  "message": "balance retrieved successfully",
  "data": {
    "user_id": 1,
    "name": "Mulyono",
    "balance": 1000000
  }
}
```

### Withdraw

```
POST /api/v1/users/:id/withdraw
```

```
curl -X POST http://localhost:8080/api/v1/users/1/withdraw \
  -H "Content-Type: application/json" \
  -d '{"amount": 50000}'
```

Response:

```json
{
  "success": true,
  "message": "withdrawal successful",
  "data": {
    "user_id": 1,
    "name": "Mulyono",
    "balance": 950000
  }
}
```

### Error responses

All errors follow the same shape:

```json
{
  "success": false,
  "message": "insufficient balance"
}
```

Common ones:

| Status | Message |
|--------|---------|
| 400 | invalid user id |
| 400 | amount must be greater than zero |
| 400 | insufficient balance |
| 404 | user not found |
| 404 | wallet not found |

## Configuration

Everything is configured through environment variables. See `.env.example`:

| Variable | Default | Description |
|----------|---------|-------------|
| DB_HOST | localhost | PostgreSQL host |
| DB_PORT | 5432 | PostgreSQL port |
| DB_USER | postgres | Database user |
| DB_PASSWORD | postgres | Database password |
| DB_NAME | mampu_wallet | Database name |
| SERVER_PORT | 8080 | Port the server listens on |

## Running tests

```
go test ./internal/...
```

The tests use mock implementations, no database needed. They cover the handler layer (HTTP status codes, request parsing, error mapping) and the service layer (balance lookup, validation).

## Graceful shutdown

The server listens for SIGINT and SIGTERM. When it receives either, it stops accepting new connections and gives in-flight requests up to 10 seconds to finish before shutting down.

## CORS

CORS is enabled for all origins. Allowed methods are GET, POST, and OPTIONS. If you need to lock it down for production, update the CORS config in `cmd/server/main.go`.
