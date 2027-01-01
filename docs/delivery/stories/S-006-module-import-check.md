---
type: Story
title: "S-006: module rules are checked automatically"
description: A forbidden import between backend modules fails the checks instead of depending on a reviewer.
tags: [delivery, e01]
status: draft
x-dseller-state: testing
x-dseller-epic: E01
x-dseller-depends-on: []
x-dseller-branch: "story/s-006-module-import-check"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T21:51:58Z" }
---

# S-006: module rules are checked automatically

## Progress
- [x] PO: goal, scope and criteria written
- [x] SA: design and edge cases written
- [x] PO and SA agreed
- [x] Dev: analysed, questions answered, approach confirmed by SA
- [x] Dev: implemented, checks pass
- [x] SA: one full code review done, required changes fixed, approved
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
- Marketplace-neutral modules (every module except `marketplace`; today catalog, importer, checker,
  pricing and exporter) do not import a marketplace package

To keep both rules from being bypassed through a helper package, only modules and `cmd/server` may import
a module. For modules other than `marketplace` this is slightly stricter than the architecture text. It is
the only addition, and the architecture page records it as part of this story.

Out: any other new architecture rule, checking SQL for access to another module's tables, other linters or
style rules, rules for the web app.

## Acceptance criteria
- AC1: A package in `internal/platform`, or any other package outside `internal/modules` and `cmd/server`,
  that imports any package in `internal/modules` makes the check fail.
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

One Go test reads the import lines of every `.go` file in `apps/api` and compares them with two rules. It uses
only the standard library, and runs with the other backend tests: `pnpm test` (in the container) and the
existing CI step. No script, workflow or dependency changes.

**Files**, in `apps/api/internal/architecture/`, with nothing but test code: `imports_test.go` holds the rules, the
check and the test on the real code; `imports_cases_test.go` holds the in-memory tests and their helpers.

**Rules**, each a target and a reason. Only the target itself, with its subfolders, and the folder `cmd/server`,
without its subfolders, may import a target:

| Target | Who may import it |
|---|---|
| `internal/modules` and below | `internal/modules` and below, exactly `cmd/server` |
| `internal/modules/marketplace` and below | `internal/modules/marketplace` and below, exactly `cmd/server` |

- **No list of modules (AC7).** Every module except `marketplace` counts as neutral, as the architecture says
  ("no other module imports it"). A new module is covered from its first file.
- **Direct imports are enough.** Anything outside these lists that imports a module or `marketplace` fails too, such
  as a helper package `internal/shared`. So there is no allowed package to go through: modules may not pass
  `marketplace` on, and Go refuses to import `cmd/server` because it is a program. A package below it, such as
  `cmd/server/wiring`, can be imported, so it may not import a module.
- **All files (AC3).** The files are parsed, not built, so test files and every build tag, operating system and
  `testdata` folder are included. `go list` sees one combination of tags at a time.
- **Message (AC4).** `file:line:column: <importing package> imports <forbidden package>: <rule>`. All violations are
  shown at once. A violation of both rules gives two messages.
- **Never silently off.** The module path is read from `go.mod`; only the plain form `module <path>` is accepted, and
  anything else is an error. The test on the real code also fails when the folder of a rule's target does not exist.
- **Proof that it fails.** The check takes an `fs.FS`. The real test passes `os.DirFS("../..")`; the other tests pass
  small in-memory trees (`fstest.MapFS`). No forbidden import exists on disk, so `go vet`, SonarQube and the real
  check never see one.
- **Cached results.** Go records the files and folders a test opens inside the module. Tried in the container on a
  Windows folder: adding, changing or removing a file after a cached pass ran the check again.

**Pattern:** none; a table of two rules and plain functions.

**Refused:** `depguard` with golangci-lint (a new tool and configuration for two rules), `go-arch-lint` (a new tool and
a configuration file of components to maintain), `go list` (one tag combination at a time).

**Risk:** a second program, such as `cmd/worker`, or a package below `cmd/server` that needs modules fails until the
rules are changed on purpose.

