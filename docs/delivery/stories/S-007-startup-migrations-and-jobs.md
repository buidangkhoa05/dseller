---
type: Story
title: "S-007: migrations at startup and background jobs"
description: The server prepares its own database when it starts and can run work in the background.
tags: [delivery, e01]
status: draft
x-dseller-state: done
x-dseller-epic: E01
x-dseller-depends-on: []
x-dseller-branch: "story/s-007-startup-migrations-and-jobs"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T00:52:00Z" }
---

# S-007: migrations at startup and background jobs

## Progress
- [x] PO: goal, scope and criteria written
- [x] SA: design and edge cases written
- [x] PO and SA agreed
- [x] Dev: analysed, questions answered, approach confirmed by SA
- [x] Dev: implemented, checks pass
- [x] SA: one full code review done, required changes fixed, approved
- [x] QA: all criteria and edge cases pass
- [x] PO: accepted
- [x] Lead: checks rerun, branch pushed, pull request opened
- [x] CI passed

## Goal
Long work, such as reading a large import file, can run without keeping the seller waiting on a
request. It also proves the first real migration: `database.Migrate` exists and is tested, but the
server never calls it and no migration file exists yet.

## Scope
In:
- The server applies pending migrations when it starts
- Schema creation made safe when several servers start at once; today it happens before the migration
  lock is taken
- A job table in PostgreSQL, owned by the platform, as its first migration
- Adding a job, and a runner inside the server that runs it and records the result
- The local development server receives the stop signal, so that it stops in order as AC9 asks
- Backend tests check for data races, in `pnpm test` and in CI
- The server's own tests use throwaway databases, no longer the developer's `dseller`

Out: retry and recovery after a crash (S-008), real job types (E12 and later), scheduled or repeating
jobs, priorities, a screen or endpoint for jobs, progress percentages, undoing migrations. Also out:
surviving a panic in a goroutine that a handler starts itself, or a fatal Go error such as running out of
memory. Go cannot catch these, so they end the server; the code documentation for handlers says so.

## Acceptance criteria
- AC1: Starting the server on an empty database creates the job table. Starting it again changes
  nothing and succeeds.
- AC2: Two servers started at the same moment on an empty database both start, and each migration is
  applied once.
- AC3: When a migration fails, the server does not start listening, and stops with an error that names
  the schema.
- AC4: A job added with a type and data is run by the handler registered for that type, receives the
  same data, and is then recorded as succeeded with its finish time.
- AC5: A job added inside a database transaction that is rolled back never runs.
- AC6: With two runners and 100 waiting jobs, each job's handler is called exactly once.
- AC7: A handler that returns an error or panics gets its job recorded as failed with the error. The
  server keeps running and continues with the next job.
- AC8: A job whose type has no handler is recorded as failed with a clear reason.
- AC9: When the server is asked to stop, it takes no new job, and a running job that finishes within
  the shutdown time (6 seconds after the request) is recorded with its real result.
- AC10: Logs show the type, ID, result and duration of each job, but not its data.

## Technical design
The server connects, migrates, listens, starts the runner, and stops in the opposite order. Jobs are rows that workers claim with one short
`UPDATE`. Own code on pgx, without a job library: see [decision 0012](../../decisions/0012-background-jobs.md).

**What the SA tried** on 2027-01-02 in a copy outside the repository, with its own PostgreSQL 18 container and a prototype:
- Two migrations at once on an empty database: today's code failed in 10 of 10 rounds (`pg_namespace_nspname_index`), the design below in none.
- 100 jobs, two runners with two workers each: each ran once in 5 of 5 rounds. Without the row lock, 60 jobs in a round ran twice, so the test finds it.
- Errors, panics, `panic(nil)`, `runtime.Goexit`, an `Error()` that panics, NUL, invalid UTF-8 and 5,000 Vietnamese letters: all recorded.
- A failed or cancelled migration left nothing behind; the next one started at once. SQL files with Windows line endings worked.
- Lost database connections: the runner logged one error and went on with the next job.
- `docker stop` with `go run`: the server was killed (exit 143) without stopping in order. With a built program: exit 0. This trial set Docker's limit to 10 seconds by hand, which hid B1.
- `-race` works in the container: the whole backend test run took 50 s instead of 41 s with an empty build cache, and about 1 s more after that.

Not tried: `cmd/server` with the runner in it, `pnpm dev`, the browser tests and GitHub Actions.

