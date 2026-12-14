# Phase 1.3 Final Acceptance Gap Report

Status: final remediation is implemented in part; native verification and acceptance remain pending. This report does not accept Phase 1.3 and does not authorize Phase 1.4 or another CI execution.

## Baseline and changes in this remediation

The starting commit was `23c6bfc4054754fcb8a9dfb68450f442d39b9835`, on `feature/phase-1.3-database-foundation`. The diagnostic workflow run `49267163512` passed its four jobs, but recorded database package coverage below the approved 85% threshold and did not provide native TLS, cross-process, WAL/journal, or independent dependency/licensing evidence.

This remediation adds a deterministic per-package coverage validator at `backend/internal/coveragegate` and exercises it with below-threshold, exact-threshold, above-threshold, malformed-profile, and missing-package tests. The foundation CI job now fails when any required package lacks valid evidence or is below 85%; combined averages are not accepted. The SQLCipher job has a separate 85% gate. The workflow remains manual-only and no workflow was dispatched for this change.

## Acceptance matrix

| ID | Requirement | Evidence and current status | Remaining limitation | Status |
|---|---|---|---|---|
| A-01 | Meaningful package coverage | Per-package gate and validator tests added. Current measured values remain PostgreSQL 21.4%, cloud 38.1%, local 79.4%, shared 48.1%, SQLCipher-tagged local 65.0%. | 85% is not achieved; native-tagged and integration-specific profiles still require execution. | Blocked |
| A-02 | PostgreSQL native TLS | Production configuration requires `verify-full` and TLS 1.2 minimum. | Certificate-authority, hostname, expiry, downgrade, negotiated-session, and plaintext-rejection tests have not run against isolated PostgreSQL. | Implemented; native verification pending |
| A-03 | Cross-process migration locking/recovery | OS-backed SQLCipher lock and controlled migration state are present. | Independent-process PostgreSQL and SQLCipher contention, termination, timeout, dirty-state, and recovery tests are not yet executed. | Partially resolved |
| A-04 | Native SQLCipher evidence | Tagged tests cover key behavior and encrypted-file checks; tagged coverage gate is present. | Active WAL and rollback-journal evidence, native capability/provider capture, and executable runtime checks require Linux CGO/OpenSSL execution. | Implemented; native verification pending |
| A-05 | Error/log redaction | Existing centralized redaction and safe database error boundaries remain in force. | Full nested, joined, structured-attribute, bootstrap, and HTTP regression matrix is not yet complete. | Partially resolved |
| A-06 | Lifecycle/readiness | Bounded pool/startup/transaction timeouts and schema-aware readiness are implemented. | Live connection-loss, recovery, repeated start/stop, and goroutine-leak verification remain pending. | Implemented; integration verification pending |
| A-07 | Secure key-provider boundary | Explicit injectable provider and fail-closed behavior are preserved; no plaintext fallback exists. | OS-backed production provider is deferred to the approved vault/security scope; memory-erasure guarantees are not claimed. | Deferred under approved scope |
| A-08 | Native dependency provenance/licensing | Go dependencies, pinned actions, and SQLCipher module versions are documented; Go scans passed in the diagnostic run. | Native C-library advisories, linkage provenance, SBOM completeness, licensing obligations, and qualified legal review remain pending. | Partially resolved |
| A-09 | Filesystem security | Trusted-root, traversal, symlink, file-type, sidecar, and owner-only Unix permission checks exist. | Same-user TOCTOU, hard-link behavior, Windows ACL equivalence, and platform-specific replacement risks remain. | Partially resolved |
| A-10 | Mandatory CI gates | Manual-only four-job workflow now contains deterministic ordinary and SQLCipher package gates plus existing security/build checks. | The new gate has not been executed in GitHub Actions; current measured coverage would fail it. | Implemented; CI verification pending |
| A-11 | Independent security review | This report records implementation evidence and limitations. | Independent human review and explicit disposition of unresolved high-risk findings have not occurred. | Requires independent review |

## Coverage evidence

| Package/configuration | Previous diagnostic | Current local measurement | Required | Gate |
|---|---:|---:|---:|---|
| `database/postgres` ordinary | 21.4% | 21.4% | 85% | Fail |
| `internal/cloud/database` ordinary | 38.1% | 38.1% | 85% | Fail |
| `internal/local/database` ordinary | 79.4% | 79.4% | 85% | Fail |
| `internal/shared/database` ordinary | 61.5% | 48.1% | 85% | Fail |
| `internal/local/database` `sqlcipher` | 65.0% | Not available on Windows native toolchain | 85% | Pending |

The ordinary profile was generated with:

```text
go -C backend test -coverprofile=database-coverage.out ./database/postgres ./internal/cloud/database ./internal/local/database ./internal/shared/database
go -C backend run ./internal/coveragegate -profile database-coverage.out -threshold 85 ...
```

No combined average is used as a substitute for package-level thresholds.

## Verification boundary

Passed locally or in the previous diagnostic run: formatting, vet, ordinary unit tests, shuffle tests, module verification, ordinary builds, architecture checks, Makefile checks, secret scanning, Docker Compose validation, Go 1.27.5 verification, ordinary and tagged govulncheck, and the existing PostgreSQL/SQLCipher test steps in run `49267163512`.

Pending or not independently evidenced locally: Linux race execution, PostgreSQL TLS and cross-process integration, SQLCipher native runtime/WAL/journal/cross-process tests, encrypted executable runtime, native dependency security and licensing review, SBOM review, exhaustive redaction regressions, package-level 85% acceptance, and independent security review.

The Phase 1.2 bootstrap writer goroutine risk remains explicitly open. Passing race tests is not proof that all goroutine leaks are absent.

## Restrictions observed

- No GitHub Actions workflow was dispatched.
- No retry, pull request, merge, deployment, or protected-branch modification occurred.
- No Phase 1.4 functionality was introduced.
- No coverage exception or unresolved security risk was accepted.

Phase 1.3 remains unaccepted pending coverage remediation, native verification, and independent review.
