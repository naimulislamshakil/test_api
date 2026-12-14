//go:build !sqlcipher

package database

import (
	"context"
	"database/sql"
)

func RunMigrations(context.Context, *sql.DB, bool) error {
	return ErrSQLCipherUnavailable
}
