# Phase 1.3 R2 PostgreSQL Native Security Report

Status: R2 implementation is incomplete; native verification was not available in the current Windows environment. This report does not accept Phase 1.3 and does not authorize R3, R4, R5, or Phase 1.4.

## R1 prerequisite resolution

| Finding | Correction | Evidence | Status |
|---|---|---|---|
| R1-F06 | Added JSON inventory metadata containing source revision/digest, Go version, GOOS/GOARCH, CGO, tags, mode, packages, coverpkg, module, and inventory digest. Validation recomputes source and inventory evidence. | Metadata generation/validation tests; real ordinary profile wrapper execution. | Implemented locally |
| R1-F07 | Source metadata uses `go list -compiled -json`; exact package directories and canonical source identities are used. | Absolute, relative, Windows-style, and source inventory tests. | Implemented locally; symlink-platform behavior pending |
| R1-F08 | Coverage blocks retain verified owner identity; no prefix-based `blockOwner` attribution remains. | Parent/nested package tests in both specification orders. | Implemented locally |
| R1-F09 | Lifecycle cleanup uses one-time release, request cancellation, server cleanup, and explicit handler admission. | 100 repeated and 50 shuffled lifecycle tests passed. | Implemented locally |

## R2 implementation

### R2-01 — PostgreSQL native TLS

Added an isolated TLS fixture script, Docker Compose TLS override, and integration test using actual PostgreSQL connections. The test checks negotiated TLS through `pg_stat_ssl`, verifies TLS 1.2/1.3, confirms the `api_runtime` identity, and exercises untrusted-CA and hostname-mismatch rejection.

CI preparation generates ephemeral certificates and uses a unique data volume. Private keys are not committed. The production path remains `sslmode=verify-full` with TLS 1.2 minimum.

Native execution status: pending. The local Docker daemon is unavailable:

```text
failed to connect to the docker API at npipe:////./pipe/dockerDesktopLinuxEngine
```

Expired-certificate, invalid-certificate, TLS downgrade, and full session-cancellation scenarios remain pending native execution.

### R2-02 — Least privilege

The existing integration suite retains catalog, effective-privilege, role-membership, ownership, GRANT no-op, SQLSTATE 42501, and migration-metadata assertions. The new TLS path is prepared to execute these checks over production-style TLS.

Native execution for this commit remains pending because PostgreSQL was unavailable locally and CI was not dispatched.

### R2-03 — Cross-process migration locking

Not implemented in this batch. Independent worker-process migration tests remain required and are not silently represented by the existing goroutine or unit tests.

### R2-04 — Migration failure and recovery

Not implemented in this batch. Dirty-state rejection and controlled recovery remain native integration requirements.

### R2-05 — Native transaction integrity

The existing transaction boundary remains unchanged. Comprehensive commit, rollback, cancellation, connection interruption, and pool-recovery tests were not executed against PostgreSQL in this environment.

### R2-06 — PostgreSQL readiness and recovery

Schema-aware readiness remains implemented in the existing code. Live database loss, restart, recovery, dirty-state, and readiness-transition tests remain pending.

### R2-07 — Integration coverage

The PostgreSQL CI job now prepares an integration profile and independent inventory with explicit `-coverpkg` for:

- `backend/database/postgres`
- `backend/internal/cloud/database`

The metadata-aware gate rejects incompatible profiles and below-threshold packages. Native coverage was not measured locally.

Current ordinary Windows measurements remain:

| Package | Covered/total | Coverage | Required | Gate |
|---|---:|---:|---:|---|
| PostgreSQL | 18/70 | 25.7% | 85% | Fail |
| Cloud database | 71/105 | 67.6% | 85% | Fail |
| Local database | 32/34 | 94.1% | 85% | Pass |
| Shared database | 54/104 | 51.9% | 85% | Fail |
| SQLCipher-tagged local | Not measured | Pending | 85% | Pending |

### R2-08 — Native CI preparation

The four-job manual-only workflow retains Go 1.27.5, Ubuntu 24.04, immutable actions, least-privilege permissions, and mandatory failure propagation. PostgreSQL CI now prepares TLS fixtures, starts the TLS-enabled isolated service, runs native TLS/integration tests, generates integration coverage and inventory, and cleans up its unique volume.

No workflow was dispatched.

## Verification

Passed:

- `go version`: Go 1.27.5, Windows amd64.
- `go env GOVERSION`: `go1.27.5`.
- Full ordinary tests.
- Standalone shuffled full suite.
- Coverage-gate and metadata tests.
- Vet and module verification.
- Formatting.
- Local, cloud, and CLI builds.
- PostgreSQL integration compile check.
- Secret scan.
- Docker Compose base validation.
- Ordinary govulncheck: no vulnerabilities.

Blocked or pending:

- Native PostgreSQL TLS and privilege execution: Docker unavailable.
- Cross-process migration tests: not implemented in this batch.
- Migration failure/recovery integration: pending.
- Native transaction/readiness/recovery integration: pending.
- Linux race tests: Windows cgo/GCC unavailable.
- SQLCipher native verification: R3 scope and native prerequisites unavailable.
- Bash wrapper execution: configured WSL distribution has no `/bin/bash`.

## Scope compliance

- No CI dispatch or retry.
- No pull request, merge, or deployment.
- No protected branch modification.
- No R3, R4, R5, or Phase 1.4 implementation.
- No threshold reduction or coverage exception.
- No unresolved security risk accepted.

R2 is **implemented; native verification incomplete**. Phase 1.3 remains unaccepted.
