# Database Architecture

Local storage is SQLite protected by SQLCipher; cloud storage is PostgreSQL. sqlc generates typed accessors and golang-migrate manages migrations. Local and cloud schemas are separate; no database connectivity is implemented in Phase 1.1.
