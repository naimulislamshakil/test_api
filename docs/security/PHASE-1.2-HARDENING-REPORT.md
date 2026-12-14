# Phase 1.2 Hardening Report

## Scope and status

This is a remediation pass on the Phase 1.2 runtime foundation. The approved Phase 1.1 baseline remains `afd7bd41c7a370cbad861247226c67662719bd25`. Remediation is implemented on `feature/phase-1.2-runtime-foundation`; approval remains pending because race testing has not run in a supported local environment.

## Finding review

| ID | Result | Remediation and regression evidence |
|---|---|---|
| F01 | Confirmed defect | `log/slog` handler `ReplaceAttr` now redacts normalized sensitive keys across direct calls, `With`, groups, JSON, and text. Logging tests use sentinel secrets and safe-field assertions. |
| F02 | Confirmed risk | Bootstrap now requires explicit mode, rejects interactive/regular-file stdout, validates protocol/port/token, writes one bounded newline-framed message with a timeout, closes stdout after success, closes the listener on failure, and keeps logs on stderr. Pipe, timeout, framing, token validation, and entropy tests pass. Same-user parent trust cannot be proven by pipe detection. |
| F03 | Not reproduced as a defect | Gin preserved the explicit `application/problem+json` header in actual tests. Status/media-type/request-ID/WWW-Authenticate/error-body tests were expanded across 400, 401, 403, 404, 405, 413, 415, 500, and 503. |
| F04 | Confirmed correctness defect | Local/cloud `Run` now select between serve completion and context cancellation. Readiness clears on either path; graceful shutdown has forced `Close` fallback. Unexpected serve failure and deadline tests pass. |
| F05 | Confirmed correctness defect | `Allow` is derived from registered Gin routes, including parameterized paths, excluding HEAD/OPTIONS. Local/cloud 405 tests and route matcher tests pass. |
| F06 | Confirmed coverage gap | Known Content-Length limits are rejected early; consumed oversized bodies map `MaxBytesError` to 413; strict JSON decoding rejects malformed, unsupported, and trailing input. Regression tests pass. |
| F07 | Confirmed validation gap | Origin presence is checked case-insensitively, including empty, null, and duplicate values. Redirect normalization is disabled; Host uses the actual loopback port and forwarded headers are ignored. Tests pass. |
| F08 | Confirmed observability defect | Access logging now wraps recovery and error-contract middleware, recording final statuses including panic responses. Ordering, panic safety, request ID, headers, and context-error tests pass. |
| F09 | Confirmed configuration defect | Constructors validate supplied structs before binding. Boolean parsing is strict; invalid values avoid raw-value disclosure; catch-all trusted proxies are rejected; cloud validated proxies are applied explicitly. |
| F10 | Confirmed coverage need | Security, lifecycle, bootstrap, logging, response, configuration, runtime, and architecture regressions were added. Final coverage is recorded below. |

## Verification

Passed: `gofmt`, `go vet ./...`, `go test -count=1 ./...`, `go test -shuffle=on -count=1 ./...`, `go mod tidy`, `go mod verify`, `govulncheck ./...` with no vulnerabilities, OpenAPI lint for both specifications, Windows builds and version smoke tests, real loopback HTTP integration, secret scanning, and dependency-boundary checks.

Coverage after remediation is 61.4% overall. Key package results: logging 83.3%, response 88.2%, lifecycle 90.9%, middleware 74.5%, local server 73.7%, local config 72.4%, cloud server 52.1%, and session 70.8%. Untested health-only wrappers and command `main` functions are exercised through runtime/server tests or version smoke tests rather than direct package coverage; no repository-wide threshold was introduced.

Windows race testing remains blocked because cgo has no C compiler. WSL2 Ubuntu is installed but has no Go toolchain. No system component was installed and no CI run was dispatched without explicit authorization.

## Residual limitations

The bootstrap pipe establishes transport and framing, not parent identity; same-user process trust and Electron mediation remain future work. Cloud user authentication, TLS termination, databases, persistent vaults, tenant isolation, SSE, and testing engines remain deferred. No production security certification or complete OWASP ASVS compliance is claimed.
