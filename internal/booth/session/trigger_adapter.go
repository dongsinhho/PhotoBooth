package session

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// PhotoTriggerAdapter is the hardware boundary for an external shutter/button.
// Implementations own device-specific protocols and emit one event per physical
// activation. The runner binds Source() to each event; an adapter cannot spoof
// another configured input source by populating the event itself.
type PhotoTriggerAdapter interface {
	Source() string
	Start(context.Context) (<-chan PhotoTriggerEvent, error)
	Close() error
}

// StartPhotoTriggerAdapters starts registered adapters and forwards their events
// into the same channel consumed by touch/mouse triggers. The returned cleanup
// cancels forwarding, closes every started adapter, and joins all goroutines.
func StartPhotoTriggerAdapters(
	ctx context.Context,
	output chan<- PhotoTriggerEvent,
	adapters ...PhotoTriggerAdapter,
) (func() error, error) {
	if ctx == nil {
		return nil, errors.New("photo trigger adapter context is required")
	}
	if output == nil {
		return nil, errors.New("photo trigger output channel is required")
	}
	if len(adapters) == 0 {
		return func() error { return nil }, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	adapterCtx, cancel := context.WithCancel(ctx)
	started := make([]PhotoTriggerAdapter, 0, len(adapters))
	channels := make([]<-chan PhotoTriggerEvent, 0, len(adapters))
	startedSources := make([]string, 0, len(adapters))
	sources := make(map[string]struct{}, len(adapters))
	closeStarted := func() error {
		cancel()
		var closeErr error
		for index := len(started) - 1; index >= 0; index-- {
			closeErr = errors.Join(closeErr, started[index].Close())
		}
		return closeErr
	}
	for index, adapter := range adapters {
		if adapter == nil {
			_ = closeStarted()
			return nil, fmt.Errorf("photo trigger adapter %d is nil", index)
		}
		source := strings.ToLower(strings.TrimSpace(adapter.Source()))
		if source == "" || len(source) > 32 {
			_ = closeStarted()
			return nil, fmt.Errorf("photo trigger adapter %d has an invalid source", index)
		}
		if _, exists := sources[source]; exists {
			_ = closeStarted()
			return nil, fmt.Errorf("duplicate photo trigger adapter source %q", source)
		}
		sources[source] = struct{}{}
		events, err := adapter.Start(adapterCtx)
		if err != nil {
			_ = closeStarted()
			_ = adapter.Close()
			return nil, fmt.Errorf("start photo trigger adapter %q: %w", source, err)
		}
		if events == nil {
			_ = closeStarted()
			_ = adapter.Close()
			return nil, fmt.Errorf("photo trigger adapter %q returned a nil event channel", source)
		}
		started = append(started, adapter)
		channels = append(channels, events)
		startedSources = append(startedSources, source)
	}

	var workers sync.WaitGroup
	for index, events := range channels {
		source := startedSources[index]
		workers.Add(1)
		go func(source string, events <-chan PhotoTriggerEvent) {
			defer workers.Done()
			for {
				select {
				case <-adapterCtx.Done():
					return
				case event, ok := <-events:
					if !ok {
						return
					}
					event.Source = source
					select {
					case output <- event:
					case <-adapterCtx.Done():
						return
					}
				}
			}
		}(source, events)
	}

	var once sync.Once
	var cleanupErr error
	cleanup := func() error {
		once.Do(func() {
			cancel()
			for index := len(started) - 1; index >= 0; index-- {
				cleanupErr = errors.Join(cleanupErr, started[index].Close())
			}
			workers.Wait()
		})
		return cleanupErr
	}
	return cleanup, nil
}
