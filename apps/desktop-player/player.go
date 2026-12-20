package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
	fakecamera "github.com/dongsinhho/PhotoBooth/internal/booth/camera/fake"
	"github.com/dongsinhho/PhotoBooth/internal/booth/camera/recovery"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/output"
	"github.com/dongsinhho/PhotoBooth/internal/booth/payment"
	"github.com/dongsinhho/PhotoBooth/internal/booth/render"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
	"github.com/dongsinhho/PhotoBooth/internal/booth/workflow"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed assets/photo-strip-v1.json
var embeddedSampleFrame []byte

const syntheticOnlyEnv = "PHOTOBOOTH_SYNTHETIC_ONLY"

func syntheticOnlyMode() bool {
	return os.Getenv(syntheticOnlyEnv) == "1"
}

type playerRuntimeConfig struct {
	stationConfig     stationconfig.StoreConfig
	profileSnapshot   *session.ModularProfileSnapshot
	framePath         string
	workDir           string
	outputDir         string
	shotCount         int
	countdown         time.Duration
	interval          time.Duration
	timedPhotoSession bool
	timedTriggers     chan session.PhotoTriggerEvent
	timedCustomerEnd  chan time.Time
}

func (a *App) playerRuntimeConfigLocked() playerRuntimeConfig {
	return playerRuntimeConfig{
		stationConfig:    a.stationConfig,
		profileSnapshot:  a.activeProfileSnapshot,
		framePath:        a.framePath,
		workDir:          a.workDir,
		outputDir:        a.outputDir,
		shotCount:        a.playerShotCount,
		countdown:        a.playerCountdown,
		interval:         a.playerInterval,
		timedTriggers:    a.timedTriggers,
		timedCustomerEnd: a.timedCustomerEnd,
	}
}

type PlayerSession struct {
	ID                    string                   `json:"-"`
	CustomerToken         string                   `json:"-"`
	OutputRetrying        bool                     `json:"-"`
	State                 string                   `json:"state"`
	Captured              int                      `json:"captured"`
	Total                 int                      `json:"total"`
	CurrentShot           int                      `json:"current_shot"`
	CountdownSeconds      int                      `json:"countdown_seconds"`
	Message               string                   `json:"message"`
	ErrorMessage          string                   `json:"-"`
	CameraMode            string                   `json:"-"`
	OutputPath            string                   `json:"-"`
	RenderedPath          string                   `json:"-"`
	OutputTargets         []PlayerOutputTargetView `json:"-"`
	PreviewDataURL        string                   `json:"preview_data_url,omitempty"`
	CapturePreviews       []string                 `json:"capture_previews,omitempty"`
	DemoMode              bool                     `json:"demo_mode"`
	TimedPhotoSession     bool                     `json:"timed_photo_session"`
	TimerRemainingSeconds int                      `json:"timer_remaining_seconds,omitempty"`
	timedSessionReady     bool
}

// ExportablePhoto describes a finalized local JPEG without exposing its path.
type ExportablePhoto struct {
	SessionID string    `json:"session_id"`
	SizeBytes int64     `json:"size_bytes"`
	SavedAt   time.Time `json:"saved_at"`
}

const (
	playerEventName = "photo-session"
	playerShotCount = 3
	playerWidth     = 1280
	playerHeight    = 720
)

// StartPhotoSession starts real Windows webcam capture, rendering and local output.
// It returns immediately; the UI receives progress via the "photo-session" event.
func (a *App) StartPhotoSession() (PlayerSession, error) {
	// Keep synthetic-only enforcement consistent across platforms. On Linux or
	// macOS the following platform guard still rejects real capture when the
	// synthetic-only test mode is not active.
	if syntheticOnlyMode() {
		return PlayerSession{}, errors.New("real-camera capture is disabled for this synthetic-only run")
	}
	if runtime.GOOS != "windows" {
		return PlayerSession{}, errors.New("real webcam capture in this UI build is currently supported on Windows only")
	}
	return a.startPhotoSession(false)
}

// StartDemoPhotoSession runs the same workflow with generated images, without a webcam.
func (a *App) StartDemoPhotoSession() (PlayerSession, error) {
	return a.startPhotoSession(true)
}

func (a *App) startPhotoSession(demo bool) (PlayerSession, error) {
	return a.startPhotoSessionWithOperator(demo, false)
}

// startPhotoSessionFromOperator is used only after an explicit recovery action.
// It leaves Operator Mode and transitions into the new Customer session.
func (a *App) startPhotoSessionFromOperator(demo bool) (PlayerSession, error) {
	return a.startPhotoSessionWithOperator(demo, true)
}

