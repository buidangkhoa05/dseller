---
type: Story
title: "S-001: web tests run locally and in CI"
description: The web app gets unit and browser tests that block a pull request when they fail.
tags: [delivery, e01]
status: draft
x-dseller-state: done
x-dseller-epic: E01
x-dseller-depends-on: []
x-dseller-branch: "story/s-001-web-tests-in-ci"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T13:11:05Z" }
---

# S-001: web tests run locally and in CI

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
Every later web story can prove that it works, and a broken screen cannot be merged unnoticed.
Today the web app has lint only, and still shows the Next.js starter page.

## Scope
In:
- One tool for web unit and component tests and one for browser tests, run locally and in CI
- Web unit test coverage sent to SonarQube together with the Go coverage
- The starter page replaced by a minimal DSeller page, so the tests have something real to check
- The web development server reachable from this computer only, like the other local services

Out: design, menu and languages (S-002, S-003), calling the API (S-005), visual comparison tests,
browsers other than Chromium.

## Acceptance criteria
- AC1: `pnpm test` from the repository root runs the web unit tests as well as the backend tests,
  and returns a failure when a web unit test fails.
- AC2: One documented command from the repository root runs the browser tests, and returns a failure
  when one fails.
- AC3: The `quality` workflow runs lint, the Go tests with PostgreSQL, the web unit tests and the
  browser tests on a pull request. A failure in any of them fails the workflow.
- AC4: A browser test opens the home page and checks its title and main heading. Both contain
  "DSeller", and no Next.js starter text, link or logo remains on the page or as the browser tab icon.
- AC5: The SonarQube scan reads a coverage report that contains files from `apps/web/src`, and still
  reads the Go report.
- AC6: The [local environment page](../../development/local-environment.md) lists both commands and
  anything that must be installed once.
- AC7: `pnpm dev` serves the web app on this computer only: it opens at `http://localhost:3000`, and a
  request to the computer's network address on port 3000 is refused.

## Technical design
Tools, chosen in [decision 0011](../../decisions/0011-web-and-contract-tools.md): **Vitest** with
Testing Library and happy-dom for unit tests, **Playwright** with its own Chromium for browser tests.
Plain configuration is enough; no design pattern is needed.

**What the SA tried** on the owner's computer on 2027-01-01, in a copy outside the repository:
Smart App Control was on. Playwright's downloaded Chromium started, and so did installed Chrome and
Edge. Vitest, `next build` and one browser test against `next start` passed, and a wrong title gave exit
code 1. `next dev --hostname localhost` answered on `localhost` and refused the computer's network
address. Not tried: GitHub Actions, the SonarQube upload, and `pnpm test` with both applications.

**If Chromium is blocked later:** set `channel: "msedge"` in the Playwright project, on that computer
only. Edge is already installed and started here, so a container is not needed. Do not turn Smart App
Control off.

| File | Change |
|---|---|
| `apps/web/package.json` | `dev` becomes `next dev --hostname localhost` (AC7). Scripts `test` (`vitest run`), `test:coverage`, `test:e2e` (`playwright test`); dev dependencies; `@types/node` from 20 to 22, which Vitest 5 requires and CI's Node 22 matches |
| `package.json` | `test:e2e`, which runs the web script. `test` becomes `pnpm -r --no-bail run test` |
| `apps/web/vitest.config.mts` | happy-dom; only `src/**/*.test.{ts,tsx}`; `resolve.tsconfigPaths` for `@/`; coverage of all of `src`, as text and lcov |
| `apps/web/vitest.setup.ts` | Runs Testing Library's `cleanup` after each test, because Vitest globals stay off |
| `apps/web/playwright.config.ts` | `testDir: "e2e"`, Chromium only, no retries, `forbidOnly` in CI, one constant for the port |
| `docs/decisions/` 0008 and 0011, `AGENTS.md` | The new checks, and the two web test tools moved to "In use" |
| `apps/web/e2e/home.spec.ts` | AC4 |
| `apps/web/src/app/` | `page.tsx` and `layout.tsx` replaced, `page.test.tsx` added, starter `favicon.ico` removed (it is the Next.js logo) |
| `apps/web/public/*.svg`, `apps/web/README.md` | Five unused starter images deleted; README replaced by a short pointer to the local environment page |
| `.github/workflows/quality.yml`, `sonar-project.properties` | See below |
| `.gitignore`, `eslint.config.mjs` | Ignore `coverage/`, `test-results/`, `playwright-report/` |

