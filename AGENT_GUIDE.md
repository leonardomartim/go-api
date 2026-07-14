# AI Agent Engineering Guide

This playbook explains how autonomous coding tools should reason about and operate on the Go Product API. It complements `AGENTS.md`: that file contains concise repository rules, while this guide describes the engineering workflow and decision criteria to use when reviewing or changing the project.

## Project overview

The repository provides a deliberately small HTTP API for creating and reading products stored in PostgreSQL. Its implemented surface is limited to:

- `GET /ping`
- `GET /products`
- `GET /product/:productId`
- `POST /product`

Do not infer update, delete, authentication, pagination, search, or migration features. The public product representation uses `id_product`, `name`, and `price`; API errors use `{"message":"..."}`.

The application targets Go 1.23, uses Gin for routing, `database/sql` with `lib/pq` for persistence, and Docker Compose for the API/PostgreSQL development environment.

## Repository map

| Path | Operational purpose |
| --- | --- |
| `cmd/main.go` | Composition root, route registration, HTTP lifecycle, signal handling |
| `config/` | Environment loading and application defaults |
| `controller/` | HTTP decoding, path validation, status and response mapping |
| `usecase/` | Product business rules and stable business errors |
| `repository/` | Context-aware PostgreSQL queries and persistence error classification |
| `model/` | Shared product and API error shapes |
| `db/conn.go` | PostgreSQL pool creation and connectivity verification |
| `db/init.sql` | Baseline schema for a newly initialized Compose volume |
| `controller/*_test.go` | HTTP behavior tests using Gin and `httptest` |
| `usecase/*_test.go` | Business-rule tests using a small repository fake |
| `Dockerfile` | Multi-stage, non-root production-style image build |
| `docker-compose.yml` | Local API/database orchestration and health dependency |
| `README.md` | First-run project documentation |
| `docs/` | Detailed architecture, API, and development references |

Before editing, read the files in the affected path and trace their callers and tests. Repository size is not permission to skip this step.

## Architecture and dependency flow

The required dependency direction is:

```text
HTTP client
    ↓
Controller
    ↓
Use Case
    ↓
Repository
    ↓
PostgreSQL
```

Results and errors return upward through the same chain. `cmd/main.go` is the only composition root and constructs concrete dependencies explicitly.

- Controllers may depend on a narrow use-case interface declared by the controller package.
- Use cases may depend on a narrow repository interface declared by the use-case package.
- Repositories may depend on `database/sql` and domain models, but never on Gin.
- Models must not acquire HTTP handlers, SQL operations, or global configuration behavior.
- Lower layers must not format HTTP responses or choose status codes.

Preserve this flow unless the user explicitly approves an architectural change backed by a concrete requirement.

## Development philosophy

Prefer the smallest change that resolves a demonstrated problem. This project benefits more from explicit code than from generic frameworks or abstraction layers.

When evaluating a modification:

1. Reproduce or verify the issue.
2. Identify the layer that owns the behavior.
3. Check public compatibility: route, JSON field, status code, environment variable, SQL schema, or Compose data.
4. Add or adjust a focused test when behavior can be isolated.
5. Implement without moving unrelated responsibilities.
6. Run the complete validation set, not only the affected package.
7. Update documentation if an observable contract changed.

Avoid cleanup bundled with a functional fix unless the cleanup is necessary for that fix. Do not replace working code solely to match an agent's preferred style.

## Go coding standards

- Run `gofmt`; never hand-format around it.
- Pass `context.Context` from `ctx.Request.Context()` through use cases into every database operation.
- Keep constructors explicit and return pointers for stateful services.
- Declare minimal interfaces at the consuming layer, not broad provider interfaces.
- Wrap operational failures with `fmt.Errorf("operation: %w", err)`.
- Use sentinel errors only for classifications a caller must branch on, such as validation or not-found.
- Log an unexpected error once at the HTTP boundary with request context; do not log and wrap it at every layer.
- Return empty slices rather than `null` where the API promises a collection.
- Use descriptive Go names (`productID`), while preserving existing external JSON/path names.
- Avoid package-level mutable state, `panic` for expected failures, hidden initialization, and unnecessary dependencies.