func (a *App) startPhotoSessionWithOperator(demo, operatorInitiated bool) (PlayerSession, error) {
	if !demo && syntheticOnlyMode() {
		return PlayerSession{}, errors.New("real-camera capture is disabled for this synthetic-only run")
	}
	a.cameraLifecycleMu.Lock()
	defer a.cameraLifecycleMu.Unlock()
	if operatorInitiated {
		if err := a.requireOperator(); err != nil {
			return PlayerSession{}, err
		}
		if err := a.operatorTransitionReadyLocked(); err != nil {
			return PlayerSession{}, err
		}
	} else if err := a.requireCustomer(); err != nil {
		return PlayerSession{}, err
	}
	if err := a.stopCameraPreviewLocked(); err != nil {
		return PlayerSession{}, fmt.Errorf("stop live camera preview before capture: %w", err)
	}
	if err := a.preparePlayerPaths(); err != nil {
		return PlayerSession{}, err
	}
	a.mu.Lock()
	if a.settingsError != "" {
		message := a.settingsError
		a.mu.Unlock()
		return PlayerSession{}, fmt.Errorf("station settings need attention before capture: %s", message)
	}
	if a.settingsSaving {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("station settings are being saved; try again in a moment")
	}
	if a.playerRunning {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("a photo session is already running")
	}
	if a.player.State == string(session.Editing) && !operatorInitiated {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("finish or explicitly recover the current photo edit before starting another session")
	}
	if a.outputRetrying {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("wait for the local output retry to finish before starting another session")
	}
	if a.retentionBusy {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("wait for local retention cleanup to finish before starting a session")
	}

	// Reserve the station profile while the read-only readiness probe runs.
	// This prevents settings and frame-package changes between observation and
	// the immutable runtime config snapshot used by the workflow.
	a.settingsSaving = true
	readinessConfig := a.stationConfig
	readinessConfig.Frame.ConfigPath = a.framePath
	readinessConfig.Storage.SessionsDir = a.workDir
	readinessConfig.Storage.OutputDir = a.outputDir
	readinessConfigPath := a.settingsPath
	a.mu.Unlock()

	preflightCtx, preflightCancel := context.WithTimeout(a.playerBaseContext(), 15*time.Second)
	readiness := resolveStationProfile(preflightCtx, readinessConfig, readinessConfigPath, demo, nil)
	preflightCancel()

	a.mu.Lock()
	a.settingsSaving = false
	if !readiness.Ready {
		problems := strings.Join(readiness.Problems, "; ")
		a.mu.Unlock()
		return PlayerSession{}, fmt.Errorf("station profile is not ready: %s", problems)
	}
	snapshotConfig := readinessConfig
	if demo {
		snapshotConfig.Camera.Provider = "fake"
		snapshotConfig.Camera.Device = ""
		snapshotConfig.Camera.Width = 640
		snapshotConfig.Camera.Height = 480
		snapshotConfig.Camera.FPS = 30
	}
	profileSnapshot, snapshotErr := workflow.BuildModularProfileSnapshot(snapshotConfig, readiness)
	if snapshotErr != nil {
		a.mu.Unlock()
		return PlayerSession{}, fmt.Errorf("build immutable modular profile snapshot: %w", snapshotErr)
	}
	if a.playerRunning || a.outputRetrying || a.retentionBusy {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("station state changed during profile readiness check; try again")
	}
	id, err := newPlayerSessionID()
	if err != nil {
		a.mu.Unlock()
		return PlayerSession{}, err
	}
	token, err := newCustomerSessionToken()
	if err != nil {
		a.mu.Unlock()
		return PlayerSession{}, fmt.Errorf("generate customer session token: %w", err)
	}
	a.activeProfileSnapshot = profileSnapshot
	if operatorInitiated {
		if controller := a.operatorController(); controller != nil {
			controller.Lock()
		}
	}
	runConfig := a.playerRuntimeConfigLocked()
	a.timedEndRequested = false
	runConfig.timedPhotoSession = profileSnapshot.Modules.PhotoSession.Enabled
	if runConfig.timedPhotoSession {
		runConfig.timedTriggers = make(chan session.PhotoTriggerEvent, 16)
		runConfig.timedCustomerEnd = make(chan time.Time, 1)
		a.timedTriggers = runConfig.timedTriggers
		a.timedCustomerEnd = runConfig.timedCustomerEnd
	} else {
		a.timedTriggers, a.timedCustomerEnd = nil, nil
	}
	mode, message := "Windows webcam", "Preparing camera and frame…"
	if runtime.GOOS == "linux" {
		mode = "Linux V4L2 webcam"
	}
	if demo {
		mode, message = "Synthetic camera", "Preparing a demo capture…"
	}
	a.player = PlayerSession{ID: id, CustomerToken: token, State: "preflight", Total: runConfig.shotCount, Message: message, CameraMode: mode, DemoMode: demo, TimedPhotoSession: runConfig.timedPhotoSession}
	ctx, cancel := context.WithCancel(a.playerBaseContext())
	a.playerCancel, a.playerRunning = cancel, true
	snapshot := clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)
	go func() {
		defer cancel()
		a.runPhotoSession(ctx, id, 0, demo, false, runConfig)
	}()
	return snapshot, nil
}

// ContinuePhotoSession preserves earlier shots and retries only the unfinished ones.
func (a *App) ContinuePhotoSession(sessionToken string) (PlayerSession, error) {
	a.cameraLifecycleMu.Lock()
	defer a.cameraLifecycleMu.Unlock()
	if err := a.requireCustomer(); err != nil {
		return PlayerSession{}, err
	}
	sessionID, err := a.resolveCustomerSessionToken(sessionToken)
	if err != nil {
		return PlayerSession{}, err
	}
	a.mu.Lock()
	if a.settingsError != "" {
		message := a.settingsError
		a.mu.Unlock()
		return PlayerSession{}, fmt.Errorf("station settings need attention before continuing capture: %s", message)
	}
	if a.settingsSaving {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("station settings are being saved; try again in a moment")
	}
	if a.outputRetrying {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("wait for the local output retry to finish")
	}
	if a.retentionBusy {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("wait for local retention cleanup to finish")
	}
	if a.playerRunning {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("the current session is still running")
	}
	if sessionID == "" || sessionID != a.player.ID {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("session ID does not match the current photo session")
	}
	if syntheticOnlyMode() && !a.player.DemoMode {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("continuing a real-camera session is disabled for this synthetic-only run")
	}
	if a.player.State != string(session.Failed) && a.player.State != string(session.TimedOut) {
		a.mu.Unlock()
		return PlayerSession{}, fmt.Errorf("cannot continue a session in state %q", a.player.State)
	}
	if a.player.TimedPhotoSession {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("timed photo sessions cannot be resumed yet; preserve the interrupted session and start a new one")
	}
	if a.player.Captured >= a.player.Total {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("all photos have already been captured; start a new session")
	}
	resumeCount, demo := a.player.Captured, a.player.DemoMode
	runConfig := a.playerRuntimeConfigLocked()
	runConfig = restoreRuntimeConfigFromProfile(runConfig, runConfig.profileSnapshot)
	a.player.State = "reconnecting"
	a.player.Message = "Reopening the camera; completed photos will be kept…"
	a.player.ErrorMessage = ""
	ctx, cancel := context.WithCancel(a.playerBaseContext())
	a.playerCancel, a.playerRunning = cancel, true
	snapshot := clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)
	go func() {
		defer cancel()
		a.runPhotoSession(ctx, sessionID, resumeCount, demo, true, runConfig)
	}()
	return snapshot, nil
}