- **Use happy-dom, not jsdom:** jsdom 31 needs Node 24.15 and this computer has 24.13.1.
- **`--no-bail` in `pnpm test`:** without it, a web failure stops pnpm at once, hides the Go result and
  leaves the test container running. With `-r`, pnpm still returns a failure at the end, although its
  help text says otherwise; the SA and Dev both checked this with pnpm 10.30.0.
- **Browser tests use the production build.** Playwright's `webServer` runs
  `pnpm build && pnpm start --hostname localhost --port 3100`, with `reuseExistingServer: false` and a 120 s
  limit that includes the build. Wait for `port`, not `url`: with `url`, a program on port 3100 that
  answers 404 or 500 is not noticed. Port 3100 leaves a running `pnpm dev` alone. The build also type-checks the web app in CI.
- **Keep `localhost` in both the command and `baseURL`.** With `--hostname 127.0.0.1`, an internal
  rewrite in Next.js 16.5.3 calls itself until it fails, and S-003 needs such a rewrite.
- **Development server (AC7):** `next dev` listens on all network interfaces by default. With
  `--hostname localhost` it listened only on the IPv6 loopback address here, so the address is
  `http://localhost:3000`, and `http://127.0.0.1:3000` does not open. Do not use `127.0.0.1` instead,
  because of the rewrite problem above. AC7 is checked by hand; a browser test of it adds nothing in CI.
- **Tab icon (AC4):** the page has no icon until DSeller has one. The browser test checks that the page
  has no icon link and that `/favicon.ico` answers 404.
- **Coverage paths:** set lcov `projectRoot` to `../..`. Otherwise the report says `src/...`, which does
  not exist from the repository root where SonarQube runs.
- **Page:** title "DSeller", one `h1` "DSeller", one Vietnamese sentence, `lang="vi"`. Remove the Geist
  fonts and dark colours; S-002 adds the real ones.
- **SonarQube:** add `sonar.javascript.lcov.reportPaths=apps/web/coverage/lcov.info`, add `apps/web/e2e` to
  `sonar.tests`, and `**/*.spec.ts` to both the test inclusions and the exclusions.
- **CI order:** lint, Go tests, web unit tests with coverage, install Chromium with
  `playwright install --with-deps chromium`, browser tests, scan. Stay in the one existing job.

Risks: CI gets slower by the browser download and a build. The first SonarQube scan must be checked
in its log, because a wrong path gives only a warning.

### Tasks
- [x] T1: replace the starter page, icon, images and README (commit 1)
- [x] T2: make the development server listen on this computer only (commit 2)
- [x] T3: add Vitest, the page test, cleanup, the `test` scripts with `--no-bail` and the ignore rules (commit 3)
- [x] T4: add Playwright, `test:e2e` and the home page test (commit 4)
- [x] T5: run both in CI and send web coverage to SonarQube (commit 5)
- [x] T6: update the local environment page: the web address, both commands, the one-time
  `pnpm --filter web exec playwright install chromium`, and the Edge fallback. Update decisions 0008
  and 0011 and the commands in `AGENTS.md` (commit 6)

## Edge cases
- EC1: A failing web unit test makes `pnpm test` fail even when all Go tests pass, and the reverse.
  Both results are shown, and no test container is left running.
- EC2: `pnpm dev` is running on port 3000: the browser tests still pass and test their own build.
- EC3: Port 3100 is taken, also by a program that answers 404 or 500 or is not HTTP: the browser tests stop with an error, and never test the other program.
- EC4: Chromium is not installed: the command fails and says what to install. It does not skip tests.
- EC5: The web app does not build or has a type error: the browser test command fails.
- EC6: A committed `test.only` in a browser test fails CI.
- EC7: A file in `src` that no test imports appears in the coverage report with 0 %, not left out.
- EC8: `pnpm test` does not pick up the browser tests, and both commands end by themselves, with no
  watch mode and no server left on port 3100.
- EC9: The Vietnamese sentence on the page shows its accents correctly in the browser test.
- EC10: After running every check, `git status` shows no new files.
- EC11: A pull request without `SONAR_TOKEN` still runs all tests and skips only the scan.
  Checked by reading the workflow: see "CI evidence" in the SA review.
- EC12: With `pnpm dev` running, `http://localhost:3000` opens, and a request to the computer's own
  network address on port 3000 is refused, over IPv4 and, if the computer has one, IPv6.
- EC13: Editing a page while `pnpm dev` runs still updates the browser at `http://localhost:3000`.
- EC14: A committed `test.only` in a web unit test fails CI (added by QA).

## Implementation notes
Built as designed in T1 to T6, with one addition: Playwright's `webServer` has `stdout: "pipe"`. Without
it a type error failed the command but did not say which file is wrong. The price is that every run
prints the build output.

