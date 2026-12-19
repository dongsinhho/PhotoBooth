//go:build linux

package output

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// PHOTOBOOTH_DISKFULL_TEST_ROOT must name an empty, disposable 2 MiB tmpfs.
// These opt-in tests deliberately fill it and must never use a real data volume.
func realDiskFullRoot(t *testing.T) string {
	t.Helper()
	root := os.Getenv("PHOTOBOOTH_DISKFULL_TEST_ROOT")
	if root == "" {
		t.Skip("requires an isolated disposable 2 MiB tmpfs")
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() {
		t.Fatalf("test root must be a directory: %v", err)
	}
	var fs unix.Statfs_t
	if err := unix.Statfs(root, &fs); err != nil {
		t.Fatal(err)
	}
	if uint64(fs.Type) != 0x01021994 || fs.Blocks*uint64(fs.Bsize) != 2*1024*1024 {
		t.Fatal("test root must be an isolated 2 MiB tmpfs")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("test root must be an empty disposable tmpfs: entries=%d err=%v", len(entries), err)
	}
	return root
}

func TestLocalSaveRealDiskFullAndRetry(t *testing.T) {
	root := realDiskFullRoot(t)
	// Keep the temporary source outside the constrained filesystem.
	source := filepath.Join(t.TempDir(), "rendered.jpg")
	payload := bytes.Repeat([]byte("photobooth-test-data"), 75*1024)
	if err := os.WriteFile(source, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	filler := filepath.Join(root, "test-filler")
	if err := os.WriteFile(filler, bytes.Repeat([]byte{0x5a}, 1024*1024), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(filler) })
	provider := NewLocal(filepath.Join(root, "output"))
	if _, err := provider.Save(context.Background(), testSessionID, source); !errors.Is(err, ErrInsufficientStorage) {
		t.Fatalf("expected real ENOSPC classification, got %v", err)
	}
	finalPath := filepath.Join(root, "output", testSessionID, "photo.jpg")
	if _, err := os.Stat(finalPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected published file: %v", err)
	}
	files, err := os.ReadDir(filepath.Dir(finalPath))
	if err != nil || len(files) != 0 {
		t.Fatalf("partial output remains: %v, %v", files, err)
	}
	if got, err := os.ReadFile(source); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("source changed: %v", err)
	}
	if err := os.Remove(filler); err != nil {
		t.Fatal(err)
	}
	path, err := provider.Save(context.Background(), testSessionID, source)
	if err != nil {
		t.Fatalf("retry after space recovery: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("retry output mismatch: %v", err)
	}
}

func TestExportJPEGRealDiskFullAndRetry(t *testing.T) {
	root := realDiskFullRoot(t)
	source := filepath.Join(t.TempDir(), "photo.jpg")
	payload := bytes.Repeat([]byte("photobooth-export"), 90*1024)
	if err := os.WriteFile(source, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	filler := filepath.Join(root, "test-filler")
	if err := os.WriteFile(filler, bytes.Repeat([]byte{0x5a}, 1024*1024), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(filler) })
	destination := filepath.Join(root, "export.jpg")
	if _, err := ExportJPEG(context.Background(), source, destination); !errors.Is(err, unix.ENOSPC) {
		t.Fatalf("expected real ENOSPC during export, got %v", err)
	}
	if _, err := os.Stat(destination); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected published export: %v", err)
	}
	partials, err := filepath.Glob(filepath.Join(root, ".photobooth-export-*.partial"))
	if err != nil || len(partials) != 0 {
		t.Fatalf("partial export remains: %v, %v", partials, err)
	}
	if got, err := os.ReadFile(source); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("source changed: %v", err)
	}
	if err := os.Remove(filler); err != nil {
		t.Fatal(err)
	}
	path, err := ExportJPEG(context.Background(), source, destination)
	if err != nil {
		t.Fatalf("retry after space recovery: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("retry output mismatch: %v", err)
	}
}