// RestartPhotoSession creates a clean session with a new ID after a failure.
func (a *App) RestartPhotoSession(sessionToken string) (PlayerSession, error) {
	if err := a.requireCustomer(); err != nil {
		return PlayerSession{}, err
	}
	sessionID, err := a.resolveCustomerSessionToken(sessionToken)
	if err != nil {
		return PlayerSession{}, err
	}
	a.mu.Lock()
	if a.outputRetrying {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("wait for the local output retry to finish")
	}
	if a.retentionBusy {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("wait for local retention cleanup to finish")
	}
	if a.playerRunning {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("the current session is still running")
	}
	if sessionID == "" || sessionID != a.player.ID {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("session ID does not match the current photo session")
	}
	if syntheticOnlyMode() && !a.player.DemoMode {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("restarting a real-camera session is disabled for this synthetic-only run")
	}
	if a.player.State != string(session.Failed) && a.player.State != string(session.TimedOut) {
		a.mu.Unlock()
		return PlayerSession{}, fmt.Errorf("cannot restart a session in state %q", a.player.State)
	}
	demo := a.player.DemoMode
	a.mu.Unlock()
	return a.startPhotoSession(demo)
}

func (a *App) CancelPhotoSession(sessionToken string) error {
	a.cameraLifecycleMu.Lock()
	defer a.cameraLifecycleMu.Unlock()
	if err := a.requireCustomer(); err != nil {
		return err
	}
	sessionID, err := a.resolveCustomerSessionToken(sessionToken)
	if err != nil {
		return err
	}
	a.mu.Lock()
	if sessionID == "" || sessionID != a.player.ID {
		a.mu.Unlock()
		return errors.New("session ID does not match the current photo session")
	}
	if !a.playerRunning || a.playerCancel == nil {
		a.mu.Unlock()
		return errors.New("there is no running photo session to cancel")
	}
	cancel := a.playerCancel
	a.player.State, a.player.Message = "cancelling", "Cancelling the session and closing the camera…"
	snapshot := clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)
	cancel()
	return nil
}

func (a *App) DismissPhotoSession(sessionToken string) (PlayerSession, error) {
	a.cameraLifecycleMu.Lock()
	defer a.cameraLifecycleMu.Unlock()
	if err := a.requireCustomer(); err != nil {
		return PlayerSession{}, err
	}
	sessionID, err := a.resolveCustomerSessionToken(sessionToken)
	if err != nil {
		return PlayerSession{}, err
	}
	a.mu.Lock()
	if a.settingsSaving {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("wait for settings to finish saving before returning to the start screen")
	}
	if a.playerRunning {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("cancel the running session before returning to the start screen")
	}
	if a.player.State == string(session.Editing) {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("confirm the current photo edit before returning to the start screen")
	}
	if a.outputRetrying {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("wait for the local output retry to finish before returning to the start screen")
	}
	if a.player.ID != "" && sessionID != a.player.ID {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("session ID does not match the current photo session")
	}
	a.player = PlayerSession{State: "idle", Total: a.playerShotCount, Message: "Ready to take photos."}
	snapshot := clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)
	return snapshot, nil
}

func (a *App) CurrentPhotoSession() PlayerSession {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.player.State == "idle" || a.player.Total == 0 {
		a.player.Total = a.playerShotCount
	}
	if a.player.State == "" {
		a.player.State = "idle"
	}
	return clonePlayerSession(a.player)
}

// RetryPhotoOutput republishes a preserved rendered session without opening
// the camera or rerunning the renderer. It is only available after all shots
// and the rendered image are present but the local output is still missing.
func (a *App) RetryPhotoOutput(sessionToken string) (PlayerSession, error) {
	// Keep the lifecycle lock until retryPhotoOutput claims outputRetrying.
	// Operator authentication checks that flag under this same lock.
	a.cameraLifecycleMu.Lock()
	defer a.cameraLifecycleMu.Unlock()
	if err := a.requireCustomer(); err != nil {
		return PlayerSession{}, err
	}
	sessionID, err := a.resolveCustomerSessionToken(sessionToken)
	if err != nil {
		return PlayerSession{}, err
	}
	return a.retryPhotoOutput(sessionID, nil)
}

