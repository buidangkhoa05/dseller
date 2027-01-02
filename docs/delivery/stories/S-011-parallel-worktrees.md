---
type: Story
title: "S-011: two worktrees run side by side"
description: Agents in separate git worktrees can run and test DSeller at the same time without disturbing each other.
tags: [delivery, e01]
status: draft
x-dseller-state: building
x-dseller-epic: E01
x-dseller-depends-on: [S-005, S-009]
x-dseller-branch: "story/s-011-parallel-worktrees"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T13:00:16Z" }
---

# S-011: two worktrees run side by side

## Progress
- [x] PO: goal, scope and criteria written
- [x] SA: design and edge cases written
- [x] PO and SA agreed
- [x] Dev: analysed, questions answered, approach confirmed by SA
- [x] Dev: implemented, checks pass
- [x] SA: one full code review done, required changes fixed, approved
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
  without a port or container name conflict, while PostgreSQL and storage of the main checkout run, too. No
  worktree uses an address of the main checkout, including its web app (3000), API (8080) and browser tests (3100 to 3103).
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
  - The page says how to find the name when the folder is gone, how to recognise the names of worktrees that are
    still in use, so that nobody deletes their data by mistake, and warns that `down --volumes` without a
    project name in the main checkout deletes the main checkout's data.
  - Exception: a container left by an interrupted browser test run may need one more documented command first.
- AC9: In a git worktree without the set-up, or with settings made for another folder, whatever its folder is called, `pnpm dev`, `pnpm test`, `pnpm test:e2e`,
  `pnpm db:up`, `pnpm storage:up` and `pnpm db:down`, run from its root, stop with an error that names the set-up
  command. They do not create, change, start or stop any container before that. The main checkout and CI need no set-up.

## Technical design
**One rule:** in a git worktree, the project name and the number come only from the worktree itself, never from the shell. All `pnpm` scripts call Docker Compose through one small program, which hands these values over.
The main checkout and clones pass through it unchanged.

`pnpm worktree:setup` writes the git-ignored `.env` in the root of the worktree:

```
DSELLER_WORKTREE=1
COMPOSE_PROJECT_NAME=dseller-s012-3f9a1c20
```

- **The number,** 1 to 4, is put in front of today's ports. The set-up takes the lowest one that no other worktree has.
- **The project name** is `dseller-<folder>-<hash>`: the folder name in lower case with only `a-z` and `0-9`, cut to 30 characters, and 8 characters of the SHA-256 of the full path. Two folders therefore never share
  containers and data, also in separate clones. The path is taken as the disk spells it (`realpathSync.native`), so capitals or links in the typed path do not matter.
- **The worktree is set up** only when `.env` has a number from 1 to 4 and exactly the project name of this folder. A missing, incomplete, copied or moved `.env` is "not set up", and every command stops (AC9).
  The name is in the file only for that check and for plain `docker compose`.

### Ports

| | Main checkout | Worktree 1 | Worktree 2 |
|---|---|---|---|
| Web | 3000 | 13000 | 23000 |
| API | 8080 | 18080 | 28080 |
| PostgreSQL | 5433 | 15433 | 25433 |
| Storage, console | 9000, 9001 | 19000, 19001 | 29000, 29001 |
| Browser tests | 3100-3103 | 13100-13103 | 23100-23103 |

**Why 1 to 4:** on Windows, systems and Hyper-V take ports for themselves from 49152 on; our highest is 49001. On Linux the range is 32768 to 60999, so the ports of 3 and 4 are inside. Only a connection from `127.0.0.1` itself can
block one of ours. That is rare, and the start then fails with the port in the message: start again. Three agents with the main checkout use only 1 and 2.

### Files

