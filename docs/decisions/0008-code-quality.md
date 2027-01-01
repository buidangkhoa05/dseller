---
type: Decision
title: Code quality and working rules
description: Readable, maintainable code, small commits, updated docs, and checks by SonarQube Cloud in CI.
tags: [decision, quality, ci]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T19:21:05Z" }
---

# Code quality and working rules

**Decided** by the developer on 2027-01-01. The tool setup details have not been reviewed yet.

- Code is easy to read and maintain. Design patterns are used to solve real problems.
- Work is split into small commits that are easy to review, and docs are kept up to date.
- [SonarQube Cloud](https://sonarcloud.io) free plan checks the repository.
- `.github/workflows/quality.yml` runs lint, a check that the generated API types match the contract, backend
  tests and web unit tests with coverage, browser tests and the SonarQube scan on pushes to `main` and on pull
  requests. The scan is skipped without the `SONAR_TOKEN` secret, as on pull requests from forks.

## One-time setup (repository owner)

1. Done on 2027-01-01: the project is imported (organization `dseller`).
2. Done: the keys in `sonar-project.properties` match the project.
3. Done: Automatic Analysis is off, because it conflicts with analysis from CI.
4. Done: the Actions secret `SONAR_TOKEN` exists.

Keep one workflow for the scan. Do not also add the starter workflow that SonarQube Cloud
suggests, or every push is scanned twice.
