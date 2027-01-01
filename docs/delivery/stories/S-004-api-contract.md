---
type: Story
title: "S-004: one API contract for Go and TypeScript"
description: The API is described once, and the Go and TypeScript types are generated from it and kept in step by CI.
tags: [delivery, e01]
status: draft
x-dseller-state: done
x-dseller-epic: E01
x-dseller-depends-on: []
x-dseller-branch: "story/s-004-api-contract"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T19:52:07Z" }
---

# S-004: one API contract for Go and TypeScript

## Progress
- [x] PO: goal, scope and criteria written
- [x] SA: design and edge cases written
- [x] PO and SA agreed
- [x] Dev: analysed, questions answered, approach confirmed by SA
- [x] Dev: implemented, checks pass
- [x] SA: one full code review done, required changes fixed, approved
- [x] QA: all criteria and edge cases pass
- [x] PO: accepted
- [x] Lead: checks rerun, branch pushed, pull request opened
- [x] CI passed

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

**Checked again** by the SA on 2027-01-02 against the code after S-003, in a copy outside the repository: both
generators, the root command, the files after CI's delete step, the failures in EC7 and EC8, lint and the
checks of S-002 and S-003. Not tried: the step on GitHub itself. What changed is in the discussion, round 3.

| File | Change |
|---|---|
| `apps/api/contract/openapi.yaml` | The contract, OpenAPI 3.0.3, without `servers`. It is inside `apps/api` because the Go container sees only that folder |
| `apps/api/contract/oapi-codegen.yaml` | Models only, `skip-prune`, `always-prefix-enum-values` |
| `apps/api/internal/platform/contract/contract.gen.go` | Generated Go types. The folder holds nothing else |
| `apps/web/openapi-ts.config.ts`, `apps/web/src/lib/api/generated/` | Only the `@hey-api/typescript` plugin; `logs.file` and `interactive` off. Generated types |
| `apps/api/internal/platform/httpserver/` | `errorBody`, `errorDetail` and the health map replaced by the generated types; new `contract_test.go` |
| `package.json` files | `contract:generate` at the root runs `generate` of `api`, then of `web` |
| `.gitattributes` (new) | LF for the contract and the two generated folders only, because Git on Windows converts line endings |
| `quality.yml`, `sonar-project.properties`, `apps/web/eslint.config.mjs` | CI step; generated files left out of analysis, coverage and lint |
| `apps/web/checks/colour-rules.ts` | Leaves out `lib/api/generated/` |

- **Operations:** `getHealth` (200) and `getReadiness` (200, 503). **Schemas:** `HealthStatus` with `status`
  only `ok`, `ErrorResponse`, and `ErrorDetail` with `code` and `message`. All fields are required and
  `additionalProperties` is false, so an extra field is found too.
- **Go command:** `docker compose run --rm --no-deps api go run
  github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 ...`. The fixed version is in the script.
- **Order:** Go first, then TypeScript, joined with `&&`. The TypeScript generator accepts a reference to a missing
  schema, and reports success when its input file is missing. The Go one fails on both, so it must run first.
  Neither checks all OpenAPI rules; that is the task of the contract test.
- **Contract test:** `kin-openapi`, used only in tests, loads and validates the file (AC1), then checks the real
  answers of `httpserver.New`. `IncludeResponseStatus` must be on: without it, a status that the contract does not
  have is accepted. The test also compares the status with the expected one, because a 503 from a healthy `/readyz` does
  match the contract. An unknown path is not an operation, so its body is checked against `ErrorResponse`
  and its status against 404. A second table feeds wrong answers to the same helper and expects an error.
  The body must be exactly one JSON value: `kin-openapi` reads only the first one and ignores the rest.
- **CI step:** delete both generated folders, run `pnpm contract:generate`, then fail if `git status --porcelain` for
  these folders is not empty. Deleting first finds a file added by hand, and a generator that wrote nothing.
  `git diff` alone would miss a new file.
- **CI runs the documented command**, in the container, not a second native one: one version, and the command itself
  is tested. It costs the download of the Go image and about 25 seconds for the generator, in a job of 2.5 minutes.
  In CI the container writes as root; the files stay readable for later steps.
