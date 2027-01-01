---
type: Decision
title: Repository location
description: DSeller lives in its own folder next to iKho.
tags: [decision, repository]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T09:53:33Z" }
---

# Repository location

**Decided 2027-01-01:** DSeller lives at `D:\Workspace\dseller`, next to the iKho repository,
not inside it.

- They are separate products. Any later stock integration with iKho would go through an API.
- The earlier location, `D:\Workspace\iKho\dseller`, risked `git add .` in iKho recording
  DSeller as a broken submodule link.
