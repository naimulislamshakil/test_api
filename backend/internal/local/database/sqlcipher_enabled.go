//go:build sqlcipher

package database

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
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
		return nil, fmt.Errorf("database root is required")
	}
	path, err := shared.PrepareDatabasePathWithin(cfg.Root, cfg.Path)
	if err != nil {
		return nil, err
	}
	if err := shared.ValidateDatabaseSidecars(path); err != nil {
		return nil, err
	}
	created, statErr := prepareDatabaseFile(path)
	if statErr == nil && !created {
		if err := shared.ValidatePrivateFile(path); err != nil {
			return nil, err
		}
		if err := VerifyEncryptedFile(path); err != nil {
			return nil, err
		}
	} else if statErr != nil {
		return nil, fmt.Errorf("database file cannot be inspected")
	}
	dsn := buildSQLCipherDSN(path, key, cfg.BusyTimeout)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("SQLCipher open failed")
	}
	initialized := false
	defer func() {
		if !initialized {
			_ = db.Close()
			if created {
				_ = os.Remove(path)
			}
		}
	}()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("SQLCipher ping failed")
	}
	if err := verifyCipherCapabilities(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	if err := verifyCipherIntegrity(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	var structural string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&structural); err != nil || !strings.EqualFold(structural, "ok") {
		db.Close()
		return nil, fmt.Errorf("SQLCipher structural integrity check failed")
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
	if err := os.Chmod(path, 0600); err != nil {
		db.Close()
		return nil, fmt.Errorf("database permissions cannot be enforced")
	}
	if err := shared.ValidatePrivateFile(path); err != nil {
		db.Close()
		return nil, err
	}
	if err := shared.EnforceDatabaseSidecarPermissions(path); err != nil {
		db.Close()
		return nil, err
	}
	initialized = true
	return db, nil
}

func prepareDatabaseFile(path string) (bool, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err == nil {
		if closeErr := file.Close(); closeErr != nil {
			return true, fmt.Errorf("database file cannot be initialized")
		}
		return true, nil
	}
	if errors.Is(err, os.ErrExist) {
		return false, nil
	}
	return false, err
}

func verifyCipherCapabilities(ctx context.Context, db *sql.DB) error {
	var version, provider, providerVersion string
	if err := db.QueryRowContext(ctx, "PRAGMA cipher_version").Scan(&version); err != nil || strings.TrimSpace(version) == "" {
		return fmt.Errorf("SQLCipher capability unavailable")
	}
	if err := db.QueryRowContext(ctx, "PRAGMA cipher_provider").Scan(&provider); err != nil || strings.TrimSpace(provider) == "" {
		return fmt.Errorf("SQLCipher cryptographic provider unavailable")
	}
	if err := db.QueryRowContext(ctx, "PRAGMA cipher_provider_version").Scan(&providerVersion); err != nil || strings.TrimSpace(providerVersion) == "" {
		return fmt.Errorf("SQLCipher cryptographic provider version unavailable")
	}
	return nil
}

func verifyCipherIntegrity(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "PRAGMA cipher_integrity_check")
	if err != nil {
		return fmt.Errorf("SQLCipher integrity check unavailable")
	}
	defer rows.Close()
	var diagnostic string
	for rows.Next() {
		if err := rows.Scan(&diagnostic); err != nil {
			return fmt.Errorf("SQLCipher integrity diagnostic unavailable")
		}
		if strings.TrimSpace(diagnostic) != "" {
			return fmt.Errorf("SQLCipher integrity check failed")
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("SQLCipher integrity check failed")
	}
	// SQLCipher 4.14 documents zero rows as a consistent database; the
	// capability checks above prevent an unsupported PRAGMA from being treated
	// as encryption evidence.
	return nil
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
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	header := make([]byte, 16)
	if _, err := io.ReadFull(file, header); err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	if string(header[:15]) == "SQLite format 3" {
		return fmt.Errorf("database has an unencrypted SQLite header")
	}
	return nil
}
