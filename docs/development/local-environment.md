---
type: Playbook
title: Local development environment
description: Commands, addresses, local-only logins and git worktrees for running DSeller on a developer machine.
tags: [development, docker, storage]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T12:58:28Z" }
---

# Local development environment

Needs Docker Desktop, and internet access to Google Fonts for `pnpm dev`, `pnpm build` and `pnpm test:e2e`:
Next.js downloads the interface font and then serves it itself. The services are defined in `compose.yaml` and listen on this machine only.

| Command (repository root) | What it does |
|---|---|
| `pnpm dev` | Runs the applications. Also starts PostgreSQL and object storage |
| `pnpm test` | Starts PostgreSQL and object storage, and runs the web unit tests and the backend tests, including integration tests and the check of the [module rules](../product/architecture.md) |
| `pnpm test:e2e` | Builds the web app and runs the browser tests against it with the real backend, PostgreSQL and object storage. Needs Docker |
| `pnpm contract:generate` | Writes the Go and TypeScript types from the API contract. Needs Docker |
| `pnpm db:up` | Starts PostgreSQL |
| `pnpm storage:up` | Starts object storage and creates the image bucket |
| `pnpm db:down` | Stops the containers; data is kept |
| `pnpm worktree:setup` | Only in a [git worktree](#git-worktrees): gives it its own ports, containers and data |

| Service | Address | Login |
|---|---|---|
| Web app | http://localhost:3000 (not `127.0.0.1`) | none |
| API | http://127.0.0.1:8080 | none |
| PostgreSQL | 127.0.0.1:5433, database `dseller` | no password |
| Storage, S3 API | http://127.0.0.1:9000 | as the console |
| Storage, web console | http://127.0.0.1:9001 | user `dseller`, password `dseller-local-only` |

The API reads `DATABASE_URL`, and integration tests create throwaway databases on the server in
`TEST_DATABASE_URL`. `compose.yaml` sets both.

The API also needs `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`, `S3_ACCESS_KEY` and `S3_SECRET_KEY`, and does not start without them.
`compose.yaml` sets them. `S3_ENDPOINT` is only `http://` or `https://`, the host and a port, without a `/` at the end. The server starts while
storage is away.

`pnpm dev`, `pnpm test` and `pnpm test:e2e` need ports 5433, 9000 and 9001, so no other program may use them. A git worktree has
[ports of its own](#git-worktrees).

`API_URL` tells the web app where the backend is. The default is `http://127.0.0.1:8080`, or the API of the git worktree, so `pnpm dev` needs
no setting. It must start with `http://` or `https://`; a path in it is ignored. It is read while the server runs, so one
build works with every backend. The browser calls `/api/...` on the web app's own address, and the web app removes
`/api` and forwards the rest: `/api/readyz` goes to `/readyz`.

The storage login is also the local `S3_ACCESS_KEY` and `S3_SECRET_KEY`. The bucket is
`dseller-images`; only `pnpm storage:up` creates it. See [object storage](../decisions/0007-object-storage.md).

Each storage test makes a bucket of its own, `test-...`, and removes it. A test run that is killed can leave one; delete it in the web
console. No test uses `dseller-images`.

**Two first test runs at the same time:** while the containers do not exist yet, one or both can end with "Conflict" or "already exists",
because both try to create them. Run the failed one again, or run the tests once alone first. After that, runs at the same time work. The same can happen once after
`compose.yaml` changes a container, because Docker then replaces it. The data is kept.

**Local only.** This repository is public, so never use these values anywhere else. Production
needs its own secrets, kept out of the repository, and a limited access key for the backend.

## Migrations

The backend applies pending migrations to its database each time it starts, so `pnpm dev` and `pnpm test:e2e` change the
local database `dseller`, and run background jobs in it. `pnpm test` uses only throwaway databases.

To start over with the job table: `DROP SCHEMA jobs CASCADE`, then start the backend again.

A migration can still change until its story is accepted, and goose does not notice a changed file. Build such a
story in a Compose project of its own, which has its own containers and database. A [git worktree](#git-worktrees) has one.
In the main checkout, set two variables in Git Bash, in every new shell:

```bash
export COMPOSE_PROJECT_NAME=dseller-story DSELLER_WORKTREE=4   # a number from 1 to 4 that no worktree has
node scripts/compose.cjs config | grep '^name'                 # must print dseller-story

pnpm dev       # http://localhost:43000
pnpm db:down   # at the end

docker compose -p dseller-story down --volumes   # only to delete its data, too
```

All `pnpm` scripts then use this project and [the ports of this number](#git-worktrees), also `pnpm test` and `pnpm test:e2e`.

## Git worktrees

Several git worktrees can run and test DSeller at the same time. Each has its own ports, containers, database and stored files. The main
checkout needs no set-up and keeps the addresses above.

Create the worktree beside the repository, and set it up once:

```bash
git worktree add ../s012 <branch>
cd ../s012
pnpm install
pnpm worktree:setup
```

The set-up chooses the lowest free number from 1 to 4, writes it to `.env`, which git ignores, and prints the addresses and the name of the
worktree's Compose project. Run it again to see them again. The number comes before each port:

| | Main checkout | Worktree 1 | Worktree 2 |
|---|---|---|---|
| Web app | 3000 | 13000 | 23000 |
| API | 8080 | 18080 | 28080 |
| PostgreSQL | 5433 | 15433 | 25433 |
| Storage, console | 9000, 9001 | 19000, 19001 | 29000, 29001 |
| Browser tests | 3100-3103 | 13100-13103 | 23100-23103 |

- Each worktree needs about 1 GB of disk, and its first start is slow, because it downloads and compiles the Go code again.
- The `pnpm` scripts always use the worktree's own project and ignore `COMPOSE_PROJECT_NAME`, `COMPOSE_FILE` and `DSELLER_WORKTREE` of the shell.
  Without the set-up they stop. For other Compose commands, write `node scripts/compose.cjs` instead of `docker compose`.
- **Plain `docker compose` does not check the set-up.** Before the set-up it can use the main checkout's containers and data, for example in
  a folder called `dseller`. Worktrees of older branches, without `scripts/compose.cjs`, have no protection at all, also in the `pnpm` scripts.
- **Do not export `API_URL` or `PORT`.** A value in the shell wins in a worktree, too, and a leftover `API_URL` connects its web app to the API and
  the data of another checkout.
- **Never copy a worktree's `.env` into the main checkout.** The scripts do not read it there, but Compose does. It then uses the worktree's
  containers, or gives the main checkout's containers other ports.
- Delete the data before you move a worktree. At the new place it needs the set-up again and starts with empty data.
- All checkouts share the cookies of `localhost`, so changing the language in one changes it in the others in the same browser.

### How many at once

Needed for one worktree, measured on Windows with 16 GB:

| What runs | Memory |
|---|---|
| `pnpm dev` with storage | about 1.1 GB, and 1.4 GB while it starts |
| `pnpm test` | about 1.25 GB, and 2 GB the first time |
| `pnpm test:e2e --workers=1` | about 1 GB |

- With 16 GB, run `pnpm dev` in at most two worktrees, and one test run at a time. A third worktree needs more free memory than such a computer usually has.
- Two browser test runs at once: use `pnpm test:e2e --workers=1` in both, with about 3.5 GB free. This number is calculated, not measured.

### Delete a worktree

1. Stop `pnpm dev`.
2. Run the command that the set-up printed, **outside every checkout**, for example in your home folder:
   `docker compose -p dseller-s012-3f9a1c20 down --volumes`
3. Remove the folder: `git worktree remove ../s012`, in the main checkout.

On Windows, step 3 usually ends with "Directory not empty", because git cannot delete the folder links that pnpm makes, or with "Filename too long".
Git has then already removed the worktree from its list, and only the rest of the folder is left. Delete it in Git Bash with `rm -rf ../s012`. With any
other message, such as "contains modified or untracked files", nothing was deleted: look at those files first.

If step 2 prints "Resource is still in use", an interrupted browser test run left its container. Run
`docker rm --force dseller-s012-3f9a1c20-e2e-api`, then step 2 again.

**Warning:** always write the full name, not a variable. Without a name, or with an empty one, `down --volumes` deletes the data of the checkout in the
current folder. In the main checkout, that is the local database and all stored files.

Without the deletion, a new worktree at the same path gets the old data.

**Is the folder gone already?** The containers and data stay until you run step 2. Find the name with:

```bash
docker volume ls --filter name=dseller-
```

The name of the project is the part before the first `_`. Two names can differ only in the last 8 characters, so first compare it with the
names that are still in use: `git worktree list` shows the worktrees, and `pnpm worktree:setup` prints the name again in each one. Worktrees
of separate clones are not in that list. The main checkout's volumes start with `dseller_`, so they are not shown, and neither are projects
that someone named differently.

### "Port is already allocated"

- Another program uses the port, or containers of a deleted worktree still run. `docker compose ls --all` shows them.
- Two worktrees have the same number, because they were set up in the same moment or belong to separate clones. Their data is
  separate all the same. In one of them, run `pnpm db:down`, delete `.env` and run `pnpm worktree:setup` again. If they belong to separate clones,
  write another number after `DSELLER_WORKTREE=` in `.env` instead.
- On Linux, a connection can use one of the ports of worktrees 3 and 4 for a short time. Start again.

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

The tests need Docker, for the real backend with PostgreSQL and object storage. `pnpm dev` may keep running, but these ports must
be free. In a [git worktree](#git-worktrees), its number comes before them:

| Port | What runs there during the tests |
|---|---|
| 3100 | The web app, with the real backend |
| 3101 | The same build, for the tests in which the API fails |
| 3102 | The real backend, in the container `dseller-e2e-api` |
| 3103 | An API that gives the wrong answers of `service-status.spec.ts` |

- The tests remove their container at the end. After an interrupted run it may stay; the next run removes it, or
  `docker rm --force dseller-e2e-api`. In a worktree or a project of its own, the project's name replaces `dseller`. The containers of PostgreSQL and object storage keep running, as after `pnpm test`.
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