// retryPhotoOutput claims the retry operation under the app mutex before it
// releases the lock, so a fresh session cannot race an interrupted-session retry.
func (a *App) retryPhotoOutput(sessionID string, recovered *session.RecoveryItem) (PlayerSession, error) {
	if err := a.preparePlayerPaths(); err != nil {
		return PlayerSession{}, err
	}

	var recoveredPreviews []string
	recoveredRenderedPreview := ""
	if recovered != nil {
		recoveredPreviews = make([]string, len(recovered.CapturePaths))
		for i, path := range recovered.CapturePaths {
			recoveredPreviews[i], _ = fileImageDataURL(path)
		}
		recoveredRenderedPreview, _ = fileImageDataURL(recovered.RenderedPath)
	}

	a.mu.Lock()
	if a.playerRunning {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("cannot retry local output while a photo session is running")
	}
	if a.outputRetrying {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("a local output retry is already running")
	}
	if a.settingsSaving || a.retentionBusy {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("wait for settings/package/retention operations to finish before retrying local output")
	}
	if sessionID == "" || !isPlayerSessionID(sessionID) {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("invalid session ID for local output retry")
	}
	if recovered != nil {
		if recovered.SessionID != sessionID || recovered.Status != session.RecoveryOutputPending ||
			recovered.Manifest == nil || !session.CapturesCompleteForEditing(*recovered.Manifest) ||
			recovered.CompletedShots != recovered.Manifest.CompletedShots ||
			recovered.ExpectedShots < 1 {
			a.mu.Unlock()
			return PlayerSession{}, errors.New("the recovered session is no longer eligible for local-output retry")
		}
		expectedRendered := filepath.Join(a.workDir, sessionID, "rendered.jpg")
		if strings.TrimSpace(a.workDir) == "" || !sameLocalPath(recovered.RenderedPath, expectedRendered) {
			a.mu.Unlock()
			return PlayerSession{}, errors.New("the preserved rendered image for this recovered session is unavailable")
		}
		customerToken, tokenErr := newCustomerSessionToken()
		if tokenErr != nil {
			a.mu.Unlock()
			return PlayerSession{}, fmt.Errorf("generate customer session token: %w", tokenErr)
		}
		a.player = PlayerSession{
			ID: sessionID, CustomerToken: customerToken, State: string(session.Failed), Captured: recovered.CompletedShots,
			Total: recovered.ExpectedShots, Message: "Your photos were rendered. Retrying only the preserved local output…",
			ErrorMessage: "Recovered after application restart", RenderedPath: recovered.RenderedPath,
			PreviewDataURL: recoveredRenderedPreview, CapturePreviews: recoveredPreviews,
			CameraMode: "Recovered session", DemoMode: recovered.Manifest.DemoMode,
		}
	} else {
		if sessionID != a.player.ID {
			a.mu.Unlock()
			return PlayerSession{}, errors.New("session ID does not match the current photo session")
		}
		if a.player.State == string(session.Completed) || a.player.OutputPath != "" {
			a.mu.Unlock()
			return PlayerSession{}, errors.New("this session already has a finalized local output")
		}
		if a.player.State != string(session.Failed) && a.player.State != string(session.PartialSuccess) && a.player.State != string(session.TimedOut) {
			state := a.player.State
			a.mu.Unlock()
			return PlayerSession{}, fmt.Errorf("cannot retry local output for session state %q", state)
		}
		manifest, manifestErr := session.ReadManifest(filepath.Join(a.workDir, sessionID))
		if manifestErr != nil || manifest.Phase != session.PhaseRendered ||
			!session.CapturesCompleteForEditing(manifest) || manifest.CompletedShots != a.player.Captured ||
			manifest.ExpectedShots != a.player.Total {
			a.mu.Unlock()
			return PlayerSession{}, errors.New("the preserved session is not eligible for local output retry")
		}
		expectedRendered := filepath.Join(a.workDir, sessionID, "rendered.jpg")
		if strings.TrimSpace(a.workDir) == "" || strings.TrimSpace(a.player.RenderedPath) == "" ||
			!sameLocalPath(a.player.RenderedPath, expectedRendered) {
			a.mu.Unlock()
			return PlayerSession{}, errors.New("the preserved rendered image for this session is unavailable")
		}
	}

	a.outputRetrying = true
	a.player.OutputRetrying = true
	a.player.Message = "Retrying the local save from the preserved rendered image…"
	a.player.ErrorMessage = ""
	sessionsRoot, outputRoot, captureCount := a.workDir, a.outputDir, a.player.Captured
	ctx, cancel := context.WithTimeout(a.playerBaseContext(), 2*time.Minute)
	snapshot := clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)

	savedPath, retryErr := output.RetryLocalFromSession(ctx, sessionsRoot, outputRoot, sessionID, captureCount)
	cancel()
	var manifestErr error
	if retryErr == nil {
		manifest, readErr := session.ReadManifest(filepath.Join(sessionsRoot, sessionID))
		if readErr != nil {
			manifestErr = fmt.Errorf("read recovery manifest after output publication: %w", readErr)
		} else if manifest.Phase != session.PhaseRendered {
			manifestErr = fmt.Errorf("session manifest phase %q cannot be finalized by local-output retry", manifest.Phase)
		} else {
			manifest.Phase = session.PhaseOutputFinalized
			manifest.OutputPath = savedPath
			manifest.OutputFinalizedAt = time.Now().UTC()
			manifest.UpdatedAt = manifest.OutputFinalizedAt
			if writeErr := session.WriteManifest(filepath.Join(sessionsRoot, sessionID), manifest); writeErr != nil {
				manifestErr = fmt.Errorf("persist output-finalized recovery manifest: %w", writeErr)
			}
		}
	}

	a.mu.Lock()
	a.outputRetrying = false
	a.player.OutputRetrying = false
	if a.player.ID != sessionID {
		a.mu.Unlock()
		if retryErr != nil {
			return PlayerSession{}, retryErr
		}
		return PlayerSession{}, errors.New("the active photo session changed while local output was being retried")
	}
	if retryErr != nil {
		a.player.ErrorMessage = retryErr.Error()
		a.player.Message = "All photos were captured and rendered, but the local save could not be completed. Resolve the storage/output issue, then retry the local save; no new photos are needed."
	} else {
		a.player.State = string(session.Completed)
		a.player.OutputPath = savedPath
		if manifestErr != nil {
			a.player.ErrorMessage = manifestErr.Error()
			a.player.Message = fmt.Sprintf("The local photo was saved, but recovery metadata could not be finalized. Inspect this session before another retry: %s", manifestErr)
		} else {
			a.player.ErrorMessage = ""
			a.player.Message = fmt.Sprintf("All %d photos were captured, rendered, and saved locally.", captureCount)
		}
	}
	snapshot = clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)
	if retryErr != nil {
		return snapshot, retryErr
	}
	return snapshot, nil
}

