//go:build !sqlcipher

package database

import (
	"context"
	"os"
	"testing"
)

func TestDisabledSQLCipherBuildFailsClosedWhenEnabled(t *testing.T) {
	if _, err := Open(context.Background(), Config{Enabled: true}, nil); err != ErrSQLCipherUnavailable {
		t.Fatalf("err=%v", err)
	}
	if db, err := Open(context.Background(), Config{}, nil); err != nil || db != nil {
		t.Fatalf("disabled open db=%v err=%v", db, err)
	}
}

func TestDisabledBuildNeverCreatesPlaintextDatabase(t *testing.T) {
	path := t.TempDir() + "/local.sqlite3"
	if _, err := Open(context.Background(), Config{Enabled: true, Root: t.TempDir(), Path: path}, nil); err != ErrSQLCipherUnavailable {
		t.Fatalf("err=%v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("disabled SQLCipher build created a database file")
	}
}

func TestDisabledBuildRejectsEncryptedFileInspection(t *testing.T) {
	if err := VerifyEncryptedFile("missing.sqlite3"); err != ErrSQLCipherUnavailable {
		t.Fatalf("err=%v", err)
	}
}
