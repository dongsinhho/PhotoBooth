package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

// runTimedCaptures owns the camera-ready timer boundary and accepts customer
// triggers until the configured duration expires or the customer ends early.
func (r *Runner) runTimedCaptures(
	ctx context.Context,
	cfg Config,
	sessionDir, captureDir string,
	manifest *session.Manifest,
	result *Result,
) (runErr error) {
	policy := manifest.ProfileSnapshot.PhotoSession
	timed, err := session.NewTimedPhotoSession(
		time.Duration(policy.DurationNanoseconds),
		policy.StillPhotoQuota,
		policy.TriggerSources,
	)
	if err != nil {
		return fmt.Errorf("initialize timed photo session: %w", err)
	}
	triggers := cfg.TimedTriggers
	if len(cfg.TimedTriggerAdapters) > 0 {
		for _, adapter := range cfg.TimedTriggerAdapters {
			if adapter == nil || !slices.Contains(policy.TriggerSources, strings.ToLower(strings.TrimSpace(adapter.Source()))) {
				return fmt.Errorf("photo trigger adapter source %q is not enabled in the session profile", adapterSource(adapter))
			}
		}
		if triggers == nil {
			triggers = make(chan session.PhotoTriggerEvent, 8)
		}
		cleanupAdapters, startErr := session.StartPhotoTriggerAdapters(ctx, triggers, cfg.TimedTriggerAdapters...)
		if startErr != nil {
			return fmt.Errorf("start photo trigger adapters: %w", startErr)
		}
		defer func() {
			if closeErr := cleanupAdapters(); closeErr != nil {
				runErr = errors.Join(runErr, fmt.Errorf("close photo trigger adapters: %w", closeErr))
			}
		}()
	}
	cameraReadyAt := time.Now().UTC()
	if err := timed.CameraReady(cameraReadyAt); err != nil {
		return err
	}
	manifest.PhotoSession = snapshotPointer(timed.Snapshot())
	manifest.UpdatedAt = cameraReadyAt
	if err := r.persistManifest(sessionDir, *manifest); err != nil {
		return fmt.Errorf("persist camera-ready timed session: %w", err)
	}
	initialRemaining := int((time.Duration(policy.DurationNanoseconds) + time.Second - 1) / time.Second)
	r.emit(Event{Type: "timed_session_started", State: result.State, SessionID: result.SessionID,
		Shot: 0, Total: policy.StillPhotoQuota, Seconds: initialRemaining, Message: "Camera ready; timed photo session started."})

	deadline := cameraReadyAt.Add(time.Duration(policy.DurationNanoseconds))
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	customerEnd := cfg.TimedCustomerEnd
	terminated := false
	lastRemaining := initialRemaining
	var lastCaptureAt time.Time
	var nextAllowedAt time.Time
	lastIntervalRemaining := -1

	for !terminated {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("timed photo session interrupted: %w", err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("timed photo session interrupted: %w", ctx.Err())
		case event, ok := <-triggers:
			if !ok {
				triggers = nil
				continue
			}
			now := time.Now().UTC()
			if !lastCaptureAt.IsZero() && event.OccurredAt.Before(lastCaptureAt) {
				r.emit(Event{Type: "trigger_rejected", State: result.State, SessionID: result.SessionID,
					Shot: len(result.CapturePaths), Total: policy.StillPhotoQuota,
					Message: "A photo is already being prepared. Please try again."})
				continue
			}
			if !nextAllowedAt.IsZero() {
				if now.Before(nextAllowedAt) || event.OccurredAt.Before(nextAllowedAt) {
					remaining := nextAllowedAt.Sub(now)
					seconds := int((remaining + time.Second - 1) / time.Second)
					r.emit(Event{Type: "capture_interval", State: result.State, SessionID: result.SessionID,
						Shot: len(result.CapturePaths) + 1, Total: policy.StillPhotoQuota, Seconds: seconds,
						Message: "Please wait before taking another photo."})
					continue
				}
				nextAllowedAt = time.Time{}
				lastIntervalRemaining = -1
				r.emit(Event{Type: "capture_interval", State: result.State, SessionID: result.SessionID,
					Shot: len(result.CapturePaths) + 1, Total: policy.StillPhotoQuota, Seconds: 0})
			}
			reservation, reserveErr := timed.ReserveStillCapture(event, now)
			if reserveErr != nil {
				r.emit(Event{Type: "trigger_rejected", State: result.State, SessionID: result.SessionID,
					Shot: len(result.CapturePaths), Total: policy.StillPhotoQuota, Message: reserveErr.Error()})
				if errors.Is(reserveErr, session.ErrPhotoSessionExpired) {
					terminated = true
				}
				continue
			}

			// The accepted trigger must be durable before countdown or camera I/O.
			// A restart can then prove which next capture sequence was authorized.
			manifest.PhotoSession = snapshotPointer(timed.Snapshot())
			manifest.UpdatedAt = time.Now().UTC()
			if err := r.persistManifest(sessionDir, *manifest); err != nil {
				return fmt.Errorf("persist timed capture reservation %d: %w", reservation.Shot, err)
			}

			countdown := time.Duration(policy.CountdownNanoseconds)
			if countdown > 0 {
				var ended bool
				customerEnd, ended, err = r.waitTimedCountdown(ctx, timed, reservation, countdown,
					deadline, customerEnd, result, policy.StillPhotoQuota)
				if err != nil {
					return err
				}
				if ended {
					terminated = true
					continue
				}
			} else {
				r.emit(Event{Type: "countdown", State: result.State, SessionID: result.SessionID,
					Shot: reservation.Shot, Total: policy.StillPhotoQuota, Seconds: 0})
			}

			path, duration, captureErr := r.captureTimedStill(ctx, cfg, captureDir, reservation.Shot)
			completedAt := time.Now().UTC()
			if completeErr := timed.CompleteStillCapture(reservation, captureErr == nil, completedAt); completeErr != nil {
				return fmt.Errorf("complete timed capture reservation: %w", completeErr)
			}
			if captureErr != nil {
				// Persist the failed reservation before returning. The accepted
				// trigger remains auditable, but the shot is not counted and a
				// later recovery scan does not have to infer a live failure.
				manifest.PhotoSession = snapshotPointer(timed.Snapshot())
				manifest.UpdatedAt = completedAt
				if persistErr := r.persistManifest(sessionDir, *manifest); persistErr != nil {
					return errors.Join(
						fmt.Errorf("capture triggered photo %d: %w", reservation.Shot, captureErr),
						fmt.Errorf("persist failed timed capture reservation %d: %w", reservation.Shot, persistErr),
					)
				}
				return fmt.Errorf("capture triggered photo %d: %w", reservation.Shot, captureErr)
			}
			lastCaptureAt = completedAt
			if policy.IntervalNanoseconds > 0 {
				nextAllowedAt = completedAt.Add(time.Duration(policy.IntervalNanoseconds))
				lastIntervalRemaining = -1
			}
			result.CapturePaths = append(result.CapturePaths, path)
			result.CaptureDurations = append(result.CaptureDurations, duration)
			manifest.CompletedShots = len(result.CapturePaths)
			manifest.PhotoSession = snapshotPointer(timed.Snapshot())
			manifest.UpdatedAt = completedAt
			if err := r.persistManifest(sessionDir, *manifest); err != nil {
				return fmt.Errorf("persist triggered capture %d: %w", reservation.Shot, err)
			}
			r.emit(Event{Type: "captured", State: result.State, SessionID: result.SessionID,
				Shot: reservation.Shot, Total: policy.StillPhotoQuota, Path: path, Duration: duration})
			if len(result.CapturePaths) >= policy.StillPhotoQuota {
				// Quota completion does not end the timed session; it only
				// disables further still triggers while the camera stays open.
				r.emit(Event{Type: "photo_quota_reached", State: result.State, SessionID: result.SessionID,
					Shot: reservation.Shot, Total: policy.StillPhotoQuota})
			}
			if !time.Now().Before(deadline) {
				timed.Expire(time.Now().UTC())
				terminated = true
			}
		case endedAt, ok := <-customerEnd:
			if !ok {
				customerEnd = nil
				continue
			}
			if err := timed.EndByCustomer(endedAt.UTC()); err != nil {
				if errors.Is(err, session.ErrPhotoSessionNotActive) {
					terminated = true
					continue
				}
				return fmt.Errorf("end timed photo session by customer: %w", err)
			}
			terminated = true
		case now := <-ticker.C:
			remainingDuration := deadline.Sub(now)
			remaining := 0
			if remainingDuration > 0 {
				remaining = int((remainingDuration + time.Second - 1) / time.Second)
			}
			if remaining != lastRemaining {
				lastRemaining = remaining
				r.emit(Event{Type: "timed_session_tick", State: result.State, SessionID: result.SessionID,
					Shot: len(result.CapturePaths), Total: policy.StillPhotoQuota, Seconds: remaining})
			}
			if !nextAllowedAt.IsZero() {
				intervalRemaining := nextAllowedAt.Sub(now)
				seconds := 0
				if intervalRemaining > 0 {
					seconds = int((intervalRemaining + time.Second - 1) / time.Second)
				}
				if seconds != lastIntervalRemaining {
					lastIntervalRemaining = seconds
					r.emit(Event{Type: "capture_interval", State: result.State, SessionID: result.SessionID,
						Shot: len(result.CapturePaths) + 1, Total: policy.StillPhotoQuota, Seconds: seconds,
						Message: "Please wait before taking another photo."})
				}
				if intervalRemaining <= 0 {
					nextAllowedAt = time.Time{}
					lastIntervalRemaining = -1
				}
			}
			if remainingDuration <= 0 {
				timed.Expire(now.UTC())
				terminated = true
			}
		}
	}

	manifest.PhotoSession = snapshotPointer(timed.Snapshot())
	manifest.UpdatedAt = time.Now().UTC()
	if err := r.persistManifest(sessionDir, *manifest); err != nil {
		return fmt.Errorf("persist timed photo session finalizing state: %w", err)
	}
	if err := timed.Finalize(); err != nil {
		return fmt.Errorf("finalize timed photo session: %w", err)
	}
	manifest.PhotoSession = snapshotPointer(timed.Snapshot())
	manifest.CompletedShots = len(result.CapturePaths)
	manifest.UpdatedAt = time.Now().UTC()
	if err := r.persistManifest(sessionDir, *manifest); err != nil {
		return fmt.Errorf("persist finalized timed photo session: %w", err)
	}
	r.emit(Event{Type: "timed_session_finalized", State: result.State, SessionID: result.SessionID,
		Shot: len(result.CapturePaths), Total: policy.StillPhotoQuota})
	return nil
}

