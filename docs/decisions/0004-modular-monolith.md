---
type: Decision
title: Modular monolith backend
description: The Go backend is one deployable, split into modules with enforced boundaries.
tags: [decision, architecture, backend]
status: stable
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T05:03:34Z" }
---

# Modular monolith backend

**Decided** by the developer on 2027-01-01: the Go backend is a modular monolith.

**Why it fits:** one person can build, deploy and debug a single program, and clear module
boundaries still allow a module to be split out later.

The module list and boundary rules are a proposal in the
[technical approach](../product/architecture.md).
