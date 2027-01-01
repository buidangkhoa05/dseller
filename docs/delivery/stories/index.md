# Stories

The [status page](../status.md) shows the state of each story.

- [S-001: web tests run locally and in CI](./S-001-web-tests-in-ci.md) - The web app gets unit and browser tests that block a pull request when they fail.
- [S-002: design tokens and page layout](./S-002-design-tokens-and-layout.md) - Every later screen gets the same DSeller colours, font and responsive layout.
- [S-003: Vietnamese and English interface](./S-003-vietnamese-and-english.md) - Sellers use the interface in Vietnamese by default and can switch to English.
- [S-004: one API contract for Go and TypeScript](./S-004-api-contract.md) - The API is described once, and the Go and TypeScript types are generated from it and kept in step by CI.
- [S-005: the web app calls the API](./S-005-web-calls-api.md) - The home page shows whether DSeller is available, through the first call generated from the contract.
- [S-006: module rules are checked automatically](./S-006-module-import-check.md) - A forbidden import between backend modules fails the checks instead of depending on a reviewer.
- [S-007: migrations at startup and background jobs](./S-007-startup-migrations-and-jobs.md) - The server prepares its own database when it starts and can run work in the background.
- [S-008: jobs survive errors and restarts](./S-008-job-retry-and-recovery.md) - A background job is tried again after a temporary error and is not lost when the server stops.
- [S-009: the backend stores files in object storage](./S-009-object-storage-adapter.md) - The backend can save, read and delete files in the private image bucket, tested against the real storage server.
- [S-010: unsafe or oversized images are refused](./S-010-image-upload-limits.md) - Only real JPEG and PNG images within safe limits reach storage, and each refusal has a clear reason.
- [S-011: two worktrees run side by side](./S-011-parallel-worktrees.md) - Agents in separate git worktrees can run and test DSeller at the same time without disturbing each other.
