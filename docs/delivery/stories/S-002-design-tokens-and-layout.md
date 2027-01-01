---
type: Story
title: "S-002: design tokens and page layout"
description: Every later screen gets the same DSeller colours, font and responsive layout.
tags: [delivery, e01]
status: draft
x-dseller-state: testing
x-dseller-epic: E01
x-dseller-depends-on: [S-001]
x-dseller-branch: "story/s-002-design-tokens-and-layout"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T13:50:34Z" }
---

# S-002: design tokens and page layout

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
A seller sees one consistent DSeller application on a computer and on a phone. Later stories add a
screen by adding its content and one menu entry, without designing the page around it again.

## Scope
In:
- Colour tokens in three layers, as in
  [decision 0006](../../decisions/0006-ui-languages-and-design-tokens.md), based on `mockup/tokens.css`
- A font that supports Vietnamese (the mockup uses Be Vietnam Pro; the starter fonts load Latin only)
- The layout every screen shares: top bar, side menu, content area, skip link
- Light theme only, like the mockup
- A short Vietnamese page for an unknown address, inside the same layout, with a link home (EC7, EC8)

Accepted differences from the mockup: on a phone the menu pushes the content down instead of sliding over
it, and the top bar scrolls with the page; on a computer the top bar has the full width and holds the brand;
the only menu entry is "Trang chủ", because the overview ("Tổng quan") does not exist yet.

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
Plain CSS variables, one client component and tests. No design pattern and no component library are needed.

**What the SA tried** on 2027-01-01 on the owner's computer, in copies outside the repository, against the
production build in Chromium: tokens, font, layout, colour check, axe and the not-found page below. All worked,
after the corrections described here. A second copy imitated the S-003 rewrite and a page with a parameter in its
address. Not tried: GitHub Actions, a build without internet, a screen reader, a real phone, and
`pnpm dev`.

| File | Change |
|---|---|
| `apps/web/src/app/tokens.css` | New: the three token layers, the only file that may hold literal colours |
| `apps/web/src/app/globals.css` | Imports Tailwind and the tokens; body colours and font; the focus mark |
| `apps/web/src/app/layout.tsx` | Loads the font and wraps every page in `AppShell` |
| `apps/web/src/components/app-shell/` | New: `app-shell.tsx`, `menu-links.tsx`, `menu-entries.ts` and a unit test |
| `apps/web/src/app/page.tsx` | Loses its own `<main>`, because the shell has it. Text stays the same |
| `apps/web/src/app/not-found.tsx` | New: short Vietnamese page for an unknown address, with a link home |
| `apps/web/checks/` | New: `colour-rules.ts` and `colours.test.ts` (AC2) |
| `apps/web/vitest.config.mts`, `sonar-project.properties` | Also run `checks/**/*.test.ts`; add `apps/web/checks` to `sonar.tests` and `apps/web/checks/**` to `sonar.test.inclusions` |
| `apps/web/e2e/` | New `layout.spec.ts`; `home.spec.ts` loses the starter-leftover test |
| `apps/web/package.json`, `pnpm-lock.yaml` | `@axe-core/playwright` 4.14.1, exact version, development only |

### Tokens (AC1)
- **Primitive:** in `:root`, named `--primitive-indigo-600` and so on, with the values of `mockup/tokens.css`. Outside
  Tailwind's `@theme`, so no utility class exists for them, and the prefix makes them easy to find.
- **Semantic:** in `@theme static`, starting with `--color-*: initial`, which removes Tailwind's default palette. Take
  the names and values from the mockup, including success, warning, danger and info. Leave out `--chart-*`
  and `--smart-*`, and every primitive that is then unused. `static` keeps tokens that no class uses yet.
- **Component:** in the same `@theme`, only for what this story builds: current menu item (background, text),
  side menu width 232 px, top bar height 56 px, corner radius. They refer to semantic tokens, never to primitives. Names follow Tailwind's groups, so they become classes:
  `--color-menu-current`, `--color-menu-current-text`, `--spacing-side-menu`, `--spacing-top-bar`, `--radius-control`.
- The SA calculated the mockup's text pairs: the lowest is 5.66:1 (danger on its soft background), so all pass AA.
  `--color-border` has only 1.29:1 on white: use it for decoration, and `--color-border-field` (3.96:1) for inputs.
- Write `@import "tailwindcss" source("../")`, so that class names in tests and checks outside `src` add no CSS.

