---
type: Story
title: "S-005: the web app calls the API"
description: The home page shows whether DSeller is available, through the first call generated from the contract.
tags: [delivery, e01]
status: draft
x-dseller-state: done
x-dseller-epic: E01
x-dseller-depends-on: [S-003, S-004]
x-dseller-branch: "story/s-005-web-calls-api"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T21:07:23Z" }
---

# S-005: the web app calls the API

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
Screen, API and database are proven to work together before real features depend on them. The seller
sees in plain words whether the service is available, instead of a screen that silently fails.

## Scope
In:
- An API client in the web app that uses the types generated in S-004
- A small service status on the home page, from `/readyz`
- One shared way to turn an API error code, a timeout or an unreachable server into a Vietnamese or
  English message
- A DSeller error page for when the web app itself fails, instead of the Next.js default page
- A browser test in CI against the real backend and PostgreSQL

Out: login, product data, automatic refresh of the status, saving requests while offline, a status
page with history.

## Acceptance criteria
- AC1: With the API and database running, the home page shows that the service is available.
- AC2: With the API running but the database stopped, the page shows that the service is temporarily
  unavailable. With the API stopped, it shows that DSeller cannot be reached. Any answer that does not
  match the contract, such as a plain-text 500 from the web server, also shows "cannot be reached". No
  case gives a blank page or a technical error.
- AC3: When the API does not answer within 10 seconds, the page shows the "cannot be reached" message.
- AC4: While waiting, the page shows that it is checking. A "try again" button after a failure checks
  again without reloading the page.
- AC5: All these messages exist in Vietnamese and English. The message text sent by the API is not
  shown to the seller. An error in the shared error shape with an unknown code gives a general message.
- AC6: Request and response types come from the generated code. Renaming a response field in the
  contract and regenerating makes the web type check or a test fail.
- AC7: CI runs a browser test that starts the real backend with PostgreSQL and sees AC1. The test
  does not replace the API with a fake.
- AC8: The API address is a setting with a working local default, and `pnpm dev` alone is enough to
  see AC1 locally. While the backend is still starting, the page may show "cannot be reached"; once the
  backend is ready, "try again" shows AC1 without reloading the page or restarting anything.
- AC9: When a page of the web app fails unexpectedly in the production build, the seller sees a DSeller
  error page in the chosen language, with the light colours also on a dark computer theme, a way to try
  again and no technical details. When the shared layout itself fails, the same holds, except that the
  text may be in Vietnamese whatever the chosen language.

## Technical design
The browser calls `/api/...` on the web app's own address, and `proxy.ts` forwards it to the backend. One small typed function
calls the API and checks the answer. Plain code: no new package and no design pattern.

**What the SA tried** on 2027-01-02 on the owner's computer, in a copy outside the repository, with the production build, the real
backend and its own containers. All of this worked unless it says otherwise:
- One build, started twice with different `API_URL`, called two different backends. `next dev` forwarded too.
- Real backend: 200; database container stopped: 503 after 2.0 s, and 200 again after it started; API stopped: plain-text 500.
- A replaceable API behind the real forwarding: 503, unknown code, text, HTML, wrong JSON, `null`, cut-off answer. An answer that never
  starts and a body that never ends both gave "cannot be reached" after 10.1 s, and Next.js closed the connection to the API.
- Both error pages, in both languages, with a dark theme: light colours, our font, no details, and "try again" worked. Also with
  pages that really failed on the server; those were only in the copy.
- The 82 browser tests with the real API, started as below: all passed in 47 s in total, of which 15 s was the API with an empty build cache.
- Renaming `status`, `code` or `message` in the generated types made the type check fail, with the type guards below.
- After QA's paper check, "try again" as described below, with fake answers in the browser: a double click (5 of 5), a second click after 60 to 600 ms, and three presses
  without a pause each sent one request; "checking" stayed 1.0 s after a fast answer and added nothing to a slow one; focus was never lost.

Not tried: GitHub Actions, a screen reader, `pnpm dev` with both applications, and the final texts and styles.

