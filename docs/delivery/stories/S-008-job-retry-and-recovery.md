---
type: Story
title: "S-008: jobs survive errors and restarts"
description: A background job is tried again after a temporary error and is not lost when the server stops.
tags: [delivery, e01]
status: draft
x-dseller-state: done
x-dseller-epic: E01
x-dseller-depends-on: [S-007]
x-dseller-branch: "story/s-008-job-retry-and-recovery"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T05:59:03Z" }
---

# S-008: jobs survive errors and restarts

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
A short database or storage problem, a deployment or a crash does not lose a seller's import, and a
job that can never succeed does not run forever.

## Scope
In:
- Trying a failed job again, up to a limit, with a growing wait
- Letting a handler say that trying again is useless, for example for a damaged file
- Picking up jobs left running by a server that stopped or crashed, also those left by the S-007 version
- Picking up jobs whose claim or result was lost, for example because the database was away

Out: a screen or command to restart failed jobs, attempts or waits per job type, alerts (E17), deleting old jobs, guaranteeing that a
handler's effects happen only once. A job can run again after a crash, so each handler must be safe to
repeat; this must be written down for later stories.

## Acceptance criteria
- AC1: A job that fails once and then succeeds is recorded as succeeded after two attempts.
- AC2: A job that always fails is tried 3 times, then recorded as failed for good with its
  last error, and is not run again.
- AC3: The wait before the third attempt is longer than the wait before the second, and other waiting
  jobs run in the meantime.
- AC4: A job whose handler returns an error marked as permanent is recorded as failed at once and not tried
  again. Only if that result is lost can it run again (AC10).
- AC5: When the server process is killed while a job runs, a running server takes the job over without
  manual work. This happens at most 90 seconds after the kill if a worker is free when the killed server's claim
  ends and no other job has been due for longer. Otherwise the job takes its turn: a worker takes it once it is free and the
  jobs that have been due for longer are taken. If no server is running by then, the same applies from the moment
  one starts. The interrupted run counts as an attempt; after the last one AC9 applies.
- AC6: While a job's handler runs and its server is alive and can reach the database, no other runner takes
  that job, even if it runs longer than 90 seconds. A server that cannot renew its claim for 60 seconds, because the
  database is away or all its connections are busy, counts as not reaching the database. A server that lost
  its claim cancels the handler, and cannot overwrite the result of the new run.
- AC7: A job still running when the shutdown time ends is taken over as in AC5, with the 90 seconds counted from
  the end of the shutdown time. The interrupted run counts as an attempt; after the last one AC9 applies.
- AC8: The rule that handlers must be safe to repeat is written in the code documentation where
  handlers are registered and in the [architecture](../../product/architecture.md).
- AC9: A job interrupted on its last attempt is not run again. It is recorded as failed, with the reason
  "interrupted".
- AC10: When a claim or a result is lost while the server lives, for example because the database was away, the
  job does not stay running. At most 90 seconds after the loss, or after the database is back if that is later,
  and without a server restart, one of these happens: the real result is recorded, the job is taken again, or,
  after its last attempt, it is recorded as failed as in AC9. The last two need a free worker, and taking the job
  again also follows the order in AC5; without these it happens later. Every claim counts as an attempt, also when
  the handler never started.
- AC11: A job whose type has no handler is tried again like any other failed job, so that a newer server can
  run it. After the last attempt it is recorded as failed, with the reason from S-007 AC8.

## Technical design
A claim becomes a lease in the same table. A running server renews it; when it ends, any server may take the job. One column, `due_at`, says
for waiting and for running jobs from when they may be taken, so retry and recovery use the same query.

**What the SA tried** on 2027-01-02 in a copy outside the repository, with its own PostgreSQL 18 and a prototype:
- The built server with the real times: after `kill -9` another server took the job after 54 s. After a stop at the limit it was taken 59 s after the cut, by a server
  started in between. A row that the S-007 program left `running` was taken as soon as the new version started, as attempt 2.
- A job of 100 s with two servers: run once.
- With short times: retry, permanent errors, panics, an unknown type, a lost claim, a last attempt that was interrupted, and a result recorded at the second try.
- A server cut off from the database cancelled its handler before the other server started the job, and its late result was refused.
- Renewing and taking over at the same moment, 1,000 times: always exactly one of them succeeded.
- All 10 connections busy for 7 s: one renewal failed, and the job went on.
- 200,000 finished and 4,000 waiting jobs: both queries use the new index, each under 1 ms.
- All idle connections dead without being closed, three runs each: without a change both running jobs lost their claim every time. With `pool.Reset` they were renewed after 14 to 20 s, with
  `PingTimeout` of 1 s after 24 to 30 s, with both after 24 to 30 s. A waiting job ran after 11 s with `pool.Reset`.
- `pool.Reset` and other users of the pool: an open transaction went on and committed. With 20 callers and five resets a second no query failed; the median stayed 22 ms and the 99th percentile rose from 24 to 38 ms.
- With the real times and the database away for 80 s: the handler was cancelled, and the job was taken again at most 1 s after the database was back, both after silence and after closed connections (one run each).
- A result that arrived while a renewal hung was recorded after the limit of the stop, 20 of 20 times. A handler was cancelled at the end of the lease while a renewal hung. The tests for these two, for a stop between
  the two steps of a claim, and for a stop while recording passed 36 of 36 runs under load (12 at a time, `-race`, `GOMAXPROCS=1`).

