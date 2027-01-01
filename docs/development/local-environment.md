---
type: Playbook
title: Local development environment
description: Commands, addresses and local-only logins for running DSeller on a developer machine.
tags: [development, docker, storage]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T12:30:00Z" }
---

# Local development environment

Needs Docker Desktop. The services are defined in `compose.yaml` and listen on this machine only.

| Command (repository root) | What it does |
|---|---|
| `pnpm dev` | Runs the applications |
| `pnpm test` | Starts PostgreSQL and runs the backend tests, including integration tests |
| `pnpm db:up` | Starts PostgreSQL |
| `pnpm storage:up` | Starts object storage and creates the image bucket |
| `pnpm db:down` | Stops the containers; data is kept |

| Service | Address | Login |
|---|---|---|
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

## SonarQube in Claude Code

`.mcp.json` adds SonarSource's MCP server, read-only, so the assistant can read issues and fix
them in the code. It needs Docker and a token:

1. Create a token in SonarQube Cloud under account security.
2. Add a Windows user environment variable `SONARQUBE_TOKEN` with that value. Never put it in a
   file in this repository.
3. Restart the terminal and Claude Code, approve the `sonarqube` server, and check it with `/mcp`.
