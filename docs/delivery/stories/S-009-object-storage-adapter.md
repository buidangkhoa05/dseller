---
type: Story
title: "S-009: the backend stores files in object storage"
description: The backend can save, read and delete files in the private image bucket, tested against the real storage server.
tags: [delivery, e01]
status: draft
x-dseller-state: done
x-dseller-epic: E01
x-dseller-depends-on: []
x-dseller-branch: "story/s-009-object-storage-adapter"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T08:11:50Z" }
---

# S-009: the backend stores files in object storage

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
Product images can be kept outside the database, and the storage server can be replaced later. The
storage container, bucket and settings already exist in `compose.yaml`, but no backend code uses them.

## Scope
In:
- A storage adapter in the backend platform: save, read and delete a file, using only the standard S3
  API ([decision 0007](../../decisions/0007-object-storage.md))
- Its settings read from the environment
- Integration tests against the real storage server, locally and in CI. For this, `pnpm dev`, `pnpm test` and
  `pnpm test:e2e` also start the local storage server

The size limit in AC8 is technical. It is not the image limit of S-010 and not a marketplace rule.

Out: image checks (S-010), upload endpoints and screens (E11), links that marketplaces or browsers can
open (E11), resizing, storage backups and production hosting (E17).

## Acceptance criteria
- AC1: A saved file is read back with exactly the same bytes and the same content type.
- AC2: Reading a file that does not exist gives an error the caller can tell apart from "storage is not
  reachable".
- AC3: After deletion the file can no longer be read. Deleting a file that does not exist succeeds.
- AC4: Requesting a saved file from the storage server without credentials is refused.
- AC5: If storage cannot be reached, or accepts the connection but does not answer, each operation returns
  an error within 10 seconds. If storage goes silent in the middle of an operation, the error comes within
  10 seconds of that moment. Any operation that takes longer than 30 seconds is stopped with an error.
  Cancelling the request stops the operation.
- AC6: If a storage setting is missing or empty, the server does not start, and the error names the
  setting. If the settings are there but storage is away, the server starts, and `/readyz` answers as it
  does without storage problems. No error or log line contains the secret key.
- AC7: `pnpm test` starts what the storage tests need, and CI runs the same tests against a real storage
  server. A test run that is not killed leaves no files behind. Tests can run at the same time as each
  other, also in two runs of `pnpm test`, once the local containers exist.
- AC8: A file of exactly 16 MiB (16,777,216 bytes) is saved and read back. Saving a larger file gives an
  error, stores nothing, and leaves an existing file under the same key unchanged.

## Technical design
One small package, `internal/platform/storage`, wraps the S3 client. Files go in and out as whole byte slices, not as streams.

**What the SA tried** on 2027-01-02 with a prototype outside the repository, against the pinned storage image in a container of its own:
- Files of 0 bytes, 1 byte, 10 MB and 16 MiB came back the same, with their type. 10 MB took 0.15 s to save. Without credentials, reading the file and listing the bucket gave 403.
- A connection cut after 3 of 10 MB: an error, the old file under the same key was unchanged, and nothing else was listed. A body changed on the way was refused.
- Storage paused with `docker pause`, and a server that accepts connections but never answers (also with `https`): error after 5.0 to 5.3 s, also for a large save. An address that does not answer: 4.0 to 4.2 s.
  Without the progress limit below, the large save took the full 30 s.
- An answer of one byte per second was stopped at 30.0 s. An answer that ends too early gave an error.
- A web server that is not S3 and answers 200, 204, 302, 404 or 503: an error from all three operations, after one request each, and never `ErrNotFound`.
- The storage server stated the length of every file: 0 and 1 byte up to 16 MiB + 1 byte, as image, text and JSON, and a file another program had written in parts. An answer without a length, or sent in chunks, reaches us as size -1.
- Content types: 5 valid ones, also with capitals, came back the same. Those that are empty, have a space or tab at an end, a line break or Vietnamese letters were refused.
- The settings and a `Store`, also inside other structs, printed with 20 `fmt` formats, `slog` and JSON: the secret never appeared.
- `compose.yaml` with `depends_on` in a Compose project of its own: storage was ready after 6.5 s. Two starts at the same time: see Tests.

Not tried: GitHub Actions, `pnpm test` with the new `depends_on`, a storage server other than Silo, a complete exchange over `https`.

