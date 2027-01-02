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
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T11:30:24Z" }
---

# S-011: two worktrees run side by side

## Progress
- [x] PO: goal, scope and criteria written
- [x] SA: design and edge cases written
- [x] PO and SA agreed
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
One git-ignored file, `.env` in the root of the worktree, holds four settings. `pnpm worktree:setup` writes it. In the main checkout and in a clone, everything works as today without the file.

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

**Why 1 to 4:** systems give outgoing connections a port from a range of their own. On Windows it starts at 49152, and Hyper-V normally reserves its ports there, too. Our highest port is 49001, and 5 would be inside.
On Linux the range is 32768 to 60999, so the ports of 3 and 4 are inside. Only a connection from `127.0.0.1` itself can block one of our ports, not one to the internet. That is rare, and the start then fails with the
port in the message: start again. The lowest free number comes first, so three agents with the main checkout use only 1 and 2.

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
| `scripts/worktree-settings.cjs` | New: loads the root `.env` with `process.loadEnvFile`, ignoring only a missing file (`ENOENT`), and then makes the check below |
| `package.json`, `apps/api/package.json` | Every script that calls `docker compose`, and the root script `test`, starts with `node <path>/scripts/worktree-settings.cjs && ` |
| `compose.yaml` | The four published ports become `"127.0.0.1:${DSELLER_WORKTREE:-}8080:8080"` and so on; `S3_PUBLIC_ENDPOINT` the same way. Addresses between containers, such as `DATABASE_URL`, do not change |
| `apps/web/run-next.mjs`, `apps/web/package.json` | New: imports the settings, then `next/dist/bin/next`. `dev` and `start` use it; `build` does not need it |
| `apps/web/e2e/ports.ts`, `start-api.ts` | `ports.ts` imports the settings, puts the number before the four ports, and exports the container name: `dseller-e2e-api`, or `dseller-e2e-api-1` in worktree 1 |
| `sonar-project.properties` | Add `scripts` to `sonar.sources` and exclude it from coverage: its test runs it as a program |
| `docs/development/local-environment.md` | See T5 |

`src/proxy.ts`, `playwright.config.ts` and the CI workflow do not change. The Go caches stay separate per worktree: sharing needs volumes that exist before the first start. The price is about
1 GB of disk and one slow first start for each worktree.

**The script** reads the list from `git worktree list --porcelain`, takes the lowest number that no `.env` in those folders uses, writes the file, and prints the addresses and the command that deletes the worktree's data. It never
changes an existing `.env`: if that file has a number that no other worktree has, it prints the same again and succeeds. If another worktree has the number, it stops, names that folder, and says to delete `.env` in the
copied one and run the set-up again there. A file without a number also stops it, with a clear message. It also stops when 1 to 4 are all used. It may run in the main checkout, too, which then has a
separate project until `.env` is deleted. This replaces the override file for stories with a migration.

**The check (AC9):** in a git worktree, `.git` in the root is a file; in the main checkout and in a clone, as in CI, it is a folder. If it is a file and `DSELLER_WORKTREE` or `COMPOSE_PROJECT_NAME` is missing after loading `.env`,
`worktree-settings.cjs` prints one line that names `pnpm worktree:setup` and ends with exit code 1. It finds the root from its own place, so it works from `apps/api`, too.
- `pnpm dev`, `pnpm test:e2e` and `next start` get the check from the scripts of `apps/api`, `run-next.mjs` and `ports.ts`. `ports.ts` is loaded before `start-api.ts` can remove a container.
- The root script `test` needs its own check: otherwise the web tests run first and hide the message. `pnpm contract:generate` gets it, too, because it also uses Compose.
- `worktree:setup` must not load this file.

**Settings of the shell win** over the file, in Compose as in Node. So CI and Playwright's own `API_URL` work unchanged.

**Two traps, both tried:**
- `node --env-file-if-exists` does not work for `next dev`: Next.js passes the option on in `NODE_OPTIONS`, and Node refuses it there.
- `worktree-settings` must be CommonJS (`.cjs`, with `__dirname`): Playwright cannot load an `.mjs` file that uses `import.meta`. It is in `scripts/`, because ESLint refuses `require` in `apps/web`.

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
- The check, in a worktree in a folder called `dseller`, with Docker made unreachable: `pnpm dev`, `test`, `test:e2e`, `db:up`, `storage:up`, `db:down`, `contract:generate`, `--filter web start` and `--filter api test` all ended with exit
  code 1 and the message, and none called Docker. In a clone without `.env`, `pnpm db:up` passed the check. After the set-up, Playwright listed its 156 tests.
