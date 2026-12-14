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
	if err := validateAncestorComponents(rootAbs); err != nil {
		return "", err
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
			return "", fmt.Errorf("database directory cannot be prepared")
		}
	}
	if err := rejectUnsafeExistingPath(abs, true); err != nil {
		return "", err
	}
	return abs, nil
}

// MigrationLockPath is the single source of truth for the per-database lock
// path. Sidecar validation and migration locking inspect the same file.
func MigrationLockPath(path string) string {
	return filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".migrate.lock")
}

func validateAncestorComponents(path string) error {
	volume := filepath.VolumeName(path)
	current := volume + string(filepath.Separator)
	remainder := strings.TrimPrefix(path, volume)
	for _, part := range strings.Split(strings.Trim(remainder, string(filepath.Separator)), string(filepath.Separator)) {
		if part == "" {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("database path cannot be inspected")
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("database path contains an unsafe ancestor")
		}
	}
	return nil
}

func mkdirPrivate(path string) error {
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("database root cannot be a symbolic link")
	}
	if err := os.MkdirAll(path, 0700); err != nil {
		return fmt.Errorf("database directory cannot be prepared")
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return fmt.Errorf("database root is not a directory")
	} else if runtime.GOOS != "windows" && info.Mode().Perm() != 0700 {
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
		return fmt.Errorf("database path cannot be inspected")
	}
	if info.Mode()&os.ModeSymlink != 0 || !final && !info.IsDir() || final && !info.Mode().IsRegular() {
		return fmt.Errorf("database path contains an unsafe file type")
	}
	if runtime.GOOS != "windows" {
		if !final && info.Mode().Perm() != 0700 {
			return fmt.Errorf("database directory permissions are too permissive")
		}
		if final && info.Mode().Perm() != 0600 {
			return fmt.Errorf("database file permissions are unsafe")
		}
	}
	return nil
}

// ValidateDatabaseSidecars rejects pre-existing symlinks or special files that
// a database driver could otherwise open beside the main database.
func ValidateDatabaseSidecars(path string) error {
	for _, sidecar := range []string{path + "-wal", path + "-shm", path + "-journal", MigrationLockPath(path)} {
		if err := rejectUnsafeExistingPath(sidecar, true); err != nil {
			return fmt.Errorf("database sidecar is unsafe")
		}
	}
	return nil
}

// EnforceDatabaseSidecarPermissions protects sidecars created during an open.
// Pre-existing unsafe sidecars must be rejected by ValidateDatabaseSidecars
// before the database driver is opened.
func EnforceDatabaseSidecarPermissions(path string) error {
	for _, sidecar := range []string{path + "-wal", path + "-shm", path + "-journal", MigrationLockPath(path)} {
		info, err := os.Lstat(sidecar)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("database sidecar is unsafe")
		}
		if runtime.GOOS != "windows" {
			if err := os.Chmod(sidecar, 0600); err != nil {
				return fmt.Errorf("database sidecar permissions cannot be enforced")
			}
		}
	}
	return ValidateDatabaseSidecars(path)
}

// ValidatePrivateFile verifies Unix permission boundaries. Windows ACLs are
// platform-specific and require host ACL enforcement; Unix mode bits do not
// establish equivalent Windows protection.
func ValidatePrivateFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("database file cannot be inspected")
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("database file has an unsafe type")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		return fmt.Errorf("database file permissions are unsafe")
	}
	return nil
}

// The final file is not created here. The SQLCipher opener creates it with an
// owner-only mode before the first keyed connection. A same-user TOCTOU window
// remains; callers must use a private directory and trust the OS account.
