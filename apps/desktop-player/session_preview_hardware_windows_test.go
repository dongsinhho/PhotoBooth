//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
	"github.com/dongsinhho/PhotoBooth/internal/booth/camera/windowsmf"
)

// This opt-in hardware test verifies the exact session preview wrapper used
// by Wails, with the physical B525 and still capture sharing one provider.
func TestHardwareB525SessionPreviewAndStillCaptureSmoke(t *testing.T) {
	if os.Getenv("PHOTOBOOTH_RUN_CAMERA_HARDWARE_TEST") != "1" {
		t.Skip("set PHOTOBOOTH_RUN_CAMERA_HARDWARE_TEST=1 to access the physical B525")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	base := windowsmf.New(windowsmf.Options{DeviceID: "B525 HD Webcam", Width: 1280, Height: 720, FPS: 30})
	frames := make(chan sessionCameraPreviewFrame, 16)
	wrapped := newSessionPreviewProvider(base, func(frame sessionCameraPreviewFrame) {
		select {
		case frames <- frame:
		default:
		}
	})
	if err := wrapped.Open(ctx); err != nil {
		t.Fatalf("open session preview provider on physical B525: %v", err)
	}
	t.Cleanup(func() {
		if err := wrapped.Close(); err != nil {
			t.Errorf("close session preview provider: %v", err)
		}
	})

	lastSequence := uint64(0)
	for index := 1; index <= 4; index++ {
		select {
		case frame := <-frames:
			if frame.Sequence <= lastSequence || !strings.HasPrefix(frame.DataURL, "data:image/jpeg;base64,") {
				t.Fatalf("invalid session preview frame: %+v", frame)
			}
			lastSequence = frame.Sequence
			encoded := strings.TrimPrefix(frame.DataURL, "data:image/jpeg;base64,")
			data, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatalf("decode preview data URL: %v", err)
			}
			cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("decode preview JPEG: %v", err)
			}
			if cfg.Width != 1280 || cfg.Height != 720 {
				t.Fatalf("preview dimensions=%dx%d, want 1280x720", cfg.Width, cfg.Height)
			}
		case <-ctx.Done():
			t.Fatalf("timed out waiting for session preview frame %d: %v", index, ctx.Err())
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for session preview frame %d", index)
		}
	}

	outputPath := filepath.Join(t.TempDir(), "session-still.jpg")
	result, err := wrapped.Capture(ctx, camera.CaptureRequest{
		Sequence: 1, Width: 1280, Height: 720, OutputPath: outputPath,
	})
	if err != nil {
		t.Fatalf("capture still while session preview is active: %v", err)
	}
	still, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read session still: %v", err)
	}
	stillConfig, err := jpeg.DecodeConfig(bytes.NewReader(still))
	if err != nil {
		t.Fatalf("decode session still: %v", err)
	}
	if stillConfig.Width != 1280 || stillConfig.Height != 720 {
		t.Fatalf("still dimensions=%dx%d, want 1280x720", stillConfig.Width, stillConfig.Height)
	}

	select {
	case frame := <-frames:
		if frame.Sequence <= lastSequence {
			t.Fatalf("preview did not continue after still capture: previous=%d next=%d", lastSequence, frame.Sequence)
		}
	case <-ctx.Done():
		t.Fatal("session preview stopped after still capture")
	case <-time.After(5 * time.Second):
		t.Fatal("session preview did not resume after still capture")
	}
}
