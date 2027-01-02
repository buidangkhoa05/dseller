---
type: Story
title: "S-010: unsafe or oversized images are refused"
description: Only real JPEG and PNG images within safe limits reach storage, and each refusal has a clear reason.
tags: [delivery, e01]
status: draft
x-dseller-state: done
x-dseller-epic: E01
x-dseller-depends-on: [S-009]
x-dseller-branch: "story/s-010-image-upload-limits"
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T11:02:26Z" }
---

# S-010: unsafe or oversized images are refused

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
A wrong, damaged or hostile file cannot fill the storage or stop the server, and the seller can be told
exactly why an image was refused.

## Scope
In:
- One backend function that checks an image and stores it with the S-009 adapter
- A small change to the server start, added after B1: the server process limits its own memory, so that checking images fits into the
  2.5 GB planned for each process. It works as soon as it is released, also before E11

The limits are DSeller's own safety defaults, chosen by the PO. They are **not** marketplace rules:
- JPEG and PNG only
- At most 10 MB (10,000,000 bytes) per file
- At most 40 million pixels

Marketplace image rules come from the templates (E02) and belong to the check engine (E13).

Out: an upload endpoint or screen (E11; an open endpoint before login would let anyone fill the
storage), removing EXIF data and re-encoding (E11), other formats, resizing, number of images per product,
storage limits per shop.

Conditions for E11:
- No link to a stored image is given out before re-encoding and EXIF removal exist.
- No running server accepts uploads before it has the memory named under Risks, or decodes only one image at a time.

Known limits, accepted by the PO because nobody sees a stored image before E11:
- A damaged JPEG that still decodes is stored. So are animated PNG, CMYK, and files with extra data after the image.
- A few rare but valid kinds of JPEG are refused. The seller can save the image again as an ordinary JPEG or PNG.