| File | Change |
|---|---|
| `apps/web/src/proxy.ts` | Forwards `/api` and everything below it |
| `apps/web/src/lib/api/client.ts` | New: `callApi` and `getReadiness` |
| `apps/web/src/lib/api/problem.ts` | New: turns a problem into a message key |
| `apps/web/src/components/service-status.tsx`, `try-again-button.tsx` | New: the status; one button style for the status and both error pages |
| `apps/web/src/app/[language]/page.tsx` | Shows the status |
| `apps/web/src/app/[language]/error.tsx`, `apps/web/src/app/global-error.tsx` | New: the error pages |
| `apps/web/src/app/font.ts`, `components/root-document.tsx` | The font moves to its own file, because `global-error.tsx` needs it too |
| `apps/web/src/i18n/vi.json`, `en.json` | Groups `serviceStatus`, `apiProblem`, `errorPage` |
| `apps/web/playwright.config.ts`, `apps/web/e2e/` | Two web servers, `start-api.ts`, `api.spec.ts`, `service-status.spec.ts`, `error-page.spec.ts`, `page-states.ts` |

Unit tests go next to the new files. `quality.yml`, `compose.yaml` and the Go code do not change.

### Forwarding (AC8)
- `API_URL` holds the backend's address, without a path. Default, also when empty: `http://127.0.0.1:8080`. It is read on each request,
  so one build works everywhere. `rewrites` in `next.config.ts` are not used: Next.js stores them in the build.
- **`/api` is removed from the path**, because the contract and the backend know only `/readyz`: `/api/readyz?x=1` goes to `/readyz?x=1`, and
  `/api` alone goes to `/`, where the backend answers 404 in the error shape.
- Build the target by setting `pathname` and `search` on a `URL` made from `API_URL`. Never join texts or pass the path as
  the first argument of `new URL()`: a path such as `//example.com` would then choose another server.
  Build it for each request, inside the `/api` branch: with a wrong `API_URL`, only `/api` may fail, never a page.
- This comes before the language rewrite, only for `/api` and `/api/...`, not `/apix`. Set `Cache-Control: private, no-store`, as for pages.
- Next.js gives up after 30 seconds, later than the web function, so it needs no setting.
- **Accepted:** the response header `x-middleware-rewrite` shows the backend's address. It is no secret, and the backend must be protected by the
  network, not by a hidden address. E17 can remove the header in front of the web server.
- **Refused:** CORS (a second public address and more rules), and a route handler that copies requests (our own code for headers, streams and aborts).

### Calling the API (AC2, AC3, AC5, AC6)
- `callApi(path, isExpected)` takes the path of the contract, such as `/readyz`, and adds `/api` itself. It returns a result and never throws: `{ ok: true, data }` or `{ ok: false, problem }`. A problem is
  `{ kind: "unreachable" }` or `{ kind: "refused", code }`, so a code from the API can never be confused with our own.
- It uses `fetch` with `cache: "no-store"` and `AbortSignal.timeout(10_000)`, which also covers reading the body.
- **Checked at run time**, because types are gone by then:
  1. a 2xx status and a body that `isExpected` accepts: the data;
  2. any other status and a body in the shared error shape: `refused` with its code. So a 500 after a panic works although the contract does not list it;
  3. everything else, also an error shape with status 200: `unreachable`.
- **Type guards by hand:** read the body as `Partial<GetReadinessResponse>` and compare `status` with `"ok"`. The guard for `ErrorResponse` checks that
  `code` **and** `message` are strings, as the contract requires; `message` is read only there, so renaming it is noticed, too (AC6).
  Not as `Record<string, unknown>`: then a renamed field would still compile. Take the path's type from `GetReadinessData["url"]`. A validation library is not worth it for two
  shapes; look again when E10 adds product data.
- `problem.ts`: `unreachable` and the code `unavailable` have their own text, and every other code gives `general`. Compare the code directly. Do not look it up in an object,
  where a code such as `toString` finds something. Never use the API's `message`.