// ListExportablePhotos returns finalized local JPEGs available to the Operator.
func (a *App) ListExportablePhotos() ([]ExportablePhoto, error) {
	if err := a.requireOperator(); err != nil {
		return nil, err
	}
	if err := a.preparePlayerPaths(); err != nil {
		return nil, err
	}
	rootInfo, err := os.Lstat(a.outputDir)
	if err != nil {
		return nil, fmt.Errorf("inspect local photo output folder: %w", err)
	}
	if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("local photo output folder is not a safe directory")
	}
	entries, err := os.ReadDir(a.outputDir)
	if err != nil {
		return nil, fmt.Errorf("list finalized local photos: %w", err)
	}
	photos := make([]ExportablePhoto, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || !isPlayerSessionID(entry.Name()) {
			continue
		}
		sessionDir := filepath.Join(a.outputDir, entry.Name())
		dirInfo, err := os.Lstat(sessionDir)
		if err != nil || !dirInfo.IsDir() || dirInfo.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if err := stationconfig.ValidateStorageChild(a.outputDir, sessionDir); err != nil {
			continue
		}
		photoPath := filepath.Join(sessionDir, "photo.jpg")
		photoInfo, err := os.Lstat(photoPath)
		if err != nil || !photoInfo.Mode().IsRegular() || photoInfo.Size() < 1 {
			continue
		}
		photos = append(photos, ExportablePhoto{
			SessionID: entry.Name(),
			SizeBytes: photoInfo.Size(),
			SavedAt:   photoInfo.ModTime(),
		})
	}
	sort.Slice(photos, func(i, j int) bool {
		return photos[i].SavedAt.After(photos[j].SavedAt)
	})
	return photos, nil
}

// OpenPhotoOutputFolder opens Explorer on the finalized image for this session.
// ExportPhoto opens a native Save dialog and copies the finalized local JPEG.
// It is deliberately Operator-only and never changes the saved session.
func (a *App) ExportPhoto(sessionID string) (string, error) {
	if err := a.requireOperator(); err != nil {
		return "", err
	}
	if a.ctx == nil {
		return "", errors.New("the export file picker is unavailable before the UI starts")
	}
	source, err := a.finalizedPhotoPath(sessionID)
	if err != nil {
		return "", err
	}
	destination, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "Export finalized photo",
		DefaultFilename: "photobooth-" + sessionID[:8] + ".jpg",
		Filters:         []wailsruntime.FileFilter{{DisplayName: "JPEG image", Pattern: "*.jpg;*.jpeg"}},
	})
	if err != nil {
		return "", fmt.Errorf("choose export destination: %w", err)
	}
	if strings.TrimSpace(destination) == "" {
		return "", nil // user cancelled the dialog
	}
	return output.ExportJPEG(context.Background(), source, destination)
}

func (a *App) finalizedPhotoPath(sessionID string) (string, error) {
	if !isPlayerSessionID(sessionID) {
		return "", errors.New("invalid session ID")
	}
	if err := a.preparePlayerPaths(); err != nil {
		return "", err
	}
	a.mu.Lock()
	outputRoot := a.outputDir
	a.mu.Unlock()
	return finalizedPhotoPathAt(outputRoot, sessionID)
}

