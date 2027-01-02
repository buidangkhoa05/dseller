---
type: Story
title: "S-002: design tokens and page layout"
description: Every later screen gets the same DSeller colours, font and responsive layout.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: [S-001]
x-dseller-branch: ""
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:28:00Z" }
---

# S-002: design tokens and page layout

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
A seller sees one consistent DSeller application on a computer and on a phone. Later stories add a
screen by adding its content and one menu entry, without designing the page around it again.

## Scope
In:
- Colour tokens in three layers, as in
  [decision 0006](../../decisions/0006-ui-languages-and-design-tokens.md), based on `mockup/tokens.css`
- A font that supports Vietnamese (the mockup uses Be Vietnam Pro; the starter fonts load Latin only)
- The layout every screen shares: top bar, side menu, content area, skip link
- Light theme only, like the mockup

Out: menu entries for screens that do not exist yet, chart tokens, shop name, account menu,
notifications, assistant, login page, dark theme, a general component library.

## Acceptance criteria
- AC1: Primitive, semantic and component tokens are defined, and the primary colour is `#4f46e5`.
- AC2: Outside the token definitions, no file in `apps/web/src` contains a literal colour or uses a
  primitive token or a default Tailwind palette colour. An automated check in CI fails when one does.
- AC3: At 1280 px wide the side menu is visible next to the content. At 375 px it is hidden, and a
  menu button opens and closes it.
- AC4: At 375 px the open menu closes with Escape, and focus returns to the menu button. The button
  tells assistive technology whether the menu is open.
- AC5: At 320, 375, 768 and 1280 px the page does not scroll sideways.
- AC6: With the keyboard only, the first focusable element is a skip link that moves focus to the
  content, and every focusable element shows a visible focus mark.
- AC7: The current page is marked in the menu both visually and for assistive technology, and the
  menu contains no link to a page that does not exist.
- AC8: The text "Sữa rửa mặt dịu nhẹ, giá tốt nhất ở đây" is drawn entirely in the chosen font, with
  no fallback font for accented letters.
- AC9: An automated accessibility check of the page in a browser test reports no WCAG 2.1 A or AA
  violation, including text contrast.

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

- Round 1, SA to PO: agreed; asked that AC2 is an automated check.
- Round 2, PO to SA: accepted; AC2 is an automated check.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
