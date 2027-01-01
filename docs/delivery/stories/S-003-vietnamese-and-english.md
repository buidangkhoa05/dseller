---
type: Story
title: "S-003: Vietnamese and English interface"
description: Sellers use the interface in Vietnamese by default and can switch to English.
tags: [delivery, e01]
status: draft
x-dseller-state: testing
x-dseller-epic: E01
x-dseller-depends-on: [S-002]
x-dseller-branch: "story/s-003-vietnamese-and-english"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T15:44:17Z" }
---

# S-003: Vietnamese and English interface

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

Accepted behaviour of the switch:
- It reloads the page, so focus returns to the top and unsaved typed text is lost. No form exists yet.
- A second tab that is already open may stay in the old language until it is reloaded.
- When the change fails, also without a connection, the page stays as it is and shows no message. The seller
  can press again. When the server does not answer, this is possible after 10 seconds at the latest.
- When the connection is lost after the choice is stored but before the reload, the browser shows its own error page.
- Pressing the language that is already selected stores it again without a reload, so the last press always
  counts, also in a tab that still shows the old language. Typed text stays.
- A press before the page's scripts have loaded does nothing. The seller can press again.
- The choice is kept for one year after it was made.

Exact texts. The tab title of the not-found page is its title followed by " - DSeller"; the home page keeps "DSeller".

| Where | Vietnamese | English |
|---|---|---|
| Home page sentence and page description | Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn. | Prepare a product once, list it on several marketplaces. |
| Skip link | Chuyển đến nội dung | Skip to content |
| Menu button | Menu | Menu |
| Name of the menu, for assistive technology | Menu chính | Main menu |
| Menu entry | Trang chủ | Home |
| Not-found title and heading | Không tìm thấy trang | Page not found |
| Not-found text | Địa chỉ này không đúng hoặc trang không còn nữa. | This address is wrong, or the page no longer exists. |
| Not-found link | Về trang chủ | Go to the home page |
| Name of the switch, for assistive technology | Ngôn ngữ | Language |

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
  brand name "DSeller" and the labels "VI" and "EN" are exceptions. Automated checks in CI fail for
  every form listed in EC15, and for every text with a Vietnamese accented letter in the code of
  `apps/web/src`, whatever its position. A browser test opens every page of the app, and the not-found page,
  in both languages. It fails when one shows a text that is not in the message file of the chosen language,
  and CI fails when a page is missing from that test. Comments, tests and the two message files do not count. A false
  alarm may be switched off for one line, with a reason, but never for a text that a seller reads. The
  forms that the checks cannot find are listed under "Interface text check (AC7)". They are still not
  allowed, so the code review looks for them. Examples may be added to EC15; removing or weakening one
  needs the PO's agreement.
- AC8: The switch works with the keyboard and tells assistive technology which language is selected.

## Technical design
Plain code, no message library and no design pattern. React context hands the messages to client components.
`next-intl` was considered: it has eight direct dependencies, some with native programs that Smart App Control may block, and we need
only a lookup by key. TypeScript already rejects an unknown key. Recorded in [decision 0011](../../decisions/0011-web-and-contract-tools.md).

**What the SA tried** on 2027-01-01 in a copy outside the repository, against the production build in Chromium: the whole chain
below, with two extra pages and a page with a parameter; the first HTML for about 20 addresses in both languages; damaged cookies; the switch
with Back, Forward, a second tab, offline, quick presses, a server that does not answer and a stopped reload; axe and sideways scroll in English at 320, 375 and 1280 px; the
new checks; unit tests of server code. The pages also worked with `next dev`.
**Not tried:** Safari, Firefox, a real phone, a screen reader, GitHub Actions, and a page restored from the browser's
back/forward memory: it was switched on, but headless Chromium restored no page from it.

