---
type: Story
title: "S-011: two worktrees run side by side"
description: Agents in separate git worktrees can run and test DSeller at the same time without disturbing each other.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: [S-005, S-009]
x-dseller-branch: "story/s-011-parallel-worktrees"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:28:00Z" }
---

# S-011: two worktrees run side by side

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
The [delivery plan](../../product/plan-2027.md) expects up to three agents in parallel, one worktree
each. Today every checkout uses the same fixed ports, so the second one cannot start.

## Scope
In:
- Different local ports per worktree for the web app, browser tests, API, PostgreSQL and storage
- Separate containers and data per worktree
- Instructions in the [local environment page](../../development/local-environment.md)

Out: changing the team workflow to run agents in parallel (an owner decision), creating worktrees
automatically, CI changes, production ports.

## Acceptance criteria
- AC1: With nothing configured, the main checkout uses the same addresses as today: API 8080,
  PostgreSQL 5433, storage 9000 and 9001, and web 3000.
- AC2: Three worktrees, set up as documented, run `pnpm dev` and `pnpm storage:up` at the same time
  without a port or container name conflict.
- AC3: In each worktree the web app shows the service as available through its own API: stopping the API
  of one worktree changes the status only there.
- AC4: `pnpm test` and the browser tests pass in two worktrees when started at the same time.
- AC5: A row written to PostgreSQL or a file written to storage in one worktree is not visible in
  another, and `pnpm db:down` in one does not stop the containers of another.
- AC6: In every worktree, all services are reachable from this computer only.
- AC7: The set-up takes at most one documented step per worktree, and the settings it makes are not
  committed to git.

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

- Round 1, SA to PO: asked AC6 to say reachable from this computer only.
- Round 2, PO to SA: accepted; the browser test port is in scope.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