- Deleting data when no container is left works, from another checkout or from any folder. An unknown name deletes nothing. `docker compose ls --all` does not show such a project; `docker volume ls` does.
- **An empty name is dangerous:** `docker compose -p "" down --volumes` uses the project of the current folder and would delete its data. With `-p "dseller-"` nothing is deleted. `-p` without a value is an error.
  Outside every checkout, a missing or empty name gives "no configuration file provided".
- On Windows, all ports of 1 to 4 were free. In a Linux container, a connection from `127.0.0.1` blocked its port for a server there, and a connection from another address did not.

Not tried: `pnpm dev` as one command with the final files (its two parts ran one after the other), the finished set-up script (the trial one had no repeat or message handling), three worktrees, `pnpm test`, two test runs at the same time, CI, macOS and Linux.

### Tests
- **Automated,** in `apps/web/checks/`, so CI runs them without a change:
  - `worktree-setup.test.ts` runs the script in a temporary git repository with real worktrees: EC1 to EC5, EC11, and that git ignores the file.
  - `worktree-settings.test.ts` runs the check in such a repository: it stops in a worktree without `.env` or with only one of the two settings, and passes after the set-up, in the main checkout and in a clone. It also reads the
    `package.json` files: every script with `docker compose`, and the root script `test`, starts with the check.
  - `compose-ports.test.ts` reads `compose.yaml`: every published port has the form `127.0.0.1:${DSELLER_WORKTREE:-}<port>:<port>`, and there is no `container_name` and no top-level `name`. It protects AC2, AC5 and AC6 when a service is added.
- **By QA, by hand:** AC2 to AC5 and AC8 with real containers. For AC9 in a folder called `dseller`, set `DOCKER_HOST=tcp://127.0.0.1:1` first: if the check fails, the owner's containers are still safe. Use `git worktree add` in a clone, not in the owner's repository. The main checkout's ports are in use, so check AC1 there with `docker compose config` and the unchanged container
  names. Memory is short: three worktrees only for a short check, and browser tests with `--workers=1` when two run at once.

### Tasks
- [ ] T1: `compose.yaml` with the number, and `compose-ports.test.ts`
- [ ] T2: `worktree-settings.cjs` loads the settings; web app and browser tests use it
- [ ] T3: `worktree:setup` with its test, and the SonarQube setting
- [ ] T4: the check for a forgotten set-up (AC9) with its test, after T3, so that the message names a command that exists
- [ ] T5: docs: set-up, table of ports, errors, removal; replace the override file under "Migrations"; `AGENTS.md` command, `docs/log.md`

T5 says in the local environment page:
- Create the worktree beside the repository, run `pnpm install` as in every checkout, then `pnpm worktree:setup`.
- Removal, in this order: stop `pnpm dev`, run the printed command, such as `docker compose -p dseller-1-s-012 down --volumes`, **outside every checkout**, for example in the home folder, then `git worktree remove`. After an
  interrupted browser test run, first `docker rm --force dseller-e2e-api-1`.
- Warning: `down --volumes` without a name, or with an empty one, deletes the data of the checkout in the current folder, in the main checkout the local database and files. Write the full name, not a variable. It always starts with `dseller-`.
- Find a forgotten name: `docker volume ls --filter name=dseller-` lists the volumes. The name is the part before `_postgres-data`. The main checkout's volumes start with `dseller_` and are not listed.
- Delete the data of an old worktree before using its folder name again. Otherwise a new worktree with the same number gets the old data.
- Never copy `.env` from another worktree: both would share containers and data. Only the set-up command notices it.
- Plain `docker compose` commands do not check the set-up, so run the set-up first.
- How many worktrees to run at once, and `--workers=1` for two browser test runs at once, from QA's measurements.
- "Port is already allocated": another program, or containers of a deleted worktree. `docker compose ls --all` shows the projects that still have containers.

### Risks
- **Set-up forgotten:** the scripts stop (AC9). Plain `docker compose` in a worktree without the set-up is not covered; in a folder called `dseller` it uses the main checkout's containers and data. The page warns.
- **Copied `.env`:** commands other than the set-up do not notice it. Some worktree tools copy ignored files by themselves.
- **Memory:** each worktree runs its own database, storage, backend and Next.js. Three at once may be too much for 16 GB.
- **Cookies** belong to `localhost`, not to a port: changing the language in one worktree changes it in the others in the same browser. Harmless today; E16 (login) has a note in the epic plan.