| File in `apps/web` | Change |
|---|---|
| `src/i18n/vi.json`, `en.json` | New: all interface text, grouped by screen (`shell`, `menu`, `home`, `notFound`) |
| `src/i18n/languages.ts` | New: the languages, the default, the cookie name, and `toLanguage(value)`, which turns anything unknown into `vi` |
| `src/i18n/messages.ts` | New: `messagesFor(language)`, and the type `Messages`, taken from `vi.json` |
| `src/i18n/current-language.ts` | New, server only: `getLanguage()` and `getMessages()`, from `next/root-params` |
| `src/i18n/language-provider.tsx` | New, client: context, with one hook for language and messages |
| `src/proxy.ts` | New: internal rewrite to `/vi/...` or `/en/...` |
| `src/app/[language]/` | `layout.tsx`, `page.tsx` and its test move here |
| `src/components/root-document.tsx` | New: `<html lang>`, font, global styles, provider and `AppShell`, shared by the layout and the not-found page |
| `src/app/global-not-found.tsx` | New, replaces `not-found.tsx` and its test |
| `src/app/language/route.ts` | New: `POST /language?value=en` stores the choice |
| `src/components/app-shell/` | New `language-switch.tsx`; the other files take text from messages. A menu entry gets a message key instead of a label |
| `next.config.ts` | `experimental: { globalNotFound: true }` |
| `checks/` | New message check, ESLint rule `no-interface-text.mjs` and accent check; one exception in the colour check |
| `eslint.config.mjs` | Turns the new rule on for `src`, without tests |
| `e2e/`, `README.md` | Tests in both languages; new `pages.ts`; "Add a screen" explains messages and the page list |

### Language per request (AC1, AC3 to AC5)
- **Proxy:** reads the cookie `dseller-language`, puts `/vi` or `/en` in front of **every** address, and ignores `Accept-Language`.
  It always adds the prefix, so a typed `/en` is an unknown address, not a second way in. Matcher: everything except
  `/_next/`. Inside the proxy, only `POST /language` passes unchanged, so typing `/language` shows the not-found page. A later story adds its own exceptions, such as `/api` or files in `public/`.
- **Pages** are prepared at build time for both languages with `generateStaticParams` in the layout. Server components call
  `getMessages()`; client components use the hook. Never pass a language or a text through props only for translation.
- **`Cache-Control: private, no-store`**, set by the proxy on its response. Without it, Next.js sends `s-maxage=31536000`: after a
  switch, the Back button showed the old language from the browser's cache, and a shared cache in front of
  the server would give sellers each other's language. `Vary: Cookie` does not work, because Next.js overwrites it.

### Unknown address
Use `global-not-found.tsx`. It reads the cookie itself with `cookies()`, because `next/root-params` does not work there, and needs
`export const instant = false`. The usual way, a catch-all page that calls `notFound()`, sent an **empty** first HTML: no text, no
title and no `lang`, which breaks AC4. It also sets the page description, which it does not get from the layout. The feature is marked experimental in Next.js. We accept that, because the Next.js version is exact
and the browser tests show a change at once. Title: `` `${notFound.title} - DSeller` ``.

### The switch (AC2, AC3, AC8)
- Two buttons, "VI" and "EN", with `aria-pressed`, in a `role="group"` with a translated name, at the right of the top bar at every width.
  44 px in size. The selected one has the background and text colour of the current menu entry and a heavier weight.
- **On press of the other language:** `POST /language?value=...`, then `location.reload()`.
- **On press of the selected language:** the same request, but no reload, so typed text stays. This matters in a tab that still shows the old language:
  without the request, a press on "VI" there would be ignored, and the next page would be English.
- **Busy for 10 seconds at most.** A press is ignored while an earlier one is running. Keep one moment in a ref, "busy until", 10 seconds
  after the press. A failure, or the end of a request without reload, clears it. After a success it stays until the new page replaces this one.
  So a stopped reload cannot block the switch. Take the time from `event.timeStamp`: the React lint rule rejects `Date.now()` there.
- **No answer:** the request gets `AbortSignal.timeout(10_000)`. Every failure leaves the page as it is.
- **Limit:** a press before the page's scripts have loaded does nothing, as on any button that needs them. The seller presses again.
- **Why a full reload:** `router.refresh()` also lost typed text and focus, and left the old page hidden in the document, with
  every `id` twice. A server action without a reload left the page in the old language; with a reload it added an extra step to the Back button.
