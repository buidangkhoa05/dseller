---
type: Story
title: "S-002: design tokens and page layout"
description: Every later screen gets the same DSeller colours, font and responsive layout.
tags: [delivery, e01]
status: draft
x-dseller-state: done
x-dseller-epic: E01
x-dseller-depends-on: [S-001]
x-dseller-branch: "story/s-002-design-tokens-and-layout"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T14:27:07Z" }
---

# S-002: design tokens and page layout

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
  primitive token or a default Tailwind palette colour. An automated check in CI fails for every form that
  developers normally write, also when a value continues on the next lines. The rare forms it cannot find
  are listed under "Colour check (AC2)". They are still not allowed, so the code review looks for them.
  `transparent`, `currentColor` and system colours such as `CanvasText` are not literal colours.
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
`tokens.css`, and lists file, line, rule and text for each problem. Before the rules, it turns percent codes back into
characters (`%22` into `"`, `%23` into `#`, `%20` into a space), so that an encoded image address is read like any other text:
1. **Hex colour.**
2. **Colour function:** `rgb(`, `oklch(`, `device-cmyk(` and the others. `color-mix(` of tokens is allowed.
3. **Default palette** class or variable, with the names taken from `tailwindcss/colors`, including `black` and `white`,
   also as `colors.red.500`, and the import of `tailwindcss/colors` itself.
4. **Primitive token:** `--primitive-`.
5. **CSS colour name:** every name that stands as a word of its own, **wherever it is**. In `.css` and `.svg` files in any
   case, in other files in lowercase. A name does not count when it touches one of these characters, because it is then part
   of something else: `-`, `.`, `#` or `/` before it (`my-red`, `.red`, `#red`, `/red`); `-`, `.` or `(` after it (`red-zone`,
   `red.png`, `tan(`); or a colon after it, also with a space between (`{ red: 2 }`).

**One principle, after bugs B1 to B3:** a rule looks at the colour itself and never at what is around it. Three times a rule
that tried to recognise the place of a colour (a class, a property, the end of a value) missed a normal form. So no rule
may depend on a property name, quotes, brackets or the end of a value. In a class, `_` is a space, so no rule may treat `_` as part of a
word. A false alarm is better than a miss, because it is loud and a rename solves it.

**Where a colour can stand.** The test combines every kind of colour with every place below. A place found later is one more line.

| File | Places |
|---|---|
| `.css` | One value; after other values; on a later line; custom property; fallback in `var()`; gradient, shadow, filter, `color-mix()`, `light-dark()`; class in `@apply`; `@property`; image address with plain quotes; fully encoded image address (`%22`, `%27`, `%20`, `%23`); after a `url()`; before `!important` |
| `.tsx`, `.ts` | Class, also inside a function, condition or template, or with an encoded image address; `style` with one value, a value with spaces, a condition, a template with `${...}`, quotes inside quotes, text joined with `+`, or a value over several lines; constant without a property name; list, map, type and default value; SVG attribute and other component property; `<style>` text; `cssText`, `setProperty`, canvas; `themeColor` |
| `.svg` | Attribute, `style` attribute, `<style>` text, list of values, value on a later line |
| `.json` | Text value |

It is needed besides the removed palette: `bg-red-500` then gives no colour and **no error**. Rule 3 reports `-black`
and `-white` after every prefix except `font-`, which is a font weight. Rule 1 skips only `href="#..."`, `url(#...)` and
character entities such as `&#169;`. Use the full list of CSS colour names. The rules have their own examples that must
and must not match. They sit outside `src`, so the check has no exception for itself.

**Limits, accepted by the PO.** The check is not a CSS or TypeScript parser. A colour it misses is still not allowed, so the
SA looks for these forms in the code review.
- **Not found:**
  - outside `.css` and `.svg` files, a colour name with a capital letter, such as `color: "Red"`;
  - a colour name that touches a letter, a digit or one of the characters in rule 5, such as `/* x */red`;
  - a colour put together by code, such as `"#" + value` or `bg-${tone}-500`, or written as a number, such as `0xff0000`;
  - a colour inside a binary or base64 file.
