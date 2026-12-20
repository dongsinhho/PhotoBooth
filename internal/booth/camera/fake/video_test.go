package fake

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
)

func TestSyntheticVideoRecordingProviderLifecycle(t *testing.T) {
	provider := New()
	var recorder camera.VideoRecordingProvider = provider
	request := camera.VideoRecordingRequest{
		OutputPath: filepath.Join(t.TempDir(), "session.fakevideo"),
		Width:      640, Height: 480, FPS: 15,
		MaxDuration: 5 * time.Second, MaxBytes: 4096,
	}
	if err := recorder.StartVideoRecording(context.Background(), request); err == nil {
		t.Fatal("recording must not start while the camera is closed")
	}
	if err := provider.Open(context.Background()); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if !provider.Info().Capabilities.VideoRecording {
		t.Fatal("synthetic provider must explicitly advertise its test recording capability")
	}
	if err := recorder.StartVideoRecording(context.Background(), request); err != nil {
		t.Fatalf("StartVideoRecording: %v", err)
	}
	if err := recorder.StartVideoRecording(context.Background(), request); err == nil {
		t.Fatal("a second recording must not start while one is active")
	}
	result, err := recorder.StopVideoRecording(context.Background())
	if err != nil {
		t.Fatalf("StopVideoRecording: %v", err)
	}
	if result.Path != request.OutputPath || result.StartedAt.IsZero() || result.EndedAt.Before(result.StartedAt) ||
		result.SizeBytes <= 0 || result.SizeBytes > request.MaxBytes ||
		result.MediaType != "application/x-photobooth-synthetic-video" {
		t.Fatalf("unexpected synthetic video result: %+v", result)
	}
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read synthetic output: %v", err)
	}
	if !strings.HasPrefix(string(data), "PHOTOBOOTH-SYNTHETIC-VIDEO") {
		t.Fatalf("synthetic output header = %q", data)
	}
	if _, err := recorder.StopVideoRecording(context.Background()); err == nil {
		t.Fatal("stopping without an active recording must fail")
	}
	if err := provider.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestSyntheticVideoRecordingEnforcesRequestBounds(t *testing.T) {
	provider := New()
	if err := provider.Open(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer provider.Close()
	for _, request := range []camera.VideoRecordingRequest{
		{OutputPath: "video.fake", Width: 640, Height: 480, FPS: 15, MaxDuration: time.Second, MaxBytes: 8},
		{OutputPath: filepath.Join(t.TempDir(), "video.fake"), Width: 640, Height: 480, FPS: 15, MaxDuration: 0, MaxBytes: 4096},
	} {
		if err := provider.StartVideoRecording(context.Background(), request); err == nil {
			t.Fatalf("invalid request should be rejected: %+v", request)
		}
	}
}