- **Why the server sets the cookie:** Safari deletes cookies written by JavaScript after 7 days without a visit.[^webkit] One year, path `/`,
  `SameSite=Lax`, `HttpOnly`, because no script reads it. Not `Secure`: local development uses plain http, and it holds no secret. E17 can decide this for production. The route accepts only `vi` and `en` and answers 400 otherwise; it reads the
  query, not the body, so nobody can send it a large body.

### Message check (AC6)
A Vitest test in `checks/`. It takes every key that exists in either file. In each language, its value must be a text that is not empty or a
group that is not empty. Anything else is listed, as `en: notFound.title`. So it also finds a key that is empty or `null` in **both** files. Three small extra checks:
- a text that is not in Unicode form NFC, with key and language: our font does not draw such accents, as S-002 found;
- an English text with a letter outside a to z, which means that Vietnamese was copied and not translated. A real name such as "Việt Nam" goes on a list of
  allowed names, which starts empty;
- a key that is there twice, where the last one would win silently: the number of keys written in the file must equal the number of keys after parsing.

**Limits:** it cannot tell whether a translation is right, whether both languages insert the same values (`{count}` against `{n}`), that an English text
is really Vietnamese without accents ("Xem them"), or that a text in the Vietnamese file is English.

### Interface text check (AC7)
**Changed after QA's paper check.** The first design reported every text that did not look technical. Ordinary code is full of technical texts, so it raised
10 false alarms in 46 lines, and its list of technical names hid real text. The new basis: **report only what is certain**, and let a browser test
check what the seller really sees. There is no list of technical names or texts.

**1. ESLint rule** in `checks/no-interface-text.mjs`, run by `pnpm lint` in the editor and in CI. It reports:

| What | Where |
|---|---|
| A text with an accented letter | Everywhere in the code: also class, error text, `console`, comparison, type, property name, variable name and regular expression |
| Any text with a letter | Between tags, and in `{...}` between tags; in an attribute whose name shows text |
| A text that starts with a capital letter | Under such a name as property, class field, constant, default value or assignment, also in a group below it, as in `title: { default: "..." }` |
| A phrase: a first word that starts with a capital letter, and another word. The first word has two letters or more, or is "A" or "I" before a word in small letters | Everywhere else, also as a property name. Not directly in `new ...Error()`, `new ...Exception()`, `super()` and `console` |

- **Names that show text:** `alt`, `label`, `title`, `subtitle`, `text`, `message`, `heading`, `description`, `placeholder`, `caption`, `hint`, `tooltip`,
  `summary`, `children`, `textContent`, `innerHTML`, `__html`, the `aria-` texts, and every name that ends in `Label`, `Title`, `Text`, `Message`,
  `Heading`, `Description` or `Placeholder`.
- **In `{...}` and in such a value** the rule looks through conditions, `??`, `&&`, `+`, templates, lists and groups, but not into calls: `{formatDate(d, "short")}` is fine.
- **Accents typed as separate characters** (Unicode NFD, for example from macOS) count too: the rule and the accent check turn a text into NFC first.
- **Exceptions:** "DSeller" inside any text, "VI" and "EN" alone, `%s`, character entities, and comments. Tests are not checked.
- **False alarm:** one line `// eslint-disable-next-line dseller/no-interface-text -- reason`. It is visible in the review, and never allowed for a text that a seller reads.

**2. Accent check** in Vitest, for the files ESLint does not read: an accented letter in any other text file in `src`, such as `.css`, `.svg` and `.json`, is reported
with file and line, except in CSS and XML comments and the two message files. It fails when it finds no files.

**3. Browser test:** on every page and on the not-found page, in both languages, every visible text, the title, the page description and every `aria-label`, `title`,
`alt` and `placeholder` must be a text from that language's message file, or an exception. The title may end in " - DSeller". This finds text in any form, also unaccented text in a constant,
in the state in which the page opens. It also checks the status and the final address, so a wrong example address cannot pass.

**No page can be forgotten.** `e2e/pages.ts` lists each page with an address that opens it, such as `"/san-pham/[id]": "/san-pham/5"`. A Vitest test in `checks/`
compares this list with the `page` files in `src/app`, in both directions, and names each difference. `[language]` and folders in round brackets are
not part of a page's name. The axe test uses the same list. Tried by the SA: a missing page, a page in a bracket folder and a page that no longer exists were all named.

