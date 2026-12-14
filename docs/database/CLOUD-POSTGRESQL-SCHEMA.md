# Cloud PostgreSQL Schema

Planned tenant-scoped tables: tenants, users, projects, sanitized endpoint definitions, rules, test cases, sync versions, and audit events. Tenant isolation and planned RLS are required; exact policy and schema are pending design. Secrets and sensitive results are excluded.
Phase 1.3 defines the PostgreSQL pool, sqlc input, and explicit migration directory only. There are no business tables yet. Production configuration must enable the database and use `sslmode=verify-full`.
