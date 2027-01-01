---
type: Decision
title: Repository location
description: Open decision on whether DSeller moves out of the iKho folder.
tags: [decision, repository]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T04:49:00Z" }
---

# Repository location

**Open.** DSeller is its own git repository at `D:\Workspace\iKho\dseller`, inside the iKho
repository.

**Risk:** running `git add .` in iKho would record DSeller as a broken submodule link.

- **Move to `D:\Workspace\dseller`** (recommended): they are separate products. Any later stock
  integration with iKho would go through an API.
- **Stay:** add `dseller/` to iKho's ignore list.