| File | Change |
|---|---|
| `apps/api/internal/platform/storage/storage.go` | New: `Store`, `File`, `ErrNotFound`, `Save`, `Read`, `Delete`, and the check of keys |
| `.../storage/settings.go` | New: `Settings`, `Secret` with `NewSecret`, and the check of the endpoint |
| `.../storage/transport.go` | New: the HTTP transport with its limits and the check that S3 answers |
| `.../storage/storagetest/storagetest.go` | New, build tag `integration`: a bucket per test, like `dbtest` |
| `.../config/config.go` | Reads the five settings into `Config.Storage` |
| `compose.yaml`, `.github/workflows/quality.yml` | Storage for the tests |

**Pattern:** Adapter. `storage` returns a struct and defines no interface. A module that stores files defines the small interface it needs (S-010 first), and
no type of the S3 library leaves the package. `cmd/server` does not create a `Store` yet, because nothing uses it. The first module that needs one in the server does that (E11).

### Types
```go
type File struct {
	ContentType string
	Content     []byte
}

func New(settings Settings) (*Store, error) // no network

func (s *Store) Save(ctx context.Context, key string, file File) error
func (s *Store) Read(ctx context.Context, key string) (File, error)
func (s *Store) Delete(ctx context.Context, key string) error
```

**Why bytes and not a reader.** S-010 must hold the whole image to check it. With bytes, a stated size cannot be wrong, no reader can stop early or block, and nobody can forget to close one. The
price is memory, so `MaxFileSize` is 16 MiB (16,777,216 bytes). `Save` refuses more without a request. `Read` refuses more by the length in the answer, before it reads any content.
It is a technical bound, not the image limit of S-010.

### Saving, reading, deleting
- **Save** is one PUT request, never a multipart upload, so the server stores all or nothing. An existing file under the key is replaced. Use `minio.Core.PutObject` with the SHA-256 of the content and
  `DisableContentSha256: true`. Despite its name, this option only turns off the chunked upload format; the hash is still sent and checked by the server. Say so in a comment.
- **After an error the file may still have been stored,** if only the answer was lost. The caller must treat it as not saved and use a new key next time. The store does not try to clean up: that could fail for the same reason.
- An empty file is allowed, also as `nil`.
- **The content type** must be printable ASCII without a space at either end: `^[!-~]([ -~]*[!-~])?$`. Others are refused without a request, because HTTP or the library would change them without an error.
  It is not checked whether the type exists.
- **Read** uses `minio.Core.GetObject`, which is one request, and closes the body itself. It refuses an answer that states no length (the library reports -1), because a
  connection that breaks early would look like the end of the file. Otherwise it reserves the stated length and fills it with `io.ReadFull`. So an answer that is too short is an error, never a shortened file.
- **Delete** of a missing file succeeds, as S3 defines it.

### Errors
- **Every answer must come from S3.** A small `http.RoundTripper` around the transport turns an answer without the header `x-amz-request-id` into an error, with its status and "not from S3 storage", and closes its body.
  S3 sends this header with every answer. Without the check, a save to a wrong address that answers 200 would count as saved, and a 404 from any web server would look like a missing file.
- `ErrNotFound`, found with `errors.Is`, comes only from `Read`, and only for the code `NoSuchKey`.
- Everything else is "storage failed": not reachable, not S3, missing bucket, wrong key pair, cancelled. Errors are wrapped with the operation and the key. `context.Canceled` can still be found with `errors.Is`.
- `context.DeadlineExceeded` does not show whose limit ended the operation: ours or the caller's. A caller that must know checks its own `ctx.Err()`. Say so in the doc comment of `Store`.

### Keys
- The calling module chooses the key and keeps it in its own table with the shop. A key is random, and never contains text from a seller or a request. The store knows no shops: the module checks that the shop owns the file before it asks.
- The store accepts only lower-case letters, digits, `-` and `_` in parts separated by single `/`, at most 200 characters, for example `catalog/images/<random>`. Other keys are refused before any
  request, in all three operations, and not as `ErrNotFound`. The first part is the module's name; this is a rule for people, not checked.

### Limits (AC5)
| Constant | Value | |
|---|---|---|
| Connecting | 4 s | Includes finding the address |
| No progress | 5 s | Renewed by every read and write on the connection |
| Whole operation | 30 s | Around everything, also `Delete` |

- **No progress** is a small type around `net.Conn` that calls `SetDeadline` before each `Read` and `Write`. It covers a server that accepts and then says nothing, and one that stops during a large upload.
  `ResponseHeaderTimeout` does not cover the second.
