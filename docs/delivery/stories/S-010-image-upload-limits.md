---
type: Story
title: "S-010: unsafe or oversized images are refused"
description: Only real JPEG and PNG images within safe limits reach storage, and each refusal has a clear reason.
tags: [delivery, e01]
status: draft
x-dseller-state: draft
x-dseller-epic: E01
x-dseller-depends-on: [S-009]
x-dseller-branch: "story/s-010-image-upload-limits"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T12:28:00Z" }
---

# S-010: unsafe or oversized images are refused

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
A wrong, damaged or hostile file cannot fill the storage or stop the server, and the seller can be told
exactly why an image was refused.

## Scope
In: one backend function that checks an image and stores it with the S-009 adapter.

The limits are DSeller's own safety defaults, chosen by the PO. They are **not** marketplace rules:
- JPEG and PNG only
- At most 10 MB (10,000,000 bytes) per file
- At most 40 million pixels

Marketplace image rules come from the templates (E02) and belong to the check engine (E13).

Out: an upload endpoint or screen (E11; an open endpoint before login would let anyone fill the
storage), removing EXIF data and re-encoding (E11), other formats, resizing, number of images per product,
storage limits per shop.

Condition for E11: no link to a stored image is given out before re-encoding and EXIF removal exist.

## Acceptance criteria
- AC1: A valid JPEG and a valid PNG within the limits are stored, and the caller gets the storage key,
  type, width, height and size in bytes.
- AC2: A file of exactly 10,000,000 bytes is accepted by the size check. A larger file is
  refused, and at most 10,000,001 bytes of it are read.
- AC3: An image of more than 40 million pixels is refused before its pixels are decoded.
- AC4: The type comes from the content, not from the file name or the type the sender claims: a text,
  HTML, SVG, GIF or WebP file named `photo.jpg` is refused.
- AC5: An empty file and a file that is cut off halfway are refused.
- AC6: Too large, too many pixels, type not supported, and damaged or empty each give a different stable
  error code that the web app can translate.
- AC7: A refused file leaves nothing in storage.
- AC8: The storage key is random and contains no part of the original file name. Storing the same image
  twice gives two keys.
- AC9: The three limits are defined in one place, with a comment that they are not marketplace rules.
- AC10: One server decodes at most two images at the same time. A further image waits for its turn and is
  not refused for this reason; cancelling its request ends the wait.
- AC11: If storage fails, the caller gets no storage key, and can tell this error apart from a refused
  image.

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

- Round 1, SA to PO: asked to clarify AC2, add AC10 and AC11, and allow no image link before re-encoding exists.
- Round 2, PO to SA: accepted; AC10 is per server, and a third image waits instead of being refused.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
