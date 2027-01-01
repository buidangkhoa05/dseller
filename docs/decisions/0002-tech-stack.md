---
type: Decision
title: Tech stack
description: Open decision on which stack to build DSeller on.
tags: [decision, tech-stack]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T04:49:00Z" }
---

# Tech stack

**Open.**

- **.NET 10 + Angular 19 + PostgreSQL** (currently recommended, if the developer is comfortable
  with both): the stack of the iKho repository, so its patterns can be reused. Leave out iKho's
  microservices, Kafka and gateway.
- **Next.js + TypeScript + PostgreSQL** (suggested first, before iKho was looked at): better if
  one language throughout is preferred.

See the [technical approach](../product/architecture.md), which holds for either option.
