package session

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

func validatePhotoSessionRuntime(m Manifest, rt *PhotoSessionRuntimeSnapshot) error {
	if rt == nil {
		return nil
	}
	if m.Version != ModularManifestVersion || m.ProfileSnapshot == nil {
		return errors.New("runtime metadata requires a version-4 modular profile snapshot")
	}
	policy := m.ProfileSnapshot.PhotoSession
	if !rt.CameraReadyAt.IsZero() && (rt.CameraReadyAt.Before(m.CreatedAt) || rt.CameraReadyAt.After(m.UpdatedAt)) {
		return errors.New("camera-ready timestamp is outside the manifest lifecycle")
	}
	if !rt.EndedAt.IsZero() && rt.EndedAt.After(m.UpdatedAt) {
		return errors.New("photo session end timestamp is after manifest updated_at")
	}
	if rt.DurationNanoseconds <= 0 || rt.DurationNanoseconds != policy.DurationNanoseconds ||
		rt.StillPhotoQuota != m.ExpectedShots || rt.StillPhotoQuota != policy.StillPhotoQuota {
		return errors.New("runtime duration/quota must match the immutable session profile")
	}
	if rt.SuccessfulStillPhotos < 0 || rt.SuccessfulStillPhotos > rt.StillPhotoQuota ||
		rt.SuccessfulStillPhotos != m.CompletedShots {
		return errors.New("runtime successful-photo count must match manifest completed_shots")
	}
	switch rt.Status {
	case PhotoSessionInitializing:
		if !rt.CameraReadyAt.IsZero() || !rt.StartedAt.IsZero() || !rt.EndedAt.IsZero() ||
			rt.TerminationReason != "" || len(rt.TriggerEvents) != 0 || rt.SuccessfulStillPhotos != 0 {
			return errors.New("initializing photo session cannot contain active/terminal timestamps or captures")
		}
	case PhotoSessionActive:
		if rt.CameraReadyAt.IsZero() || rt.StartedAt.IsZero() || !rt.CameraReadyAt.Equal(rt.StartedAt) ||
			!rt.EndedAt.IsZero() || rt.TerminationReason != "" {
			return errors.New("active photo session requires matching camera-ready/start timestamps and no end metadata")
		}
	case PhotoSessionFinalizing, PhotoSessionFinalized:
		if rt.CameraReadyAt.IsZero() || rt.StartedAt.IsZero() || !rt.CameraReadyAt.Equal(rt.StartedAt) ||
			rt.EndedAt.IsZero() || rt.EndedAt.Before(rt.StartedAt) {
			return errors.New("finalizing/finalized photo session requires ordered camera-ready/start/end timestamps")
		}
		switch rt.TerminationReason {
		case PhotoSessionDurationExpired:
			if rt.EndedAt.Before(rt.StartedAt.Add(time.Duration(rt.DurationNanoseconds))) {
				return errors.New("duration-expired photo session ended before its deadline")
			}
		case PhotoSessionCustomerEnded:
			if !rt.EndedAt.Before(rt.StartedAt.Add(time.Duration(rt.DurationNanoseconds))) {
				return errors.New("customer-ended photo session must end before its deadline")
			}
		case PhotoSessionInterrupted:
			// Process interruption may be discovered after the original deadline.
			// Recovery closes the old session; it never resumes the timer.
		default:
			return errors.New("photo session termination reason is unknown")
		}
	default:
		return fmt.Errorf("unknown photo session status %q", rt.Status)
	}
	if len(rt.TriggerEvents) > maxPhotoTriggerEvents {
		return errors.New("photo session trigger history exceeds its limit")
	}
	seen := make(map[string]struct{}, len(rt.TriggerEvents))
	successful := 0
	for index, event := range rt.TriggerEvents {
		if strings.TrimSpace(event.EventID) == "" || len(event.EventID) > 128 ||
			strings.TrimSpace(event.Source) == "" || len(event.Source) > 32 ||
			!slices.Contains(policy.TriggerSources, event.Source) || event.OccurredAt.IsZero() ||
			event.Shot < 1 || event.Shot > rt.StillPhotoQuota {
			return fmt.Errorf("trigger_events[%d] metadata is invalid", index)
		}
		if _, exists := seen[event.EventID]; exists {
			return fmt.Errorf("trigger_events contains duplicate event ID %q", event.EventID)
		}
		seen[event.EventID] = struct{}{}
		if rt.StartedAt.IsZero() || event.OccurredAt.Before(rt.StartedAt) ||
			event.OccurredAt.After(m.UpdatedAt) ||
			(!rt.EndedAt.IsZero() && event.OccurredAt.After(rt.EndedAt)) {
			return fmt.Errorf("trigger_events[%d] timestamp is outside the active session", index)
		}
		switch event.Status {
		case PhotoTriggerReserved:
			if !event.CompletedAt.IsZero() ||
				(rt.Status != PhotoSessionActive && rt.Status != PhotoSessionFinalizing) {
				return fmt.Errorf("trigger_events[%d] reserved state is inconsistent", index)
			}
		case PhotoTriggerSucceeded, PhotoTriggerFailed:
			if event.CompletedAt.IsZero() || event.CompletedAt.Before(event.OccurredAt) ||
				event.CompletedAt.After(m.UpdatedAt) {
				return fmt.Errorf("trigger_events[%d] completion timestamp is invalid", index)
			}
			if event.Status == PhotoTriggerSucceeded {
				successful++
			}
		default:
			return fmt.Errorf("trigger_events[%d] status %q is unknown", index, event.Status)
		}
	}
	if successful != rt.SuccessfulStillPhotos {
		return errors.New("successful trigger records do not match successful still-photo count")
	}
	return nil
}
