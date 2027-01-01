# DSeller – Instructions for Claude

DSeller (Distributed Seller) helps online sellers prepare a product once and list it on several marketplaces.

- Project knowledge is an OKF v0.3 bundle in `docs/`. Start at `docs/index.md` and read the relevant concepts before designing or building a feature.
- When a decision or a marketplace rule changes, update its concept, `generated.at`, the directory `index.md` and `docs/log.md`. Use the `okf-open-knowledge-format` skill.
- `status: draft` means not settled. Never add a `verified` entry for a person who has not reviewed the text.
- Validate with `bash .claude/skills/okf-open-knowledge-format/scripts/validate.sh docs`.
- Stack: Next.js with TypeScript (frontend), Go (backend), PostgreSQL. See `docs/decisions/0002-tech-stack.md`.
- The backend is a modular monolith. Follow the module rules in `docs/product/architecture.md`.
- DSeller is a separate, public git repository next to the iKho folder. iKho's stack and conventions do not apply.

## Commands (from the repository root)

- `pnpm install`, then `pnpm dev`, `pnpm build`, `pnpm lint`, `pnpm test`
- `pnpm storage:up` starts object storage (S3 API on 127.0.0.1:9000, console on 127.0.0.1:9001) and creates the image bucket.
- `pnpm db:up` starts PostgreSQL on 127.0.0.1:5433. `pnpm dev`, `pnpm test` and `pnpm db:up` need Docker Desktop.
- Go runs and is tested in a container because Windows Smart App Control blocks locally built programs. Do not turn it off or work around it without asking.
