---
type: Roadmap
title: DSeller roadmap
description: Four phases from an Excel-based listing checker to a multichannel platform, with a gate after each.
tags: [product, roadmap]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T12:00:00Z" }
---

# DSeller roadmap

Dates, epics and gates for this year are in the [2027 delivery plan](./plan-2027.md).
Each phase must be usable on its own. The build order and structure are in
[architecture](./architecture.md).

: check and export (no API needed)

- One marketplace first (TikTok Shop by default), then the second
- Invite-only login, shop isolation and hosting, so that outside shops can pilot
- Master product: name, description, images, variations, SKU, cost, weight
- Import from Excel/CSV, including files sellers export from their own shops
- Rule sets for [Shopee](../marketplaces/shopee.md) and [TikTok Shop](../marketplaces/tiktok-shop.md)
- Pre-publish check that points to the wrong field and how to fix it
- Minimum profitable price, with an editable fee table
- Export to each marketplace's bulk-upload template (confirm the current templates first)

**Gate:** 5 real shops use it a second time, and exported files upload successfully.

## Phase 2: AI, cosmetics niche and first paying users

- AI suggestions for category and attributes, approved by the seller
- Risky-wording warnings
- Owner-created accounts, plans, AI usage limits
- Later, after the paying gate: drafts from photos, product paperwork with expiry reminders

**Gate:** about 10 paying shops, then register a company and apply for API access.

## Phase 3: publish through APIs

- A 2027 stretch goal, not a commitment: TikTok Shop first, then Shopee; Lazada on demand
- One-click publish, review status, retry, duplicate protection
- Edit the master and update chosen marketplaces, with history and undo

**If access is refused:** keep file export, or partner with an approved provider.

## Phase 4: expand

- Match existing listings, sync prices, then stock
- Profit per SKU, several users and shops, more niches, Amazon/Etsy
- Orders and invoices only after legal advice, because they involve buyers' personal data