### Service status (AC1 to AC4)
- A client component with two states: the result (none means "checking") and the number of the attempt. The first HTML already shows "checking".
- An effect with the attempt as dependency calls `getReadiness()`. Its cleanup makes an old answer count for nothing and sets the result back to none,
  so the page also checks again when the seller comes back to it. A second effect, with only a cleanup, sets the attempt back to 1 when the page is left: Next.js can keep a
  hidden page, and coming back is then a first check again, without the button and the minimum time.
- **At least 1 second of "checking" after a press**, next to the request and not after it, so the limit of 10 seconds stays. Otherwise a fast second failure shows "checking" for
  1 to 3 ms, and nobody notices it. The first check has no minimum.
- The text is in an element with `role="status"` that always exists, so that a screen reader announces each change. The button is outside it.
- **The button** appears after the first failure and stays in place while checking again, with `aria-disabled="true"`, a muted look and no effect. Not `disabled`: that
  loses the focus. It disappears after a success; only if it had the focus then, focus moves to the text (`tabIndex={-1}`),
  after the result is drawn with `flushSync`, so that the text with the focus is already the new one.
- **A press** clears the result itself, and does not leave that to the cleanup, which runs too late for a quick double click. It sets the attempt to the
  shown number plus one, not with an updater function, so presses before the next drawing count as one.
- The state is told by the text, not by colour alone. Use `text-success`, `text-warning` and `text-danger`.
- With the database stopped, "checking" stays for 2 seconds, the limit of the backend.

| Key | Vietnamese | English |
|---|---|---|
| `serviceStatus.checking` | Đang kiểm tra kết nối… | Checking the connection… |
| `serviceStatus.available` | DSeller đang hoạt động bình thường. | DSeller is available. |
| `serviceStatus.tryAgain`, `errorPage.tryAgain` | Thử lại | Try again |
| `apiProblem.unavailable` | DSeller tạm thời gián đoạn. Vui lòng thử lại sau ít phút. | DSeller is temporarily unavailable. Please try again in a few minutes. |
| `apiProblem.unreachable` | Không kết nối được với DSeller. Vui lòng kiểm tra mạng, hoặc thử lại sau ít phút. | DSeller cannot be reached. Please check your connection, or try again in a few minutes. |
| `apiProblem.general` | Đã có lỗi xảy ra. Vui lòng thử lại. | Something went wrong. Please try again. |
| `errorPage.title` | Trang này đang gặp lỗi | This page has a problem |
| `errorPage.explanation` | Bạn không làm gì sai. Vui lòng thử lại, hoặc quay lại sau ít phút. | You did nothing wrong. Please try again, or come back in a few minutes. |

### Error pages (AC9)
- `error.tsx` stays inside the layout, so menu, language and colours are there. Its button calls `retry()`.
- `global-error.tsx` replaces the whole document, so it imports `globals.css` and the font, sets `lang="vi"`, and reads the texts from `vi.json` directly,
  without the language provider, which may be what failed. Title: `errorPage.title` and " - DSeller". Its button reloads the page.
- Both use `role="alert"` and one `h1`. In `global-error.tsx` the role is on an element inside `<main>`, because on `<main>` it would replace the landmark. Both never show `error`. Next.js already writes it to the server log or the browser console.
- **Limits:** when a page fails while it is being sent, its status is 200, not 500. Without a connection, "try again" ends on the browser's own offline page. If
  `global-error.tsx` itself fails, the Next.js default page is the last resort.

### Browser tests (AC7)
| Port | What runs there | Started by |
|---|---|---|
| 3100 | The web app, with `API_URL` to port 3102 | `webServer`, first entry, which also builds |
| 3101 | The same build, with `API_URL` to port 3103 | `webServer`, second entry, after the first one answers |
| 3102 | The real backend with PostgreSQL | `globalSetup`, after both |
| 3103 | Nothing, or the replaceable API of one spec file | `service-status.spec.ts` |

- **Real backend, locally and in CI the same way:** `start-api.ts` removes a container left from before, runs `docker compose run --detach --name
  dseller-e2e-api --publish 127.0.0.1:3102:8080 api`, and waits at most 120 seconds until `/readyz` answers 200. Compose starts PostgreSQL first. The
  function returns the one that removes the container.
