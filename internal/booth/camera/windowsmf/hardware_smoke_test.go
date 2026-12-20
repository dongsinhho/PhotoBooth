//go:build windows

package windowsmf

import (
	"bytes"
	"context"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
)

// This opt-in test uses the physical Logitech B525. It is skipped in CI and
// ordinary unit runs; enable it explicitly on the booth PC with
// PHOTOBOOTH_RUN_CAMERA_HARDWARE_TEST=1.
func TestHardwareB525ActivePreviewAndStillCaptureSmoke(t *testing.T) {
	if os.Getenv("PHOTOBOOTH_RUN_CAMERA_HARDWARE_TEST") != "1" {
		t.Skip("set PHOTOBOOTH_RUN_CAMERA_HARDWARE_TEST=1 to access the physical B525")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	provider := New(Options{DeviceID: "B525 HD Webcam", Width: 1280, Height: 720, FPS: 30})
	var preview camera.PreviewProvider = provider
	if err := provider.Open(ctx); err != nil {
		t.Fatalf("open physical B525: %v", err)
	}
	t.Cleanup(func() {
		if err := provider.Close(); err != nil {
			t.Errorf("close physical B525: %v", err)
		}
	})

	for frame := 1; frame <= 5; frame++ {
		data, err := preview.Preview(ctx)
		if err != nil {
			t.Fatalf("read live preview frame %d: %v", frame, err)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode live preview frame %d: %v", frame, err)
		}
		if cfg.Width != 1280 || cfg.Height != 720 {
			t.Fatalf("preview frame %d dimensions=%dx%d, want 1280x720", frame, cfg.Width, cfg.Height)
		}
		time.Sleep(100 * time.Millisecond)
	}

	outputDir := t.TempDir()
	outputPath := filepath.Join(outputDir, "physical-b525.jpg")
	result, err := provider.Capture(ctx, camera.CaptureRequest{
		Sequence: 1, Width: 1280, Height: 720, OutputPath: outputPath,
	})
	if err != nil {
		t.Fatalf("capture still from the same open provider after preview: %v", err)
	}
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read captured still: %v", err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode captured still: %v", err)
	}
	if cfg.Width != 1280 || cfg.Height != 720 {
		t.Fatalf("captured still dimensions=%dx%d, want 1280x720", cfg.Width, cfg.Height)
	}
}
