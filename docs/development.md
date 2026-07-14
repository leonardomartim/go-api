# Development guide

## Local setup

Install Go 1.23 and PostgreSQL. Create a database, apply `db/init.sql`, export the runtime variables described below, and run `go run ./cmd`. The application verifies the database before opening its HTTP listener.

```bash
psql -h localhost -U postgres -d postgres -f db/init.sql
DB_PASSWORD='your-local-password' go run ./cmd
```

The command above relies on local defaults for all values except the required password.

## Docker workflow

```bash
cp .env.example .env
docker compose up --build
docker compose logs -f api
docker compose down
```

Compose builds a non-root runtime image, waits for the database health check, and persists PostgreSQL in the `pgdata` volume. `db/init.sql` runs only when that volume is first initialized. Use `docker compose down -v` only when intentionally deleting all local database data.

The Compose image remains on PostgreSQL 12 to avoid making existing `pgdata` volumes unreadable. PostgreSQL 12 is end-of-life; plan a reviewed dump/restore migration to a supported major release rather than changing the image tag against an existing volume.

## Environment variables

| Variable | Application default | Purpose |
| --- | --- | --- |
| `HTTP_ADDRESS` | `:8000` | HTTP listen address |
| `DB_HOST` | `localhost` | PostgreSQL hostname |
| `DB_PORT` | `5432` | PostgreSQL port seen by the application |
| `DB_USER` | `postgres` | PostgreSQL user |
| `DB_PASSWORD` | none; required | PostgreSQL password |
| `DB_NAME` | `postgres` | PostgreSQL database |
| `DB_SSLMODE` | `disable` | lib/pq SSL mode |
| `API_PORT` | `8000` (Compose only) | API host port |

In Compose, `DB_PORT` controls the database host port while the API always connects to container port 5432. `.env` is ignored by Git; `.env.example` contains safe development examples.

## Common commands

```bash
gofmt -w .
go mod tidy
go test ./...
go test -cover ./...
go vet ./...
go build ./...
git diff --check
docker compose config
docker compose build
```

Run commands from the repository root. `go mod tidy` may change both `go.mod` and `go.sum`; review those changes before committing.

## Database access and debugging

With Compose running:

```bash
docker compose exec database psql -U postgres -d postgres
curl -i http://localhost:8000/ping
docker compose logs api database
```

Use the configured user/database if `.env` overrides them. A successful `/ping` proves only HTTP availability. Product operations also exercise PostgreSQL.

Common failures:

- Startup reports `DB_PASSWORD is required`: set the variable or create `.env` for Compose.
- Startup cannot connect: verify host/port/credentials and inspect PostgreSQL logs.
- The table is absent with an existing volume: apply `db/init.sql`; initialization scripts do not rerun on non-empty volumes.
- A host port conflicts: override `API_PORT` or `DB_PORT` in `.env`.

## Testing approach

Use table-driven standard-library tests. Controller tests use Gin with `httptest`; use-case tests use a small fake repository. Cover success, invalid input, not found, and dependency failures. Use an isolated disposable PostgreSQL instance for future repository integration tests—never a developer's existing database.

## Adding an endpoint

1. Confirm the endpoint is required; do not invent public behavior.
2. Add or reuse request/response models without coupling domain rules to Gin.
3. Add a focused use-case method and business tests.
4. Add parameterized repository SQL only if persistence is required; propagate context and classify only errors callers need to distinguish.
5. Add a controller handler for decoding, transport validation, status mapping, and stable error JSON.
6. Register the route in `cmd/main.go` through the injected controller.
7. Add controller tests and, when safe, repository integration coverage.
8. Update `docs/api.md`, architecture/development docs when relevant, and the README overview.
9. Run every validation command before review.
