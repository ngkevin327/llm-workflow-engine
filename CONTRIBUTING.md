# Contributing

## Prerequisites

- Go 1.17+
- Docker (for Postgres and Temporal dev stack)
- Make

## Local setup

1. Copy `.env.example` to `.env` and adjust `DATABASE_URL`.
2. Start dependencies: `docker-compose up -d`
3. Run API: `go run ./cmd/api`
4. Run worker (after Temporal is up): `go run ./cmd/worker`

## Temporal dev

Use `scripts/temporal-dev.sh` to bootstrap a local Temporal server.

## Tests

```bash
go test ./...
```

## Lint

```bash
golangci-lint run
```

## Commits

- Use conventional prefixes: feat, fix, improve, refactor, add, update, document, tune
- Keep changes focused; prefer small reviewable commits