- **Colour check:** it reads every file in `src`, and a contract value or description such as `red` would fail it in a
  file that nobody may edit. The other checks pass: they skip scripts, or read only message files and pages.
- **Why no generated web client:** it adds about 2,000 lines to this repository, and some fail our lint.
  S-005 writes one small function on top of the types.
- **Why not `openapi-typescript`:** npm marks it deprecated, without further security fixes.

Risks: `@hey-api/openapi-ts` is below version 1, so pin it exactly; only types depend on it. CI now also needs
Docker Hub and the Go module proxy for this step; the job already uses both. All modules
will share one contract file and one Go package, so one agent at a time changes them, as the
[plan](../../product/plan-2027.md) already says.

### Tasks
- [x] T1: add the contract file, `.gitattributes` and the test that validates it and the current answers (commit 1)
- [x] T2: generate the Go types and use them in `httpserver`, with `server_test.go` unchanged (commit 2)
- [x] T3: generate the TypeScript types, leave them out of lint and the colour check, and add the root command (commit 3)
- [x] T4: add the CI check and the SonarQube exclusions (commit 4)
- [x] T5: move the tools to "in use" in decision 0011, and document the command (commit 5)

## Edge cases
- EC1: The contract is not valid OpenAPI, or refers to a schema that does not exist: the contract test fails, so
  `pnpm test` and CI fail. The root command is no validator: it fails, before it writes TypeScript types, only when the file
  cannot be read or a schema is missing.
- EC2: A field is renamed, added or removed in an answer but not in the contract: the contract test fails. The same for
  another value, a status that the contract does not have, another content type, and a second JSON value after the first,
  as when a handler forgets to `return` after an error.
- EC3: `/readyz` with the database down gives the 503 shape, and no database detail in the message.
- EC4: The contract gets a new schema and the files are not regenerated: CI fails. The same for a schema
  that no operation uses yet.
- EC5: A generated file is edited, deleted or added by hand, in either folder or a subfolder: CI fails.
- EC6: Generating on Windows and on Linux gives no Git change, also with `core.autocrlf` on.
- EC7: Docker is not running: the command fails with an error and does not report success.
- EC8: The contract is missing or broken, or the Go generator fails: the root command fails and the TypeScript types
  stay as they were. A wrong input path in `openapi-ts.config.ts` is reported as success by the generator itself; its
  message is shown, and CI fails because the deleted files do not come back.
- EC9: `POST /healthz` still answers 404 with the error shape, as today.
- EC10: Two enums with the same value, such as `ok`, do not clash in the Go package.
- EC11: `/readyz` answers 503 although the database is reachable, or 200 although it is not: the contract test fails.
- EC12: A colour name, such as `red`, in the contract does not fail the colour check. The same name in a
  hand-written file next to the generated folder still does.
- EC13: `pnpm audit` reports no known vulnerability in the packages that this story adds.

## Implementation notes
Built as designed in T1 to T5. After a change of the contract, run `pnpm contract:generate` (needs Docker) and commit the result.

- **Contract test:** `contract_test.go` has one table for the real answers, one for unknown routes, and two with wrong answers that must be
  refused. Each of those was seen to fail for its own reason.
- **Health answer in Go:** `contract.HealthStatusStatusOk`. The generator joins the schema and field names, hence the double "Status".
- **500 after a panic** has the error shape but is not in the contract. S-005 must not assume that only listed statuses arrive.
- **`gofmt` on Windows** lists files that Git checked out with CRLF. Check their content with LF instead.

For QA:
- The CI step was run from `quality.yml` in a clone on Windows, not on GitHub. The first pull request run shows it there.
- To try AC6, change an answer in `server.go` in a way that still compiles. Removing the last use of the `contract` import only gives a
  build error, which proves nothing.

## SA review
- **Commit reviewed:** `d0fc839c152f24b653a329c14c206ca01044661b`, compared with the S-003 branch. **Approved** at
  `4e8034f615d4208a178ed46857f4c8720da2e24c`, after a check of R1 only.
