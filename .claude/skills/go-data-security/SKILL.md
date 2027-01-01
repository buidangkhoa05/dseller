---
name: go-data-security
description: PostgreSQL access and security rules for DSeller. Use when writing queries, migrations, file uploads, authentication or any code that handles outside input.
---

# Data and security

## PostgreSQL
- Write SQL explicitly, no ORM. Always use placeholders, never string concatenation.
- Pass the context to every call. `defer rows.Close()`, and check `rows.Err()`.
- Handle "no rows" separately from real errors.
- Related writes go in one transaction. Configure pool limits.
- Each module owns its schema; no cross-module joins.
- Schema changes are migration files run by a tool, reviewed before they are applied.

## Security
- Treat uploads, spreadsheets, HTTP input and marketplace files as untrusted.
- Validate at the boundary: size, type, row count. Never build paths from file names.
- Limit decompressed size of `.xlsx` files, and escape exported cells starting with `= + - @`.
- Secrets come from the environment, never from the repository.
- The image bucket stays private; hand out short-lived links.
- Use `crypto/rand` for tokens and a slow hash (argon2id or bcrypt) for passwords.
- Check new dependencies with `govulncheck`.
