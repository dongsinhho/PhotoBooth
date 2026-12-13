package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
	"github.com/dongsinhho/PhotoBooth/internal/booth/camera/fake"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func timedTestProfile(t *testing.T, framePath string, duration time.Duration) *session.ModularProfileSnapshot {
	t.Helper()
	cfg := stationconfig.Defaults()
	cfg.Frame.ConfigPath = framePath
	cfg.Capture.SessionDuration = duration.String()
	cfg.Storage.SessionsDir = filepath.Join(t.TempDir(), "sessions")
	cfg.Storage.OutputDir = filepath.Join(t.TempDir(), "output")
	readiness := ProfileReadiness{
		Ready: true,
		Resolved: ResolvedProfile{
			UsingLegacyFrame: true,
			Frame:            FrameCapability{FramePath: framePath, SlotCount: cfg.Capture.Shots},
			TriggerSources:   []string{"touch", "mouse"},
		},
		Observed: ProfileCapabilities{
			CameraProvider:       "fake",
			Camera:               camera.Capabilities{StillCapture: true},
			LegacyFrameReady:     true,
			LegacyFrameSlotCount: cfg.Capture.Shots,
		},
	}
	snapshot, err := BuildModularProfileSnapshot(cfg, readiness)
	if err != nil {
		t.Fatalf("BuildModularProfileSnapshot: %v", err)
	}
	snapshot.PhotoSession.CountdownNanoseconds = 0
	snapshot.PhotoSession.IntervalNanoseconds = 0
	return snapshot
}

