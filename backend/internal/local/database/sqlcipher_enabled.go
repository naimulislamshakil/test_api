//go:build sqlcipher

package database

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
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
		return nil, shared.ErrKeyUnavailable
	}
	if len(key) != 32 {
		return nil, shared.ErrKeyInvalid
	}
	if cfg.Root == "" {
		cfg.Root = filepath.Dir(cfg.Path)
	}
	path, err := shared.PrepareDatabasePathWithin(cfg.Root, cfg.Path)
	if err != nil {
		return nil, err
	}
	if _, statErr := os.Stat(path); statErr == nil {
		if err := VerifyEncryptedFile(path); err != nil {
			return nil, err
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return nil, fmt.Errorf("database file cannot be inspected")
	}
	dsn := buildSQLCipherDSN(path, key, cfg.BusyTimeout)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("SQLCipher open failed")
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("SQLCipher ping failed")
	}
	var integrity string
	if err := db.QueryRowContext(ctx, "PRAGMA cipher_integrity_check").Scan(&integrity); err != nil || !strings.EqualFold(integrity, "ok") {
		db.Close()
		if err == nil {
			err = fmt.Errorf("integrity result %q", integrity)
		}
		return nil, fmt.Errorf("SQLCipher integrity check failed")
	}
	var foreignKeys int
	if err := db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil || foreignKeys != 1 {
		db.Close()
		return nil, fmt.Errorf("SQLCipher foreign-key enforcement unavailable")
	}
	var journalMode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil || !strings.EqualFold(journalMode, "wal") {
		db.Close()
		return nil, fmt.Errorf("SQLCipher WAL mode unavailable")
	}
	if err := os.Chmod(path, 0600); err != nil && !errors.Is(err, os.ErrPermission) {
		db.Close()
		return nil, fmt.Errorf("database permissions: %w", err)
	}
	return db, nil
}

func buildSQLCipherDSN(path string, key []byte, busyTimeout int) string {
	keyHex := hex.EncodeToString(key)
	params := url.Values{}
	params.Set("_key", "x'"+keyHex+"'")
	params.Set("_foreign_keys", "on")
	params.Set("_busy_timeout", fmt.Sprint(busyTimeout))
	params.Set("_journal_mode", "WAL")
	uriPath := filepath.ToSlash(path)
	if filepath.VolumeName(path) != "" {
		uriPath = "/" + uriPath
	}
	dsn := (&url.URL{Scheme: "file", Path: uriPath, RawQuery: params.Encode()}).String()
	return dsn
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
