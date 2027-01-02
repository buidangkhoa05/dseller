# DSeller – Instructions for Claude

DSeller (Distributed Seller) helps online sellers prepare a product once and list it on several marketplaces.

- Project knowledge is an OKF v0.3 bundle in `docs/`. Start at `docs/index.md` and read the relevant concepts before designing or building a feature.
- When a decision or a marketplace rule changes, update its concept, `generated.at`, the directory `index.md` and `docs/log.md`. Use the `okf-open-knowledge-format` skill.
- `status: draft` means not settled. Never add a `verified` entry for a person who has not reviewed the text.
- Validate with `bash .claude/skills/okf-open-knowledge-format/scripts/validate.sh docs`.
- Stack: Next.js with TypeScript (frontend), Go (backend), PostgreSQL. See `docs/decisions/0002-tech-stack.md`.
- The backend is a modular monolith. Follow the module rules in `docs/product/architecture.md`.
- DSeller is a separate, public git repository next to the iKho folder. iKho's stack and conventions do not apply.

## Code quality

- Write code that is easy to read and to maintain later: clear names, small functions and files, one responsibility each. Prefer simple over clever.
- Solve design problems with a suitable design pattern, and say which one and why. Do not add a pattern where plain code is clearer.
- Keep quality up on every change: add tests, run `pnpm lint` and `pnpm test`, and leave no new SonarQube issues. See `docs/decisions/0008-code-quality.md`.
- For Go, use the `go-*` skills in `.claude/skills/`. Run Go in the container, not on the host.

## Commits and docs

- Split work into small commits with one purpose each, so they are easy to read and review. Keep refactoring, features, tooling and docs apart.
- Update `docs/` as part of the work whenever behaviour, setup or a decision changes.

## Agent team

- `/team` runs the PO, SA, Dev and QA agents on the next story; `/team status` reports progress. See `docs/decisions/0010-agent-delivery-team.md`.
- Progress is in `docs/delivery/status.md`. Only the team lead (the session running `/team`) edits that page.

## Commands (from the repository root)

- `pnpm install`, then `pnpm dev`, `pnpm build`, `pnpm lint`, `pnpm test`
- `pnpm test:e2e` runs the browser tests. It needs Docker Desktop and Chromium, installed once: see `docs/development/local-environment.md`.
- `pnpm contract:generate` writes the Go and TypeScript types from `apps/api/contract/openapi.yaml`. It needs Docker. Never edit the generated files.
- In a git worktree, run `pnpm worktree:setup` once after `pnpm install`. Use `node scripts/compose.cjs` there instead of plain `docker compose`, which could use the main checkout's containers. See `docs/development/local-environment.md`.
- `pnpm storage:up` starts object storage (S3 API on 127.0.0.1:9000, console on 127.0.0.1:9001) and creates the image bucket.
- `pnpm db:up` starts PostgreSQL on 127.0.0.1:5433. `pnpm dev`, `pnpm test` and `pnpm db:up` need Docker Desktop.
- Go runs and is tested in a container because Windows Smart App Control blocks locally built programs. Do not turn it off or work around it without asking.
