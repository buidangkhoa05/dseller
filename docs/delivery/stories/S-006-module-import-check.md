---
type: Story
title: "S-006: module rules are checked automatically"
description: A forbidden import between backend modules fails the checks instead of depending on a reviewer.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: []
x-dseller-branch: ""
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:07:00Z" }
---

# S-006: module rules are checked automatically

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
Several agents can build modules without slowly breaking the
[module rules](../../product/architecture.md). The Go compiler already blocks import cycles and
imports of another module's `internal/` folder; this story covers the rules it does not check.

## Scope
In: an automated check, run locally and in CI, for these existing rules:
- `internal/platform` never imports a module
- Marketplace-neutral modules (catalog, importer, checker, pricing, exporter) do not import a
  marketplace package

Out: new architecture rules, checking SQL for access to another module's tables, other linters or
style rules, rules for the web app.

## Acceptance criteria
- AC1: A package in `internal/platform` that imports any package in `internal/modules` makes the check
  fail.
- AC2: A marketplace-neutral module that imports a package in `internal/modules/marketplace` makes the
  check fail.
- AC3: The check also covers test files and files with the `integration` build tag.
- AC4: The failure message names the importing package, the forbidden import and the rule.
- AC5: The current code passes, and `cmd/server` may import every module.
- AC6: The check runs in CI on each pull request, and through `pnpm lint` or `pnpm test` on the owner's
  Windows computer without running a locally built program on the host.
- AC7: A new module is covered without anyone having to add it to a list; if that is not possible, a
  module missing from the list makes the check fail.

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

- Round 1, SA to PO: agreed; only `cmd/server` connects `marketplace` to other modules.
- Round 2, PO to SA: agreed, no change.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
