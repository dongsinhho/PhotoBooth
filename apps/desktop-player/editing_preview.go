package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/render"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
	"github.com/dongsinhho/PhotoBooth/internal/booth/workflow"
)

// PhotoEditRecipeRequest is the JSON-safe customer input for a preview. It
// deliberately excludes time.Time and digest fields supplied by the backend.
type PhotoEditRecipeRequest struct {
	SchemaVersion         int      `json:"schema_version"`
	SelectedCaptureIDs    []string `json:"selected_capture_ids"`
	UsingLegacyFrame      bool     `json:"using_legacy_frame"`
	FramePackageID        string   `json:"frame_package_id,omitempty"`
	FramePackageVersion   string   `json:"frame_package_version,omitempty"`
	FrameAssetFile        string   `json:"frame_asset_file"`
	FrameDefinitionSHA256 string   `json:"frame_definition_sha256"`
	FrameSlotCount        int      `json:"frame_slot_count"`
	FilterPresetIDs       []string `json:"filter_preset_ids,omitempty"`
}

func (request PhotoEditRecipeRequest) domainRecipe() session.EditRecipe {
	return session.EditRecipe{
		SchemaVersion:         request.SchemaVersion,
		SelectedCaptureIDs:    append([]string(nil), request.SelectedCaptureIDs...),
		UsingLegacyFrame:      request.UsingLegacyFrame,
		FramePackageID:        request.FramePackageID,
		FramePackageVersion:   request.FramePackageVersion,
		FrameAssetFile:        request.FrameAssetFile,
		FrameDefinitionSHA256: request.FrameDefinitionSHA256,
		FrameSlotCount:        request.FrameSlotCount,
		FilterPresetIDs:       append([]string(nil), request.FilterPresetIDs...),
	}
}

