---
type: Story
title: "S-009: the backend stores files in object storage"
description: The backend can save, read and delete files in the private image bucket, tested against the real storage server.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: []
x-dseller-branch: "story/s-009-object-storage-adapter"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:28:00Z" }
---

# S-009: the backend stores files in object storage

## Progress
- [x] PO: goal, scope and criteria written
- [ ] SA: design and edge cases written
- [ ] PO and SA agreed
- [ ] Dev: analysed, questions answered, approach confirmed by SA
- [ ] Dev: implemented, checks pass
- [ ] SA: one full code review done, required changes fixed, approved
- [ ] QA: all criteria and edge cases pass
- [ ] PO: accepted
- [ ] Lead: checks rerun, branch pushed, pull request opened
- [ ] CI passed

## Goal
Product images can be kept outside the database, and the storage server can be replaced later. The
storage container, bucket and settings already exist in `compose.yaml`, but no backend code uses them.

## Scope
In:
- A storage adapter in the backend platform: save, read and delete a file, using only the standard S3
  API ([decision 0007](../../decisions/0007-object-storage.md))
- Its settings read from the environment
- Integration tests against the real storage server, locally and in CI

Out: image checks (S-010), upload endpoints and screens (E11), links that marketplaces or browsers can
open (E11), resizing, storage backups and production hosting (E17).

## Acceptance criteria
- AC1: A saved file is read back with exactly the same bytes and the same content type.
- AC2: Reading a file that does not exist gives an error the caller can tell apart from "storage is not
  reachable".
- AC3: After deletion the file can no longer be read. Deleting a file that does not exist succeeds.
- AC4: Requesting a saved file from the storage server without credentials is refused.
- AC5: If storage cannot be reached, each operation returns an error within 10 seconds. A whole save or
  read that takes longer than 30 seconds is stopped with an error. Cancelling the request stops the
  operation.
- AC6: A missing storage setting gives an error that names the setting. No error or log line contains
  the secret key.
- AC7: `pnpm test` starts what the storage tests need, and CI runs the same tests against a real storage
  server. Tests leave no files behind and can run at the same time as each other.

## Technical design
(SA)

### Tasks
- [ ] T1: ...

## Edge cases
(SA and QA)
- EC1: ...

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

- Round 1, SA to PO: agreed; time limits are 10 s to connect and 30 s for a whole save or read.
- Round 2, PO to SA: agreed; the time limits are in AC5.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
