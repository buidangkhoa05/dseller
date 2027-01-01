# DSeller web

The Next.js app that sellers use. Commands, addresses and one-time setup are on the
[local environment page](../../docs/development/local-environment.md).

## Add a screen

1. Add `src/app/<name>/page.tsx`. Start with one `<h1>`, and no `<main>`: the layout in
   `src/components/app-shell/` already has it, with the top bar and the menu.
2. Add one line to `src/components/app-shell/menu-entries.ts`, with `<name>` as `segment`.
3. Use only the semantic and component tokens in `src/app/tokens.css`, such as `bg-surface` and
   `text-text-muted`. `pnpm test` fails for any other colour. Need a new one? Add a token there.
4. Put a wide table in its own box with `overflow-x-auto`, so that the page does not scroll sideways.
5. Add the address to `e2e/accessibility.spec.ts`.
