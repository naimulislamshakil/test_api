# Phase 1.3 Acceptance Gap Report

This targeted report records the final acceptance-gap remediation on commit `81a8021f2ed705972e17e5e422223e4b8e021409` and the follow-up changes in the current working commit. It does not accept Phase 1.3, approve a coverage exception, or authorize Phase 1.4.

| Finding | Root cause and implementation | Tests/evidence | Status and remaining risk |
|---|---|---|---|
| R-01 | SQLCipher now creates new files with 0600, rejects unsafe existing permissions, validates after opening, and closes on failure. | Shared private-file/sidecar tests; tagged compile. | Implemented; Linux permission execution pending. Windows ACLs require platform verification. |
| R-02 | Cloud readiness now derives the expected version from embedded migrations, rejects invalid metadata, starts not-ready, performs an initial bounded check, and stops checks during shutdown. | Constructor readiness regression; ordinary tests. | Implemented; PostgreSQL recovery/schema-transition execution pending. |
| R-03 | Integration tests now assert role attributes, schema CREATE denial, metadata read-only behavior, and protected-table DDL denial. Provisioning creates protected metadata before runtime grants. | Tagged integration suite configured. | Implemented; isolated PostgreSQL execution pending. |
| R-04 | Trusted root is explicit, ancestor symlinks are rejected, sidecars use one canonical lock path, and owner-only Unix modes are checked. | Traversal, symlink, sidecar, and permission tests. | Implemented; ownership/hard-link and same-user TOCTOU remain residual risks. |
| R-05 | Metadata creation is lock-protected; migration transactions and metadata reads use context-aware APIs; duplicate/invalid metadata is rejected. | Unit/build checks; CI tagged tests configured. | Implemented; multi-process Linux execution pending. |
| R-06 | Existing encrypted test coverage is retained; native job now includes tagged race/coverage checks. | Tagged compile only on Windows. | Implemented; native encryption, WAL/journal, corruption, and sqlite3 prerequisite tests pending Linux execution. |
| R-07 | Pool sizes, lifetimes, health period, connection/startup/cleanup timeouts are configurable and validated; production requires verify-full and TLS 1.2 minimum. | Configuration tests and ordinary build. | Implemented; certificate/TLS integration pending. |
| R-08 | Existing `KeyProvider` injection remains the local database boundary; local startup stays locked without a provider and never falls back to plaintext. | Untagged fail-closed test; tagged compile. | Partially fixed; OS-backed provider is deferred to the approved vault phase, and runtime injection tests remain to be expanded. |
| R-09 | Database migration and startup paths return sanitized categories rather than raw driver errors; public runtime messages remain static. | Existing safe-response tests; ordinary tests. | Partially fixed; exhaustive nested/joined logging redaction tests remain pending. |
| R-10 | CI now reports database-package coverage separately; documentation records the 85% meaningful-package target. | Previous overall coverage was 52.3%; current package target was not demonstrated. | Blocked/unmet until package-specific coverage is measured and raised or explicitly approved by the user. |
| R-11 | CI remains manual-only and now includes package coverage, architecture checks, tagged race/coverage/vulnerability checks, robust secret-scan exit handling, and real Make targets. | Workflow inspection; no CI dispatch. | Implemented; final workflow execution pending fresh user authorization. |
| R-12 | Exact dependency versions, pinned actions, immutable Postgres image digest, and Go/native dependency boundary are documented. | `go mod verify`, local govulncheck, Compose validation. | Implemented; native C-library/license/commercial review and final independent review remain pending. |

## Traceability

DB-01/04/07 map to R-01, R-04, and R-06. DB-02/03/09 map to R-03 and R-07. DB-05 maps to R-04. DB-06/11 map to R-05. DB-08 maps to R-09. DB-10 maps to R-02 and R-08. DB-12 maps to R-11 and R-12.

F-01 maps to R-06; F-02 to R-12/R-11; F-03 to R-03; F-04/F-05 to R-05; F-06 to R-02; F-07 to R-09; F-08 to R-08; F-09 to R-01/R-04; F-10 to R-07; F-11 to R-06/R-11; and F-12 to R-11.

The Phase 1.2 bootstrap writer goroutine trust/cleanup risk remains explicitly unresolved and is not proven absent by ordinary or future race tests.

## Actual verification boundary

Windows Go 1.27.5 verification passed for formatting, vet, unit tests, shuffled tests, ordinary builds, module verification, secret scanning, Compose validation, and ordinary/tagged compilation. Windows race testing is blocked because the toolchain reports that `-race` requires cgo. Linux SQLCipher runtime, tagged race, PostgreSQL integration, certificate/TLS, cross-process migration, package-level target coverage, and final CI execution remain verification pending.