- **Reported although it is no colour:**
  - a lowercase colour name in ordinary text, a comment or a variable name, such as `variant="gold"` or "a white background".
    This includes Vietnamese: "tan" is a colour name and an ordinary word, as in "Sữa tan trong nước";
  - in `.css` and `.svg` files also with a capital letter, such as `<title>Red shoes</title>`;
  - `#` with 3, 4, 6 or 8 digits or letters from a to f, such as `#123` in a comment, `href="/#add"` or `querySelector("#add")`.

  Reword or rename it, but never text that a seller reads, or product data; then the check changes.
- **Not a literal colour:** `transparent`, `currentColor`, and the system colours such as `CanvasText`, which the user's
  computer chooses. System colours are only for high-contrast mode.

**For S-003:** the message files of both languages, Vietnamese and English, hold ordinary text such as "kem tan nhanh" or "a
white background". The design of S-003 must leave those files out of rule 5, and only out of rule 5. They hold no styles,
and components then hold no interface text.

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
  the menu, because it covers nothing. For the same reason the browser's Back button leaves it open: the page and the
  current entry change, and button and Escape still work. `onNavigate` does not run in Vitest: test following a link in the browser.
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
  `bg-primary/50`, `font-black`, `href="#add"`, `fill="url(#fade)"`, `url(%23fade)`, `&#169;`, `Math.tan(x)`, `{ red: 2 }` and the words "Red shoes" or "Áo màu đỏ" in a text.
