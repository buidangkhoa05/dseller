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
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:28:00Z" }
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
- Picking up jobs left running by a server that stopped or crashed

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
- AC6: While a job's server is alive and can reach the database, no other runner takes that job, even if
  it runs longer than 90 seconds. A server that lost its claim cancels the handler, and cannot overwrite
  the result of the new run.
- AC7: A job still running when the shutdown time ends is run again after the restart, within the time in
  AC5. The interrupted run counts as an attempt.
- AC8: The rule that handlers must be safe to repeat is written in the code documentation where
  handlers are registered and in the [architecture](../../product/architecture.md).
- AC9: A job interrupted on its last attempt is not run again. It is recorded as failed, with the reason
  "interrupted".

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

- Round 1, SA to PO: set recovery to 90 seconds; asked for changes to AC6 and AC7 and a new AC9 for a job interrupted on its last attempt.
- Round 2, PO to SA: accepted; AC6 says the handler is cancelled, because Go cannot force it to stop.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
