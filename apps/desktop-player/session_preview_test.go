package main

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
)

type sessionPreviewTestProvider struct {
	mu       sync.Mutex
	opened   bool
	closed   bool
	previews int
}

func (p *sessionPreviewTestProvider) Info() camera.Info {
	return camera.Info{Name: "test", Capabilities: camera.Capabilities{Preview: true, StillCapture: true}}
}
func (p *sessionPreviewTestProvider) Open(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.opened = true
	return ctx.Err()
}
func (p *sessionPreviewTestProvider) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed, p.opened = true, false
	return nil
}
func (p *sessionPreviewTestProvider) Preview(ctx context.Context) ([]byte, error) {
	p.mu.Lock()
	p.previews++
	p.mu.Unlock()
	return []byte{0xff, 0xd8, 0xff, 0xd9}, ctx.Err()
}
func (p *sessionPreviewTestProvider) Capture(ctx context.Context, req camera.CaptureRequest) (camera.CaptureResult, error) {
	if err := os.WriteFile(req.OutputPath, []byte("capture"), 0o600); err != nil {
		return camera.CaptureResult{}, err
	}
	return camera.CaptureResult{Sequence: req.Sequence, Path: req.OutputPath}, nil
}

func TestSessionPreviewProviderPublishesFromActiveCameraAndCloses(t *testing.T) {
	base := &sessionPreviewTestProvider{}
	frames := make(chan sessionCameraPreviewFrame, 4)
	provider := newSessionPreviewProvider(base, func(frame sessionCameraPreviewFrame) { frames <- frame })

	if err := provider.Open(context.Background()); err != nil {
		t.Fatalf("Open: %v", err)
	}
	select {
	case frame := <-frames:
		if frame.Sequence != 1 || frame.DataURL != "data:image/jpeg;base64,/9j/2Q==" {
			t.Fatalf("unexpected preview frame: %+v", frame)
		}
	case <-time.After(time.Second):
		t.Fatal("session preview did not publish its initial frame")
	}

	path := filepath.Join(t.TempDir(), "capture.jpg")
	got, err := provider.Capture(context.Background(), camera.CaptureRequest{Sequence: 1, OutputPath: path})
	if err != nil {
		t.Fatalf("Capture: %v", err)
	}
	if got.Path != path {
		t.Fatalf("capture path = %q, want %q", got.Path, path)
	}

	if err := provider.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	base.mu.Lock()
	defer base.mu.Unlock()
	if !base.closed || base.opened {
		t.Fatalf("underlying camera close state: closed=%v opened=%v", base.closed, base.opened)
	}
	if base.previews < 1 {
		t.Fatal("expected preview to use the active camera provider")
	}
}
