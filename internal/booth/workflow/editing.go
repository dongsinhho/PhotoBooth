package workflow

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func prepareSessionEdit(ctx context.Context, sessionDir string, manifest *session.Manifest, requested *session.EditRecipe, captures []string, renderer Renderer) (string, []string, error) {
	if manifest == nil || manifest.ProfileSnapshot == nil || manifest.Version != session.ModularManifestVersion {
		return "", nil, errors.New("modular session profile is required to prepare an edit recipe")
	}
	if renderer == nil {
		return "", nil, errors.New("renderer is required to validate the selected frame")
	}
	if requested != nil && manifest.ProfileSnapshot.Modules.OutputEditing.Locked {
		return "", nil, errors.New("output editing is locked by the station profile; customer edit selections are not accepted")
	}

	if manifest.EditRecipe == nil {
		var recipe session.EditRecipe
		if requested != nil {
			recipe = *requested
		} else {
			var err error
			recipe, err = defaultEditRecipe(*manifest, captures)
			if err != nil {
				return "", nil, err
			}
		}
		if err := session.FreezeEditRecipe(manifest, recipe, time.Now().UTC()); err != nil {
			return "", nil, fmt.Errorf("freeze session edit recipe: %w", err)
		}
	} else if requested != nil && !session.SameEditRecipeSelection(*manifest.EditRecipe, *requested) {
		return "", nil, errors.New("requested edit selection differs from the recipe already frozen for this session")
	}

	framePath, err := session.ResolveEditRecipeFrame(sessionDir, *manifest)
	if err != nil {
		return "", nil, fmt.Errorf("resolve selected immutable frame: %w", err)
	}
	slotCount, err := renderer.SlotCount(ctx, framePath)
	if err != nil {
		return "", nil, fmt.Errorf("validate selected immutable frame: %w", err)
	}
	if slotCount != manifest.EditRecipe.FrameSlotCount {
		return "", nil, fmt.Errorf("selected frame defines %d slots but frozen edit recipe declares %d", slotCount, manifest.EditRecipe.FrameSlotCount)
	}

	captureByID := make(map[string]string, len(captures))
	for _, capturePath := range captures {
		if filepath.Dir(filepath.Clean(capturePath)) != filepath.Join(sessionDir, "captures") {
			return "", nil, errors.New("capture path is outside the active session capture directory")
		}
		captureByID[filepath.Base(capturePath)] = capturePath
	}
	selected := make([]string, 0, len(manifest.EditRecipe.SelectedCaptureIDs))
	for _, id := range manifest.EditRecipe.SelectedCaptureIDs {
		path, ok := captureByID[id]
		if !ok {
			return "", nil, fmt.Errorf("frozen edit recipe references capture %q that is not available in this session", id)
		}
		selected = append(selected, path)
	}
	return framePath, selected, nil
}

func defaultEditRecipe(manifest session.Manifest, captures []string) (session.EditRecipe, error) {
	if manifest.ProfileSnapshot == nil {
		return session.EditRecipe{}, errors.New("modular profile snapshot is required")
	}
	recipe := session.EditRecipe{
		SchemaVersion:      session.EditRecipeSchemaVersion,
		SelectedCaptureIDs: make([]string, 0, len(captures)),
	}
	for _, path := range captures {
		if filepath.Base(filepath.Clean(path)) == "." || filepath.Dir(filepath.Clean(path)) == "." {
			return session.EditRecipe{}, errors.New("capture path is invalid")
		}
		recipe.SelectedCaptureIDs = append(recipe.SelectedCaptureIDs, filepath.Base(path))
	}
	if manifest.ProfileSnapshot.Frames.UsingLegacyFrame {
		slots := manifest.ProfileSnapshot.Frames.LegacySlotCount
		if slots == 0 {
			slots = manifest.ExpectedShots
		} // Compatibility with older schema-v1 snapshots.
		if slots < 1 || slots > len(captures) {
			return session.EditRecipe{}, fmt.Errorf("legacy frame requires %d photos but only %d captures are available", slots, len(captures))
		}
		recipe.SelectedCaptureIDs = recipe.SelectedCaptureIDs[:slots]
		recipe.UsingLegacyFrame = true
		recipe.FrameAssetFile = session.FrameSnapshotFileName
		recipe.FrameDefinitionSHA256 = manifest.FrameConfigSHA256
		recipe.FrameSlotCount = slots
		return recipe, nil
	}
	frames := manifest.ProfileSnapshot.Frames.AllowedPackages
	// Prefer the configured default whenever it fits the committed capture
	// set. If it needs too many photos, choose the largest compatible package.
	var selected *session.FramePackageSnapshot
	for pass := 0; pass < 2 && selected == nil; pass++ {
		for index := range frames {
			frame := &frames[index]
			if frame.SlotCount > len(captures) {
				continue
			}
			if pass == 0 && frame.PackageID != manifest.ProfileSnapshot.Frames.DefaultPackageID {
				continue
			}
			if pass == 1 && frame.PackageID == manifest.ProfileSnapshot.Frames.DefaultPackageID {
				continue
			}
			if selected == nil || frame.SlotCount > selected.SlotCount {
				selected = frame
			}
		}
	}
	if selected != nil {
		frame := selected
		recipe.SelectedCaptureIDs = recipe.SelectedCaptureIDs[:frame.SlotCount]
		recipe.FramePackageID = frame.PackageID
		recipe.FramePackageVersion = frame.Version
		recipe.FrameAssetFile = frame.AssetFile
		recipe.FrameDefinitionSHA256 = frame.DefinitionSHA256
		recipe.FrameSlotCount = frame.SlotCount
		return recipe, nil
	}
	return session.EditRecipe{}, fmt.Errorf("no immutable allowlisted frame package fits the %d committed captures", len(captures))
}
