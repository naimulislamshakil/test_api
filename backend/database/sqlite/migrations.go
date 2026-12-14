package sqlite

import "embed"

// MigrationFS contains the SQLCipher-compatible SQLite migrations.
// The database driver is selected by the caller; this package only owns the
// immutable migration source.
//
//go:embed migrations/*.sql
var MigrationFS embed.FS