func TestRunTimedPhotoSessionStartsAfterCameraReadyAndWaitsAfterQuota(t *testing.T) {
	framePath := testFrameConfig(t)
	cam := fake.New()
	started := make(chan struct{})
	captured := make(chan Event, 3)
	runner, cfg, workDir, _ := newTestRunner(t, cam, framePath, func(event Event) {
		if event.Type == "timed_session_started" {
			close(started)
		}
		if event.Type == "captured" {
			captured <- event
		}
	})
	cfg.ProfileSnapshot = timedTestProfile(t, framePath, time.Second)
	cfg.TimedPhotoSession = true
	cfg.DeferEditing = true
	triggers := make(chan session.PhotoTriggerEvent, 4)
	cfg.TimedTriggers = triggers
	done := make(chan struct {
		result Result
		err    error
	}, 1)
	go func() {
		result, err := runner.Run(context.Background(), cfg)
		done <- struct {
			result Result
			err    error
		}{result, err}
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("timed session did not start after camera opened")
	}
	for i := 0; i < 3; i++ {
		now := time.Now().UTC()
		triggers <- session.PhotoTriggerEvent{
			ID: fmt.Sprintf("touch-%d", i+1), Source: "touch", OccurredAt: now,
		}
		select {
		case event := <-captured:
			if event.Shot != i+1 {
				t.Fatalf("captured shot=%d, want %d", event.Shot, i+1)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timed session did not capture shot %d", i+1)
		}
	}
	select {
	case completed := <-done:
		if completed.err != nil {
			t.Fatalf("Run timed session: %v", completed.err)
		}
		if len(completed.result.CapturePaths) != 3 || completed.result.State != session.Editing {
			t.Fatalf("result captures=%d state=%s", len(completed.result.CapturePaths), completed.result.State)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed session did not finish at its duration deadline")
	}
	manifest, err := session.ReadManifest(filepath.Join(workDir, cfg.SessionID))
	if err != nil {
		t.Fatalf("read timed manifest: %v", err)
	}
	if manifest.PhotoSession == nil || manifest.PhotoSession.Status != session.PhotoSessionFinalized ||
		manifest.PhotoSession.SuccessfulStillPhotos != 3 || manifest.CompletedShots != 3 {
		t.Fatalf("unexpected finalized runtime snapshot: %+v", manifest.PhotoSession)
	}
	for _, path := range manifestCapturePaths(t, workDir, cfg.SessionID) {
		if err := session.ValidateJPEGFile(path); err != nil {
			t.Fatalf("published capture invalid: %v", err)
		}
	}
}

func assertTimedFailedReservationPersisted(t *testing.T, root, id string) {
	t.Helper()
	manifest, err := session.ReadManifest(filepath.Join(root, id))
	if err != nil {
		t.Fatalf("read failed timed manifest: %v", err)
	}
	if manifest.CompletedShots != 0 || manifest.PhotoSession == nil ||
		manifest.PhotoSession.SuccessfulStillPhotos != 0 ||
		len(manifest.PhotoSession.TriggerEvents) != 1 ||
		manifest.PhotoSession.TriggerEvents[0].Status != session.PhotoTriggerFailed {
		t.Fatalf("failed trigger was not durably recorded without consuming quota: completed=%d photo_session=%+v",
			manifest.CompletedShots, manifest.PhotoSession)
	}
}
func manifestCapturePaths(t *testing.T, root, id string) []string {
	t.Helper()
	dir := filepath.Join(root, id, "captures")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		paths = append(paths, filepath.Join(dir, entry.Name()))
	}
	return paths
}

func TestTimedRunnerAppliesCountdownAndInterCaptureInterval(t *testing.T) {
	framePath := testFrameConfig(t)
	cam := fake.New()
	events := make(chan Event, 128)
	runner, cfg, _, _ := newTestRunner(t, cam, framePath, func(event Event) {
		events <- event
	})
	profile := timedTestProfile(t, framePath, 8*time.Second)
	profile.PhotoSession.CountdownNanoseconds = int64(120 * time.Millisecond)
	profile.PhotoSession.IntervalNanoseconds = int64(500 * time.Millisecond)
	cfg.ProfileSnapshot = profile
	cfg.TimedPhotoSession = true
	cfg.DeferEditing = true
	triggers := make(chan session.PhotoTriggerEvent, 8)
	customerEnd := make(chan time.Time, 1)
	cfg.TimedTriggers = triggers
	cfg.TimedCustomerEnd = customerEnd

	done := make(chan struct {
		result Result
		err    error
	}, 1)
	go func() {
		result, err := runner.Run(context.Background(), cfg)
		done <- struct {
			result Result
			err    error
		}{result: result, err: err}
	}()

	waitForEvent := func(want string, shot int) Event {
		t.Helper()
		deadline := time.After(3 * time.Second)
		for {
			select {
			case event := <-events:
				if event.Type == want && (shot == 0 || event.Shot == shot) {
					return event
				}
			case <-deadline:
				t.Fatalf("timed out waiting for event %q shot=%d", want, shot)
			}
		}
	}

	waitForEvent("timed_session_started", 0)
	sendTrigger := func(id string) {
		t.Helper()
		now := time.Now().UTC()
		triggers <- session.PhotoTriggerEvent{ID: id, Source: "touch", OccurredAt: now}
	}
	sendTrigger("countdown-1")
	if event := waitForEvent("countdown", 1); event.Seconds <= 0 {
		t.Fatalf("first trigger did not start countdown: %+v", event)
	}
	waitForEvent("captured", 1)

	// An immediate second tap is rejected until the inter-capture interval ends.
	sendTrigger("too-early")
	rejected := waitForEvent("capture_interval", 2)
	if rejected.Seconds <= 0 {
		t.Fatalf("early trigger was not held by interval: %+v", rejected)
	}
	// Wait explicitly for the interval's zero transition.
	intervalDeadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Type == "capture_interval" && event.Seconds == 0 {
				goto intervalReady
			}
		case <-intervalDeadline:
			t.Fatal("capture interval did not expire")
		}
	}

intervalReady:
	sendTrigger("countdown-2")
	if event := waitForEvent("countdown", 2); event.Seconds <= 0 {
		t.Fatalf("second accepted trigger did not start countdown: %+v", event)
	}
	waitForEvent("captured", 2)
	// Wait for the second cooldown to expire before accepting the third trigger.
	intervalDeadline = time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Type == "capture_interval" && event.Seconds == 0 {
				goto secondIntervalReady
			}
		case <-intervalDeadline:
			t.Fatal("second capture interval did not expire")
		}
	}

