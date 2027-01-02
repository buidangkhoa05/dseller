# Update Log

## 2027-01-02
- **Update**: Git worktrees can run side by side, each with its own ports, containers and data after `pnpm worktree:setup` (S-011).
- **Update**: The server limits its own memory to about 2.2 GB when it starts; `GOMEMLIMIT` changes it (S-010, B1).
- **Update**: The catalog module checks images completely before it stores them, with safety limits of its own; nothing uses it yet (S-010).
- **Update**: The backend can keep files in object storage; tests, `pnpm dev` and the browser tests start it, too (S-009).
- **Decision**: `minio-go` is the S3 client in use (decision 0011, draft).
- **Update**: Background jobs are tried again after an error and taken over when a server stops; handlers must be safe to repeat (S-008).
- **Decision**: Proposed leases, three attempts and their waits for background jobs (decision 0012, draft).
- **Update**: The server applies migrations when it starts and runs background jobs from a table in PostgreSQL (S-007).
- **Decision**: Proposed a small job runner of our own on PostgreSQL instead of River (decision 0012, draft).
- **Update**: A Go test checks the module import rules; only modules and `cmd/server` may import a module (S-006).
- **Update**: The web app calls the API through its own address and shows whether DSeller is available; browser tests use the real backend (S-005).
- **Update**: One OpenAPI contract generates the Go and TypeScript types, and CI checks that they match (S-004).

## 2027-01-01
- **Update**: The web app is in Vietnamese and English, with a switch and checks for missing or hard-coded texts (S-003).
- **Decision**: Proposed how the interface language works, without a translation library (decision 0011, draft).
- **Update**: The web app has design tokens, Be Vietnam Pro, the shared layout and a check that refuses other colours (S-002).
- **Update**: The web app has unit and browser tests, also in CI, and its development server listens on this computer only (S-001).
- **Creation**: Planned the rest of epic E01 as stories S-001 to S-011.
- **Decision**: Proposed the web test and API contract tools (decision 0011, draft).
- **Update**: The architecture says who may import `marketplace`, and that `platform` may own schemas.
- **Update**: The SA does one full code review before a pull request goes to the owner.
- **Update**: The Dev agent analyses each story and checks questions with the SA or PO before coding.
- **Decision**: Added the agent delivery team (PO, SA, Dev, QA) and the delivery status pages.
- **Update**: The API now uses PostgreSQL with per-module migrations; proposed the backend libraries.
- **Decision**: Added the 2027 delivery plan (draft) and started the foundations; login and hosting moved into phase 1.
- **Update**: Added the SonarQube MCP server for local development.
- **Decision**: Set code quality, commit and documentation rules; added SonarQube Cloud checks in CI.
- **Update**: Added Go coding skills to the repository.
- **Creation**: Added the local development environment page, including the local-only storage login.
- **Decision**: Images are stored in self-hosted MinIO-compatible storage (Silo); added it to local Docker.
- **Decision**: The UI is Vietnamese and English, with colour tokens, an indigo primary, charts and assisted suggestions (draft).
- **Update**: Reworked the mockups to match, and fixed the problems found in the UI review.
- **Decision**: Moved the repository out of the iKho folder to `D:\Workspace\dseller`.
- **Update**: Added clickable screen mockups in `mockup/` (Vietnamese UI, illustrative data).
- **Decision**: Monorepo with pnpm workspaces; created the `apps/web` and `apps/api` skeleton.
- **Decision**: The Go backend is a modular monolith.
- **Decision**: Tech stack set to Next.js with TypeScript, Go and PostgreSQL.
- **Update**: Added the technical approach, open questions and repository location decision; revised the roadmap and tech stack recommendation.
- **Initialization**: Bundle created from the market research and the phased plan.
