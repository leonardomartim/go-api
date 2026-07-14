# Architecture

## Overview

The API is a single Go process with explicit dependency injection. Dependencies point inward from transport and infrastructure adapters toward product rules; request data flows through Controller → Use Case → Repository → PostgreSQL and results flow back in reverse.

```mermaid
flowchart LR
    Client -->|HTTP/JSON| Controller
    Controller -->|context + model| UseCase[Use Case]
    UseCase -->|context + model| Repository
    Repository -->|parameterized SQL| PostgreSQL
    PostgreSQL --> Repository --> UseCase --> Controller -->|HTTP/JSON| Client
```

## Request lifecycle

1. Gin matches a route registered in `cmd/main.go`.
2. The controller parses JSON or the path ID and rejects transport-level errors.
3. The controller passes `ctx.Request.Context()` to the use case.
4. The use case trims and validates product data, then invokes its repository interface.
5. The repository uses context-aware, parameterized SQL and maps an absent row to `repository.ErrProductNotFound`.
6. The use case maps infrastructure classifications to business errors and wraps other errors.
7. The controller maps known errors to client status codes and redacts unexpected internal errors.

## Layer responsibilities

### Controller

`controller.ProductController` owns JSON decoding, rejection of unknown fields or multiple JSON values, path parameter validation, HTTP status codes, and response serialization. It depends on a narrow use-case interface declared beside the consumer, which permits isolated HTTP tests.

### Use case

`usecase.ProductUseCase` owns product rules: names are trimmed, non-empty, and at most 255 Unicode characters; prices must be finite and greater than zero. It assigns the repository-generated ID and provides stable not-found and validation errors. It has no Gin or SQL concerns.

### Repository

`repository.ProductRepository` owns the three PostgreSQL operations. It selects explicit columns, orders lists by ID, uses `$1`/`$2` parameters, checks iteration errors, and translates `sql.ErrNoRows` into a repository classification. It has no HTTP concerns.

### Models

`model.Product` is the product representation returned by the API. Its existing `id_product`, `name`, and `price` JSON fields are part of the public contract. `model.Response` defines the consistent error envelope.

## Database integration

`db.Connect` opens and verifies a `database/sql` pool with `PingContext`. The PostgreSQL driver manages pooled connections. `db/init.sql` defines the initial `product` table and constraints; Compose applies it only while initializing an empty data volume.

## Initialization and shutdown

`cmd/main.go` loads environment configuration, verifies PostgreSQL with a 10-second startup timeout, constructs repository/use-case/controller dependencies, registers routes, and starts an `http.Server` with read, write, header, and idle timeouts. `SIGINT` or `SIGTERM` triggers a graceful shutdown with a 10-second deadline. The database pool is then closed.

## Error and configuration flow

Operational errors are wrapped as they cross layers. Only errors that controllers must classify are stable sentinel values. Clients receive actionable validation or not-found messages, while unexpected failures receive `{"message":"internal server error"}`.

`config.Load` reads `HTTP_ADDRESS`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, and `DB_SSLMODE`. `DB_PASSWORD` is mandatory; the other settings have local defaults. Compose supplies container-specific values and uses the same database values for both services.