secondIntervalReady:
	sendTrigger("countdown-3")
	if event := waitForEvent("countdown", 3); event.Seconds <= 0 {
		t.Fatalf("third accepted trigger did not start countdown: %+v", event)
	}
	waitForEvent("captured", 3)
	customerEnd <- time.Now().UTC()

	select {
	case completed := <-done:
		if completed.err != nil {
			t.Fatalf("Run timed session: %v", completed.err)
		}
		if len(completed.result.CapturePaths) != 3 {
			t.Fatalf("committed captures=%d, want 3", len(completed.result.CapturePaths))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed session did not finish after customer end")
	}
}

func TestTimedCountdownDoesNotExtendSessionDeadline(t *testing.T) {
	framePath := testFrameConfig(t)
	cam := fake.New()
	started := make(chan struct{})
	runner, cfg, workDir, _ := newTestRunner(t, cam, framePath, func(event Event) {
		if event.Type == "timed_session_started" {
			close(started)
		}
	})
	profile := timedTestProfile(t, framePath, 250*time.Millisecond)
	profile.PhotoSession.CountdownNanoseconds = int64(2 * time.Second)
	cfg.ProfileSnapshot = profile
	cfg.TimedPhotoSession = true
	cfg.DeferEditing = true
	triggers := make(chan session.PhotoTriggerEvent, 1)
	cfg.TimedTriggers = triggers

	done := make(chan struct {
		result Result
		err    error
	}, 1)
	go func() {
		result, err := runner.Run(context.Background(), cfg)
		done <- struct {
			result Result
			err    error
		}{result: result, err: err}
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("timed session did not start")
	}
	triggeredAt := time.Now().UTC()
	triggers <- session.PhotoTriggerEvent{ID: "deadline-countdown", Source: "touch", OccurredAt: triggeredAt}

	select {
	case completed := <-done:
		if completed.err != nil {
			t.Fatalf("Run timed session: %v", completed.err)
		}
		if len(completed.result.CapturePaths) != 0 || completed.result.State != session.Cancelled {
			t.Fatalf("countdown past deadline should produce zero captures and a cancelled session, got captures=%d state=%s",
				len(completed.result.CapturePaths), completed.result.State)
		}
	case <-time.After(time.Second):
		t.Fatal("countdown incorrectly extended the timed session beyond its deadline")
	}
	manifest, err := session.ReadManifest(filepath.Join(workDir, cfg.SessionID))
	if err != nil {
		t.Fatalf("read timed manifest: %v", err)
	}
	if manifest.PhotoSession == nil || manifest.PhotoSession.Status != session.PhotoSessionFinalized ||
		manifest.PhotoSession.SuccessfulStillPhotos != 0 || manifest.CompletedShots != 0 {
		t.Fatalf("expected finalized zero-shot timed metadata: %+v", manifest.PhotoSession)
	}
	if elapsed := manifest.PhotoSession.EndedAt.Sub(manifest.PhotoSession.StartedAt); elapsed > 500*time.Millisecond {
		t.Fatalf("countdown extended session runtime to %s; want deadline-bound expiry", elapsed)
	}
}

type timedFaultCamera struct {
	base        *fake.Provider
	err         error
	partialData bool
	started     chan struct{}
	once        sync.Once
	closed      bool
}

func (c *timedFaultCamera) Info() camera.Info              { return c.base.Info() }
func (c *timedFaultCamera) Open(ctx context.Context) error { return c.base.Open(ctx) }
func (c *timedFaultCamera) Close() error {
	c.closed = true
	return c.base.Close()
}
func (c *timedFaultCamera) Capture(_ context.Context, req camera.CaptureRequest) (camera.CaptureResult, error) {
	if c.started != nil {
		c.once.Do(func() { close(c.started) })
	}
	if c.partialData {
		if err := os.WriteFile(req.OutputPath, []byte("partial camera write"), 0o600); err != nil {
			return camera.CaptureResult{}, err
		}
	}
	return camera.CaptureResult{}, c.err
}

