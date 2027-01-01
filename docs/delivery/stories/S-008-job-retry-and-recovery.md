---
type: Story
title: "S-008: jobs survive errors and restarts"
description: A background job is tried again after a temporary error and is not lost when the server stops.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: [S-007]
x-dseller-branch: ""
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T22:33:47Z" }
---

# S-008: jobs survive errors and restarts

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
A short database or storage problem, a deployment or a crash does not lose a seller's import, and a
job that can never succeed does not run forever.

## Scope
In:
- Trying a failed job again, up to a limit, with a growing wait
- Letting a handler say that trying again is useless, for example for a damaged file
- Picking up jobs left running by a server that stopped or crashed, also those left by the S-007 version
- Picking up jobs whose claim or result was lost, for example because the database was away

Out: a screen or command to restart failed jobs, alerts (E17), deleting old jobs, guaranteeing that a
handler's effects happen only once. A job can run again after a crash, so each handler must be safe to
repeat; this must be written down for later stories.

## Acceptance criteria
- AC1: A job that fails once and then succeeds is recorded as succeeded after two attempts.
- AC2: A job that always fails is tried 3 times by default, then recorded as failed for good with its
  last error, and is not run again.
- AC3: The wait before the third attempt is longer than the wait before the second, and other waiting
  jobs run in the meantime.
- AC4: An error that the handler marks as permanent is not tried again.
- AC5: When the server process is killed while a job runs, a running server takes the job over without
  manual work, at most 90 seconds after the kill. If no server is running by then, the job is taken over
  when one starts. The interrupted run counts as an attempt.
- AC6: While a job's handler runs and its server is alive and can reach the database, no other runner takes
  that job, even if it runs longer than 90 seconds. A server that lost its claim cancels the handler, and cannot overwrite
  the result of the new run.
- AC7: A job still running when the shutdown time ends is run again after the restart, within the time in
  AC5. The interrupted run counts as an attempt.
- AC8: The rule that handlers must be safe to repeat is written in the code documentation where
  handlers are registered and in the [architecture](../../product/architecture.md).
- AC9: A job interrupted on its last attempt is not run again. It is recorded as failed, with the reason
  "interrupted".
- AC10: When a claim or a result is lost while the server lives, for example because the database was away, the
  job does not stay running. At most 90 seconds after the loss, or after the database is back if that is later,
  and without a server restart, one of these happens: the real result is recorded, the job is taken again by a
  free worker, or, after its last attempt, it is recorded as failed as in AC9. Every claim counts as an attempt,
  also when the handler never started.
- AC11: A job whose type has no handler is tried again like any other failed job, so that a newer server can
  run it. After the last attempt it is recorded as failed, with the reason from S-007 AC8.

## Technical design
(SA)

Notes from [S-007](./S-007-startup-migrations-and-jobs.md), for this design:
- S-007 leaves a job `running` when its server is killed, when the shutdown time of 6 seconds ends, and when a
  claim or result is lost. Such rows have no claim data, and must be picked up too.
- During a deployment an old server can take a job of a type that only the new one knows (AC11). Say how long the
  waits before the attempts are together, and whether that is enough for old and new servers running side by side.
- A handler that ends the server, for example by a panic in its own goroutine, stops after the last attempt (AC9).
  Other jobs that ran on that server lose an attempt too.
- There is no time limit for a job. AC6 protects a handler that never ends, so two of them stop all jobs of that server.
  Handlers must respect their context and limit their external calls.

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

- Round 1, SA to PO: set recovery to 90 seconds; asked for changes to AC6 and AC7 and a new AC9 for a job interrupted on its last attempt.
- Round 2, PO to SA: accepted; AC6 says the handler is cancelled, because Go cannot force it to stop.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
- From the S-007 design, PO to SA: added AC10 (a result that could not be recorded) and AC11 (unknown job type), and limited AC6 to the time the handler runs. The SA confirms them in the S-008 design.
- From the S-007 design, SA: S-008 must be released before the first real job type, because a server with the S-007 version does not respect claims or waiting times. The current order ensures this.
- From QA's check of the S-007 design, PO to SA: accepted; AC10 and the scope now also cover a lost claim and a result lost for another reason, such as busy connections.
