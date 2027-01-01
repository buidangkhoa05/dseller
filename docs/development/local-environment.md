---
type: Playbook
title: Local development environment
description: Commands, addresses and local-only logins for running DSeller on a developer machine.
tags: [development, docker, storage]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T19:21:05Z" }
---

# Local development environment

Needs Docker Desktop, and internet access to Google Fonts for `pnpm dev`, `pnpm build` and `pnpm test:e2e`:
Next.js downloads the interface font and then serves it itself. The services are defined in `compose.yaml` and listen on this machine only.

| Command (repository root) | What it does |
|---|---|
| `pnpm dev` | Runs the applications |
| `pnpm test` | Starts PostgreSQL and runs the web unit tests and the backend tests, including integration tests |
| `pnpm test:e2e` | Builds the web app and runs the browser tests against it on port 3100. Needs no Docker |
| `pnpm contract:generate` | Writes the Go and TypeScript types from the API contract. Needs Docker |
| `pnpm db:up` | Starts PostgreSQL |
| `pnpm storage:up` | Starts object storage and creates the image bucket |
| `pnpm db:down` | Stops the containers; data is kept |

| Service | Address | Login |
|---|---|---|
| Web app | http://localhost:3000 (not `127.0.0.1`) | none |
| API | http://127.0.0.1:8080 | none |
| PostgreSQL | 127.0.0.1:5433, database `dseller` | no password |
| Storage, S3 API | http://127.0.0.1:9000 | as the console |
| Storage, web console | http://127.0.0.1:9001 | user `dseller`, password `dseller-local-only` |

The API reads `DATABASE_URL`, and integration tests create throwaway databases on the server in
`TEST_DATABASE_URL`. `compose.yaml` sets both.

The storage login is also the local `S3_ACCESS_KEY` and `S3_SECRET_KEY`. The bucket is
`dseller-images`. See [object storage](../decisions/0007-object-storage.md).

**Local only.** This repository is public, so never use these values anywhere else. Production
needs its own secrets, kept out of the repository, and a limited access key for the backend.

## API contract

`apps/api/contract/openapi.yaml` describes the API. After a change, run `pnpm contract:generate` and commit the
result. Never edit the generated files, or add files next to them, in `apps/api/internal/platform/contract/` and
`apps/web/src/lib/api/generated/`: CI deletes both folders, generates them again and fails on any difference.
In the contract, set `additionalProperties: false` on every object, so that the tests also find an extra field.

## Browser tests

Install Playwright's Chromium once, and again when Playwright is updated:

```bash
pnpm --filter web exec playwright install chromium
```

Port 3100 must be free; `pnpm dev` may keep running. If Smart App Control ever blocks Chromium, use the
installed Microsoft Edge: add `channel: "msedge"` to the project in `apps/web/playwright.config.ts` on that
computer only, and do not commit it. Do not turn Smart App Control off.

`pnpm --filter web test:coverage` shows the unit test coverage of the web app.

## SonarQube in Claude Code

`.mcp.json` adds SonarSource's MCP server, read-only, so the assistant can read issues and fix
them in the code. It needs Docker and a token:

1. Create a token in SonarQube Cloud under account security.
2. Add a Windows user environment variable `SONARQUBE_TOKEN` with that value. Never put it in a
   file in this repository.
3. Restart the terminal and Claude Code, approve the `sonarqube` server, and check it with `/mcp`.
