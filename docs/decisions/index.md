# Decisions

- [Excel before API](./0001-excel-before-api.md) - Phase 1 works through files, without marketplace APIs
- [Tech stack](./0002-tech-stack.md) - Next.js and TypeScript, Go, PostgreSQL
- [Repository location](./0003-repository-location.md) - DSeller lives next to iKho, not inside it
- [Modular monolith](./0004-modular-monolith.md) - One Go backend with enforced module boundaries
- [Monorepo](./0005-monorepo.md) - pnpm workspaces with apps/web and apps/api
- [UI languages, design tokens and assisted UI](./0006-ui-languages-and-design-tokens.md) - Vietnamese and English, indigo tokens, charts and suggestions
- [Object storage for images](./0007-object-storage.md) - Self-hosted MinIO-compatible storage (Silo)
- [Code quality and working rules](./0008-code-quality.md) - Readable code, small commits, SonarQube Cloud in CI
- [Backend libraries](./0009-backend-libraries.md) - net/http, pgx, goose and one error shape
- [Agent delivery team](./0010-agent-delivery-team.md) - PO, SA, Dev and QA agents deliver stories up to an open pull request
- [Web test and API contract tools](./0011-web-and-contract-tools.md) - Vitest, Playwright, and one OpenAPI file that generates both sides' types
- [Background jobs](./0012-background-jobs.md) - A small job runner of our own on PostgreSQL instead of the River library