| File | Change |
|---|---|
| `scripts/worktree.cjs` | New. The rule above, and `loadSettings()`, see below. Run as a program, it only calls `loadSettings()` |
| `scripts/compose.cjs` | New. Calls `loadSettings()`, then starts `docker compose` with the same arguments and ends with its exit code. It ignores SIGINT, so that Compose can stop the containers first, and passes SIGTERM on |
| `scripts/worktree-setup.cjs` | New, for `pnpm worktree:setup`. Only Node and git, so it also works before `pnpm install` |
| `package.json`, `apps/api/package.json` | `docker compose` becomes `node <path>/scripts/compose.cjs` in every script. The root script `test` starts with `node scripts/worktree.cjs && `, or the web tests run first and hide the message |
| `compose.yaml` | The four published ports become `"127.0.0.1:${DSELLER_WORKTREE:-}8080:8080"` and so on; `S3_PUBLIC_ENDPOINT` the same way. Addresses between containers do not change |
| `apps/web/run-next.mjs`, `apps/web/package.json` | New: calls `loadSettings()`, then imports `next/dist/bin/next`. `dev` and `start` use it; `build` does not need it |
| `apps/web/e2e/ports.ts` | Calls `loadSettings()` first, puts the number before the four ports, and exports the container name `<COMPOSE_PROJECT_NAME or dseller>-e2e-api`. In the main checkout it is the same as today |
| `apps/web/e2e/start-api.ts` | Uses that container name. It may call `docker compose` directly, because `ports.ts` has already set the values in this process |
| `sonar-project.properties` | Add `scripts` to `sonar.tests` and `scripts/**` to `sonar.test.inclusions`, like `apps/web/checks`: these are tools for developers and never part of the product. So they need no coverage, and starting `docker` and `git` by name is not reported (rule S4036 is for product code only) |
| `.claude/skills/go-testing/SKILL.md` | The two commands become `node scripts/compose.cjs run --rm api go test ./...` and `... go vet ./...`, from the repository root |
| `docs/development/local-environment.md` | See T6 |

`src/proxy.ts`, `playwright.config.ts` and the CI workflow do not change.

