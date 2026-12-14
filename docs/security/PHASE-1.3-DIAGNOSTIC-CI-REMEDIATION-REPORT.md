# Phase 1.3 Diagnostic CI Remediation Report

This targeted remediation addresses the four confirmed failures from diagnostic run `49263637845` on `eb094e27e2f11ed5cb419e7569f5aa46462125d3`. It does not declare Phase 1.3 accepted and does not authorize another CI run.

| Failure | Root cause | Changes | Verification | Status |
|---|---|---|---|---|
| CI-01 foundation permission test | The test passed `t.TempDir()` directly, while production requires an exact Unix 0700 trusted root. The runner’s temporary directory permissions were not a valid production fixture. | Added an isolated secure-root fixture that explicitly creates and verifies 0700; added explicit 0755/0777 root and insecure nested-directory regressions. | Shared database tests pass locally on Windows; Linux execution pending. | Fixed locally; Linux verification pending. |
| CI-02 PostgreSQL privilege assertion | `GRANT ... TO current_user` can be accepted without proving effective privilege escalation, so statement success was not a valid denial assertion. | Replaced it with effective table/schema privilege, grant-option, ownership, role-membership, and SQLSTATE 42501 checks; preserved protected metadata assertions. | Integration package compiles; live PostgreSQL execution pending. | Implemented; integration verification pending. |
| CI-03 SQLCipher trusted-root fixture | The tagged test omitted `Config.Root` after production root derivation was correctly removed. | Added an isolated explicit 0700 root, verified permissions, set `Config.Root`, and added an operational plaintext sqlite3 control-database prerequisite. | SQLCipher tagged compilation passes; native runtime pending. | Fixed locally; native verification pending. |
| CI-04 Go toolchain vulnerability findings | `1.27.x` resolved to Go 1.27.4 in CI, while the reported standard-library fixes require 1.27.5. | Pinned all four jobs to Go 1.27.5, set `GOTOOLCHAIN=local`, and added exact `go version`/`go env GOVERSION` checks. | Local Go 1.27.5; ordinary and tagged govulncheck report no vulnerabilities. | Fixed locally; CI verification pending. |

## CI reliability changes

The workflow remains manual-only with immutable action pins, least-privilege permissions, and explicit timeouts. Independent foundation checks, tagged SQLCipher checks, tagged vulnerability scanning, and Makefile targets use `if: always()` where appropriate so an earlier failure is not mistaken for proof that later checks passed. Mandatory failures still fail their job. The misleading “fail-closed build” label was changed to “Untagged local build”; the existing untagged runtime regression test remains in the ordinary test suite.

## Local verification

Passed:

- `go version`: Go 1.27.5, Windows amd64.
- `go env GOVERSION`: `go1.27.5`.
- `go -C backend test ./...`.
- `go -C backend vet ./...`.
- `go -C backend test -tags integration -run '^$' ./internal/cloud/database`.
- `go -C backend test -tags sqlcipher -run '^$' ./internal/local/database`.
- `go -C backend test -count=1 ./internal/shared/database`.
- Ordinary and SQLCipher-tagged govulncheck v1.11.0: no vulnerabilities found.
- `go -C backend mod verify`.
- Secret scan.
- Docker Compose validation.

Not executed locally:

- Linux race tests.
- SQLCipher native encrypted runtime tests, tagged race, tagged coverage, and encrypted executable runtime verification; Windows lacks the supported native CGO/OpenSSL environment.
- Isolated PostgreSQL integration and privilege tests.

Package-level coverage remains below the approved 85% target from the preceding review: PostgreSQL 21.4%, cloud database 38.8%, local database 79.4%, shared database 53.2%, combined database set 43.9%, overall backend 50.9%. No coverage exception is approved.

## Remaining blockers

Production TLS certificate integration, database recovery/readiness integration, cross-process migration tests, active WAL/journal evidence, full nested/joined error-redaction regressions, native dependency licensing/security review, production OS-backed key-provider integration, filesystem TOCTOU/hard-link residuals, and the Phase 1.2 bootstrap writer goroutine risk remain open. These are not silently reclassified as resolved by this targeted remediation.
