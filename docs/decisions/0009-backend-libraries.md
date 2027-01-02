---
type: Decision
title: Backend libraries and API conventions
description: Standard-library routing, pgx, goose migrations per module, slog and one JSON error shape.
tags: [decision, tech-stack, backend]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T06:47:10Z" }
---

# Backend libraries and API conventions

Chosen while building the foundations of the [2027 delivery plan](../product/plan-2027.md). Not
yet reviewed by the developer.

## In use

- **Routing:** the standard library `net/http` mux. Enough for the routes DSeller needs.
- **Database:** `pgx` with explicit SQL, no ORM.
- **Migrations:** `goose` as a library. Each module embeds its SQL files, from a folder `migrations` next to its code,
  and calls `database.Migrate` with its own schema, which also holds its version table. PostgreSQL locks
  let several servers start at once.
  - Files are named `00001_create_job.sql`, and numbers go up by one per schema. goose refuses a late lower number.
  - A merged migration is never edited, because goose does not notice the change. Add a new file instead.
  - Each file runs in one transaction. Do not use `NO TRANSACTION` without a decision.
- **Logging:** `slog`, JSON to standard output. Query strings are not logged.
- **Errors:** every endpoint returns `{"error":{"code":"...","message":"..."}}`.
- **Health:** `/healthz` means the process is alive, `/readyz` that it reaches the database.
- **Tests:** tests needing PostgreSQL use the `integration` build tag, and each gets an empty
  database from `platform/database/dbtest`. Tests needing object storage use the same tag, and each gets a bucket of its own
  from `platform/storage/storagetest`.
- **API contract:** `apps/api/contract/openapi.yaml` is written first, and the Go and TypeScript types are
  generated from it; tools in [decision 0011](./0011-web-and-contract-tools.md).

## Proposed, added when first needed

- `sqlc` for typed queries, with the first catalog queries
- `excelize` for spreadsheets, with import