## HTTP API conventions

Controllers own transport concerns. They must:

- Decode exactly one JSON object for product creation.
- Reject malformed JSON and unknown request fields.
- Validate path syntax before calling a use case.
- Map known validation failures to `400`, missing products to `404`, creation success to `201`, and unexpected failures to `500`.
- Return unexpected failures as `{"message":"internal server error"}` without database details.
- Keep successful payloads compatible with `model.Product`.

Use cases own product rules. Currently, a name is trimmed, required, and limited to 255 Unicode characters. Price must be finite and greater than zero. Controllers should not duplicate these business checks.

Any change to routes, JSON fields, validation text, or status codes is externally observable. Update controller tests and `docs/api.md`, then call out compatibility impact in the handoff.

## Database conventions

- Use PostgreSQL `$1`, `$2`, and subsequent placeholders for all values.
- Select explicit columns in the same order used by `Scan`; never use `SELECT *`.
- Use `QueryContext` or `QueryRowContext` with the request context.
- Close row sets with `defer rows.Close()` immediately after a successful query and check `rows.Err()`.
- Wrap SQL failures with the operation and relevant non-sensitive identifier.
- Translate `sql.ErrNoRows` only where the repository contract needs a stable not-found classification.
- Keep `db/init.sql` constraints aligned with use-case rules.

`db/init.sql` is a baseline initializer, not a general migration mechanism. It runs only for an empty Compose volume. Do not edit an existing developer database automatically. Schema evolution requires explicit approval and a forward migration plan.

PostgreSQL 12 remains in Compose for existing-volume compatibility, but it is end-of-life. Do not change its major image version in place: first design a reviewed dump/restore or other supported upgrade process.

## Configuration and security rules

The application reads `HTTP_ADDRESS`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, and `DB_SSLMODE`. `DB_PASSWORD` is required; other application values have documented local defaults. Compose additionally reads `API_PORT` and uses `DB_PORT` for the published database port.

- Never commit `.env`, credentials, tokens, connection URLs, or production hostnames.
- Keep `.env.example` safe and immediately recognizable as example configuration.
- Do not log passwords or complete database connection strings.
- Keep SQL parameterized and internal error details out of API responses.
- Preserve HTTP server timeouts and graceful shutdown behavior.
- Keep the runtime container non-root.
- Treat database port publication and `DB_SSLMODE=disable` as local-development choices, not production defaults.

Review diffs for secret-like values before handoff, even when the change did not intentionally touch configuration.

## Docker workflow

Validate the resolved model before building:

```bash
docker compose config
docker compose build
docker compose up -d
docker compose ps
docker compose logs --no-color api
docker compose logs --no-color database
```

Expected healthy state:

- `database` reports `healthy` and listens on container port 5432.
- `api` remains running and listens on container port 8000.
- The API starts only after the database health condition succeeds.
- On a fresh volume, database logs show `db/init.sql` creating the `product` table.

Do not delete the `pgdata` volume merely to make validation pass. `docker compose down -v` destroys local data and requires explicit user intent. If ports 8000 or 5432 conflict, diagnose the owning process and use documented environment overrides rather than silently changing repository defaults.

## Testing and validation checklist

Run from the repository root after every completed change:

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

For Docker or runtime changes, also start the stack and inspect `docker compose ps` and both service logs. Report the actual command outcome. An unavailable binary, denied daemon socket, network failure, or occupied port is a limitation—not a pass.

Tests should be table-driven where multiple input/error cases share setup. Use `httptest` for controller behavior and small fakes for use cases. Add database integration tests only against an isolated disposable PostgreSQL instance.

## Git workflow and branch strategy

Before modifying files, run:

```bash
pwd
git rev-parse --show-toplevel
git remote get-url origin
git branch --show-current
git status --short
```

Work only on the branch explicitly approved by the user. For the current review effort that branch is `chore/code-review-and-docs`; never assume it remains approved in a later task.