func finalizedPhotoPathAt(outputRoot, sessionID string) (string, error) {
	path := filepath.Join(outputRoot, sessionID, "photo.jpg")
	if err := stationconfig.ValidateStorageChild(outputRoot, filepath.Dir(path)); err != nil {
		return "", fmt.Errorf("validate finalized photo session: %w", err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", fmt.Errorf("find finalized local photo: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() < 1 {
		return "", errors.New("finalized local photo is not a non-empty regular file")
	}
	return path, nil
}

// exportPhotoToPath is separated from the native dialog for deterministic tests.
func (a *App) exportPhotoToPath(sessionID, destination string) (string, error) {
	if err := a.requireOperator(); err != nil {
		return "", err
	}
	source, err := a.finalizedPhotoPath(sessionID)
	if err != nil {
		return "", err
	}
	return output.ExportJPEG(context.Background(), source, destination)
}

func (a *App) OpenPhotoOutputFolder(sessionID string) error {
	if err := a.requireOperator(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return errors.New("opening a Windows output folder is only supported on Windows")
	}
	if !isPlayerSessionID(sessionID) {
		return errors.New("invalid session ID")
	}
	if err := a.preparePlayerPaths(); err != nil {
		return err
	}
	path := filepath.Join(a.outputDir, sessionID, "photo.jpg")
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("find saved photo: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("saved photo path is not a regular file")
	}
	return exec.Command("explorer.exe", "/select,", path).Start()
}

func (a *App) runPhotoSession(ctx context.Context, sessionID string, resumeCount int, demo bool, resumeExisting bool, runConfig playerRuntimeConfig) {
	workflowConfig := playerWorkflowConfig(runConfig, sessionID, resumeCount, demo, resumeExisting)
	fullCaptureRecovery := resumeExisting && resumeCount == runConfig.shotCount
	var provider camera.Provider
	if !fullCaptureRecovery {
		if demo {
			provider = fakecamera.New()
		} else {
			provider = newSessionPreviewProvider(newConfiguredCameraProvider(runConfig.stationConfig, func(event recovery.Event) {
				a.handleRecoveryEvent(sessionID, event)
			}), func(frame sessionCameraPreviewFrame) {
				if a.publishSessionPreview != nil {
					a.publishSessionPreview(frame)
				} else if a.ctx != nil {
					wailsruntime.EventsEmit(a.ctx, sessionCameraPreviewEventName, frame)
				}
			})
		}
	}
	dispatcher, dispatchErr := newPlayerOutputDispatcher(runConfig.stationConfig, runConfig.workDir, runConfig.outputDir, demo)
	paymentGate, paymentErr := payment.NewGate(runConfig.stationConfig.Payment)
	var runErr error
	var result workflow.Result
	if dispatchErr != nil {
		runErr = fmt.Errorf("configure media delivery: %w", dispatchErr)
	} else if paymentErr != nil {
		runErr = fmt.Errorf("configure payment policy: %w", paymentErr)
	} else {
		runner := &workflow.Runner{
			Camera: provider, Renderer: render.New(), Output: dispatcher, PaymentGate: paymentGate,
			OnEvent: func(event workflow.Event) { a.handleWorkflowEvent(sessionID, event) },
		}
		result, runErr = runner.Run(ctx, workflowConfig)
	}
	previews := make([]string, len(result.CapturePaths))
	for i, path := range result.CapturePaths {
		previews[i], _ = fileImageDataURL(path)
	}
	finalPreview := ""
	if result.RenderedPath != "" {
		finalPreview, _ = fileImageDataURL(result.RenderedPath)
	}

	a.mu.Lock()
	if a.player.ID != sessionID {
		a.mu.Unlock()
		return
	}
	a.playerRunning, a.playerCancel = false, nil
	a.timedTriggers, a.timedCustomerEnd = nil, nil
	a.player.Captured, a.player.CurrentShot = len(result.CapturePaths), len(result.CapturePaths)
	a.player.CountdownSeconds = 0
	a.player.CapturePreviews = previews
	a.player.RenderedPath, a.player.OutputPath, a.player.PreviewDataURL = result.RenderedPath, result.OutputPath, finalPreview
	a.player.OutputTargets = playerOutputTargetViews(result.OutputResults)
	if runErr != nil {
		state := result.State
		if state == "" || state == session.Idle || state == session.Preflight || state == session.Capturing {
			state = session.Failed
		}
		a.player.State = string(state)
		a.player.ErrorMessage = runErr.Error()
		a.player.Message = playerFailureMessage(runErr, demo, result)
	} else {
		a.player.State = string(result.State)
		a.player.ErrorMessage = ""
		if result.State == session.Editing {
			a.player.Message = "Your photos are ready. Review them, choose a frame and confirm your edit before the final photo is rendered or saved."
		} else {
			a.player.Message = playerCompletionMessage(result)
		}
	}
	snapshot := clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)
}

func (a *App) handleWorkflowEvent(sessionID string, event workflow.Event) {
	preview := ""
	if event.Type == "captured" && event.Path != "" {
		preview, _ = fileImageDataURL(event.Path)
	}
	a.mu.Lock()
	if a.player.ID != sessionID || !a.playerRunning {
		a.mu.Unlock()
		return
	}
	switch event.Type {
	case "state":
		// The runner can emit a terminal domain state before its caller has
		// loaded the final preview/output metadata. Keep the UI in its current
		// non-terminal state until runPhotoSession publishes the final snapshot.
		if event.State.Terminal() {
			a.player.Message = "Finalizing photo previews and local output..."
		} else if event.State == session.Editing {
			// The Runner has closed the camera and persisted PhaseEditing, but
			// this goroutine has not yet projected all capture previews or
			// released playerRunning. Publish Editing only from runPhotoSession
			// after that final customer-safe snapshot is ready.
			a.player.Message = "Your photos are ready. Preparing the gallery..."
		} else {
			a.player.State, a.player.Message = string(event.State), event.Message
		}
	case "countdown":
		a.player.State, a.player.CurrentShot = string(event.State), event.Shot
		a.player.CountdownSeconds = event.Seconds
		if event.Seconds > 0 {
			a.player.Message = fmt.Sprintf("Shot %d of %d in %d…", event.Shot, event.Total, event.Seconds)
		} else {
			a.player.Message = fmt.Sprintf("Capturing shot %d of %d…", event.Shot, event.Total)
		}
	case "timed_session_started":
		a.player.TimedPhotoSession = true
		a.player.timedSessionReady = true
		a.player.TimerRemainingSeconds = event.Seconds
		a.player.Message = "Your photo session is ready. Tap Take photo when you are ready."
	case "timed_session_tick":
		a.player.TimerRemainingSeconds = max(0, event.Seconds)
	case "capture_interval":
		a.player.CountdownSeconds = max(0, event.Seconds)
		if event.Seconds > 0 {
			a.player.Message = "Please wait before taking another photo."
		} else {
			a.player.Message = "You can take another photo when you are ready."
		}
	case "trigger_rejected":
		if event.Message != "" {
			a.player.Message = event.Message
		}
	case "photo_quota_reached":
		a.player.TimerRemainingSeconds = max(0, a.player.TimerRemainingSeconds)
		a.player.Message = "You have taken all available photos. You can finish the session now or wait for the timer."
	case "captured":
		a.player.Captured = max(a.player.Captured, event.Shot)
		a.player.CurrentShot, a.player.CountdownSeconds = event.Shot, 0
		a.player.Message = fmt.Sprintf("Captured shot %d of %d.", event.Shot, event.Total)
		if len(a.player.CapturePreviews) <= event.Shot-1 {
			extended := make([]string, event.Shot)
			copy(extended, a.player.CapturePreviews)
			a.player.CapturePreviews = extended
		}
		if event.Shot > 0 && event.Shot <= len(a.player.CapturePreviews) {
			a.player.CapturePreviews[event.Shot-1] = preview
		}
	case "rendered":
		a.player.State, a.player.RenderedPath = string(event.State), event.Path
		a.player.Message = "Rendering the photo strip…"
	case "output_target":
		a.player.State = string(event.State)
		if event.Status == string(output.TargetSucceeded) && event.Path != "" {
			a.player.OutputPath = event.Path
		}
		view := PlayerOutputTargetView{
			Name: event.Target, Status: event.Status, JobID: event.JobID,
			Error: event.Message, DurationMS: float64(event.Duration.Microseconds()) / 1000,
		}
		updated := false
		for index := range a.player.OutputTargets {
			if a.player.OutputTargets[index].Name == view.Name {
				a.player.OutputTargets[index] = view
				updated = true
				break
			}
		}
		if !updated {
			a.player.OutputTargets = append(a.player.OutputTargets, view)
		}
	case "failed", "completed", "partial_success":
		a.mu.Unlock()
		return
	}
	snapshot := clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)
}

