# Database Architecture

Local storage is SQLCipher-only SQLite; cloud storage is PostgreSQL. sqlc generates typed accessors and golang-migrate manages migrations. Local and cloud schemas are separate.

Phase 1.3 establishes two isolated database boundaries under the single Go module:

- Local runtime: SQLCipher-only SQLite, explicit key provider, private filesystem path, WAL and busy-timeout settings. Plain SQLite fallback is prohibited.
- Cloud runtime: PostgreSQL through pgx/v5 and a bounded `pgxpool`; production requires `sslmode=verify-full`.
- Shared code: key-provider, path-safety, and transaction helpers only; it does not import either runtime database driver.

Migrations are embedded separately for PostgreSQL and SQLCipher and must be run explicitly by an operator. Local database paths are confined to an application-owned root. PostgreSQL Compose provisioning separates administrative, migration, and runtime identities. No business or authentication tables are introduced in this phase.