What E11 must do about them is in the [notes for later epics](../planning/E01.md#notes-for-later-epics).

## Acceptance criteria
- AC1: A valid JPEG and a valid PNG within the limits are stored, and the caller gets the storage key,
  type, width, height and size in bytes. Width and height are those stored in the file, without the EXIF rotation.
- AC2: A file of exactly 10,000,000 bytes is accepted by the size check. A larger file is
  refused, and at most 10,000,001 bytes of it are read.
- AC3: An image of more than 40 million pixels is refused before its pixels are decoded.
- AC4: The type comes from the content, not from the file name or the type the sender claims: a text,
  HTML, SVG, GIF or WebP file named `photo.jpg` is refused.
- AC5: An empty file and a file that is cut off halfway are refused.
- AC6: Too large, too many pixels, type not supported, and damaged or empty each give a different stable
  error code that the web app can translate. "Type not supported" also covers a rare kind of JPEG or PNG that DSeller
  cannot read, and a PNG whose header claims 2^60 pixels or more. An image without a width or height counts as damaged.
  A file with several problems gets the code of the first check that fails, in this order: size in bytes, type, header,
  number of pixels, complete decoding.
- AC7: A refused file leaves nothing in storage: nothing is sent to storage before all checks have passed.
- AC8: The storage key is random and contains no part of the original file name. Storing the same image
  twice gives two keys.
- AC9: The three limits are defined in one place, with a comment that they are not marketplace rules.
- AC10: One server decodes at most two images at the same time. A further image waits for its turn and is
  not refused for this reason; cancelling its request ends the wait. Receiving the file and saving it to
  storage do not use a turn.
- AC11: If storage fails, or the file cannot be read from the sender, the caller gets no storage key, and can
  tell these two errors apart from each other and from a refused image. After a storage failure the file may
  still be in storage (S-009).
- AC12: Decoding an image is stopped after 15 seconds, counted from the start of its turn. The caller gets an error that is
  neither a refusal nor a storage failure, nothing is stored, and the next image gets its turn. The decoder can
  only be stopped when it reads on, so with one CPU per image the turn may end up to 3 seconds late.
- AC13 (added after B1): The server sets a memory limit for its own process when it starts, and keeps one that is already set. With that
  limit, a process that checks the heaviest images of different kinds and sizes, two at once, with 20 more uploads of 10 MB waiting, stays
  below 2,500,000,000 bytes and is not stopped in a container of that size.

## Technical design
A package inside the catalog module, `internal/modules/catalog/internal/images`, reads the upload, checks it and saves the unchanged bytes with the S-009 adapter.
It uses only Go's own `image/jpeg` and `image/png`.

**Why the catalog module:** it owns product images and, from E11 on, the table with their keys. Inside its `internal/` folder no other module can use the package. E11 builds it in the
catalog's constructor; until then only its tests call it. `platform` is for code without business meaning, and these limits are product rules of DSeller.

**What the SA tried** on 2027-01-02 with a prototype outside the repository, with Go 1.26.12 in containers with limited memory. Each image in the first table has 8000 x 5000 = 40 million pixels and was built by code.
In this story 1 GB is 1,000,000,000 bytes.

| Image | File | Time, 4 CPUs | Peak memory: one | Two at once, 3 rounds | The same with `runtime.GC()` |
|---|---|---|---|---|---|
| JPEG, ordinary | 9.6 MB | 0.5 s | 0.20 GB | 0.26 GB | 0.20 GB |
| PNG, 8-bit with transparency | 156 KB | 0.2 s | 0.16 GB | 0.65 GB | not measured |
| PNG, 16-bit with transparency, interlaced | 311 KB | 1.1 s | 0.65 GB | 1.9 GB | 1.3 GB |
| JPEG, progressive, full colour | 235 KB | 1.4 s | 0.60 GB | 2.4 GB | 1.2 GB |
| JPEG, progressive, CMYK | 313 KB | 2.2 s (4.9 s with half a CPU) | **0.97 GB** | **3.2 GB** | **1.9 GB** |

- **A JPEG of 200 KB kept one CPU busy for 49 seconds.** It is progressive, with thousands of tiny scans that each visit the whole image. At 10 MB it would take about 40 minutes (calculated). Two such files would block
  all images, and the pixel limit does not help.
- **Go's JPEG decoder reads 4096 bytes at a time, which is too much for the time limit.** QA found scans that cost more per byte. With them, 40 million pixels and one CPU per image, one read was followed by up to 5.7 s of work.
  With at most 512 bytes per read it was 0.4 s, for 5 shapes and colour kinds of such a JPEG, and 0.1 s for the slowest PNGs. In the worst case, a limit just after the last read with two images at once, the turn was free after 1.6 s instead of 4.6 s.
  Small reads cost ordinary images nothing that could be measured: 0.51 s for the 9.6 MB JPEG and 26 ms for one of 1200 x 1200, both ways.
- `testing/synctest` works with this code, also with `-race`: the real 15 seconds and a queue of six images for 42 seconds were tested with a fake clock in 13 ms.
- Of 91 JPEG files in a public collection of camera photos, the decoder read 90. The other one is named `corrupted.jpg`. One of the 90 is larger than 10 MB, so `Upload` accepts 89. All 162 valid files of PngSuite were accepted; its 14 broken ones were refused.
- Cut off at every possible byte, a small JPEG, a progressive JPEG and a PNG were refused every time.
- One changed byte: always found in a PNG. In a small JPEG, 711 of 833 such changes were **not** found.
- Made with common tools and accepted: CMYK, RGB, progressive and restart markers, 16-bit and palette PNG, extra data after the end.
  Refused: arithmetic, lossless and 12-bit JPEG, unusual colour sampling, and files without their last marker.
- `govulncheck` found nothing in the prototype. The Go vulnerability database has no entry for the packages `image/...`, `compress/flate` or `compress/zlib`. 1.26.12 is the newest 1.26.

Not tried: real photos from sellers, memory outside Linux containers, saving to the real storage (S-009 tested it).

| File in `.../images/` | Content |
|---|---|
| `limits.go` | The three limits of AC9: the accepted formats, `maxBytes`, `maxPixels`, with the comment that they are not marketplace rules |
| `refusal.go` | `Refusal` and its four codes |
| `uploader.go` | `Uploader`, `Image`, `ErrStorage`, `Upload`, reading and saving |
| `check.go` | Type, header and number of pixels |
| `decode.go` | Complete decoding with the small reads and the time limit |
| `turns.go` | At most two at a time |

Outside the package, `cmd/server` sets a memory limit for the whole process, see [Memory](#memory).

**Pattern:** none beyond a small interface for storage, defined here as S-009 planned. The two formats are a short list of values: content type, first bytes, and Go's two functions for the header and the image.
Do not use `image.Decode`: it accepts every format that any package in the program has registered.

### Types
```go
type Image struct {
	Key           string
	ContentType   string // "image/jpeg" or "image/png"
	Width, Height int    // as stored; EXIF rotation is not applied
	Size          int    // bytes
}

type fileSaver interface {
	Save(ctx context.Context, key string, file storage.File) error
}

// One per server: the limit of two images at a time counts per Uploader.
func New(files fileSaver) *Uploader

func (u *Uploader) Upload(ctx context.Context, content io.Reader) (Image, error)
```
`Upload` takes no file name and no claimed type, so neither can have an effect (AC4, AC8).

### Steps
1. **Read** with `io.ReadAll(io.LimitReader(content, maxBytes+1))`. Look at the length first: more than `maxBytes` is too large, also when an error came with the last byte (AC2). Only then look at the error: every one is a failed read,
   also `io.ErrUnexpectedEOF`, and the content is not checked. The caller closes the reader and makes sure that it ends: Go cannot interrupt a `Read`. An HTTP body ends with its connection.
2. **Type:** the content must start with `FF D8 FF` or the 8 bytes of the PNG signature. An empty file is damaged; anything else is not supported.
3. **Header** with `DecodeConfig`, which reads no pixels. Width or height below 1 is damaged: Go accepts a JPEG with height 0. The pixel count uses `int64`. The largest PNG sides are 2^31-1, so it cannot overflow.
4. **Wait for a turn,** a channel with room for two, until the context ends. Check the context first: `select` picks at random when both are ready. Go serves waiting goroutines in order, but does not promise it.
5. **Decode** everything and throw the pixels away. Call `runtime.GC()`, then give the turn back with `defer`.
6. **Save** the original bytes under `catalog/images/` + `strings.ToLower(rand.Text())`, at least 128 random bits, with the content type from step 2.

**The first step that fails decides the error** (EC23). Steps 2 and 3 do not look at the context, so a refusal is the same whether or not a turn is free or the request still exists.

Only step 5 is inside the turn, so a slow sender or slow storage never holds one, and wrong types or sizes are refused without waiting. Nothing is saved before all checks have passed (AC7).

### Decoding
- **Why decode everything:** the header alone does not show a file that was cut off.
- **What it does not find:** most changed bytes in a JPEG, which has no checksums; a progressive JPEG that lacks scans but has its end marker; anything after the end of the image, such as a ZIP or HTML file; later frames of an
  animated PNG, which is accepted. All of this is stored unchanged. Re-encoding in E11 removes it, which is why no link may exist before.
- Compressed PNG texts and colour profiles are skipped, not unpacked. Pixel data that unpacks to more than the header says is refused as soon as the image is full.
- **Time limit: 15 seconds,** counted from the start of the turn. A small reader around the content checks the context before each read and returns its error, so the limit and a cancelled request both end the decoding.
  **It gives the decoder at most 512 bytes per read,** because work between two reads cannot be interrupted. A comment says why. With one CPU per image the turn was free at most 1.6 s late, and AC12 allows 3.
- **After decoding, look at the contexts first,** whatever the decoder returned: the caller's, then the one with the limit. PNG hides the cause of an error, and a decode that succeeded too late does not count (EC32).
- **`runtime.GC()`** frees the pixels of an image before the next one gets the turn. It does not limit the memory of the process, see [Memory](#memory).
- **No `recover`.** Decoding runs in the caller's goroutine, and the HTTP server and the job runner already catch and log panics. `defer` frees the turn. Running out of memory cannot be caught, see Risks.

### Memory
Go's memory limit keeps the whole server process near **2,200,000,000 bytes (2.2 GB)**, and each process gets **2.5 GB**. The rest is for memory that Go does not count and for short peaks.

- `cmd/server` calls `debug.SetMemoryLimit` when it starts, unless a limit is already set through the variable `GOMEMLIMIT`. So nobody can forget it when deploying, and hosting can still change it.
  `GOMEMLIMIT=off` does not switch it off, because Go reports that like no limit. A very high value does, such as `1TiB`.
- **Why a limit for the process (B1).** `runtime.GC()` frees memory, but Go keeps it, and it may not fit the next image. And other uploads leave garbage while an image is decoded, which Go collects late because it lets the memory double first.
  Near the limit Go collects earlier and gives free memory back to the system.
- **It is a target, not a wall.** What is really in use can go over it: two of the worst images (1.9 GB) and more than about 20 uploads of 10 MB. Go then spends more time on collecting, and the process grows.

**Measured** on 2027-01-02 with the built package on 2 CPUs, highest memory of the process. Each row is the highest of its runs:

| Work | `runtime.GC()`, no limit | `debug.FreeOSMemory()`, no limit | `runtime.GC()` and limit 2.2 GB |
|---|---|---|---|
| Two at once, 11 different images | 2.47 GB (QA) | 1.93 GB | **2.18 GB** (6 runs) |
| The same with 20 more uploads waiting | 2.56 GB (QA) | 2.32 GB | **2.20 GB** (6 runs); one kind of image 2.23 GB |
| Two slow images, and 10 other uploads of 10 MB a second that are refused | not measured | **3.16 GB** | **2.15 GB**, also with 30 a second |
| Time for 16 heavy images | 8.3 to 9.3 s | 16.7 to 19.4 s | 8.4 to 10.0 s |
| JPEG of 1200 x 1200, one at a time | 27 ms | 29 ms | 26 ms |
| Turn free after the context ended just after the last read (EC30) | 1.3 s (QA: 1.85 s) | 1.8 s | 2.1 s |

- **The cause of B1 is proven.** At its highest moment the process held 2.15 GB, of which 0.93 GB were objects and **1.21 GB free memory that Go had not given back**. With `debug.FreeOSMemory()` or the limit this part shrinks when the next image needs room.
- The runs with the limit passed in a container with exactly 2,500,000,000 bytes, and nothing was killed.

### Errors
| Result | Error | For E11 |
|---|---|---|
| Too large | `Refusal` `image_too_large` | The seller must choose another file |
| Too many pixels | `image_too_many_pixels` | |
| Not JPEG or PNG, or a kind that Go cannot read (its `UnsupportedError`) | `image_type_not_supported` | The text should say: save it as an ordinary JPEG or PNG |
| Empty, cut off, broken, no width or height | `image_damaged` | |
| Storage failed, or the request was cancelled during the save | wraps both `ErrStorage` and the cause, such as `context.Canceled` | Try again later |
| The sender's data could not be read, the request was cancelled before the save, or decoding took over 15 s | wraps the cause, neither `Refusal` nor `ErrStorage` | General error |

- `type Refusal string` has the method `Error`, so callers use `errors.Is(err, images.Damaged)`, or `errors.AsType[images.Refusal](err)` to get the code. Go's own message is added as text (`%v`), for the log only.
  It is not wrapped, or a cut file would match `io.ErrUnexpectedEOF`, as a broken upload does (EC26).
- Every error comes with an empty `Image`, so without a key. After `ErrStorage` the file may still be in storage, as S-009 explains. It is not a refused file. That is also why a cancelled save is
  `ErrStorage`: a caller must not conclude that nothing was stored. One that wants to know whether its request was cancelled checks its own context.
- The time limit wraps `context.DeadlineExceeded`, with a message that names the limit.
- The 15 seconds are not a refusal: the worst valid image took 4.9 s alone with half a CPU, so two at once need about 10 s (calculated), and an honest seller meets the limit only when the server is overloaded.
- **The contract does not change yet.** It describes endpoints, and there is none. The codes fit `error.code` and the form of `unavailable`. E11 adds them to its endpoint, and adds the texts in both languages to `messageKeyFor`.
  A test fixes the four strings.

### Tests
- **Test images are built by code;** no image file is added. Go's encoders make small images. A helper writes PNG chunks with correct checksums, so that any header, padding to exactly 10,000,000 bytes, and 40 million pixels are possible from
  a few KB. A second helper writes the progressive JPEG with many scans. GIF, WebP, SVG and HTML need only their first bytes.
- Exactly 40 million pixels uses an 8-bit grey PNG: 0.7 s and 0.14 GB with `-race`. The heaviest kinds are **not** part of `pnpm test`, because `-race` multiplies their memory. QA runs them alone in a container with a memory limit.
- **Time and turns are tested with `testing/synctest`,** which has a fake clock, so the real 15 seconds stay a constant that no test can change. `export_test.go` replaces only the field
  `decode func(format, io.Reader) error` of `Uploader`. It gets the reader that already has the limit, so the real reader, limit and turns stay under test. Create the `Uploader` and its contexts inside the bubble.
  - The clock moves only while every goroutine waits, never while one computes. So the replaced function sleeps, or sleeps in short steps with an empty read after each until the reader gives an error, and can then call the real one, which shows that the real decoder's error is understood.
  - Never let a sleep end exactly at a limit: which one comes first is then random. Use 1 ns less and 1 ns more.
  - Stopping the real decoder in the middle needs real time: a JPEG with many scans and far fewer pixels, cancelled after about 0.1 s. QA measures the real 15 s with 40 million pixels.
  - Real storage does not work inside a bubble. The integration test runs outside.
- Most tests use a fake `fileSaver`. One integration test saves a JPEG and a PNG to real storage and reads them back.

**Refused:** checking only headers (misses cut files); our own PNG or JPEG checker without pixels in memory (more security-critical code of our own); another image library (Go's is enough, and `libvips` needs C code);
counting JPEG scans (covers only one attack; the time limit covers all); `debug.FreeOSMemory()` after each image (heavy images take twice as long, and the garbage of other uploads still grows to 3.2 GB); `GOMEMLIMIT` only in the hosting settings (easy to forget); only planning more memory (without a limit there is no highest value to plan for); a queue limit (AC10 says an image is not refused for waiting).

**Risks:**
- **Memory of the server.** Two of the worst images need 1.9 GB together, plus what the rest of the server uses. A server with less can be stopped by two small files. Until hosting is chosen nothing calls this code. Plan 2.5 GB for each
  server process, with at most 20 more uploads waiting, or set the number of turns to 1, which halves the 1.9 GB. A lower memory limit does not help: it cannot remove what is in use. An old and a new server that overlap on one machine need it twice.
- **The header check runs outside the turns and cannot be stopped.** The 10 MB bound it: the worst file found, a palette PNG of empty chunks, takes 0.6 s, a JPEG under 0.05 s. With 20 such files at once on 2 CPUs the last was done after 11 s, while other
  work went on and was 45 ms late at most. So it slows a server but does not block it.
- **Waiting uploads** hold 10 MB or somewhat more each, without a limit on their number. E11 limits uploads per shop and per server.
- **Repeated slow images** can hold both turns for 15 s each. E11 needs login and a rate limit before the endpoint opens.
- Go refuses a few valid kinds of JPEG that browsers may show. The seller can save the image again.

### Tasks
- [x] T1: limits, refusals, reading, type and header check, with the test image helpers (AC2 to AC4, AC6, AC9)
- [x] T2: complete decoding with the small reader, cancelling and the time limit (AC5, AC12)
- [x] T3: turns and `runtime.GC()` (AC10)
- [x] T4: key, saving and `ErrStorage`, with the integration test (AC1, AC7, AC8, AC11)
- [x] T5: docs: "Files" in the architecture (what is checked, memory, one `Uploader` per server) and `log.md`
- [x] T6: memory limit of the server process, with the architecture page and the comments in `decode.go` and `turns.go` (B1, AC13, EC19, EC38, EC41)

## Edge cases
Size and reading:
- EC1: exactly 10,000,000 bytes, as a valid image, is stored. One byte more is `image_too_large`, and a counting reader shows 10,000,001 bytes read, also when it could give far more.
- EC2: the reader fails in the middle: its error can be found with `errors.Is`; it is not a `Refusal`, not `ErrStorage`, and nothing is saved.
- EC3: a reader that gives one byte at a time works. While one upload reads slowly, two others are decoded.

Type:
- EC4: empty is `image_damaged`. Text, HTML, SVG, GIF, WebP, and only the first two bytes of a JPEG are `image_type_not_supported`. So is a text or a space in front of a valid image.
- EC5: a PNG is stored as `image/png` and a JPEG as `image/jpeg`. The error and the key never contain text from the file.
- EC6: 12-bit and arithmetic JPEG, and CMYK without the Adobe marker, are `image_type_not_supported`. CMYK with it is stored.

Header and pixels:
- EC7: exactly 40,000,000 pixels are stored. 40,000,001 x 1 and JPEG 65535 x 65535 are `image_too_many_pixels`, also when the file has no
  pixel data, and no turn is used. The JPEG has a JFIF header or a start of scan, see EC24.
- EC8: a PNG with a side of 0 or 2^31, and a JPEG with width or height 0, are `image_damaged`. From 2^60 pixels on, such as 2^31-1 on both sides, Go itself refuses the PNG header: `image_type_not_supported`, without decoding.
- EC9: a PNG header that promises more or fewer pixels than the data has is `image_damaged`. Data that unpacks to hundreds of MB for a 100 x 100 image is refused at once.

Damaged:
- EC10: a JPEG, a progressive JPEG and a PNG cut off at any byte are refused. So is one without only its last marker.
- EC11: a PNG with one changed byte is refused. A JPEG with one may be accepted (a known limit).
- EC12: extra data after the end, a file that is also a ZIP or HTML, and an animated PNG are stored unchanged (a known limit until E11).

Turns:
- EC13: with two images in decoding, a third waits and is then stored. At no moment more than two decode. With many at once all finish.
- EC14: cancelling ends the wait at once, `errors.Is(err, context.Canceled)` is true, no turn is lost and nothing is saved. The same with a context that had ended before the call, and with a deadline.
- EC15: cancelling during decoding ends it at the next read and frees the turn. `context.Canceled` can be found.
- EC16: the JPEG with many scans ends at the time limit, with an error that is neither a `Refusal` nor `ErrStorage`. Nothing is saved, and the next image is then decoded.
- EC17: after a panic in the decoder, and after refused images, both turns are free.
- EC18: two saves that hang in storage do not keep others from being decoded.
- EC19: the heaviest 40 million pixel images, two at once and several times, stay below 2.5 GB, also when different kinds and sizes follow each other. QA measures this
  with the memory limit of the server (`GOMEMLIMIT=2200000000`), in a container with 2,500,000,000 bytes.

Saving:
- EC20: every refusal leaves storage without a call to `Save`.
- EC21: storage fails: `ErrStorage`, the cause can still be found, no `Refusal`, and an empty `Image`. Cancelled during the save: the same, so both `ErrStorage` and
  `context.Canceled` can be found.
- EC22: the same image twice, also at the same time, gives two keys of the form `catalog/images/<26 of a-z, 2-7>`. The stored bytes are the same as those sent.

Added by QA before the build. Numbers marked "measured" come from QA's trial of this design, outside the repository.

Two answers that could both be right:
- EC23: the first step that fails decides. Over 10 MB of text, GIF or anything else is `image_too_large`. A 12-bit or lossless JPEG and a PNG with an unknown colour depth are `image_type_not_supported`,
  also with more than 40 million pixels. Inside the PNG header Go looks at
  the checksum last. So a wrong checksum is `image_damaged`, also with a size such as 100000 x 100000, but `image_type_not_supported` if the header also has a size of 2^60 pixels or more, or a colour depth, compression or filter method that Go does not know.
- EC24: a JPEG of 65535 x 65535 that ends directly after its size is `image_too_many_pixels` only if it has a JFIF header. Without one, Go reads on to the start of the pixel data and the result is `image_damaged`. So the
  JPEG in EC7 has one of the two. A PNG of 2^30 x 2^30, exactly 2^60 pixels, is already `image_type_not_supported`; one row less is `image_too_many_pixels`.
- EC25: a refused file (empty, wrong type, too many pixels) gives its refusal at once while both turns are taken, and also when the context has ended.

Readers:
- EC26: a complete, valid image whose reader gives an error together with the last bytes, or after them, is a failed read. So is `io.ErrUnexpectedEOF`, which Go gives for a broken HTTP upload: it is never `image_damaged`.
  `io.EOF` together with the last bytes, and reads of 0 bytes without an error, are normal.
- EC27: 10,000,001 bytes are `image_too_large`, also when an error comes with the last of them (AC2), and without waiting when the sender then stops sending.
- EC28: a reader that hangs or panics holds no turn: two others are decoded meanwhile.

Headers and content:
- EC29: a JPEG with an EXIF rotation, and one whose EXIF has a preview image of another size, give the width and height of the main image, not rotated.

Time limit and turns:
- EC30: **a JPEG whose scans refine all coefficients** (40 million pixels, 4 colours, 328 KB) ends no more than 3 s after the limit, with one CPU per image, two at once, and also when the limit comes just after the last read.
  Measured: 4.4 to 4.6 s late if the decoder reads 4096 bytes at a time, 1.6 s with the 512 of the design. A test checks that the decoder never gets more than 512 bytes per read.
- EC31: the 15 seconds do not include the wait: an image that waited longer than the limit is still decoded and stored. A test also fixes the real values, 15 seconds and two turns.
- EC32: a valid image whose decoding ends without an error, but after the limit or after cancelling, is not stored and gives the error of EC16 or EC15.
- EC33: when the caller's own deadline comes before the 15 seconds, `context.DeadlineExceeded` can be found, and it is neither a `Refusal` nor `ErrStorage`. A caller that must know whose limit it was checks its own context.
- EC34: a turn becomes free at the same moment as a waiting request is cancelled, many times with `-race`: afterwards two images can still be decoded at once.
  The test spreads the moment over small real delays and logs how often each side won. It fails only when a turn is lost, not when one side never won.
- EC35: two `Uploader`s do not share turns, as two servers do not. Both can save to the same bucket, with different keys.
- EC36: a panic in `Save` reaches the caller and blocks nothing. A time limit of storage itself gives `ErrStorage`, with `context.DeadlineExceeded` also found.

Tests and memory:
- EC37: one test compares a refusal, a failed read, a storage failure and the time limit. The first is only a `Refusal` and the third only `ErrStorage`. The other two are neither, and their cause can be found (AC11, AC12).
- EC38: the worst images of EC19 with 20 more uploads of 10 MB waiting stay below 2.5 GB, the memory planned for the server. Measured in the same way as EC19.
- EC39: the repository gets no photo, and no image file with EXIF or a place. Tests do not compare the exact bytes that Go's encoders make, which can change with a new Go version.
- EC40: with `-race` on 2 CPUs the new package adds at most 30 s to `pnpm test`, and a test that hangs fails by itself long before Go's 10 minutes.
- EC41: while two slow, heavy images hold both turns, other uploads of 10 MB keep coming and are refused, 10 a second. The process stays below 2.5 GB, measured in the same way as EC19. The server sets its limit of 2,200,000,000 bytes
  when it starts, and keeps another limit that is already set.

Not applicable: Vietnamese file names, because the function takes no name; access to another shop's images, because there is no shop before E11.

## Implementation notes

**What changed**
- T1 to T5 are built as designed, in `apps/api/internal/modules/catalog/internal/images`. Nothing calls the package yet.
- One more file than in the design: decoding is in `decode.go`, and `check.go` has only the type and the header.
- The architecture page has a new part "Images" under "Files".
- T6, after B1: `memory.go` in `cmd/server` sets the memory limit as the first step of the start. The behaviour of the images package did not change, only two comments.
- The two optional remarks of the SA's review are done.

**How to run it:** `pnpm test`. Only the image tests, with the containers of `pnpm db:up` and `pnpm storage:up`:
`docker compose run --rm api go test -race -tags integration ./internal/modules/catalog/...`

**Broken on purpose, one at a time in a copy:** 38 changes, such as each limit, the order of the checks, the small reads, the context before and after decoding, the turns, the key and both parts of `ErrStorage`.
- Only one still passes: without `runtime.GC()` no test fails, as the SA expected. A comment there says so.
- A JPEG without a height first passed unnoticed and got a test. Three changes made tests hang; now a test fails by itself, except when the real decoder ignores its limit: that test then needs about 40 s, calculated from 78 s for twice the file.

**Checks**
- `pnpm lint`, `pnpm test`, `pnpm build`, `pnpm test:e2e` (156 tests), `govulncheck`, `gofmt`, the blank-line script and the docs validator passed.
- The package takes 11 s in a whole `pnpm test`, 8 s alone. Every function in it is covered completely.
- Load test with `-race`, `GOMAXPROCS=1`, 12 at a time on 16 CPUs: 48 of 48 runs passed.
- `gofmt -l` on this Windows computer names four older files in `httpserver`, only because Git wrote them with Windows line endings. In the repository they are fine.

**For QA**
- Not tried on the built code: the heaviest images and their memory (EC19, EC38), the late stop (EC30), and the real 15 s with 40 million pixels (EC16). The tests check the 15 s with a fake clock, and stop the real decoder after 0.1 s.
- Not tried: GitHub Actions, real photos, and turns together with slow real storage.
- T6: no test in `pnpm test` measures the memory. I did not repeat EC16, EC19, EC30, EC38 and EC41 with the limit.
- T6: I read the limit out of the memory of the real, running server. `GOMEMLIMIT` was not set: 2,200,000,000. `off`: 2,200,000,000. `3GiB`: 3,221,225,472. `1TiB`: 1,099,511,627,776.
  So `off` does not switch the limit off; the comment and the architecture page say so.
- EC34: the log of `TestTurnIsNotLostWhenTheWaitEnds` shows how often each side won, for example 226 and 74 times.

## SA review
**Approved** on 2027-01-02. Nothing is required.

- **Commit reviewed:** `5cc6585`, all changes since S-009.
- **Required changes and result:** none. The code follows the design, and decoding in a file of its own is better than the design's split.
  - **No way loses a turn:** a turn is given back in one `defer`, after every result and after a panic, and only if it was taken.
  - **After decoding** the caller's context comes first, then the limit, then the decoder's error.
  - **The comment on `Upload`** describes every error correctly, also a request that is cancelled during the save.
  - **The replaced decoder** gets the real limited reader. So the tests check the real reader, limit and turns.
- **What the SA ran,** in containers of its own:
  - All tests of the package with `-race` and real storage passed in 10 s on 2 CPUs, with 100% coverage. Without `-race` they passed 5 times each on 1 and on 2 CPUs. The module import test, `go vet`, `gofmt` on the
    committed files and the blank-line script passed.
  - The 91 camera photos and the 176 files of PngSuite went through the built `Upload`, as the design describes. One photo is over 10 MB and was refused for that.
  - A reader that ignores its context: three tests failed, two of them in under 0.2 s and the one with the real decoder after 43 s.
- **The test that needs about 40 s to fail is acceptable.** It takes 0.25 s when the code is right. It is the only one that stops the real decoder in the middle, and it ends by itself long before Go's 10 minutes, as EC40 asks.
- **Foreign content:** no binary file was added. Every test image comes from code, and the EXIF example holds only a rotation and a built preview.
- **Docs:** the architecture page, the log and the notes in E01 match the code.
- **Optional remarks left open:**
  - In `uploader.go`, `check.go` and `decode.go`, a variable `format` hides the type `format`. Another name for one of them would read better.
  - `TestTurnIsNotLostWhenTheWaitEnds` counts every error of the waiting image as cancelled. Checking for `context.Canceled` would be more exact.
- **Not checked:** the long measurements (EC16, EC19, EC30, EC38), which are for QA, and GitHub Actions.
- **For the owner to look at:** `limits.go`, with DSeller's own limits for images, and the memory under Risks: about 2.5 GB for each server process before any server accepts uploads.

**After QA's first round, B1:** a design gap, not a mistake in the code. The design compared only repeated, equal images, and forgot what other uploads leave behind. The fix is T6: a memory limit for the process, see [Memory](#memory).
`runtime.GC()` and the package stay as they are.

**T6 approved** on 2027-01-02, by reading only the three new commits `61cf14e`, `3228c01` and `3a89be1`. Nothing is required.
- `run` sets the limit as its first step and keeps one that is already set. The tests cover both and a started server, restore the old limit, and do not run in parallel with others.
- Both optional remarks from above are done. They only rename a variable and make one test stricter, so the images package behaves as before.
- The comments, the architecture page and the log match the code, also for `GOMEMLIMIT=off`.
- **Still open:** the memory itself (AC13, EC19, EC38, EC41), and EC16 and EC30 with the limit. QA measures them.

## Test results
(QA) The result of round 2. Memory runs: without `-race`, 2 CPUs, a container of exactly 2,500,000,000 bytes, and `GOMEMLIMIT=2200000000` unless another limit is named.

| ID | Result | Evidence |
|---|---|---|
| AC1 | pass | `TestAcceptedImage`, `TestImageIsSaved`, `TestImageIsReadBackFromStorage` |
| AC2 | pass | `TestLargestImages`, `TestTooManyBytes` |
| AC3 | pass | `TestPNGHeader`, `TestJPEGHeader`, `TestRefusalNeedsNoTurn` |
| AC4 | pass | `TestTypeComesFromTheContent`; `Upload` takes no name and no type |
| AC5 | pass | `TestEmptyFile`, `TestCutFile`; by hand also a colour JPEG and PNG cut at every byte |
| AC6 | pass | `TestRefusalCodes`; EC8, EC23, EC24 |
| AC7 | pass | EC20; by hand 30 uploads at once to real storage, 10 of them cut off: 20 files in the bucket |
| AC8 | pass | EC22 |
| AC9 | pass | Read: all three are in `limits.go`, with the comment |
| AC10 | pass | EC3, EC13, EC14, EC18 |
| AC11 | pass | `TestKindsOfErrors`, `TestReadingFails`; EC21 |
| AC12 | pass | EC16, EC30: at most 1.85 s late in both rounds |
| AC13 | pass | `TestStartedServerLimitsItsMemory`, `TestLimitMemory`; EC19, EC38, EC41. By hand the whole server with its own limit, database, real storage and a trial upload endpoint: 22 uploads of 10 MB at once, 110 in all, twice: all stored, at most 2.21 GB. With `GOMEMLIMIT=1TiB` the same server was killed |
| EC1 | pass | `TestLargestImages`, `TestTooManyBytes` |
| EC2 | pass | `TestReadingFails` |
| EC3 | pass | `TestUnusualReaders`, `TestSlowSenderHoldsNoTurn` |
| EC4 | pass | `TestEmptyFile`, `TestTypeComesFromTheContent` |
| EC5 | pass | `TestImageIsSaved`, `TestRefusalHasNoTextFromTheFile` |
| EC6 | pass | `TestJPEGHeader`, `TestColoursWithFourComponents` |
| EC7 | pass | `TestLargestImages`, `TestPNGHeader`, `TestJPEGHeader`, `TestRefusalNeedsNoTurn` |
| EC8 | pass | `TestPNGHeader`, `TestJPEGHeader`, `TestJPEGWithoutHeight` |
| EC9 | pass | `TestPixelsDoNotFitTheHeader`, `TestDataThatUnpacksToHundredsOfMegabytes` |
| EC10 | pass | `TestCutFile`; by hand in colour |
| EC11 | pass | `TestChangedByteInPNG`; by hand a colour JPEG accepted 1,425 of 1,583 changes (known limit) |
| EC12 | pass | `TestAcceptedWithHiddenContent`, `TestImageIsSaved` for the unchanged bytes |
| EC13 | pass | `TestTwoImagesAreDecodedAtATime` |
| EC14 | pass | `TestCallerStopsWaiting`, `TestContextHadEndedBefore` |
| EC15 | pass | `TestCallerStopsDecoding`, `TestRealDecoderStopsInTheMiddle` |
| EC16 | pass | By hand with the real limit, 40 million pixels, two at once: a file of 200 KB ended after 15.04 and 15.14 s, one of 10 MB after 15.39 s. Not a `Refusal`, not `ErrStorage`, not saved. A good image that waited was then stored |
| EC17 | pass | `TestTurnIsFreeAfterAFailure` |
| EC18 | pass | `TestSlowStorageHoldsNoTurn` |
| EC19 | pass | Round 1: **fail** (B1). Round 2: 7 runs, one with 120 images, 2.09 to **2.19 GB**, never killed |
| EC20 | pass | Every refusal test checks it; fails when saving comes before decoding |
| EC21 | pass | `TestKindsOfErrors`, `TestCallerStopsSaving`; by hand with the real adapter: no server, missing bucket, silent server, cancelled during the save |
| EC22 | pass | `TestSameImageGetsOtherKeys`, `TestImageIsSaved`, `TestImageIsReadBackFromStorage` |
| EC23 | pass | `TestTypeComesFromTheContent`, `TestTooManyBytes`, `TestPNGHeader`, `TestJPEGHeader` |
| EC24 | pass | `TestJPEGHeader`, `TestPNGHeader` |
| EC25 | pass | `TestRefusalNeedsNoTurn` |
| EC26 | pass | `TestReadingFails`, `TestUnusualReaders`; by hand a real HTTP upload that broke off |
| EC27 | pass | `TestTooManyBytes` |
| EC28 | pass | `TestSlowSenderHoldsNoTurn`, `TestBrokenSenderHoldsNoTurn` |
| EC29 | pass | `TestAcceptedImage` |
| EC30 | pass | By hand, two at once, context ended just after the last read: free after 1.55 s (CMYK), 1.15 s (YCCK), 1.23 s (very wide), 0.5 s (three colours). With 20 more uploads in memory: 1.58 s at most. Round 1: 1.85 s. `TestDecoderReadsLittleAtATime` |
| EC31 | pass | `TestTwoImagesAreDecodedAtATime`, `TestDecodingJustInTime`, `TestDecodingTakesTooLong` |
| EC32 | pass | `TestDecodingTakesTooLong`, `TestCallerStopsDecoding` |
| EC33 | pass | `TestCallerStopsDecoding`, `TestCallerStopsWaiting` |
| EC34 | pass | `TestTurnIsNotLostWhenTheWaitEnds` with `-race`: 215 turns, 85 cancelled |
| EC35 | pass | `TestUploadersShareNoTurns`, `TestSameImageGetsOtherKeys`; by hand two with one real bucket |
| EC36 | pass | `TestPanicInStorage`, `TestKindsOfErrors` |
| EC37 | pass | `TestKindsOfErrors` |
| EC38 | pass | Round 1: **fail** (B1). Round 2: 7 runs, each **2.19 GB**, never killed |
| EC39 | pass | No binary file added; the test images come from code |
| EC40 | pass | GitHub Actions 6.2 s (run 53284736659); locally 10.4 s in a whole `pnpm test` |
| EC41 | pass | 10 refused uploads a second: 2.13 and **2.15 GB**; 30 a second: 2.14 GB. The server's limit: see AC13 |

- **Verdict: pass.** Round 2 tested at `976302b`; the code is that of `3228c01`. Round 1, at `8358231`, failed because of B1. Results without a new value are from round 1: after it, only names and comments changed in the images package, and its tests passed again.
- **Other mixes tried in round 2,** two of the heaviest images in turn all the time and 20 other uploads of 10 MB: arriving slowly 2.20 GB, arriving slowly and refused 2.20 GB, waiting for slow storage 1.38 GB, ordinary 40 million pixel
  photos 1.00 GB, and small photos 1.83 GB. None was killed.
- **The new mark of 2.5 GB in EC19:** QA does not object. It is what the process gets, and EC19 stayed below the old 2.2 GB, too.
- **Checks:** in both rounds `pnpm lint`, `pnpm test` (the last time without earlier Go results) and `pnpm build` passed in a Compose project of QA's own. CI passed, with the browser tests (156).
- **Broken on purpose in a copy, 38 changes,** 3 of them at the memory limit: the tests noticed all of them. Removing `runtime.GC()` is not among them: no test guards the memory, as agreed.
- **Real files:** 91 camera photos and 176 files of PngSuite gave the same results as in the SA's review.
- **GB here are 1,000,000,000 bytes,** of the process itself. The design's "2.25 GB" was 2,254,464 KiB, which is 2.31 GB.
- **Not tested:** less than one CPU per image, a server busy with jobs and other requests, more than 20 waiting uploads, and memory outside Linux containers.

## Bugs
(QA)

| ID | Severity | Steps, expected, actual | State |
|---|---|---|---|
| B1 | major | **Images of different sizes need more memory than planned.** Steps: without `-race`, on 2 CPUs, two uploads at once, each taking valid images at random from 11 files: progressive CMYK JPEGs from 2000 x 18000 to 8000 x 5000, one with three colours, and 16-bit PNGs. Repeat with 20 more uploads of 10 MB waiting. Expected: below 2.2 GB (EC19) and 2.5 GB (EC38). Actual: 2.14 to 2.47 GB in four runs, and 2.51 to 2.56 GB in three. About 0.02 GB of this are the test files. With a limit of 2,500 MiB, 1 of 2 runs with waiting uploads was killed. Likely cause: `runtime.GC()` frees memory but does not give it back, and the next image does not fit into the gaps. Tried in a copy: `debug.FreeOSMemory()` instead gave 1.91 GB and 2.07 to 2.22 GB, but the same work took about twice as long. **Fixed by** the memory limit of the server (`3228c01`); round 2: at most 2.19 GB in 14 runs, in a smaller container, never killed. | fixed |

## PO acceptance
**Accepted.** QA's results give evidence for each of AC1 to AC13. The PO read the results, the code of the checks and of the memory limit, and the tests named for AC2, AC6, AC8, AC11 and part of AC13, and ran no tests.

- **Hostile images (AC12):** with the real limit, decoding ended after at most 15.39 s. In the worst case, the turn was free 1.85 s after the stop; 3 s are allowed.
- **Memory (AC13):** at most 2.19 GB in the 14 runs of EC19 and EC38, and 2.21 GB for a whole server with a trial upload endpoint; 2.5 GB are allowed. Without an effective limit the same server was killed, so B1 was real and the limit fixes it.
- **Without an automated test, accepted:** the memory, and the real 15 seconds with the heaviest images. They need too much memory or time for `pnpm test`, so QA measured them by hand.
  A later change to the decoding, the turns or the memory limit needs these measurements again.
- **Not tested, and accepted:** less than one CPU per image, a server busy with other work, and more than 20 waiting uploads. Nothing calls this code yet; the [notes for later epics](../planning/E01.md#notes-for-later-epics) cover them for E11 and E17.
- **Nothing changes for sellers yet:** they can upload images only from E11 on. Only the memory limit of the server works from now on.

The acceptance covers the code of `3228c01`, which QA tested at `976302b`. The lead's repeat of the checks must still pass.

## Discussion

- Round 1, SA to PO: asked to clarify AC2, add AC10 and AC11, and allow no image link before re-encoding exists.
- Round 2, PO to SA: accepted; AC10 is per server, and a third image waits instead of being refused.
- Round 2, SA to PO: scope and criteria confirmed; a design is needed before building.
- Design round 1, SA to PO: the scope holds. A 200 KB JPEG can keep the server busy for 49 seconds, so the SA proposes AC12, a time limit of 15 seconds for decoding, and more exact wording for AC6, AC10 and AC11.
- Design round 1, PO to SA: agreed, all four proposals and the known limits accepted. AC12 also says that nothing is stored and how late the stop may be. AC1 names the missing
  EXIF rotation, AC6 the PNG of EC8, and AC7 that saving comes after all checks. The memory needed is now a condition for the first server that accepts uploads.
- Design round 1, QA to SA and PO: EC23 to EC40 added. Settle before the build: EC30 (with the designed reader the stop comes 4.4 s late, AC12 allows 3), EC27 (too large or failed read), EC7 with EC24 (which code a JPEG without pixel
  data gives), and EC21 (cancelled during the save: `ErrStorage` or not).
- Design round 2, SA to QA and PO: all four points settled. The decoder gets at most 512 bytes per read (1.6 s late at worst, so AC12 stays), the length is checked before the read error, EC7 names its JPEG, and a
  cancelled save gives both errors. Time is tested with `testing/synctest`. Open for the PO, not blocking: "2^60 pixels or more" in AC6.
- Design round 2, PO to SA and QA: agreed. AC6 now says "2^60 pixels or more", gives the order of the codes as in EC23, and counts an image without width or height as damaged (EC8). The changed design fits all criteria.
- Design round 2, QA to SA and PO: agreed, by reading the changed text. G1 to G4 (EC30, EC27, EC7 with EC24, EC21) are settled and nothing blocks the build. QA measures EC30 and the real 15 seconds again on the built code.
- Build round 1, Dev to SA: one sentence of EC23 does not match Go's PNG decoder; three smaller questions on the header check, the test seam and the steps between T1 and T4.
- Build round 1, SA to Dev: approach confirmed. EC23 follows Go's order inside the PNG header, which fits AC6; the header check stays outside the turns; the test seam and the steps between the tasks are as Dev proposed. No criterion changes.
- Build round 2, Dev to SA: T1 to T5 built in 10 commits, no difference in behaviour from the design.
- Build round 2, SA to Dev and QA: code approved without required changes, two optional remarks. QA measures EC16, EC19, EC30 and EC38 on the built code.
- Test round 1, QA to SA and PO: AC1 to AC12 pass, EC19 and EC38 fail. Images of different sizes need up to 2.47 GB, and 2.56 GB with 20 uploads waiting, so the planned 2.5 GB are not enough (B1).
- Test round 1, SA to Dev, QA and PO: B1 is a design gap, and its cause is proven: Go keeps freed memory. The server process gets a memory limit of 2.2 GB (T6). The 2.5 GB for each process stay. EC19 now has the same limit of 2.5 GB, and EC41 is new.
- Test round 1, PO to SA and QA: both points agreed. The memory limit at the server start is in the scope. 2.5 GB for each process is what the PO agreed to before the build; the 2.2 GB of EC19 was a mark in the design for the images alone.
  The change does not turn B1 into a pass: EC38 had 2.5 GB from the start, and the code of round 1 failed it. The new AC13 fixes the 2.5 GB as a criterion. The failed results of round 1 stay on record.
- Test round 1, SA to Dev and QA: T6 approved without changes. QA measures AC13, EC16, EC19, EC30, EC38 and EC41 with the limit.
- Test round 2, QA to SA and PO: passed. B1 is fixed: at most 2.21 GB, also in a whole server that uses its own limit. Without the limit that server was killed. QA does not object to the 2.5 GB in EC19.
- Acceptance, PO: accepted. The epic plan has a new note for E17 on processors, and the memory note for E11 says what is still to be measured.