**`loadSettings()`** changes `process.env` of its own process, which the programs it starts inherit:
- **In a worktree** that is not set up, it prints one line that names `pnpm worktree:setup` and ends with exit code 1. Otherwise it sets `DSELLER_WORKTREE`, `COMPOSE_PROJECT_NAME` and `COMPOSE_FILE` (this worktree's `compose.yaml`),
  whatever the shell says. Compose prefers these values to every `.env` file.
- **In the main checkout and in a clone** it does not read `.env` and changes nothing. If the shell sets `DSELLER_WORKTREE`, it stops unless the number is
  1 to 4 and `COMPOSE_PROJECT_NAME` is set and not empty. Otherwise the main checkout's containers would get other ports, or the project would use the main checkout's ports.
- With a number, it sets `PORT` and `API_URL` where they are missing or empty. A value from the shell wins, which Playwright needs.

A checkout is a worktree when `.git` in the root is a file whose text contains `/worktrees/`. The root is found from the place of the script, so this works from every folder.
One limit is accepted: a `--separate-git-dir` clone whose git folder lies below a folder called `worktrees` is asked for the set-up. Looking inside the git folder instead would take a worktree for a main checkout after the real one was moved,
which is the dangerous direction.

**`worktree:setup`** reads the folders from `git worktree list --porcelain` and their numbers from their `.env`. If this worktree is already set up, it changes nothing and prints the same again. It stops with a clear message in the main checkout,
when `.env` exists but was not made for this folder (delete it and run again), and when all four numbers are used. It prints the addresses and the command that deletes this worktree's data.

**A project of its own in the main checkout** stays possible as today, with `COMPOSE_PROJECT_NAME` and, if wanted, `COMPOSE_FILE` in the shell. The override file is no longer needed:
`export COMPOSE_PROJECT_NAME=dseller-story DSELLER_WORKTREE=4` is enough and moves all ports, also those of the browser tests. Use a number that no worktree has.

**Not chosen:** checking the variables and files one by one, because Compose has many ways to get another project; values trusted from `.env`; numbers from the folder name, which can be equal; `name:` in `compose.yaml`, which would lead a worktree
to the main checkout's data; shared Go caches, which need volumes that exist before the first start. The price is about 1 GB of disk and one slow first start for each worktree.

**Two set-ups in the same moment** can choose the same number. Their data stays separate, because the paths differ. The second start fails on a port; the page says to delete `.env` in one of them and run the set-up again. No lock for this.

**Three traps, all tried:**
- `node --env-file-if-exists` does not work for `next dev`: Next.js passes the option on in `NODE_OPTIONS`, and Node refuses it there.
- The shared file must be CommonJS: Playwright cannot load an `.mjs` file that uses `import.meta`. It is in `scripts/`, because ESLint refuses `require` in `apps/web`.
- A function called `use...` breaks the React rule of ESLint in `ports.ts`, so the name is `loadSettings`.

**Pattern:** none, plain code is enough.

### What the SA tried
On 2027-01-02, on Windows, with prototypes in clones outside the repository.

With the current design:
- Two worktrees both called `dseller` and one called `Bán hàng` got the numbers 1 to 3 and three different project names.
- In a worktree called `dseller`, Compose calculated its own project, port and source folder with each of these: `COMPOSE_PROJECT_NAME` empty or `dseller`, `DSELLER_WORKTREE` empty, `COMPOSE_DISABLE_ENV_FILE=1`, `COMPOSE_FILE` of the main checkout
  from `apps/api`, a hostile `apps/api/.env`, and the path typed in capitals. `COMPOSE_ENV_FILES` naming a file that is no settings file gave an error.
- Without the set-up, and with a copied `.env`, the commands stopped with exit code 1. The set-up refused the copied file and the main checkout.
- In the clone that stands for the main checkout, Compose got the project and ports of today, and with the two variables above those of the story. The number alone was refused.
- Ctrl+C with `compose.cjs up postgres` stopped the container and ended, the same as with `docker compose` directly.
- Playwright listed its 156 tests in a worktree that is set up, and stopped with the message in one that is not. ESLint passes.

With the first prototype, which differs only in how the settings are found:
- API, database, storage and web ran on the ports of number 1 beside the owner's running database and storage, and listened on `127.0.0.1` or `::1` only. The web app reached its own API, and answered 500 after that API was stopped.
- All 156 browser tests passed on 13100 to 13103.
- A table made in one worktree was not in the second, and `pnpm db:down` there left all other containers running.
- Without a number, the settings that Compose calculates (`config --hash`) are the same as before the change, so it does not replace containers for it.
- A taken port: Docker says `Bind for 127.0.0.1:15433 failed: port is already allocated`; `next` stops with the address and port.
- Deleting data by project name works from any folder, also without the worktree's folder and when no container is left. An unknown name deletes nothing. `docker compose ls --all` does not show a project without containers; `docker volume ls` does.
- **An empty name is dangerous:** `docker compose -p "" down --volumes` uses the project of the current folder. Outside every checkout it only gives "no configuration file provided".
- On Windows, all ports of 1 to 4 were free. In a Linux container, a connection from `127.0.0.1` blocked its port for a server there, and a connection from another address did not.

Not tried: `pnpm dev`, `pnpm test` and a whole browser test run with the current design, three worktrees with containers, two test runs at the same time, SIGTERM, CI, macOS and Linux.

### Tests
- **Automated,** in `apps/web/checks/`, so CI runs them without a change:
  - `worktree.test.ts` copies `scripts/` into a temporary git repository with real worktrees and runs the programs there: EC1 to EC5, EC7, EC11, EC13, EC17, EC19 to EC21 and EC24, and the same folder name twice. For `compose.cjs`, a tiny program that
    prints the values after `loadSettings()` is enough; no Docker. The tests remove every `GIT_*` variable and set their own git name and email (EC23).
  - `compose-calls.test.ts` reads `compose.yaml`: every published port has the form `127.0.0.1:${DSELLER_WORKTREE:-}<port>:<port>`, without `container_name` and top-level `name`. It also reads the three `package.json` files: none calls `docker compose` directly,
    and `test` starts with the check.
  - `ports.ts` needs no test of its own: the numbers and the container name come from `loadSettings()`. QA tries it (EC22).
- **By QA, by hand:** AC2 to AC5 and AC8 with real containers, in a clone with `git worktree add`, not in the owner's repository. For AC9 in a folder called `dseller`, set `DOCKER_HOST=tcp://127.0.0.1:1` first: if the check
  fails, the owner's containers are still safe. AC1 with `docker compose config` and the unchanged names of containers and volumes. Memory is short: three worktrees only for a short check, and browser tests with `--workers=1` when two run at once.

### Tasks
- [x] T1: `compose.yaml` with the number, and its part of `compose-calls.test.ts`
- [x] T2: `worktree.cjs` and `worktree-setup.cjs` with `worktree.test.ts`, and the SonarQube setting
- [x] T3: `compose.cjs`, all `package.json` scripts, and the rest of `compose-calls.test.ts`
- [x] T4: web app and browser tests use `loadSettings()`
- [x] T5: the two commands in the go-testing skill, in a commit of their own
- [x] T6: docs: set-up, table of ports, errors, removal; replace the override file under "Migrations"; `AGENTS.md` command, `docs/log.md`

T6 says in the local environment page:
- Create the worktree beside the repository, run `pnpm install` as in every checkout, then `pnpm worktree:setup`.
- In a worktree, the `pnpm` scripts always use its own project and ignore `COMPOSE_...` variables of the shell. In the main checkout these variables work as before, with the two-variable example above.
- Removal, in this order: stop `pnpm dev`, run the printed command, such as `docker compose -p dseller-s012-3f9a1c20 down --volumes`, **outside every checkout**, for example in the home folder, then `git worktree remove`. After an
  interrupted browser test run, first `docker rm --force dseller-s012-3f9a1c20-e2e-api`.
- Warning: `down --volumes` without a name, or with an empty one, deletes the data of the checkout in the current folder, in the main checkout the local database and files. Write the full name, not a variable.
- Find a forgotten name: `docker volume ls --filter name=dseller-`. The name is the part before the first `_`. Two names can differ only in the last 8 characters, so first compare it with the names still in use:
  `git worktree list` shows the worktrees, and `pnpm worktree:setup` in each one prints its name again. Worktrees of separate clones are not in that list. The main checkout's volumes start with `dseller_` and are not listed, nor are projects that someone named differently.
- Do not export `API_URL` or `PORT`: a value in the shell wins in a worktree, too, and a leftover `API_URL` connects its web app to another checkout's API and data.
- Never copy a worktree's `.env` into the main checkout. Our scripts do not read it there, but Compose does, and then uses the worktree's containers or gives the main checkout's containers other ports.
- Delete the data before moving a worktree. At the new place it needs the set-up again and starts with empty data. A new worktree at the same path gets the old data if nobody deleted it.
- "Port is already allocated": another program, containers of a deleted worktree (`docker compose ls --all` shows them), or the same number twice, after two set-ups at once or in separate clones. For the last, run
  `pnpm db:down`, delete `.env` in one worktree and run the set-up again. For a separate clone, write another number by hand.
- Plain `docker compose` does not check the set-up. Before the set-up it can use the main checkout's containers. Worktrees of branches without this story have no protection at all.
- How many worktrees to run at once, and `--workers=1` for two browser test runs at once, from QA's measurements.

### Risks
- **Plain `docker compose`** in a worktree without the set-up is not covered; in a folder called `dseller` it uses the main checkout's containers and data. The page warns.
- **Memory:** each worktree runs its own database, storage, backend and Next.js. Three at once may be too much for 16 GB.
- **Cookies** belong to `localhost`, not to a port: changing the language in one worktree changes it in the others in the same browser. Harmless today; E16 (login) has a note in the epic plan.

## Edge cases
- EC1: The set-up runs twice: same number, file unchanged, success.
- EC2: `.env` exists in the worktree but was not made by the set-up for this folder: the set-up changes nothing and stops with a clear message.
- EC3: Numbers 1 and 3 are used: the next worktree gets 2. With 1 to 4 used, the script stops and says so. A worktree whose folder was deleted by hand does not count.
- EC4: Two worktrees with the same folder name in different places get different projects, also in separate clones.
- EC5: A folder name with spaces, capitals and Vietnamese letters, or with no usable letter at all, gives a valid project name.
- EC6: A port is taken, or a worktree of a separate clone uses the same number: the start fails and names the port. The other worktree keeps running, and the projects and data stay separate.
- EC7: `.env` is missing or incomplete in a worktree, also in a folder called `dseller`: the commands of AC9 stop, name the set-up command, and do not call Docker. The main checkout and a clone work without `.env`.
- EC8: An interrupted browser test run in one worktree: the next run there removes its container, and never the one of another worktree.
- EC9: Containers of a deleted worktree can be removed without its folder. A new worktree at another path never gets their data; one at the same path does, if nobody deleted it.
- EC10: `API_URL` or `PORT` set in the shell wins. In a worktree, `COMPOSE_PROJECT_NAME` and `DSELLER_WORKTREE` of the shell are ignored by the `pnpm` scripts. In the main checkout they count, but the commands stop when `DSELLER_WORKTREE` is set and is not 1 to 4, or when `COMPOSE_PROJECT_NAME` is then missing or empty.
- EC11: `.env` was copied from another worktree: the set-up and the commands of AC9 stop, and nothing changes.
- EC12: The data of a worktree is deleted after `pnpm db:down`, or with a name that does not exist: only that project's data goes, or nothing.
- EC13: In a worktree, settings are empty or missing, in `.env` or in the shell: the commands use this worktree's own project and ports, or stop.
- EC14: In a worktree, the shell sets `COMPOSE_FILE`, `COMPOSE_ENV_FILES` or `COMPOSE_DISABLE_ENV_FILE`, or `apps/api/.env` names another project: the `pnpm` scripts still use this worktree's own project, ports and source folder, or stop with an error.
- EC15: Two worktrees are set up at the same moment and get the same number: their data stays separate, the second start fails on a port, and the page says how to solve it.
- EC16: A separate clone has a worktree with the same folder name and number: they have different projects. Only the port clash of EC6 remains.
- EC17: Folder names that become equal, such as `sửa` and `sữa`, or that have no usable letter, get different, valid project names.
- EC18: The folder is opened with other capitals or through a link: it is the same worktree, with the same project, and the set-up changes nothing.
- EC19: The worktree was moved: the commands stop until the set-up is run again, and its data starts empty. The old data can be deleted by its old name. If the main checkout was moved, the set-up of a new worktree shows git's own error; worktrees that are set up keep working.
- EC20: A very long folder name: the project name is cut, so that Docker accepts the volume names (at most 255 characters).
- EC21: `.git` is a file, but the checkout is no worktree (`git clone --separate-git-dir`): it counts as a main checkout and needs no set-up, except when its git folder lies below a folder called `worktrees`.
- EC22: `pnpm --filter api dev`, `pnpm --filter api test`, `pnpm --filter web dev`, the same scripts run inside `apps/api` or `apps/web`, and `playwright test` directly: the same check applies. The web unit tests alone need no Docker and no set-up.
- EC23: The automated tests run while `GIT_DIR` is set, as in `git rebase --exec`: they change only their temporary repository. They also pass without a git name and email, as in CI.
- EC24: The main checkout has a `.env` of the owner: the set-up refuses to run there, our scripts do not read the file, and everything works as before this story. A worktree's `.env` copied there is not noticed, because Compose reads it; the page warns.
- EC25: `pnpm dev` is stopped with Ctrl+C: the API container and the web app of this worktree stop, as before the change, and those of the others run on.

## Implementation notes
Built as designed, one commit per task. How to use it: [Git worktrees](../../development/local-environment.md#git-worktrees).

- **Main checkout:** before and after the change, `docker compose config --hash '*'` and the volume names are the same.
- **Test helpers:** `checks/temporary-worktrees.ts` makes the temporary repository. The copied scripts run as programs.
- **Set-up after the main checkout was moved (EC19):** below git's own error, Node also prints where the script stopped.
- **Interrupted browser tests (AC8):** with the container left, `down --volumes` deletes the database and files, and keeps the two Go caches with "Resource is still in use".
  The page explains it at this message. After `docker rm --force`, the same command deletes the rest.

Checked by hand on Windows, in a worktree `dseller-s1` of a clone:
- Without the set-up and with Docker unreachable, the six commands of AC9 stopped with the message.
- `pnpm storage:up`, `pnpm dev`, `pnpm test` and `pnpm test:e2e` (156 tests) worked on the ports of number 1 beside the owner's database and storage. All ports listened on `127.0.0.1` or `::1`.
  After the API was stopped, the web app answered 500. The containers used about 320 MB, without Next.js.
- Ctrl+C in `pnpm dev`: the API ended after 2 seconds with exit code 0 and the web app stopped, the same as with the commands from before this story.
- `compose.cjs` passed on the exit code 7 of a container. Without `docker` it says so and ends with 1.
- On Linux (Alpine, a fake `docker`): SIGTERM, Ctrl+C, arguments with spaces and exit codes were passed on.

Not tested: two or three worktrees at once, macOS, CI, and `pnpm dev` in the main checkout on today's ports.

For QA: in a plain clone without `COMPOSE_PROJECT_NAME`, the browser tests use the container `dseller-e2e-api`, as before, so do not run them there while the owner runs his.

**After QA's first result:**
- **B1:** the test no longer expects git's own words, only an error of git and no `.env`. The settings are read from what the program itself prints. With a warning of Node, 16 tests failed before and none now;
  "changes nothing when it runs again" had the same weakness. Reproduced and fixed on Linux with git 2.56.1 and Node 22. There, the web tests with coverage, the build and the web app's start work, too; the browser tests did not run there.
- **B2:** the path length is only one cause. `git worktree remove` cannot delete the folder links (junctions) that pnpm makes, so it also failed in a folder with a path of 38 characters. One link alone gives
  "Directory not empty", and one long path alone gives "Filename too long". `core.longpaths` does not help. `rm -rf` in Git Bash deletes the rest and does not follow a link out of the folder. The page says this instead of a maximum length.
- **Memory:** the page has QA's numbers. The one for two browser test runs at once is marked as calculated.

## SA review
**Approved** on 2027-01-02, without required changes.

- **Commit reviewed:** `6728647` (T1 to T6), compared with `story/s-010-image-upload-limits`.
- **Required changes and result:** none.
- **Owner's data:** the complete `docker compose config` of the main checkout is the same with the old and the new `compose.yaml`, and so are the hashes of its four services. After the trials below, the owner's containers, volumes, git worktrees
  and branches were the same as before.
- **Tried in a clone,** in a worktree called `dseller`, on Windows:
  - Without the set-up, with the owner's project name in the shell and Docker unreachable: the six commands of AC9, `contract:generate`, `playwright test` directly and `pnpm test` in `apps/api` stopped with the message and did not call Docker.
  - With the set-up, and a shell that named the main project, its `compose.yaml`, an empty number and no `.env` reading: Compose used the worktree's project, ports and source folder.
  - `pnpm test:e2e` with the main project's name in the shell: 156 passed, in the container `<project>-e2e-api`. `pnpm db:down` and the documented deletion left only the other projects.
  - The automated tests with `GIT_DIR` pointing at the clone: 42 passed, and the clone was unchanged. They work only in temporary folders, and never start a container.
- **Dev's differences, all accepted:** the late test in the docs commit, the test helper, `docker rm` only after "Resource is still in use", and Node's output after git's error, because the case is rare and git's own text comes first.
- **Optional remarks left open:**
  - In a long path, `git worktree remove` failed on Windows with "Filename too long". Git had already forgotten the worktree, and the rest of the folder stayed. The longest path below the root has about 210 characters, so `D:\Workspace\s012` is short enough.
    One line on the page helps: keep the path short, or delete the rest of the folder by hand.
  - In the main checkout, `DSELLER_WORKTREE=1` together with `COMPOSE_PROJECT_NAME=dseller` moves the owner's containers to other ports; the data stays. Both values must be set on purpose, so no check for it.
- **Still to add after QA's measurements:** how many worktrees to run at once, and whether two browser test runs need `--workers=1` (AC4).
- **Not checked by the SA:** `pnpm dev`, `pnpm test` with containers, several worktrees at once, macOS, CI, SonarQube's result.
- **For the owner to look at:** the steps and warnings under "Git worktrees" in the [local environment page](../../development/local-environment.md#git-worktrees), the changed line in `.claude/skills/go-testing/SKILL.md`, and that SonarQube treats `scripts` like
  test code, so rules for product code skip it.

## Test results
(QA)

Tested on 2027-01-02 at `f554dc2`, on Windows with 16 GB, in git worktrees of a clone outside the repository. **Verdict: fail.** B1 is open, and AC2 and AC4 could not be measured completely, because memory was short.
In the worktree: `pnpm lint` and `pnpm build` passed, `pnpm test` passed (1,033 web tests and all backend packages), `pnpm test:e2e --workers=1` passed (156) in two worktrees, one after the other.

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | In a clone without set-up, `docker compose config` and `config --hash` are identical with the old and the new `compose.yaml`; same volume names. The web app of a plain clone answered on 3000. `pnpm dev` in the main checkout itself was not run |
| AC2 | not tested completely | Two worktrees ran `pnpm dev` and `storage:up` together beside the main checkout's database and storage. With a third, all its containers and its web app started on ports of its own, without conflict, but the web app of the first was stopped. Free memory was then 1.46 GB, so three times `pnpm dev` was not tried. No worktree listened on 3000, 8080 or 3100 to 3103 |
| AC3 | pass | In Chromium, stopping one API changed the status only in its own worktree, in both directions |
| AC4 | not tested | Nothing passed at the same time. `pnpm test` passed in worktree 1 alone, twice. In worktree 2 alone, the web tests passed, then the run was stopped at 1.35 GB free; both together were stopped at 0.73 GB. The browser tests passed in each worktree alone, and were not started together |
| AC5 | pass | A row and a stored file of worktree 1 were missing in worktree 2. The main checkout uses other volumes; its data was not opened. `pnpm db:down` in 1 left 2 and the main checkout running, and the row was there after a restart |
| AC6 | pass | `netstat` with `pnpm dev` and storage in two worktrees: only `127.0.0.1` and `::1`. The addresses of the browser tests were only read in the code |
| AC7 | pass | `pnpm install`, then `pnpm worktree:setup`; `git status` stayed empty |
| AC8 | pass | Worktree 3 deleted after `db:down` and after its removal, from the folder of another worktree: its four volumes went, all others stayed. An unknown name deleted nothing. Two worktrees with the folder name `w` were told apart as the page says |
| AC9 | pass | Docker unreachable: all six commands stopped with the message and did not call Docker, in a folder `dseller`, in `w` with the main checkout's project in the shell, and with a copied `.env`. A clone without set-up passed the check |
| EC1, EC2, EC11, EC24 | pass | The set-up again: same output, file unchanged. A copied `.env` and the main checkout's own `.env` were refused and unchanged |
| EC3 | pass | The fifth worktree was refused. Gaps and deleted folders: `worktree.test.ts` |
| EC4, EC5, EC17, EC20 | pass | `worktree.test.ts`; two folders `w` and two folders `a` got different projects |
| EC6 | pass | Same number: `Bind for 127.0.0.1:15433 failed: port is already allocated`, exit code 1; the other worktree ran on |
| EC7, EC22 | pass | As AC9, also with `--filter`, from `apps/api` and `apps/web`, and with `playwright test`. Web unit tests alone ran without set-up |
| EC8 | pass | After an interrupted run in 1, browser tests in 2 passed and left its container alone; the next run in 1 removed it |
| EC9, EC12 | pass | As AC8 |
| EC10 | pass | In the main checkout, a number without a project name, or with an empty one, stopped. `PORT` and `API_URL`: `worktree.test.ts` |
| EC13, EC14 | pass | `compose.cjs config` from `apps/api` gave the same project, ports and source folder with nine hostile or empty settings. A missing `COMPOSE_ENV_FILES` file and another `COMPOSE_PATH_SEPARATOR` stopped it |
| EC15 | pass | Two set-ups at once got different numbers and projects. The case of equal numbers was tried as EC6 |
| EC16 | pass | Number 1 in a second clone with the folder name `w`: another project |
| EC18 | pass | Path in capitals: same worktree, file unchanged. Link: `worktree.test.ts` |
| EC19 | pass | Moved worktree: the commands and the set-up stopped; after deleting `.env` it got a new project. Moved main checkout: git's own error, see B1 |
| EC21 | pass | `--separate-git-dir` clone passed the check without set-up |
| EC23 | not tested by QA | The permission system of the test session blocked the run with `GIT_DIR`. Dev and the SA report it as passed. Without a git identity, CI ran these tests; only B1 failed |
| EC25 | pass | Ctrl+C: API ended with exit code 0, web app stopped; worktree 2 ran on |

**Memory, for the page.** About 4.3 GB were free at the start, later 3.3 GB:

| What runs in one worktree | Needs about |
|---|---|
| `pnpm dev` with storage | 1.1 GB, 1.4 GB during the start |
| `pnpm test` | 1.25 GB, 2 GB the first time |
| `pnpm test:e2e --workers=1` | 1 GB |

On this computer: two worktrees with `pnpm dev`, and one test run at a time. Keep 1.5 GB free. Two browser test runs at once then need about 3.5 GB free and `--workers=1`; this is calculated, not tried. More workers were not measured.

## Bugs
(QA)

| ID | Severity | Steps, expected, actual | State |
|---|---|---|---|
| B1 | major | CI run 53296683949: `worktree.test.ts`, "shows git's error when the main checkout was moved", expects "not a git repository". Git on the runner says "gitfile does not point to a valid repository". The behaviour is right, but CI fails, and the browser tests and SonarQube did not run. No other test expects words of git, Node or Docker. Related: `loadSettings` in `temporary-worktrees.ts` reads stdout and stderr together as JSON, so any warning of Node would break it | open |
| B2 | minor | In a folder with a long path, run `git worktree remove` as the page says. Expected: folder removed. Actual: "Directory not empty", exit code 255; git forgets the worktree and `node_modules` stays. The longest path inside a worktree has about 210 characters and Windows allows 259, so the path of the worktree itself should stay under about 45. The page does not say so | open |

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
- Round 7, SA to QA: G1 to G4 settled with one rule: in a worktree, the project name comes from its full path, and the scripts give it to Compose themselves, whatever the shell says.
  The main checkout is unchanged. EC2, EC4, EC6, EC7, EC9 to EC11, EC13 to EC19 and EC24 are more exact. To the PO: the evidence for AC2, and that a name in the shell counts only in the main checkout.
- Round 8, PO to SA and QA: agreed. AC2 now says what can be shown here: three numbered worktrees beside the main checkout's database and storage, and no shared address. `pnpm dev` in the
  main checkout itself stays untested and is named at acceptance. Accepted: a project name in the shell counts only in the main checkout, the new message for a copied `.env`, and old data only at the same
  full path. AC9 also covers settings made for another folder. AC8 asks the page how to recognise names still in use, because two names can differ only in the hash. The page also warns that an exported `API_URL` wins in a worktree.
- Round 9, QA to SA and PO: agreed, also with EC13, EC14, EC15 and EC19 as written. By reading, no `pnpm` script in a worktree reaches the main checkout's database through Compose.
  One indirect way is left and accepted: an exported `API_URL` that names the main checkout's API. The warning about it, and how to recognise names in use (AC8), still have to be added to T5.
- Build round 1, Dev to SA: the design can be built as written; three small questions (numbers set in the shell, one line in the go-testing skill, a possible SonarQube report).
- Build round 1, SA to Dev: approach confirmed. A number in the shell must be 1 to 4. The go-testing skill gets its own commit. `scripts` belongs to `sonar.tests`, like `checks`, so no exception is needed.
  The EC21 limit is accepted. T6 (docs, until now T5) has the lines from the PO and QA.
- Build round 2, Dev to SA: T1 to T6 built in six commits.
- Review, SA to Dev and QA: approved without required changes. Two lines for the page wait for QA's measurements; a line about long paths can go with them.
- QA to SA, Dev and PO: tested, verdict fail. B1 (CI) and B2 (page) are open. For the PO: AC2 with three times `pnpm dev` and AC4 with two runs at once do not fit in the memory of this computer today.
