---
type: Story
title: "S-005: the web app calls the API"
description: The home page shows whether DSeller is available, through the first call generated from the contract.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: [S-003, S-004]
x-dseller-branch: ""
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T13:32:57Z" }
---

# S-005: the web app calls the API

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
  see AC1 locally.
- AC9: When a page of the web app fails unexpectedly in the production build, the seller sees a DSeller
  error page in the chosen language, with the light colours also on a dark computer theme, a way to try
  again and no technical details. When the shared layout itself fails, the same holds, except that the
  text may be in Vietnamese whatever the chosen language.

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

- Round 1, SA to PO: chose same-origin `/api`, no CORS; asked AC2 to cover answers that do not match the contract.
- Round 2, PO to SA: accepted AC2; clarified AC5 (an unknown error code shows the general message).
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
- S-002 build, SA to PO: suggested a DSeller page for when the web app itself fails. PO added it as AC9; the SA confirms it when designing this story.
