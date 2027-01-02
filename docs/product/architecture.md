---
type: Architecture
title: DSeller technical approach
description: Modular monolith structure, module boundaries and phase 1 build order.
tags: [architecture, tech]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T10:27:03Z" }
---

# DSeller technical approach

The [stack](../decisions/0002-tech-stack.md) and the
[modular monolith](../decisions/0004-modular-monolith.md) are decided. The details below are a
proposal.

## Applications

- A Next.js frontend in `apps/web/`, calling the backend over HTTP.
- One Go backend in `apps/api/` that holds all business logic.
- One PostgreSQL database.
- S3-compatible [object storage](../decisions/0007-object-storage.md) for images.

## Backend layout

```text
apps/api/
  cmd/server/            wires the modules together and starts the program
  internal/
    modules/
      catalog/           master products, variations, images
      importer/          reads Excel and CSV files
      checker/           pre-publish rule checks
      pricing/           fee tables and minimum price
      exporter/          writes bulk-upload files
      marketplace/       one package each for shopee and tiktokshop
    platform/            database, file storage, HTTP, jobs, logging, config
```

Later modules: `identity` in phase 1 (invite-only login), `billing` in phase 2, `publishing` in
phase 3.

## Module rules

- Other modules use only a module's public package. Its implementation sits in the module's own
  `internal/` folder, so the Go compiler blocks outside imports.
- Each module owns its tables, in its own PostgreSQL schema. No module reads or joins another's
  tables. `platform` owns schemas for shared services in the same way, such as the job table.
- Modules call each other through small interfaces, with no message broker.
- Dependencies point one way, with no cycles. `platform` never imports a module.
- Only modules and `cmd/server` may import a module. Packages below `cmd/server` are not included, because
  other packages could import them and reach a module that way.
- `marketplace` holds what differs per marketplace; the other modules stay marketplace-neutral. No
  other module imports it: each defines the interface it needs, and `cmd/server` passes in the
  marketplace implementation.

A Go test in `apps/api/internal/architecture` checks who imports modules and `marketplace`, on every `pnpm test`
and in CI.

## Data and jobs

- A JSONB column holds attributes that differ by marketplace and category.
- Each schema's owner keeps its SQL files in a folder `migrations` next to its code. The server applies the pending
  ones when it starts, before it listens: `migrate` in `cmd/server` calls each owner in order.
- Background jobs run in the same program, from a job table in PostgreSQL. `platform/jobs` owns the table and runs the
  jobs. A module adds a job in its own transaction and provides the function that handles it; `cmd/server` passes these
  functions to the runner. Two workers look for work every second. See [background jobs](../decisions/0012-background-jobs.md).
- A failed job is tried again after 30 seconds and after 5 minutes, 3 attempts in all, unless its handler marks the error as
  permanent. When a server stops or crashes during a job, another one takes the job over about a minute later.
- **Handlers must be safe to repeat.** A job can run more than once, also after it did all its work, and two runs can overlap for a
  short time. So a handler must reach the same end each time, for example by writing its result in one transaction under a key
  from the job's data, such as the ID of the import.
- After a stop request, open requests and running jobs share 6 seconds to finish. The whole stop takes up to 9 seconds,
  so whatever runs the server must allow at least 15, set explicitly: the default can be much shorter.

## Files

- `platform/storage` saves, reads and deletes files in [object storage](../decisions/0007-object-storage.md), each as a whole and at most
  16 MiB. That is a technical limit, not a rule for images. The server does not use it yet.
- **The module that stores a file chooses its key** and keeps it in its own table with the shop. The key starts with the module's name and ends
  with a random part, such as `catalog/images/<random>`. It never contains text from a seller or a request.
- Storage knows no shops. The module checks that the shop owns the file before it asks for it.
- After a failed save the file may still be stored. The module treats it as not saved and uses a new key for the next try.
- Silence of the storage server ends an operation within 10 seconds, and every operation ends after 30. Nothing is tried again by itself.
- The server needs the storage settings to start, but not storage itself. `/readyz` says nothing about storage.

### Images

The catalog module checks every image before it stores it, in `modules/catalog/internal/images`. No endpoint uses this yet.

- **Accepted:** JPEG and PNG up to 10,000,000 bytes and 40 million pixels. These are DSeller's own safety limits in `limits.go`, not marketplace rules.
- **Checked:** size, type by content, header, number of pixels, and then a complete decoding, which finds files that are cut off or broken. The first failure
  gives one of four fixed codes. The sender's file name and type do not count.
- **Not checked:** hidden content, such as EXIF data or bytes after the image, and most damage inside a JPEG. The file is stored unchanged, so no link to it may
  be given out before images are encoded again.
- **One `Uploader` for each server:** it decodes two images at a time, and the others wait. Decoding ends after 15 seconds, because a small hostile JPEG can
  keep a processor busy for minutes.
- **Memory:** two of the worst images need 1.9 GB together. Plan 2.5 GB (2,500,000,000 bytes) for each server process with at most 20 more uploads waiting, or
  decode one image at a time.
- **Memory limit:** `cmd/server` tells Go at its start to keep the whole process near 2.2 GB, in `memory.go`. Otherwise Go keeps free memory, and the process can
  need more than 2.5 GB. It is a target, not a wall: what is really in use can go over it.
- **To change the limit,** set the variable `GOMEMLIMIT`, for example to `3GiB`; the server then keeps that value. `GOMEMLIMIT=off` does not switch it off, because Go
  reports that like no limit at all, and the server sets its own. A very high value does, such as `1TiB`.

## Phase 1 build order

1. Get the marketplaces' bulk-upload templates
2. Data model, based on their real columns
3. Import
4. Pre-publish checks
5. Price calculation
6. Export
