---
type: Story
title: "S-005: the web app calls the API"
description: The home page shows whether DSeller is available, through the first call generated from the contract.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: [S-003, S-004]
x-dseller-branch: "story/s-005-web-calls-api"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T20:07:54Z" }
---

# S-005: the web app calls the API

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
- Renaming `status` or `code` in the generated types made the type check fail.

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
| `apps/web/playwright.config.ts`, `apps/web/e2e/` | Two web servers, `start-api.ts`, `service-status.spec.ts`, `error-page.spec.ts`, `page-states.ts` |

Unit tests go next to the new files. `quality.yml`, `compose.yaml` and the Go code do not change.

### Forwarding (AC8)
- `API_URL` holds the backend's address, without a path. Default, also when empty: `http://127.0.0.1:8080`. It is read on each request,
  so one build works everywhere. `rewrites` in `next.config.ts` are not used: Next.js stores them in the build.
- Build the target by setting `pathname` and `search` on a `URL` made from `API_URL`. Never join texts or pass the path as
  the first argument of `new URL()`: a path such as `//example.com` would then choose another server.
- This comes before the language rewrite, only for `/api` and `/api/...`, not `/apix`. Set `Cache-Control: private, no-store`, as for pages.
- Next.js gives up after 30 seconds, later than the web function, so it needs no setting.
- **Accepted:** the response header `x-middleware-rewrite` shows the backend's address. It is no secret, and the backend must be protected by the
  network, not by a hidden address. E17 can remove the header in front of the web server.
- **Refused:** CORS (a second public address and more rules), and a route handler that copies requests (our own code for headers, streams and aborts).

### Calling the API (AC2, AC3, AC5, AC6)
- `callApi(path, isExpected)` returns a result and never throws: `{ ok: true, data }` or `{ ok: false, problem }`. A problem is
  `{ kind: "unreachable" }` or `{ kind: "refused", code }`, so a code from the API can never be confused with our own.
- It uses `fetch` with `cache: "no-store"` and `AbortSignal.timeout(10_000)`, which also covers reading the body.
- **Checked at run time**, because types are gone by then:
  1. a 2xx status and a body that `isExpected` accepts: the data;
  2. any other status and a body in the shared error shape: `refused` with its code. So a 500 after a panic works although the contract does not list it;
  3. everything else, also an error shape with status 200: `unreachable`.
- **Type guards by hand:** read the body as `Partial<GetReadinessResponse>` and compare `status` with `"ok"`; the same for `ErrorResponse`.
  Not as `Record<string, unknown>`: then a renamed field would still compile. Take the path's type from `GetReadinessData["url"]`. A validation library is not worth it for two
  shapes; look again when E10 adds product data.
- `problem.ts`: `unreachable` and the code `unavailable` have their own text, and every other code gives `general`. Use a `switch`, not a lookup in an object,
  where a code such as `toString` finds something. Never use the API's `message`.

### Service status (AC1 to AC4)
- A client component. The first HTML already shows "checking". An effect with the number of the attempt as dependency calls
  `getReadiness()`; its cleanup makes an old answer count for nothing and sets the state back to "checking". "Try again" only raises the number.
- The text is in an element with `role="status"` that always exists, so that a screen reader announces each change. The button is outside it.
- The button exists only after a failure. A press moves focus to the text (`tabIndex={-1}`) before the button disappears, so focus is never lost and
  a double click sends one request.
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
- Both use `role="alert"` and one `h1`, and never show `error`. Next.js already writes it to the server log or the browser console.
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
  function returns the one that removes the container. On a failure it prints the container's log and removes it too.
- **Not a `webServer` entry:** Playwright kills the Docker command, and the container would stay. Leave `import.meta` out of this file: Playwright could not load it.
- It works next to `pnpm dev` and uses the local database `dseller`, as `pnpm test` does. That is safe because `/readyz` only reads. **The first
  browser test that writes data needs its own database.**
- **All tests on port 3100 use the real backend**, not only the one for AC1: the test for an empty browser console fails without an API.
- **Failures with the real forwarding** (`service-status.spec.ts`, port 3101): API stopped and started again, 503, the wrong answers of EC2, and one test of 10
  seconds that opens two pages, one without an answer and one with an endless body. Only this file uses port 3103, and the tests of a file run one after another.
- **The database really stopped** is checked by QA by hand. Stopping it in the automated tests would disturb all others. The 503 itself is covered by the Go tests.
- **A failing page without shipping one:** the test changes the page on its way to the browser. It renames the message group `serviceStatus` in the HTML, and the status then
  throws (`error.tsx`); renaming `shell` breaks the layout (`global-error.tsx`). Change only the document, not the data requests of the links, and fail when nothing was replaced.
