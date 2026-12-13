package output

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestExportJPEGPublishesFinalizedBytesAndPreservesSource(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "photo.jpg")
	destination := filepath.Join(root, "usb", "export.jpg")
	if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
		t.Fatal(err)
	}
	payload := []byte("finalized-jpeg-payload")
	if err := os.WriteFile(source, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ExportJPEG(context.Background(), source, destination)
	if err != nil {
		t.Fatalf("ExportJPEG: %v", err)
	}
	if got != destination {
		t.Fatalf("path=%q want %q", got, destination)
	}
	for _, path := range []string{source, destination} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if string(data) != string(payload) {
			t.Fatalf("%s content changed: %q", path, data)
		}
	}
}

func TestExportJPEGRefusesOverwriteAndPreservesExistingFile(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.jpg")
	destination := filepath.Join(root, "existing.jpg")
	if err := os.WriteFile(source, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportJPEG(context.Background(), source, destination); err == nil {
		t.Fatal("expected no-overwrite refusal")
	}
	got, err := os.ReadFile(destination)
	if err != nil || string(got) != "keep" {
		t.Fatalf("existing destination changed: %q, %v", got, err)
	}
}

func TestExportJPEGRejectsSourceAliasAndInvalidInputs(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.jpg")
	if err := os.WriteFile(source, []byte("jpeg"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportJPEG(context.Background(), source, source); err == nil {
		t.Fatal("expected source alias rejection")
	}
	if _, err := ExportJPEG(context.Background(), source, filepath.Join(root, "export.png")); err == nil {
		t.Fatal("expected non-JPEG rejection")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ExportJPEG(ctx, source, filepath.Join(root, "cancelled.jpg")); !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v, want canceled", err)
	}
	if _, err := os.Stat(filepath.Join(root, "cancelled.jpg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cancelled export unexpectedly exists: %v", err)
	}
}
