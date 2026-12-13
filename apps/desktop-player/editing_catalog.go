package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/render"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

// PhotoEditCaptureOption contains a customer-safe preview and its canonical
// committed capture ID. The path and session directory remain inside Go.
type PhotoEditCaptureOption struct {
	ID      string `json:"id"`
	DataURL string `json:"data_url"`
	Index   int    `json:"index"`
}

// PhotoEditFrameOption describes one immutable frame available to this
// session. Its identity always points to a session-owned definition.
type PhotoEditFrameOption struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Version          string `json:"version,omitempty"`
	SlotCount        int    `json:"slot_count"`
	UsingLegacyFrame bool   `json:"using_legacy_frame,omitempty"`
	AssetFile        string `json:"asset_file"`
	DefinitionSHA256 string `json:"definition_sha256"`
	CanvasWidth      int    `json:"canvas_width"`
	CanvasHeight     int    `json:"canvas_height"`
}

// PhotoEditFilterOption is one deterministic filter explicitly enabled by the operator.
type PhotoEditFilterOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PhotoSessionEditingOptions is the bounded, customer-safe editing catalog.
// Filter entries are limited to deterministic presets implemented by the
// local renderer and explicitly enabled by the operator.
type PhotoSessionEditingOptions struct {
	Captures         []PhotoEditCaptureOption `json:"captures"`
	Frames           []PhotoEditFrameOption   `json:"frames"`
	Filters          []PhotoEditFilterOption  `json:"filters"`
	DefaultFrameID   string                   `json:"default_frame_id"`
	DefaultFilterID  string                   `json:"default_filter_id"`
	Frozen           bool                     `json:"frozen"`
	FrozenRecipe     *PhotoEditRecipeRequest  `json:"frozen_recipe,omitempty"`
	FiltersAvailable bool                     `json:"filters_available"`
}

func validEditingCaptureSet(item session.RecoveryItem) bool {
	if item.CompletedShots < 1 || len(item.CapturePaths) != item.CompletedShots {
		return false
	}
	if item.CompletedShots == item.ExpectedShots {
		return true
	}
	manifest := item.Manifest
	return manifest != nil && manifest.PhotoSession != nil &&
		manifest.PhotoSession.Status == session.PhotoSessionFinalized &&
		manifest.PhotoSession.SuccessfulStillPhotos == item.CompletedShots
}