### Tasks
- [x] T1: the check with its in-memory tests and the test on the real code
- [x] T2: say in the architecture page, the local environment page and the log that the rules are checked

## Edge cases
- EC1: a module that did not exist before, and a package deep inside a module, import `marketplace`: fails, with no
  list changed.
- EC2: a forbidden import in `_test.go`, in a file for another operating system, or behind any build tag, also
  `ignore`: fails.
- EC3: import with an alias, `_`, `.` or backquotes: fails. The same text in a comment or string: passes.
- EC4: similar names. `catalog` importing `internal/modules/marketplacefoo` passes; `marketplacefoo` importing
  `marketplace` fails, and so does `internal/platformfoo` importing a module.
- EC5: a package outside `platform`, `modules` and `cmd/server`, or one below `cmd/server`, imports a module: fails, so
  it cannot be a way around.
- EC6: allowed imports pass: `cmd/server` to every module, one module to another, inside `marketplace`, a module to
  `platform`, and another repository with the same folder names.
- EC7: several violations in several files: all are reported in one run.
- EC8: a `.go` file with unreadable import lines, a `go.mod` that is missing or has no plain `module <path>` line (none,
  quoted or in a block), or a rule whose target folder does not exist: fails with the reason, and never passes
  silently. A `go.mod` with Windows line endings works.
- EC9: after a pass reported as `(cached)`, a forbidden import is added to an existing file or a new folder: the next
  run fails. After it is removed, the next run passes.

## Implementation notes

- **Changed:** two new files in `apps/api/internal/architecture/`, built as designed, and the docs:
  `imports_test.go` and, since R1, `imports_cases_test.go`.
- **Run it:** `pnpm test`, or only this check:
  `docker compose run --rm --no-deps api go test ./internal/architecture`.
- **Adding a rule:** add a target and a reason to `rules`.
- **For QA:**
  - Plant forbidden imports in a copy, never in the repository.
  - For EC9, wait about 3 seconds after changing files and run until the result says `(cached)`.
  - A `module` line with a comment behind it is also refused, although Go accepts it. The check then fails; it does
    not pass silently.

## SA review

- **Approved:** `94b2b85f5a1724414bdfb48fae39b08255707038`, after R1.
- **Full review of:** `41e0f1e980b7b48c19387f550df7d5b285938f95`, with the code in `19bb969`. The check matches the
  design, and its rules and messages are right.
- **Tried in a container, on a copy:**
  - Real violations in `platform`, directly in `internal/` and below `cmd/server` were reported in one run; the same
    import in `cmd/server` passed. A renamed `marketplace` folder failed.
  - An escaped import path and a linked file were caught. Relative paths, `..`, double slashes and other letter case
    are not seen by the check, but Go refuses to build them.
  - Seven deliberate faults in the check each made its tests fail.
- **Required changes and result:**
  - R1, fixed in `94b2b85`: `imports_test.go` had 477 lines, and the rules and the check sat between and below the test tables.
    Split it as described in the design, moving code only. The SA's brief had asked for one file.
    Compared line by line: only the header of the second file is new, and the same 43 tests pass.
- **Optional remarks left open:** none.
- **Known limits, accepted:** two ways around the check work, and both are deliberate and visible in a pull request: a
  symbolic link to a folder outside `apps/api`, and a second Go module outside `apps/api` added with `replace` in
  `go.mod`.
- **For the owner to look at:** the new rule in the [architecture](../../product/architecture.md): only modules and
  `cmd/server` may import a module.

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
- Round 3, SA to PO: design written. Asked: may only modules and `cmd/server` import a module?
- Round 3, PO to SA: agreed, yes. It closes the way from `platform` to a module through a helper package. Scope and
  AC1 now say so; the design is confirmed unchanged.
- Dev to SA, before the build: a package below `cmd/server` could pass a module on; the check could also go silent after a renamed folder or an unusual `go.mod`.
- SA to Dev: yes to all three. Only the folder `cmd/server` itself may import modules, a missing target folder fails, and
  only the plain `module` line is accepted. Design, EC5 and EC8 corrected; Dev may build.