### Colour check (AC2)
A Vitest test, so `pnpm test` and the existing CI step run it. It reads every text file in `src` except
`tokens.css`, and lists file, line, rule and text for each problem:
1. hex colour; 2. colour function (`rgb(`, `oklch(` and the others; `color-mix(` of tokens is allowed);
3. default palette class or variable, with the names taken from `tailwindcss/colors`, including `black` and `white`;
4. `--primitive-`; 5. a CSS colour name as the value of a colour property, SVG attribute or `[...]` class.

It is needed besides the removed palette: `bg-red-500` then gives no colour and **no error**. Rule 5 looks at the
property, so the word "red" in a text is allowed. Rule 3 reports `-black` and `-white` after every prefix except
`font-`, which is a font weight; a list of colour prefixes could miss one without notice. Rule 1 skips only
`href="#..."`, `url(#...)` and character entities such as `&#169;`. Use the full list of CSS colour names. The rules have their own
examples that must and must not match. They sit outside `src`, so the check has no exception for itself.

Known limits, accepted: a comment such as `#123` is reported and must be reworded; rule 5 reads one line at a time, so
a colour name on the line after its property is not found.

### Font (AC8)
`Be_Vietnam_Pro` from `next/font/google`, subsets `latin` and `vietnamese`, weights 400 and 600, as a CSS variable
on `<html>` that `--font-sans` uses. Body text is `0.875rem`: 14 px by default, as in the
mockup, and it follows the reader's browser font size. Next.js downloads the font during the
build and serves it itself; the SA saw no request to another server in the browser. Chromium reported only Be Vietnam Pro
for the AC8 text in both weights, also with "₫".

Seller text in decomposed Unicode (NFD) does **not** pass: the accents of "ố" and "ấ" came from Arial. Our own texts
must be NFC. Storing seller text as NFC belongs to E10, E11 and E12; see the notes in
[E01](../planning/E01.md).

### Layout (AC3 to AC7)
- **Order in the page:** skip link, top bar (menu button, brand link), menu (`<nav aria-label="Menu chính">`),
  `<main id="content" tabIndex={-1}>`. From 1024 px a grid puts the menu beside the content, and top bar and menu are
  sticky. The full-width top bar holds the brand once, unlike the mockup.
- **Below 1024 px the menu opens in the page flow** under the top bar and pushes the content down. The top bar scrolls
  with the page there. This differs from the mockup's sliding panel on purpose: nothing is covered, so no focus trap,
  backdrop or `inert` is needed, and resizing while it is open is harmless.
- **State:** one `isOpen` in `AppShell`, a client component that receives the page as `children`, so pages stay
  server components. Showing and hiding uses `hidden`/`block` and `lg:block`, never JavaScript width checks.
- **Closing:** button; Escape anywhere on the page, which also focuses the button; following a menu link or the
  brand link, which focuses `<main>`. Both links use the same handler, which does nothing while the menu is closed. Use
  `onNavigate` of `next/link`, not `onClick`, so Ctrl+click leaves the menu open. Links inside the content do not close
  the menu, because it covers nothing. `onNavigate` does not run in Vitest: test following a link in the browser.
- **Escape listener:** one `keydown` listener on `document`, only while the menu is open.
- **Button:** constant name "Menu", `aria-expanded`, `aria-controls`; icon as inline SVG with `currentColor`, hidden from
  assistive technology; 44 px in size.
- **Entries:** `menu-entries.ts` has one entry: "Trang chủ", `/`, segment `null`. A later story adds one line.
- **Current page:** compare the entry's segment with `useSelectedLayoutSegment()`, **not** `usePathname()`. In the imitated
  S-003 rewrite, `usePathname()` gave `/vi` for `/`; the segment was right on server and client. Mark it with
  `aria-current="page"`, a background and a heavier weight.
- **Suspense:** only `menu-links.tsx` calls that hook, inside `<Suspense>` whose fallback is the same list without a mark.
  Without it, the first page with an unknown parameter (`/san-pham/[id]`) breaks the build.
- **Focus mark:** one global `:focus-visible` rule, 3 px outline in `--color-focus`. No `outline-none` anywhere. On
  `<main>` the outline sits inside the edge. `<main>` gets a scroll margin of the top bar's height from 1024 px.
- **No sideways scroll:** `min-w-0` and `wrap-break-word` on `<main>`, and `minmax(0,1fr)` for its column. Later wide tables
  scroll inside their own box. Do not hide the problem with `overflow-x: hidden` on the page.
- **Not found:** the default Next.js page is English and, when the computer uses a dark theme, turns the body
  black. Our own page prevents both. S-003 must check it again when it moves the root layout.

Risks:
- The build now needs internet access to Google Fonts. If that makes CI unreliable, commit the font files and
  use `next/font/local`.