| File, in `apps/api` unless it says otherwise | Change |
|---|---|
| `internal/platform/database/database.go` | Safe schema creation, shorter lock polling, SQL files in a folder `migrations`, and `Close` with a limit |
| `internal/platform/jobs/migrations/00001_create_job.sql` | New: the table |
| `internal/platform/jobs/` `migrate.go`, `job.go`, `handlers.go`, `runner.go`, `result.go` | New: `Migrate`; `Type` and `Add`; `Handlers` and `Handle`; the workers; running one job and recording its result |
| `cmd/server/main.go`, `serve.go` | Migrate, listen; `serve` starts the runner, serves and stops |
| `cmd/server/main_test.go` | Uses a throwaway database, no longer the developer's |
| `compose.yaml`, `package.json`, `.github/workflows/quality.yml` | Build and then start the server; `-race` in both test commands |

**Pattern:** a worker pool over a table as queue. The rest is plain code. `jobs` imports only `database`, as the module rules ask.

### Migrations (AC1, AC2, AC3)
- **Schema creation** runs in a transaction that first takes `pg_advisory_xact_lock` with a constant of our own, then `CREATE SCHEMA IF NOT EXISTS`.
- **goose v3** then takes a session lock on its own connection with `pg_try_advisory_lock`, tried again every 5 seconds. Set
  `lock.WithLockTimeout(1, 300)`: every second, for at most 5 minutes. PostgreSQL frees the lock when a server dies. Advisory locks count per database, so tests do not block each other.
- Each owner keeps its files in a folder `migrations` next to its code, named `00001_create_job.sql`, and embeds them with
  `//go:embed migrations/*.sql`. `database.Migrate` opens that folder itself. The owner offers `Migrate(ctx, pool)`, so its schema name stays inside.
- `cmd/server` has one function `migrate` that calls these in order, today only `jobs.Migrate`. A new module adds one line.
- Numbers go up by one per schema. goose refuses a late lower number. An older server accepts a newer database.
- A merged migration is never edited: goose does not notice the change. Each file runs in one transaction; do not use `NO TRANSACTION` without asking the SA.
- **Start time:** connecting has 10 seconds and is not repeated, as today. A migration has no limit, because stopping one halfway only repeats the
  work. Log "applying migrations" before. This one takes milliseconds, so the 120 seconds of the browser tests stay enough.
- After any error `run` returns it, with the schema in the text, before it listens. A stop request before the server listens
  may also end with an error.

### Table `jobs.job`
| Column | Type | |
|---|---|---|
| `id` | `bigint`, generated always as identity | primary key |
| `type` | `text` | not null |
| `data` | `json` | not null |
| `state` | `text` | not null, default `waiting`; check: `waiting`, `running`, `succeeded`, `failed` |
| `error` | `text` | |
| `created_at` | `timestamptz` | not null, default `now()` |
| `started_at`, `finished_at` | `timestamptz` | |

- Partial index on `id` where `state = 'waiting'`, so that finished jobs do not slow the search.
- `json`, not `jsonb`: it keeps the text as it was, and `jsonb` refuses `\u0000`. Nobody searches in it.
- **S-008** adds columns in `00002` (attempts, next run, claim) and conditions to the two `UPDATE`s. Do not add them now.
  The columns, the states, `Add` and `Handle` stay as they are. Checked again with S-008 AC10 and AC11: a claim that is no longer renewed after the handler ends is taken over, and a
  job without a handler goes back to `waiting`. A row that S-007 leaves `running` has no claim, but has `started_at`, so S-008 can find it and tell its age.

### Adding and handling (AC4, AC5, AC8)
```go
type Type[D any] string // ties the name to its data: const ReadFile jobs.Type[ReadFileData] = "importer.read_file"

func Add[D any](ctx context.Context, db Queryer, jobType Type[D], data D) (int64, error)
func Handle[D any](handlers Handlers, jobType Type[D], handle func(context.Context, D) error)
```
- `Queryer` has only `QueryRow`, so both `pgx.Tx` and the pool fit. With the caller's transaction, other connections do not see the job before the commit.
- `Add` refuses an empty type and more than 64 KB of JSON. Jobs carry IDs; files belong in object storage. Its errors never contain the data: do not
  wrap the error of `json.Marshal`, which repeats the text of a type's own `MarshalJSON` error.