- **On every failure** it removes the container, also when `docker compose run` itself fails: with a taken port, Docker leaves a container that never started. Docker's
  own error output is always shown, also of the first command; the container's log is printed when the wait ends without an answer. `docker rm --force` prints an error line when there is nothing to remove, but succeeds.
- **Not a `webServer` entry:** Playwright kills the Docker command, and the container would stay. Leave `import.meta` out of this file: Playwright could not load it.
- It works next to `pnpm dev` and uses the local database `dseller`, as `pnpm test` does. That is safe because `/readyz` only reads. **The first
  browser test that writes data needs its own database.**
- **All tests on port 3100 use the real backend**, not only the one for AC1: the test for an empty browser console fails without an API.
- **Forwarding to the real backend** (`api.spec.ts`, port 3100): `/api/readyz` gives 200 and `/api/khong-co` the backend's 404 in the error shape (EC11).
- **Failures with the real forwarding** (`service-status.spec.ts`, port 3101): API stopped and started again, 503, the wrong answers of EC2, and one test of 10
  seconds that opens two pages, one without an answer and one with an endless body. Only this file uses port 3103, and the tests of a file run one after another.
  With `--repeat-each` they do not, so use `--workers=1` there; a comment in the file says so. The replaceable API closes open connections when it stops.
- **Time limits** are measured from the browser's request, not from opening the page: still "checking" after 9 seconds, the message before 12. Set this wait explicitly; Playwright's own is 5 seconds.
- **Existing test to correct:** "leaves the page alone without a connection" in `language-switch.spec.ts` waits for any failed request. It must wait for the one to `/language`.
- **The database really stopped** is checked by QA by hand. Stopping it in the automated tests would disturb all others. The 503 itself is covered by the Go tests.
- **A failing page without shipping one:** the test changes the page on its way to the browser. It renames the message group `serviceStatus` in the HTML, and the status then
  throws (`error.tsx`); renaming `shell` breaks the layout (`global-error.tsx`). Change only the document and fail when nothing was replaced;
  "try again" then gets correct data and must recover. For EC15 change the data requests (header `rsc`) too, so that the cause stays. Always wait for the error page, because the
  status throws only while it reads `messages.serviceStatus.<key>` directly, without copying the group.
- **Texts and accessibility:** `page-states.ts` lists checking, available, unavailable, unreachable, general, error page and global error page, each with the way to open it (`page.route`
  is fine here). `shown-texts.spec.ts` and `accessibility.spec.ts` open each in both languages; each state names the text that must be found and the language of
  its texts, always `vi` for the global error page. Only there, the comparison leaves out the page's `description`, which stays from the failed page and no seller sees. The accessibility test checks
  both sizes in one visit, and `layout.spec.ts` opens each state at 320 px (EC17). Wait
  for the expected text, not for `networkidle`, which never comes while checking. Colours, accents, messages and lint cover the new files without a change, and the page list stays the same.

Risks:
- **CI time:** today 3 to 3.5 minutes. The SA expects 30 to 60 seconds more, not measured: starting the API, one 10-second test, 1 second for each repeated check and the new states. No extra job: it would install and build everything again.
- `pnpm test:e2e` needs Docker from now on.

### Tasks
- [x] T1: forward `/api`, with unit tests (commit 1)
- [x] T2: `callApi`, `getReadiness` and the problem texts, with unit tests (commit 2)
- [x] T3: start the real backend for the browser tests (commit 3)
- [x] T4: service status on the home page, with unit and browser tests and its states in the text and accessibility tests (commit 4)
- [x] T5: both error pages, with browser tests and their states (commit 5)
- [x] T6: docs: local environment page (`API_URL`, ports, Docker for `test:e2e`), decision 0011, `AGENTS.md`, `apps/web/README.md` (how to call the API), `docs/log.md` (commit 6)