- Text is still written in components. Keep it in the few files above, so that S-003 can move it to message keys.

### Tasks
- [x] T1: tokens, font, global styles (commit 1)
- [x] T2: colour check with its examples, Vitest and SonarQube settings (commit 2)
- [x] T3: shared layout with menu, home page inside it, unit test and browser tests for AC3 to AC8; remove the
  starter-leftover test, keep the no-icon test (commit 3)
- [x] T4: not-found page with a browser test (commit 4)
- [x] T5: axe check with the tags `wcag2a`, `wcag2aa`, `wcag21a`, `wcag21aa` on the home page at 1280 px and at 375 px
  with the menu closed and open, and on the not-found page (commit 5)
- [x] T6: docs: decision 0006 (where tokens live, layers, the check), decision 0011 (axe in use), a short "Add a
  screen" part in `apps/web/README.md`, and the internet need in the local environment page (commit 6)

## Edge cases
- EC1: At 320, 375 and 768 px the page does not scroll sideways with the menu open either, and not with a word of 400
  characters in the content.
- EC2: Escape closes the menu when focus is on a menu link, on the button or nowhere. With the menu closed, Escape
  changes nothing and does not move focus.
- EC3: The menu is open at 375 px and the window becomes 1280 px wide: the menu stays visible beside the content and the
  button disappears. Escape there does not hide the menu.
- EC4: Following a menu link or the brand link at 375 px, also to the current page, closes the menu and puts focus on the
  content. From the page for an unknown address, the browser loads the new page completely: the menu is closed there and
  focus starts at the top, as on any new page. Ctrl+click opens a tab and leaves the menu open.
- EC5: The closed menu at 375 px cannot be reached with Tab or by a screen reader.
- EC6: The skip link works twice in a row, and after scrolling down at 1280 px the start of the content is not covered
  by the top bar.
- EC7: An unknown address such as `/khong-co` answers 404 and shows a Vietnamese message inside the layout, with no
  menu entry marked as current.
- EC8: With a dark computer theme, home page and not-found page keep the light colours.
- EC9: The text of AC8 uses only the chosen font in weight 600 too, and with "₫". The browser asks no other
  server for a font.
- EC10: The colour check fails for each of: `#fff`, `rgb(0 0 0 / .5)`, `bg-red-500`, `hover:bg-slate-50/20`, `text-white`,
  `bg-[#fff]`, `bg-[red]`, `bg-(--primitive-indigo-600)`, `var(--color-red-500)`, `var(--color-white)`, `color: red`,
  `border: 1px solid red`, `style={{ color: "red" }}`, `shadow-[0_0_4px_red]` and `fill="black"`, also in a `.css` or `.svg` file in a new folder. The message names the file and line.
- EC11: The colour check accepts `href="#content"`, `bg-transparent`, `currentColor`, `whitespace-nowrap`,
  `bg-primary/50`, `font-black`, `href="#add"`, `fill="url(#fade)"`, `&#169;` and the words "Red shoes" or "Áo màu đỏ" in a text.
- EC12: The colour check fails when it finds no files to read, instead of passing.
- EC13: With reduced motion set in the system, nothing moves. The layout has no animation, so this stays true by default.
- EC14: The browser console shows no error, including hydration errors, on the home page at 375 and 1280 px.

## Implementation notes
Built as designed in T1 to T6. Small additions to the design:
- The browser tests are split by subject: `design.spec.ts` (colours, font), `layout.spec.ts`, `not-found.spec.ts` and
  `accessibility.spec.ts`. What they share is in `e2e/shell.ts`.
- The colour check also finds a colour next to an underscore, as in `[box-shadow:0_0_4px_red]`, and skips binary files.
  Another limit of rule 5: in `a ? "x" : "red"`, only the first quoted value is read.

How to run: `pnpm test` and `pnpm test:e2e`. The first build needs internet access for the font.

Checked by Dev on the owner's computer:
- **Tests failed first:** the colour examples and the layout unit tests against empty versions, and the browser tests against
  the page before each change. Four kinds passed from the start, because nothing was wrong yet: requests to other
  servers, console errors, sideways scroll of the not-found page, and axe on the finished pages. The unit test of the
  not-found page came after the page; it failed when the link was broken.
- **Colour check:** each of the five rules was broken once in `page.tsx`, and one in a new `.css` file. Each run failed
  and named the file and line.
- **axe:** a text in the pale border colour made the check fail with `color-contrast`.
- **By hand, not in a test:** from a temporary page `/san-pham/[id]`, menu and brand link closed the menu and focused the
  content (EC4); no element has a transition or animation (EC13). That page built, and is removed.