**Why an own rule:** `react/jsx-no-literals`, which is already installed, skips conditions, constants and metadata. Types that accept only message texts would
not cover normal tags and attributes.

The SA tried the rule on QA's 46-line client and on 65 other forms of ordinary code: no false alarm. It finds every example in EC15, all lines with Vietnamese in the mockup's
three scripts, and exactly the ten texts in today's `src`.

**Limits, for the PO.** Not allowed, but the lint rule does not find them. The browser test does when a page shows them as it opens; otherwise, such as in an error or an open dialog, only the code review can.
Except for the last point, all of them are texts **without accents**:
- a single word outside the places above, such as `alert("Saved")` or `{ status: "Draft" }`;
- a text that starts with a small letter outside tags and attributes, such as `return "save it now"` or `{ label: "save" }`;
- a text inside a call between tags, when it is one of the two kinds above;
- a technical error text that is then shown, and text inside HTML in a string;
- text in a `.css`, `.svg` or `.json` file, or in `content-['...']` in a class;
- text in images or outside `src`, text put together from message pieces, and a message called with a fixed language.

**Possible false alarms:** a phrase that is a technical name, such as a font name in code, and a short value in an attribute that shows text, such as `<Text text="sm">`. Give such a property another name.

### Colour check
`i18n/vi.json` and `i18n/en.json`, by exact path, skip the colour name rule and only that rule. They are JSON, so they can hold no styles or code.

### Tests
- **Unit:** `toLanguage`, proxy, route, switch (request, reload, failure, second press, no answer, stopped reload), home page and not-found page in both languages, and the checks.
  Test the rule with ESLint's `Linter` and the parser from `eslint-config-next/typescript`; `typescript-eslint` itself cannot be imported here.
  Replace `next/root-params`, `next/headers` and the font with `vi.mock`. A server component is tested with `render(await Home())`,
  and the whole document with `renderToStaticMarkup`. This worked.
- **Browser:** the first HTML by request, without running scripts; switch by keyboard, reload, menu link, Back, new browser with the
  saved cookies; not-found page; axe in English; every shown text comes from the message file.
- Existing tests keep the Vietnamese names. Only the two lists of focusable elements gain "VI" and "EN".

Risks: `globalNotFound` may change in a Next.js update. The switch reloads the page, so a later form with unsaved
text must think of that. E17 must keep the `Cache-Control` header when it chooses the production server.

