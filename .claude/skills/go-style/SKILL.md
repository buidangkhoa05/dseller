---
name: go-style
description: Go readability and naming rules for DSeller. Use when writing, reviewing or refactoring any Go code in apps/api.
---

# Go style

- One function, one job. Keep functions and files short; one main type per file.
- At most 4 parameters; beyond that use a struct. `ctx context.Context` comes first.
- Handle errors and edge cases first and return early; keep the normal path unindented.
- Package names: one lowercase word, no `util`, `common` or `helpers`.
- No stutter (`pricing.Calculator`, not `pricing.PricingCalculator`), no `Get` prefix on getters.
- Acronyms keep one case: `SKU`, `ID`, `URL`. One-method interfaces end in `-er`.
- Short names for short scopes, descriptive names for package-level things.
- Unexport by default. Order a file: constants, types, constructor, methods, helpers.
- Comments say why, not what. Exported names have doc comments.
- Standard library first (`slices`, `maps`, `log/slog`). A little copying beats a new dependency.
- No reflection or early abstraction; extract once the pattern is real.
- Format with `gofmt`.

## Shared logic: no duplicates

- Write each piece of logic once. Before adding a function, search for one that already does it.
- When the same logic is needed a second time, move it into a shared function, or a type (struct
  with methods) if it carries state or settings. This goes before the two rules on copying and
  early abstraction above, which are about dependencies and guessed future needs.
- Put it where its users can reach it: the same package first; the owning module's public package
  if other modules need it; `platform/` only for technical code with no business meaning.
- Name the helper and its package for what they do (`httpserver.WriteError`, a `money` package),
  never `util`, `common` or `helpers`.
- Code that only looks alike but changes for different reasons (two marketplaces' rules) stays
  separate.
- Tests follow the same rule: repeated setup becomes a helper that calls `t.Helper()`.

## Layout: blank lines

Code reads in paragraphs: one blank line between steps, none inside a step. `gofmt` does not do
this, so check it when writing and reviewing.

- A step is a statement with what belongs to it: its error check, its `defer`, the lines that use
  its result straight away. Do not separate these.
- Put a blank line after every closing `}` or `)` of a multi-line statement: `if`, `for`, `switch`,
  `select`, and also multi-line values and calls (a test table, a struct literal, a wrapped call).
  The only exception is its own `defer` or `t.Cleanup`.
- Put a blank line before the final `return` of a function, unless the body is only a few lines.
- Separate setup, action and result, also in tests (arrange, act, assert).
- No blank line right after `{` or right before `}`, and never two in a row.

```go
cfg, err := config.Load(getenv)
if err != nil {
    return fmt.Errorf("load config: %w", err)
}

pool, err := database.Open(ctx, cfg.DatabaseURL)
if err != nil {
    return err
}
defer pool.Close()

server := newServer(cfg.Addr, httpserver.New(logger, pool))

return serve(ctx, logger, server)
```

Before committing Go code, run this from the repository root and fix every line it prints. It
covers the closing-brace rule only; check the others by reading the diff.

```bash
python .claude/skills/go-style/scripts/check_blank_lines.py
```

Missed in review before (pull request 1): no blank line between the end of a test table and the
`for` that runs it.

```go
tests := map[string]string{
    "empty": "",
}

for name, input := range tests {
```

## Readability

- A function that does not fit on a screen (about 40 lines) gets split by step, each part named for
  what it does.
- At most two levels of nesting. Use early returns, `continue` or a helper.
- Name magic values: timeouts, limits and repeated strings are constants.
- Move a closure longer than about 10 lines to a named function or method.
- Name a complex condition in a variable or function (`isRetryable`), not in a comment.
- Break long lines (about 100 characters) one argument or field per line.
- Use field names in struct literals from other packages, and in any with more than two fields.
- Name booleans as statements (`isDraft`, `hasImages`); avoid `bool` parameters that make a call
  unreadable, such as `publish(p, true, false)`.
