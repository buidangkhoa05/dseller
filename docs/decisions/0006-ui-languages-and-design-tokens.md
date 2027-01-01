---
type: Decision
title: UI languages, design tokens and assisted UI
description: The interface is Vietnamese and English, uses three-layer colour tokens with an indigo primary, and summarises work with charts and suggestions.
tags: [decision, ui, i18n, design]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T15:34:13Z" }
---

# UI languages, design tokens and assisted UI

Requested by the developer on 2027-01-01 after a review of the screen mockups. The exact colour
and the feature details below are proposals that have not been reviewed yet.

- **Languages:** Vietnamese (default) and English. Only interface text is translated; product
  names and listing text written by the seller are not.
  - **In the app:** every text has a message key in `apps/web/src/i18n/vi.json` and `en.json`. The language is
    in a cookie; how it works is in [decision 0011](./0011-web-and-contract-tools.md).
  - **The checks:** CI fails for a key that one language misses, for interface text written in the code, and
    for a page that shows a text from outside the message files. They cannot find every form, so the code
    review looks too.
- **Colour tokens:** primitive, semantic and component layers. Screens use only the last two.
  Primary is indigo `#4f46e5`, replacing teal. The values come from `mockup/tokens.css`.
  - **In the app:** all layers are in `apps/web/src/app/tokens.css`, the only file with literal colours.
    Primitives are named `--primitive-*` and have no utility class. Tailwind's default palette is removed.
  - **The check:** `apps/web/checks/` holds a test that `pnpm test` and CI run. It fails when a file in
    `apps/web/src` uses a literal colour, a primitive token or a default palette colour. It is needed
    because a removed class such as `bg-red-500` gives no colour and no error.
- **Smart, not a plain CRUD app:** the overview opens with a summary and ranked actions, charts
  show readiness and profit, and the app suggests prices, fixes and attributes. The seller
  approves every change. The mockup computes these from sample data; no AI is connected.
- **Export rule:** blocked and draft products are skipped. Products with warnings are exported,
  and the seller can leave out those that lose money.
