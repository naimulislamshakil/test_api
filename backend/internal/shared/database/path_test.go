package database

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPrepareDatabasePathCreatesPrivateParent(t *testing.T) {
	root := t.TempDir()
	path, err := PrepareDatabasePath(filepath.Join(root, "nested", "local.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(path) {
		t.Fatalf("path is not absolute: %s", path)
	}
	info, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		t.Fatalf("database parent is too permissive: %o", info.Mode().Perm())
	}
}
