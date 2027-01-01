---
name: go-design
description: Design patterns, interfaces and module boundaries for DSeller's Go modular monolith. Use when designing a module, type or API, or when code needs restructuring.
---

# Go design

Read `docs/product/architecture.md` first; its module rules win.

- Use a pattern to solve a real problem, and say which one and why. Plain code otherwise.
- Marketplace differences: **Strategy**, one implementation per marketplace under `marketplace/`.
- Checks: each rule is its own type behind one small interface, run as a list.
- External systems (PostgreSQL, S3, Excel files): **Adapter** behind an interface.
- Define interfaces where they are used, keep them small, accept interfaces, return structs.
- Wire dependencies by hand through constructors in `cmd/server`. No globals, no `init()`.
- Functional options only when a constructor has many optional settings.
- Enums start at 1, or use 0 for "unknown".
- Every external call has a timeout. Bound pools, queues, uploads and file sizes.
- `defer Close()` right after opening. Panic only for programmer bugs.
- Do not mix a refactor with a behaviour change in one commit.
