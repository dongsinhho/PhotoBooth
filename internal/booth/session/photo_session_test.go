package session

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func newTestTimedPhotoSession(t *testing.T, duration time.Duration, quota int) (*TimedPhotoSession, time.Time) {
	t.Helper()
	engine, err := NewTimedPhotoSession(duration, quota, []string{"touch", "mouse"})
	if err != nil {
		t.Fatal(err)
	}
	cameraReady := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	if err := engine.CameraReady(cameraReady); err != nil {
		t.Fatal(err)
	}
	return engine, cameraReady
}

func trigger(id, source string, at time.Time) PhotoTriggerEvent {
	return PhotoTriggerEvent{ID: id, Source: source, OccurredAt: at}
}

func TestTimedPhotoSessionStartsTimerOnlyWhenCameraReady(t *testing.T) {
	engine, readyAt := func() (*TimedPhotoSession, time.Time) {
		e, err := NewTimedPhotoSession(30*time.Second, 2, []string{"touch"})
		if err != nil {
			t.Fatal(err)
		}
		return e, time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	}()
	if got := engine.Snapshot(); got.Status != PhotoSessionInitializing || !got.StartedAt.IsZero() {
		t.Fatalf("initial snapshot = %+v", got)
	}
	if err := engine.CameraReady(readyAt); err != nil {
		t.Fatal(err)
	}
	if engine.Expire(readyAt.Add(29 * time.Second)) {
		t.Fatal("session expired before its camera-ready-relative deadline")
	}
	if got := engine.Snapshot(); got.Status != PhotoSessionActive || !got.StartedAt.Equal(readyAt) {
		t.Fatalf("active snapshot = %+v", got)
	}
	if !engine.Expire(readyAt.Add(30 * time.Second)) {
		t.Fatal("session did not expire at its configured deadline")
	}
	if err := engine.Finalize(); err != nil {
		t.Fatal(err)
	}
}

