package session

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type testPhotoTriggerAdapter struct {
	source   string
	events   chan PhotoTriggerEvent
	startErr error
	mu       sync.Mutex
	started  bool
	closed   int
}

func (a *testPhotoTriggerAdapter) Source() string { return a.source }
func (a *testPhotoTriggerAdapter) Start(context.Context) (<-chan PhotoTriggerEvent, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.started = true
	if a.startErr != nil {
		return nil, a.startErr
	}
	return a.events, nil
}
func (a *testPhotoTriggerAdapter) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closed++
	return nil
}
func (a *testPhotoTriggerAdapter) closeCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.closed
}

func TestStartPhotoTriggerAdaptersFunnelIntoUnifiedTriggerChannel(t *testing.T) {
	events := make(chan PhotoTriggerEvent, 1)
	events <- PhotoTriggerEvent{ID: "hid-001", Source: "spoofed", OccurredAt: time.Now().UTC()}
	adapter := &testPhotoTriggerAdapter{source: "accessory", events: events}
	output := make(chan PhotoTriggerEvent, 1)
	cleanup, err := StartPhotoTriggerAdapters(context.Background(), output, adapter)
	if err != nil {
		t.Fatalf("StartPhotoTriggerAdapters: %v", err)
	}
	select {
	case got := <-output:
		if got.ID != "hid-001" || got.Source != "accessory" || got.OccurredAt.IsZero() {
			t.Fatalf("forwarded trigger = %+v; adapter source must be authoritative", got)
		}
	case <-time.After(time.Second):
		t.Fatal("accessory event was not forwarded to the unified trigger channel")
	}
	if err := cleanup(); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if adapter.closeCount() != 1 {
		t.Fatalf("adapter close count = %d, want 1", adapter.closeCount())
	}
}

func TestStartPhotoTriggerAdaptersRejectsDuplicateSourcesAndClosesStartedAdapters(t *testing.T) {
	first := &testPhotoTriggerAdapter{source: "accessory", events: make(chan PhotoTriggerEvent)}
	second := &testPhotoTriggerAdapter{source: " accessory ", events: make(chan PhotoTriggerEvent)}
	_, err := StartPhotoTriggerAdapters(context.Background(), make(chan PhotoTriggerEvent, 1), first, second)
	if err == nil {
		t.Fatal("duplicate adapter source should be rejected")
	}
	if first.closeCount() != 1 || second.closeCount() != 0 {
		t.Fatalf("close counts first=%d second=%d; only already-started adapters must close", first.closeCount(), second.closeCount())
	}
}

func TestStartPhotoTriggerAdaptersClosesAdapterWhenStartFails(t *testing.T) {
	injected := errors.New("device unavailable")
	adapter := &testPhotoTriggerAdapter{source: "accessory", startErr: injected}
	_, err := StartPhotoTriggerAdapters(context.Background(), make(chan PhotoTriggerEvent, 1), adapter)
	if !errors.Is(err, injected) {
		t.Fatalf("start error = %v, want injected error", err)
	}
	if adapter.closeCount() != 1 {
		t.Fatalf("adapter close count = %d, want 1 after failed start", adapter.closeCount())
	}
}

func TestStartPhotoTriggerAdaptersCleanupStopsBlockedForwarder(t *testing.T) {
	adapter := &testPhotoTriggerAdapter{source: "accessory", events: make(chan PhotoTriggerEvent)}
	output := make(chan PhotoTriggerEvent)
	cleanup, err := StartPhotoTriggerAdapters(context.Background(), output, adapter)
	if err != nil {
		t.Fatalf("StartPhotoTriggerAdapters: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cleanup() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("cleanup: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cleanup did not cancel and join a blocked event forwarder")
	}
	if adapter.closeCount() != 1 {
		t.Fatalf("adapter close count = %d, want 1", adapter.closeCount())
	}
}
