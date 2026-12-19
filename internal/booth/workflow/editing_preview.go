package workflow

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"time"

	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

const maxEditPreviewBytes = 32 << 20

// EditPreview is an ephemeral render. JPEG is returned to the caller and is
// never written into the session workspace or dispatched to output targets.
type EditPreview struct {
	JPEG         []byte
	RecipeSHA256 string
	Width        int
	Height       int
}

// PreviewSessionEdit renders a candidate recipe against immutable session
// captures and frame assets. It does not mutate the manifest, freeze the
// recipe, replace rendered.jpg, or invoke the output dispatcher.
func PreviewSessionEdit(ctx context.Context, sessionsRoot, sessionID string, requested session.EditRecipe, renderer Renderer) (EditPreview, error) {
	var result EditPreview
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if renderer == nil {
		return result, errors.New("renderer is required for edit preview")
	}
	if !validSessionID(sessionID) {
		return result, errors.New("session ID is invalid")
	}
	if err := stationconfig.ValidateLocalStoragePath(sessionsRoot); err != nil {
		return result, fmt.Errorf("validate sessions root: %w", err)
	}
	sessionDir := filepath.Join(sessionsRoot, sessionID)
	if err := stationconfig.ValidateStorageChild(sessionsRoot, sessionDir); err != nil {
		return result, fmt.Errorf("validate preview session directory: %w", err)
	}
	dirInfo, err := os.Lstat(sessionDir)
	if err != nil {
		return result, fmt.Errorf("inspect preview session directory: %w", err)
	}
	if !dirInfo.IsDir() || dirInfo.Mode()&os.ModeSymlink != 0 {
		return result, errors.New("preview session must be a real directory")
	}
	manifest, err := session.ReadManifest(sessionDir)
	if err != nil {
		return result, fmt.Errorf("read preview session manifest: %w", err)
	}
	if manifest.Version != session.ModularManifestVersion || manifest.ProfileSnapshot == nil {
		return result, errors.New("edit preview requires a modular version-4 session")
	}
	if manifest.Phase != session.PhaseEditing && manifest.Phase != session.PhaseRendered && manifest.Phase != session.PhaseOutputFinalized {
		return result, fmt.Errorf("edit preview requires a completed capture session; current phase is %q", manifest.Phase)
	}
	if manifest.Phase == session.PhaseEditing && manifest.EditRecipe != nil &&
		!session.SameEditRecipeSelection(*manifest.EditRecipe, requested) {
		return result, errors.New("an edit recipe has already been confirmed; only the same selection can be previewed")
	}
	editingPolicy := manifest.ProfileSnapshot.Modules.OutputEditing
	if !editingPolicy.Enabled {
		return result, errors.New("output editing is disabled by the station profile")
	}
	if editingPolicy.Locked {
		return result, errors.New("output editing is locked by the station profile")
	}
	if err := session.ValidateFramePackageSnapshots(sessionDir, manifest.ProfileSnapshot); err != nil {
		return result, fmt.Errorf("validate immutable frame assets: %w", err)
	}

	// The candidate is validated against a private manifest copy. Confirmation
	// metadata is ephemeral and no manifest write occurs during preview.
	now := time.Now().UTC()
	requested.ConfirmedAt = now
	sealed, err := session.SealEditRecipe(requested)
	if err != nil {
		return result, fmt.Errorf("seal preview recipe: %w", err)
	}
	candidateManifest := manifest
	candidateManifest.EditRecipe = &sealed
	if now.After(candidateManifest.UpdatedAt) {
		candidateManifest.UpdatedAt = now
	}
	if err := session.ValidateManifest(candidateManifest); err != nil {
		return result, fmt.Errorf("validate preview recipe: %w", err)
	}
	framePath, err := session.ResolveEditRecipeFrame(sessionDir, candidateManifest)
	if err != nil {
		return result, fmt.Errorf("resolve preview frame: %w", err)
	}
	slotCount, err := renderer.SlotCount(ctx, framePath)
	if err != nil {
		return result, fmt.Errorf("validate preview frame: %w", err)
	}
	if slotCount != sealed.FrameSlotCount {
		return result, fmt.Errorf("preview frame defines %d slots but recipe declares %d", slotCount, sealed.FrameSlotCount)
	}

	captureDir := filepath.Join(sessionDir, "captures")
	if err := stationconfig.ValidateStorageChild(sessionDir, captureDir); err != nil {
		return result, fmt.Errorf("validate preview capture directory: %w", err)
	}
	captureInfo, err := os.Lstat(captureDir)
	if err != nil {
		return result, fmt.Errorf("inspect preview capture directory: %w", err)
	}
	if !captureInfo.IsDir() || captureInfo.Mode()&os.ModeSymlink != 0 {
		return result, errors.New("preview capture directory must be a real directory")
	}
	captures := make([]string, 0, len(sealed.SelectedCaptureIDs))
	for _, id := range sealed.SelectedCaptureIDs {
		path := filepath.Join(captureDir, id)
		if err := stationconfig.ValidateStorageChild(captureDir, path); err != nil {
			return result, fmt.Errorf("validate selected preview capture %q: %w", id, err)
		}
		info, err := os.Lstat(path)
		if err != nil {
			return result, fmt.Errorf("inspect selected preview capture %q: %w", id, err)
		}
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return result, fmt.Errorf("selected preview capture %q must be a regular file", id)
		}
		if err := session.ValidateJPEGFile(path); err != nil {
			return result, fmt.Errorf("validate selected preview capture %q: %w", id, err)
		}
		captures = append(captures, path)
	}
	if len(captures) != sealed.FrameSlotCount {
		return result, errors.New("preview capture mapping does not match the selected frame slot count")
	}

	previewDir, err := os.MkdirTemp("", "photobooth-edit-preview-*")
	if err != nil {
		return result, fmt.Errorf("create ephemeral preview workspace: %w", err)
	}
	defer os.RemoveAll(previewDir)
	if err := os.Chmod(previewDir, 0o700); err != nil {
		return result, fmt.Errorf("secure ephemeral preview workspace: %w", err)
	}
	previewPath := filepath.Join(previewDir, "preview.jpg")
	if err := renderSessionEdit(ctx, sessionDir, candidateManifest, framePath, captures, renderer, previewPath); err != nil {
		return result, fmt.Errorf("render edit preview: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	info, err := os.Lstat(previewPath)
	if err != nil {
		return result, fmt.Errorf("inspect rendered edit preview: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() <= 0 || info.Size() > maxEditPreviewBytes {
		return result, errors.New("rendered edit preview is not a regular image within the 32 MiB limit")
	}
	data, err := os.ReadFile(previewPath)
	if err != nil {
		return result, fmt.Errorf("read rendered edit preview: %w", err)
	}
	config, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return result, fmt.Errorf("validate rendered edit preview JPEG: %w", err)
	}
	result = EditPreview{JPEG: data, RecipeSHA256: sealed.RecipeSHA256, Width: config.Width, Height: config.Height}
	return result, nil
}