func TestTimedPhotoSessionQuotaDoesNotEndSession(t *testing.T) {
	engine, start := newTestTimedPhotoSession(t, time.Minute, 2)
	for i := 1; i <= 2; i++ {
		event := trigger(string(rune('a'+i)), "touch", start.Add(time.Duration(i)*time.Second))
		reservation, err := engine.ReserveStillCapture(event, event.OccurredAt)
		if err != nil {
			t.Fatal(err)
		}
		if reservation.Shot != i {
			t.Fatalf("reservation shot = %d, want %d", reservation.Shot, i)
		}
		if err := engine.CompleteStillCapture(reservation, true, event.OccurredAt.Add(100*time.Millisecond)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := engine.ReserveStillCapture(trigger("third", "mouse", start.Add(3*time.Second)), start.Add(3*time.Second)); !errors.Is(err, ErrPhotoSessionQuotaReached) {
		t.Fatalf("quota error = %v", err)
	}
	if engine.Expire(start.Add(59 * time.Second)) {
		t.Fatal("quota ended the session before the timer")
	}
	if got := engine.Snapshot(); got.Status != PhotoSessionActive || got.SuccessfulStillPhotos != 2 {
		t.Fatalf("quota snapshot = %+v", got)
	}
	if !engine.Expire(start.Add(time.Minute)) {
		t.Fatal("timer did not end the session")
	}
	if err := engine.Finalize(); err != nil {
		t.Fatal(err)
	}
}

func TestTimedPhotoSessionFailedCaptureReleasesSuccessfulShotSlot(t *testing.T) {
	engine, start := newTestTimedPhotoSession(t, time.Minute, 1)
	first := trigger("failed-attempt", "touch", start.Add(time.Second))
	reservation, err := engine.ReserveStillCapture(first, first.OccurredAt)
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.CompleteStillCapture(reservation, false, first.OccurredAt.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	second := trigger("successful-retry", "mouse", start.Add(3*time.Second))
	reservation, err = engine.ReserveStillCapture(second, second.OccurredAt)
	if err != nil {
		t.Fatal(err)
	}
	if reservation.Shot != 1 {
		t.Fatalf("retry reserved shot %d, want 1", reservation.Shot)
	}
	if err := engine.CompleteStillCapture(reservation, true, second.OccurredAt.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if got := engine.Snapshot(); got.SuccessfulStillPhotos != 1 || got.TriggerEvents[0].Status != PhotoTriggerFailed || got.TriggerEvents[1].Status != PhotoTriggerSucceeded {
		t.Fatalf("capture snapshot = %+v", got)
	}
}

func TestTimedPhotoSessionDeduplicatesAndSerializesTriggers(t *testing.T) {
	engine, start := newTestTimedPhotoSession(t, time.Minute, 3)
	event := trigger("same-event", "touch", start.Add(time.Second))
	reservation, err := engine.ReserveStillCapture(event, event.OccurredAt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.ReserveStillCapture(event, event.OccurredAt); !errors.Is(err, ErrPhotoTriggerDuplicate) {
		t.Fatalf("duplicate trigger error = %v", err)
	}
	if _, err := engine.ReserveStillCapture(trigger("other-event", "mouse", event.OccurredAt), event.OccurredAt); !errors.Is(err, ErrPhotoCaptureInProgress) {
		t.Fatalf("concurrent trigger error = %v", err)
	}
	if err := engine.CompleteStillCapture(reservation, true, event.OccurredAt.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
}

func TestTimedPhotoSessionConcurrentTriggersReserveAtMostOneShot(t *testing.T) {
	engine, start := newTestTimedPhotoSession(t, time.Minute, 3)
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := string(rune('A' + i))
			at := start.Add(time.Second)
			_, err := engine.ReserveStillCapture(trigger(id, "touch", at), at)
			if err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			} else if !errors.Is(err, ErrPhotoCaptureInProgress) {
				t.Errorf("unexpected concurrent trigger error: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if successes != 1 {
		t.Fatalf("accepted concurrent reservations = %d, want 1", successes)
	}
}

func TestTimedPhotoSessionCustomerCanEndEarlyAndFinalizesAfterCapture(t *testing.T) {
	engine, start := newTestTimedPhotoSession(t, time.Minute, 3)
	event := trigger("in-flight", "mouse", start.Add(time.Second))
	reservation, err := engine.ReserveStillCapture(event, event.OccurredAt)
	if err != nil {
		t.Fatal(err)
	}
	endAt := start.Add(5 * time.Second)
	if err := engine.EndByCustomer(endAt); err != nil {
		t.Fatal(err)
	}
	if err := engine.Finalize(); !errors.Is(err, ErrPhotoCaptureInProgress) {
		t.Fatalf("finalize with capture in progress = %v", err)
	}
	if _, err := engine.ReserveStillCapture(trigger("late", "touch", endAt), endAt); !errors.Is(err, ErrPhotoSessionNotActive) {
		t.Fatalf("trigger after customer end = %v", err)
	}
	if err := engine.CompleteStillCapture(reservation, true, endAt.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := engine.Finalize(); err != nil {
		t.Fatal(err)
	}
	got := engine.Snapshot()
	if got.Status != PhotoSessionFinalized || got.TerminationReason != PhotoSessionCustomerEnded || got.SuccessfulStillPhotos != 1 {
		t.Fatalf("final snapshot = %+v", got)
	}
}

func TestTimedPhotoSessionRejectsInvalidConfigurationAndTrigger(t *testing.T) {
	if _, err := NewTimedPhotoSession(0, 1, []string{"touch"}); err == nil {
		t.Fatal("zero duration accepted")
	}
	if _, err := NewTimedPhotoSession(time.Second, 0, []string{"touch"}); err == nil {
		t.Fatal("zero quota accepted")
	}
	if _, err := NewTimedPhotoSession(time.Second, 1, []string{"touch", " touch "}); err == nil {
		t.Fatal("duplicate sources accepted")
	}
	engine, start := newTestTimedPhotoSession(t, time.Minute, 1)
	if _, err := engine.ReserveStillCapture(trigger("bad-source", "keyboard", start.Add(time.Second)), start.Add(time.Second)); !errors.Is(err, ErrPhotoTriggerInvalid) {
		t.Fatalf("unsupported source error = %v", err)
	}
}
