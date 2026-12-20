package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExportPhotoToPathCopiesFinalizedJPEGWithoutChangingLocalSave(t *testing.T) {
	app := NewApp()
	root := t.TempDir()
	app.outputDir = filepath.Join(root, "photos")
	app.framePath = filepath.Join(root, "frame.json")
	app.workDir = filepath.Join(root, "sessions")
	sessionID := "0123456789abcdef0123456789abcdef"
	sessionDir := filepath.Join(app.outputDir, sessionID)
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(sessionDir, "photo.jpg")
	payload := []byte("finalized-jpeg")
	if err := os.WriteFile(local, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(root, "usb", "export.jpg")
	if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := app.exportPhotoToPath(sessionID, destination)
	if err != nil {
		t.Fatalf("exportPhotoToPath: %v", err)
	}
	if got != destination {
		t.Fatalf("path=%q want %q", got, destination)
	}
	for _, path := range []string{local, destination} {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != string(payload) {
			t.Fatalf("%s data=%q err=%v", path, data, err)
		}
	}
}

func TestExportPhotoToPathRejectsInvalidOrMissingLocalSession(t *testing.T) {
	app := NewApp()
	app.outputDir = t.TempDir()
	app.framePath = filepath.Join(t.TempDir(), "frame.json")
	app.workDir = t.TempDir()
	if _, err := app.exportPhotoToPath("../escape", filepath.Join(t.TempDir(), "out.jpg")); err == nil {
		t.Fatal("expected invalid session ID rejection")
	}
	if _, err := app.exportPhotoToPath("0123456789abcdef0123456789abcdef", filepath.Join(t.TempDir(), "out.jpg")); err == nil {
		t.Fatal("expected missing finalized photo rejection")
	}
}

func TestListExportablePhotosOnlyReturnsFinalizedLocalJPEGs(t *testing.T) {
	app := NewApp()
	root := t.TempDir()
	app.outputDir = filepath.Join(root, "photos")
	app.framePath = filepath.Join(root, "frame.json")
	app.workDir = filepath.Join(root, "sessions")
	validID := "0123456789abcdef0123456789abcdef"
	validDir := filepath.Join(app.outputDir, validID)
	if err := os.MkdirAll(validDir, 0o700); err != nil {
		t.Fatal(err)
	}
	payload := []byte("finalized-local-jpeg")
	if err := os.WriteFile(filepath.Join(validDir, "photo.jpg"), payload, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(app.outputDir, "fedcba9876543210fedcba9876543210"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(app.outputDir, "not-a-session"), 0o700); err != nil {
		t.Fatal(err)
	}

	photos, err := app.ListExportablePhotos()
	if err != nil {
		t.Fatalf("ListExportablePhotos: %v", err)
	}
	if len(photos) != 1 {
		t.Fatalf("photos=%+v, want exactly one finalized photo", photos)
	}
	if photos[0].SessionID != validID || photos[0].SizeBytes != int64(len(payload)) || photos[0].SavedAt.IsZero() {
		t.Fatalf("unexpected exportable photo metadata: %+v", photos[0])
	}
}