- **No retries:** `MaxRetries: 1`. The default is 10 tries, which would add up to more than 10 s. The caller decides about trying again; jobs already do.
- **No kept connections:** `DisableKeepAlives`. Otherwise Go can repeat a read on a new connection after a dead one, and the limits add up. A small save still took 12 ms.
- The transport is our own, with `DisableCompression`, or Go would unpack some files, and without a proxy from the environment.

### Settings (AC6)
- `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`. All are required, and `config.Load` names the first one missing. `S3_PUBLIC_ENDPOINT` is not read until E11.
- `New` accepts the endpoint only if it is exactly `http://host[:port]` or `https://host[:port]`: it must equal the text rebuilt from its parsed scheme and host. This refuses a login, path, query, fragment, a `/`, `?` or `#`
  at the end, and a scheme in capitals. Every failure, also of `minio.NewCore`, gives the same fixed message. It names `S3_ENDPOINT` and the expected form, and shows **neither the value nor the other error**, because both `url.Parse` and
  the library repeat the value. A wrong host or port number that has the right form fails at the first use.
- The region must be set, otherwise the library sends an extra request to find it. Buckets are addressed by path.
- **`Secret` is a struct with an unexported pointer to the value.** `fmt`, `slog` and JSON do not follow it, whatever the format and however deep it is inside other structs, so they show an address and never the value.
  Methods such as `String` would not be enough: Go does not call them in unexported fields. `NewSecret(value)` creates one and `Reveal()` returns the value, `""` for the zero value. Only `New` and tests call `Reveal`.
  Two secrets with the same value are not `==`, so `config_test.go` compares with `reflect.DeepEqual`, which follows the pointer.
- Never turn on the library's trace.

### Server start and `/readyz`
- A missing or empty setting stops the start with an error, as for `DATABASE_URL`. A malformed endpoint is found only by `New`, so not before E11.
- `start` in `cmd/server/main_test.go` must set all five. `TestRunReportsStartupFailures` must also check the reason of each error; otherwise a missing storage setting would let every case pass.
- The start does not contact storage, and `/readyz` does not change. If storage is away, sellers can still work with prices and texts, and the web app must not show all of DSeller as unavailable.

### Tests (AC7)
- **Locally:** `api` in `compose.yaml` gets `depends_on: storage` with `service_healthy`. `pnpm test` then starts storage by itself, and so do `pnpm dev` and `pnpm test:e2e`. Do not change the service `storage`, or Compose
  replaces the owner's container.
- **CI:** a step `docker compose up -d --wait storage` before the Go tests, which get the settings as `env` of their step. No service container: the image is then written only once, in `compose.yaml`, with its command.
- **`storagetest.New(t)`** reads `S3_ENDPOINT`, `S3_REGION`, `S3_ACCESS_KEY` and `S3_SECRET_KEY`, and fails the test if one is missing. It creates the bucket `test-<random>` and returns the settings for it. At the end it deletes the files and the
  bucket, and fails the test if that fails. It never reads `S3_BUCKET`, so no test touches `dseller-images`, and `storage-init` is not needed.
  A second function gives a plain S3 client for that bucket, for what the `Store` cannot do, such as storing a file over 16 MiB. This is the only place where a type of the S3 library is visible outside, and only for tests.
- A killed test run can leave a `test-...` bucket, as with test databases.
- **Two first runs.** When two `docker compose run` start together and a container or the network does not exist yet, both try to create it, and one or both end with an error such as "Conflict" or "already exists".
  PostgreSQL alone has this problem today: one of the two failed in 3 of 3 tries with the unchanged `compose.yaml`. With storage at least one failed in 3 of 3, once both. With existing containers, running or
  stopped, all 12 pairs of runs worked, and a repeated run works. The local environment page says so; there is no lock or start script for it.
  The same can happen once after `compose.yaml` changes a container that exists, because Compose then replaces it.
- **PostgreSQL connections.** `postgres` in `compose.yaml` gets `command: ["postgres", "-c", "max_connections=300"]`. Two runs used up to 160 at once on 16 cores, and the default is 100. Compose replaces the container at the
  next start and keeps its data. CI keeps the default: it has one run, and fewer cores. Each worktree of S-011 has its own PostgreSQL.