- `Add` replaces invalid UTF-8 in the finished JSON with U+FFFD, before it checks the size. `json.Marshal` does not do this for `json.RawMessage` or a type's own `MarshalJSON`, and
  PostgreSQL's error would then show bytes of the data.
- Say at `Type`: use a struct with `int64` or `string`. A `map[string]any` loses digits of large numbers.
- `Handlers` is a map that `cmd/server` creates and modules fill. `NewRunner` copies it, so a late change has no effect. An empty type, a nil handler or a
  second handler for a type panics, as in `http.ServeMux`: a programmer's mistake, seen at start. Today the map is empty.
- No handler: the job is recorded as failed with "no handler for job type X".

### Runner (AC4, AC6, AC7, AC10)
- Constants, no settings: 2 workers, look again after 1 second without work, 5 seconds after a database error.
- **Claim:** `UPDATE ... SET state = 'running', started_at = now() WHERE id = (SELECT id ... WHERE state = 'waiting' ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED)
  RETURNING id, type, data`. Keep `id = (...)`, not `IN (...)`, which PostgreSQL may run more than once.
- **A claim has 5 seconds**, including the wait for a connection. After that it is a database error like any other. Without a limit, a worker can wait for minutes on a
  connection to a database that has moved, while the server looks healthy (tried by QA).
- **A claim can be saved while its answer is lost.** The job then stays `running` without having run. Accepted here; S-008 picks it up.
- **The job is marked, not locked while it runs.** A lock would hold a connection and an open transaction for the whole job, and S-008 could not count
  an interrupted run. The price: a killed server leaves the job as `running` until S-008.
- No connection is held while a handler runs. The pool stays at 10.
- Each handler runs in its own goroutine, which always reports back: a deferred function turns a panic into an error, and `Goexit` leaves a prepared one.
  So neither can end a worker.
- **Error text:** made with `fmt.Sprint` in the handler's goroutine, with its own `recover`. `fmt.Sprint` survives most, but not all, `Error()` methods that panic; then the text is
  "error text could not be read". A panic is stored as `panic: <text>`. Decoding the data happens in this goroutine too. Replace invalid UTF-8 and NUL with U+FFFD, and keep the first 2,000 characters.
- **Recording** has its own context of 2 seconds. If it fails, or changes no row, go on; the job stays `running`. No second try: S-008 AC10 covers it.
- **Log:** one line per job with `type`, `id`, `result` (`succeeded`, `failed`, `interrupted`) and `duration`. It always tells
  the handler's real result. If that could not be recorded, one more line at level error has `type`, `id`, "result not recorded" and the database error, if there is one. **Never the error or panic text**, because it can contain
  seller data: it is in the table, found by ID. Errors of the runner's own queries are logged.
- **Panic position:** for a panic, also log function, file and line of at most 32 calls, read with `runtime.Callers` and `runtime.CallersFrames` in the deferred function.
  Not `debug.Stack`: it also prints arguments as hexadecimal words, so a price or an ID from the data can appear.
- **No limit on a job's time.** A handler must respect its context and limit its external calls; write this at `Handle`. Two stuck handlers stop all jobs.

### Start and stop (AC9)
- `run`: open pool, migrate, `net.Listen`, `runner.Start(ctx)`, serve. Listening first means that a server whose port is taken never takes a job.
- `Start` gives workers two contexts: one to take jobs, which ends with `ctx`, and one for the claim's `UPDATE` and for handlers, which does not. Otherwise a stop could cut off a claim that
  PostgreSQL has already saved, and that job would be lost. An `UPDATE` already sent when the stop comes counts as
  running. Waiting for a connection does not: it uses the first context, ends at once, and no `UPDATE` is sent after the stop (AC9).
- `Stop(ctx)` waits for the workers. When `ctx` ends, it cancels the second context; workers then stop waiting for their handler, log `interrupted` and record nothing.
  After a handler returns, check that context first: once it has ended, no result of a handler is recorded, whatever it is. `Stop` returns an error if a job was interrupted.
- **`serve(ctx, listener, server, runner)`** starts the runner, serves and stops. Tests call it with their own handler and runner, because `run` has neither a job type nor a slow endpoint.
- **Every way out of `run` closes the pool with the same limit** of 1 second, with `database.Close(pool)`: a failed first ping in `database.Open`, a failed or stopped migration, a taken port, failed serving and a normal stop. In QA's trial a plain
  `pool.Close` took 15 seconds after a stop during a migration.