Not tried: `pnpm dev`, the browser tests, GitHub Actions, a paused server.

| File, in `apps/api` | Change |
|---|---|
| `internal/platform/jobs/migrations/00002_retry_and_recovery.sql` | New: the two columns and the index |
| `internal/platform/jobs/queue.go` | New: type `queue` with all SQL on the table except `Add`: take, renew, record, and failing interrupted jobs. Moved out of `runner.go` |
| `internal/platform/jobs/runner.go`, `result.go` | Renewing while the handler runs, the next state, and recording again |
| `internal/platform/jobs/handlers.go` | `Permanent`, and the rule of AC8 at `Handle` |
| `internal/platform/jobs/export_test.go` | New: lets tests, and only tests, shorten the times |

`cmd/server` and the stop sequence of 6, 2 and 1 seconds do not change. **Pattern:** a lease with a fencing number. The rest is plain code.

### Table (`00002`)
| Column | Type | |
|---|---|---|
| `attempt` | `integer`, not null, default 0 | How often the job was taken. Goes up with every claim |
| `due_at` | `timestamptz`, not null, default `now()` | Waiting: run from this time. Running: the claim ends at this time. Finished: no meaning |

- Index on `(due_at, id)` where `state IN ('waiting', 'running')`. It replaces `job_waiting_idx`.
- Rows that are not `waiting` get `attempt = 1`, so a run interrupted under S-007 counts. They are due at once, because nothing renews them.
- The states stay the same. Between two attempts a job is `waiting`, with the last error in `error` and the time of the next attempt in `due_at`.
- `started_at` is the start of the latest attempt. `finished_at` is set only when the job has succeeded or failed for good. `error` is the latest error; a success clears it.

### Times
Constants in the code, no settings. All times in the table come from PostgreSQL's `now()`. Servers only measure durations.

| Constant | Value | |
|---|---|---|
| Lease | 60 s | From the claim, and again from each renewal |
| Renewal | every 10 s, counted from start to start, each at most 5 s | Five tries before the lease ends |
| Attempts | 3 | The same for every job type |
| Waits | 30 s, then 5 min | From recording the error. The first covers a short problem, the second a longer one or a deployment |
| Recording | 2 s per try, 2 s between tries | Until the lease ends |

After a kill a free worker takes the job within 60 s and the next look at the table: about 61 s, or 75 s if that worker's first claim fails (5 s),
pauses (5 s) and succeeds slowly (5 s). That leaves 15 s to the 90 of AC5.

**Dead connections (AC5, AC6, AC10).** A short network failure can leave idle connections dead without closing them. pgx finds out one at a time, and each uses up a whole try. So when a claim, a renewal or a
recording ends by its own time limit, the worker calls `pool.Reset()`. It closes the idle connections, and those in use when they are given back, so nobody's work is cut off. It also happens when the
pool is only busy or the database slow; then it costs a few new connections. Not after other errors, and not when the stop ends a try.

### Taking a job (AC3, AC5, AC9)
One worker does both in turn, on one connection, as two separate statements, and within the 5 seconds of a claim:
1. **Fail what was interrupted on its last attempt:** one row with `state = 'running' AND due_at <= now() AND attempt >= 3` becomes `failed`, "interrupted", with a finish time. It also covers
   three claims whose handler never started.
2. **Take the next job:** the claim of S-007 with `state IN ('waiting', 'running') AND due_at <= now() AND attempt < 3`, ordered by `due_at, id`. It sets `running`, `attempt + 1`, `started_at` and
   `due_at = now() + lease`, and also returns `attempt`.

- Both keep `id = (SELECT ... LIMIT 1 FOR UPDATE SKIP LOCKED)`. PostgreSQL checks the conditions again on the locked row, so a claim renewed at that moment is not taken.
- If step 1 failed a job, the worker starts again with step 1 at once, without a pause.
- Between the steps, check again that jobs may still be taken. The stop request can come during step 1 (AC9 of S-007).
- No shared transaction: its `now()` would be the time of step 1, and the lease in the table could end before the one the worker remembers.
- **Order:** what has been due longest comes first, whether new, tried again or taken over. So no kind can starve another.

### Keeping the claim (AC6)
- **The claim is the pair `id` and `attempt`.** No server name or random number is needed, because every claim raises the number. Renewing and recording both have `WHERE id = $1 AND attempt = $2 AND state = 'running'`.
- **The worker itself renews,** in the loop where it waits for the handler: one `select` over the result, the limit of the stop, the next renewal and the end of the lease. No second goroutine, so a renewal
  can never follow the recording. A result waits for a renewal that is under way, at most 5 s.
