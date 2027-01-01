---
type: Decision
title: Tech stack
description: Next.js with TypeScript for the frontend, Go for the backend, PostgreSQL for data.
tags: [decision, tech-stack]
status: stable
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T05:00:44Z" }
---

# Tech stack

**Decided** by the developer on 2027-01-01.

- **Frontend:** Next.js with TypeScript
- **Backend:** Go
- **Database:** PostgreSQL

The iKho stack (.NET and Angular) is not adopted. See the
[technical approach](../product/architecture.md) for how these fit together.

Image storage is covered in [object storage](./0007-object-storage.md).

## Still open

- Go web framework, database access and migration tools
- Where to host