- **A failed test ends.** `dbtest` closes its pool with `database.Close`, which waits at most 1 second. `pool.Close` waits for ever when a test fails while it has a transaction open.
- **Faults** need no real storage: a listener that never answers (keep it referenced, or Go closes it), `httptest` servers for 404, 503, short and slow answers, and a small proxy of its own, not `dbtest.Proxy`,
  which is built around a database pool and query texts. A server that plays S3 must send `x-amz-request-id` and `Last-Modified`, or its test passes for the wrong reason.
- **Secrets in test code** are random (`rand.Text`), not literals. The local password stands in `quality.yml` once, with a comment that it is the public one from `compose.yaml`.
- **Times** are a small struct `limits`. `New` passes the real ones to an unexported constructor, and `export_test.go` uses the same constructor with short ones. One parallel test keeps the real times: a 10 MB save to a silent listener ends in under 10 s. Another checks that `New` sets 4, 5 and 30 s. The real 30 s is for QA.

### Library
`github.com/minio/minio-go/v7` **v7.4.1**, of 2026-10-12, Apache-2.0. It was the latest release on 2027-01-02, and the project was active in December 2026. Its dependencies have Apache, MIT or BSD licences; `zeebo/assert`, used only by their tests, was not determined.
It needs `golang.org/x/net` 0.60.0, which has known vulnerabilities: also run `go get golang.org/x/net@v0.64.0`. With that, `govulncheck -test` on a copy of the backend found nothing.

**Refused:** the AWS SDK (larger, and decision 0011 proposes `minio-go`); a streaming API (see above); `minio.Client.GetObject` (can send several requests); an `ErrUnavailable` (no caller needs it); a lock or script for two first runs (rare, and one more run solves it); fewer `jobs` tests at once (every run gets slower, and the limit would depend on the computer); a check of storage in `/readyz` or at the start.

