---
type: Decision
title: Code quality and working rules
description: Readable, maintainable code, small commits, updated docs, and checks by SonarQube Cloud in CI.
tags: [decision, quality, ci]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T10:49:08Z" }
---

# Code quality and working rules

**Decided** by the developer on 2027-01-01. The tool setup details have not been reviewed yet.

- Code is easy to read and maintain. Design patterns are used to solve real problems.
- Work is split into small commits that are easy to review, and docs are kept up to date.
- [SonarQube Cloud](https://sonarcloud.io) free plan checks the repository.
- `.github/workflows/quality.yml` runs lint, backend tests with coverage and the SonarQube
  scan on pushes to `main` and on pull requests. The scan is skipped until the
  `SONAR_TOKEN` secret exists.

## One-time setup (repository owner)

1. Done on 2027-01-01: the project is imported (organization `dseller`).
2. Done: the keys in `sonar-project.properties` match the project.
3. Turn off Automatic Analysis for the project; it conflicts with analysis from CI.
4. Create a token and save it in GitHub as the Actions secret `SONAR_TOKEN`.
