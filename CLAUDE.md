# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

A Gin + GORM REST API (Go 1.23) backing a home-management app. It tracks household
`Items` (organized by `Room`, with `Comments`) and shared `Transactions` (categorized
and split between `Owners`). Postgres is the only datastore. The server binds to
`0.0.0.0:3001`.

## Commands

```bash
go run .                # run the server locally (loads .env)
go build -o our-home-server .
go test ./...           # run all tests
go test ./routers/      # test a single package
go test ./routers/ -run TestTransactionValidation   # single test
go test ./routers/ -run TestTransactionValidation/addTransaction_with_malformed_body  # single subtest
```

Tests do not require a database (see Testing below), so `go test ./...` runs anywhere.
Running the server *does* require a reachable Postgres configured via `.env`.

## Architecture

Two-layer structure; there is no service layer between them.

- **`routers/`** — Gin HTTP handlers. Each resource has an `InitXxxRouter(r *gin.Engine)`
  that registers a `/api/<resource>` route group, called from `main.go`. Handlers parse
  path params / bind JSON, call the matching `db` function, and respond with
  `c.IndentedJSON`. Response bodies are wrapped in a `gin.H` keyed by the resource name
  (e.g. `{"transactions": [...]}`, `{"transactionId": "..."}`). Errors return a
  `{"message": "..."}` object.
- **`db/`** — Data layer. Each `*Repository.go` file defines a GORM model struct *and* its
  free functions (`GetX`, `AddX`, `UpdateX`, `DeleteX`). There is no repository interface
  or struct — functions operate on a single unexported package-level `db *gorm.DB` set up
  in `InitPostgresDb` (`db/db.go`). Models carry both `json` and `gorm` struct tags; IDs
  are `uuid.UUID` primary keys assigned in code (`uuid.New()`), not by the DB.

### Startup sequence (`db.InitPostgresDb`)

1. Load `.env` (skipped if `ENVIRONMENT=production`, where vars come from the container env).
2. Open the Postgres connection from `DB_HOST/PORT/USER/NAME/PASSWORD`.
3. `SetupJoinTable(&Transaction{}, "Owners", &TransactionOwner{})` — **must run before
   migrations** so the many-to-many join table is created with the correct schema.
4. `RunMigrations` then `Seed`.

### Migrations (`db/migrate.go`)

Uses `gormigrate`. `InitSchema` defines the baseline `AutoMigrate` of all models, run once
on a fresh DB (or recorded as baseline on an existing one). Add incremental schema changes
as new entries in the migration slice — do not edit the baseline for changes to existing
production databases.

### Seeding (`db/seed.go`)

`Seed` runs on every startup and is idempotent — it matches reference rows (`Owners`,
`Rooms`, `TransactionCategories`) by name via `FirstOrCreate`, inserting only missing ones.
To add reference data, append to the relevant slice in `seed.go`.

### Transaction ↔ Owner relationship

Many-to-many via the `transaction_owners` join table. The `Transaction` repository
`Omit("Owners")` on create/update so links are managed explicitly through
`transactionOwnerRepository.go` (`SetTransactionOwners` replaces all links in a single DB
transaction). Reads use `Preload("Owners")` / `Preload("TransactionCategory")`.

## Testing

Tests live in `routers/` and exercise route registration and the validation/error paths
that return **before** any `db` call (invalid UUIDs, malformed JSON, invalid enum values).
`helpers_test.go` provides `newRouter`, `performRequest`, and `hasRoute`; tests build a bare
`gin.New()` engine in `TestMode`, so they never touch the database. When adding handlers,
keep input validation ahead of the `db` call so it stays unit-testable.

## Deployment

Push to `main` triggers `.github/workflows/build.yml` on a **self-hosted** runner: it runs
`go test ./...`, builds the Docker image, and replaces the running `our-home-server`
container. DB credentials are injected as env vars from GitHub secrets with
`ENVIRONMENT=production`.
