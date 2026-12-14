# API Testing Platform

Temporary internal project identifier: `api-testing-platform`.

Phase 1.2 adds the validated Gin/net/http runtime foundation: local loopback-only and cloud servers, typed environment configuration, health/readiness endpoints, REST response contracts, request IDs, structured redacted logging, local process-session authentication, secure bootstrap output, request limits, and graceful shutdown. Databases, user authentication, testing engines, UI, synchronization, and external tools remain deferred.

## Quick start

From the repository root:

```text
make check
make build
```

The verified development toolchain is Go 1.27.5 and GNU Make 4.4.1; see `docs/development/TOOLCHAIN.md` for details. Runtime configuration is documented in `.env.example`; Go does not automatically load that file.

## Repository map

- `backend/`: one shared Go module and local, cloud, and CLI entry points.
- `docs/`: approved requirements, architecture, security, APIs, engine direction, UX, and roadmap.
- `apps/`, `packages/`, `infrastructure/`, `tests/`: reserved boundaries for later phases.

This project is not approved for remote publication or release.
