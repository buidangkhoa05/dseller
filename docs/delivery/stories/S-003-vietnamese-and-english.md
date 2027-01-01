---
type: Story
title: "S-003: Vietnamese and English interface"
description: Sellers use the interface in Vietnamese by default and can switch to English.
tags: [delivery, e01]
status: draft
x-dseller-state: done
x-dseller-epic: E01
x-dseller-depends-on: [S-002]
x-dseller-branch: "story/s-003-vietnamese-and-english"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T16:20:32Z" }
---

# S-003: Vietnamese and English interface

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
- Pressing the language that is already selected stores it again without a reload, so the press counts also in a
  tab that still shows the old language. Typed text stays.
- On one page, a press while an earlier one is still running is ignored. The page then shows the language of the
  earlier press, and the seller can press again.
- One rare exception to AC3 (B4, EC25): with a slow server, when the seller presses on two different pages or tabs
  shortly after each other, the older choice can be stored. The seller sees it at the next complete load, and one
  more press then corrects it.
- A press before the page's scripts have loaded does nothing. The seller can press again.
- When the seller presses a language and at once follows a link, before a slow server has answered, the choice is
  still stored. The page that is already loading may be in the old language; a reload or the next complete load
  shows the chosen one (EC24).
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
- **Leaving the page meanwhile:** the request has `keepalive: true`, so the browser finishes it when the seller opens another address before the answer. Without it,
  the choice was lost (B3). The page that is already loading may still be in the old language; the next load has the chosen one.
- **Limit (B4):** two presses on **different** pages or tabs can be answered in the wrong order. The answer that arrives last is then stored, so an older choice can replace a newer one. The page
  shows the newer choice until it is loaded again. One more press corrects it. On one page this cannot happen, because a press is ignored while an earlier one is running.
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
| A phrase: a first word that starts with a capital letter, and another word. The first word has two letters or more, or is "A" or "I" before a word in small letters | Everywhere else, also as a property name. Not when it is a value given to `new ...Error()`, `new ...Exception()`, `super()` or `console`, also with `+`, a condition or a template |

- **Names that show text:** `alt`, `label`, `title`, `subtitle`, `text`, `message`, `heading`, `description`, `placeholder`, `caption`, `hint`, `tooltip`,
  `summary`, `children`, `textContent`, `innerHTML`, `__html`, the `aria-` texts, and every name that ends in `Label`, `Title`, `Text`, `Message`,
  `Heading`, `Description` or `Placeholder`.
- **In `{...}` and in such a value** the rule follows **the value of the expression**, however deep: every text that the expression can give is found. Changed after QA's B1 and B2.
  - **Followed:** both results of a condition; both sides of `??`, `||` and `+`; the right side of `&&` and `=`; the last part of `(a, b)`; a template and everything in its `${...}`; all values of a
    list or group, also with `...`; the list or group before `[key]`, `.key` and `?.`; what stands after `await` or before `as`, `satisfies` and `!`.
  - **Not followed, because it is no value:** the condition itself, the left side of `&&`, a comparison, and a key. So `["new", "old"].includes(s) && <b />` is fine.
  - **Not followed, a limit:** calls and functions. `{formatDate(d, "short")}` and `["home", "menu"].map(...)` are ordinary code.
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
- a text inside a call or a function, or before a method, when it is one of the two kinds above: `{names.join("and")}`, `{items.map(() => "saved")}`, `{"saved".toUpperCase()}`;
- a technical error text that is then shown, and text inside HTML in a string;
- text in a `.css`, `.svg` or `.json` file, or in `content-['...']` in a class;
- text in images or outside `src`, text put together from message pieces, and a message called with a fixed language.

**Possible false alarms:** a phrase that is a technical text, such as a font name, `"GET /products"` or the text of an own function like `invariant(ok, "No provider found")`, and a short value in an attribute that shows text, such as `<Text text="sm">`. Give such a property another name.

