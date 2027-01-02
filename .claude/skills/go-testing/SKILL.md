---
name: go-testing
description: Testing and lint rules for DSeller's Go code. Use when writing tests, fixing a bug, or checking code quality before a commit.
---

# Testing and quality

- Write the failing test first for a feature or bug fix.
- Table-driven tests with named cases run by `t.Run`; test files are named after the source file.
- Test behaviour through the public API, not internals. Tests do not depend on order.
- Fake small interfaces. Use the standard library, with testify only if it reads better.
- Tests needing PostgreSQL or storage use `//go:build integration`.
- Run in the container, not on the host (Windows Smart App Control), from the repository root:
  `node scripts/compose.cjs run --rm api go test ./...` and
  `node scripts/compose.cjs run --rm api go vet ./...`. Not plain `docker compose`: in a git worktree
  that is not set up, it could use the main checkout's containers.
- Add `-race` for concurrent code.
- Before committing: `gofmt`, `go vet`, tests, and no new SonarQube issues.
- A `//nolint` or `//NOSONAR` names the rule and gives the reason. Do not silence security findings.
