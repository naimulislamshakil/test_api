package database

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPrepareDatabasePathCreatesPrivateParent(t *testing.T) {
	root := t.TempDir()
	path, err := PrepareDatabasePathWithin(root, filepath.Join(root, "nested", "local.sqlite3"))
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

func TestPrepareDatabasePathRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	if _, err := PrepareDatabasePathWithin(root, filepath.Join(root, "..", "outside.sqlite3")); err == nil {
		t.Fatal("expected path outside application root to be rejected")
	}
}

func TestPrepareDatabasePathRejectsParentSymlink(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(t.TempDir(), "target")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := PrepareDatabasePathWithin(root, filepath.Join(link, "db.sqlite3")); err == nil {
		t.Fatal("expected parent symlink to be rejected")
	}
}