func (a *App) handleRecoveryEvent(sessionID string, event recovery.Event) {
	a.mu.Lock()
	if a.player.ID != sessionID || !a.playerRunning {
		a.mu.Unlock()
		return
	}
	switch event.Type {
	case "recovery_started":
		a.player.State, a.player.Message = "reconnecting", "The camera disconnected. Reconnect it now; PhotoBooth is trying automatically."
		a.player.ErrorMessage = ""
	case "recovery_open_attempt_failed":
		a.player.State = "reconnecting"
		a.player.Message = fmt.Sprintf("Waiting for the camera to return (attempt %d of %d)…", event.Attempt, event.Total)
	case "recovery_provider_opened":
		a.player.State, a.player.Message = "capturing", "Camera reconnected. Resuming the current capture…"
	case "recovery_succeeded":
		a.player.State, a.player.Message = "capturing", "Camera recovery succeeded."
	case "recovery_failed":
		if event.Err != nil {
			a.player.ErrorMessage = event.Err.Error()
		}
		a.player.Message = "Camera recovery timed out. Reconnect the webcam, then choose Continue to retry the remaining shots."
	default:
		a.mu.Unlock()
		return
	}
	snapshot := clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)
}

func (a *App) preparePlayerPaths() error {
	a.pathsMu.Lock()
	defer a.pathsMu.Unlock()
	if a.settingsPath != "" && a.framePath != "" && a.workDir != "" && a.outputDir != "" {
		return nil
	}
	// Existing workflow tests inject a complete set of paths; keep those tests
	// isolated from the user's real station profile.
	if a.settingsPath == "" && a.playerDataDir == "" && a.framePath != "" && a.workDir != "" && a.outputDir != "" {
		return nil
	}
	base := strings.TrimSpace(a.playerDataDir)
	if base == "" {
		// Explicitly scoped local data roots support portable setups and isolated
		// UI smoke tests. With no override, use the normal per-user cache folder.
		base = strings.TrimSpace(os.Getenv("PHOTOBOOTH_DATA_DIR"))
	}
	if base == "" {
		cacheDir, err := os.UserCacheDir()
		if err != nil {
			return fmt.Errorf("resolve local application data directory: %w", err)
		}
		base = filepath.Join(cacheDir, "PhotoBooth")
	}
	absoluteBase, err := filepath.Abs(base)
	if err != nil {
		return fmt.Errorf("resolve PhotoBooth data directory: %w", err)
	}
	if err := os.MkdirAll(absoluteBase, 0o700); err != nil {
		return fmt.Errorf("prepare PhotoBooth data directory: %w", err)
	}
	if err := a.loadStationConfig(absoluteBase); err != nil {
		return err
	}
	return nil
}

func (a *App) playerBaseContext() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

func (a *App) emitPlayerSession(snapshot PlayerSession) {
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, playerEventName, snapshot)
	}
}

func clonePlayerSession(source PlayerSession) PlayerSession {
	source.CapturePreviews = append([]string(nil), source.CapturePreviews...)
	source.OutputTargets = append([]PlayerOutputTargetView(nil), source.OutputTargets...)
	return source
}

func fileImageDataURL(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 32<<20 {
		return "", errors.New("image preview is unavailable or exceeds the 32 MiB preview limit")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(data), nil
}

func newPlayerSessionID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("generate photo session ID: %w", err)
	}
	return hex.EncodeToString(id[:]), nil
}

func friendlyPlayerError(err error, demo bool) string {
	if demo {
		return "The demo capture could not finish. You can retry or start a fresh demo session. " + err.Error()
	}
	if errors.Is(err, output.ErrInsufficientStorage) || strings.Contains(strings.ToLower(err.Error()), "no output target succeeded") {
		return "All photos were captured and the strip was rendered, but saving the final local photo failed. Free disk space or resolve the storage issue, then retry the local save without taking the photos again. " + err.Error()
	}
	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "no camera devices"), strings.Contains(lower, "device not found"):
		return "PhotoBooth could not find a webcam. Connect a supported camera, close other camera apps, then choose Continue to retry. " + err.Error()
	case strings.Contains(lower, "camera stream unavailable"), strings.Contains(lower, "invalidated"):
		return "The camera connection was lost. Reconnect it, then choose Continue to capture the remaining photos. " + err.Error()
	default:
		return "The photo session failed. Already captured photos are kept. Fix the issue and choose Continue, or start a fresh session. " + err.Error()
	}
}