- **Exit code:** 1 when an open request or a job was cut off at the limit, or serving failed; otherwise 0. When `Shutdown` returns an error, call `server.Close()`,
  which cancels the requests that are still open, so that they give their connections back. Then stop the runner and the pool as usual.
- Log "listening" with the address of the listener, so that tests can use port 0.

| After the stop request | What happens |
|---|---|
| 0 s | No new job is taken; open requests and running jobs continue, with one shared limit |
| 6 s | Limit: handlers are cancelled; unfinished jobs stay `running` |
| at most 8 s | A result that was just being recorded is saved |
| at most 9 s | The pool is closed, waiting at most 1 second: `pool.Close` waits for ever for a handler that keeps a connection |

- That stays below 10 seconds, Docker's documented limit before it kills a container. The old limit alone was 10. **Never rely on that default:** Docker Desktop on the
  owner's computer gives every container only 1 second (B1). So `compose.yaml` sets `stop_grace_period: 15s` for `api`: the 9 seconds and room for a slow computer. When serving fails, the same steps run, with 6 seconds from the failure for open requests and
  jobs, and the result is always an error.
- **`compose.yaml`:** `go run` does not pass the stop signal on. Use `sh -c "go build -o /tmp/server ./cmd/server && exec /tmp/server"`.
- **Ctrl+C in `pnpm dev`** uses the same limit: pnpm ends at once, and Compose goes on stopping the container. A second Ctrl+C kills it.
- **The browser tests** remove their container with `docker rm --force`, which kills at once whatever the limit is. That is fine: they start no job, and need no orderly stop.

### Tests
- Each test has its own database from `dbtest`, so packages can run in parallel. A second pool or `run` uses `pool.Config().ConnString()`.
- Wait for a state in the table, or a channel from the handler, with a deadline. Never a fixed sleep to hope that something happened.
- AC2: two `database.Migrate` at once on new databases, and two `run` once. AC3: create `jobs.job` by hand first, so the real migration fails, and
  also take the port: the error must be the one of the migration, which proves the order.
- `TestRunStopsCleanlyWhenCancelled` stops after a fixed 500 ms, which can now hit the migration. Stop after "listening" is logged.
- `dbtest` closes its pool without a limit, so a test with a stuck handler releases the handler before it ends.
- AC9: the test gives `Stop` a short context; no constant has to change.

### Existing local databases
- The first start with this story creates the schema `jobs` in `dseller` and touches nothing else. Older branches ignore it.
- `pnpm test` no longer uses `dseller`. `pnpm dev` and `pnpm test:e2e` do, and both then run workers there. Until the PO has accepted the story, everyone runs these two only with
  a separate Compose project: a fix after QA can still change the migration, and goose does not notice a changed file.
- To start over locally: `DROP SCHEMA jobs CASCADE`. Say so in the local environment page.

**Refused:** River (decision 0012); `LISTEN/NOTIFY` (one more connection, and polling is still needed); a lock while the job runs; settings for workers and times; a retry while
connecting at start.

**Risks:** a host that allows less than about 10 seconds for a stop cuts off jobs and requests. The deployment (E17) must set the time explicitly, 15 seconds or more.
during a deployment an old server can take a job of a new type and record it as failed. A panic in a goroutine that a handler starts itself, or a fatal
Go error, ends the server; no code can catch that. goose releases its
lock without a time limit, so a database that stops answering at that moment can hang the start.

### Tasks
- [x] T1: safe schema creation, lock polling and the `migrations` folder in `database`, with the test of two at once
- [x] T2: job table, `Add`, and migrating at start; the order migrate, then listen; the limited pool close; `main_test.go` on throwaway databases
- [x] T3: handlers and runner, with tests
- [x] T4: the runner in `cmd/server`, stopping in order, exit codes, and the command in `compose.yaml`
- [x] T5: `-race` in `pnpm test` and CI
- [x] T6: docs: architecture, local environment, decisions 0009 and 0012, log

## Edge cases
- EC1: two servers start at once on an empty database, and one starts while another migrates: both start, one version row per migration.
- EC2: the server is stopped or loses the database during a migration: nothing of that file remains, and the next start works. A stop during a migration
  ends the program in under 10 seconds, also when the database does not answer.
