# API Testing Platform

Temporary internal project identifier: `api-testing-platform`.

Phase 1.1 is the foundation only: repository architecture, approved requirements, security policies, and three minimal Go executables. No HTTP listener, database, authentication, UI, testing engine, external tool, AI, or cloud-sync behavior is implemented.

## Quick start

From the repository root:

```text
make check
make build
```

The verified development toolchain is Go 1.27.5 and GNU Make 4.4.1; see `docs/development/TOOLCHAIN.md` for details.

## Repository map

- `backend/`: one shared Go module and local, cloud, and CLI entry points.
- `docs/`: approved requirements, architecture, security, APIs, engine direction, UX, and roadmap.
- `apps/`, `packages/`, `infrastructure/`, `tests/`: reserved boundaries for later phases.

This project is not approved for remote publication or release.
