---
type: Story
title: "S-003: Vietnamese and English interface"
description: Sellers use the interface in Vietnamese by default and can switch to English.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: [S-002]
x-dseller-branch: ""
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:07:00Z" }
---

# S-003: Vietnamese and English interface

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
A seller reads the interface in Vietnamese, or switches to English and stays in English. Later
screens only add messages, and a forgotten translation is found before it is merged.

## Scope
In:
- Interface text through message keys, in Vietnamese (default) and English, as in
  [decision 0006](../../decisions/0006-ui-languages-and-design-tokens.md)
- A VI/EN switch in the top bar
- A check that both languages have the same message keys

Out: translating what sellers write (product names, descriptions), other languages, saving the
language in an account (there is no login yet), number and currency formats (added by the first story
that shows a price).

## Acceptance criteria
- AC1: A first visit shows Vietnamese, also when the browser prefers English.
- AC2: The VI/EN switch changes all interface text on the page, including the page title and the
  labels read by assistive technology.
- AC3: The chosen language is kept after a reload, after moving to another page, and after closing
  and reopening the browser.
- AC4: The page declares its language correctly (`vi` or `en`), and the first HTML sent by the server
  is already in the chosen language, so the text does not change after loading.
- AC5: An unknown or damaged stored language value shows Vietnamese, without an error.
- AC6: A message key that is missing in one language makes an automated check fail in CI, and the
  failure names the key and the language.
- AC7: No interface text is written directly in a component; each comes from a message key. The
  brand name "DSeller" and the labels "VI" and "EN" are exceptions.
- AC8: The switch works with the keyboard and tells assistive technology which language is selected.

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

- Round 1, SA to PO: agreed; language is stored in a cookie, not in the URL.
- Round 2, PO to SA: agreed, no change.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