- The worker remembers when its lease ends: the time just before it sent the query, plus 60 s. That is never later than the time in the table.
- **A renewal ends after 5 s or when the lease ends,** whichever comes first. Check before each renewal that the lease has not ended: when both are due, Go picks one at random.
- **The claim is lost** when a renewal changes no row, or when the lease ends because no renewal succeeded. In both cases: log it and cancel the handler. What the handler returns after that is not recorded.
- After that the worker waits for the handler, or for the limit of the stop. Otherwise handlers that ignore their context could pile up without a bound. Such a handler
  blocks one worker, as in S-007, and can overlap with the new run.
- Renewing uses the shared pool. If no connection becomes free for almost 60 s, the claim is lost. A server in that state cannot answer requests either, so there is no extra pool.
- A renewal uses the context that the limit of the stop cancels, so it cannot delay a stop.

### After the handler (AC1, AC2, AC4, AC10, AC11)
| Result | State | |
|---|---|---|
| Success | `succeeded` | |
| Error, panic, ended goroutine, unreadable data or no handler; attempt 1 or 2 | `waiting` | `due_at = now() +` the wait |
| The same on attempt 3, or a permanent error | `failed` | |
| Cut off by the stop, or claim lost | unchanged | Taken over when the lease ends |

- **`func Permanent(err error) error`** marks an error. It is found with `errors.As`, also when it is wrapped. `Permanent(nil)` is nil. The text does not change. Look for the mark in the handler's goroutine, after
  the error text is kept and with a `recover` of its own. If one of the error's methods panics or ends the goroutine, the job is tried again with its real error text.
- A panic is tried again, also with a permanent error as its value: nobody has marked the job on purpose. Unreadable data is tried again like an unknown type, because a newer server may read it.
- **A result counts if the handler returned before its context ended.** The handler's goroutine notes this, and the duration, as soon as the handler ends: by returning, by a panic or by `Goexit`, and
  before any error text is read. This note decides, also for a result that arrives after the claim was lost. The moment when the worker looks does not decide, because a
  renewal can keep it waiting until the limit of the stop or the end of the lease. So before the worker logs `interrupted` or `lost`, it looks once more for such a result.
- **A result that counts always gets its first try,** also just after the limit or the end of the lease. This is safe, because a newer claim has another `attempt`.
- **Recording is tried again** until it succeeds, changes no row, the lease ends or the limit of the stop comes. The claim is not renewed any more, so this takes at most 60 s. Without it, a job that succeeded on its last
  attempt would become `failed` after a short database problem.
- If the limit of the stop ends these tries, that counts as cut off: exit code 1. After the limit only a first try may start. A try that has
  started may use its 2 s, so the stop still takes at most 9 seconds. A try that changes no row does not change the exit code.
- An unknown type has no handler to wait for; its result is recorded directly.

### Stopping (AC7)
An interrupted job keeps its lease and is taken over when that ends, at most 60 s later. It is not released at once: its handler may still run until the program ends, and the
job would run twice. The price is up to a minute of waiting after a deployment, only for jobs that did not finish in 6 seconds.

### Log
- The line `job` also has `attempt`. Its `result` is `succeeded`, `retry`, `failed` (for good), `interrupted` (stop) or `lost` (claim lost).
- A job failed by step 1 above gets the same line with `failed` and `reason` "interrupted", without a duration.
- `renewing a claim failed` and `recording a result failed` are warnings with the database error. `claim lost` and `result not recorded` are errors. All have `type`, `id` and `attempt`.
- `claim lost` is logged at once, and the line `job` once the worker stops waiting for the handler: with the real result if that counts, otherwise `lost`. If the limit of the stop ends that wait, it is also `lost`, with
  exit code 1. If a result that counts is already there when the loss is noticed, `claim lost` is not logged.
- If an earlier try failed and the next changes no row, the earlier one may have been saved. The line `result not recorded` then has `maybe_recorded`: true.
- Error and panic texts still never appear.

### Handlers must be safe to repeat (AC8)
At `Handle` and in the architecture: a job can run more than once, also after it did all its work, and two runs can overlap for a short time. So a handler must reach the same end when it
runs again, for example by writing its result in one transaction under a key from the job's data, such as the ID of the import.

### Deployment (AC11)
An old server that does not know a type uses up its attempts: at once, after 30 s and after 5 min more. The new server must take one of the three, so old and new may run side by side for up to 5 minutes. A longer overlap
can fail a new type for good. This protects only servers from this story on: S-007 servers ignore `due_at` and `attempt`, which is harmless, because they have no job type.

### Tests
- **Two ways to avoid waiting.** The times are fields of the runner, not package variables, because tests run in parallel. Most tests keep the real times and change `due_at` in the table, for example to end a lease or a wait. Tests of renewing, losing and recording again use short times through `export_test.go`. It can also
  change the limit of a claim and the two pauses, without work and after an error.
  A check of `due_at - started_at` and of the two waits in the table proves the real values.
- No Go test waits 60 s or kills a process. New tests run in parallel; the backend tests may take at most 10 s longer than now.
- **Tests of S-007 that change,** because a first failure is no longer final: those that wait for `failed` now wait for `waiting` with `attempt = 1` and the error; `waiting` alone is also true before the job has run. This concerns
  `result_test.go`, `TestHandlersAddedAfterwardsAreIgnored`, `TestStopRecordsTheRealResult` and `TestServerRunsJobs`. `TestLostResultIsLoggedAndTheServerLives` now expects the result to be recorded later.