**Risks:**
- Files over 16 MiB need another design, such as multipart. Import files (E12) may reach that.
- S3 answers 403 instead of 404 for a missing file if the access key may not list the bucket (from Amazon's documentation, not tried). Production keys need that right (E17).
- On a slow link a large save can fail although data still moves, because the 5 s also cover data that the system has taken but not yet sent. QA saw it with 10 MB at 400 KB/s; 16 MiB at 600 KB/s worked.
  Production storage must be reachable faster than that (E17).
- A replacement storage server must send `x-amz-request-id`, as Amazon S3 does. It must also state the length of a file. One that does not fails at the first use, not silently.
- Each read holds up to 16 MiB. A caller that serves many at once must limit itself.

### Tasks
- [x] T1: settings in `config` and `storage/settings.go`, with `Secret`, without the check of the endpoint (AC6)
- [x] T2: storage in `compose.yaml` and CI, and `storagetest` (AC7)
- [x] T3: `New` with the check of the endpoint, `Store` with its errors and key check, tested against real storage (AC1 to AC4, AC8)
- [x] T4: limits and the check that S3 answers, with the fault tests (AC5)
- [x] T5: docs: `minio-go` to "In use" in decision 0011; the architecture (platform package, who chooses keys); `log.md`; the local environment page:
  - what now starts storage, its settings, and left-over `test-...` buckets
  - storage ports in the example override, because a second Compose project now needs them. This replaces "no second object storage"
  - ports 9000 and 9001 must be free for `pnpm dev`, `pnpm test` and `pnpm test:e2e`
  - two first runs at the same time: start the tests once alone, or run the failed one again

## Edge cases
Limits and input:
- EC1: an empty file is saved and read back. 16 MiB works; one byte more is refused by `Save` without a request.
- EC2: a stored file over 16 MiB, put there by another program: `Read` gives an error, not `ErrNotFound`, and does not load it.
- EC3: an empty content type is refused.
- EC4: keys that are empty, too long, or contain `..`, `//`, a leading or trailing `/`, a space, capitals or Vietnamese letters are refused by all three operations, without a request.

Same key and same time:
- EC5: saving again under the same key replaces content and type.
- EC6: several goroutines use one `Store` at once, with `-race`: each reads back its own file.

Failures:
- EC7: the connection breaks during a save: an error, the earlier file under the key is unchanged, and no part is stored.
- EC8: the connection breaks during a read: an error and no content, whether the answer stated its length, came in chunks or did neither.
- EC9: storage refuses connections, its name is unknown, its address does not answer, or it accepts and stays silent: each operation fails within 10 s, also a 10 MB save. It is not `ErrNotFound`.
- EC10: storage answers 503: an error after one request, no retry.
- EC11: another web server answers 404: not `ErrNotFound`.
- EC12: the bucket is missing: an error from all three operations, not `ErrNotFound`.
- EC13: an answer that keeps coming, but slowly, is stopped at 30 s.
- EC14: cancelling before or during an operation ends it at once, and `errors.Is(err, context.Canceled)` is true.

Settings and secrets:
- EC15: each of the five settings missing or empty: the server does not start and names it.
- EC16: an endpoint without `http://`, with a login, a path, a `/`, `?` or `#` at the end, unreadable, or with a host that only the library refuses, such as `http://-x-`: the error names `S3_ENDPOINT`
  and shows no part of the value.
- EC17: a wrong secret key, and the settings printed with `%v`, `%+v`, `%#v`, `slog` or JSON: the secret never appears.
- EC18: storage is stopped: the server starts, and `/readyz` answers 200.

Access and tests:
- EC19: without credentials, reading a file, listing the bucket and writing are refused.
- EC20: two runs of `pnpm test` at the same time pass. Afterwards no `test-...` bucket is left, and `dseller-images` is unchanged.

Added by QA's check of the design on paper:
- EC21: another web server answers 200 to everything, also with `Last-Modified`: each operation gives an error that says the answer is not from S3 storage, and `Read` returns
  no content.
- EC22: a content type with a space or tab at either end, only spaces, a line break or Vietnamese letters is refused without a request. One with capitals and parameters comes back the same. A very
  long one (9,000 characters) gives an error and stores nothing.
- EC23: saving 16,777,217 bytes over an existing key gives an error; the earlier content and type are unchanged.
- EC24: an answer without a stated length, also a complete one in chunks: `Read` gives an error, not `ErrNotFound`, and no content. A file of 0 bytes has the stated length 0 and is read. A `nil` content is an empty file.
- EC25: saves and reads of the same key at the same time: each read gives one whole version with its own type, never a mixture.
- EC26: storage goes silent in the middle of a save, after the last byte of a save but before the answer, in the middle of a read, and during a delete: an error
  within 10 s of that moment.
- EC27: a steady but slow save that takes more than 10 s and less than 30 s succeeds, for example 16 MiB at 1 MiB/s.
- EC28: the caller's own deadline is shorter than ours: the operation ends then, and `errors.Is(err, context.DeadlineExceeded)` is true.
- EC29: a redirect, and S3 errors such as `SlowDown` or a wrong region: an error after one request. A redirect is not followed, so no file goes to another server.
- EC30: with a file `a/b/c`, reading `a/b` gives `ErrNotFound`, and deleting `a/b` leaves `a/b/c`.
- EC31: without credentials, deleting a file is refused, and the file is still there.
- EC32: a `Store`, and a struct that holds the settings in an unexported field, are printed with any format (also a wrong one such as `%d`), logged or written as JSON: the
  secret does not appear. No rule for the caller is needed.
- EC33: the tests in `cmd/server` for an unreachable database and a bad listen address still fail for that reason, not for a missing storage setting.
- EC34: `pnpm dev`, `pnpm test:e2e` and CI work with the new settings. `pnpm contract:generate` still starts no other service.
- EC35: a storage test that fails still deletes its bucket.
- EC36: two runs of `pnpm test` start together while no container exists yet: one or both may end with Docker's error that a container or network
  already exists. Running the failed one again works, and no `test-...` bucket is left. The local environment page says so.

## Implementation notes

**What changed**
- T1 to T5 are built as designed. The checks of keys, types and sizes are in `check.go`, and the times in `limits.go`.
- `minio-go` raised some indirect modules. `golang.org/x/net` is 0.64.0.
- [Decision 0009](../../decisions/0009-backend-libraries.md) also names `storagetest`, and a comment in `start-api.ts` no longer says that only PostgreSQL starts.
- After the SA's review:
  - R1: PostgreSQL allows 300 connections. Before, two runs of `pnpm test` at the same time failed in the `jobs` tests with "too many clients already", and so did the code from before S-009.
  - R2: `dbtest` removes its database also when a test leaves a transaction open. Its new test took 10 s and failed before the change, and takes 1.2 s now.
  - R3: a storage operation without a limit of its own fails its test after 20 s. The tests also log how long each failure took, so it is visible when a network refuses 192.0.2.1 at once (0.4 to 0.5 s here, so it did not).

**How to run it:** `pnpm test`. The server does not use the store yet.

**Broken on purpose, one at a time in a copy:** the hash, one try, the region, the stated length, the size, a short answer, `NoSuchKey`, each limit, both directions of the limit on progress, the check that S3 answers,
unpacking, kept connections, each part of the endpoint check, the rules for keys and types, and the clean-up of buckets. Three first passed unnoticed (unpacking, kept connections, the limit on progress
for reads) and got tests. Now each one makes a test fail. Without the 30 s limit, four tests fail after 20 s each.

**Checks**
- `pnpm lint`, `pnpm build`, `pnpm test` (one run), `pnpm test:e2e` (156 tests), `govulncheck`, the blank-line script and the docs validator passed.
- Load test with `-race`, `GOMAXPROCS=1`, 12 at a time: `storage` 48 of 48 runs, `storagetest` 24 of 24.
- After R1 to R3: `pnpm lint`, one run of `pnpm test`, and then two runs at the same time passed, all without cached Go results and with only the ports overridden. The two runs used at most 128 connections, as far
  as a repeated look at PostgreSQL showed. The list of buckets was the same afterwards. The browser tests and `govulncheck` were not repeated.
- By hand: with storage stopped the server starts and `/readyz` answers 200. `pnpm dev` starts storage, and the web app reaches the API.

**For QA**
- Not tried: GitHub Actions, `docker pause` of the real storage, the real 30 s, 16 MiB at 1 MiB/s, and `https`.
- "Its address does not answer" uses 192.0.2.1. On some networks it is refused at once; the test then passes without showing the limit for connecting.
- `storage` tests take about 11 s, because two of them wait for 5 s each.

## SA review
- **Approved** at `6980f7d`.
- **Commit reviewed:** `4761b18` in full, against `story/s-008-job-retry-and-recovery`. After that only R1 to R3, by reading; the SA did not run the tests again.
- **QA's test `59f95b4` (certificates are checked):** approved, by reading. That no proxy from the environment is used stays without a test: Go reads that setting once per process, so a test would depend on the order of the tests. A comment in `transport.go` protects it.
- **Verdict on the code:** the store matches the design, and no finding concerns `storage.go`, `transport.go`, `settings.go`, `check.go` or `config.go`. Module rules, secrets and time limits are as agreed.
- **Required changes and result:**
  - R1, `compose.yaml:39`: PostgreSQL's 100 connections are too few for two test runs (AC7, EC20). Add the `command` with `max_connections=300`, with a comment. Fixed in `6d8f64a`.
  - R2, `apps/api/internal/platform/database/dbtest/dbtest.go:44`: `t.Cleanup(pool.Close)` hangs when a test fails with an open transaction. Use `database.Close(pool)`, and add a test. Fixed in `683004c`.
  - R3, `apps/api/internal/platform/storage/limits_test.go:88`: `requireSoon` waits for the operation without a limit, so without the 30 s limit the whole run hangs. Give its context the limit `soon`. Fixed in `2a9a46f`.
- **What the SA tried**, in containers of its own:
  - The hang: 1 of 4 runs of the `jobs` tests hung with 45 connections, in `TestJobInAnOpenTransactionWaitsForTheCommit`, in the clean-up of `dbtest`. With R2, 0 of 10. A test that leaves a transaction open ends after 1.2 s instead of never.
  - Two whole runs at the same time with R1 to R3, three times: 6 of 6 passed, with up to 132, 148 and 160 connections.
  - R1 on a container that already exists, three times: replaced at the next start, and the rows were kept. When two runs started together right after the change, one of them failed, 2 of 2 times.
  - R3 with the 30 s limit removed: four clear failures after 20 s each.
  - Modules: `go mod verify` passed and `go mod tidy` changes nothing. All modules that are built have MIT, BSD, Apache or similar free licences. No module that was there before changed its version.
- **Optional remarks left open:**
  - `limits_test.go:114`: where the network refuses 192.0.2.1 at once, the test does not show the limit for connecting. Accepted: another test checks the value, and the log of the test now shows the time.
  - The explanation of commit `e85a1ce` is in its subject line. Leave it.
- **For the owner to look at:** the local PostgreSQL container is replaced once at the next start; its data stays. The public local storage password is now also in `quality.yml`.

## Test results
(QA)

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | `TestSavedFileIsReadBack`, from 0 bytes to 16 MiB; by hand also a complete exchange over `https` |
| AC2 | pass | `TestDelete` for `ErrNotFound`; EC9 and EC12 for the other errors |
| AC3 | pass | `TestDelete` |
| AC4 | pass | `TestNoAccessWithoutCredentials`: 403 |
| AC5 | pass | By hand with the real limits: EC9, EC13, EC14, EC26 |
| AC6 | pass | The real server program: EC15, EC17, EC18. Its log never had the secret key |
| AC7 | pass | EC20, EC34. CI run 53267894607 passed with the storage tests |
| AC8 | pass | `TestSavedFileIsReadBack/largest_allowed`, EC23 |
| EC1 | pass | `TestSavedFileIsReadBack`, `TestSaveRefusesWithoutARequest` |
| EC2 | pass | `TestReadRefusesATooLargeFile`; `TestReadNeverReturnsAShortenedFile` states the size without sending content |
| EC3 | pass | `TestSaveRefusesWithoutARequest/no_type` |
| EC4 | pass | `TestKeys` |
| EC5 | pass | `TestSavingAgainReplacesTheFile` |
| EC6 | pass | `TestManyFilesAtOnce` with `-race` |
| EC7 | pass | `TestBrokenSaveLeavesTheEarlierFile` |
| EC8 | pass | `TestReadNeverReturnsAShortenedFile` |
| EC9 | pass | By hand, real limits, save of 10 MB, read and delete: refused and unknown name at once, no answer 4.1 to 4.2 s, silent 5.1 to 5.2 s, also with `https` |
| EC10 | pass | `TestErrorAnswerOfS3IsNotRepeatedOrFollowed` |
| EC11 | pass | `TestAnswerOfAnotherServer` |
| EC12 | pass | `TestMissingBucketIsNotAMissingFile` |
| EC13 | pass | By hand: save, read and delete with a slow answer, a read of slow content and a save at 256 KiB/s all stopped after 30.0 to 30.1 s |
| EC14 | pass | `TestCancelledBeforeTheOperation`, `TestCallerEndsARunningOperation` |
| EC15 | pass | The server program with each of the five missing and empty: exit 1 and, for example, `S3_REGION is not set` |
| EC16 | pass | `TestNewRefusesAnEndpoint` |
| EC17 | pass | `TestWrongSecretKeyIsNotShown`, `TestSecretIsNeverPrinted` |
| EC18 | pass | Server started with the storage container stopped: `/readyz` gave 200, also after storage started and while it was paused |
| EC19 | pass | `TestNoAccessWithoutCredentials` |
| EC20 | pass | Three pairs of `pnpm test`, without cached Go results and with only the ports overridden: 6 of 6 passed, up to 131 connections seen. Same buckets before and after; the file in `dseller-images` was unchanged |
| EC21 | pass | `TestAnswerOfAnotherServer`; by hand the port of the storage console |
| EC22 | pass | `TestSaveRefusesWithoutARequest`, `TestSavedFileIsReadBack`, `TestRefusedSaveLeavesTheEarlierFile` |
| EC23 | pass | `TestRefusedSaveLeavesTheEarlierFile` |
| EC24 | pass | `TestReadNeverReturnsAShortenedFile`, `TestSavedFileIsReadBack/nil_content` |
| EC25 | pass | `TestReadDuringSavesGivesOneWholeVersion` |
| EC26 | pass | By hand, `docker pause` halfway through a 10 MB save and a 10 MB read, and before a delete: errors 5.2 to 5.5 s after the pause, the earlier file unchanged, and the same store worked again afterwards. Silence before the answer: `TestServerGoesSilent` |
| EC27 | pass | By hand: 16 MiB at 1 MiB/s took 16.5 s, for a save and for a read |
| EC28 | pass | `TestCallerEndsARunningOperation` |
| EC29 | pass | `TestErrorAnswerOfS3IsNotRepeatedOrFollowed` |
| EC30 | pass | `TestKeyThatStartsAnotherKey` |
| EC31 | pass | `TestNoAccessWithoutCredentials/delete` |
| EC32 | pass | `TestStoreNeverPrintsTheSecret`, `TestSecretIsNeverPrinted` |
| EC33 | pass | `TestRunReportsStartupFailures`; it fails when `start` leaves out a storage setting |
| EC34 | pass | `pnpm dev` started storage and the web app reached the API; `pnpm test:e2e`: 156 passed; CI passed; `pnpm contract:generate` started no other service |
| EC35 | pass | By hand: a test that failed and one that panicked both left no bucket |
| EC36 | pass | Two first runs: one ended with "Conflict", the other passed; the next runs passed and no `test-...` bucket was left |

- **Verdict: pass**, tested at `ab23960`.
- **Checks:** `pnpm lint`, `pnpm build`, `pnpm test` and `pnpm test:e2e` passed. `pnpm lint` and `pnpm test` also passed with the test that QA added.
- **Broken on purpose in a copy, 19 changes:** the tests noticed 16. Not noticed: certificates not checked (`TestServerWithAnUnknownCertificateIsRefused` added, in `59f95b4`), a proxy from the
  environment, and a bucket kept after a failed test. The last two have no test; the code is right.
- **Not tested:** storage servers other than Silo, and a certificate from a public authority. No criterion asks for them.

## Bugs
(QA)

None found.

## PO acceptance
**Accepted.** QA's results give evidence for each of AC1 to AC8. The PO read the results and the tests named for AC1, AC3, AC4 and AC8, and ran no tests.

- **Time limits (AC5), measured with the real values:** at most 5.2 s when storage does not answer, at most 5.5 s after it goes silent halfway, and 30.0 to 30.1 s for an operation that is too slow.
- **Two runs of `pnpm test` at once (AC7):** 6 of 6 passed. Raising PostgreSQL's connections and repairing the clean-up of `dbtest` were not in the scope, but AC7 needs the first, and the second stops a failed test from hanging.
- **Two checks without an automated test, accepted:** that no proxy from the environment is used, and that a failed test deletes its bucket. QA checked the second by hand.
- **Not tested, and accepted:** storage servers other than Silo. The choice for production belongs to E17; see the [notes for later epics](../planning/E01.md#notes-for-later-epics).
- **Nothing changes for sellers yet:** the running server uses storage only from E11 on.

The acceptance covers the tested state `ab23960` and QA's added test `59f95b4`. The lead's repeat of the checks and CI on the newest commit must still pass.

## Discussion

- Round 1, SA to PO: agreed; time limits are 10 s to connect and 30 s for a whole save or read.
- Round 2, PO to SA: agreed; the time limits are in AC5.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
- Design, SA to PO: the scope holds. Three proposals for the criteria: AC5 also covers storage that accepts a connection but does not answer; AC6 says that the
  server does not start without the settings, but does start, and stays ready, when storage is away; a new AC8 says that a file over 16 MiB (16,777,216 bytes) is refused.
- Design, PO to SA: agreed, all three proposals accepted. AC5 also covers storage that goes silent halfway, and its 30 seconds apply to deleting too.
  AC7 excepts a killed test run, as the design does. A save whose answer was lost counts as not saved: the seller may have to upload again, but is
  never told that a file is safe when it may not be. Three more notes for E11 are in the epic plan.
- Design, QA to SA and PO: EC21 to EC36 added. Before the build, settle EC21 (a save to a wrong server counts as saved), EC22 (a content type that changes), EC32 (the
  secret can still be printed) and EC36 (the second run fails, against AC7). On paper the time limits add up in every combination.
- Design, SA to QA and PO: EC21, EC22 and EC32 are settled in the design and adjusted. EC36: PostgreSQL alone has the problem today, so the SA proposes that AC7 holds once the containers
  exist, with a note in the local environment page; the PO decides. Remarks 1 to 7 are in the design, the risks or T5.
- Design, PO to SA and QA: EC36 decided as the SA proposes; AC7 and EC36 say so. It is rare, affects only developers, and one more run solves it. The
  settled EC21, EC22 and EC32 agree with the criteria.
- Design, QA to SA and PO: the changed text is confirmed, and EC21, EC22, EC32 and EC36 are settled. Nothing blocks the build.
- Build round 1, Dev to SA: `Read` could return a shortened file when an answer states no length; five smaller questions on structure.
- Build round 1, SA to Dev: all six proposals accepted, approach confirmed. `Read` refuses an answer without a stated length; the pinned storage server always stated it, also for 0 bytes. EC8, EC16 and EC24 say so.
- Build round 2, Dev to SA: T1 to T5 built. Two runs of `pnpm test` at once fail in `jobs` with too many PostgreSQL connections, also with the code before S-009; the SA decides (AC7).
- Review, SA to Dev: three required changes (R1 to R3), none in the store itself. Two test runs need more PostgreSQL connections; the hang Dev saw comes from `dbtest` and is older than S-009.
- Review, SA to Dev and QA: R1 to R3 are fixed, and the code is approved at `6980f7d`. QA can start.
- Test, QA to SA and PO: passed, no bug found. One test added, for a server with an unknown certificate.
- Acceptance, PO: accepted. Two notes for E17 added to the epic plan: what the production storage server must support, and its settings.
