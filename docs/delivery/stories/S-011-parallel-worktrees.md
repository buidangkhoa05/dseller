---
type: Story
title: "S-011: two worktrees run side by side"
description: Agents in separate git worktrees can run and test DSeller at the same time without disturbing each other.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: [S-005, S-009]
x-dseller-branch: "story/s-011-parallel-worktrees"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T11:21:43Z" }
---

# S-011: two worktrees run side by side

## Progress
- [x] PO: goal, scope and criteria written
- [x] SA: design and edge cases written
- [ ] PO and SA agreed
- [ ] Dev: analysed, questions answered, approach confirmed by SA
- [ ] Dev: implemented, checks pass
- [ ] SA: one full code review done, required changes fixed, approved
- [ ] QA: all criteria and edge cases pass
- [ ] PO: accepted
- [ ] Lead: checks rerun, branch pushed, pull request opened
- [ ] CI passed

## Goal
The [delivery plan](../../product/plan-2027.md) expects up to three agents in parallel, one worktree
each. Today every checkout uses the same fixed ports, so the second one cannot start.

## Scope
In:
- Different local ports per worktree for the web app, browser tests, API, PostgreSQL and storage
- Separate containers and data per worktree, and a way to delete them when the worktree is no longer needed
- Protection of the main checkout when the set-up of a worktree was forgotten
- Instructions in the [local environment page](../../development/local-environment.md)

Out: changing the team workflow to run agents in parallel (an owner decision), creating worktrees
automatically, CI changes, production ports.

## Acceptance criteria
- AC1: With nothing configured, the main checkout uses the same addresses as today: API 8080,
  PostgreSQL 5433, storage 9000 and 9001, and web 3000. It keeps its local database and stored files.
- AC2: Three worktrees, set up as documented, run `pnpm dev` and `pnpm storage:up` at the same time
  without a port or container name conflict. The main checkout, without set-up, can be one of them.
- AC3: In each worktree the web app shows the service as available through its own API: stopping the API
  of one worktree changes the status only there.
- AC4: `pnpm test` and the browser tests pass in two worktrees when started at the same time. The
  browser tests may run with `--workers=1`, if the local environment page says so for two runs at once.
- AC5: A row written to PostgreSQL or a file written to storage in one worktree is not visible in
  another or in the main checkout, and `pnpm db:down` in one does not stop the containers of the others.
- AC6: In every worktree, all services are reachable from this computer only.
- AC7: Besides `pnpm install`, which every checkout needs, the set-up is at most one documented command per
  worktree. Git ignores the settings it makes.
- AC8: One documented command deletes the containers and data of one worktree, also after its folder is gone and
  after `pnpm db:down`.
  - The command contains the full name of that worktree's project, so the folder it runs in does not matter.
  - The containers and data of the main checkout and of every other worktree stay. A name that does not
    exist deletes nothing.
  - The page says how to find the name when the folder is gone, and warns that `down --volumes` without a
    project name in the main checkout deletes the main checkout's data.
  - Exception: a container left by an interrupted browser test run may need one more documented command first.
- AC9: In a git worktree without the set-up, whatever its folder is called, `pnpm dev`, `pnpm test`, `pnpm test:e2e`,
  `pnpm db:up`, `pnpm storage:up` and `pnpm db:down`, run from its root, stop with an error that names the set-up
  command. They do not create, change, start or stop any container before that. The main checkout and CI need no set-up.

## Technical design
One git-ignored file, `.env` in the root of the worktree, holds four settings. `pnpm worktree:setup` writes it. Without the file everything works as today.

```
DSELLER_WORKTREE=1
COMPOSE_PROJECT_NAME=dseller-1-s-012
PORT=13000
API_URL=http://127.0.0.1:18080
```

**Ports:** the number of the worktree, 1 to 4, is put in front of today's port. This needs no arithmetic, which Compose does not have, and the address shows the worktree.

| | Main checkout | Worktree 1 | Worktree 2 |
|---|---|---|---|
| Web | 3000 | 13000 | 23000 |
| API | 8080 | 18080 | 28080 |
| PostgreSQL | 5433 | 15433 | 25433 |
| Storage, console | 9000, 9001 | 19000, 19001 | 29000, 29001 |
| Browser tests | 3100-3103 | 13100-13103 | 23100-23103 |

Not 5 or more: Windows gives out ports from 49152 itself. On Linux, 3 and 4 are in such a range, too, so a port can rarely be taken by chance.

