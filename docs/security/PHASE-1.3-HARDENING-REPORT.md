# Phase 1.3 Hardening Report

This report records the database security hardening work on the existing Phase 1.3 feature branch. It does not declare Phase 1.3 accepted or production-ready.

| Finding | Closure | Evidence and remaining limitation |
|---|---|---|
| DB-01 | Implemented; verification pending | Raw 32-byte key semantics, SQLCipher DSN options, integrity/foreign-key/WAL checks, single-connection policy, and tagged tests were added. Actual SQLCipher runtime requires Linux CGO/OpenSSL; Windows cannot verify it. |
| DB-02 | Implemented; verification pending | Explicit `integration` PostgreSQL test and pinned Compose environment added. Requires Docker execution with separate URLs. |
| DB-03 | Implemented; verification pending | Compose init provisions admin, migration, and runtime identities; runtime privilege assertions are in the integration test. No production credentials are committed. |
| DB-04 | Fixed and locally verified | File URI is built with structured URL encoding; tagged DSN tests cover special characters and pinned options. |
| DB-05 | Fixed and locally verified | Application-owned root, traversal rejection, symlink rejection, regular-file checks, restrictive directory creation, and regression tests added. Same-user TOCTOU remains a documented residual risk. |
| DB-06 | Partially fixed | PostgreSQL rollback uses a bounded cleanup context and preserves joined errors. `database/sql` rollback has no context-aware API; SQLite rollback cancellation remains a residual limitation. |
| DB-07 | Implemented; verification pending | SQLCipher uses one open/idle connection, DSN-applied settings, and connection-level checks. Native runtime verification remains blocked on Windows. |
| DB-08 | Partially fixed | Existing redaction boundary remains in use and raw DSNs/keys are not logged. Dedicated database error mapping and exhaustive driver-error regression tests remain pending. |
| DB-09 | Implemented; verification pending | Pool timeout/lifetime settings are configurable and validated; production URL parsing and TLS verification checks were strengthened. Certificate integration tests require PostgreSQL. |
| DB-10 | Partially implemented | Cloud startup now initializes an enabled pool and fails closed on required database failure. Local startup exposes an explicit locked/not-ready state when the key or SQLCipher support is unavailable. Dynamic recovery/readiness checks remain pending. |
| DB-11 | Partially implemented | PostgreSQL and SQLCipher migration sources are embedded; SQLCipher uses an initialized connection and one-step rollback. Full dirty/concurrency/recovery coverage remains dependent on native/database integration execution. |
| DB-12 | Implemented; verification pending | Manual-only CI now has separated core, PostgreSQL, SQLCipher, and security-tooling jobs. No workflow was dispatched. |

## Reproducible commands

```text
go -C backend test ./...
go -C backend test -shuffle=on -count=1 ./...
go -C backend test -tags sqlcipher ./internal/local/database
go -C backend test -tags integration ./internal/cloud/database
docker compose -f infrastructure/docker/compose.yaml up -d --wait postgres
```

The integration test requires `TEST_DATABASE_URL` and `TEST_MIGRATION_DATABASE_URL`; it fails when either is missing instead of silently skipping. The SQLCipher test requires CGO, a C compiler, and OpenSSL/libcrypto.

The Phase 1.2 bootstrap writer goroutine trust/cleanup risk remains unchanged and is not resolved by this database work.

The previous `govulncheck@v1.1.4` crashed under Go 1.27.4 in CI while building SSA. The remediation pins the maintained official `golang.org/x/vuln` v1.11.0 tool in CI and Makefile commands. Go scanning remains separate from native SQLCipher/OpenSSL review.
