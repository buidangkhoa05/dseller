---
type: Decision
title: Backend libraries and API conventions
description: Standard-library routing, pgx, goose migrations per module, slog and one JSON error shape.
tags: [decision, tech-stack, backend]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:25:48Z" }
---

# Backend libraries and API conventions

Chosen while building the foundations of the [2027 delivery plan](../product/plan-2027.md). Not
yet reviewed by the developer.

## In use

- **Routing:** the standard library `net/http` mux. Enough for the routes DSeller needs.
- **Database:** `pgx` with explicit SQL, no ORM.
- **Migrations:** `goose` as a library. Each module embeds its SQL files and calls
  `database.Migrate` with its own schema, which also holds its version table. A PostgreSQL lock
  lets several servers start at once.
- **Logging:** `slog`, JSON to standard output. Query strings are not logged.
- **Errors:** every endpoint returns `{"error":{"code":"...","message":"..."}}`.
- **Health:** `/healthz` means the process is alive, `/readyz` that it reaches the database.
- **Tests:** tests needing PostgreSQL use the `integration` build tag, and each gets an empty
  database from `platform/database/dbtest`.

## Proposed, added when first needed

- `sqlc` for typed queries, with the first catalog queries
- An OpenAPI contract with generated Go and TypeScript types, with the web shell; tools in
  [decision 0011](./0011-web-and-contract-tools.md)
- `excelize` for spreadsheets, with import
