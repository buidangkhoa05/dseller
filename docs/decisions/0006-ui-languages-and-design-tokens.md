---
type: Decision
title: UI languages, design tokens and assisted UI
description: The interface is Vietnamese and English, uses three-layer colour tokens with an indigo primary, and summarises work with charts and suggestions.
tags: [decision, ui, i18n, design]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T10:09:52Z" }
---

# UI languages, design tokens and assisted UI

Requested by the developer on 2027-01-01 after a review of the screen mockups. The exact colour
and the feature details below are proposals that have not been reviewed yet.

- **Languages:** Vietnamese (default) and English. Only interface text is translated; product
  names and listing text written by the seller are not. The Next.js app should use message keys.
- **Colour tokens:** primitive, semantic and component layers. Screens use only the last two.
  Primary is indigo `#4f46e5`, replacing teal. See `mockup/tokens.css`.
- **Smart, not a plain CRUD app:** the overview opens with a summary and ranked actions, charts
  show readiness and profit, and the app suggests prices, fixes and attributes. The seller
  approves every change. The mockup computes these from sample data; no AI is connected.
- **Export rule:** blocked and draft products are skipped. Products with warnings are exported,
  and the seller can leave out those that lose money.
