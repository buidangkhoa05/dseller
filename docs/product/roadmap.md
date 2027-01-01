---
type: Roadmap
title: DSeller roadmap
description: Four phases from an Excel-based listing checker to a multichannel platform, with a gate after each.
tags: [product, roadmap]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T04:49:00Z" }
---

# DSeller roadmap

Each phase must be usable on its own. The build order and structure are in
[architecture](./architecture.md).

: check and export (no API needed)

- Master product: name, description, images, variations, SKU, cost, weight
- Import from Excel/CSV, including files sellers export from their own shops
- Rule sets for [Shopee](../marketplaces/shopee.md) and [TikTok Shop](../marketplaces/tiktok-shop.md)
- Pre-publish check that points to the wrong field and how to fix it
- Minimum profitable price, with an editable fee table
- Export to each marketplace's bulk-upload template (confirm the current templates first)

**Gate:** 5 real shops use it a second time, and exported files upload successfully.

## Phase 2: AI, cosmetics niche and first paying users

- AI suggestions for category, attributes, name and description, approved by the seller
- Draft product from photos
- Risky-wording warnings; product paperwork with expiry reminders
- Accounts, plans, AI usage limits

**Gate:** about 10 paying shops, then register a company and apply for API access.

## Phase 3: publish through APIs

- TikTok Shop first, then Shopee; Lazada on demand
- One-click publish, review status, retry, duplicate protection
- Edit the master and update chosen marketplaces, with history and undo

**If access is refused:** keep file export, or partner with an approved provider.

## Phase 4: expand

- Match existing listings, sync prices, then stock
- Profit per SKU, several users and shops, more niches, Amazon/Etsy
- Orders and invoices only after legal advice, because they involve buyers' personal data
