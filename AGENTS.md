# Instructions for coding agents

## Project purpose and structure

This repository implements a Go 1.23 HTTP API backed by PostgreSQL. It supports health checking and product creation, listing, and retrieval. The application is intentionally small; preserve its Controller → Use Case → Repository → Database dependency flow.

- `cmd/main.go`: configuration loading, dependency injection, route registration, server lifecycle.
- `config/`: environment parsing and defaults.
- `controller/`: HTTP-only concerns: decoding, path validation, status codes, response JSON.
- `usecase/`: product validation and business error semantics.
- `repository/`: parameterized PostgreSQL queries and row/resource handling.
- `model/`: shared product and response representations.
- `db/`: database connection and the initial SQL schema.
- `docs/`: architecture, API, and development documentation.

Inspect the existing implementation before proposing architectural changes. Never invent endpoints, environment variables, database objects, payloads, or commands.

## Running and configuration

Copy `.env.example` to `.env`, then run `docker compose up --build`. The API defaults to host port 8000 and PostgreSQL to 5432. For direct execution, apply `db/init.sql`, set `DB_PASSWORD`, and run `go run ./cmd`.

Runtime variables are `HTTP_ADDRESS`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, and `DB_SSLMODE`. Compose also reads `API_PORT` for the host API port; its `DB_PORT` controls the host database port. `DB_PASSWORD` has no application default. Do not add secrets or commit `.env`.

## Required checks

Run these before declaring work complete:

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

Report commands that cannot run and the exact environment limitation. Do not claim unexecuted checks passed.

## Coding and API conventions

- Use idiomatic Go, small functions, explicit constructor injection, and minimal consumer-owned interfaces.
- Pass `context.Context` from the incoming request through use cases and repositories.
- Wrap operational errors with `%w` and useful context. Use sentinel errors only when callers need stable classification.
- Do not log the same error in every layer. Do not return database/internal errors to clients.
- API errors use `model.Response` and the JSON shape `{"message":"..."}`.
- Preserve existing routes and JSON fields, including `id_product`, unless explicit approval is given for a breaking change.
- Controllers own HTTP decoding and status codes; use cases own validation; repositories own SQL.
- Use parameterized SQL. Explicitly select columns, close rows, and check `rows.Err()`.
- Avoid mutable global state, panics for expected startup errors, frameworks, and speculative abstractions.

## Database and migrations

`db/init.sql` is the current baseline schema and runs only when Compose initializes an empty PostgreSQL volume. Keep schema constraints aligned with use-case validation. Do not edit an already deployed database implicitly. If schema evolution becomes necessary, request approval before introducing a migration tool and use forward-only, reviewable migrations. Never put credentials in SQL or images.

## Testing expectations

Use standard Go tests, table-driven cases, `httptest` for controllers, and small fakes at layer boundaries. Cover success, validation, not-found, and dependency-error behavior. Repository integration tests must use an isolated disposable database and must never modify a developer's existing data. Tests must not be weakened merely to pass.

## Dependencies, security, and documentation

Prefer the standard library and existing dependencies. Add or upgrade a dependency only for a concrete benefit; run `go mod tidy` and review `go.mod`/`go.sum`. Validate untrusted input, keep SQL parameterized, redact internal errors, set server timeouts, and never commit secrets.

Update `README.md` and relevant files in `docs/` whenever routes, payloads, validation, status codes, configuration, schema, Docker behavior, or developer commands change. Examples must execute against the implementation.

## Git conventions and definition of done

Work on the user-approved branch. Do not change history, merge, commit, or push without explicit approval. Keep changes focused and use a Conventional Commit message when authorized, such as `fix(api): validate product requests`. Preserve unrelated user changes.

Done means the behavior is implemented, tests cover important paths, required checks have run (or limitations are reported), Docker and schema remain aligned, documentation matches the code, no secrets or generated artifacts are tracked, and the final diff has been reviewed.

Do not change public routes/JSON fields, the layer direction, database schema, module path, Go version, or Docker service/data behavior without explicit approval unless correcting a confirmed security or correctness defect. Explain any necessary compatibility impact before handoff.
