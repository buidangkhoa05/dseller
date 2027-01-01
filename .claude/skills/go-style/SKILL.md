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