func snapshotPointer(snapshot session.PhotoSessionRuntimeSnapshot) *session.PhotoSessionRuntimeSnapshot {
	return &snapshot
}

func (r *Runner) captureTimedStill(ctx context.Context, cfg Config, captureDir string, shot int) (string, time.Duration, error) {
	if err := stationconfig.ValidateStorageChild(cfg.WorkDir, filepath.Dir(captureDir)); err != nil {
		return "", 0, fmt.Errorf("revalidate session workspace: %w", err)
	}
	if err := stationconfig.ValidateStorageChild(filepath.Dir(captureDir), captureDir); err != nil {
		return "", 0, fmt.Errorf("revalidate capture directory: %w", err)
	}
	finalPath := filepath.Join(captureDir, fmt.Sprintf("capture-%02d.jpg", shot))
	attemptDir, stagedPath, err := r.newCaptureStagingAttempt(captureDir, shot)
	if err != nil {
		return "", 0, fmt.Errorf("prepare staging area: %w", err)
	}
	started := time.Now()
	captured, err := r.Camera.Capture(ctx, camera.CaptureRequest{
		Sequence: shot, Width: cfg.CaptureWidth, Height: cfg.CaptureHeight, OutputPath: stagedPath,
	})
	duration := time.Since(started)
	if err != nil {
		return "", duration, err
	}
	if captured.Sequence != shot || strings.TrimSpace(captured.Path) == "" ||
		filepath.Clean(captured.Path) != filepath.Clean(stagedPath) {
		return "", duration, errors.New("camera returned an invalid sequence or staging path")
	}
	info, err := os.Lstat(captured.Path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Size() == 0 {
		if err == nil {
			err = errors.New("staged capture is not a non-empty regular file")
		}
		return "", duration, err
	}
	if err := session.ValidateJPEGFile(captured.Path); err != nil {
		return "", duration, err
	}
	if err := syncStagedCapture(captured.Path); err != nil {
		return "", duration, err
	}
	if err := r.publishCaptureFile(stagedPath, finalPath); err != nil {
		return "", duration, err
	}
	if err := os.Remove(attemptDir); err != nil {
		return "", duration, err
	}
	stagingRoot := filepath.Dir(attemptDir)
	if err := syncCaptureDirectory(stagingRoot); err != nil {
		return "", duration, err
	}
	entries, err := os.ReadDir(stagingRoot)
	if err != nil {
		return "", duration, err
	}
	if len(entries) == 0 {
		if err := os.Remove(stagingRoot); err != nil {
			return "", duration, err
		}
		if err := syncCaptureDirectory(captureDir); err != nil {
			return "", duration, err
		}
	}
	return finalPath, duration, nil
}

func (r *Runner) waitTimedCountdown(
	ctx context.Context,
	timed *session.TimedPhotoSession,
	reservation session.PhotoCaptureReservation,
	duration time.Duration,
	sessionDeadline time.Time,
	customerEnd <-chan time.Time,
	result *Result,
	quota int,
) (<-chan time.Time, bool, error) {
	startedAt := time.Now()
	countdownDeadline := startedAt.Add(duration)
	lastCountdown := -1
	lastSessionRemaining := -1
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		if err := ctx.Err(); err != nil {
			now := time.Now().UTC()
			_ = timed.CompleteStillCapture(reservation, false, now)
			return customerEnd, false, fmt.Errorf("timed photo countdown interrupted: %w", err)
		}
		now := time.Now()
		sessionRemaining := sessionDeadline.Sub(now)
		if sessionRemaining <= 0 {
			endedAt := now.UTC()
			timed.Expire(endedAt)
			if err := timed.CompleteStillCapture(reservation, false, endedAt); err != nil {
				return customerEnd, false, fmt.Errorf("release timed capture reservation after session expiry: %w", err)
			}
			return customerEnd, true, nil
		}
		countdownRemaining := countdownDeadline.Sub(now)
		if countdownRemaining <= 0 {
			r.emit(Event{Type: "countdown", State: result.State, SessionID: result.SessionID,
				Shot: reservation.Shot, Total: quota, Seconds: 0})
			return customerEnd, false, nil
		}

		countdownSeconds := int((countdownRemaining + time.Second - 1) / time.Second)
		if countdownSeconds != lastCountdown {
			lastCountdown = countdownSeconds
			r.emit(Event{Type: "countdown", State: result.State, SessionID: result.SessionID,
				Shot: reservation.Shot, Total: quota, Seconds: countdownSeconds})
		}
		sessionSeconds := int((sessionRemaining + time.Second - 1) / time.Second)
		if sessionSeconds != lastSessionRemaining {
			lastSessionRemaining = sessionSeconds
			r.emit(Event{Type: "timed_session_tick", State: result.State, SessionID: result.SessionID,
				Shot: len(result.CapturePaths), Total: quota, Seconds: sessionSeconds})
		}

		select {
		case <-ctx.Done():
			continue
		case endedAt, ok := <-customerEnd:
			if !ok {
				customerEnd = nil
				continue
			}
			if err := timed.EndByCustomer(endedAt.UTC()); err != nil && !errors.Is(err, session.ErrPhotoSessionNotActive) {
				return customerEnd, false, fmt.Errorf("end timed photo session during countdown: %w", err)
			}
			if err := timed.CompleteStillCapture(reservation, false, time.Now().UTC()); err != nil {
				return customerEnd, false, fmt.Errorf("release timed capture reservation after customer end: %w", err)
			}
			return customerEnd, true, nil
		case <-ticker.C:
		}
	}
}

func adapterSource(adapter session.PhotoTriggerAdapter) string {
	if adapter == nil {
		return "<nil>"
	}
	return adapter.Source()
}