## Edge cases
- EC1: The API answers a 500 in the shared error shape, which the contract does not list for `/readyz`: general message. The same for an
  unknown, empty or odd code such as `toString`. The API's `message` is nowhere on the page.
- EC2: Each of these shows "cannot be reached": plain-text 500, HTML with status 200, empty body, `null`, JSON with another field or value, the error shape
  with status 200, an error without a code or without a message, and an answer that is cut off.
- EC3: The API accepts the request and never answers, or sends headers and then a body that never ends: "cannot be reached" after 10 seconds, not later than 12.
- EC4: The database stops while the API runs: "temporarily unavailable" after about 2 seconds. It starts again: "try again" shows "available", without restarting the API.
- EC5: The API starts after the page was opened: "try again" shows "available" without a page reload.
- EC6: A double click, or presses without a pause, on "try again" send one request, also when the API fails at once. A held Enter key never has two requests running
  and starts at most one per second. Focus stays on the button after a failure, and is on the status text after a success.
- EC7: An old answer that arrives after a newer check began, or after the seller left the page, changes nothing.
- EC8: The browser has no connection: "cannot be reached", and "try again" works when it is back.
- EC9: A screen reader gets every new state through one `role="status"` element, which is there from the first HTML.
- EC10: `/api//example.com/x`, `/api/../x` and an address with `@` never reach another server than `API_URL`. `/apix` shows the not-found page. Unit tests of `proxy()` cover
  these, because Next.js cleans `//` before the proxy runs, and a browser test alone would pass without our protection.
- EC11: `/api/khong-co` gives the backend's 404 in the error shape, not an HTML page.
- EC12: `API_URL` is empty: the default is used. It is not a valid address, or has no `http://`, such as `localhost:8080`: every page still opens, and the status shows
  "cannot be reached".
- EC13: One production build, started with two values of `API_URL`, calls two different backends.
- EC14: A page fails: the menu and the VI/EN switch still work, and the error page appears in the new language after switching.
- EC15: "Try again" on an error page while the cause is still there shows the error page again, not a blank page. Once the cause is gone, it shows the page.
- EC16: The error text and its stack appear neither on the error pages nor, for a failure on the server, in the HTML. The identifier is not shown on the page. It may be in the
  HTML source: it is only a number that finds the entry in the server log.
- EC17: At 320 px, no state and no error page scrolls sideways, in both languages.
- EC18: The browser tests run while `pnpm dev` is running: both keep working, and the container of `pnpm dev` is untouched.
- EC19: Docker is not running, port 3102 is taken or the backend does not start: the browser tests stop with an error that says why, and leave no container of their own.
- EC20: A container is left from an interrupted run: the next run removes it and works. After a normal run, passed or failed, none is left and ports 3100 to 3103 are free.
  The PostgreSQL container may stay, as after `pnpm test`.
- EC21: The same failure comes again at once after "try again": "checking" is visible for at least 1 second before the message returns.
- EC22: The API does not answer: "checking" is still shown 9 seconds after the request began.
- EC23: The seller switches the language while the page is checking: the new page checks again in the new language, and "cannot be reached" does not appear in between.
- EC24: Back to the home page after a failure, when the API works again: the page checks again and shows "available".
- EC25: The computer sleeps during a check: at most 12 seconds after waking, the page shows a result or a failure with "try again". It never stays on "checking". Checked by hand, as far as
  sleep can be imitated.

## Implementation notes
Built as designed in T1 to T6. `pnpm dev` shows the status, and `pnpm test:e2e` runs all browser tests (needs Docker).

**Added to the design**
- `components/error-message.tsx`: both error pages show the same title, text and button, so these are written once.
- Helpers for the browser tests: `ports.ts`, `replaceable-api.ts` and `broken-messages.ts`.
- `breakMessages` accepts an early request for a part of a linked page (header `next-router-prefetch`) without the message group. Next.js sends
  one that holds no messages. The document and the data for "try again" must still contain it.