How to run: `pnpm test`, `pnpm test:e2e` and `pnpm --filter web test:coverage`. Chromium is installed once, see
the [local environment page](../../development/local-environment.md).

Checked by Dev on the owner's computer:
- **New tests first failed** against the starter page (2 unit tests, 3 browser tests), then passed.
- **AC1, EC1:** with only a web test broken, and with only a Go test broken, `pnpm test` gave exit code 1,
  showed both results and left no container.
- **AC7, EC12:** the development server listens on `[::1]:3000` only. The computer's Wi-Fi addresses were
  refused over IPv4 and IPv6.
- **EC2 to EC7, EC10 and EC13** behaved as described. For EC3, programs on `127.0.0.1:3100` that answer 200,
  404 or 500, or are not HTTP, each stopped the run within 2 seconds.

For QA:
- **Open until CI has run:** AC3, AC5 and EC11. On Windows the coverage report uses backslashes, so judge its
  paths in CI.
- Stopping `pnpm dev` from a script can leave the `dseller-api-1` container running; this is not new.
- The text coverage table leaves out files with full coverage, so `page.tsx` is only in `lcov.info`.

## SA review
- **Commit reviewed:** `9acdaaa`, range `d7faa3b..9acdaaa`. **Approved** on 2027-01-01, before CI ran.
- **CI evidence**, read by the SA in run 53142278023 (code of `9acdaaa`, conclusion success) and in SonarQube:
  - AC3: enough. Lint, Go tests, web unit tests and browser tests all ran and passed. That a failure fails
    the workflow follows from the exit codes QA measured for the Go, web unit and browser tests, and from the
    workflow having no `continue-on-error`. Nobody broke lint on purpose; this story did not change that step.
    No failed run exists to show it directly.
  - AC5: enough. The scan read both reports, and SonarQube shows 100 % for `page.tsx`. `layout.tsx` has 0 %, as
    expected. The quality gate passed.
  - EC11: accepted by reading, **not run**. Only the scan step has the condition `HAS_SONAR_TOKEN == 'true'`, and
    the warning step has the opposite one; no test step has a condition. A real run needs a pull request from
    a fork or removing the owner's secret, which is not worth it for a condition this story did not change.
- **Required changes and result:** none.
- **Rerun by the SA:** `pnpm lint`, `pnpm build` and `pnpm test` passed (Go results came from the test
  cache), as did the coverage and browser test commands with `CI=true`. With a program answering 404 on port
  3100, the browser tests stopped with exit code 1. The web development server answered on `localhost` and
  refused the network address over IPv4. `pnpm audit` reported no known vulnerabilities. Not rerun: the
  broken-test runs for AC1, EC4 to EC7, EC13 and the IPv6 check.
- **Addition to the design, accepted:** `stdout: "pipe"` in `apps/web/playwright.config.ts:17`. A failed build in
  CI must name the file, and that is worth the longer output.
- **Optional remarks left open:**
  - `apps/web/e2e/home.spec.ts:14-23`: once S-002 gives the page real content, this check for starter leftovers
    has done its job and can be removed.
  - `apps/web/e2e/home.spec.ts:25-30`: the test expects no tab icon, so the story that adds a DSeller icon must
    replace it.
  - `apps/web/package.json:8`: `pnpm start` still listens on all network interfaces. Nothing uses it that way
    now; E17 decides how the production server runs.
- **For the owner to look at:**
  - The repository's ruleset for `main` is disabled, so GitHub still allows merging when the `quality`
    workflow fails. To block that, enable a rule that requires the `quality` check.
  - The sentence on the home page: "Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn."
  - The home page is plain on purpose, without an icon; the design comes in S-002.

