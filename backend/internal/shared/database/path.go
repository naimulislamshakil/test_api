package database

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func PrepareDatabasePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("database path is required")
	}
	return prepareDatabasePath(path, filepath.Dir(path))
}

// PrepareDatabasePathWithin resolves a database path under an application-owned
// root and rejects traversal, symlinks, and unsafe path components.
func PrepareDatabasePathWithin(root, path string) (string, error) {
	if root == "" {
		return "", fmt.Errorf("database root is required")
	}
	return prepareDatabasePath(path, root)
}

func prepareDatabasePath(path, root string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("database path is invalid")
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("database root is invalid")
	}
	rel, err := filepath.Rel(rootAbs, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("database path is outside the application-owned root")
	}
	if err := mkdirPrivate(rootAbs); err != nil {
		return "", err
	}
	current := rootAbs
	parts := strings.Split(rel, string(filepath.Separator))
	for _, part := range parts[:len(parts)-1] {
		current = filepath.Join(current, part)
		if err := rejectUnsafeExistingPath(current, false); err != nil {
			return "", err
		}
		if err := os.MkdirAll(current, 0700); err != nil {
			return "", fmt.Errorf("database directory cannot be prepared: %w", err)
		}
	}
	if err := rejectUnsafeExistingPath(abs, true); err != nil {
		return "", err
	}
	return abs, nil
}

func mkdirPrivate(path string) error {
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("database root cannot be a symbolic link")
	}
	if err := os.MkdirAll(path, 0700); err != nil {
		return fmt.Errorf("database directory cannot be prepared: %w", err)
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return fmt.Errorf("database root is not a directory")
	} else if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("database root permissions are too permissive")
	}
	return nil
}

func rejectUnsafeExistingPath(path string, final bool) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("database path cannot be inspected: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !final && !info.IsDir() || final && !info.Mode().IsRegular() {
		return fmt.Errorf("database path contains an unsafe file type")
	}
	if !final && runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("database directory permissions are too permissive")
	}
	return nil
}

// ValidateDatabaseSidecars rejects pre-existing symlinks or special files that
// a database driver could otherwise open beside the main database.
func ValidateDatabaseSidecars(path string) error {
	for _, suffix := range []string{"-wal", "-shm", "-journal", ".migrate.lock"} {
		if err := rejectUnsafeExistingPath(path+suffix, true); err != nil {
			return fmt.Errorf("database sidecar is unsafe")
		}
	}
	return nil
}

// The final file is intentionally not created here. The SQLCipher driver must
// create it with the encryption key on its first connection. This leaves a
// small same-user TOCTOU window; callers must use a private directory and treat
// the operating system account as trusted.