For QA:
- **Not checked:** a screen reader, a real phone, and a build without internet.
- **Open until CI has run:** the font download there, and that SonarQube reads `apps/web/checks` as test code.
- **Unit test coverage of `src`:** 81 % of lines, 70 % of branches. `layout.tsx` has 0 %, because only the browser tests run it, and following a link
  cannot run in Vitest. SonarQube counts only unit tests, so its quality gate may complain about coverage.
- Chromium logs the 404 status of an unknown address as a console error, so EC14 covers only the home page.

## SA review
- **Commit reviewed:** `3b9a07b`, range `cb2800c..3b9a07b`. **Approved** on 2027-01-01, before CI ran.
- **Required changes and result:** none.
- **Rerun by the SA:** `pnpm lint`, the web unit tests with coverage (60 passed) and `pnpm audit` (no known
  vulnerabilities) in the repository. In a copy outside it, with a temporary second menu entry and a page `/san-pham/[id]`:
  the production build and all 34 browser tests passed. There the menu marked the right entry when the page was opened directly, after
  following a link and after going back, without console errors. Home page and not-found page looked right in screenshots at 320, 375, 768 and
  1280 px. Not rerun: the Go tests (no Go code changed), `pnpm dev`, and breaking each colour rule in a real file.
- **Additions to the design, accepted:** browser tests split by subject with shared helpers, and the colour check's
  underscore, binary file and exact path rules.
- **Optional remarks left open:**
  - `apps/web/checks/colour-rules.ts:37-44`: a colour name inside CSS `filter: drop-shadow(0 0 2px red)` is not found,
    because `filter` is not in the list of properties. Adding `[\w-]*filter` closes this.
  - `apps/web/checks/colour-rules.ts:50`: the known limit for `a ? "x" : "red"`. Hex colours, colour functions and palette
    classes are found there; only colour names are missed.
  - `apps/web/checks/colour-rules.ts:57`: `href="/#add"` is reported as a colour. This is a loud false alarm, to be fixed when such a link exists.
  - `apps/web/e2e/layout.spec.ts:115-122`: the focus marks are tested at 375 px only. The SA saw them at 1280 px too.
- **If SonarQube's quality gate fails on coverage** (limit: 80 % of new code):
  - The SA expects about 83 %, because unchanged lines do not count. `layout.tsx` then has one uncovered new line.
  - If it fails, Dev adds a unit test that the menu marks no entry on a page outside the menu (AC7, EC7), by
    replacing only `useSelectedLayoutSegment`. The SA tried it: even if all of `src` counted as new, the result is about 80.4 %.
  - Do not exclude `layout.tsx` or lower the limit. If the gate still fails, the pull request stays a draft and the owner decides.
- **For the owner to look at:**
  - The look of the page on a computer and a phone, and the accepted differences from the mockup under Scope.
  - The Vietnamese texts: "Chuyển đến nội dung", "Trang chủ", "Không tìm thấy trang", "Địa chỉ này không đúng hoặc trang
    không còn nữa." and "Về trang chủ".
  - Building the web app now needs internet access to Google Fonts, also in CI.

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
- Design round 1, SA to PO: design and edge cases written, no criterion changes. Asks to add a Vietnamese page for unknown addresses, and to accept a phone menu that pushes the content down and a full-width top bar.
- Design round 1, PO to SA: confirmed. The unknown-address page is in scope, and three differences from the mockup are written under Scope. Storing seller text as NFC is noted for E10, E11 and E12.
- Build round 1, Dev to SA: a prototype of the design works. Five questions: focus after leaving the unknown-address page, brand link while the menu is open, SonarQube setting for `checks/`, more examples for the colour check, body size in rem.
- Build round 1, Dev to PO: proposes the text of the unknown-address page and the skip link.
- Build round 1, SA to Dev: approach confirmed, Dev may build. All five accepted; the colour check reports `black` and `white` after every prefix except `font-`, so nothing is missed by a list.
- Build round 1, PO to Dev: text accepted as proposed. The skip link says "Chuyển đến nội dung", not the mockup's "Bỏ qua menu", because it says where the seller lands.
- Build round 2, Dev to SA: built in 8 commits, all local checks pass with 60 unit and 34 browser tests. Dev warns that SonarQube may ask for more unit test coverage, because browser tests are not counted.
- Build round 2, SA to Dev: approved at `3b9a07b` with no required changes. `layout.tsx` stays in the coverage report; if the SonarQube gate fails, Dev adds a unit test for a page outside the menu.