- **Checked by the SA in a copy:** the CI step from `quality.yml`, 926 web tests, lint, `gofmt`, and eight wrong states of the
  server or the contract, each refused by the contract tests. `server_test.go` is unchanged. The server program does not contain
  `kin-openapi`. `govulncheck` finds nothing in the Go code, its tests or `oapi-codegen`.
- **Required changes and result:**
  - R1, `pnpm-lock.yaml`: `@hey-api/openapi-ts` brings `js-yaml` 4.2.0, `cross-spawn` 7.0.6 and `semver` 7.8.4, with 8 known
    vulnerabilities (1 critical, 6 high, 1 moderate); before this story `pnpm audit` found none. They are hard to reach here: the
    generator reads only our contract and starts no other program. Still, use the repaired versions through `overrides`
    in `pnpm-workspace.yaml`. Tried: the audit is clean and the generated files stay the same.
    Result: fixed in `1ae39f0` and `4e8034f`. The lockfile changes only for these three packages; the audit, install, generation,
    lint and tests were run again and pass.
- **Optional remarks left open:** none.
- **For the owner to look at:** `openapi.yaml`, because all later endpoints follow its form; the new CI step and its time in the
  first pull request run; the version overrides, which can go when the generator updates its own dependencies.

## Test results
(QA)

**Result after round 2: pass.** EC1 was corrected by the SA and confirmed by the PO (discussion rounds 8 and 9). The code did not change, so QA compared
the evidence of round 1 with the new text and ran nothing again. No bug is open.

**Round 1: fail**, only because of a part of EC1 (B1, minor). Every criterion and every other edge case passes. Tested on 2027-01-02 at `cd7d337`,
which has the same code as the approved `4e8034f`. QA agreed on EC1 to EC13 without additions.
- **Commands, all passed:** `pnpm lint`, `pnpm test` (926 web tests; the Go results came from the cache, so all Go tests were run again with
  `-count=1`, also with the database), `pnpm build`, `pnpm test:e2e` (82 browser tests), `pnpm audit`.
- **CI step:** the commands from `quality.yml`, run in a clone with each state committed first. 17 wrong states fail; the unchanged code and a
  correctly regenerated change pass.
- **Contract tests:** the server was broken in 14 ways and the contract in 8, in code that still compiles. `go test -run Contract` failed for all 22.
- **CI on GitHub:** run 53188995108 on `cd7d337` passed. The new step took 35 seconds. The wrong states were not tried on GitHub.
- **Tests added by QA:** none; every criterion has a check.

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | `openapi.yaml` has both paths, 200 and 503, and the error shape. Valid in `kin-openapi` (contract test) and in a second validator, Redocly CLI |
| AC2 | pass | `pnpm contract:generate` on Windows: exit 0, 21 s with empty Go caches, 4 s after that. Go runs in the container. Documented in `local-environment.md` and `AGENTS.md` |
| AC3 | pass | Run twice in the clone: `git status` is empty each time |
| AC4 | pass | CI step exits 1 for a changed contract (3 states) and for edited generated files (3 states), and names the files |
| AC5 | pass | `server_test.go` is unchanged and passes. 9 requests to the running servers of S-003 and S-004, with the database up and down: same status, headers (except `Date`) and body |
| AC6 | pass | Changed status, field, value, content type and 404 answers: `TestAnswersMatchContract` or `TestUnknownRoutesMatchContract` fails each time |
| AC7 | pass | Decision 0011 lists the contract, both generators and `kin-openapi` under "In use" |
| EC1 | pass | Contract test refuses a missing schema, no `info`, an unknown key, no response description, a double `operationId` and no `openapi` version. The command stops for a missing schema and for a missing or broken file, without writing TypeScript types; the CI step fails for these, too. It also stops for an unknown `type` and for no `openapi` version, which is stricter than EC1 says and does no harm |
| EC2 | pass | Renamed, removed and extra field, other value, status 202 and 500, `text/plain`, and a forgotten `return`: refused. The same for a field renamed, removed or added only in the contract |
| EC3 | pass | Running server with PostgreSQL stopped: 503, `{"error":{"code":"unavailable","message":"the database is not reachable"}}` |
| EC4 | pass | New schema that no operation uses, new enum value, renamed field: CI step exits 1 |
| EC5 | pass | Edited, deleted and added files, in both folders, and added files in a subfolder of each: CI step exits 1 |
| EC6 | pass | Windows with `core.autocrlf` on, and Linux containers with it on and off: no Git change after deleting and generating |
| EC7 | pass | `DOCKER_HOST` set to a closed port: exit 1 with a connection error, no generated file changed |
| EC8 | pass | Contract missing, empty or broken, generator version or its config missing: exit 1, TypeScript types unchanged. Wrong input path: message shown, exit 0 as accepted, and the CI step exits 1 |
| EC9 | pass | `POST /healthz` on the running server: 404 with the error shape, as in S-003; also in `TestUnknownRoutesMatchContract` |
| EC10 | pass | Three more enums with `ok`: different constant names, `go vet` passes |
| EC11 | pass | Readiness inverted, and always 200: `TestAnswersMatchContract` fails |
| EC12 | pass | `red` and `#ff0000` in the contract, generated: colour check passes. `red` in `lib/api/client.ts`: reported |
| EC13 | pass | `pnpm audit` on 2027-01-02: no known vulnerabilities |