- `TestCloseClosesTheConnections` counts only `backend_type = 'client backend'` (open remark from S-007).
- `dbtest.Proxy` gets two more faults: silencing the connections of this moment for good while new ones work (EC25), and dropping only the answers (EC12, EC16). For the second, open the pool with
  `default_query_exec_mode=exec`. Otherwise pgx first prepares the statement, the lost answer is that one, and nothing was saved.
- **Needs a real kill, by QA:** AC5 and AC7 with the built server and the real times, a job longer than 90 s with two servers, a handler that ends the server by a panic in its own goroutine, and a row left by the S-007 version.

**Refused:** a column for the claim's owner (`attempt` does it); separate queries for retries and recoveries (two orders, one can starve); `PingTimeout`, alone or with `pool.Reset` (slower, because connections being closed still count towards the 10); releasing jobs at the stop; renewing for ever while a result
cannot be recorded; leaving jobs of unknown types to other servers (they would wait for ever, against AC11); a row lock while the job runs (S-007); attempts or waits per job type (no need yet).

**Risks:**
- A handler that ends the server does so up to three times, and the other job on that server loses an attempt each time.
- If the database is away for everyone for more than 60 s, jobs that run longer are cancelled and lose one attempt, not more, because without the database nothing is claimed. If only one server is cut off, or its
  connections are all busy, the job can be claimed and lost again, and can use up its attempts.
- A handler that never ends, on a server that lives, is renewed for ever. As in S-007 there is no limit on a job's time; handlers must limit their external calls.
- If the clock of the database jumps forward, claims end early: a job can run twice, and on attempt 3 a running job can be recorded as `failed`, "interrupted". If it jumps back, waits and leases last longer.
- Step 1 reads every due job: 10 ms with 100,000 of them waiting (tried by Dev). A second index on running jobs would solve that, in a later migration if it is ever needed.
- A `waiting` job with 3 attempts would never be taken. This can only happen if someone lowers the limit, or resets a job by hand without `attempt = 0`. Say so at the constant.

### Tasks
- [x] T1: move the SQL of the runner to `queue.go`, without a change in behaviour; the remark on `TestCloseClosesTheConnections` in a commit of its own
- [x] T2: migration `00002`, attempts, waits and `Permanent` (AC1 to AC4, AC11)
- [x] T3: lease, renewal, lost claims, results that arrive in time, taking over, the interrupted last attempt, and `pool.Reset` for claims and renewals (AC5 to AC7, AC9)
- [x] T4: recording again, with `pool.Reset` (AC10)
- [x] T5: the rule for handlers, architecture, decision 0012, log (AC8)

In T2 the claim takes only waiting jobs. T3 adds the running ones together with the renewal, so no commit takes over a job that is still alive.

## Edge cases
- EC1: a job fails once, then succeeds: `succeeded`, attempt 2, no error left. Between the attempts: `waiting`, attempt 1, the error, no finish time.
- EC2: three failures with different errors: `failed`, attempt 3, the last error. It never runs again, also after a restart.
- EC3: the waits in the table are 30 s and 5 min. Meanwhile new jobs run, and many new jobs do not hold back a retry that is due.
- EC4: permanent: marked directly, wrapped with `%w`, or joined: `failed` after attempt 1, with the full text. `Permanent(nil)` is a success. Permanent on attempt 2 is final too.
- EC5: a panic, `Goexit`, an error whose `Error`, `As` or `Unwrap` panics, unreadable data, an unknown type: tried again, and the worker lives.
  If only `As` or `Unwrap` panics, the real error text is stored. A panic or `Goexit` after the context has ended is not recorded.
- EC6: a job longer than the lease, with two servers: runs once, attempt 1.
- EC7: a renewal fails briefly (database away, all connections busy, slow answer) and the next succeeds: the handler is not cancelled.
- EC8: another server has taken the job: the next renewal cancels the handler; its result, success or error, changes nothing in the row.
- EC9: a server cut off from the database: its handler is cancelled before the lease in the table ends, and another server takes the job. When the database is back, the first server continues without a restart.
- EC10: as EC8, or the lease has ended because no renewal succeeded, and the handler ignores its context: one worker stays busy, the other goes on and can take the same job, so both runs overlap; a stop still ends in under 10 seconds with exit code 1.
- EC11: the server is killed on attempt 1 or 2: another server, or the same after a restart, takes the job within 90 s, attempt + 1. On attempt 3: `failed`, "interrupted", and no handler runs.
- EC12: a claim is saved but its answer lost, up to three times in a row: taken again when the lease ends, then `failed`, "interrupted", though no handler ever started.
- EC13: two servers find the same ended lease, or one renews at that moment: exactly one gets the job.
- EC14: the result cannot be recorded at first and the database is back at least 10 s before the lease ends: the real result is recorded, also on attempt 3, and the job does not run again.
- EC15: the database stays away longer than the lease: the worker gives up and is free. When the database is back, the job is taken again, or after attempt 3 it is `failed`, "interrupted". Both with closed connections and with a
  database that falls silent; at most 90 s after the database is back, with a free worker and no job that has been due longer.
