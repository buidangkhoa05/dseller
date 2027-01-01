---
type: Playbook
title: Local development environment
description: Commands, addresses and local-only logins for running DSeller on a developer machine.
tags: [development, docker, storage]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T23:06:51Z" }
---

# Local development environment

Needs Docker Desktop, and internet access to Google Fonts for `pnpm dev`, `pnpm build` and `pnpm test:e2e`:
Next.js downloads the interface font and then serves it itself. The services are defined in `compose.yaml` and listen on this machine only.

| Command (repository root) | What it does |
|---|---|
| `pnpm dev` | Runs the applications |
| `pnpm test` | Starts PostgreSQL and runs the web unit tests and the backend tests, including integration tests and the check of the [module rules](../product/architecture.md) |
| `pnpm test:e2e` | Builds the web app and runs the browser tests against it with the real backend. Needs Docker |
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

`API_URL` tells the web app where the backend is. The default is `http://127.0.0.1:8080`, so `pnpm dev` needs no
setting. It must start with `http://` or `https://`; a path in it is ignored. It is read while the server runs, so one
build works with every backend. The browser calls `/api/...` on the web app's own address, and the web app removes
`/api` and forwards the rest: `/api/readyz` goes to `/readyz`.

The storage login is also the local `S3_ACCESS_KEY` and `S3_SECRET_KEY`. The bucket is
`dseller-images`. See [object storage](../decisions/0007-object-storage.md).

**Local only.** This repository is public, so never use these values anywhere else. Production
needs its own secrets, kept out of the repository, and a limited access key for the backend.

## Migrations

The backend applies pending migrations to its database each time it starts, so `pnpm dev` and `pnpm test:e2e` change the
local database `dseller`, and run background jobs in it. `pnpm test` uses only throwaway databases.

To start over with the job table: `DROP SCHEMA jobs CASCADE`, then start the backend again.

A migration can still change until its story is accepted, and goose does not notice a changed file. Build such a
story in a Compose project of its own, which has its own containers and database. Write an override file **outside the
repository**, so that it can run next to the normal project:

```yaml
services:
  api:
    ports: !override ["127.0.0.1:18080:8080"]
  postgres:
    ports: !override ["127.0.0.1:15433:5432"]
```

In Git Bash, in every new shell, with absolute paths and `;` between them:

```bash
export COMPOSE_PROJECT_NAME=dseller-story
export COMPOSE_FILE="<repository>/compose.yaml;<folder of the file>/override.yaml"
docker compose config | grep '^name'   # must print dseller-story

API_URL=http://127.0.0.1:18080 PORT=3200 pnpm dev   # http://localhost:3200
docker compose down                                 # at the end; add -v to delete its database, too
```

`pnpm test` and `pnpm test:e2e` then use this project, too. The ports of the browser tests and of object storage are
not moved, so run the browser tests only once at a time, and no second object storage.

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

The tests need Docker, for the real backend with PostgreSQL. `pnpm dev` may keep running, but these ports must
be free:

| Port | What runs there during the tests |
|---|---|
| 3100 | The web app, with the real backend |
| 3101 | The same build, for the tests in which the API fails |
| 3102 | The real backend, in the container `dseller-e2e-api` |
| 3103 | An API that gives the wrong answers of `service-status.spec.ts` |

- The tests remove their container at the end. After an interrupted run it may stay; the next run removes it, or
  `docker rm --force dseller-e2e-api`. The PostgreSQL container keeps running, as after `pnpm test`.
- They use the local database `dseller` and must only read from it; only the backend's start
  [migrates it](#migrations). The first test that writes needs its own database.
- To repeat `service-status.spec.ts` with `--repeat-each`, add `--workers=1`: its tests share port 3103.

If Smart App Control ever blocks Chromium, use the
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
