# Phase 1.3 R2 Completion Report

## Scope

This report records the R2 implementation on `feature/phase-1.3-database-foundation`. It does not declare Phase 1.3 accepted and does not authorize R3, R4, R5, or Phase 1.4.

## Implemented controls

- Coverage inventory metadata binds source revision/content, Go toolchain and platform, CGO, tags, coverage mode, package ownership, `coverpkg`, module identity, and inventory digest.
- Coverage aggregation uses exact package ownership and rejects ambiguous or stale evidence.
- Lifecycle tests use explicit release/cancel/server cleanup and guarded release.
- Production PostgreSQL TLS errors retain a safe `ErrTLSVerification` classification without returning connection strings or certificate paths.
- TLS integration tests require a reachable positive control and a typed certificate-verification rejection; an unexpected success is cleaned up before failure.
- The TLS fixture uses the pinned PostgreSQL image to resolve the actual `postgres` UID/GID when Docker is available, protects the private key, removes the CA private key, and avoids a hard-coded UID.
- `scripts/verify-postgres-native.sh` provides `--help`, `--preflight`, and `--run` with isolated Compose resources and bounded cleanup.
- The native runner derives the module path from `go list -m`, uses a Compose-assigned loopback port, generates fresh integration coverage inventory/profile/metadata, retains sanitized evidence separately, removes temporary secrets, and preserves the first test or coverage-gate exit code.

## Verification status

Windows unit, vet, formatting, ordinary build, coverage metadata, secret, Compose syntax, and integration compilation checks were run before this report. Linux race execution and native PostgreSQL startup require CGO/Docker and remain pending when those prerequisites are unavailable. The approved 85% package-level coverage target remains a gate; below-target ordinary packages are not hidden by averaging.

The native script is implementation-complete for the currently wired integration package, but the full R2 matrix (expired/not-yet-valid server certificates, independent migration worker scenarios, migration failure fixtures, transaction interruption, database restart recovery, and native package coverage) requires an Ubuntu/Docker execution and further test wiring before it can be called fully verified.

## Acceptance matrix

| Requirement | Status | Evidence/limitation |
|---|---|---|
| R2-F01 certificate validation | Partially implemented | Positive, untrusted-CA, and hostname cases are wired; additional server-certificate lifecycle scenarios pending native fixture execution. |
| R2-F02 downgrade protection | Implemented in configuration; native pending | Production config requires `verify-full` and TLS 1.2; native plaintext/protocol fixture pending. |
| R2-F03 rejection classification | Implemented and compiled | Typed sentinel and positive-control requirement added; native execution pending. |
| R2-F04 certificate provisioning | Implemented and statically checked | Actual container startup/user/readability pending Docker. |
| R2-F05 cleanup | Implemented and unit/compiled | Native negative-scenario execution pending. |
| R2-F06 sensitive errors | Partially implemented | PostgreSQL/TLS boundary is sanitized; full native marker matrix pending. |
| R2-02 least privilege | Existing tests preserved | Native execution pending. |
| R2-03 process migration locking | Pending | No native subprocess evidence on this host. |
| R2-04 migration recovery | Pending | Native failure fixtures not executed. |
| R2-05 transaction integrity | Existing production boundary preserved | Native matrix pending. |
| R2-06 readiness recovery | Existing schema-aware readiness preserved | Restart/recovery pending. |
| R2-07 native coverage | Pending | Native profile and 85% gate require Linux/Docker. |
| R2-08 CI preparation | Implemented | Workflow remains manual-only; no CI was dispatched. |
| R2-09 Ubuntu runner | Implemented and shell-reviewed | Ubuntu execution pending. |

This is an implementation report, not an acceptance exception or security certification.