**Why this way**

| Option | Result |
|---|---|
| `.env` written by a small script | **Chosen.** One step, the same in every shell, and Compose reads the file by itself, also from `apps/api` |
| `.env` written by hand | `>` in Windows PowerShell 5 writes UTF-16, and two people can choose the same number |
| Values calculated from the folder name | Two folders can get the same ports, and plain `docker compose` would not know them |
| `name:` in `compose.yaml` | A worktree without set-up would use the containers and data of the main checkout without a word |

**Project name:** today Compose uses only the folder name, so `a/dseller` and `b/dseller` share containers and data. The script writes
`dseller-<number>-<folder>`, with the folder in lower case and only `a-z`, `0-9`, `_` and `-`. The number keeps equal folder names apart. The folder name prevents a new worktree from
silently getting the old data of a deleted one with the same number. The main checkout gets no name, so its containers, volumes and data stay.

### Files

| File | Change |
|---|---|
| `scripts/worktree-setup.mjs`, `package.json` | New script `worktree:setup`. Only Node and git, so it also works before `pnpm install` |
| `compose.yaml` | The four published ports become `"127.0.0.1:${DSELLER_WORKTREE:-}8080:8080"` and so on; `S3_PUBLIC_ENDPOINT` the same way. Addresses between containers, such as `DATABASE_URL`, do not change |
| `apps/web/worktree-settings.cjs` | New: loads the root `.env` with `process.loadEnvFile` and ignores only a missing file (`ENOENT`) |
| `apps/web/run-next.mjs`, `apps/web/package.json` | New: imports the settings, then `next/dist/bin/next`. `dev` and `start` use it; `build` does not need it |
| `apps/web/e2e/ports.ts`, `start-api.ts` | `ports.ts` imports the settings, puts the number before the four ports, and exports the container name: `dseller-e2e-api`, or `dseller-e2e-api-1` in worktree 1 |
| `sonar-project.properties` | Add `scripts` to `sonar.sources` and exclude it from coverage: its test runs it as a program |
| `docs/development/local-environment.md` | See T4 |

`src/proxy.ts`, `playwright.config.ts` and the CI workflow do not change. The Go caches stay separate per worktree: sharing needs volumes that exist before the first start. The price is about
1 GB of disk and one slow first start for each worktree.

**The script** reads the list from `git worktree list --porcelain`, takes the lowest number that no `.env` in those folders uses, writes the file, and prints the addresses and the command that deletes the worktree's data. It never
changes an existing `.env`: if that file has a number, it prints the same again and succeeds; otherwise it stops with a clear message. It also stops when 1 to 4 are all used. It may run in the main checkout, too, which then has a
separate project until `.env` is deleted. This replaces the override file for stories with a migration.

**Settings of the shell win** over the file, in Compose as in Node. So CI and Playwright's own `API_URL` work unchanged.

**Two traps, both tried:**
- `node --env-file-if-exists` does not work for `next dev`: Next.js passes the option on in `NODE_OPTIONS`, and Node refuses it there.
- `worktree-settings` must be CommonJS (`.cjs`, `__dirname`, no `require`): Playwright cannot load an `.mjs` file that uses `import.meta`, and ESLint refuses `require`.

**Pattern:** none, plain code is enough.

### What the SA tried
On 2027-01-02, on Windows, with a prototype in a clone outside the repository:
- The folder `Bán hàng s012` got the project `dseller-1-bnhngs012`. API, database, storage and web ran on the ports of number 1, while the owner's database and storage kept running. All listened on `127.0.0.1` or `::1` only.
- The web app reached its own API; after stopping that API it answered 500.
- All 156 browser tests passed on 13100 to 13103, started with `playwright test` directly.
- With a second worktree: a table made in the first was not in the second, and `pnpm db:down` there left the first and the owner's containers running.
- Without `.env`, the settings that Compose calculates (`config --hash`) are the same as before the change, so it does not replace containers for it.
- A taken port: Docker says `Bind for 127.0.0.1:15433 failed: port is already allocated`; `next` stops with the address and port.
- `docker compose -p <project> down --volumes` deletes containers and data from any folder, also after the worktree is gone. A browser test container left by an interrupted run must be removed first.

Not tried: `pnpm dev` as one command with the final files (its two parts ran one after the other), the finished set-up script (the trial one had no repeat or message handling), three worktrees, `pnpm test`, two test runs at the same time, CI, macOS and Linux.