## Edge cases
- EC1: The set-up runs twice: same number, file unchanged, success.
- EC2: `.env` exists without a number: the script changes nothing and stops with a clear message.
- EC3: Numbers 1 and 3 are used: the next worktree gets 2. With 1 to 4 used, the script stops and says so. A worktree whose folder was deleted by hand does not count.
- EC4: Two worktrees with the same folder name in different places get different projects.
- EC5: A folder name with spaces, capitals and Vietnamese letters, or with no usable letter at all, gives a valid project name.
- EC6: A port is taken, or a separate clone uses the same number: the start fails and names the port; the other worktree keeps running.
- EC7: `.env` is missing or incomplete in a worktree, also in a folder called `dseller`: the commands of AC9 stop, name the set-up command, and do not call Docker. The main checkout and a clone work without `.env`.
- EC8: An interrupted browser test run in one worktree: the next run there removes its container, and never the one of another worktree.
- EC9: Containers of a deleted worktree can be removed without its folder, and a new worktree does not get their data under another folder name.
- EC10: `API_URL`, `PORT` or `COMPOSE_PROJECT_NAME` set in the shell wins over `.env`.
- EC11: `.env` was copied from another worktree: the set-up stops, names the other folder and changes nothing.
- EC12: The data of a worktree is deleted after `pnpm db:down`, or with a name that does not exist: only that project's data goes, or nothing.
- EC13: `COMPOSE_PROJECT_NAME`, `DSELLER_WORKTREE`, `PORT` or `API_URL` is set but empty, in the shell or in `.env`, or one of the four is missing in `.env`: the
  commands of AC9 stop in a worktree. None falls back to the main checkout's project, ports or API.
- EC14: The shell sets `COMPOSE_FILE`, `COMPOSE_ENV_FILES` or `COMPOSE_DISABLE_ENV_FILE`, or `apps/api/.env` exists: a prepared worktree called `dseller` never
  uses the main checkout's project.
- EC15: The set-up runs in two worktrees at the same moment, also with the same folder name: they get different numbers, or one stops with an error. Never the same project twice with success.
- EC16: A worktree of a separate clone has the same folder name and number: it does not take over, or later delete, the containers and data of the other one.
- EC17: Two folder names become the same after cleaning, such as `sửa` and `sữa`, or names without a usable letter: the second worktree does not get the data of the deleted first one without a word.
- EC18: The folder path is written with other capitals, or reached through a link: running the set-up again still recognises its own worktree and succeeds as in EC1.
- EC19: A worktree was moved by hand, so git still lists the old path: its commands keep its own project. Its number can be given away again; the start then names the taken port, and no data is shared.
  If the main checkout was moved, so that git no longer works in the worktree, the set-up stops with a clear message and writes nothing.
- EC20: A very long folder name: the project name is cut, so that Docker accepts the volume names (at most 255 characters).
- EC21: `.git` is a file, but the checkout is no worktree (`git clone --separate-git-dir`): it counts as a main checkout and needs no set-up.
- EC22: `pnpm --filter api dev`, `pnpm --filter api test`, `pnpm --filter web dev`, the same scripts run inside `apps/api` or `apps/web`, and `playwright test` directly: the same check applies. The web unit tests alone need no Docker and no set-up.
- EC23: The automated tests run while `GIT_DIR` is set, as in `git rebase --exec`: they change only their temporary repository. They also pass without a git name and email, as in CI.
- EC24: The main checkout already has a `.env` of the owner without our settings: the set-up does not change it, and the commands still use the main checkout's project and Docker ports. `PORT` and `API_URL` in it now count.
- EC25: `pnpm dev` is stopped with Ctrl+C: the API container and the web app of this worktree stop, as before the change, and those of the others run on.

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
- Round 5, SA to PO: AC9 is in the design, as a check in front of every script that uses Docker. A copied `.env` stops the set-up (EC11). Data can be deleted after
  `pnpm db:down`, but an empty project name is dangerous, so the page warns. No criterion changed; agreed.
- Round 6, QA to SA: design checked on paper, EC13 to EC25 added. To settle before the build: empty or missing settings (EC13), Compose settings of the shell (EC14),
  two set-ups at once (EC15), and equal project names from separate clones or similar folder names (EC16, EC17; EC6 and EC9 promise more than the design gives).
