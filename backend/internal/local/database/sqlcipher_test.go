//go:build sqlcipher

package database

import (
	"bytes"
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"os/exec"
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
	root := filepath.Join(t.TempDir(), "app-database")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(root); err != nil || info.Mode().Perm() != 0700 {
		t.Fatalf("secure SQLCipher test root is not 0700: %v", err)
	}
	path := filepath.Join(root, "local.sqlite3")
	cfg := Config{Enabled: true, Root: root, Path: path, BusyTimeout: 5000}
	sqlite3Path, err := exec.LookPath("sqlite3")
	if err != nil {
		t.Fatal("sqlite3 prerequisite is unavailable")
	}
	controlPath := filepath.Join(root, "plaintext-control.sqlite3")
	if output, err := exec.Command(sqlite3Path, controlPath, "CREATE TABLE control (value TEXT);").CombinedOutput(); err != nil {
		t.Fatalf("sqlite3 control database failed: %v: %s", err, output)
	}
	if output, err := exec.Command(sqlite3Path, controlPath, ".schema").CombinedOutput(); err != nil || !bytes.Contains(output, []byte("control")) {
		t.Fatalf("sqlite3 control database was not readable: %v: %s", err, output)
	}
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		t.Fatal(err)
	}
	key := shared.StaticTestKey(keyBytes)
	db, err := Open(context.Background(), cfg, key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE foundation_probe (value TEXT)`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	const marker = "phase13-sqlcipher-marker-7d7f"
	if _, err := db.Exec(`INSERT INTO foundation_probe(value) VALUES (?)`, marker); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := RunMigrations(context.Background(), db, true); err != nil {
		db.Close()
		t.Fatal(err)
	}
	var migrationVersion int
	if err := db.QueryRow(`SELECT version FROM schema_migrations LIMIT 1`).Scan(&migrationVersion); err != nil || migrationVersion != 1 {
		db.Close()
		t.Fatalf("encrypted migration was not applied: version=%d err=%v", migrationVersion, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := VerifyEncryptedFile(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(marker)) {
		t.Fatal("synthetic marker was present in plaintext database pages")
	}
	for _, sidecar := range []string{path + "-wal", path + "-journal"} {
		if sidecarData, readErr := os.ReadFile(sidecar); readErr == nil && bytes.Contains(sidecarData, []byte(marker)) {
			t.Fatalf("synthetic marker was present in plaintext sidecar %s", sidecar)
		}
	}
	ordinary := exec.Command(sqlite3Path, path, ".schema")
	if output, err := ordinary.CombinedOutput(); err == nil || bytes.Contains(output, []byte("foundation_probe")) {
		t.Fatalf("ordinary SQLite unexpectedly read encrypted database: %s", output)
	}
	reopened, err := Open(context.Background(), cfg, key)
	if err != nil {
		t.Fatal(err)
	}
	var got string
	if err := reopened.QueryRow(`SELECT value FROM foundation_probe`).Scan(&got); err != nil || got != marker {
		reopened.Close()
		t.Fatalf("encrypted marker read failed: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(context.Background(), cfg, nil); err != shared.ErrKeyUnavailable {
		t.Fatalf("missing key error=%v", err)
	}

	wrongBytes := append([]byte(nil), keyBytes...)
	wrongBytes[0] ^= 0xff
	wrong := shared.StaticTestKey(wrongBytes)
	if reopened, err := Open(context.Background(), cfg, wrong); err == nil {
		reopened.Close()
		t.Fatal("wrong SQLCipher key unexpectedly opened the database")
	}
	if reopened, err := Open(context.Background(), cfg, key); err != nil {
		t.Fatal(err)
	} else {
		defer reopened.Close()
	}
}
