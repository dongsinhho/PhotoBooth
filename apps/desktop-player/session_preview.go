package main

import (
	"context"
	"encoding/base64"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
)

const (
	sessionCameraPreviewEventName = "photo-session-camera-preview-frame"
	sessionCameraPreviewInterval  = 200 * time.Millisecond
	maxSessionCameraPreviewBytes  = 8 << 20
)

type sessionCameraPreviewFrame struct {
	Sequence uint64 `json:"sequence"`
	DataURL  string `json:"data_url"`
}

// sessionPreviewProvider keeps live framing on the exact provider instance
// owned by the workflow. Preview and Capture are serialized by the underlying
// provider/recovery wrapper, so the session never opens a competing camera.
type sessionPreviewProvider struct {
	provider camera.Provider
	preview  camera.PreviewProvider
	publish  func(sessionCameraPreviewFrame)

	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
	seq    atomic.Uint64
}

var _ camera.Provider = (*sessionPreviewProvider)(nil)

func newSessionPreviewProvider(provider camera.Provider, publish func(sessionCameraPreviewFrame)) camera.Provider {
	preview, ok := provider.(camera.PreviewProvider)
	if !ok || publish == nil {
		return provider
	}
	return &sessionPreviewProvider{provider: provider, preview: preview, publish: publish}
}

func (p *sessionPreviewProvider) Info() camera.Info { return p.provider.Info() }

func (p *sessionPreviewProvider) Open(ctx context.Context) error {
	if err := p.provider.Open(ctx); err != nil {
		return err
	}
	previewCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	p.mu.Lock()
	if p.cancel != nil {
		p.mu.Unlock()
		cancel()
		_ = p.provider.Close()
		return errors.New("session camera preview is already running")
	}
	p.cancel, p.done = cancel, done
	p.mu.Unlock()
	go p.runPreview(previewCtx, done)
	return nil
}

func (p *sessionPreviewProvider) runPreview(ctx context.Context, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(sessionCameraPreviewInterval)
	defer ticker.Stop()

	p.publishFrame(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.publishFrame(ctx)
		}
	}
}

func (p *sessionPreviewProvider) publishFrame(ctx context.Context) {
	frame, err := p.preview.Preview(ctx)
	if err != nil || len(frame) == 0 || len(frame) > maxSessionCameraPreviewBytes || ctx.Err() != nil {
		return
	}
	p.publish(sessionCameraPreviewFrame{
		Sequence: p.seq.Add(1),
		DataURL:  "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(frame),
	})
}

func (p *sessionPreviewProvider) Capture(ctx context.Context, req camera.CaptureRequest) (camera.CaptureResult, error) {
	return p.provider.Capture(ctx, req)
}

func (p *sessionPreviewProvider) Close() error {
	p.mu.Lock()
	cancel, done := p.cancel, p.done
	p.cancel, p.done = nil, nil
	p.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
	return p.provider.Close()
}