[^webkit]: [Tracking Prevention in WebKit](https://webkit.org/tracking-prevention/)

### Tasks
- [x] T1: both message files, `languages.ts`, `messages.ts`, the message check, and the exception in the colour check (commit 1)
- [x] T2: proxy, `[language]` folder, provider, root document and not-found page; all text from messages; tests (commit 2)
- [x] T3: the route and the switch, with unit and browser tests (commit 3)
- [x] T4: ESLint rule and accent check with their examples, the browser test of shown texts, and the page list with its check (commit 4)
- [x] T5: docs: `README.md` ("Add a screen": add texts to both files), decision 0006 (message keys and the checks),
  decision 0011 (interface language moves to "In use") (commit 5)

## Edge cases
- EC1: No cookie and a browser that prefers English: Vietnamese, in the first HTML and after loading.
- EC2: Cookie values that are empty, `EN`, `"en"` in quotes, `../en`, `%E0%A4%A`, `__proto__` or 3000 characters long: Vietnamese, status 200, no error.
- EC3: The first HTML of `/` and of `/khong-co` already has the right `lang`, title, page description, text and `aria-label`s in both languages, read
  without running scripts. `/khong-co` answers 404.
- EC4: Typed addresses `/vi`, `/en`, `/EN`, `/en/khong-co`, `/a/b/c` and `/language` answer 404 with the DSeller page in the chosen language. So do `/favicon.ico` and the broken address `/%E0%A4%A`.
- EC5: After a switch the Back and Forward buttons show the chosen language, both for pages reached by a link and for pages that
  were loaded completely. One press of Back is enough. Not covered: a page that the browser restores from its back/forward memory.
- EC6: A second tab that was already open never mixes languages on one page. It may stay in the old language until it is reloaded.
- EC7: Pressing the selected language stores it again and does not reload. Typed text stays. In a tab that still shows Vietnamese after English was chosen in another tab,
  pressing "VI" makes the next page and a reload Vietnamese.
- EC8: Quick presses on EN, VI and EN again end in one consistent language, the same after a reload.
- EC9: Without a connection at the moment of pressing, nothing changes and no error page appears. It works again when the connection is back. When the
  connection is lost between the answer and the reload, the browser shows its own error page; the language is then already stored.
- EC10: `POST /language` with an unknown, empty or missing value answers 400 and sets no cookie.
- EC11: The switch works on the not-found page too, and the seller stays on that address.
- EC12: With Tab, both buttons can be reached and show the focus mark, and Enter and Space work. `aria-pressed` is true on exactly one.
  The phone menu still opens and closes as in S-002.
- EC13: In both languages, no sideways scroll at 320, 375, 768 and 1280 px, and no axe violation on the home and not-found pages.
- EC14: The message check fails, and names key and language, for: a key missing in `en`, a key missing in `vi`, a missing group, `""`, `" "`, `null`, a list, an empty group, and a
  text where the other language has a group; also when both files have the same empty value. It also fails for a Vietnamese text in `en.json` and for a key that is there twice.
  It fails too for "Mới" in NFD form in `vi.json`. It accepts a final line break, CRLF, a number as key and `\u00a0`.
- EC15: `pnpm lint` fails and names file and line for each of these:
  - between tags and in attributes: `<p>Lưu</p>`, `<p>save</p>`, `{on ? "Lưu" : null}`, `` {`${n} products`} ``, `aria-label="save"`, `<Card heading="Lưu">`, `helperText="required"`, `confirmLabel="save"`;
  - under a name that shows text: `metadata = { title: "Save" }`, `{ title: { default: "Save" } }`, `const entries = [{ label: "Home" }]`, `document.title = "Lưu"`, `class A { label = "Save" }`;
  - a phrase: `return "Save product"`, `const sizes = ["Small size"]`, `<VariantPicker sizes={["Small size"]} />`, `product.style = "Modern look"`, `const transform = (row) => "Draft saved"`, `{ "Product name": p.name }`, `` toast(`Saved ${n} products`) ``, `"A new product"`, `"I agree"`;
  - an accented letter: `` type T = `Mới ${string}` ``, `class A { #tên = 1 }`, `new Error("Lưu thất bại")`, `console.log("Lưu")`, `x === "Đã đăng"`, `{ "Đã đăng": 1 }`, `/Lưu/`, `type T = "Mới"`, `before:content-['Mới']`, and `const x = "Mới"` with the accents typed as separate characters (NFD).

  The accent check fails for `content: "Mới"`, `@apply before:content-['Mới']` and `suffix: " bước"` in a `.css` file.
- EC16: `pnpm lint` accepts "DSeller", "VI", "EN", `className={cn("flex p-2")}`, `const base = "flex p-2"`, `{ title: "text-lg" }`, `event.key !== "Escape"`, `["Escape", "Enter"]`, `new Error("No files")`, `super("API answered 500")`,
  `"Content-Type"`, `"PUT"`, `` `Bearer ${t}` ``, `"PRODUCT_NOT_FOUND"`, `"Asia/Ho_Chi_Minh"`, `{formatDate(d, "short")}`, an SVG path, an import path, `&nbsp;`, a comment in Vietnamese, `messages.home.title`, and QA's client as a whole.
  The accent check accepts a CSS comment in Vietnamese, `"Be Vietnam Pro"` and `"\201C"`.
- EC17: The colour check accepts "kem tan nhanh" and "a white background" in the message files, still reports `#fff` there, and still reports `tan` in
  any other file, also `other/vi.json`.
- EC18: The font draws both languages, and the browser asks no other server for anything.
- EC19: The console shows no error, including hydration errors, on the home page in both languages. A 404 for `/favicon.ico` does not count: DSeller has no icon yet.
- EC20: `POST /language` gets no answer: the page stays as it is, and the switch works again after 10 seconds at the latest. One browser test really waits for this.
- EC21: The language is stored, but the seller stops the reload: the page stays as it is, and the switch works again after 10 seconds at the latest. Unit test, and by hand by QA.
- EC22: On every page and the not-found page, in both languages, every shown text comes from the message file of that language. The test fails when a page shows `const state = "saved"`.
- EC23: A new page, such as `src/app/[language]/san-pham/[id]/page.tsx`, that is not in the list of the browser test makes `pnpm test` fail, and the message names
  `/san-pham/[id]`. The same happens for a page in a folder such as `(nhom)`, and for a page in the list that no longer exists.

## Implementation notes
Built as designed in T1 to T5. Small additions:
- **Names in the code:** the home page sentence is also the page description, so it has one key, `home.summary`.
- **Lint rule:** it also reports an accent in the name of a tag, and gives the line of the text itself when a tag and its text are on different lines.
- **Shared code of the checks:** reading files and the temporary test folder moved to `checks/text-files.ts` and `checks/temporary-folder.ts`, in a commit of their own.
- **QA's API client** is an example in `checks/examples/api-client.txt`. It is a `.txt` file because its imports do not exist here.
- **Browser tests** of the switch wait until React has taken over the button. Before that, a press does nothing, as accepted in Scope.

How to run: `pnpm lint`, `pnpm test`, `pnpm test:e2e`. To try the switch: `pnpm dev`, then http://localhost:3000.

Checked by Dev on the owner's computer:
- **Tests failed first:** the checks, proxy, route, switch, layout and pages against empty or old versions. In the browser, the switch tests and the English and unknown-address
  tests failed before the change. Damaged cookie values and console errors passed from the start, because the old page was always Vietnamese.
- **Message check on broken files:** it named a missing key, an empty text, a Vietnamese text in `en.json`, NFD accents and a key that was there twice.
- **Accent check on real files:** it named `app/zz.css:2` and `app/zz.svg:1`, and accepted the CSS comment above.
- **Lint on a real page:** `<p>Lưu</p>` failed with file and line.
- **Page list:** `/san-pham/[id]` and a page in `(nhom)` were both named when missing.
- **Shown texts:** a page with `const state = "saved"` failed with "saved", and a wrong example address failed with 404.
- **Switch tests** ran eight times each in parallel without a failure.
- **`pnpm dev`:** the home page and an unknown address came in both languages, with status 200 and 404.

For QA:
- **Not checked:** Safari, Firefox, a real phone, a screen reader, and a page restored from the back/forward memory.
- **By hand:** EC21, a stopped reload. Only a unit test covers it.
- **Open until CI has run:** SonarQube. Its local connection failed. Unit tests cover 97 % of lines and 85 % of branches in `src`.
- **Commit `bd2d8b0` does not pass by itself:** a syntax error in `src/proxy.test.ts` breaks `pnpm test`, `pnpm lint` and `pnpm build`. The next commit, `83a89b2`, repairs it.

## SA review
- **Commit reviewed:** `bd8ff6f`, range `16d1f64..bd8ff6f`. Two changes were required, R1 and R2.
  **Approved at `857dcaa`** on 2027-01-01, before CI ran.
- **Required changes and result:**
  - **R1**, `apps/web/checks/no-interface-text.mjs:93` and `:97`, fixed in `857dcaa`: the rule missed an accented letter in a type made from a template
    (`` type T = `Mới ${string}` ``) and in a private name (`#tên`). AC7 promises every accented letter in the code. The rule now reads
    both kinds.
  - **R2**, `apps/web/checks/no-interface-text.mjs:114`, fixed in `857dcaa`, a design gap: phrases that start with "A" or "I", such as "A new product" and "I agree", were missed,
    and the limits did not name them. They are now in the design and EC15.
- **Check of the fix:** the SA read `857dcaa` and reran `pnpm lint`, the 501 web unit tests, the new code forms, and the 12 browser tests of the two changed files.
- **Rerun by the SA** on `bd8ff6f`: `pnpm lint`, 497 web unit tests with coverage (97 % of lines), 81 browser tests with the production build, and `pnpm audit` (no known
  vulnerabilities). About 90 new code forms against the lint rule; both fixes were tried in a copy with all examples of the rule's test. Not rerun: Go tests (no Go code
  changed), `pnpm dev`, and breaking real files for the other checks.