- EC16: a result was saved but the answer lost: the next try changes nothing, also when the job already runs again.
- EC17: a stop while a job runs longer than 6 s: `interrupted`, the row unchanged, exit code 1, and taken over as in EC11.
- EC18: a stop while a renewal hangs, or while a result is tried again: the program ends in under 10 seconds; a result that is not recorded because the limit ends the tries gives exit code 1.
- EC19: a job fails just before the stop: `waiting` with its wait, exit code 0.
- EC20: the row is deleted while its job runs: the handler is cancelled, and the server lives.
- EC21: migration `00002` on a table with rows of S-007 in every state: waiting rows run, running rows are taken as attempt 2, finished rows never run.
- EC22: the server process is paused for longer than the lease (`docker pause`), and another server finishes the job: after resuming, the first one changes nothing in the row. If no other server took the job, the first one records its real result, or the job is taken again.
- EC23: texts of errors, also permanent ones, contain data: in the table, not in the log, also not in the new lines.
- EC24: a handler ends the server by a panic in its own goroutine, and the server is started again each time: after the third crash the next server records the job as `failed`, "interrupted", and stays up.
- EC25: all idle connections are dead without being closed, and the database can be reached: a running job keeps its claim and attempt, and a free worker takes a due job within 30 s. A transaction of another user of the pool is not cut off.
- EC26: the claim of a killed server ends while all workers are busy and older jobs are due: the row stays unchanged. A free worker takes the jobs that have been due longer first, then this one with attempt + 1. On attempt 3 it is
  recorded as `failed`, "interrupted", as soon as a worker is free, also before the older jobs.
- EC27: the stop request comes between failing an interrupted job and taking the next one: no job is taken.
- EC28: the handler ends while a renewal hangs: its real result is recorded. Also when the limit of the stop comes before the renewal ends, if the database can be reached.
- EC29: a renewal hangs when the lease ends: the handler is cancelled at the end of the lease, not when the renewal gives up.

## Implementation notes

**What changed**
- T1 to T5 are built as designed, in `platform/jobs`: `queue.go` (all queries), `claim.go` (waiting for the handler and renewing), `record.go` (recording again),
  `times.go` (all times) and migration `00002`. `cmd/server` did not change, except one test.
- Test helpers: `dbtest.Proxy` has `SilenceOpenConnections` (EC25) and `LoseAnswersTo`. The second loses the answers only to queries with a given text, so a test can save a claim
  and lose exactly its answer.
- There are more commits than the eight agreed. The load test found weak places in the tests, and existing commits are not rewritten.

**Details the design left open**
- The waits of 30 s and 5 min and the 3 attempts stay plain constants. No test needs to change them, because tests change `due_at`.
- A renewal that the stop cuts off is not logged as a failed renewal.
- If the lease and the limit of the stop have both ended when the tries to record end, the exit code is 1.
- The context of a handler stays open until its result is recorded, so a goroutine that it leaves behind can go on for up to a minute.

