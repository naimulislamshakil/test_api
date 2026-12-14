# Testing Standards

Run mandatory local formatting, vet, unit tests, race tests where supported, coverage, independent builds, version smoke commands, runtime integration tests, contract tests, security regression tests, dependency verification, and secret scanning before every phase/sub-phase commit. Test authorization, tenant isolation, redaction, limits, lifecycle, and failure states as functionality arrives. Never fabricate results. Manual GitHub Actions execution supplements but does not replace local verification.

Database changes require formatting, vet, unit tests, race tests where the toolchain supports them, coverage, independent binary builds, migration/sqlc generation checks, secret scanning, and architecture-boundary checks. PostgreSQL tests use the `integration` tag and fail when required URLs are absent. SQLCipher encrypted reopen/wrong-key tests are tagged and must run on a CGO/OpenSSL-capable Linux environment.

Database acceptance reports package-level coverage separately for PostgreSQL, cloud database, local database, shared database, native SQLCipher, and the overall backend. The target for new testable database foundation packages is 85% meaningful statement coverage; a lower result is recorded as unmet rather than hidden by averaging unrelated packages. Native SQLCipher runtime, Linux race, PostgreSQL integration, TLS, and cross-process tests are not claimed from Windows compilation.

The CI package gate is implemented by `backend/internal/coveragegate` and validates each required package independently from a coverage profile. It rejects malformed profiles, missing package evidence, and values below 85%; exact-threshold and above-threshold values are accepted. The SQLCipher-tagged package is measured in a separate native configuration. A combined coverage percentage never satisfies a package gate.

Coverage profile paths must be interpreted relative to the module working directory used by the command. Package attribution must use exact source-directory ownership so generated subpackages are not included in parent-package totals. Native PostgreSQL and SQLCipher behavior must remain separately reported as integration evidence.

Coverage acceptance uses an independently generated zero-test instrumentation inventory and a fresh candidate profile. A candidate profile must contain every expected block with matching statement counts; a partial profile is invalid even if its remaining blocks exceed the threshold. Duplicate blocks are finalized before package aggregation.

Coverage metadata additionally binds the inventory to source-content digests, the current Git revision when available, Go toolchain/platform/CGO values, build tags, coverage mode, package inventory, coverpkg, module identity, and the inventory digest. This metadata is evidence binding, not cryptographic attestation against an actor controlling the test environment.