func TestTimedCameraDisconnectPreservesZeroShotSessionForInspection(t *testing.T) {
	injected := camera.ErrStreamUnavailable
	cam := &timedFaultCamera{base: fake.New(), err: injected}
	framePath := testFrameConfig(t)
	started := make(chan struct{})
	runner, cfg, workDir, _ := newTestRunner(t, fake.New(), framePath, func(event Event) {
		if event.Type == "timed_session_started" {
			close(started)
		}
	})
	runner.Camera = cam
	cfg.ProfileSnapshot = timedTestProfile(t, framePath, 10*time.Second)
	cfg.TimedPhotoSession = true
	cfg.DeferEditing = true
	triggers := make(chan session.PhotoTriggerEvent, 1)
	cfg.TimedTriggers = triggers
	done := make(chan error, 1)
	go func() {
		_, err := runner.Run(context.Background(), cfg)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("timed session did not become camera-ready")
	}
	triggers <- session.PhotoTriggerEvent{ID: "disconnect", Source: "touch", OccurredAt: time.Now().UTC()}
	select {
	case err := <-done:
		if !errors.Is(err, injected) {
			t.Fatalf("Run error=%v, want camera stream unavailable", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed session did not return after camera disconnect")
	}
	scan, err := session.InspectRecoveryRoot(workDir)
	if err != nil {
		t.Fatal(err)
	}

	assertTimedFailedReservationPersisted(t, workDir, cfg.SessionID)
	if len(scan.Items) != 1 || scan.Items[0].Status != session.RecoveryInspectOnly ||
		len(scan.Items[0].CapturePaths) != 0 {
		t.Fatalf("disconnect recovery=%+v, want zero-shot inspect-only", scan.Items)
	}
	if len(manifestCapturePaths(t, workDir, cfg.SessionID)) != 0 {
		t.Fatal("camera disconnect created a committed capture")
	}
	if !cam.closed {
		t.Fatal("camera was not closed after the disconnect error")
	}
}

func TestTimedCountdownCancellationIsNeverResumedOrRecaptured(t *testing.T) {
	framePath := testFrameConfig(t)
	cam := fake.New()
	events := make(chan Event, 16)
	runner, cfg, workDir, _ := newTestRunner(t, cam, framePath, func(event Event) { events <- event })
	profile := timedTestProfile(t, framePath, 10*time.Second)
	profile.PhotoSession.CountdownNanoseconds = int64(5 * time.Second)
	cfg.ProfileSnapshot = profile
	cfg.TimedPhotoSession = true
	cfg.DeferEditing = true
	triggers := make(chan session.PhotoTriggerEvent, 1)
	cfg.TimedTriggers = triggers
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := runner.Run(ctx, cfg)
		done <- err
	}()
	wait := func(kind string) {
		t.Helper()
		timer := time.After(3 * time.Second)
		for {
			select {
			case event := <-events:
				if event.Type == kind {
					return
				}
			case <-timer:
				t.Fatalf("timed out waiting for %s", kind)
			}
		}
	}
	wait("timed_session_started")
	triggers <- session.PhotoTriggerEvent{ID: "cancel-countdown", Source: "touch", OccurredAt: time.Now().UTC()}
	wait("countdown")
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run error=%v, want context canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed runner did not stop after cancellation")
	}
	scan, err := session.InspectRecoveryRoot(workDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != session.RecoveryInspectOnly ||
		len(scan.Items[0].CapturePaths) != 0 {
		t.Fatalf("countdown interruption recovery=%+v, want inspect-only with no captures", scan.Items)
	}
	if len(manifestCapturePaths(t, workDir, cfg.SessionID)) != 0 {
		t.Fatal("countdown cancellation unexpectedly committed a photo")
	}
}

func TestTimedPartialCameraWriteRemainsStagedAndInspectOnly(t *testing.T) {
	cam := &timedFaultCamera{base: fake.New(), err: errors.New("simulated disconnect during JPEG write"), partialData: true}
	framePath := testFrameConfig(t)
	started := make(chan struct{})
	runner, cfg, workDir, _ := newTestRunner(t, fake.New(), framePath, func(event Event) {
		if event.Type == "timed_session_started" {
			close(started)
		}
	})
	runner.Camera = cam
	cfg.ProfileSnapshot = timedTestProfile(t, framePath, 10*time.Second)
	cfg.TimedPhotoSession = true
	cfg.DeferEditing = true
	triggers := make(chan session.PhotoTriggerEvent, 1)
	cfg.TimedTriggers = triggers
	done := make(chan error, 1)
	go func() {
		_, err := runner.Run(context.Background(), cfg)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("timed session did not become camera-ready")
	}
	triggers <- session.PhotoTriggerEvent{ID: "partial-write", Source: "touch", OccurredAt: time.Now().UTC()}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("partial camera write unexpectedly succeeded")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed runner did not return after partial camera write")
	}
	scan, err := session.InspectRecoveryRoot(workDir)
	if err != nil {
		t.Fatal(err)
	}

	assertTimedFailedReservationPersisted(t, workDir, cfg.SessionID)
	if len(scan.Items) != 1 || scan.Items[0].Status != session.RecoveryInspectOnly ||
		len(scan.Items[0].CapturePaths) != 0 {
		t.Fatalf("partial-write recovery=%+v, want inspect-only", scan.Items)
	}
	staging := filepath.Join(workDir, cfg.SessionID, "captures", session.CaptureStagingDirectoryName)
	entries, err := os.ReadDir(staging)
	if err != nil || len(entries) != 1 {
		t.Fatalf("partial staging evidence missing: entries=%v err=%v", entries, err)
	}
	if !cam.closed {
		t.Fatal("camera was not closed after the partial-write error")
	}
}

