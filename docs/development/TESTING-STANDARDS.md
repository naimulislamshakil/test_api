# Testing Standards

Run mandatory local formatting, vet, unit tests, race tests where supported, coverage, independent builds, version smoke commands, runtime integration tests, contract tests, security regression tests, dependency verification, and secret scanning before every phase/sub-phase commit. Test authorization, tenant isolation, redaction, limits, lifecycle, and failure states as functionality arrives. Never fabricate results. Manual GitHub Actions execution supplements but does not replace local verification.

Database changes require formatting, vet, unit tests, race tests where the toolchain supports them, coverage, independent binary builds, migration/sqlc generation checks, secret scanning, and architecture-boundary checks. PostgreSQL tests use the `integration` tag and fail when required URLs are absent. SQLCipher encrypted reopen/wrong-key tests are tagged and must run on a CGO/OpenSSL-capable Linux environment.