**Tried by hand** on Windows, 2027-01-02
- AC6: renaming `status`, `code` and `message` in the generated types, one at a time: the type check failed each time.
- AC8: `pnpm dev` with an API that was still starting: the second press on "try again" showed "available", without a reload.
- EC18: all browser tests passed while `pnpm dev` ran, and its container was untouched. `pnpm dev` used its own Compose project for this.
- EC19, EC20: port 3102 taken, Docker not reachable, a left-over container, and a backend that ends at once: a clear error, or a normal run
  for the left-over container. No container stayed. The backend that ends at once takes the full 120 seconds.
- A test failed for each protection that was removed: forwarding, the limit (1 and 30 seconds), the minimum time, the run-time check, the
  button's `aria-disabled`, the check in the press, and the reset when the page is left.
- `service-status.spec.ts` and `error-page.spec.ts`, 5 times with one worker: 140 of 140 passed.

**Time:** 156 browser tests in 43 s, 44 s with starting. Before T4 it was 84 tests in 34 s.

For QA:
- Not tried: GitHub Actions, the database really stopped (EC4), an empty Go build cache, a page that fails on the server (EC16), sleep (EC25),
  a screen reader, Firefox (EC23), and Back in a normal browser (EC24).
- EC7 and coming back to the page have only unit tests with React's `<Activity>`, because there is no second page inside the layout yet.
- `tsc --noEmit` needs `pnpm exec next typegen` once in a fresh checkout.

## SA review
- **Commit reviewed:** `5dd61006b2a5e16678f53c3f9c2e41f67e9d0d06`, compared with the S-004 branch. **Approved** at
  `e0aeac5aa34d5799ed383671727b0dbea74c541a`, after a check of R1 only.
- **Checked by the SA in a copy**, with its own containers and an empty build cache:
  - Lint, 991 web unit tests, and all 156 browser tests with `CI=true` and two workers: passed in 1 minute 27 seconds. No container stayed.
  - `service-status`, `error-page` and `home`, three times with one worker, with every processor core kept busy for the first 2.5 of 3 minutes: 96 of 96 passed.
  - Forwarding: methods, body, cookies and `Authorization` reach the backend, and its cookies come back. A forged `Host`, `X-Forwarded-Host` or
    internal Next.js header did not change the target. `TRACE` gives 500. Only the 10 MB limit for bodies cuts data, as the plan already says.
  - The database really stopped behind the production build: "temporarily unavailable", and "available" after it started and "try again" (Vietnamese only).
  - A failure on the server inside the real `[language]` layout: the Vietnamese error page with light colours, and no error text in the HTML.
- **Required changes and result:**
  - R1, `apps/web/src/lib/api/problem.ts:16-21`: a `switch` with one case and a default is harder to read than an `if`, and SonarQube has a rule against it (S1301). This was a
    mistake in the design. Compare the code with `"unavailable"` directly.
    Result: fixed in `e0aeac5`, with the same behaviour; `problem.test.ts` is unchanged and passes.
- **Dev's points, all accepted:** the two effects, `flushSync` and the press; the shared `error-message.tsx`; the exception for early requests, because the document and
  the data for "try again" are still checked; the full 120 seconds of waiting when the backend ends at once.
- **Optional remarks left open:**
  - `apps/web/src/proxy.ts`: when the backend is not reachable, Next.js writes the whole address to the web server's log, with the query string. So no secret may be in a query string of our API.
  - The backend gets the browser's own `X-Forwarded-For`. E16 and E17 must not trust it, for example to limit logins.
- **For the owner to look at:** the status on the home page and its texts in both languages, also with the API stopped; `pnpm test:e2e` now needs Docker;
  the time of the browser test step in the first pull request run.

## Test results
Tested on 2027-01-02 at `ee4731f`, which has the same code as `e0aeac5`. **Verdict: pass.** No bug found, and no test had to be added.

- **Checks:** `pnpm lint`, `pnpm build` and `pnpm audit` passed. `pnpm test`: 991 web tests passed; the Go results came from Go's cache, because no Go code changed.
  `pnpm test:e2e`: 156 of 156 passed in 44 s. The CI run of the pull request passed, too: 156 browser tests, step 1 min 19 s.