func TestTimedPublishedCaptureAheadOfManifestFailsClosedWithoutDuplicate(t *testing.T) {
	framePath := testFrameConfig(t)
	cam := fake.New()
	started := make(chan struct{})
	runner, cfg, workDir, _ := newTestRunner(t, fake.New(), framePath, func(event Event) {
		if event.Type == "timed_session_started" {
			close(started)
		}
	})
	runner.Camera = cam
	cfg.ProfileSnapshot = timedTestProfile(t, framePath, 10*time.Second)
	cfg.TimedPhotoSession = true
	cfg.DeferEditing = true
	triggers := make(chan session.PhotoTriggerEvent, 1)
	cfg.TimedTriggers = triggers
	injected := errors.New("simulated process loss before timed manifest progress update")
	runner.writeManifest = func(sessionDir string, manifest session.Manifest) error {
		if manifest.Phase == session.PhaseCapturing && manifest.PhotoSession != nil &&
			manifest.CompletedShots == 1 && manifest.PhotoSession.SuccessfulStillPhotos == 1 {
			return injected
		}
		return session.WriteManifest(sessionDir, manifest)
	}
	done := make(chan error, 1)
	go func() {
		_, err := runner.Run(context.Background(), cfg)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("timed session did not become camera-ready")
	}
	triggers <- session.PhotoTriggerEvent{ID: "published-before-manifest", Source: "touch", OccurredAt: time.Now().UTC()}
	select {
	case err := <-done:
		if !errors.Is(err, injected) {
			t.Fatalf("Run error=%v, want injected manifest failure", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed runner did not return after manifest failure")
	}
	captures := manifestCapturePaths(t, workDir, cfg.SessionID)
	if len(captures) != 1 {
		t.Fatalf("published captures=%d, want exactly one durable image", len(captures))
	}
	if err := session.ValidateJPEGFile(captures[0]); err != nil {
		t.Fatalf("published image invalid: %v", err)
	}
	scan, err := session.InspectRecoveryRoot(workDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != session.RecoveryTimedInterrupted || scan.Items[0].CompletedShots != 1 {
		t.Fatalf("post-publication crash recovery=%+v, want one explicitly reconcilable timed reservation", scan.Items)
	}
	manifest, err := session.ReadManifest(filepath.Join(workDir, cfg.SessionID))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.CompletedShots != 0 || manifest.PhotoSession == nil || manifest.PhotoSession.SuccessfulStillPhotos != 0 ||
		len(manifest.PhotoSession.TriggerEvents) != 1 || manifest.PhotoSession.TriggerEvents[0].Status != session.PhotoTriggerReserved {
		t.Fatalf("durable pre-capture reservation was not preserved: %+v", manifest.PhotoSession)
	}
	if scan.Items[0].CompletedShots != 1 || len(scan.Items[0].CapturePaths) != 1 {
		t.Fatalf("scanner did not retain the one durable JPEG: %+v", scan.Items[0])
	}
	// Discovery is read-only and must never retry capture or mutate files.
	again, err := session.InspectRecoveryRoot(workDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Items) != 1 || again.Items[0].Status != session.RecoveryTimedInterrupted ||
		len(manifestCapturePaths(t, workDir, cfg.SessionID)) != 1 {
		t.Fatalf("repeat recovery scan changed or duplicated the capture: %+v", again.Items)
	}
}

type workflowTestTriggerAdapter struct {
	source   string
	events   chan session.PhotoTriggerEvent
	started  chan struct{}
	closeMu  sync.Mutex
	closeCnt int
}

func (a *workflowTestTriggerAdapter) Source() string { return a.source }
func (a *workflowTestTriggerAdapter) Start(context.Context) (<-chan session.PhotoTriggerEvent, error) {
	close(a.started)
	return a.events, nil
}
func (a *workflowTestTriggerAdapter) Close() error {
	a.closeMu.Lock()
	defer a.closeMu.Unlock()
	a.closeCnt++
	return nil
}
func (a *workflowTestTriggerAdapter) closeCount() int {
	a.closeMu.Lock()
	defer a.closeMu.Unlock()
	return a.closeCnt
}

func TestTimedRunnerAcceptsAccessoryAdapterThroughUnifiedTriggerPath(t *testing.T) {
	framePath := testFrameConfig(t)
	cam := fake.New()
	captured := make(chan Event, 3)
	customerEnd := make(chan time.Time, 1)
	runner, cfg, _, _ := newTestRunner(t, cam, framePath, func(event Event) {
		if event.Type == "captured" {
			captured <- event
		}
	})
	profile := timedTestProfile(t, framePath, 10*time.Second)
	profile.PhotoSession.TriggerSources = []string{"accessory"}
	cfg.ProfileSnapshot = profile
	cfg.TimedPhotoSession = true
	cfg.DeferEditing = true
	cfg.TimedCustomerEnd = customerEnd
	adapter := &workflowTestTriggerAdapter{
		source: "accessory", events: make(chan session.PhotoTriggerEvent, 3), started: make(chan struct{}),
	}
	cfg.TimedTriggerAdapters = []session.PhotoTriggerAdapter{adapter}

	done := make(chan struct {
		result Result
		err    error
	}, 1)
	go func() {
		result, err := runner.Run(context.Background(), cfg)
		done <- struct {
			result Result
			err    error
		}{result: result, err: err}
	}()
	select {
	case <-adapter.started:
	case <-time.After(3 * time.Second):
		t.Fatal("accessory adapter did not start before the timed session")
	}
	for shot := 1; shot <= 3; shot++ {
		adapter.events <- session.PhotoTriggerEvent{
			ID: fmt.Sprintf("hid-%d", shot), Source: "spoofed", OccurredAt: time.Now().UTC(),
		}
		select {
		case event := <-captured:
			if event.Shot != shot {
				t.Fatalf("captured shot=%d, want %d", event.Shot, shot)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("accessory trigger %d did not reach the shared capture command", shot)
		}
	}
	customerEnd <- time.Now().UTC()
	select {
	case completed := <-done:
		if completed.err != nil {
			t.Fatalf("Run timed session: %v", completed.err)
		}
		if len(completed.result.CapturePaths) != 3 || completed.result.State != session.Editing {
			t.Fatalf("result captures=%d state=%s", len(completed.result.CapturePaths), completed.result.State)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed session did not finalize after accessory-triggered captures")
	}
	if adapter.closeCount() != 1 {
		t.Fatalf("accessory adapter close count=%d, want 1", adapter.closeCount())
	}
}