### Colour check
`i18n/vi.json` and `i18n/en.json`, by exact path, skip the colour name rule and only that rule. They are JSON, so they can hold no styles or code.

### Tests
- **Unit:** `toLanguage`, proxy, route, switch (request with `keepalive`, reload, failure, second press, no answer, stopped reload), home page and not-found page in both languages, and the checks.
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
  - as one of the values of an expression: `` <p>{`${n} ${n === 1 ? "product" : "products"}`}</p> `` (both words), `` aria-label={`${on ? "open" : "close"}`} ``, `<p>{{ draft: "Draft", live: "Live" }[status]}</p>`,
    `<p>{["Draft", "Live"][i]}</p>`, `<p>{[...["save"]]}</p>`, `<p>{(x, "save")}</p>`, `<p>{await "save"}</p>`, `` const label = `${on ? "Saved" : x}` ``, and two of these inside each other;
  - under a name that shows text: `metadata = { title: "Save" }`, `{ title: { default: "Save" } }`, `const entries = [{ label: "Home" }]`, `document.title = "Lưu"`, `class A { label = "Save" }`;
  - a phrase: `return "Save product"`, `const sizes = ["Small size"]`, `<VariantPicker sizes={["Small size"]} />`, `product.style = "Modern look"`, `const transform = (row) => "Draft saved"`, `{ "Product name": p.name }`, `` toast(`Saved ${n} products`) ``, `"A new product"`, `"I agree"`;
  - an accented letter: `` type T = `Mới ${string}` ``, `class A { #tên = 1 }`, `new Error("Lưu thất bại")`, `console.log("Lưu")`, `x === "Đã đăng"`, `{ "Đã đăng": 1 }`, `/Lưu/`, `type T = "Mới"`, `before:content-['Mới']`, and `const x = "Mới"` with the accents typed as separate characters (NFD).

  The accent check fails for `content: "Mới"`, `@apply before:content-['Mới']` and `suffix: " bước"` in a `.css` file.
