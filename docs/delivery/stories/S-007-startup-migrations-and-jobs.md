---
type: Story
title: "S-007: migrations at startup and background jobs"
description: The server prepares its own database when it starts and can run work in the background.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: []
x-dseller-branch: ""
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:28:00Z" }
---

# S-007: migrations at startup and background jobs

## Progress
- [x] PO: goal, scope and criteria written
- [ ] SA: design and edge cases written
- [ ] PO and SA agreed
- [ ] Dev: analysed, questions answered, approach confirmed by SA
- [ ] Dev: implemented, checks pass
- [ ] SA: one full code review done, required changes fixed, approved
- [ ] QA: all criteria and edge cases pass
- [ ] PO: accepted
- [ ] Lead: checks rerun, branch pushed, pull request opened
- [ ] CI passed

## Goal
Long work, such as reading a large import file, can run without keeping the seller waiting on a
request. It also proves the first real migration: `database.Migrate` exists and is tested, but the
server never calls it and no migration file exists yet.

## Scope
In:
- The server applies pending migrations when it starts
- Schema creation made safe when several servers start at once; today it happens before the migration
  lock is taken
- A job table in PostgreSQL, owned by the platform, as its first migration
- Adding a job, and a runner inside the server that runs it and records the result

Out: retry and recovery after a crash (S-008), real job types (E12 and later), scheduled or repeating
jobs, priorities, a screen or endpoint for jobs, progress percentages, undoing migrations.

## Acceptance criteria
- AC1: Starting the server on an empty database creates the job table. Starting it again changes
  nothing and succeeds.
- AC2: Two servers started at the same moment on an empty database both start, and each migration is
  applied once.
- AC3: When a migration fails, the server does not start listening, and stops with an error that names
  the schema.
- AC4: A job added with a type and data is run by the handler registered for that type, receives the
  same data, and is then recorded as succeeded with its finish time.
- AC5: A job added inside a database transaction that is rolled back never runs.
- AC6: With two runners and 100 waiting jobs, each job's handler is called exactly once.
- AC7: A handler that returns an error or panics gets its job recorded as failed with the error. The
  server keeps running and continues with the next job.
- AC8: A job whose type has no handler is recorded as failed with a clear reason.
- AC9: When the server is asked to stop, it takes no new job, and a running job that finishes within
  the shutdown time is recorded with its real result.
- AC10: Logs show the type, ID, result and duration of each job, but not its data.

## Technical design
(SA)

### Tasks
- [ ] T1: ...

## Edge cases
(SA and QA)
- EC1: ...

## Implementation notes
(Dev)

## SA review
(SA)
- Commit reviewed:
- Required changes and result:
- Optional remarks left open:
- For the owner to look at:

## Test results
(QA)

| ID | Result | Evidence |
|---|---|---|

## Bugs
(QA)

| ID | Severity | Steps, expected, actual | State |
|---|---|---|---|

## Discussion

- Round 1, SA to PO: agreed; asked to add safe schema creation when several servers start at once.
- Round 2, PO to SA: accepted; safe schema creation is in scope.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
