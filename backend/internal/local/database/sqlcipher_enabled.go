//go:build sqlcipher

package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	_ "github.com/omnilium/go-sqlcipher"

	shared "example.invalid/api-testing-platform/backend/internal/shared/database"
)

var ErrSQLCipherUnavailable = errors.New("SQLCipher support is unavailable")

func Open(ctx context.Context, cfg Config, provider shared.KeyProvider) (*sql.DB, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	if provider == nil {
		return nil, shared.ErrKeyUnavailable
	}
	key, err := provider.Key(ctx)
	if err != nil {
		return nil, fmt.Errorf("database key: %w", err)
	}
	if len(key) != 32 {
		return nil, shared.ErrKeyInvalid
	}
	path, err := shared.PrepareDatabasePath(cfg.Path)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(key)
	keyHex := hex.EncodeToString(hash[:])
	dsn := fmt.Sprintf("file:%s?_key=x'%s'&_foreign_keys=on&_busy_timeout=%s&_journal_mode=WAL", path, keyHex, strconv.Itoa(cfg.BusyTimeout))
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("SQLCipher open: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("SQLCipher ping: %w", err)
	}
	var integrity string
	if err := db.QueryRowContext(ctx, "PRAGMA cipher_integrity_check").Scan(&integrity); err != nil || !strings.EqualFold(integrity, "ok") {
		db.Close()
		if err == nil {
			err = fmt.Errorf("integrity result %q", integrity)
		}
		return nil, fmt.Errorf("SQLCipher integrity check: %w", err)
	}
	if err := os.Chmod(path, 0600); err != nil && !errors.Is(err, os.ErrPermission) {
		db.Close()
		return nil, fmt.Errorf("database permissions: %w", err)
	}
	return db, nil
}

func VerifyEncryptedFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) >= 16 && string(data[:15]) == "SQLite format 3" {
		return fmt.Errorf("database has an unencrypted SQLite header")
	}
	return nil
}