func isPlayerSessionID(value string) bool {
	if len(value) != 32 {
		return false
	}
	for _, c := range value {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// PlayerOutputTargetView is the JSON-safe output summary shown in the Preview
// result screen. A printer status of queued means Windows accepted the spool job;
// it never means that paper was physically produced.
type PlayerOutputTargetView struct {
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	JobID      string  `json:"job_id,omitempty"`
	Error      string  `json:"error,omitempty"`
	DurationMS float64 `json:"duration_ms"`
}

func playerOutputTargetViews(results []output.TargetResult) []PlayerOutputTargetView {
	views := make([]PlayerOutputTargetView, 0, len(results))
	for _, result := range results {
		views = append(views, PlayerOutputTargetView{
			Name: result.Name, Status: string(result.Status),
			JobID: result.JobID, Error: result.Error,
			DurationMS: float64(result.Duration.Microseconds()) / 1000,
		})
	}
	return views
}

func playerFailureMessage(err error, demo bool, result workflow.Result) string {
	message := friendlyPlayerError(err, demo)
	if demo {
		return message
	}
	for _, target := range result.OutputResults {
		if target.Name != output.TargetPrinter {
			continue
		}
		var submissionErr *output.PrinterSubmissionError
		switch {
		case errors.As(target.Cause, &submissionErr) && submissionErr.Uncertain:
			message += fmt.Sprintf(" Printer submission outcome is uncertain (job %s). Inspect the Windows queue and physical output; do not resubmit automatically.", submissionErr.JobID)
		case target.Status == output.TargetQueued:
			message += fmt.Sprintf(" Windows accepted printer job %s. This does not confirm physical paper output.", target.JobID)
		case target.Status == output.TargetFailed:
			message += " Printer output failed: " + target.Error
		}
	}
	return message
}

func playerCompletionMessage(result workflow.Result) string {
	localSaved := strings.TrimSpace(result.OutputPath) != ""
	for _, target := range result.OutputResults {
		if target.Name != output.TargetPrinter {
			continue
		}
		switch {
		case target.Status == output.TargetQueued && localSaved:
			return fmt.Sprintf("All %d photos were saved locally. Windows also accepted printer job %s; this confirms spooler acceptance only, not physical paper output.", len(result.CapturePaths), target.JobID)
		case target.Status == output.TargetQueued:
			return fmt.Sprintf("Windows accepted printer job %s, but the independent local save did not complete. Queue acceptance is not proof that paper was produced; inspect the job and physical output.", target.JobID)
		case target.Status == output.TargetFailed && localSaved:
			return fmt.Sprintf("All %d photos were saved locally. Printer output failed: %s. The local photo is preserved independently.", len(result.CapturePaths), target.Error)
		case (target.Status == output.TargetCancelled || target.Status == output.TargetTimedOut) && localSaved:
			return fmt.Sprintf("All %d photos were saved locally. Printer output ended with status %s; inspect the session recovery record before any further print action.", len(result.CapturePaths), target.Status)
		case target.Status == output.TargetFailed:
			return fmt.Sprintf("Printer output failed: %s. The local save also needs recovery; no physical print outcome is claimed.", target.Error)
		}
	}
	if localSaved {
		return fmt.Sprintf("All %d photos were captured, rendered, and saved locally.", len(result.CapturePaths))
	}
	return "The photo strip was rendered, but no local output was published. Inspect the session and retry only the local save if eligible."
}

// newPlayerOutputDispatcher keeps local save as an independent output. Printer
// submission is Windows Preview-only, opt-in, and never enabled for demo runs.
// Local-output recovery uses RetryLocalFromSession directly and never calls this
// function, so retrying a local save cannot implicitly submit a printer job.
func newPlayerOutputDispatcher(cfg stationconfig.StoreConfig, sessionsRoot, outputRoot string, demo bool) (output.Dispatcher, error) {
	local := output.NewLocal(outputRoot)
	if demo || !cfg.Printer.Enabled {
		return local, nil
	}
	if runtime.GOOS != "windows" {
		return nil, errors.New("printer output is available only in the Windows Preview")
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate operator-managed station configuration before printer submission: %w", err)
	}
	if strings.TrimSpace(sessionsRoot) == "" || strings.TrimSpace(outputRoot) == "" {
		return nil, errors.New("printer output requires configured local session and output directories")
	}
	if strings.TrimSpace(cfg.Printer.QueueName) == "" || strings.TrimSpace(cfg.Printer.MediaForm) == "" {
		return nil, errors.New("printer.enabled requires a configured Windows queue name and exact driver media-form name")
	}
	printerTarget, err := output.NewWindowsPrinter(cfg.Printer.QueueName, output.WindowsPrinterOptions{
		MediaForm:    cfg.Printer.MediaForm,
		Landscape:    cfg.Printer.Orientation == stationconfig.PrinterOrientationLandscape,
		FlipVertical: cfg.Printer.Transform.FlipVertical,
	})
	if err != nil {
		return nil, fmt.Errorf("configure Windows printer target: %w", err)
	}
	durablePrinter, err := output.NewDurablePrinter(sessionsRoot, cfg.Printer.QueueName, printerTarget)
	if err != nil {
		return nil, fmt.Errorf("configure durable Windows printer: %w", err)
	}
	return output.NewCoordinator(local, durablePrinter), nil
}