### Tests
- **Automated,** in `apps/web/checks/`, so CI runs them without a change:
  - `worktree-setup.test.ts` runs the script in a temporary git repository with real worktrees: EC1 to EC5, and that git ignores the file.
  - `compose-ports.test.ts` reads `compose.yaml`: every published port has the form `127.0.0.1:${DSELLER_WORKTREE:-}<port>:<port>`, and there is no `container_name` and no top-level `name`. It protects AC2, AC5 and AC6 when a service is added.
- **By QA, by hand:** AC2 to AC5 with real containers. Use `git worktree add` in a clone, not in the owner's repository. The main checkout's ports are in use, so check AC1 there with `docker compose config` and the unchanged container
  names. Memory is short: three worktrees only for a short check, and browser tests with `--workers=1` when two run at once.

### Tasks
- [ ] T1: `compose.yaml` with the number, and `compose-ports.test.ts`
- [ ] T2: web app and browser tests read the settings
- [ ] T3: `worktree:setup` with its test, and the SonarQube setting
- [ ] T4: docs: set-up, table of ports, errors, removal; replace the override file under "Migrations"; `AGENTS.md` command, `docs/log.md`

T4 says in the local environment page:
- Create the worktree beside the repository, run `pnpm install` as in every checkout, then `pnpm worktree:setup`.
- Removal, in this order: stop `pnpm dev`, run the printed `docker compose -p ... down --volumes`, then `git worktree remove`. Never run `down --volumes` without `-p`: in the main checkout it deletes the local data.
- "Port is already allocated": set-up forgotten, another program, or containers of a deleted worktree. `docker compose ls --all` shows the projects.

### Risks
- **Set-up forgotten:** the folder normally has another name than `dseller`, so the start fails on a taken port while the main checkout runs. A folder that is also called `dseller` uses the main checkout's containers. The page says: always run the set-up.
- **Memory:** each worktree runs its own database, storage, backend and Next.js. Three at once may be too much for 16 GB.
- **Cookies** belong to `localhost`, not to a port: changing the language in one worktree changes it in the others in the same browser. Harmless today; E16 (login) has a note in the epic plan.

## Edge cases
- EC1: The set-up runs twice: same number, file unchanged, success.
- EC2: `.env` exists without a number: the script changes nothing and stops with a clear message.
- EC3: Numbers 1 and 3 are used: the next worktree gets 2. With 1 to 4 used, the script stops and says so. A worktree whose folder was deleted by hand does not count.
- EC4: Two worktrees with the same folder name in different places get different projects.
- EC5: A folder name with spaces, capitals and Vietnamese letters, or with no usable letter at all, gives a valid project name.
- EC6: A port is taken, or a separate clone uses the same number: the start fails and names the port; the other worktree keeps running.
- EC7: `.env` is missing: a worktree with another folder name does not touch the main checkout's containers or data.
- EC8: An interrupted browser test run in one worktree: the next run there removes its container, and never the one of another worktree.
- EC9: Containers of a deleted worktree can be removed without its folder, and a new worktree does not get their data under another folder name.
- EC10: `API_URL`, `PORT` or `COMPOSE_PROJECT_NAME` set in the shell wins over `.env`.

## Implementation notes
(Dev)

## SA review
(SA)
- Commit reviewed:
- Required changes and result:
- Optional remarks left open:
- For the owner to look at:

## Test results
(QA)

| ID | Result | Evidence |
|---|---|---|

## Bugs
(QA)

| ID | Severity | Steps, expected, actual | State |
|---|---|---|---|

## Discussion

- Round 1, SA to PO: asked AC6 to say reachable from this computer only.
- Round 2, PO to SA: accepted; the browser test port is in scope.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
- Round 3, SA to PO: design written. Scope holds. Proposed: a more exact AC1, AC2 and AC7, and a new AC8 for removing a worktree's data.
- Round 4, PO to SA: AC1, AC2, AC7 and AC8 accepted, AC8 with protection for other data. Accepted limits: four numbered worktrees, the shared
  language choice, about 1 GB of disk each. Not accepted: a note as the only protection when the set-up is forgotten, because a folder called
  `dseller` would change the main checkout's containers and database without a word. Under any folder name, `pnpm test:e2e` would also remove
  the container `dseller-e2e-api` of a test run in the main checkout. New AC9; the SA adds it to the design. Plain `docker compose`
  commands cannot be checked this way, so a warning on the page is enough for them.
