package database

import (
	"fmt"
	"os"
	"path/filepath"
)

func PrepareDatabasePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("database path is required")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("database path is invalid")
	}
	if info, err := os.Lstat(abs); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return "", fmt.Errorf("database path is not a regular file")
		}
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("database path cannot be inspected")
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0700); err != nil {
		return "", fmt.Errorf("database directory cannot be prepared")
	}
	return abs, nil
}