// PhotoEditPreview is a customer-safe preview response. It contains no local
// paths, internal session ID, output-target metadata or raw filesystem errors.
type PhotoEditPreview struct {
	DataURL      string `json:"data_url"`
	RecipeSHA256 string `json:"recipe_sha256"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
}

// PreviewPhotoSessionEdit renders a candidate recipe without changing the
// durable session, final render or output targets.
func (a *App) PreviewPhotoSessionEdit(sessionToken string, recipe PhotoEditRecipeRequest) (PhotoEditPreview, error) {
	var view PhotoEditPreview
	a.cameraLifecycleMu.Lock()
	defer a.cameraLifecycleMu.Unlock()
	if err := a.requireCustomer(); err != nil {
		return view, err
	}
	sessionID, err := a.resolveCustomerSessionToken(sessionToken)
	if err != nil {
		return view, err
	}
	if err := a.preparePlayerPaths(); err != nil {
		return view, err
	}

	a.mu.Lock()
	if sessionID == "" || sessionID != a.player.ID {
		a.mu.Unlock()
		return view, errors.New("session ID does not match the current photo session")
	}
	if a.playerRunning || a.outputRetrying || a.settingsSaving || a.retentionBusy {
		a.mu.Unlock()
		return view, errors.New("wait for the current photo session and station operations to finish before previewing edits")
	}
	if a.player.State != string(session.Editing) && a.player.State != string(session.Completed) && a.player.State != "partial_success" {
		state := a.player.State
		a.mu.Unlock()
		return view, fmt.Errorf("edit preview is only available after capture and finalization (current state: %s)", state)
	}
	sessionsRoot := a.workDir
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(a.playerBaseContext(), 30*time.Second)
	defer cancel()
	preview, err := workflow.PreviewSessionEdit(ctx, sessionsRoot, sessionID, recipe.domainRecipe(), render.New())
	if err != nil {
		return view, err
	}
	view = PhotoEditPreview{
		DataURL:      "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(preview.JPEG),
		RecipeSHA256: preview.RecipeSHA256,
		Width:        preview.Width,
		Height:       preview.Height,
	}
	return view, nil
}

// ConfirmPhotoSessionEdit freezes the customer's selection and starts the
// single final-render/output pass. The durable manifest phase prevents this
// action from rendering or dispatching twice.
func (a *App) ConfirmPhotoSessionEdit(sessionToken string, recipe PhotoEditRecipeRequest) (PlayerSession, error) {
	a.cameraLifecycleMu.Lock()
	defer a.cameraLifecycleMu.Unlock()
	if err := a.requireCustomer(); err != nil {
		return PlayerSession{}, err
	}
	sessionID, err := a.resolveCustomerSessionToken(sessionToken)
	if err != nil {
		return PlayerSession{}, err
	}
	if err := a.preparePlayerPaths(); err != nil {
		return PlayerSession{}, err
	}

	a.mu.Lock()
	if sessionID == "" || sessionID != a.player.ID {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("session ID does not match the current photo session")
	}
	if a.playerRunning || a.outputRetrying || a.settingsSaving || a.retentionBusy {
		a.mu.Unlock()
		return PlayerSession{}, errors.New("another station operation is active")
	}
	if a.player.State != string(session.Editing) {
		state := a.player.State
		a.mu.Unlock()
		return PlayerSession{}, fmt.Errorf("edit confirmation requires the editing state (current state: %s)", state)
	}
	runConfig := a.playerRuntimeConfigLocked()
	runConfig = restoreRuntimeConfigFromProfile(runConfig, runConfig.profileSnapshot)
	demo := a.player.DemoMode
	a.player.State = string(session.Rendering)
	a.player.Message = "Your edit is confirmed. Rendering the final photo?"
	a.player.ErrorMessage = ""
	ctx, cancel := context.WithTimeout(a.playerBaseContext(), 2*time.Minute)
	a.playerCancel, a.playerRunning = cancel, true
	snapshot := clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)

	dispatcher, dispatchErr := newPlayerOutputDispatcher(runConfig.stationConfig, runConfig.workDir, runConfig.outputDir, demo)
	var result workflow.Result
	var finalizeErr error
	if dispatchErr != nil {
		finalizeErr = fmt.Errorf("configure output targets: %w", dispatchErr)
		result.State = session.Failed
	} else {
		result, finalizeErr = workflow.FinalizeSessionEdit(ctx, runConfig.workDir, sessionID, recipe.domainRecipe(), render.New(), dispatcher)
	}
	cancel()

	finalPreview := ""
	if result.RenderedPath != "" {
		finalPreview, _ = fileImageDataURL(result.RenderedPath)
	}
	a.mu.Lock()
	a.playerRunning, a.playerCancel = false, nil
	if a.player.ID != sessionID {
		a.mu.Unlock()
		if finalizeErr != nil {
			return PlayerSession{}, finalizeErr
		}
		return PlayerSession{}, errors.New("the active photo session changed during edit confirmation")
	}
	a.player.RenderedPath = result.RenderedPath
	a.player.OutputPath = result.OutputPath
	a.player.PreviewDataURL = finalPreview
	a.player.OutputTargets = playerOutputTargetViews(result.OutputResults)
	if finalizeErr != nil {
		state := result.State
		if state == "" {
			state = session.Failed
		}
		if result.RenderedPath == "" {
			if manifest, readErr := session.ReadManifest(filepath.Join(runConfig.workDir, sessionID)); readErr == nil &&
				manifest.Phase == session.PhaseEditing {
				state = session.Editing
				if manifest.EditRecipe != nil {
					a.player.Message = "Your confirmed selection is preserved. Final rendering did not complete; retry the same selection."
				} else {
					a.player.Message = "The edit could not be confirmed. Review the selection and try again."
				}
			}
		}
		a.player.State = string(state)
		a.player.ErrorMessage = finalizeErr.Error()
		if state != session.Editing {
			a.player.Message = playerFailureMessage(finalizeErr, demo, result)
		}
	} else {
		a.player.State = string(result.State)
		a.player.ErrorMessage = ""
		a.player.Message = playerCompletionMessage(result)
	}
	snapshot = clonePlayerSession(a.player)
	a.mu.Unlock()
	a.emitPlayerSession(snapshot)
	if finalizeErr != nil {
		return snapshot, finalizeErr
	}
	return snapshot, nil
}