**How to run it:** `pnpm dev`, in a [Compose project of its own](../../development/local-environment.md#migrations) until the story is accepted.

**Broken on purpose, one at a time in a copy, and seen to fail:** `attempt` and `state` in renewing and in recording, the renewal, cancelling and waiting after a lost claim,
`attempt < 3`, step 1, the check between the steps, the lease end as limit of a renewal, the note when the handler ended (always true, only after a normal return, or taken by the worker),
the last look for a result, `pool.Reset`, recording again, its end with the lease, its exit code, taking running jobs, the order, the waits, the `recover` around the mark,
permanent errors, and the attempts in the migration.

**Broken on purpose, and no test fails**
- The check of the lease before a renewal: without it the renewal has no time left and fails anyway.
- Taking the lease end after the answer instead of before the query: the difference is only the time of one query.
- `pool.Reset` after every error, not only after a time limit: it costs only new connections.
- Cancelling the handler's context before the recording.

**Checks**
- Load test as in the brief (48 runs, 12 at a time, `-race`, `GOMAXPROCS=1`): `jobs`, `database` and `cmd/server` 48 of 48 each at the end. Before that, `jobs` had 4, 11 and 1 failures and `database` 45:
  - `database`: one test kept the connections of five rounds open, and twelve runs needed more than PostgreSQL's 100. This was already so in S-007.
  - `jobs`: tests read from a dead connection or a channel without a limit, or gave a claim only 1 second. All were mistakes in the tests.
  - `TestResultIsSavedWhenTheLimitComesMeanwhile` failed once. The likely cause is a disk that answered later than the 2 seconds of a recording. 1,440 further runs did not repeat it. It now has 20 seconds.
- `-count=10` without load passed for the three packages.
- Backend tests, whole run: 30 s before, 34 to 35 s now. They use up to 77 of PostgreSQL's 100 connections on a computer with 16 cores.
- With the real program: a database of S-007 with a row in every state, a second start, a job of an unknown type through all three attempts, and a stop with exit code 0.

**For QA**
- Not tried: a real kill, `docker pause` (EC22), a handler that ends the server (EC24), GitHub Actions, `pnpm dev` with the web app, and outages with the real times (EC15, EC25).
- EC13, a renewal at the same moment as a claim by another server, has no test of its own. The SA tried it 1,000 times with the prototype.
- While the database is silent, new connections hang for up to 10 s and count towards the 10 of the pool. With the real times I expect at most about six at once; please look at it in EC15.

## SA review
(SA)
- **Commit reviewed:** the code up to `7ac8780e9ad864117797b3a920c4678b13aa4b62`, and the story and status commits after it up to `0407e4d`. **Approved.**
- **Checked by the SA,** on a copy with its own PostgreSQL 18: all backend tests pass with `-race`; `go vet`, `gofmt`, the blank-line check and the docs validator are clean. Read line by line: the migration, all
  files of `platform/jobs`, the proxy and the changed tests. Two trials with the real code:
  - Two servers with renewals due just as the lease ends (EC13, EC29): 395 runs in 20 s, and none started while the handler before it was still valid.
  - Database silent for 45 s with the real times: the runner had at most 8 of the 10 connections, 6 of them still connecting. Afterwards the next job was taken after 2 s with busy workers and after 5 s with idle ones, and both
    results from the outage were recorded.
- **Required changes and result:** none.
- **Migration `00002`:** correct, and may be released as it is. Both new columns have defaults, so a server of S-007 can go on adding and running jobs beside it. Waiting jobs are due at once, a running one is taken over as attempt 2,
  finished ones stay as they are. goose runs the file in one transaction. It waits for open transactions that have added a job, and holds up new ones for that time.
- **Dev's differences from the design:** all accepted. The waits as plain constants, the proxy that loses chosen answers and the extra files are simpler or clearer than the design. Exit code 1 when the lease and the limit have both ended is on the safe side.
- **The four rules that no test finds:** accepted without a test. Read in the code:
  - The check of the lease before a renewal and `pool.Reset` only after a time limit change nothing that is stored.
  - The lease end is taken before the query in both places (`queue.go`, `claim` and `renew`). A test would need to measure the time of one query.
  - The handler's context is cancelled only after the recording, which only keeps an S-007 test meaningful.
- **The load test failure without a proven cause** (`TestResultIsSavedWhenTheLimitComesMeanwhile`, 1 of 48): accepted. I found no order of events in the code that loses this result, except a recording that takes longer than its 2 s.
  After that the design applies as planned: exit code 1, and the job is taken over. The longer limit in this test is right, because it tests the order of events, not the 2 s.
- **QA's test commit `b5ee52f`:** read and approved. The rounds cannot disturb each other, because each runner has stopped taking jobs before the next round. The case "end of the lease" stays at one round: if its last look
  for a result were missing, the result would still be recorded, with only a wrong line `claim lost`.
- **Optional remarks left open:**
  - The backend tests use up to 77 of PostgreSQL's 100 connections with 16 cores. On a computer with many more cores, limit them with `go test -parallel`.
  - `claim_test.go` has 651 lines. Move its helpers to `fixture_test.go` the next time it changes.
- **For the owner to look at:** the migration `00002_retry_and_recovery.sql`, which cannot be edited after the merge; the 3 attempts and the waits of 30 seconds and 5 minutes; and the rule at `Handle` that every handler must be safe to repeat.

## Test results
(QA)

Tested on commit `a350ae0`, plus QA's test `b5ee52f`, on Docker Desktop for Windows. "Server" is the program built from that commit with a temporary handler and a slow endpoint, outside the repository, with the real times and its own PostgreSQL 18.
A proxy made the database silent, closed or unable to answer. A trigger recorded every change of a row, so the times below are measured in the database. Test names are in `platform/jobs`.

**Verdict: pass.** No bugs. One test was weak and is corrected (see "Broken on purpose" below).

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | Server: failed, then `succeeded`, attempt 2, after 30.4 s, no error left |
| AC2 | pass | Server: three failures, `failed`, attempt 3, last error, after 5 min 32 s; not run again. `TestJobThatAlwaysFailsIsTriedThreeTimes` |
| AC3 | pass | Server: waits of 30 s and 5 min; 664 new jobs ran meanwhile, none waited longer than 1.1 s |
| AC4 | pass | Server: permanent error, `failed` after attempt 1 |
| AC5 | pass | `docker kill` on attempts 1, 2 and 3. Another server took the job 55 s after the kill. With no server for 95 s, a new one took it 0.1 s after it had started |
| AC6 | pass | Jobs of 150 s and 190 s with two servers ran once. Server cut off, or all its connections busy for 75 s: handler cancelled 60 s after the last renewal, job run by the other server, late result refused |
| AC7 | pass | `docker stop` on attempts 1, 2 and 3, with a handler that respects its context and one that ignores it: taken over 51 to 61 s after the end of the shutdown time |
| AC8 | pass | Read at `Handle` and in the architecture |
| AC9 | pass | After the kill, the stop or the crash on attempt 3: `failed`, "interrupted", no handler started |
| AC10 | pass | As EC12, EC14 and EC15; the longest time after the database was back was 9.5 s |
| AC11 | pass | Server: unknown type, three attempts after 0 s, 30 s and 5 min, then `failed`, "no handler for job type qa.unknown" |
| EC1 | pass | As AC1; between the attempts `waiting`, attempt 1, the error, no finish time |
| EC2 | pass | As AC2; finished rows did not change after a restart |
| EC3 | pass | As AC3; `TestNewJobsDoNotHoldBackARetry` |
| EC4 | pass | Server: wrapped, joined, nil, and permanent on attempt 2. `TestPermanentErrorIsNotTriedAgain` |
| EC5 | pass | Server: panic, `Goexit`, unreadable data, unknown type. Errors whose own methods panic: `TestFailedJobsAreRecordedAndTheNextOneRuns`, `TestPermanentErrorIsNotTriedAgain` |
| EC6 | pass | As AC6 |
| EC7 | pass | Server: all 10 connections busy for 30 s: two renewals failed, the job ended on attempt 1. `TestClaimSurvivesAFailedRenewal` |
| EC8 | pass | Server: claim ended by hand, taken by another server after 0.7 s; handler cancelled at the next renewal, row unchanged |
| EC9 | pass | Server: cancelled at 70.0 s, started on the other server at 70.5 s; the first server ran new jobs without a restart |
| EC10 | pass | Server: both runs overlapped on one server; stop in 6.6 s, exit 1 |
| EC11 | pass | As AC5 |
| EC12 | pass | Server: only the answers to claims were lost: attempts after 0, 60 and 120 s, `failed`, "interrupted", after 180 s; no handler started |
| EC13 | pass | The two queries of the program from 12 clients at once for 20 s: 4,271 claims, 8,640 renewals, 5,206 refused, no attempt given twice. `TestEachAbandonedJobIsTakenByOneServer` |
| EC14 | pass | Server: handler ended during an outage of 35 s, silent and closed, attempts 1 and 3: recorded 1 to 3 s after the return, run once |
| EC15 | pass | See the next table |
| EC16 | pass | Server: answers to the recording lost: one change in the row, `result not recorded` with `maybe_recorded`. `TestSavedResultWithALostAnswerDoesNotDisturbTheNextRun` |
| EC17 | pass | As AC7; exit 1, row unchanged |
| EC18 | pass | Server, silent and closed, with a hanging renewal, with a result being recorded, and with one that arrived during the stop: 6.7 to 8.2 s, exit 1, job taken again |
| EC19 | pass | Server: failed during the stop: `waiting`, due in 30 s, exit 0 |
| EC20 | pass | Server: handler cancelled at the next renewal, 6 s after the row was deleted; next job ran |
| EC21 | pass | The real S-007 program, killed during two jobs, left a row in every state: as designed, also after a second start. With an S-007 server still running and 119 jobs added during the migration: no error, no job lost (see remark 2) |
| EC22 | pass | `docker pause` for 75 s. With a second server, handler still running or finished: first server changed nothing. Alone: taken again at once, or after the handler had finished |
| EC23 | pass | All logs of these runs searched: no error or panic text, while the table has them. `TestLogsNeverShowTheData` |
| EC24 | pass | Container that restarts by itself: three crashes, then `failed`, "interrupted"; the server stayed up and ran the next job (see remark 1) |
| EC25 | pass | 9 or 10 idle connections dead: five jobs of 110 s on three servers kept claim and attempt; a due job ran after 10.7 s; `/readyz` worked again after 8 to 15 s. Ten open queries survived a reset |
| EC26 | pass | Server: two busy workers, four older jobs: attempt 3 failed as soon as a worker was free; the older jobs ran first, then the interrupted one as attempt 2 |
| EC27 | pass | `TestNoJobIsTakenWhenTheStopComesBetweenTheQueriesOfAClaim`; fails without the check |
| EC28 | pass | Server: renewal hung on a locked row, handler ended, limit came: recorded 1.1 s after the limit, exit 0 |
| EC29 | pass | `TestHandlerIsCancelledWhenTheLeaseEndsDuringARenewal`; fails without the limit. In all outages the handler was cancelled within 0.1 s of the end of the lease |

**EC15, seconds from the return of the database until the job was taken again (attempt 1) and marked as failed (attempt 3).** The limit is 90.

| Outage | Database | Start | Time |
|---|---|---|---|
| 75 s | silent / closed | just before the first renewal | 5.7 / 1.0 |
| 100 s | silent / closed | just after it | 9.5 / 0.6 |
| 130 s | silent / closed | between renewals | 7.1 / 1.1 |
| 67 s | silent | at a renewal | 3.2 |
| 90 s | silent / closed | the handler ended during the outage | 6.6 / 1.1 |
| 100 s | container of PostgreSQL paused | between renewals | 0.1 |

- **Checks:** `pnpm lint`, `pnpm test` (991 web tests, Go with `-race`), `pnpm build` and `pnpm test:e2e` (156) pass with the corrected test.
- **Regression:** `docker compose stop api` with the unchanged `compose.yaml`: a job that fits is recorded; exit 1 with one that does not, and it was taken again after the restart. An open request and a job finished together, exit 0. Jobs that ended just
  before the limit were recorded. An idle server with a silent database stopped in 1.7 s.
- **Broken on purpose:** 19 rules in a copy. The tests found 18 each time. The last one, looking once more for a result when the limit comes, was missed in a whole run and in many single ones, because Go picks at random. `b5ee52f` repeats
  that case of `TestResultThatArrivesDuringARenewalIsRecorded` 8 times; now the mistake was found in 10 of 10 runs. Its second case, the end of the lease, still runs once, because it takes 5 s.
- **Load test:** `jobs` 48 of 48 before and 48 of 48 after that correction (12 at a time, `-race`, `GOMAXPROCS=1`). `TestResultIsSavedWhenTheLimitComesMeanwhile` passed in all 96 runs. PostgreSQL allowed 600 connections here, not 100.
- **Not tested:** a deployment outside Docker Desktop, Ctrl+C in `pnpm dev` (`compose.yaml` and `cmd/server` did not change since S-007), and a jump of the database's clock (an accepted risk).

**Remarks, no bugs**
1. As named under Risks: a healthy job of 35 s beside the crashing one lost all three attempts too and ended as `failed`, "interrupted". A healthy job that was added later succeeded.
2. While servers of S-007 and S-008 run side by side, both run the same job, because S-007 does not set `due_at`. With the real S-007 program this cannot matter: it has no job type. It confirms that S-008 must be released before the first one.

## Bugs
(QA)

None.

## PO acceptance
**Accepted.** QA's results give evidence for each of AC1 to AC11: AC8 by reading the two texts, the others measured on the built server with the real times. The PO read the results and the texts of AC8, and ran no tests.

- **Limit of 90 seconds:** the longest times were 55 s after a kill (AC5), 61 s after the end of the shutdown time (AC7) and 9.5 s after the database was back (AC10).
- **Remark 1, a healthy job fails beside a crashing one: accepted.** It needs three crashes of the server during the same job. Errors and ordinary panics of a handler do not end the server. What does is a mistake in
  a handler, such as a panic in a goroutine of its own, or running out of memory. The job is not lost without a trace: it is recorded as `failed`, "interrupted". E12 and E17 must lower the risk; see the
  [notes for later epics](../planning/E01.md#notes-for-later-epics).
- **Remark 2, S-007 and S-008 side by side: accepted as a rule for releases.** No server of the S-007 version may still run when the first real job type is released. The order of the stories ensures this, because job types start with E12.
- **Not tested, and accepted:** a deployment outside Docker Desktop, which belongs to E17, and a jump of the database's clock.

## Discussion

- Round 1, SA to PO: set recovery to 90 seconds; asked for changes to AC6 and AC7 and a new AC9 for a job interrupted on its last attempt.
- Round 2, PO to SA: accepted; AC6 says the handler is cancelled, because Go cannot force it to stop.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
- From the S-007 design, PO to SA: added AC10 (a result that could not be recorded) and AC11 (unknown job type), and limited AC6 to the time the handler runs. The SA confirms them in the S-008 design.
- From the S-007 design, SA: S-008 must be released before the first real job type, because a server with the S-007 version does not respect claims or waiting times. The current order ensures this.
- From QA's check of the S-007 design, PO to SA: accepted; AC10 and the scope now also cover a lost claim and a result lost for another reason, such as busy connections.
- Design, SA to PO: proposed that AC5 depends on a free worker; lease of 60 s, waits of 30 s and 5 min. Waits for the PO.
- Design, PO to SA: all four points confirmed. AC5 needs a free worker and keeps the order, and so do AC7 and AC10; AC2, AC4 and AC6 are worded more exactly. The design does not change, except one sentence under Risks: busy connections can cost more than one attempt.
- QA to SA, paper check: four gaps (G1 to G4): dead connections after a short outage can cost a claim, a renewal can run past the end of the claim, a result in time can be lost at the stop, and a job can be taken after the stop.
- SA to QA: all four gaps closed in the design, with `pool.Reset` tried. G3 goes one step further: a result in time also counts when the claim has just ended. Added EC25 to EC29; changed EC10, EC14, EC15 and EC22. SA to PO: the new wording of the criteria describes the design; the sentence under Risks is corrected.
- QA to SA: the corrected design passes the paper check; two details for Dev on when a result counts as in time.
- Dev to SA, before the build: the design fits the code; five small questions on test times, log lines of a lost claim, recording at the stop limit, the exit code and errors whose own methods crash.
- SA to Dev: all five recommendations accepted, the approach confirmed. Changed: what the log shows for a lost claim, recording at the stop limit, errors whose own methods crash (EC5), and one more risk.
- Build, Dev: T1 to T5 done in 13 commits. Load tests found unreliable tests, corrected. One failure in 48 has no proven cause and did not come back.
- SA review: approved without required changes. All differences from the design and the four untested rules are accepted; EC15, EC22, EC24 and EC25 stay for QA on the built server.
- QA: pass, without bugs; one test corrected. Every criterion and edge case was tried on the built server with the real times, or is covered by a test.
- Acceptance, PO: accepted, with both of QA's remarks. From now on migration `00002` may run in the owner's local database, so any later change to it needs a new migration file.