- EC16: `pnpm lint` accepts "DSeller", "VI", "EN", `className={cn("flex p-2")}`, `const base = "flex p-2"`, `{ title: "text-lg" }`, `event.key !== "Escape"`, `["Escape", "Enter"]`, `new Error("No files")`, `super("API answered 500")`,
  `"Content-Type"`, `"PUT"`, `` `Bearer ${t}` ``, `"PRODUCT_NOT_FOUND"`, `"Asia/Ho_Chi_Minh"`, `{formatDate(d, "short")}`, an SVG path, an import path, `&nbsp;`, a comment in Vietnamese, `messages.home.title`, and QA's client as a whole. Also `new Error("No product " + id)`, `{["new", "old"].includes(s) && <b>{x}</b>}`, `{["home", "menu"].map((key) => <b key={key}>{messages[key]}</b>)}`,
  `{kind === "a" && x}` and `{messages.status[state ?? "draft"]}`.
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
- EC24: (after QA's B3) With a slow server, the seller presses "EN" on the not-found page and at once follows the link to the home page. The choice is stored. The home page that was already loading may still be
  Vietnamese; after a reload or the next complete load it is English. From a normal page, the same steps end in English by themselves.
- EC25: (after QA's B4, accepted limit) The answer to "EN" is slow, the seller opens another page and presses "VI" there, and the answer to "EN" arrives last: English is stored. No page mixes
  languages, and pressing "VI" once more stores Vietnamese.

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

After QA round 1:
- **B1, B2 and the false alarm** (`9b24d21`): the rule follows every value of an expression. The test puts 24 kinds of expression in 16 places, and each kind
  inside every other. 279 tests failed with the previous rule. A new kind is one more line in `kindsOfExpression`.
- **Also found:** `<p>{...["save"]}</p>` is a node type of its own between tags, so the rule's selector names it too.
- **B3** (`keepalive`): EC24 has a browser test. It puts a slow server, `e2e/slow-server.ts`, in front of the app, because `page.route()` would hold the
  request inside the browser. Without `keepalive` it failed five of five times, with it it passed eight of eight.

For QA:
- **Not checked:** Safari, Firefox, a real phone, a screen reader, and a page restored from the back/forward memory.
- **By hand:** EC21, a stopped reload. Only a unit test covers it.
- **Open until CI has run:** SonarQube. Its local connection failed. Unit tests cover 97 % of lines and 85 % of branches in `src`.
- **Commit `bd2d8b0` does not pass by itself:** a syntax error in `src/proxy.test.ts` breaks `pnpm test`, `pnpm lint` and `pnpm build`. The next commit, `83a89b2`, repairs it.

## SA review
- **Commit reviewed:** `bd8ff6f`, range `16d1f64..bd8ff6f`. Two changes were required, R1 and R2.
  Approved at `857dcaa` on 2027-01-01, before CI ran. QA then found B1 to B3; for the final approval see "After QA" below.
- **Required changes and result:**
  - **R1**, `apps/web/checks/no-interface-text.mjs:93` and `:97`, fixed in `857dcaa`: the rule missed an accented letter in a type made from a template
    (`` type T = `Mới ${string}` ``) and in a private name (`#tên`). AC7 promises every accented letter in the code. The rule now reads
    both kinds.
  - **R2**, `apps/web/checks/no-interface-text.mjs:114`, fixed in `857dcaa`, a design gap: phrases that start with "A" or "I", such as "A new product" and "I agree", were missed,
    and the limits did not name them. They are now in the design and EC15.
- **Check of the fix:** the SA read `857dcaa` and reran `pnpm lint`, the 501 web unit tests, the new code forms, and the 12 browser tests of the two changed files.
- **After QA, fix round 1:** fixed in `9b24d21` (B1, B2, false alarm) and `c14ac14` (B3). **Approved at `c14ac14`** on 2027-01-01, no required changes.
  - **B1, design gap and code bug:** the design named the kinds of expression as a list of examples, and `possibleTexts` followed that list but not the inside of a template. **Decision:** the rule now follows
    the value of an expression, with one written rule for what is a value and what is not.
  - **B2, same cause:** fixed with B1, not made a limit.
  - **B3, design gap:** fixed with `keepalive: true`. Tried with a server that needs 2 seconds: three of three choices were lost without it and stored with it.
  - **False alarm `new Error("No product " + id)`:** fixed, because its template form was already accepted. `invariant(...)`, `logger.error(...)` and `"GET /products"` stay false alarms:
    DSeller uses none of them yet, and one line with a reason solves it.
  - **Tried by the SA** in a copy: 26 kinds of expression, alone in nine places and nested in each other, 1,532 forms in all. The present rule misses 1,042, the new one none. 27 forms of
    ordinary code gave no false alarm, and all examples of the rule's test and `pnpm lint` passed.
  - **Checked in the fix:** the SA read both commits and reran `pnpm lint`, 925 web unit tests with coverage, all 82 browser tests with the production build, and the 1,532 forms
    against the committed rule: none missed, no false alarm. Dev also found `{...["save"]}` between tags, which the rule now reads. Not rerun: Go tests, because no Go code changed.
  - **Browser test for EC24:** reliable enough for CI. All nine switch tests passed six times each with eight running at once. The test fails only when the next page needs more than 3 seconds to
    load. Its slow server uses a free port of this computer, and is stopped also when the test fails.
  - **925 unit tests:** the whole run took 8.5 seconds. Most are combinations of two short lists, and a failed one names the kind of expression, the place and the exact code.
- **After QA, round 2:** B4, a design limit, **not fixed**, if the PO agrees to change the sentence "the last press always counts" under Scope.
  - **Cause:** the server stores what arrives last, and since `keepalive` a request survives the page that sent it. Two tabs could already do this before.
  - **Why not fix it:** it needs a slow first answer, a page change and a second press before that answer. A fix would have to number the presses across pages and tabs and make the server compare
    them. That is more code and more ways to fail than this is worth, and one press corrects it. Removing `keepalive` would bring back B3, which is more likely.
- **CI evidence for the fix**, run 53164099291 (code of `c14ac14`), reported by the lead: 925 web unit tests and 82 browser tests passed, none flaky or skipped. The EC24 test took 4.2 seconds.
  SonarQube: gate passed, 98.9 % coverage of new code, no issue and no security hotspot.
- **CI evidence**, run 53160858250 on draft pull request 5 (code of `857dcaa`), reported by the lead: lint, Go tests, 501 web unit tests, 81 browser tests without a flaky or skipped one, and the scan
  passed. `/vi` and `/en` are static pages. SonarQube: gate passed, 98.9 % coverage of new code, no issue and no security hotspot.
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

**Result after round 2: pass.** Retested on 2027-01-01 at `c14ac14`: AC2, AC3, AC6, AC7, EC9, EC15, EC16, EC20, EC21, EC24 and EC25. The other rows are from round 1, because only
one option of the switch's request changed in the application. B1 to B3 are fixed; B4, minor, is accepted by the PO as a limit.
- **Commands, all passed:** `pnpm lint`, `pnpm test` (925 web unit tests), `pnpm test:e2e` (82 browser tests, which also build the app).
- **CI for round 1**, run 53160858250, reported by the lead: everything passed, SonarQube gate passed.
- **CI for the fix**, run 53164099291 on the code of `c14ac14`, reported by the lead: passed, with 925 unit tests and 82 browser tests. SonarQube: gate OK, 98.9 % coverage of new code, 0 issues, 0 hotspots.
- **Still not tested:** Safari, Firefox, a real phone, a screen reader, and production over https.

Round 1: **fail**, because of AC7 (B1, B2). Everything a seller sees passes. Tested on 2027-01-01 at `857dcaa`, in Chromium, against the production build.
- **Commands, all passed:** `pnpm lint`, `pnpm test` (501 web unit tests; the Go results came from Go's test cache), `pnpm build`, `pnpm test:e2e` (81 browser tests).
- **Tests that fail when the code breaks:** QA broke the switch, proxy, route, default language and not-found page in 16 ways; the unit tests caught all 16.
- **Not tested:** Safari, Firefox, a real phone, a screen reader, and production over https.

"Own script" is a QA browser script outside the repository. "Real file" means that QA put the problem in `apps/web`, ran the command and restored the file.

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | EC1 |
| AC2 | pass | Round 1, own script: every text under Scope compared in both languages on both pages, with title, page description and the names in the accessibility tree. Round 2: switching still works |
| AC3 | pass | `language-switch.spec.ts`; own script closed and reopened a real browser profile: still English. Cookie: 365 days, `HttpOnly`, `SameSite=Lax`. Round 2: also kept with a slow server, see EC24; one rare exception is B4 |
| AC4 | pass | EC3, EC4 |
| AC5 | pass | EC2 |
| AC6 | pass | EC14. The CI workflow runs this check; its run for round 1 passed |
| AC7 | pass | Round 2, B1 and B2 in a real file: `pnpm lint` failed and named all eight words ("product", "products", "open", "close", "Draft" and "Live" twice) with file and line. 28 forms in all, among them new nested ones such as `` {n + `(${{ one: "piece" }[k] ?? "pieces"})`} ``: none missed. EC15, EC16, EC22 and EC23 pass |
| AC8 | pass | EC12; the accessibility tree shows the group "Ngôn ngữ" or "Language" and "pressed" on one button. No screen reader was used |
| EC1 | pass | `language.spec.ts` with browser language en-US; request with `Accept-Language: en` |
| EC2 | pass | Requests with all seven values: 200 and `lang="vi"`; `language.spec.ts` |
| EC3 | pass | Requests without scripts for `/` and `/khong-co` in both languages: `lang`, title, description, all texts and `aria-label`s right; 200 and 404 |
| EC4 | pass | Requests for all eight addresses in both languages: 404 with the complete DSeller page |
| EC5 | pass | `language-switch.spec.ts`; own script in a normal browser window. Chromium restored a plain test page from its back/forward memory, but no DSeller page, and named `no-store` as the reason. Over https not tested |
| EC6 | pass | Own script: the stale tab followed a link and was completely English; also two tabs pressed at the same moment |
| EC7 | pass | `counts the last press, also in a tab that still shows the old language` |
| EC8 | pass | Own script: five orders of quick presses; page, selected button and cookie agree, also after a reload. Presses during a running one are ignored, so EN then VI ends in English |
| EC9 | pass | `language-switch.spec.ts`; own script, repeated in round 2: text and cookie unchanged without a connection, works again after it. Also with an answer 500 (round 1). Connection lost before the reload: seen in the paper check of the prototype only |
| EC10 | pass | Requests with no, empty, `EN`, `fr` and a line break as value, and a wrong name: 400 without cookie |
| EC11 | pass | `keeps the language after a reload, a link and reopening the browser` starts on `/khong-co` |
| EC12 | pass | `switches by keyboard...`, `shows a focus mark on every element`, phone menu tests of `layout.spec.ts`; screenshot of the focus mark on "EN" at 375 px |
| EC13 | pass | `layout.spec.ts`, `not-found.spec.ts`, `accessibility.spec.ts`; own script: four widths, two pages, two languages, no scroll and no axe violation |
| EC14 | pass | Real files: all failing cases name language and key (a double key names only the language); CRLF, `404` as key and `\u00a0` are accepted |
| EC15 | pass | Real files: each of the 32 code examples of round 1 is reported by ESLint on its own line, again in round 2. The new examples are found too: those of B1 and B2 and `{[...["save"]]}`, `{(x, "save")}` and `const label` in a real file, `await` in the unit test. The accent check names all three `.css` forms (round 1) |
| EC16 | pass | Real file: no false alarm on the examples. Round 2: 22 more lines of ordinary code, such as `new Error("No product " + id)` and `{messages.count[n === 1 ? "one" : "many"]}`, gave none. An accented text in the same place, such as `new Error("Lưu " + id)`, is still reported |
| EC17 | pass | Real files: both phrases accepted, `i18n/en.json:19 hex colour: #fff` and `other/vi.json:2 colour name: tan` reported |
| EC18 | pass | Own script: only Be Vietnam Pro was drawn and only `localhost` was asked, both pages and languages |
| EC19 | pass | `layout.spec.ts`; own script in headless mode in both languages, and in a normal window in Vietnamese: no message |
| EC20 | pass | `works again after 10 seconds without an answer`, which really waits; own script in round 2: a press after 9 s sent nothing, after 10 s it worked, typed text stayed |
| EC21 | pass | By hand with a slowed server, repeated in round 2: the reload was stopped, and page and typed text stayed. An early press was ignored, after 10 s the switch worked. In round 1 also with VI after 10 s |
| EC22 | pass | Real file: the home page with `const state = "saved"` made the test fail with "saved" in both languages |
| EC23 | pass | Real files: `/san-pham/[id]`, a page in `(nhom)` and a page that no longer exists were named |
| EC24 | pass | `stores the choice when the seller leaves the page before the answer`. Own script with an answer after 2 s and after 5 s: on the not-found page press EN, follow the link, the home page is Vietnamese, then the choice is stored and **a reload shows English**. From the home page it ends in English by itself. Also stored when the seller opens another website, closes the tab or reloads before the answer |
| EC25 | pass | Own script with a slow server, in a normal browser window, three times: B4 was caused and the late answer to EN stored `en`. VI pressed once more stored `vi`, and a reload and the next complete load were Vietnamese. In a fourth run without that press, the reload was completely English, and one press on VI there made it Vietnamese for good. At every step all texts, `lang`, title, page description and selected button were in one language |

Remarks, no bugs:
- `pnpm dev` shows both pages in both languages, with 200 and 404.
- **False alarms in ordinary code**, listed in the design: `invariant(ok, "No provider found")`, `logger.error("API call failed")`, `"GET /products"`. Other kinds of ordinary code gave none.

## Bugs
(QA)

| ID | Severity | Steps, expected, actual | State |
|---|---|---|---|
| B1 | major | **Steps:** on a page, write `` <p>{`${n} ${n === 1 ? "product" : "products"}`}</p> `` or `` <a aria-label={`${on ? "open" : "close"}`} /> ``, then run `pnpm lint`. **Expected:** it fails: the design says that the rule looks through conditions and templates, and no limit names this form. **Actual:** it passes, also with "Saved" and under `const label`. Cause: `possibleTexts` in `apps/web/checks/no-interface-text.mjs` does not look into the `${...}` of a template. It is the usual way to write a plural. The browser test finds it only when the page shows it as it opens | fixed in `9b24d21`, retested |
| B2 | minor | **Steps:** write `<p>{{ draft: "Draft", live: "Live" }[status]}</p>` or `<p>{["Draft", "Live"][i]}</p>`, then run `pnpm lint`. **Expected:** it fails, as any text in `{...}` between tags, or the limits name this form. **Actual:** it passes | fixed in `9b24d21`, retested |
| B3 | minor | **Steps:** the server needs 2 s for `POST /language`. On `/khong-co` press EN and at once the link to the home page. **Expected:** English, the last choice. **Actual:** the home page is Vietnamese and nothing is stored, because the full page load cancels the request. From the home page, where a link does not load the page completely, it works. `keepalive: true` on the request may solve it (not tried) | fixed in `c14ac14`, retested |
| B4 | minor | **Steps:** the answer to "EN" is slow. On `/khong-co` press EN, follow the link to the home page, and press VI there, which is answered first. Then the answer to EN arrives. **Expected:** Vietnamese, because the last press counts (Scope). **Actual:** the page shows VI, but `en` is stored, and a reload is English. Possible since the fix of B3. It needs a first request that is slower than the second by more than the time between the presses; one more press on VI corrects it | accepted as a limit, see Scope and EC25 |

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
- Verify round 1, QA to SA: fail on AC7, everything a seller sees passes. B1 (major): the lint rule misses a text inside `${...}` in a template, the usual way to write a plural. B2 (minor): it misses a text picked from an object or list. B3 (minor): following a link while the language is being stored can lose the choice. CI and SonarQube passed with 98.9 % coverage of new code.
- Verify round 1, SA to QA and Dev: all three bugs are fixed now. The lint rule follows the value of an expression however deep, tried with 1,532 nested forms without a miss; the language request survives leaving the page (EC24). The PO must confirm the exact wording of one limit, and EC24.
- Verify round 1, PO to SA: both points accepted. With a slow server, one page in the old language is fine, but the choice must never be lost.
- Verify round 1, Dev to SA: fixed in `9b24d21` (B1, B2, one false alarm) and `c14ac14` (B3), 925 unit and 82 browser tests pass. EC24 now has a browser test with a slow server in front of the app.
- Verify round 1, SA to Dev and QA: fix approved at `c14ac14` with no required changes.
- Verify round 2, QA to SA: pass, B1 to B3 are fixed. B4 (minor, rare): after leaving the page, a late answer to an older press can replace a newer choice. QA suggests accepting it. CI passed on the fix.
- Verify round 2, SA to PO: accept B4 as a limit. A fix needs a number shared by all pages and tabs, which is more risk than this rare case is worth. Scope must then name the exception to "the last press counts".
- Verify round 2, PO to SA and QA: B4 accepted as a rare exception, now named under Scope. The story is accepted when QA confirms EC25: after the late answer, one more press stores Vietnamese and no page mixes languages.
- Verify round 2, QA to PO: EC25 passes in a real browser, three runs. The PO's condition is met, so the story is accepted.
- Lead: lint, tests, build, browser tests and docs validation rerun and passed. CI run 53164099291 passed on the same application code.
