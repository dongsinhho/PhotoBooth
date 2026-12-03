//go:build !windows && !linux

package config

import (
	"fmt"
	"path/filepath"
	"strings"
)

// NormalizeStoragePathNames returns the cleaned absolute path without
// following symlinks or mount-point redirections.
func NormalizeStoragePathNames(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("storage path is required")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve storage path names: %w", err)
	}
	return filepath.Clean(absolute), nil
}

// macOS and other platforms still need mount/filesystem classification before
// local mode can claim to reject network-backed storage.
func canonicalLocalStoragePath(path string) (string, error) {
	return filepath.Abs(filepath.Clean(path))
}

func validateLocalStoragePath(string) error { return nil }
