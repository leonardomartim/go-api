# Go Product API

A small REST API for creating and reading products in PostgreSQL. The code uses a layered Controller → Use Case → Repository → Database design and Gin for HTTP routing.

## Capabilities

- Health check with `GET /ping`
- List products with `GET /products`
- Retrieve one product with `GET /product/:productId`
- Create a validated product with `POST /product`
- Graceful HTTP shutdown and request-context propagation
- Docker Compose environment with persistent PostgreSQL storage

## Technology stack

- Go 1.23
- Gin 1.11
- PostgreSQL and `lib/pq`
- Docker and Docker Compose

## Architecture and layout

HTTP controllers validate transport input and format responses. Use cases enforce business rules. The repository owns parameterized SQL and database result handling. `cmd/main.go` loads configuration and wires dependencies explicitly.

```text
cmd/          application entry point and dependency wiring
config/       environment configuration
controller/   Gin HTTP handlers
usecase/      product business rules
repository/   PostgreSQL product persistence
model/        API/domain data structures
db/           connection code and initial schema
docs/         architecture, API, and development guides
```

See [architecture](docs/architecture.md), [API reference](docs/api.md), and [development guide](docs/development.md).

## Prerequisites

For Docker development, install Docker with the Compose plugin. For direct development, install Go 1.23 and PostgreSQL, and ensure the schema in `db/init.sql` has been applied.

## Run with Docker Compose

```bash
cp .env.example .env
docker compose up --build
```

The API listens at `http://localhost:8000` by default. PostgreSQL is exposed on port `5432`. Change `API_PORT` or `DB_PORT` in `.env` if those host ports are occupied. Compose creates the `product` table when its database volume is initialized.

Stop services with `docker compose down`. To also discard local database data and rerun initialization, use `docker compose down -v`; this permanently removes the Compose database volume.

## Run without Docker

Create a PostgreSQL database and apply the schema:

```bash
psql -h localhost -U postgres -d postgres -f db/init.sql
```

Set runtime variables and start the API:

```bash
export DB_PASSWORD='your-local-password'
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_NAME=postgres
export DB_SSLMODE=disable
export HTTP_ADDRESS=:8000
go run ./cmd
```

`DB_PASSWORD` is required. Other variables use the displayed local defaults.

## API overview

| Method | Route | Success | Purpose |
| --- | --- | --- | --- |
| `GET` | `/ping` | `200` | Check that HTTP is available |
| `GET` | `/products` | `200` | List products ordered by ID |
| `GET` | `/product/:productId` | `200` | Get a product by positive integer ID |
| `POST` | `/product` | `201` | Create a product |

Create a product:

```bash
curl -i http://localhost:8000/product \
  -H 'Content-Type: application/json' \
  -d '{"name":"Mechanical keyboard","price":149.90}'
```

```json
{"id_product":1,"name":"Mechanical keyboard","price":149.9}
```

Names are trimmed, required, and limited to 255 Unicode characters. Price must be a finite number greater than zero. Errors always use `{"message":"..."}`; internal database details are not exposed. See [docs/api.md](docs/api.md) for every response and curl example.

## Test and validate

```bash
gofmt -w .
go mod tidy
go test ./...
go vet ./...
go build ./...
git diff --check
docker compose config
docker compose build
```

## Development workflow

Create changes on a topic branch, keep the layer boundaries intact, add table-driven tests for behavior changes, run all validation commands, and update documentation whenever routes, payloads, environment variables, or commands change. Consult [AGENTS.md](AGENTS.md) for repository-specific contribution constraints.

## Troubleshooting

- `DB_PASSWORD is required`: export it for direct execution or create `.env` for Compose.
- Database connection failure: confirm PostgreSQL is healthy and that `DB_HOST` is `localhost` outside Compose or `database` inside Compose.
- `relation "product" does not exist`: apply `db/init.sql`. With an old Compose volume, apply it manually or recreate the volume if its data is disposable.
- Host port already in use: change `API_PORT` or `DB_PORT` in `.env`.
- Compose variables changed but PostgreSQL credentials did not: PostgreSQL initialization variables apply only to a new empty data volume.

## Security considerations

Never commit `.env` or real credentials. The example password is intentionally non-secret. Use `DB_SSLMODE=require` or the mode required by the deployment provider outside trusted local networks. The container runs as a non-root user, but production deployments should additionally manage secrets outside Compose and restrict database network exposure.

## Project status

This is a focused product create/read API. Update and delete operations, authentication, pagination, and a migration tool are not implemented and are not documented as available.

Docker Compose retains PostgreSQL 12 for compatibility with existing volumes. Because that release is end-of-life, a controlled dump/restore upgrade to a supported PostgreSQL major version is recommended before production use.

## License

No license file is currently included. All rights remain with the repository owner unless a license is added.
