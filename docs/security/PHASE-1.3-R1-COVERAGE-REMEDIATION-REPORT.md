# Phase 1.3 R1 Coverage Remediation Report

R1 is a targeted coverage and unit-test remediation batch on `feature/phase-1.3-database-foundation`. It does not implement R2/R3 native integration, R4 filesystem hardening, or R5 independent review, and it does not accept Phase 1.3.

## Coverage-gate corrections

The previous gate used a first-prefix match, so `internal/cloud/database/generated` could be counted as part of `internal/cloud/database`. It also accepted malformed or incomplete profiles and did not validate coverage ranges or duplicate blocks.

The corrected `backend/internal/coveragegate` implementation now:

- requires exactly one `set`, `count`, or `atomic` header;
- validates source locations, ranges, statement counts, execution counts, and scanner limits;
- rejects unsupported modes, malformed records, invalid set counts, overflow, reversed ranges, conflicting duplicates, and overlapping blocks;
- deduplicates exact blocks without double-counting statements and combines execution counts by mode;
- attributes a source file to exactly one required package using exact package-directory ownership;
- excludes nested generated packages and similar package-name prefixes;
- uses exact rational threshold comparison, so 84.99% cannot pass by display rounding;
- rejects duplicate package specifications and missing/empty package evidence.

The Bash and PowerShell wrappers pass the profile path relative to the `go -C backend` working directory. The workflow and Makefile use the same package inventory and retain separate ordinary and SQLCipher-tagged gates.

## New meaningful tests

- `backend/internal/coveragegate/main_test.go`: valid modes, malformed profiles, exact package attribution, nested-package exclusion, absolute and Windows-style paths, duplicate/conflicting/overlapping blocks, threshold boundaries, missing evidence, and package-specification validation.
- `backend/database/postgres/migrations_test.go`: clean, dirty, empty, duplicate, and negative migration metadata interpretation.
- `backend/internal/cloud/database/config_test.go`: invalid environment/boolean, malformed URL, invalid scheme/port, duplicate TLS parameters, production requirement, pool bounds, and duration boundaries.
- `backend/internal/cloud/database/pool_test.go`: disabled configuration, malformed and unreachable endpoints, nil health checks, and invalid cleanup timeout.
- `backend/internal/local/database/config_test.go`: invalid boolean/integer values, disabled/valid boundaries, missing path/root, and timeout boundaries.
- `backend/internal/local/database/sqlcipher_disabled_test.go`: fail-closed behavior and proof that the disabled build does not create a plaintext database.
- `backend/internal/shared/database/path_test.go`: missing roots, sibling-boundary confusion, non-directory ancestors, unsafe existing files, and special-file sidecars.

These tests assert observable error behavior, security boundaries, or preserved state; they do not claim native PostgreSQL or SQLCipher behavior.

## Actual coverage

Generated with:

```text
go -C backend test -count=1 -coverprofile database-coverage.out ./database/postgres ./internal/cloud/database ./internal/local/database ./internal/shared/database
go -C backend tool cover -func database-coverage.out
go -C backend run ./internal/coveragegate -profile database-coverage.out -threshold 85 -package ...
```

| Package | Configuration | Before | After | Improvement | Covered/total | Required | Gate |
|---|---|---:|---:|---:|---:|---:|---|
| `database/postgres` | ordinary Windows | 21.4% | 25.7% | +4.3 pp | 18/70 | 85% | Fail |
| `internal/cloud/database` | ordinary Windows | 38.1% | 67.6% | +29.5 pp | 71/105 | 85% | Fail |
| `internal/local/database` | ordinary Windows | 79.4% | 94.1% | +14.7 pp | 32/34 | 85% | Pass |
| `internal/shared/database` | ordinary Windows | 48.1% | 51.9% | +3.8 pp | 54/104 | 85% | Fail |
| `internal/local/database` | `sqlcipher` native | 65.0% | Pending | — | — | 85% | Pending |

Combined ordinary profile total was 55.9%; it is informational only and cannot satisfy the per-package gate.

Remaining ordinary uncovered behavior includes PostgreSQL migration execution/readiness, cloud transaction paths, and shared permission/transaction branches. Native SQLCipher coverage remains dependent on the Linux CGO/OpenSSL environment and is assigned to R3. PostgreSQL locks, TLS negotiation, and recovery remain assigned to R2.

## Verification record

Passed:

- `gofmt` verification.
- Focused R1 package tests.
- `go -C backend test -count=1 ./...`.
- `go -C backend test -shuffle=on -count=1 ./...` (a prior run exposed an existing timing-sensitive lifecycle failure; the immediate rerun passed).
- `go -C backend vet ./...`.
- `go -C backend mod verify`.
- Local, cloud, and CLI builds.
- PostgreSQL integration compile check.
- SQLCipher tagged compile check.
- Secret scan and Docker Compose validation.

The corrected coverage gate executed against a real generated profile and failed as required for PostgreSQL, cloud, and shared packages below 85%. Local ordinary coverage passed its individual gate.

Pending or blocked:

- Windows race tests: cgo/GCC unavailable.
- SQLCipher native runtime and tagged coverage: native prerequisites unavailable locally.
- PostgreSQL live integration, TLS, locks, and recovery: no isolated service run in this batch.
- Native dependency security/licensing/SBOM review and independent human security review.

## Scope and status

No CI workflow was dispatched or retried. No native R2/R3 workflow was added. No R4/R5 implementation was started. R1 is **implemented; local verification incomplete** because three ordinary package gates remain below 85% and native coverage is pending. Phase 1.3 remains unaccepted.