- **By hand** means: the production build in a copy, with its own containers, and the installed Chrome 159 unless it says otherwise.
- **Repeated:** `service-status`, `error-page` and `home`, 3 times with one worker, while another test run kept the computer busy: 96 of 96 passed.
- **Broken on purpose:** 18 changes, one at a time; an automated check failed for each. Forwarding removed; limit 1 s and 30 s; minimum time, body check,
  press guard, clearing in the press, focus after success, old-answer check and reset on leaving removed; `disabled` instead of `aria-disabled`; the API's code shown; the
  error shown; either error page missing; address joined from the path; message group not found in the document, or only in the data for "try again".
- **Not tested:** a real screen reader (EC9), Firefox (EC23, not installed) and real sleep (EC25, only imitated).

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | `home.spec.ts` with the real backend, vi and en; by hand in both languages |
| AC2 | pass | By hand, real database stopped: "DSeller tạm thời gián đoạn. Vui lòng thử lại sau ít phút." / "DSeller is temporarily unavailable. Please try again in a few minutes." API stopped: "Không kết nối được với DSeller. …" / "DSeller cannot be reached. …". Wrong answers: 13 tests in `service-status.spec.ts` |
| AC3 | pass | `service-status.spec.ts` "gives up after 10 seconds…"; fails with a limit of 1 s and of 30 s |
| AC4 | pass | "Checking" is in the first HTML (`home.spec.ts`); "try again" works without a reload, by test and by hand |
| AC5 | pass | `shown-texts.spec.ts` in both languages; unknown, empty and `toString` codes give the general text; the API's message is not on the page |
| AC6 | pass | `status`, `code`, `message` and `error` renamed in the contract one at a time, and the web types generated again: `tsc` failed each time |
| AC7 | pass | CI log: container `dseller-e2e-api` started, both "asks the real backend" tests passed; removing the forwarding makes them fail |
| AC8 | pass | By hand: `pnpm dev` alone, without `API_URL`, showed "available". With an API that was still starting, the second press showed it, without a reload (production build) |
| AC9 | pass | `error-page.spec.ts`, dark theme, vi and en; by hand with a page that really fails on the server |
| EC1 | pass | `service-status.spec.ts`: 500 in the error shape, `toString`, empty code |
| EC2 | pass | `service-status.spec.ts`: every listed answer |
| EC3 | pass | `service-status.spec.ts`: no answer and endless body, both before 12 s |
| EC4 | pass | By hand, vi and en: message after 2.2 to 2.4 s; database started again and "try again": "available", API not restarted. A database that hangs (paused): 2.2 s, vi |
| EC5 | pass | By hand with the real backend, and `service-status.spec.ts` |
| EC6 | pass | By hand: second click after 0, 60, 150 and 250 ms, and three presses in one moment: 1 request each. Enter held for 3.5 s: 4 requests, never two at once. Focus stays on the button, and is on the text after a success |
| EC7 | pass | By hand with a second page added in the copy: a late answer changed nothing; coming back sent 1 request and showed no button. Also unit tests |
| EC8 | pass | `service-status.spec.ts` "works again when the browser's own connection is back" |
| EC9 | pass | By hand: through four changes it is the same, only `role="status"` element; the browser reports it as live "polite", read as a whole. It is in the first HTML. **A real screen reader was not tested** |
| EC10 | pass | Unit tests of `proxy()`; by hand with raw requests: no other server was reached, and `/apix` gave 404 |
| EC11 | pass | `api.spec.ts`; by hand: 404 with code `not_found` |
| EC12 | pass | Empty: unit test and `pnpm dev`. By hand, `nonsense` and `localhost:11080`: page opens, "cannot be reached" |
| EC13 | pass | By hand: one build, two addresses: "available" and "temporarily unavailable" |
| EC14 | pass | `error-page.spec.ts`; by hand with a page that fails on the server |
| EC15 | pass | `error-page.spec.ts`; by hand with a cause on the server that stays. The tests fail when the message group is missing in the document, or only in the data |
| EC16 | pass | By hand: error text and stack not in the HTML and not shown; the identifier is in the HTML source only, as allowed; the text is in the server log |
| EC17 | pass | `layout.spec.ts`, each state at 320 px in both languages; screenshot looked at |
| EC18 | pass | By hand: all 156 passed while `pnpm dev` ran; its container was not restarted, and the page still worked |
| EC19 | pass | By hand: port taken, Docker not reachable (imitated), and a backend without `DATABASE_URL`: exit code 1, clear reason, no container left. The last one takes 2 min 12 s, as accepted |
| EC20 | pass | By hand: a left-over container was removed and the run passed. Nothing stayed after a passed run, a failed run, or Ctrl+C during the build, the backend start and the tests |
| EC21 | pass | By hand: "checking" for 1,011 ms; `service-status.spec.ts` fails without the minimum time |
| EC22 | pass | `service-status.spec.ts`; fails with a limit of 1 s |
| EC23 | pass | `service-status.spec.ts`; by hand in Chrome and Edge. **Firefox was not tested** |
| EC24 | pass | By hand in Chrome and Edge, with a window and without: the page is loaded again and shows "available". These browsers do not keep it in memory because of `no-store`; a page without `no-store` was kept in the same trial |
| EC25 | pass | Imitated: page frozen for 14 s, and the whole browser stopped for 20 s, with and without losing the connection: "cannot be reached" at once after waking, and "try again" worked. **Real sleep was not tested** |