- EC3: the SQL is wrong, a late lower number appears, or the folder has no SQL: an error that names the schema, and not listening.
  With a failing migration and a taken port, the error is the one of the migration.
- EC4: an older server starts on a database with newer migrations: it starts.
- EC5: the database cannot be reached at start: an error within about 10 seconds, and not listening. Also when it accepts the
  connection but then does not answer; a stop request then ends the program in under 10 seconds.
- EC6: the port is taken: the server stops with an error, and waiting jobs stay `waiting`.
- EC7: data with Vietnamese text, quotes, line breaks and NUL arrives unchanged. Invalid UTF-8 becomes U+FFFD, also from `json.RawMessage` or a
  type's own `MarshalJSON`: a documented limit.
- EC8: more than 65,536 bytes of JSON, data that JSON cannot express, a `MarshalJSON` that returns an error containing the data, or an empty type: `Add` returns an error without
  the data, and adds nothing. Exactly 65,536 bytes is accepted.
- EC9: stored data does not fit the handler's type: failed, and the next job runs.
- EC10: the handler returns an error, panics, calls `panic(nil)` or `runtime.Goexit`, or its `Error()` panics, also with a value whose own
  `Error()` panics, or calls `runtime.Goexit`; or the data's own `UnmarshalJSON` panics: failed, and the next job runs.
- EC11: the error text has NUL, invalid UTF-8 or more than 2,000 Vietnamese letters: recorded, cut between characters.
- EC12: error and panic texts contain the data, or a handler panics in a function that got a text and a number from the data as arguments: the texts are in the table. The log has neither
  the text nor the number, also not as hexadecimal, but shows the function, file and line of the panic.
- EC13: two handlers for one type, an empty type or a nil handler: panic at start that names the problem.
- EC14: the database goes away while the runner waits, with closed connections or without any answer, and comes back, also at another address: it continues without a restart.
- EC15: the database goes away while a handler runs: the job line shows the handler's real result, an error line says
  "result not recorded", the job stays `running`, and the server lives. Accepted here; S-008 AC10 picks it up.
- EC16: a stop while no job runs: ends at once. While one runs and finishes in time: real result, also `failed`. Waiting jobs stay `waiting`.
  Also at once during the wait after a database error. If the `UPDATE` of a claim is under way, the 6 seconds apply. A worker that still
  waits for a connection stops at once and takes no job, also none that was added after the stop.
- EC17: a stop while a handler does not finish, ignores its context or keeps a connection: the program ends in under 10 seconds with exit code 1,
  and the job stays `running`. A handler that respects its context and returns the cancellation error at the limit is logged as `interrupted`, never recorded as `failed`.
- EC18: an open request and a running job at the stop: they share the 6 seconds, not one after the other. If the request is cut off, the exit code is 1, its
  context is cancelled, and the job is still recorded if it finished in time.
- EC19: `docker compose stop api`, and Ctrl+C in `pnpm dev`, without work and with a running job or an open request: the program stops in order, with exit code 0 if everything finished in
  time. An idle stop alone proves nothing, because it also fits into 1 second.
- EC20: a job added in a transaction that stays open: not run before the commit, and it blocks no other job.
- EC21: another transaction holds a row lock on the first waiting job: the next waiting job still runs.
- EC22: a claim is saved but its answer is lost: the job stays `running` without having run, the error is logged, and the runner continues. Accepted here; S-008 picks it up. Checked
  by reading the code.
- EC23: the stop request comes after the migration but before the runner has started: no job is taken.
- EC24: serving fails while a job and a request run: both get 6 seconds as in a normal stop, and the program ends with an error.

## Implementation notes

**What changed**
- T1 to T6 are built as designed. `platform/jobs` is new; `cmd/server/serve.go` starts and stops the runner.
- Test helpers: `dbtest.NewProxy` (a database that falls silent), `dbtest.WaitFor`, and the package `platform/logtest`, which records log lines.
- The first T1 commit had a mistake: `database.Close` called itself and closed nothing. The next commit fixes it and adds a test.

- The first version had nine commits instead of six. Besides the one above, a test that failed at random and the blank lines each
  got their own correction, because existing commits are not rewritten.
- After the SA's review, two unreliable tests were corrected. Before, 7 of 50 runs of these two tests hung with little CPU; afterwards 100 of 100 passed, and
  48 of 48 runs of the whole `jobs` package, 12 at a time with `GOMAXPROCS=1` and `-race`.

