package database

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func secureTestDatabaseRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "app-database")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(root, 0700); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(root)
		if err != nil || info.Mode().Perm() != 0700 {
			t.Fatalf("secure test root permissions are not 0700: %v", err)
		}
	}
	return root
}

func TestPrepareDatabasePathCreatesPrivateParent(t *testing.T) {
	root := secureTestDatabaseRoot(t)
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

func TestPrepareDatabasePathRejectsInsecureRootPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix mode permissions are not Windows ACL verification")
	}
	for _, mode := range []os.FileMode{0755, 0777} {
		root := secureTestDatabaseRoot(t)
		if err := os.Chmod(root, mode); err != nil {
			t.Fatal(err)
		}
		if _, err := PrepareDatabasePathWithin(root, filepath.Join(root, "db.sqlite3")); err == nil {
			t.Fatalf("expected root mode %o to be rejected", mode)
		}
	}
}

func TestPrepareDatabasePathRejectsInsecureExistingNestedDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix mode permissions are not Windows ACL verification")
	}
	root := secureTestDatabaseRoot(t)
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareDatabasePathWithin(root, filepath.Join(nested, "db.sqlite3")); err == nil {
		t.Fatal("expected insecure nested directory to be rejected")
	}
}

func TestPrepareDatabasePathRejectsTraversal(t *testing.T) {
	root := secureTestDatabaseRoot(t)
	if _, err := PrepareDatabasePathWithin(root, filepath.Join(root, "..", "outside.sqlite3")); err == nil {
		t.Fatal("expected path outside application root to be rejected")
	}
}

func TestPrepareDatabasePathRejectsMissingAndBoundaryConfusion(t *testing.T) {
	if _, err := PrepareDatabasePathWithin("", "db.sqlite3"); err == nil {
		t.Fatal("expected missing root error")
	}
	root := secureTestDatabaseRoot(t)
	confusing := root + "-sibling"
	if err := os.Mkdir(confusing, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareDatabasePathWithin(root, filepath.Join(confusing, "db.sqlite3")); err == nil {
		t.Fatal("expected sibling root to be rejected")
	}
}

func TestPrepareDatabasePathRejectsNonDirectoryAncestorAndUnsafeDatabaseFile(t *testing.T) {
	root := secureTestDatabaseRoot(t)
	ancestor := filepath.Join(root, "not-a-directory")
	if err := os.WriteFile(ancestor, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareDatabasePathWithin(root, filepath.Join(ancestor, "db.sqlite3")); err == nil {
		t.Fatal("expected non-directory ancestor rejection")
	}
	databasePath := filepath.Join(root, "existing.sqlite3")
	if err := os.WriteFile(databasePath, []byte("db"), 0640); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		t.Skip("Unix mode permissions are not Windows ACL verification")
	}
	if _, err := PrepareDatabasePathWithin(root, databasePath); err == nil {
		t.Fatal("expected insecure database file rejection")
	}
}

func TestPrepareDatabasePathRejectsParentSymlink(t *testing.T) {
	root := secureTestDatabaseRoot(t)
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

func TestValidateDatabaseSidecarsRejectsUnsafeEntries(t *testing.T) {
	root := secureTestDatabaseRoot(t)
	path := filepath.Join(root, "local.sqlite3")
	if err := os.WriteFile(path+"-wal", []byte("sidecar"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDatabaseSidecars(path); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, ".local.sqlite3.migrate.lock")
	if err := os.Symlink(path, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := ValidateDatabaseSidecars(path); err == nil {
		t.Fatal("expected migration lock symlink rejection")
	}
}

func TestValidateDatabaseSidecarsRejectsSpecialFiles(t *testing.T) {
	root := secureTestDatabaseRoot(t)
	path := filepath.Join(root, "local.sqlite3")
	if err := os.Mkdir(path+"-shm", 0700); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDatabaseSidecars(path); err == nil {
		t.Fatal("expected directory sidecar rejection")
	}
}

func TestValidatePrivateFileRequiresOwnerOnlyPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix mode bits do not establish Windows ACL security")
	}
	path := filepath.Join(t.TempDir(), "local.sqlite3")
	if err := os.WriteFile(path, []byte("database"), 0640); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePrivateFile(path); err == nil {
		t.Fatal("expected unsafe permission rejection")
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePrivateFile(path); err != nil {
		t.Fatal(err)
	}
}
