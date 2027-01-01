---
name: go-errors
description: Go error handling, context, concurrency and common traps. Use when writing request handling, background jobs, goroutines or anything that returns errors, and when debugging a panic.
---

# Errors, context and safety

## Errors
- Check every error. Wrap with context: `fmt.Errorf("load product %s: %w", id, err)`.
- Messages are lowercase, without final punctuation.
- Match with `errors.Is` and `errors.As`. Sentinels for expected cases, types to carry data.
- Log an error or return it, not both. Log with `slog`.
- Users get a clear message and what to fix; internal details stay in logs.

## Context
- Pass the request context through handler, service, database and storage.
- Never store it in a struct or pass nil. Call `cancel` on every path.
- Work that must outlive a request uses `context.WithoutCancel`.

## Concurrency and traps
- Every goroutine has a known way to stop. Protect shared state.
- Writing to a nil map panics. Use comma-ok type assertions.
- `append` can share the backing array; return copies of internal slices and maps.
- `defer` in a loop runs at function end. Integer conversions can truncate.
- Do not use floats for money; use whole dong as `int64`.
