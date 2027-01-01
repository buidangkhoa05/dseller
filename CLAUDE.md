# DSeller – Instructions for Claude

DSeller (Distributed Seller) helps online sellers prepare a product once and list it on several marketplaces.

- Project knowledge is an OKF v0.3 bundle in `docs/`. Start at `docs/index.md` and read the relevant concepts before designing or building a feature.
- When a decision or a marketplace rule changes, update its concept, `generated.at`, the directory `index.md` and `docs/log.md`. Use the `okf-open-knowledge-format` skill.
- `status: draft` means not settled. Never add a `verified` entry for a person who has not reviewed the text.
- Validate with `bash .claude/skills/okf-open-knowledge-format/scripts/validate.sh docs`.
- DSeller is a separate git repository inside the iKho folder. iKho's stack and conventions do not apply unless a decision in `docs/decisions/` adopts them.
