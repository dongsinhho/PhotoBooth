package session

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

const maxPhotoTriggerEvents = 64

type PhotoSessionStatus string

const (
	PhotoSessionInitializing PhotoSessionStatus = "initializing"
	PhotoSessionActive       PhotoSessionStatus = "active"
	PhotoSessionFinalizing   PhotoSessionStatus = "finalizing"
	PhotoSessionFinalized    PhotoSessionStatus = "finalized"
)

type PhotoSessionTerminationReason string

const (
	PhotoSessionDurationExpired PhotoSessionTerminationReason = "duration_expired"
	PhotoSessionCustomerEnded   PhotoSessionTerminationReason = "customer_ended"
	PhotoSessionInterrupted     PhotoSessionTerminationReason = "process_interrupted"
)

type PhotoTriggerStatus string

const (
	PhotoTriggerReserved  PhotoTriggerStatus = "reserved"
	PhotoTriggerSucceeded PhotoTriggerStatus = "succeeded"
	PhotoTriggerFailed    PhotoTriggerStatus = "failed"
)

type PhotoTriggerRecord struct {
	EventID     string             `json:"event_id"`
	Source      string             `json:"source"`
	OccurredAt  time.Time          `json:"occurred_at"`
	Shot        int                `json:"shot"`
	Status      PhotoTriggerStatus `json:"status"`
	CompletedAt time.Time          `json:"completed_at,omitempty"`
}

type PhotoSessionRuntimeSnapshot struct {
	Status                PhotoSessionStatus            `json:"status"`
	DurationNanoseconds   int64                         `json:"duration_ns"`
	StillPhotoQuota       int                           `json:"still_photo_quota"`
	CameraReadyAt         time.Time                     `json:"camera_ready_at,omitempty"`
	StartedAt             time.Time                     `json:"started_at,omitempty"`
	EndedAt               time.Time                     `json:"ended_at,omitempty"`
	TerminationReason     PhotoSessionTerminationReason `json:"termination_reason,omitempty"`
	SuccessfulStillPhotos int                           `json:"successful_still_photos"`
	TriggerEvents         []PhotoTriggerRecord          `json:"trigger_events,omitempty"`
}

var (
	ErrPhotoSessionNotActive    = errors.New("photo session is not active")
	ErrPhotoSessionExpired      = errors.New("photo session duration has expired")
	ErrPhotoSessionQuotaReached = errors.New("still-photo quota has been reached")
	ErrPhotoCaptureInProgress   = errors.New("a still-photo capture is already in progress")
	ErrPhotoTriggerDuplicate    = errors.New("photo trigger event has already been accepted")
	ErrPhotoTriggerInvalid      = errors.New("photo trigger event is invalid or unsupported")
	ErrPhotoReservationInvalid  = errors.New("photo capture reservation is invalid")
)

type PhotoTriggerEvent struct {
	ID         string
	Source     string
	OccurredAt time.Time
}

type PhotoCaptureReservation struct {
	EventID string
	Shot    int
}

type TimedPhotoSession struct {
	mu         sync.Mutex
	duration   time.Duration
	quota      int
	sources    []string
	status     PhotoSessionStatus
	startedAt  time.Time
	endedAt    time.Time
	reason     PhotoSessionTerminationReason
	successful int
	inFlight   *PhotoCaptureReservation
	events     []PhotoTriggerRecord
	seen       map[string]struct{}
}

func NewTimedPhotoSession(duration time.Duration, quota int, sources []string) (*TimedPhotoSession, error) {
	if duration <= 0 {
		return nil, errors.New("photo session duration must be greater than zero")
	}
	if quota < 1 || quota > 12 {
		return nil, errors.New("still-photo quota must be between 1 and 12")
	}
	if len(sources) == 0 || len(sources) > 8 {
		return nil, errors.New("photo session must have between 1 and 8 trigger sources")
	}
	normalized := make([]string, 0, len(sources))
	seen := make(map[string]struct{}, len(sources))
	for _, source := range sources {
		source = strings.TrimSpace(strings.ToLower(source))
		if source == "" || len(source) > 32 {
			return nil, errors.New("photo trigger source must contain between 1 and 32 characters")
		}
		if _, exists := seen[source]; exists {
			return nil, fmt.Errorf("duplicate photo trigger source %q", source)
		}
		seen[source] = struct{}{}
		normalized = append(normalized, source)
	}
	return &TimedPhotoSession{
		duration: duration, quota: quota, sources: normalized,
		status: PhotoSessionInitializing, seen: make(map[string]struct{}),
	}, nil
}

