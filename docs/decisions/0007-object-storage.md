---
type: Decision
title: Object storage for images
description: Images are stored in self-hosted MinIO-compatible storage, using the Silo community fork.
tags: [decision, storage, infrastructure]
status: draft
generated: { by: claude-code/claude-sonnet-5-6, at: "2027-01-01T10:38:33Z" }
sources:
  - id: aistor-free
    resource: https://www.min.io/legal/aistor-free-agreement
    title: MinIO AIStor Free license agreement
---

# Object storage for images

**Decided** by the developer on 2027-01-01: images are stored in self-hosted MinIO.

- **Server:** [Silo](https://hub.docker.com/r/pgsty/silo), a community fork of MinIO under AGPL,
  pinned by version and digest in `compose.yaml`.
- **Why not AIStor Free:** its license forbids production and business use.[^aistor-free]
- **Why not the old official images:** they could not be pulled on 2027-01-01.
- **Risk:** Silo depends on a third-party maintainer. The backend uses only the standard S3 API,
  so the server can be replaced.
- Keep the server unmodified; changing AGPL code brings obligations to share the changes.
- The bucket `dseller-images` is private. Production hosting, backups and access links are not
  designed yet.

[^aistor-free]: MinIO AIStor Free license agreement
