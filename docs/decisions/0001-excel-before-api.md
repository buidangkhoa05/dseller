---
type: Decision
title: Excel before API
description: Phase 1 works through Excel files, without marketplace APIs.
tags: [decision, architecture]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T04:40:00Z" }
---

# Excel before API

**Proposed:** phase 1 of the [roadmap](../product/roadmap.md) imports and exports files only.

**Why:** there is no registered company yet, and [Shopee](../marketplaces/shopee.md) and
[TikTok Shop](../marketplaces/tiktok-shop.md) both ask for business documents.

**Consequence:** each marketplace is a separate module (rules, export, later API), so an API can
be added without rewriting the core.
