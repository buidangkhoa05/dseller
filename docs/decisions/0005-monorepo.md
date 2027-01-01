---
type: Decision
title: Monorepo with pnpm workspaces
description: One repository for the web app and the Go backend, run through pnpm workspaces.
tags: [decision, monorepo, tooling]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T06:06:13Z" }
---

# Monorepo with pnpm workspaces

**Decided** by the developer: the project is a monorepo using the easiest tool.

**Choice:** pnpm workspaces. The apps are in `apps/web` and `apps/api`; each exposes `dev`,
`build`, `test` and `lint` scripts, and root commands run them all.

**Not chosen for now:** Turborepo and Nx add caching, but on the developer's Windows machine Smart
App Control blocked Turborepo's program and Nx's copy of its native module. Reconsider when builds
become slow.

## Running Go

Smart App Control also blocks programs that Go has just built on that machine, so the Go backend
runs and is tested in a Linux container (`compose.yaml`). `pnpm dev` and `pnpm test` do this and
need Docker Desktop. `build` and `lint` run on the host. The Go server does not reload on file
changes; restart `pnpm dev`.
