---
type: Architecture
title: DSeller technical approach
description: Proposed structure, data approach and phase 1 build order.
tags: [architecture, tech]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T04:49:00Z" }
---

# DSeller technical approach

Proposed, not final. The stack itself is an [open decision](../decisions/0002-tech-stack.md).

## Structure

- One web application, not microservices.
- Each marketplace is its own module (rules, export, later API), so adding an API does not
  rewrite the core.
- One PostgreSQL database, with a JSONB column for attributes that differ by marketplace and
  category.
- Background jobs for imports, AI tasks and later publishing. A job table in PostgreSQL is
  enough at the start.

## Phase 1 build order

1. Get the marketplaces' bulk-upload templates
2. Data model, based on their real columns
3. Import
4. Pre-publish checks
5. Price calculation
6. Export
