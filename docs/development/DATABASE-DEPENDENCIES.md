# Database Dependencies

Phase 1.3 pins the database foundation to:

- `github.com/jackc/pgx/v5` v5.13.0 for PostgreSQL and `pgxpool`.
- `github.com/golang-migrate/migrate/v4` v4.20.1 for explicit migrations.
- `github.com/omnilium/go-sqlcipher` v0.3.0 behind the `sqlcipher` build tag.
- sqlc v1.31.1 as a pinned generation tool.

The local implementation fails closed unless built with `-tags sqlcipher`; it never silently falls back to plaintext SQLite. SQLCipher builds require CGO and the bundled OpenSSL/SQLCipher toolchain. The ordinary Windows toolchain in this workspace has CGO disabled, so encrypted runtime tests require a Linux/WSL or CI environment with the tagged build prerequisites.

Database migrations are embedded and operator-invoked. Application startup does not mutate schemas automatically.
