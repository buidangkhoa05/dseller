---
type: Story
title: "S-004: one API contract for Go and TypeScript"
description: The API is described once, and the Go and TypeScript types are generated from it and kept in step by CI.
tags: [delivery, e01]
status: draft
x-dseller-state: ready
x-dseller-epic: E01
x-dseller-depends-on: []
x-dseller-branch: ""
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:28:00Z" }
---

# S-004: one API contract for Go and TypeScript

## Progress
- [x] PO: goal, scope and criteria written
- [x] SA: design and edge cases written
- [x] PO and SA agreed
- [ ] Dev: analysed, questions answered, approach confirmed by SA
- [ ] Dev: implemented, checks pass
- [ ] SA: one full code review done, required changes fixed, approved
- [ ] QA: all criteria and edge cases pass
- [ ] PO: accepted
- [ ] Lead: checks rerun, branch pushed, pull request opened
- [ ] CI passed

## Goal
The backend and the web app cannot disagree about the API. Agents working on catalog, import and
screens in parallel can start from the contract before the other side is built.

## Scope
In:
- One OpenAPI file that describes what exists today: `/healthz`, `/readyz` and the shared error shape
- Go and TypeScript types generated from it with one command
- A CI check that the generated files match the contract

Out: catalog or any other new endpoint (E10), published API documentation, API versioning, using the
client in a screen (S-005).

## Acceptance criteria
- AC1: One OpenAPI file describes `/healthz`, `/readyz` with its 200 and 503 answers, and the error
  shape of [decision 0009](../../decisions/0009-backend-libraries.md). It passes an OpenAPI validator.
- AC2: One documented command from the repository root regenerates the Go and the TypeScript types. It
  works on the owner's Windows computer without running a locally built program on the host.
- AC3: Running that command twice without changing the contract leaves no changed file.
- AC4: CI fails when the contract was changed but the generated files were not, and when a generated
  file was edited by hand.
- AC5: The existing endpoints answer exactly as before; the current route tests pass unchanged.
- AC6: An automated test fails when the body or status of `/healthz` or `/readyz` no longer matches the
  contract, or when an unknown path no longer answers 404 with the contract's error shape.
- AC7: [Decision 0011](../../decisions/0011-web-and-contract-tools.md) lists the contract and the chosen
  generators as in use.

## Technical design
Contract first: one OpenAPI file is the source, and both sides get **types only**. Tools are in
[decision 0011](../../decisions/0011-web-and-contract-tools.md). Routing stays in `net/http`.

**What the SA tried** on 2027-01-01, outside the repository, with a draft of this contract: both
generators ran, each twice with identical output. The Go one ran in the `golang:1.26` container and did
not touch `go.mod`. The TypeScript one ran in Node on the owner's computer. The response check accepted
correct answers and refused a renamed field, an extra field and an undeclared status. Not tried: the
combined command and the CI step.

| File | Change |
|---|---|
| `apps/api/contract/openapi.yaml` | The contract, OpenAPI 3.0.3. It is inside `apps/api` because the Go container sees only that folder |
| `apps/api/contract/oapi-codegen.yaml` | Models only, `skip-prune`, `always-prefix-enum-values` |
| `apps/api/internal/platform/contract/contract.gen.go` | Generated Go types |
| `apps/web/openapi-ts.config.ts`, `apps/web/src/lib/api/generated/` | Only the `@hey-api/typescript` plugin; generated types |
| `apps/api/internal/platform/httpserver/` | `errorBody`, `errorDetail` and the health map replaced by the generated types; new `contract_test.go` |
| `package.json` files | `contract:generate` at the root runs the `generate` script of each application |
| `.gitattributes` | LF for the contract and generated files, because Git on Windows converts line endings |
| `quality.yml`, `sonar-project.properties`, `eslint.config.mjs` | CI step; generated files left out of analysis, coverage and lint |

- **Operations:** `getHealth` (200) and `getReadiness` (200, 503). **Schemas:** `HealthStatus` with `status`
  only `ok`, `ErrorResponse`, and `ErrorDetail` with `code` and `message`. All fields are required and
  `additionalProperties` is false, so an extra field is found too.
- **Go command:** `docker compose run --rm --no-deps api go run
  github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 ...`. The fixed version is in the script.
- **Contract test:** `kin-openapi`, used only in tests, loads and validates the file (AC1), then checks the real
  answers of `httpserver.New`. An unknown path is not an operation, so its body is checked against
  `ErrorResponse` and its status against 404.
- **CI step:** run `pnpm contract:generate`, then fail if `git status --porcelain` is not empty. `git diff`
  alone would miss a new file.
- **Why no generated web client:** it adds about 2,000 lines to this repository, and some fail our lint.
  S-005 writes one small function on top of the types.
- **Why not `openapi-typescript`:** npm marks it deprecated, without further security fixes.

Risks: `@hey-api/openapi-ts` is below version 1, so pin it exactly; only types depend on it. All modules
will share one contract file and one Go package, so one agent at a time changes them, as the
[plan](../../product/plan-2027.md) already says.

### Tasks
- [ ] T1: add the contract file and the test that validates it and the current answers (commit 1)
- [ ] T2: generate the Go types and use them in `httpserver`, with `server_test.go` unchanged (commit 2)
- [ ] T3: generate the TypeScript types and add the root command (commit 3)
- [ ] T4: add the CI check and the SonarQube and lint exclusions (commit 4)
- [ ] T5: move the tools to "in use" in decision 0011, and document the command (commit 5)

## Edge cases
- EC1: The contract is not valid OpenAPI, or refers to a schema that does not exist: the test fails.
- EC2: A field is renamed, added or removed in an answer but not in the contract: the contract test fails.
- EC3: `/readyz` with the database down gives the 503 shape, and no database detail in the message.
- EC4: The contract gets a new schema and the files are not regenerated: CI fails. The same for a schema
  that no operation uses yet.
- EC5: A generated file is edited, deleted or added by hand: CI fails.
- EC6: Generating on Windows and on Linux gives no Git change, also with `core.autocrlf` on.
- EC7: Docker is not running: the command fails with an error and does not report success.
- EC8: One generator fails: the root command fails.
- EC9: `POST /healthz` still answers 404 with the error shape, as today.
- EC10: Two enums with the same value, such as `ok`, do not clash in the Go package.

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

- Round 1, SA to PO: agreed on `/readyz` as first call; AC7 must name decision 0011; design written.
- Round 2, PO to SA: accepted; clarified AC6 (unknown path answers 404 in the contract's error shape).
- Round 2, SA to PO: all answers and the design confirmed; ready to build.
