package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/output"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

// FinalizeSessionEdit freezes the customer's confirmed recipe, renders it once,
// persists the rendered boundary, and only then dispatches configured outputs.
// It accepts only PhaseEditing so a retry can never render or publish a second
// time after the session has crossed into PhaseRendered.
func FinalizeSessionEdit(ctx context.Context, sessionsRoot, sessionID string, requested session.EditRecipe, renderer Renderer, dispatcher output.Dispatcher) (Result, error) {
	result := Result{SessionID: sessionID, State: session.Editing, StartedAt: time.Now()}
	fail := func(err error) (Result, error) {
		result.State = session.Failed
		result.FinishedAt = time.Now()
		result.TotalDuration = result.FinishedAt.Sub(result.StartedAt)
		return result, err
	}
	if err := ctx.Err(); err != nil {
		return fail(err)
	}
	if renderer == nil || dispatcher == nil {
		return fail(errors.New("renderer and output dispatcher are required"))
	}
	if !validSessionID(sessionID) {
		return fail(errors.New("session ID is invalid"))
	}
	if err := stationconfig.ValidateLocalStoragePath(sessionsRoot); err != nil {
		return fail(fmt.Errorf("validate sessions root: %w", err))
	}
	sessionDir := filepath.Join(sessionsRoot, sessionID)
	if err := stationconfig.ValidateStorageChild(sessionsRoot, sessionDir); err != nil {
		return fail(fmt.Errorf("validate session directory: %w", err))
	}
	dirInfo, err := os.Lstat(sessionDir)
	if err != nil || !dirInfo.IsDir() || dirInfo.Mode()&os.ModeSymlink != 0 {
		if err == nil {
			err = errors.New("session path is not a real directory")
		}
		return fail(fmt.Errorf("inspect editing session directory: %w", err))
	}
	manifest, err := session.ReadManifest(sessionDir)
	if err != nil {
		return fail(fmt.Errorf("read editing session manifest: %w", err))
	}
	if manifest.SessionID != sessionID || manifest.Version != session.ModularManifestVersion ||
		manifest.Phase != session.PhaseEditing || manifest.ProfileSnapshot == nil {
		return fail(fmt.Errorf("session is not awaiting edit confirmation (phase %q)", manifest.Phase))
	}
	if !manifest.ProfileSnapshot.Modules.OutputEditing.Enabled {
		return fail(errors.New("output editing is disabled by the station profile"))
	}
	if manifest.ProfileSnapshot.Modules.OutputEditing.Locked {
		return fail(errors.New("output editing is locked by the station profile"))
	}
	if manifest.CompletedShots != manifest.ExpectedShots {
		return fail(errors.New("all expected captures must be complete before edit confirmation"))
	}
	if err := session.ValidateFramePackageSnapshots(sessionDir, manifest.ProfileSnapshot); err != nil {
		return fail(fmt.Errorf("validate immutable frame package snapshots: %w", err))
	}

	captureDir := filepath.Join(sessionDir, "captures")
	if err := stationconfig.ValidateStorageChild(sessionDir, captureDir); err != nil {
		return fail(fmt.Errorf("validate captures directory: %w", err))
	}
	captures := make([]string, 0, manifest.ExpectedShots)
	for index := 1; index <= manifest.ExpectedShots; index++ {
		name := fmt.Sprintf("capture-%02d.jpg", index)
		path := filepath.Join(captureDir, name)
		if err := stationconfig.ValidateStorageChild(captureDir, path); err != nil {
			return fail(fmt.Errorf("validate capture %d path: %w", index, err))
		}
		info, statErr := os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			if statErr == nil {
				statErr = errors.New("capture is not a regular file")
			}
			return fail(fmt.Errorf("inspect capture %d: %w", index, statErr))
		}
		if err := session.ValidateJPEGFile(path); err != nil {
			return fail(fmt.Errorf("validate capture %d: %w", index, err))
		}
		captures = append(captures, path)
	}
	result.CapturePaths = append([]string(nil), captures...)

	framePath, renderInputs, err := prepareSessionEdit(ctx, sessionDir, &manifest, &requested, captures, renderer)
	if err != nil {
		return fail(fmt.Errorf("validate and freeze confirmed edit recipe: %w", err))
	}
	// The recipe is immutable from this point onward. If the process stops before
	// rendering, the same confirmation can safely resume with the same selection.
	manifest.UpdatedAt = time.Now().UTC()
	if err := session.WriteManifest(sessionDir, manifest); err != nil {
		return fail(fmt.Errorf("persist confirmed edit recipe: %w", err))
	}

	tempDir, err := os.MkdirTemp(sessionDir, ".render-finalize-")
	if err != nil {
		return fail(fmt.Errorf("create isolated final-render workspace: %w", err))
	}
	defer os.RemoveAll(tempDir)
	tempPath := filepath.Join(tempDir, "rendered.jpg")
	renderStarted := time.Now()
	if err := renderSessionEdit(ctx, sessionDir, manifest, framePath, renderInputs, renderer, tempPath); err != nil {
		return fail(fmt.Errorf("render confirmed customer edit: %w", err))
	}
	result.RenderDuration = time.Since(renderStarted)
	if err := ctx.Err(); err != nil {
		return fail(err)
	}
	if err := session.ValidateJPEGFile(tempPath); err != nil {
		return fail(fmt.Errorf("validate confirmed rendered JPEG: %w", err))
	}
	finalPath := filepath.Join(sessionDir, "rendered.jpg")
	if _, statErr := os.Lstat(finalPath); statErr == nil {
		return fail(errors.New("a rendered image already exists; refusing to overwrite or render this session again"))
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return fail(fmt.Errorf("inspect final rendered path: %w", statErr))
	}
	if err := os.Rename(tempPath, finalPath); err != nil {
		return fail(fmt.Errorf("publish rendered image into session: %w", err))
	}
	if err := os.Remove(tempDir); err != nil {
		return fail(fmt.Errorf("remove temporary render workspace after publishing image: %w", err))
	}
	result.RenderedPath = finalPath

	manifest.Phase = session.PhaseRendered
	manifest.CompletedShots = len(captures)
	manifest.RenderedAt = time.Now().UTC()
	manifest.UpdatedAt = manifest.RenderedAt
	if err := session.WriteManifest(sessionDir, manifest); err != nil {
		return fail(fmt.Errorf("persist rendered session boundary: %w", err))
	}

	result.State = session.Output
	outputStarted := time.Now()
	dispatched, dispatchErr := dispatcher.Dispatch(ctx, output.Job{SessionID: sessionID, SourcePath: finalPath})
	result.OutputDuration = time.Since(outputStarted)
	result.OutputResults = dispatched.Results
	for _, target := range dispatched.Results {
		if target.Name == output.TargetLocalStorage && target.Status == output.TargetSucceeded {
			result.OutputPath = target.OutputPath
		}
	}
	if result.OutputPath != "" {
		manifest.Phase = session.PhaseOutputFinalized
		manifest.OutputPath = result.OutputPath
		manifest.OutputFinalizedAt = time.Now().UTC()
		manifest.UpdatedAt = manifest.OutputFinalizedAt
		if err := session.WriteManifest(sessionDir, manifest); err != nil {
			return fail(fmt.Errorf("persist finalized output manifest: %w", err))
		}
	}
	if dispatchErr != nil {
		return fail(fmt.Errorf("dispatch configured output targets: %w", dispatchErr))
	}
	successful := dispatched.Succeeded + dispatched.Queued
	if successful == 0 {
		return fail(errors.New("no configured output target succeeded; the rendered image is preserved for output recovery"))
	}
	result.State = session.Completed
	if dispatched.Failed+dispatched.Cancelled+dispatched.TimedOut > 0 || result.OutputPath == "" {
		result.State = session.PartialSuccess
	}
	result.FinishedAt = time.Now()
	result.TotalDuration = result.FinishedAt.Sub(result.StartedAt)
	return result, nil
}
