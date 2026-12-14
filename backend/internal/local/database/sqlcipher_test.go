//go:build sqlcipher

package database

import (
	"context"
	"path/filepath"
	"testing"

	shared "example.invalid/api-testing-platform/backend/internal/shared/database"
)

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
