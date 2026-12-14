//go:build !sqlcipher

package database

import (
	"context"
	"database/sql"
	"errors"

	shared "example.invalid/api-testing-platform/backend/internal/shared/database"
)

var ErrSQLCipherUnavailable = errors.New("SQLCipher support is unavailable; build with the sqlcipher tag")

func Open(_ context.Context, cfg Config, _ shared.KeyProvider) (*sql.DB, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	return nil, ErrSQLCipherUnavailable
}

func VerifyEncryptedFile(string) error { return ErrSQLCipherUnavailable }