- **Texts and accessibility:** `page-states.ts` lists checking, unavailable, unreachable, general, error page and global error page, each with the way to open it (`page.route`
  is fine here). `shown-texts.spec.ts` and `accessibility.spec.ts` open each in both languages; the global error page is always compared with `vi.json`. Wait
  for the expected text, not for `networkidle`, which never comes while checking. Colours, accents, messages and lint cover the new files without a change, and the page list stays the same.

Risks:
- **CI time:** today 3 to 3.5 minutes. The SA expects 30 to 60 seconds more, not measured: starting the API, one 10-second test and the new states. No extra job: it would install and build everything again.
- `pnpm test:e2e` needs Docker from now on.

### Tasks
- [ ] T1: forward `/api`, with unit tests (commit 1)
- [ ] T2: `callApi`, `getReadiness` and the problem texts, with unit tests (commit 2)
- [ ] T3: start the real backend for the browser tests (commit 3)
- [ ] T4: service status on the home page, with unit and browser tests and its states in the text and accessibility tests (commit 4)
- [ ] T5: both error pages, with browser tests and their states (commit 5)
- [ ] T6: docs: local environment page (`API_URL`, ports, Docker for `test:e2e`), decision 0011, `AGENTS.md`, `apps/web/README.md` (how to call the API), `docs/log.md` (commit 6)

## Edge cases
- EC1: The API answers a 500 in the shared error shape, which the contract does not list for `/readyz`: general message. The same for an
  unknown, empty or odd code such as `toString`. The API's `message` is nowhere on the page.
- EC2: Each of these shows "cannot be reached": plain-text 500, HTML with status 200, empty body, `null`, JSON with another field or value, the error shape
  with status 200, an error without a code, and an answer that is cut off.
- EC3: The API accepts the request and never answers, or sends headers and then a body that never ends: "cannot be reached" after 10 seconds, not later than 12.
- EC4: The database stops while the API runs: "temporarily unavailable" after about 2 seconds. It starts again: "try again" shows "available", without restarting the API.
- EC5: The API starts after the page was opened: "try again" shows "available" without a page reload.
- EC6: A double click or a held Enter key on "try again" sends one request. Focus is then on the status text, not lost.
- EC7: An old answer that arrives after a newer check began, or after the seller left the page, changes nothing.
- EC8: The browser has no connection: "cannot be reached", and "try again" works when it is back.
- EC9: A screen reader gets every new state through one `role="status"` element, which is there from the first HTML.
- EC10: `/api//example.com/x`, `/api/../x` and an address with `@` never reach another server than `API_URL`. `/apix` shows the not-found page.
- EC11: `/api/khong-co` gives the backend's 404 in the error shape, not an HTML page.
- EC12: `API_URL` is empty: the default is used. It is not a valid address: every page still opens, and the status shows "cannot be reached".
- EC13: One production build, started with two values of `API_URL`, calls two different backends.
- EC14: A page fails: the menu and the VI/EN switch still work, and the error page appears in the new language after switching.
- EC15: "Try again" on an error page while the cause is still there shows the error page again, not a blank page.
- EC16: The error text, its stack and its identifier appear neither on the error pages nor, for a failure on the server, in the HTML.
- EC17: At 320 px, no state and no error page scrolls sideways, in both languages.
- EC18: The browser tests run while `pnpm dev` is running: both keep working, and the container of `pnpm dev` is untouched.
- EC19: Docker is not running, port 3102 is taken or the backend does not start: the browser tests stop with an error that says why, and leave no container of their own.
- EC20: A container is left from an interrupted run: the next run removes it and works. After a normal run, passed or failed, none is left and ports 3100 to 3103 are free.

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

- Round 1, SA to PO: chose same-origin `/api`, no CORS; asked AC2 to cover answers that do not match the contract.
- Round 2, PO to SA: accepted AC2; clarified AC5 (an unknown error code shows the general message).
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
- S-002 build, SA to PO: suggested a DSeller page for when the web app itself fails. PO added it as AC9; the SA confirms it when designing this story.
- Design round 1, SA to PO: design and edge cases written and the risky parts tried in a copy. Asks the PO to confirm the texts, a small addition to AC8 (one press on "try again" while the backend is still starting), Docker for the browser tests, and that QA checks the stopped database by hand.
- Design round 1, PO to SA: design confirmed. AC8 has the addition, made more exact. Two texts changed: "cannot be reached" no longer suggests that only the seller's network can be the cause, and the error page no longer claims a cause it does not know. Docker, the limits of AC9 and the manual check of the stopped database are accepted; that check goes through the real web app, in both languages, and includes the restart. Asks the SA to state that `/api` is removed from the path when forwarding.