**Details the design left open**
- When serving fails, no new job is taken from that moment, also while open requests still use their 6 seconds.
- A claim that is cut off at the limit counts as interrupted, so `Stop` returns an error: PostgreSQL may have saved it.
- Log messages: `job`, `result not recorded`, `taking a job failed`. A panic's calls are in `panic_at` on the line of the job.
- A handler that calls `runtime.Goexit` is stored as "the handler ended its goroutine".

**How to run it:** `pnpm dev`, in a [Compose project of its own](../../development/local-environment.md#migrations) until the story is accepted.

**Broken on purpose, and seen to fail:** the lock on schema creation, the row lock, `SKIP LOCKED`, `recover`, `debug.Stack` in the log, the limit of a claim,
claims that end with the stop signal, a recording that ends at the limit, the limit in `Open`, listening before migrating, 6 seconds each for
requests and jobs, `server.Close`, and taking jobs after serving failed.

**For QA**
- Not covered by a failing test: ignoring a handler's result that arrives just after the limit. The tests pass without that check, because the
  worker normally sees the limit first. Checked by reading.
- A worker that only waits for a connection when the stop comes takes no job. An `UPDATE` that was already sent still counts as running.
- Checked by hand in the separate project: the schema, a second start, a job of an unknown type, and `docker compose stop api` with exit code 0.
- B1: Docker Desktop allowed the server only 1 second to stop; `compose.yaml` now sets 15. The check by hand above did not show it, because no work was running.
- Not tried: GitHub Actions, and EC17, EC18 and EC24 in the real program, which has no job type and no slow endpoint. Tests cover them through `serve`.

## SA review
(SA)
- **Commit reviewed:** `203df13cbe1f680b2d7ee2dcb211c6c3abb2b4e1` in full, then the changes up to `f6af3403ee52ba9ba6711b1e0e393bf8888e8032`,
  with QA's test `449e703` and the fix of B1. **Approved.**
- **Checked by the SA,** on a copy with its own PostgreSQL 18: all backend tests with `-race` pass in 44 s from an empty build cache. All files, also the
  migration, had Windows line endings there. Module rules, the migration file, contexts, goroutines, the stop order and the log were read line by line.
- **Required changes and result:**
  1. `internal/platform/jobs/runner.go`, `runNext` and `claim`: a worker that waits for a connection when the stop comes still takes a job, also one added after the stop
     (3 of 3 times), against AC9. Wait for the connection with the context that ends at the stop; send the `UPDATE` only if it has not ended. Fixed in `ad89183`.
  2. `internal/platform/jobs/runner_test.go`, `TestRunnerContinuesAfterTheDatabaseFellSilent`: fails at random, 7 of 25 under load. A claim already sent can take the job while its answer is
     dropped (EC22). Add the job only after a claim has given up; then 0 of 25 failed. Fixed in `a1670a9`.
  3. `internal/platform/jobs/runner_test.go`, `TestStopRecordsTheRealResult`: one worker is idle, so a claim already sent at the stop can take the job that must stay waiting. The
     test run then hung. Keep both workers busy. Fixed in `a1670a9`.
  4. `internal/platform/jobs/runner_test.go`, `TestJobInAnOpenTransactionWaitsForTheCommit`: found while checking the changes, and missed in the first review. It fails at random, 3 of 300 runs under load,
     because it compares `started_at` with the other job's `finished_at`. PostgreSQL sets `started_at` when the claim arrives, which can be just before the commit whose job it then sees. Check
     before the commit that the handler has not got the job; then 0 of 300 failed. Fixed in `437ade0`, with three similar places that Dev found.
- **Dev's two points:** the late claim is required change 1. The check without a failing test stays as it is: when the result and the limit arrive together, Go chooses at random, so no reliable
  test exists. The line is correct.
- **QA's test `449e703`:** read and approved. It waits for states, not for times.
- **B1, decision:** a gap in the design, not in the program. Confirmed with a plain container (`StopTimeout` 1, killed after 1.5 s). In the real `pnpm dev` with Ctrl+C and an open request the server
  was killed after 1.5 s (exit 137); with `stop_grace_period: 15s` it ended by itself after 5.2 s (exit 0). Fixed in `f6af340`; QA retests it.
- **Optional remarks left open:** `TestCloseClosesTheConnections` counts all connections, so PostgreSQL's autovacuum could very rarely disturb it. Add
  `AND backend_type = 'client backend'` the next time `database_test.go` changes, in S-008 at the latest. (the helpers of `runner_test.go` were moved in `6a669e4`) `TestStopEndsAtOnceWithoutARunningJob` allows 3 seconds, so it would not
  notice a stop that waits for the pause of 1 second. A shorter limit could fail on a slow computer, so it stays.
- **For the owner to look at:** the migration `00001_create_job.sql`, which cannot be edited after the merge; decision 0012 (own code instead of River); and that `pnpm dev` and `pnpm test:e2e` now create the schema
  `jobs` in the local database.

## Test results
(QA)

Tested on commit `437ade0`, plus QA's own test in `449e703`, on Docker Desktop for Windows. "Real program" is the built server in a container. "QA copy" is the same
program with a temporary handler and a slow endpoint, outside the repository. Its stop times were measured with a container limit of 10 seconds.

**Verdict: pass,** after a second round on `f6af340`. The first round failed because of B1. The second round repeated AC9 and EC16 to EC19, `pnpm lint`, `pnpm test`, `pnpm build` and
`pnpm test:e2e`. It used the unchanged `compose.yaml`, without a stop time on the command line, and the server with QA's temporary handler. `docker inspect` showed `StopTimeout` 15.
The other results are from the first round; since then only `compose.yaml`, a Go comment, docs and QA's test changed.

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | `pnpm dev` on an empty database made the table; a second start changed no version row. `TestRunCreatesTheJobTableAndStartsAgain` |
| AC2 | pass | Two real programs at once on 20 empty databases: all 40 started, each migration recorded once |
| AC3 | pass | Real program: exit 1, error `migrate jobs: ...`, the port never opened; with a taken port the same error |
| AC4 | pass | `TestHandlerGetsTheDataUnchanged`; QA copy |
| AC5 | pass | `TestAddBelongsToTheCallersTransaction` |
| AC6 | pass | `TestEachJobRunsOnceWithTwoRunners`; fails without the row lock |
| AC7 | pass | `TestFailedJobsAreRecordedAndTheNextOneRuns`; QA copy with an error, a panic and `Goexit`, then a job that succeeded |
| AC8 | pass | Real program with an unknown type: `failed`, "no handler for job type qa.unknown" |
| AC9 | pass | Retest of B1 with `docker compose stop api`: two 4-second jobs recorded after 3.2 s, exit 0; a job ending just before the limit recorded after 6.1 s, exit 0. Waiting jobs stayed `waiting` |
| AC10 | pass | Log lines of the real program and the QA copy; `TestLogsNeverShowTheData` |
| EC1 | pass | As AC2. New test `TestMigrateWaitsForTheMigrationOfAnotherServer`, because no test noticed when goose's lock was removed |
| EC2 | pass | Real program: killed during a migration, the next start worked; stopped with a paused database: ended in 1.5 s |
| EC3 | pass | `TestMigrateErrorNamesTheSchema`, `TestMigrateWithDifferentVersionsOfTheServer`; the taken port as in AC3 |
| EC4 | pass | Real program on a database with version 2 and one more column: started and ran jobs |
| EC5 | pass | Real program: refused, at once; no route, 10.0 s; connected to a paused database, 10.2 s |
| EC6 | pass | Real program: exit 1, "address already in use", 5 jobs still `waiting` |
| EC7 | pass | `TestHandlerGetsTheDataUnchanged`, `TestAddReplacesInvalidUTF8` |
| EC8 | pass | `TestAddRefusesBadJobs`, `TestAddAcceptsTheLargestData` |
| EC9 | pass | `TestJobsThatCannotReachTheirHandlerFail`; QA copy |
| EC10 | pass | `TestFailedJobsAreRecordedAndTheNextOneRuns` |
| EC11 | pass | The same test and `TestErrorTextIsValidInTheTable` |
| EC12 | pass | QA copy: texts in the table, positions in the log, neither text nor number. `TestLogsNeverShowTheData` fails with `debug.Stack` |
| EC13 | pass | `TestHandlePanicsOnProgrammingMistakes` |
| EC14 | pass | QA copy: database paused for 8 s, and moved to another address; jobs ran again without a restart, 8 s after the move |
| EC15 | pass | QA copy, database paused while a job ran: `succeeded`, then "result not recorded"; job `running`; the next job ran |
| EC16 | pass | Retest: idle 0.8 s, exit 0; a failing job recorded as `failed`; the third job stayed `waiting`. `TestStopEndsThePauseAfterAnError` |
| EC17 | pass | Retest: ignoring or respecting the context 6.8 s, keeping a connection 7.7 s; exit 1, `interrupted`, job `running`. Worst case with a paused database, first round: 9.3 s |
| EC18 | pass | Retest: request and jobs finished after 4.6 s, exit 0; request cut off after 6.8 s, exit 1, job `succeeded`. `TestJobsAreRecordedWhenTheRequestIsCutOff` |
| EC19 | pass | Retest: `docker compose stop api` as in AC9 and EC16 to EC18. Ctrl+C in `pnpm dev`: with running jobs 3.2 s, exit 0, both recorded; with a stuck job 6.6 s, exit 1 |
| EC20 | pass | `TestJobInAnOpenTransactionWaitsForTheCommit` |
| EC21 | pass | `TestLockedJobDoesNotBlockTheNextOne`; fails without `SKIP LOCKED` |
| EC22 | pass | Read in `runner.go`: the error is logged and the worker goes on |
| EC23 | pass | `TestNoJobIsTakenAfterTheStopRequest` |
| EC24 | pass | QA copy, listener closed: request and jobs finished, no new job taken, exit 1 |

- **Checks:** `pnpm lint`, `pnpm test` (991 web tests, Go with `-race`), `pnpm build` and `pnpm test:e2e` (156) pass. The three Go packages with `-race` passed 4 times each, 12 processes at once.
- **Broken on purpose:** 21 changes to a copy. The tests found 20. The last one, without goose's lock, is found by the new test.
- **Databases:** `pnpm test` left `dseller` without a schema `jobs`.
- **Not tested:** a deployment outside Docker Desktop. Ctrl+C was sent by a script, not typed.

## Bugs
(QA)

| ID | Severity | Steps, expected, actual | State |
|---|---|---|---|
| B1 | major | **Steps:** start the service `api`, run a job of 4 seconds, then `docker compose stop api`. **Expected (AC9, EC19):** the job is recorded and the exit code is 0. **Actual:** Docker kills the program after about 1 second, exit 137, and the job stays `running`. The same happens to open requests. **Cause:** `compose.yaml` sets no stop time, and Docker Desktop created every container on the test computer with `StopTimeout` 1, not 10. **Tried:** with `stop_grace_period: 10s` for `api`, the job was recorded after 3.6 s with exit 0, and a stuck job ended in 7.8 s with exit 1. **Fixed** in `f6af340` with 15 seconds; retested as in AC9 and EC16 to EC19 | fixed |

## Discussion

- Round 1, SA to PO: agreed; asked to add safe schema creation when several servers start at once.
- Round 2, PO to SA: accepted; safe schema creation is in scope.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
- Design, SA to PO: no criterion changes; the PO is asked to confirm three additions to the scope and two explanations.
- Design, PO to SA: all five confirmed; AC9 names the 6 seconds. AC10 also covers the stack of a panic, which can show numbers from the data. Lost results and unknown job types are now criteria of S-008 (AC10, AC11).
- Design, SA to PO: a panic logs only function, file and line (EC12). The owner's database waits for the PO's acceptance. The table and functions still fit S-008 with AC10 and AC11.
- QA to SA, paper check: five gaps (G1 to G5): no time limit for claiming, slow closing after a failed start, a claim whose reply is lost, the log line of a lost result, and the exit code after the limit.
- Paper check, QA to SA: five gaps, all closed in the design: limits for claiming and closing the pool, a lost claim, the log line of a result that is not recorded, and exit codes. Changed EC2, EC3, EC8 and EC14 to EC18, added EC21 to EC24.
- QA to SA: the corrected design passes the paper check, with no open points.
- Dev to SA, before the build: six small points, among them that closing after a failed connection also needs a limit, that an error text can itself crash, and that open requests must be closed at the limit.
- Analysis, Dev to SA: six questions, all accepted: one limited `Close` in `database`, a testable `serve`, a protected error text, valid UTF-8 in `Add`, closing requests that are cut off, and one way to stop. Changed EC5, EC7, EC10, EC18 and EC24.
- Acceptance, PO: accepted. AC1 to AC10 have evidence, AC9 after the fix of B1. From now on the migration may run in the owner's local database, so any later change to it needs a new migration file.
