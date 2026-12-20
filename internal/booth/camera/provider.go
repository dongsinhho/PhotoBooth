package camera

import (
	"context"
	"errors"
	"time"
)

// ErrStreamUnavailable indicates that a provider could not read from its active
// camera stream. A recovery wrapper may close and reopen the provider before
// retrying a capture. Argument, file-output and image-decoding errors should
// not be wrapped with this sentinel.
var ErrStreamUnavailable = errors.New("camera stream unavailable")

// Provider isolates camera-specific APIs from session orchestration.
type Provider interface {
	Info() Info
	Open(ctx context.Context) error
	Close() error
	Capture(ctx context.Context, req CaptureRequest) (CaptureResult, error)
}

// PreviewProvider is an optional extension for providers that can return one
// compressed frame from their active stream without writing a capture artifact.
// Preview and Capture must share the provider's stream/worker; implementations
// must serialize access so callers never create a second native reader.
// RetryableOpenProvider marks providers whose failed Open leaves only retry-safe, thread-affine state.
// Recovery may reuse the same provider for the next Open attempt instead of closing it,
// allowing the implementation to move the retry onto a fresh OS thread.
type RetryableOpenProvider interface {
	RetryOpenAfterFailure() bool
}

// RecoveryCloseProvider lets a provider release a failed active stream while
// preserving thread-affine state needed to reopen on a different OS thread.
// Ordinary Close must still release every retained resource.
type RecoveryCloseProvider interface {
	CloseForRecovery() error
}

// RecoveryProbeProvider exposes an opt-in diagnostic that runs after bounded
// recovery attempts are exhausted, while the provider still owns its retained
// thread-affine state. It must not open a capture stream or mutate device state.
type RecoveryProbeProvider interface {
	ProbeAfterRecoveryFailure() (string, error)
}
type PreviewProvider interface {
	Preview(ctx context.Context) ([]byte, error)
}

// VideoRecordingProvider is an optional camera extension. A recorder owns
// exactly one active recording at a time and must finalize/close its output
// before StopVideoRecording returns. A provider must not advertise support
// unless it can enforce the requested duration and byte limits.
type VideoRecordingProvider interface {
	StartVideoRecording(ctx context.Context, request VideoRecordingRequest) error
	StopVideoRecording(ctx context.Context) (VideoRecordingResult, error)
}

type VideoRecordingRequest struct {
	OutputPath  string
	Width       int
	Height      int
	FPS         float64
	MaxDuration time.Duration
	MaxBytes    int64
}

type VideoRecordingResult struct {
	Path      string
	StartedAt time.Time
	EndedAt   time.Time
	SizeBytes int64
	MediaType string
}

type Info struct {
	ID           string
	Name         string
	OS           string
	Backend      string
	Capabilities Capabilities
}

type Capabilities struct {
	Preview                bool
	FrameCaptureFromStream bool
	StillCapture           bool
	RemoteTrigger          bool
	VideoRecording         bool
	Resolution             []Resolution
}

type Resolution struct{ Width, Height int }

type CaptureRequest struct {
	Sequence int
	Width    int
	Height   int
	// OutputPath is a caller-owned staging path. Providers may create their own
	// temporary files beside it, but must return only after this path is fully
	// written and closed. The workflow validates and atomically publishes it
	// under the final capture filename; providers never own that final path.
	OutputPath string
}

type CaptureResult struct {
	Sequence int
	Path     string
	Width    int
	Height   int
}
