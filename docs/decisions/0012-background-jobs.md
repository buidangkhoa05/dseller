---
type: Decision
title: Background jobs
description: A small job runner of our own on PostgreSQL instead of the River library.
tags: [decision, backend, jobs]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T23:06:51Z" }
sources:
  - id: river-config
    resource: https://github.com/riverqueue/river/blob/v0.51.3/client.go
    title: River v0.51.3, settings of the client
  - id: river-pro-rescue
    resource: https://brandur.org/atoms/hdoighk
    title: Active job rescue in River Pro
---

# Background jobs

Chosen by the SA while designing [S-007](../delivery/stories/S-007-startup-migrations-and-jobs.md). Not yet
reviewed by the developer. The code is in `apps/api/internal/platform/jobs`.

- Jobs are rows in `jobs.job`, owned by `platform`. Workers in the server claim them with
  `FOR UPDATE SKIP LOCKED` and mark them as running. They look for work every second.
- A job is added in the caller's transaction, so it exists only if the caller's change does.
- Error texts are kept in the table and never logged, because they can contain seller data.

## Why not River

[River](https://github.com/riverqueue/river) is the closest library: Go, pgx, and adding jobs inside a transaction.

- [S-008](../delivery/stories/S-008-job-retry-and-recovery.md) needs a job back within 90 seconds after a crash, while longer jobs
  of a living server are left alone. River decides by running time only, 1 hour by default, and a shorter
  time also repeats jobs that still work.[^river-config] Recovery by heartbeat is in the paid River Pro.[^river-pro-rescue]
- It brings its own tables and migrations next to goose, and more dependencies.
- What DSeller needs is one table and a few small files.

Look again when priorities, scheduled jobs, limits per shop or a screen for jobs are needed.

[^river-config]: River v0.51.3, settings of the client
[^river-pro-rescue]: Active job rescue in River Pro
