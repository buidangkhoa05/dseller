---
type: Decision
title: Web test and API contract tools
description: Vitest and Playwright for the web app, and one OpenAPI file that generates Go and TypeScript types.
tags: [decision, tech-stack, frontend, testing, api]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T06:47:10Z" }
sources:
  - id: openapi-typescript
    resource: https://github.com/openapi-ts/openapi-typescript
    title: openapi-typescript, maintenance mode notice
---

# Web test and API contract tools

Chosen by the SA while planning [E01](../delivery/planning/E01.md). Not yet reviewed by the developer.
The story that adds a tool moves it to "In use".

## In use

- **Web unit tests (S-001):** Vitest 5, Testing Library and happy-dom. jsdom 31 needs a newer Node.js than
  the development computer has.
- **Browser tests (S-001):** Playwright with its own Chromium. It ran with Smart App Control on. Installed
  Microsoft Edge is the fallback if that changes.
- **Accessibility check (S-002):** `@axe-core/playwright`, in the browser tests, for WCAG 2.1 A and AA. It finds
  only what a program can find, such as low contrast and missing names; it does not replace a manual check.
- **Interface language (S-003):** a cookie that the server sets, not the URL. `proxy.ts` rewrites each request internally
  to a page prepared per language, so the first HTML is already right.
  - **No message library.** Two JSON files and TypeScript types are enough for a lookup by key. `next-intl` adds native programs
    that Smart App Control may block. Look at a library again when texts need plural forms or many inserted values.
  - Pages are sent with `Cache-Control: private, no-store`. A cache in front of the web server must not store them,
    or sellers get each other's language.
  - Unknown addresses use Next.js's experimental `global-not-found`, because the usual way sends an empty first HTML.
  - **Interface text in the code** is found by a small ESLint rule of our own. It reports only what is certain, and a browser test compares
    the shown texts with the message files. `react/jsx-no-literals` skips conditions, constants and metadata.
- **API contract (S-004):** one OpenAPI 3.0 file, `apps/api/contract/openapi.yaml`, written by hand.
  `pnpm contract:generate` writes the types of both sides, and CI fails when they do not match the contract.
- **Go types (S-004):** `oapi-codegen`, models only, run in the Go container. Routes stay in `net/http`.
- **TypeScript types (S-004):** `@hey-api/openapi-ts`, types only, with an exact version because it is below 1.0.
  `openapi-typescript` is in maintenance mode.[^openapi-typescript]
  `overrides` in `pnpm-workspace.yaml` replace three vulnerable packages that version 0.99.0 pins; remove them when
  the generator is updated.
- **Contract tests (S-004):** `kin-openapi`, in Go tests only. They compare the real answers with the contract.
- **Browser to API (S-005):** through the web app's own address under `/api`, forwarded to the backend by `proxy.ts`. This
  needs no CORS. The backend address is the setting `API_URL`, read while the server runs. Not `rewrites` in `next.config.ts`, because
  Next.js stores them in the build, which would tie one build to one address.
- **Real backend in the browser tests (S-005):** the container from `compose.yaml`, started by Playwright's `globalSetup`, in the
  same way locally and in CI.
- **S3 client (S-009):** `minio-go`, using only standard S3 calls, inside `platform/storage`. It is smaller than the AWS SDK.
  `golang.org/x/net` stays at 0.64.0 or newer in `go.mod`, because the version that `minio-go` 7.4.1 asks for has known vulnerabilities.

[^openapi-typescript]: openapi-typescript, maintenance mode notice