## Bugs
(QA)

| ID | Severity | Steps, expected, actual | State |
|---|---|---|---|
| B1 | minor | **Steps:** in `openapi.yaml`, delete the `info` block, add an unknown key at the top, delete the description of a response, or use one `operationId` twice. Run `pnpm contract:generate`. **Expected (EC1):** the command fails before it writes TypeScript types. **Actual:** exit 0, no message, and both sides are written. The contract test refuses all four, so `pnpm test` and CI still fail. **Decision:** not a code bug; EC1 promised more than the design and was corrected | rejected |

## Discussion

- Round 1, SA to PO: agreed on `/readyz` as first call; AC7 must name decision 0011; design written.
- Round 2, PO to SA: accepted; clarified AC6 (unknown path answers 404 in the contract's error shape).
- Round 2, SA to PO: all answers and the design confirmed; ready to build.
- Round 3, SA, before the build: the design was checked against the code after S-003. Changed: CI deletes the generated
  folders first, because the Go generator leaves an added file in place; Go runs before TypeScript, because the TypeScript
  generator can fail and still report success; the contract test must check statuses, which `kin-openapi` skips by
  default; generated files are left out of the colour check. EC1, EC2, EC5 and EC8 are more exact; EC11 and EC12 are new.
  The criteria and the scope are unchanged.
- Round 4, Dev to SA: approach agreed in a trial clone; asked to also refuse an answer with more than one JSON value, which `kin-openapi` accepts.
- Round 4, SA to Dev: yes, the body must be exactly one JSON value, also for the 404 answers (EC2); approach confirmed, build can start.
- Round 5, SA to Dev: reviewed in full; one required change (R1, vulnerable versions brought in by the TypeScript generator).
- Round 6, SA to Dev and QA: R1 is fixed and broke nothing; approved. EC13 added for QA.
- Round 7, QA to SA: edge cases agreed; round 1 fails only on EC1, because the generators accept some invalid contracts that the test refuses (B1). Decide: let the command validate the contract, or correct EC1.
- Round 8, SA to PO: B1 is a mistake in EC1, not in the code. Before round 3, EC1 promised only that the test fails. In round 3 the SA
  added the command after trying a missing schema and a broken file, and wrote it for every invalid contract. The design has no
  validation in the command. EC1 now says what each part does; AC1 to AC7 are unchanged. No second check in the command: the contract
  test already refuses all four contracts of B1, in `pnpm test` before a commit and in CI before a merge. The cost is that a developer
  sees such a mistake one command later. Waits for the PO to confirm.
- Round 9, PO to SA and QA: corrected EC1 confirmed. No criterion promises validation in the command, and an invalid contract still fails
  `pnpm test` and CI. AC1 to AC7 each have evidence, so the story is accepted. QA still has to update EC1, B1 and its verdict.
- Round 10, QA to SA and PO: the evidence of round 1 matches the corrected EC1; B1 closed as rejected; verdict pass.