## Test results
Tested by QA on the owner's computer on 2027-01-01 at application commit `9acdaaa`. Files broken for a check were
restored. Passed as well: `pnpm lint`, `pnpm build`, `pnpm test`, and all Go tests without the cache (`-count=1`).
**Verdict: pass**, with one exception accepted by the SA: EC11 was read, not run. CI evidence is from
[run 53142278023](https://github.com/buidangkhoa05/dseller/actions/runs/53142278023), the code of `9acdaaa`; QA read its log.

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | `pnpm test` runs both (2 web tests, 4 Go packages), exit code 0. Exit code 1 with only a web test broken, only a Go test broken, and both |
| AC2 | pass | `pnpm test:e2e`: 3 passed, exit code 0. Exit code 1 after breaking the title, the heading, the sentence, a link or the icon |
| AC3 | pass | In the CI run on the pull request, lint, the Go tests with PostgreSQL, 2 web unit tests and 3 browser tests passed. Failures, measured locally only: a broken Go, web unit or browser test and a web lint error each gave exit code 1, and no step has `continue-on-error`. No failed CI run exists to show it directly |
| AC4 | pass | `home.spec.ts` passes. It fails for a starter title, another heading, a nextjs.org link, a `favicon.ico` and an icon link. In the browser the page has no links, images or icon |
| AC5 | pass | The scan log shows `apps/api/coverage.out` and `apps/web/coverage/lcov.info` being read, without a path warning. SonarQube, pull request 3: `page.tsx` 100 %, `layout.tsx` 0 %, quality gate OK |
| AC6 | pass | The page lists both commands and the Chromium installation. That command resolves (`--dry-run`) to the version the tests use |
| AC7 | pass | `pnpm dev`: `http://localhost:3000` answers 200; it listens on `[::1]:3000` only. Refused addresses: see EC12 |
| EC1 | pass | In all three AC1 runs, both results were shown and no `api-run` container was left |
| EC2 | pass | With `pnpm dev` running: 3 passed against an own build on port 3100, and the development server still worked afterwards |
| EC3 | pass | Nine runs, each exit code 1 in about 2 seconds with "already used": 404, 500, non-HTTP and silent programs on `127.0.0.1`; 200, 404 and non-HTTP on `::1`; and programs on all addresses. None received an HTTP request |
| EC4 | pass | Empty `PLAYWRIGHT_BROWSERS_PATH`: 3 failed, none skipped, and the message says to run `playwright install` |
| EC5 | pass | A type error and a missing import each gave exit code 1 and named `layout.tsx` and the line |
| EC6 | pass | `test.only` with `CI=true`: exit code 1, refused by `forbidOnly` |
| EC7 | pass | A temporary `src/qa-unused.ts` appeared with 0 % in the table and in `lcov.info` |
| EC8 | pass | `pnpm test` ran no `home.spec.ts`. Both commands ended by themselves and nothing listened on port 3100, also after failed runs |
| EC9 | pass | The browser test finds the exact sentence, and fails when one accent is removed |
| EC10 | pass | `git status` was empty after all checks |
| EC11 | accepted by SA on review, not run | Only the scan step requires the token, and no test step has a condition. All 14 CI runs so far had the token, so none shows the skipped scan |
| EC12 | pass | Every network address of the computer refused port 3000: 2 over IPv4 and 4 over IPv6 (Wi-Fi and WSL) |
| EC13 | pass | In Chromium an edited heading appeared in about 0.2 seconds without a page reload or console errors, before and after a browser test run |
| EC14 | pass | `test.only` in `page.test.tsx`: `test:coverage`, the command CI uses, gave exit code 1 with `CI=true` |

No test was added, because the existing ones caught every break above.

## Bugs
None found.

## Discussion

- Round 1, SA to PO: asked to cover the tab icon in AC4 and add AC7 (dev server reachable from this computer only); design written.
- Round 2, PO to SA: accepted AC4 and AC7; asked the SA to add the AC7 fix to the design.
- Round 2, SA to PO: all answers and the design confirmed; ready to build.
- Build, SA to Dev: brief sent with working tool versions, known traps and the checks the SA has not run. AC3 and AC5 can only be proven in CI.
- Build round 1, Dev to SA: four questions, each with a tested recommendation: let `pnpm test` finish both sides after a failure, check the port instead of the URL, clean up between unit tests, and update decisions 0008 and 0011 and `AGENTS.md`.
- Build round 1, SA to Dev: all four accepted and added to the design; approach confirmed, Dev may build. No acceptance criterion changed.
- Build round 2, Dev to SA: built in 8 commits, all local checks pass. One addition to the design: Playwright prints the build output, so a type error names its file. AC3 and AC5 wait for CI.
- Build round 2, SA to Dev: approved at `9acdaaa` with no required changes; the build output addition is accepted.
- Verify round 1, QA to SA: no bugs found. QA asks which evidence is enough for AC3 (a failing step fails the workflow) and EC11 (no `SONAR_TOKEN`), and adds an edge case: `test.only` in a unit test must fail CI.
- Verify round 1, SA to QA: CI proves AC3 and AC5. EC11 is accepted by reading the workflow, not run, because every run so far had the token. QA's edge case is added as EC14.
- Verify round 1, QA to PO: pass, no open bugs. EC11 is recorded as accepted on review, not run. QA also broke the web lint on purpose: exit code 1.
- Verify round 1, PO to lead: accepted, AC1 to AC7 have evidence. Two limits are noted: no failed CI run exists, and EC11 was read, not run.
- Lead: lint, tests, build, browser tests and docs validation rerun and passed. CI passed on the same application code.