- Preserve pre-existing worktree changes unless the user identifies them as disposable.
- Do not switch branches, merge, rebase, rewrite history, commit, or push without explicit authorization.
- Do not use destructive recovery commands such as `git reset --hard` or discard user changes.
- Keep commits focused and use Conventional Commits when the user authorizes committing.
- Before handoff, review `git diff --check`, `git status --short`, and the complete diff including new files.

## Documentation requirements

Documentation is part of the feature contract:

- Update `README.md` when setup, capabilities, prerequisites, or top-level workflow changes.
- Update `docs/api.md` for every route, payload, validation, response, or status change.
- Update `docs/architecture.md` when responsibility, dependency, initialization, error, or configuration flow changes.
- Update `docs/development.md` when environment variables, Docker behavior, commands, debugging, or extension procedures change.
- Update `AGENTS.md` only when concise mandatory agent rules change.
- Update this guide when the broader engineering workflow or autonomous-agent operating model changes.

Never document planned behavior as if it exists. Verify example commands and keep Mermaid diagrams consistent with actual dependencies.

## Autonomous agent workflow

An AI agent should use this sequence:

1. Verify repository root, remote, approved branch, and worktree state.
2. Read `AGENTS.md`, this guide, and the code/tests/docs relevant to the request.
3. Restate constraints internally and identify observable contracts.
4. Inspect and reproduce before diagnosing.
5. Form a short implementation plan proportional to task size.
6. Modify only files required by confirmed findings.
7. Add tests that fail for the previous defect and pass for the corrected behavior when practical.
8. Run focused checks, then the full validation checklist.
9. Inspect Docker runtime state for infrastructure changes.
10. Review the final diff for scope, security, compatibility, generated files, and documentation accuracy.
11. Report changes, exact validation outcomes, limitations, and potential breaking behavior.
12. Stop before commit/push unless the user explicitly authorizes those operations.

When blocked, exhaust safe read-only diagnostics and in-scope alternatives. Do not bypass permissions, weaken tests, hide logs, invent successful output, or broaden the requested change to work around the blocker.

## Common mistakes to avoid

- Adding an endpoint mentioned only as a possible future feature.
- Changing `id_product` to `id` for stylistic consistency.
- Returning raw `error` values through Gin.
- Validating product business rules only in the controller.
- Dropping request contexts between layers.
- Preparing one-use SQL statements without closing them.
- Omitting `rows.Err()` after iteration.
- Introducing a global database handle or configuration singleton.
- Changing the PostgreSQL major version against an existing volume.
- Assuming initialization SQL reruns for an existing volume.
- Committing `.env` or using real-looking secrets in examples.
- Deleting volumes, files, or user changes to obtain a clean run.
- Claiming validation passed when a command did not execute successfully.
- Updating code without updating the corresponding API/development documentation.

## Definition of Done

A modification is ready for human review when:

- The confirmed requirement or defect is addressed in its owning layer.
- Public compatibility is preserved or clearly disclosed.
- Important success, validation, not-found, and dependency-error paths are tested.
- Go formatting, tidy, tests, vet, build, and whitespace checks pass.
- Compose configuration and build pass; relevant runtime services and logs are healthy.
- No secret, generated binary, local environment file, or unrelated edit is included.
- README and focused docs describe the final implementation accurately.
- The complete diff has been reviewed and the final worktree status is reported.
- No commit, push, merge, or history change has occurred without explicit user approval.

## Command reference

```bash
# Direct development
DB_PASSWORD='local-password' go run ./cmd

# Apply the baseline schema to a local database
psql -h localhost -U postgres -d postgres -f db/init.sql

# Go quality checks
gofmt -w .
go mod tidy
go test ./...
go test -cover ./...
go vet ./...
go build ./...

# Docker lifecycle and diagnostics
cp .env.example .env
docker compose config
docker compose up --build
docker compose ps
docker compose logs -f api database
docker compose down

# Git review
git diff --check
git status --short
git diff
```

Use commands exactly as the repository implements them. If a command requires an environment-specific cache or permission adjustment, report that adjustment rather than embedding it as a project requirement.