// GetPhotoSessionEditingOptions returns only verified committed captures and
// frame definitions snapshotted into the current editing session.
func (a *App) GetPhotoSessionEditingOptions(sessionToken string) (PhotoSessionEditingOptions, error) {
	var view PhotoSessionEditingOptions
	a.cameraLifecycleMu.Lock()
	defer a.cameraLifecycleMu.Unlock()
	if err := a.requireCustomer(); err != nil {
		return view, err
	}
	sessionID, err := a.resolveCustomerSessionToken(sessionToken)
	if err != nil {
		return view, err
	}

	a.mu.Lock()
	if sessionID == "" || sessionID != a.player.ID {
		a.mu.Unlock()
		return view, errors.New("session ID does not match the current photo session")
	}
	if a.playerRunning || a.outputRetrying || a.settingsSaving || a.retentionBusy {
		a.mu.Unlock()
		return view, errors.New("another station operation is active")
	}
	if a.player.State != string(session.Editing) {
		state := a.player.State
		a.mu.Unlock()
		return view, fmt.Errorf("editing options are only available in the editing state (current state: %s)", state)
	}
	sessionsRoot := a.workDir
	a.mu.Unlock()

	if strings.TrimSpace(sessionsRoot) == "" {
		return view, errors.New("session storage is not initialized")
	}
	scan, err := session.InspectRecoveryRoot(sessionsRoot)
	if err != nil {
		return view, fmt.Errorf("inspect current editing session: %w", err)
	}
	var selected *session.RecoveryItem
	for index := range scan.Items {
		if scan.Items[index].SessionID == sessionID {
			selected = &scan.Items[index]
			break
		}
	}
	if selected == nil || selected.Status != session.RecoveryEditingPending ||
		selected.Manifest == nil || selected.Manifest.ProfileSnapshot == nil ||
		selected.Manifest.Phase != session.PhaseEditing ||
		!validEditingCaptureSet(*selected) {
		return view, errors.New("the current session does not contain a complete, recoverable editing set")
	}
	manifest := *selected.Manifest
	profile := manifest.ProfileSnapshot
	if !profile.Modules.OutputEditing.Enabled || profile.Modules.OutputEditing.Locked {
		return view, errors.New("customer editing is not enabled for this session")
	}

	ctx, cancel := context.WithTimeout(a.playerBaseContext(), 15*time.Second)
	defer cancel()
	view.Captures = make([]PhotoEditCaptureOption, 0, len(selected.CapturePaths))
	for index := range selected.CapturePaths {
		if err := ctx.Err(); err != nil {
			return PhotoSessionEditingOptions{}, err
		}
		view.Captures = append(view.Captures, PhotoEditCaptureOption{
			ID: fmt.Sprintf("capture-%02d.jpg", index+1), Index: index + 1,
		})
	}

	if profile.Frames.UsingLegacyFrame {
		framePath, _, readErr := session.ReadFrameSnapshot(filepath.Join(sessionsRoot, sessionID), manifest)
		if readErr != nil {
			return PhotoSessionEditingOptions{}, fmt.Errorf("verify immutable default frame: %w", readErr)
		}
		config, loadErr := render.LoadConfig(ctx, framePath)
		if loadErr != nil {
			return PhotoSessionEditingOptions{}, fmt.Errorf("read immutable default frame metadata: %w", loadErr)
		}
		view.Frames = append(view.Frames, PhotoEditFrameOption{
			ID: "legacy-default", Name: frameDisplayName(config.Name, "Default frame"),
			SlotCount: len(config.Slots), UsingLegacyFrame: true,
			AssetFile: session.FrameSnapshotFileName, DefinitionSHA256: manifest.FrameConfigSHA256,
			CanvasWidth: config.Canvas.Width, CanvasHeight: config.Canvas.Height,
		})
		view.DefaultFrameID = "legacy-default"
	} else {
		for _, frame := range profile.Frames.AllowedPackages {
			framePath, resolveErr := session.ReadFramePackageSnapshot(filepath.Join(sessionsRoot, sessionID), profile, frame.PackageID)
			if resolveErr != nil {
				return PhotoSessionEditingOptions{}, fmt.Errorf("verify session frame %q: %w", frame.PackageID, resolveErr)
			}
			config, loadErr := render.LoadConfig(ctx, framePath)
			if loadErr != nil {
				return PhotoSessionEditingOptions{}, fmt.Errorf("read session frame %q metadata: %w", frame.PackageID, loadErr)
			}
			if len(config.Slots) != frame.SlotCount {
				return PhotoSessionEditingOptions{}, fmt.Errorf("session frame %q slot metadata does not match its definition", frame.PackageID)
			}
			view.Frames = append(view.Frames, PhotoEditFrameOption{
				ID: frame.PackageID, Name: frameDisplayName(config.Name, frame.PackageID),
				Version: frame.Version, SlotCount: frame.SlotCount, AssetFile: frame.AssetFile,
				DefinitionSHA256: frame.DefinitionSHA256,
				CanvasWidth:      config.Canvas.Width, CanvasHeight: config.Canvas.Height,
			})
			if frame.PackageID == profile.Frames.DefaultPackageID {
				view.DefaultFrameID = frame.PackageID
			}
		}
	}
	if len(view.Captures) == 0 || len(view.Frames) == 0 {
		return PhotoSessionEditingOptions{}, errors.New("the session has no usable captures or allowed frame")
	}
	if len(view.Captures) < selected.ExpectedShots {
		// A timed session may finish with fewer captures than its quota. Pick
		// the largest snapshotted frame that fits the available capture set;
		// the customer's final selection must still fill that frame exactly.
		bestSlots := 0
		for _, frame := range view.Frames {
			if frame.SlotCount <= len(view.Captures) && frame.SlotCount > bestSlots {
				bestSlots = frame.SlotCount
				view.DefaultFrameID = frame.ID
			}
		}
	}
	if view.DefaultFrameID == "" {
		return PhotoSessionEditingOptions{}, errors.New("the session has no frame compatible with its committed captures")
	}
	for _, presetID := range profile.Editing.AllowedFilterPresets {
		if !containsEditingFilter(profile.Editing.SupportedFilters, presetID) {
			return PhotoSessionEditingOptions{}, fmt.Errorf("operator-enabled filter %q is not supported by this runtime", presetID)
		}
		view.Filters = append(view.Filters, PhotoEditFilterOption{ID: presetID, Name: filterDisplayName(presetID)})
	}
	view.FiltersAvailable = len(view.Filters) > 0
	view.DefaultFilterID = profile.Editing.DefaultFilterPreset
	if view.DefaultFilterID != "" && !containsEditingFilter(profile.Editing.AllowedFilterPresets, view.DefaultFilterID) {
		return PhotoSessionEditingOptions{}, errors.New("default filter is not in the session allowlist")
	}
	if manifest.EditRecipe != nil {
		recipe := manifest.EditRecipe
		view.Frozen = true
		view.FrozenRecipe = &PhotoEditRecipeRequest{
			SchemaVersion:         recipe.SchemaVersion,
			SelectedCaptureIDs:    append([]string(nil), recipe.SelectedCaptureIDs...),
			UsingLegacyFrame:      recipe.UsingLegacyFrame,
			FramePackageID:        recipe.FramePackageID,
			FramePackageVersion:   recipe.FramePackageVersion,
			FrameAssetFile:        recipe.FrameAssetFile,
			FrameDefinitionSHA256: recipe.FrameDefinitionSHA256,
			FrameSlotCount:        recipe.FrameSlotCount,
			FilterPresetIDs:       append([]string(nil), recipe.FilterPresetIDs...),
		}
	}
	return view, nil
}

func containsEditingFilter(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func filterDisplayName(id string) string {
	switch id {
	case "grayscale", "mono":
		return "Black & white"
	case "sepia":
		return "Sepia"
	case "brightness":
		return "Bright"
	case "contrast":
		return "High contrast"
	case "saturation":
		return "Vivid"
	case "warm":
		return "Warm"
	case "cool":
		return "Cool"
	case "vintage":
		return "Vintage"
	case "matte":
		return "Matte"
	default:
		return id
	}
}

func frameDisplayName(name, fallback string) string {
	if strings.TrimSpace(name) != "" {
		return strings.TrimSpace(name)
	}
	return fallback
}