- EC12: The colour check fails when it finds no files to read, instead of passing.
- EC13: With reduced motion set in the system, nothing moves. The layout has no animation, so this stays true by default.
- EC14: The browser console shows no error, including hydration errors, on the home page at 375 and 1280 px.
- EC15: (after QA's B1 and B2) The colour check also fails for each of: `bg-[linear-gradient(#fff_0%,#000_100%)]`,
  `shadow-[0_0_4px_#f00_inset]`, `bg-[linear-gradient(red_0%,blue_100%)]`, `bg-white_0%`, `%236b7280` in a
  `data:` address, `mask-image: linear-gradient(red, transparent)`, `filter: drop-shadow(0 0 2px red)`,
  `a ? "x" : "red"`, `ctx.fillStyle = "red"`, `setProperty("color", "red")` and `device-cmyk(0 1 1 0)`.
  In a `.css` file it also fails for a colour name on a later line of a value, and names the line of the colour: lines 3
  and 4 of the first example, and line 2 of the second.

  ```css
  background: linear-gradient(
    to right,
    red,
    blue
  );
  ```

  ```css
  box-shadow:
    0 1px 2px red,
    0 0 4px var(--color-border);
  ```
- EC16: In a `.css` file the colour check accepts `.red { ... }`, `url(/img/red.png)`, `grid-area: red-zone`, `var(--red)`,
  `calc(1px * tan(45deg))` and `white-space: nowrap`, also in full declarations such as `background: url(/img/red.png)`.
- EC17: (after QA's B3) The colour check finds each kind of colour in each place of the table under "Colour check", among them
  `style={{ border: isNew ? "none" : "1px solid red" }}`, ``style={{ boxShadow: `0 0 ${size}px red` }}``,
  ``outline: `${width}px solid red` ``, `background: 'url("/a.png") red'`,
  `const gradient = "linear-gradient(90deg, red 10px, transparent)"`, and a colour name on a later line of a `.tsx` value. It
  also reports an import of `tailwindcss/colors`.
- EC18: (after QA's G1) The colour check finds a name, a colour function and a hex colour in an encoded image address, in a `.css` file and
  in a class: `fill=%22red%22`, `fill=%27red%27`, `style=%22fill:%20red%22`, `fill=%22rgb(0,0,0)%22`, `fill=%22rgb%280,0,0%29%22` and
  `fill=%22%23fff%22`. It still accepts `fill=%22url(%23fade)%22`, `url(%2Fimg%2Fred.png)` and `width: 50%`.

## Implementation notes
Built as designed in T1 to T6. Small additions to the design:
- The browser tests are split by subject: `design.spec.ts` (colours, font), `layout.spec.ts`, `not-found.spec.ts` and
  `accessibility.spec.ts`. What they share is in `e2e/shell.ts`.
- The colour check skips binary files.
- **After bugs B1 to B3:** the colour name rule finds every name that stands as a word of its own and does not look at its
  place. Percent codes are decoded first, so a message shows `#6b7280` for `%236b7280`. The test combines six kinds of
  colour with every place in the design's table. A missed place is one more line in `places` in `colours.test.ts`.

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
- **Required changes and result:** none in the review itself. B1 and B2 from QA are fixed in `50ef96d`, B3 and G1 in `2f5d9d3`, see "After QA" below.
- **Rerun by the SA:** `pnpm lint`, the web unit tests with coverage (60 passed) and `pnpm audit` (no known
  vulnerabilities) in the repository. In a copy outside it, with a temporary second menu entry and a page `/san-pham/[id]`:
  the production build and all 34 browser tests passed. There the menu marked the right entry when the page was opened directly, after
  following a link and after going back, without console errors. Home page and not-found page looked right in screenshots at 320, 375, 768 and
  1280 px. Not rerun: the Go tests (no Go code changed), `pnpm dev`, and breaking each colour rule in a real file.
- **Additions to the design, accepted:** browser tests split by subject with shared helpers, and the colour check's
  underscore, binary file and exact path rules.
- **After QA, fix round 1:** the SA missed B1 in this review. **Fix `50ef96d` approved** on 2027-01-01, no required changes.
  The SA read the commit, reran the web unit tests (84 passed) and the web lint, and built the fixed code in a copy. There, real files
  with B1, B2 and the two CSS examples made the check fail on the right lines. Browser tests were not rerun, because no
  application code changed.
  - **B1, code bug, fixed:** `_` counted as part of a word in the hex rule. The palette rules have the same flaw
    (`\b`), without a realistic case so far.
  - **B2, design gap, fixed:** `%23` was not in the design. Design tools export icons in this form.
  - **`mask-image`, `filter`, `fillStyle`, `setProperty`, `device-cmyk(` and `a ? "x" : "red"`, design gap, fixed:** rule 5 depended on
    a list of properties. It now has a stricter basis, see "Colour check". This also closes two remarks of this review.
  - **Back button with the phone menu open, not a bug:** the menu covers nothing, so the new page stays readable.
    Closing it would need the address in `AppShell`, which the design keeps out of there.
  - **QA's test `f123d7d`** for focus marks at 1280 px: accepted. It closes the remark that they were tested at 375 px only.
  - **A colour name on a later line of a CSS value, fixed:** the SA first called this a limit. The PO asked to close it
    for `.css` files, and one more rule does that.
- **After QA, fix round 2:** B3, design gap, fixed. **Fix `2f5d9d3` approved** on 2027-01-01, no required changes. It replaces the
  colour check approved in `50ef96d`.
  - **Cause:** the SA's design let the rule recognise places (a known property, marks around a value), and the property rule stops
    at the second quote or brace. The fix of round 1 added more places instead of removing that dependence.
  - **Decision:** change the approach. One rule reports every colour name that stands alone, in every file. It replaces the three
    rules for colour names, including the list of properties.
  - **QA's gap G1, before the build:** a colour directly after a percent code, such as `%22red`, was missed. The check now decodes
    these codes first, instead of adding an exception to each rule.
  - **Tried by the SA** in a copy: all kinds of colours and all 148 names in 50 places, and in encoded image addresses written
    in six ways, without a miss. `src` gives no alarm, and nor do the mockup's pages and scripts that were tried.
  - **Checked in `2f5d9d3`:** the SA read the commit, reran the web unit tests (123 passed) and the web lint, and tried the
    committed rules on 11,470 combinations of places and colours without a miss. In a copy, real files with B3, G1 and the
    import made the check fail on the right lines, and the production build passed. Browser and Go tests were not rerun,
    because no application code changed.
  - **QA's question about `colors.red[500]`:** the import of `tailwindcss/colors` is reported, because nothing in `src` needs it.
- **Optional remarks left open:** none.
- **CI evidence**, run 53147729223 on pull request 4 (code of `3b9a07b`), reported by the lead: 60 unit tests and 34 browser
  tests passed, and the font was downloaded. SonarQube's gate passed with 84.1 % coverage of new code and no open issues.
- **For the owner to look at:**
  - The look of the page on a computer and a phone, and the accepted differences from the mockup under Scope.
  - The Vietnamese texts: "Chuyển đến nội dung", "Trang chủ", "Không tìm thấy trang", "Địa chỉ này không đúng hoặc trang
    không còn nữa." and "Về trang chủ".
  - Building the web app now needs internet access to Google Fonts, also in CI.

## Test results
**Result after round 3: pass.** Tested on 2027-01-01 at `2f5d9d3`: AC2, B1 to B3, EC10 to EC12 and EC15 to EC18. The other rows are from
round 1, because both fixes change only `apps/web/checks/`. `pnpm lint`, `pnpm test` (123 web unit tests), the build and `pnpm test:e2e`
(35 browser tests) pass. No bug is open. CI run 53151846015 passed on this fix.

Round 1: tested on 2027-01-01 at `3b9a07b` in Chromium, against the production build. Verdict: **fail**, because of B1.

Round 2: retest on 2027-01-01 of the fix `50ef96d`: B1, B2, AC2, EC10 to EC12, EC15 and EC16. Verdict: **fail**, because of B3. The other
rows are from the first round, because the fix changes only `apps/web/checks/`. `pnpm lint`, `pnpm test` (84 web unit tests), the
build and `pnpm test:e2e` (35 browser tests) pass again.

Checks in round 1:
`pnpm lint`, `pnpm test` (60 web unit tests), the build and `pnpm test:e2e` (34 browser tests, 35 with the one QA added) pass.
"By QA" means QA's own browser script with temporary pages and a second menu entry, all removed afterwards.

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | Three layers read in `tokens.css`; `design.spec.ts`: `--color-primary` is `rgb(79, 70, 229)` |
| AC2 | pass | Round 3 by QA, in real files in `src`: every colour of B1 to B3 and of the table of places that QA tried made the check fail on the right line. `src` itself passes. CI: run 53147729223 passed for `3b9a07b`; run 53151846015 passed for the final fix `2f5d9d3` |
| AC3 | pass | `layout.spec.ts`: "shows the menu next to the content", "hides the menu until the button opens it"; by QA: the change is exactly between 1023 and 1024 px |
| AC4 | pass | `layout.spec.ts`: three Escape tests and `aria-expanded`; also `app-shell.test.tsx` |
| AC5 | pass | `layout.spec.ts`: "does not scroll sideways" at all four widths; by QA also on the not-found page |
| AC6 | pass | Skip link test at 1280 px and focus marks at 375 px. At 1280 px: by QA with screenshots on both pages, and a new test "shows a focus mark on every element" |
| AC7 | pass | `layout.spec.ts`: "marks the current page, and links only to pages that exist"; by QA: with a second entry, only the current one is marked |
| AC8 | pass | `design.spec.ts`: Chromium reports only Be Vietnam Pro, weight 400 |
| AC9 | pass | `accessibility.spec.ts`; by QA also at 320 and 768 px: no violation on the home and not-found pages |
| EC1 | pass | `layout.spec.ts`; by QA: both pages, menu open below 1024 px, word of 400 letters |
| EC2 | pass | `layout.spec.ts`: three places of focus; menu closed: `app-shell.test.tsx` and by QA in the browser |
| EC3 | pass | `layout.spec.ts`: "keeps the menu when the window becomes wide"; repeated by QA |
| EC4 | pass | `layout.spec.ts` for the current page and Ctrl+click. By QA: both links from a normal page, from a page with a parameter and from an unknown address; there the first Tab reaches the skip link |
| EC5 | pass | Tab: `layout.spec.ts`. By QA: Chromium's accessibility tree has no menu while it is closed, and has it when open. No real screen reader was used |
| EC6 | pass | `layout.spec.ts`: "skips to the content, every time, without the top bar covering it" |
| EC7 | pass | `not-found.spec.ts`; by QA: `/a/b/c` also answers 404, and the HTML from the server marks no entry |
| EC8 | pass | `design.spec.ts` and `not-found.spec.ts`; by QA also the top bar |
| EC9 | pass | `design.spec.ts`: weight 600 with "₫", and "asks no other server for anything" |
| EC10 | pass | `colours.test.ts`; round 3 by QA: each example in real `.tsx`, `.css` and `.svg` files in a new folder in `src`; the run failed and named every file and line |
| EC11 | pass | `colours.test.ts`; round 3 by QA: the examples in a real `.tsx` file were not reported |
| EC12 | pass | `colours.test.ts`: "fails when there is nothing to read"; it fails when the rule is removed |
| EC13 | pass | By QA with reduced motion: no running animation, and no element with an animation, transition or smooth scrolling |
| EC14 | pass | `layout.spec.ts`: "writes no error to the console" at both widths; by QA also with the development server |
| EC15 | pass | `colours.test.ts`; round 3 by QA: every example in real files in `src`, both multi-line values on the line of the colour |
| EC16 | pass | `colours.test.ts`; round 3 by QA: nothing in a real `.css` file was reported, also not `background: url(/img/red.png)` |
| EC17 | pass | `colours.test.ts` combines six kinds of colour with every place; round 3 by QA: the five forms of B3, two imports of `tailwindcss/colors` and most places, in real files |
| EC18 | pass | `colours.test.ts`; round 3 by QA: all six encoded forms in a real `.css` file and in a class; the three accepted forms were not reported |

**Do the tests notice broken behaviour?** QA broke 15 things in the application and 2 in the colour check, such as the focus
mark, Escape focus, scroll margin, word break, font weight, contrast, `onNavigate` and `aria-current`. Tests failed for each one.
In the retest, QA undid five parts of the fix, one at a time. Tests failed for each.
In round 3, QA broke the new check in seven ways, such as no decoding and a name only after a quote. Tests failed for each.

**Not tested:** a real screen reader, a real phone, a build without internet, and other browsers than Chromium.

**Extra edge cases for the SA to judge** (first round; the SA has answered them):
- With the phone menu open, the browser's Back button changes the page and leaves the menu open. No criterion covers this.
- The colour check also misses a colour name in `mask-image`, `ctx.fillStyle = "red"` and `setProperty("color", "red")`,
  and the colour function `device-cmyk(`. This is like the remark about `filter` in the SA review.

**From round 2:** `const tone = colors.red[500]` is not found by itself. The check now reports the import of `tailwindcss/colors` instead.

## Bugs
| ID | Severity | Steps, expected, actual | State |
|---|---|---|---|
| B1 | major | **Steps:** in a page in `src`, use the class `bg-[linear-gradient(#fff_0%,#000_100%)]` or `shadow-[0_0_4px_#f00_inset]`, then run `pnpm test`. **Expected:** the colour check fails (AC2). **Actual:** it passes, and the browser draws the literal colours. Cause: in `apps/web/checks/colour-rules.ts`, the hex rule ends with `(?![\w-])`, and `\w` includes the `_` that a class writes for a space | fixed in `50ef96d`, retested |
| B2 | minor | **Steps:** in a `.css` file in `src`, use `url("data:image/svg+xml,<svg fill='%236b7280'/>")`, then run `pnpm test`. **Expected:** the check fails, because `%23` is `#`. **Actual:** it passes | fixed in `50ef96d`, retested |
| B3 | major | **Steps:** in a page in `src`, write `style={{ border: isNew ? "none" : "1px solid red" }}` or ``style={{ boxShadow: `0 0 ${size}px red` }}``, then run `pnpm test`. **Expected:** the check fails (AC2): the name is on the same line as a known colour property, so no accepted limit covers it. **Actual:** it passes, and the browser draws red. Also missed: ``outline: `${width}px solid red` ``, `background: 'url("/a.png") red'` and `const gradient = "linear-gradient(90deg, red 10px, transparent)"`. Cause: `startOfValue` in `apps/web/checks/colour-rules.ts` stops at the second quote and at `{` or `}` | fixed in `2f5d9d3`, retested |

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
- Verify round 1, QA to SA: fail on AC2. B1 (major): the colour check misses a hex colour followed by `_` in a class. B2 (minor): it misses `%23` colours in SVG data addresses. Everything else passes; CI and SonarQube passed with 84.1 % coverage of new code.
- Verify round 1, SA to QA and Dev: B1 and B2 are confirmed and fixed now, with a stricter rule: a colour name is reported wherever it stands as a value, not only after known properties. The menu staying open after the Back button is not a bug, because it covers nothing. The SA asks the PO to confirm the remaining limits of AC2.
- Verify round 1, PO to SA: the ban in AC2 stays, and its wording now says what the check finds and that code review covers the rest. One limit is not accepted: a colour name on a later line of a CSS value must be found in `.css` files.
- Verify round 1, SA to PO and Dev: multi-line values are covered by one more rule for `.css` files, tried without false alarms on our own files, the mockup and Tailwind. One more accepted false alarm: a colour name in a CSS comment.
- Verify round 1, Dev to SA: fixed in `50ef96d` as in the brief, 84 web tests pass. Dev asks about one false alarm: a colour word in a file name inside a known property, such as `background: url(/img/red.png)`.
- Verify round 1, SA to Dev and QA: fix approved at `50ef96d`. A file or function named like a colour inside a colour property is an accepted false alarm.
- Verify round 2, QA to SA: B1 and B2 are fixed. B3 (major): a colour name after other values is missed inside a conditional or template text, such as `isNew ? "none" : "1px solid red"`. QA also asks about `colors.red[500]` imported from Tailwind. CI passed on the fix.
- Verify round 2, SA to QA, Dev and PO: the approach was wrong, so it changes. The check now reports a colour name wherever it stands, tried on 64 kinds of places with all 148 names without a miss. The PO must agree to the new list of limits and false alarms.
- Verify round 2, PO to SA: all limits accepted, because the new check is stricter overall. False alarms are solved by rewording code or comments, never text that a seller reads. For S-003, both message files are left out of the colour-name rule only: "tan" is also an ordinary Vietnamese word.
- Verify round 2, QA to SA: checked the new rule on paper with about 60 examples. One gap, G1: a colour right after a `%22` or `%20` code in a fully encoded image address. Three descriptions of false alarms are incomplete.
- Verify round 2, SA to QA and Dev: G1 is closed by turning percent codes back into characters before the rules run, so encoded images read like normal text. The brief is final.
- Verify round 2, Dev to SA: built in `2f5d9d3` as in the brief, 123 web tests pass. The new test tries every kind of colour in 54 places.
- Verify round 2, SA to Dev and QA: redesign approved at `2f5d9d3` with no required changes.
- Verify round 3, QA to PO: pass, B1, B2 and B3 are fixed and no bug is open. Not tested: a real screen reader, a real phone, a build without internet, and browsers other than Chromium.
- Verify round 3, PO to lead: accepted at `2f5d9d3`, all nine criteria have evidence, on condition that CI passes on the fix.
- Lead: lint, tests, build, browser tests and docs validation rerun and passed. CI run 53151846015 passed on the fix: 123 unit and 35 browser tests, SonarQube gate passed with 84.1 % coverage of new code.