- **Security of the proxy and `POST /language`**, tried with about 25 requests against the production build:
  - Only `vi` and `en` are stored; a line break in the value gives 400. The cookie has `HttpOnly`, `SameSite=Lax`, path `/` and one year.
  - A forged `Host`, `X-Forwarded-Host` or internal Next.js header never made the server call another address. Addresses such as `//evil.example/` lead back to DSeller.
  - Pages have `no-store` in both languages, also the data requests of the menu links.
  - Accepted: another website can send this request and change the language. It can do nothing else, and the seller can switch back.
- **Experimental `global-not-found`:** accepted. It is used in one file, the Next.js version is exact, and the browser tests check status, first HTML and both languages.
- **History:** `bd2d8b0` does not pass by itself and is repaired by `83a89b2`. Accepted by the lead.
- **Optional remarks left open:**
  - `apps/web/e2e/language-switch.spec.ts:179`: waiting for React's internal name `__reactProps` can break with a React update. It then fails loudly with a timeout, in one helper,
    and a comment says so.
  - `apps/web/checks/no-interface-text.mjs`: a technical text such as `"GET /products"` is a false alarm. One line with a reason solves it; change the rule only if S-005 meets it often.
- **For the owner to look at:**
  - The VI/EN switch on a computer and a phone, and the English texts under Scope.
  - Switching reloads the page, so typed text is lost. Later forms must think of this.
  - AC7 lists the texts that no check can find, so reviews must look for them.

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
- Design round 1, SA to PO: design and edge cases written. Asks the PO to confirm all English texts, a page reload after switching, and an addition to AC7 about what the automated check cannot find.
- Design round 1, PO to SA: English texts confirmed, with "list it on several marketplaces" for the home page sentence. Two points to add: report Vietnamese accented text in every position (A), and let the switch work again after 10 seconds without an answer (B).
- Design round 1, QA to SA: main findings are T1 (shop words such as "sizes" hide text), T2 (10 false alarms in an ordinary API client), M1 (a text that is empty in both languages passes), L1 (in a stale tab, pressing the selected language does nothing) and L2 (the switch can stay blocked when the reload is stopped). Smaller ones are judged in the design.
- Design round 2, SA to QA and PO: the text check has a new basis that reports only what is certain, plus a browser test that compares shown texts with the message file. QA's ordinary API client gives no false alarm now. M1, L2 and the PO's points A and B are in. The PO must agree to new wording for AC7, new limits, and storing the choice again when the selected language is pressed (L1).
- Design round 2, PO to SA: new AC7 wording, limits and L1 accepted. One addition: CI must fail when a page is missing from the browser test, so a forgotten page cannot lose its protection. Removing an example from EC15 needs the PO's agreement.
- Design round 2, SA to PO: added. A check compares the browser test's list of pages with the page files and names each difference. The design is final.
- Build round 1, Dev to SA: the design holds in a trial copy. Four questions, each with a recommendation: accents typed as separate characters, class fields, `HttpOnly` on the language cookie, and one browser test that really waits for the 10 seconds.
- Build round 1, SA to Dev: all four accepted as recommended and added to the design; approach confirmed, Dev may build.
- Build round 2, Dev to SA: built in 7 commits, all checks pass on the final commit with 497 unit and 81 browser tests. `bd2d8b0` fails by itself because of a syntax error in a test, repaired in the next commit; the lead keeps the history as it is.
- Build round 2, SA to Dev: the application code is fine. Two required changes in the text check: accents in a template type and in a private name (R1), and phrases that start with "A" or "I" (R2). EC15 gains four examples.
- Build round 2, Dev to SA: R1, R2 and both optional remarks are done in `857dcaa`; 501 unit and 81 browser tests pass.
- Build round 2, SA to Dev: approved at `857dcaa`; R1 and R2 are fixed.
