//go:build sqlcipher

package database

import (
	"context"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	shared "example.invalid/api-testing-platform/backend/internal/shared/database"
)

func TestSQLCipherDSNEscapesPathAndPinsSecurityOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "space ? & % #", "local.sqlite3")
	dsn := buildSQLCipherDSN(path, []byte("01234567890123456789012345678901"), 5000)
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.ToSlash(path)
	if filepath.VolumeName(path) != "" {
		wantPath = "/" + wantPath
	}
	if parsed.Path != wantPath {
		t.Fatalf("path was not round-tripped: got %q want %q", parsed.Path, wantPath)
	}
	query := parsed.Query()
	if query.Get("_foreign_keys") != "on" || query.Get("_journal_mode") != "WAL" || query.Get("_busy_timeout") != "5000" {
		t.Fatalf("security options were not pinned: %v", query)
	}
	if query.Get("_key") == "" || strings.Contains(dsn, "01234567890123456789012345678901") {
		t.Fatal("DSN did not encode the raw key safely")
	}
}

func TestSQLCipherEncryptsAndRejectsWrongKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "local.sqlite3")
	cfg := Config{Enabled: true, Path: path, BusyTimeout: 5000}
	key := shared.StaticTestKey([]byte("01234567890123456789012345678901"))
	db, err := Open(context.Background(), cfg, key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE foundation_probe (value TEXT)`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := VerifyEncryptedFile(path); err != nil {
		t.Fatal(err)
	}

	wrong := shared.StaticTestKey([]byte("11234567890123456789012345678901"))
	if reopened, err := Open(context.Background(), cfg, wrong); err == nil {
		reopened.Close()
		t.Fatal("wrong SQLCipher key unexpectedly opened the database")
	}
}
