# Phase 1.3 CI Remediation Report

This report records the remediation work completed after the failed manual CI run `49247868903`. It does not declare Phase 1.3 accepted and it does not authorize Phase 1.4.

## Remediation matrix

| Finding | Remediation | Verification status |
|---|---|---|
| F-01 SQLCipher integrity false failure | Use the SQLCipher integrity result-set contract: zero diagnostic rows are success; non-empty diagnostics fail. Require cipher capability/provider metadata, structural integrity, raw 32-byte key handling, and encrypted-file checks. | Local tagged compile passed; native runtime requires Linux CGO/OpenSSL. |
| F-02 govulncheck panic | Upgrade the pinned scanner from v1.1.4 to v1.11.0 in CI and Makefile. | Untagged and `sqlcipher`-tagged scans passed locally with no vulnerabilities. |
| F-03 migration privilege boundary | Provision separate admin, migrator, and runtime roles; revoke runtime DML on `schema_migrations`; assert runtime read-only access and migration-only writes. | Integration code and Compose configuration reviewed; execution requires PostgreSQL service. |
| F-04 migration concurrency | Replace process-local locking with an OS-backed lock file and context-bounded acquisition. | Unit/build verification passed; multi-process execution requires Linux/native integration. |
| F-05 dirty migration recovery | Preserve dirty/version inspection and controlled rollback behavior; keep application startup free of automatic schema mutation. | Code review and compile verification passed; database recovery execution remains pending. |
| F-06 readiness semantics | Initialize required cloud database connectivity at startup and monitor readiness with bounded health checks and shutdown cancellation. | Unit/build verification passed; live database transition test remains pending. |
| F-07 error leakage | Keep driver errors out of public startup/error responses and use static safe messages at runtime boundaries. | Code review and local tests passed; exhaustive driver-specific mapping remains pending. |
| F-08 local key-provider boundary | Keep SQLCipher fail-closed and preserve the explicit key-provider interface; do not add a plaintext fallback. | Untagged local build remains fail-closed; production key retrieval/rotation remains deferred. |
| F-09 path and sidecar safety | Confine database paths to the application root, reject traversal/symlinks/non-regular files, enforce private directories, and validate WAL/SHM/journal/lock sidecars. | Unit tests and ordinary tests passed; platform-specific filesystem behavior remains pending. |
| F-10 pool and cleanup timeouts | Validate configurable connection/startup/transaction cleanup timeouts and production TLS settings; apply bounded transaction cleanup. | Unit/build verification passed; TLS integration remains pending. |
| F-11 SQLCipher build/runtime boundary | Keep encrypted tests and executable build in a dedicated tagged job with native prerequisites; ordinary SQLite remains disabled for the local executable. | Tagged compile passed on Windows configuration; Linux runtime/build requires CI/native toolchain. |
| F-12 CI reliability | Keep CI manual-only, separate foundation/PostgreSQL/SQLCipher/security jobs, add job timeouts, and ensure diagnostic/security follow-up steps run after failures. | Workflow inspection and local security/Compose/Make validation passed; no new CI run dispatched. |

## Local verification record

- Toolchain: Go 1.27.5 from the configured official Go distribution; GNU Make 4.4.1 configured in the user-local toolchain directory.
- `gofmt -l backend`: passed.
- `go test ./...`: passed.
- `go vet ./...`: passed.
- `go test -shuffle=on -count=1 ./...`: passed.
- Coverage: passed; total statement coverage **52.3%** (`backend/coverage.out`).
- Ordinary local, cloud, and CLI builds: passed.
- PostgreSQL integration compile check: passed without running the service.
- SQLCipher tagged compile check: passed without running the native runtime test.
- Windows race test: blocked by `-race requires cgo; enable cgo by setting CGO_ENABLED=1`; Linux race execution remains the CI responsibility.
- `go mod verify`: passed.
- `govulncheck@v1.11.0` for ordinary and `sqlcipher`-tagged packages: passed with no vulnerabilities.
- Secret-pattern scan: passed with no matches.
- Docker Compose validation: passed.
- Root `make help`: passed using the configured Make executable.

The existing Phase 1.2 bootstrap writer goroutine trust/cleanup risk remains separate and is not proven absent by passing race tests.

## CI policy

`.github/workflows/ci.yml` remains `workflow_dispatch`-only. No workflow was dispatched during this remediation, no automatic triggers were enabled, and no branch was merged or deployed.