// CameraReady starts the guest timer; camera initialization is not charged.
func (s *TimedPhotoSession) CameraReady(at time.Time) error {
	if s == nil {
		return errors.New("photo session is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != PhotoSessionInitializing {
		return fmt.Errorf("camera-ready transition is invalid from %q", s.status)
	}
	if at.IsZero() {
		return errors.New("camera-ready timestamp is required")
	}
	s.startedAt, s.status = at, PhotoSessionActive
	return nil
}

// ReserveStillCapture atomically accepts one unique trigger and reserves a
// successful-shot slot. Only one capture may be in flight at a time.
func (s *TimedPhotoSession) ReserveStillCapture(event PhotoTriggerEvent, now time.Time) (PhotoCaptureReservation, error) {
	if s == nil {
		return PhotoCaptureReservation{}, errors.New("photo session is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != PhotoSessionActive {
		return PhotoCaptureReservation{}, ErrPhotoSessionNotActive
	}
	source := strings.ToLower(strings.TrimSpace(event.Source))
	if now.IsZero() || event.OccurredAt.IsZero() || event.OccurredAt.After(now) ||
		strings.TrimSpace(event.ID) == "" || len(event.ID) > 128 ||
		!slices.Contains(s.sources, source) || event.OccurredAt.Before(s.startedAt) {
		return PhotoCaptureReservation{}, ErrPhotoTriggerInvalid
	}
	if !now.Before(s.startedAt.Add(s.duration)) {
		s.endLocked(s.startedAt.Add(s.duration), PhotoSessionDurationExpired)
		return PhotoCaptureReservation{}, ErrPhotoSessionExpired
	}
	if _, exists := s.seen[event.ID]; exists {
		return PhotoCaptureReservation{}, ErrPhotoTriggerDuplicate
	}
	if s.successful >= s.quota {
		return PhotoCaptureReservation{}, ErrPhotoSessionQuotaReached
	}
	if s.inFlight != nil {
		return PhotoCaptureReservation{}, ErrPhotoCaptureInProgress
	}
	if len(s.events) >= maxPhotoTriggerEvents {
		return PhotoCaptureReservation{}, errors.New("photo session trigger history is full")
	}
	reservation := PhotoCaptureReservation{EventID: event.ID, Shot: s.successful + 1}
	s.seen[event.ID] = struct{}{}
	s.inFlight = &reservation
	s.events = append(s.events, PhotoTriggerRecord{
		EventID: event.ID, Source: source, OccurredAt: event.OccurredAt,
		Shot: reservation.Shot, Status: PhotoTriggerReserved,
	})
	return reservation, nil
}

// CompleteStillCapture counts only a validated and durably published original.
func (s *TimedPhotoSession) CompleteStillCapture(reservation PhotoCaptureReservation, succeeded bool, at time.Time) error {
	if s == nil {
		return errors.New("photo session is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.inFlight == nil || s.inFlight.EventID != reservation.EventID ||
		s.inFlight.Shot != reservation.Shot || at.IsZero() {
		return ErrPhotoReservationInvalid
	}
	for index := range s.events {
		if s.events[index].EventID == reservation.EventID {
			if succeeded {
				s.events[index].Status = PhotoTriggerSucceeded
				s.successful++
			} else {
				s.events[index].Status = PhotoTriggerFailed
			}
			s.events[index].CompletedAt = at
			break
		}
	}
	s.inFlight = nil
	return nil
}

// Expire closes trigger admission at the deadline. An in-flight capture may
// finish before Finalize releases the session resources.
func (s *TimedPhotoSession) Expire(now time.Time) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != PhotoSessionActive || now.IsZero() || now.Before(s.startedAt.Add(s.duration)) {
		return false
	}
	s.endLocked(s.startedAt.Add(s.duration), PhotoSessionDurationExpired)
	return true
}

// EndByCustomer is the sole early-end operation; there is no Operator
// early-end command in the approved customer flow.
func (s *TimedPhotoSession) EndByCustomer(at time.Time) error {
	if s == nil {
		return errors.New("photo session is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != PhotoSessionActive {
		return ErrPhotoSessionNotActive
	}
	if at.IsZero() {
		return errors.New("customer end timestamp is required")
	}
	if !at.Before(s.startedAt.Add(s.duration)) {
		s.endLocked(s.startedAt.Add(s.duration), PhotoSessionDurationExpired)
		return nil
	}
	s.endLocked(at, PhotoSessionCustomerEnded)
	return nil
}

func (s *TimedPhotoSession) endLocked(at time.Time, reason PhotoSessionTerminationReason) {
	s.status, s.endedAt, s.reason = PhotoSessionFinalizing, at, reason
}

func (s *TimedPhotoSession) Finalize() error {
	if s == nil {
		return errors.New("photo session is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != PhotoSessionFinalizing {
		return fmt.Errorf("photo session cannot finalize from %q", s.status)
	}
	if s.inFlight != nil {
		return ErrPhotoCaptureInProgress
	}
	s.status = PhotoSessionFinalized
	return nil
}

func (s *TimedPhotoSession) Snapshot() PhotoSessionRuntimeSnapshot {
	if s == nil {
		return PhotoSessionRuntimeSnapshot{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return PhotoSessionRuntimeSnapshot{
		Status: s.status, DurationNanoseconds: int64(s.duration), StillPhotoQuota: s.quota,
		StartedAt: s.startedAt, CameraReadyAt: s.startedAt, EndedAt: s.endedAt,
		TerminationReason: s.reason, SuccessfulStillPhotos: s.successful,
		TriggerEvents: append([]PhotoTriggerRecord(nil), s.events...),
	}
}