## Bugs
None found.

## Discussion

- Round 1, SA to PO: chose same-origin `/api`, no CORS; asked AC2 to cover answers that do not match the contract.
- Round 2, PO to SA: accepted AC2; clarified AC5 (an unknown error code shows the general message).
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
- S-002 build, SA to PO: suggested a DSeller page for when the web app itself fails. PO added it as AC9; the SA confirms it when designing this story.
- Design round 1, SA to PO: design and edge cases written and the risky parts tried in a copy. Asks the PO to confirm the texts, a small addition to AC8 (one press on "try again" while the backend is still starting), Docker for the browser tests, and that QA checks the stopped database by hand.
- Design round 1, PO to SA: design confirmed. AC8 has the addition, made more exact. Two texts changed: "cannot be reached" no longer suggests that only the seller's network can be the cause, and the error page no longer claims a cause it does not know. Docker, the limits of AC9 and the manual check of the stopped database are accepted; that check goes through the real web app, in both languages, and includes the restart. Asks the SA to state that `/api` is removed from the path when forwarding.
- Round 3, QA to SA: paper check with a prototype; six gaps (G1 to G6), among them that a repeated failure cannot be noticed and that a double click sends two requests.
- Round 3, SA to QA and PO: all six gaps settled in the design. "Checking" lasts at least 1 second after "try again" (G1); the button stays, without effect, while checking, tried in a copy (G2); both
  guards and cleanups made exact (G3, G5, G6); the identifier may be in the HTML source (G4). EC21 to EC25 added. One difference with QA: a held Enter key may start a new check
  each second. The PO's request about `/api` is in "Forwarding". No criterion changed.
- Round 5, QA to SA: agreed; QA will check by hand whether Back in a normal browser shows an old failure (EC24).
- Round 6, Dev to SA: design can be built; asked about coming back to the page, the text test of the global error page, a small API test and the 320 px check.
- Round 6, SA to Dev: all four recommendations accepted and added to the design, as are Dev's additions; approach confirmed, build can start. Coming back to the page must send exactly one request.
- Round 7, SA to Dev: reviewed in full; one required change (R1, a `switch` with one case, which the design had asked for). Dev's five points are accepted.
- Round 8, SA to Dev and QA: R1 is fixed and broke nothing; approved at `e0aeac5`.
- Acceptance, PO to all: accepted. AC1 to AC9 have evidence, and the condition for the stopped database is met. A real screen reader, Firefox and real sleep stay untested; no criterion needs them, and the risk is small for one status text. Listen with a real screen reader and try Firefox before the first pilot shop.
