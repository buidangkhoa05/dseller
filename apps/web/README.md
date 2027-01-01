# DSeller web

The Next.js app that sellers use. Commands, addresses and one-time setup are on the
[local environment page](../../docs/development/local-environment.md).

## Add a screen

1. Add `src/app/[language]/<name>/page.tsx`. Start with one `<h1>`, and no `<main>`: the layout in
   `src/components/app-shell/` already has it, with the top bar and the menu. The address is `/<name>`;
   `src/proxy.ts` adds the language.
2. Write every text in **both** `src/i18n/vi.json` and `src/i18n/en.json`, in a group for the screen.
   - Server component: `const { home } = await getMessages()`, from `src/i18n/current-language.ts`
   - Client component: `const { home } = useLanguage().messages`, from `src/i18n/language-provider.tsx`
3. Add one line to `src/components/app-shell/menu-entries.ts`, with `<name>` as `segment` and a key of
   the group `menu` as `messageKey`.
4. Use only the semantic and component tokens in `src/app/tokens.css`, such as `bg-surface` and
   `text-text-muted`. `pnpm test` fails for any other colour. Need a new one? Add a token there.
5. Put a wide table in its own box with `overflow-x-auto`, so that the page does not scroll sideways.
6. Add the page to `e2e/pages.ts`, with an address that opens it. The browser tests then check its
   texts and its accessibility. `pnpm test` fails when a page is missing there.

## Interface text

- `pnpm lint` fails for a text in the code, and `pnpm test` for a key that one language misses, and for
  an accented text in a `.css` or `.svg` file. The browser tests fail when a page shows a text that is not in
  the message file.
- Some forms are found by nobody but the reviewer, such as an unaccented text in an error that no test opens.
  They are listed in [S-003](../../docs/delivery/stories/S-003-vietnamese-and-english.md).
- A false alarm of the lint rule? Use `// eslint-disable-next-line dseller/no-interface-text -- reason`, but
  never for a text that a seller reads.
