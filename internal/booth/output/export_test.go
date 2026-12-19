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

func TestExportJPEGConcurrentDestinationPublishesOneCompleteFile(t *testing.T) {
	root := t.TempDir()
	destination := filepath.Join(root, "export.jpg")
	payloads := [][]byte{[]byte("first finalized photo"), []byte("second finalized photo")}
	sources := []string{filepath.Join(root, "first.jpg"), filepath.Join(root, "second.jpg")}
	for i := range sources {
		if err := os.WriteFile(sources[i], payloads[i], 0o600); err != nil {
			t.Fatal(err)
		}
	}
	start := make(chan struct{})
	errs := make(chan error, len(sources))
	for _, source := range sources {
		go func(path string) { <-start; _, err := ExportJPEG(context.Background(), path, destination); errs <- err }(source)
	}
	close(start)
	successes, collisions := 0, 0
	for range sources {
		err := <-errs
		if err == nil {
			successes++
		} else if errors.Is(err, os.ErrExist) {
			collisions++
		} else {
			t.Fatalf("unexpected export error: %v", err)
		}
	}
	if successes != 1 || collisions != 1 {
		t.Fatalf("successes=%d collisions=%d", successes, collisions)
	}
	got, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payloads[0]) && string(got) != string(payloads[1]) {
		t.Fatalf("destination is not a complete source: %q", got)
	}
	for i, source := range sources {
		got, err := os.ReadFile(source)
		if err != nil || string(got) != string(payloads[i]) {
			t.Fatalf("source changed: %s: %v", source, err)
		}
	}
	partials, err := filepath.Glob(filepath.Join(root, ".photobooth-export-*.partial"))
	if err != nil || len(partials) != 0 {
		t.Fatalf("temporary exports remain: %v, %v", partials, err)
	}
}

func TestExportJPEGUnavailableDestinationCanBeRetried(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.jpg")
	payload := []byte("unchanged finalized photo")
	if err := os.WriteFile(source, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "unavailable")
	destination := filepath.Join(dir, "export.jpg")
	if _, err := ExportJPEG(context.Background(), source, destination); err == nil {
		t.Fatal("expected unavailable destination to fail")
	}
	if got, err := os.ReadFile(source); err != nil || string(got) != string(payload) {
		t.Fatalf("source changed: %v", err)
	}
	if _, err := os.Stat(destination); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected destination: %v", err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportJPEG(context.Background(), source, destination); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if got, err := os.ReadFile(destination); err != nil || string(got) != string(payload) {
		t.Fatalf("retry output mismatch: %v", err)
	}
}
