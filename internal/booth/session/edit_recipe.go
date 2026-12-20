package session

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const EditRecipeSchemaVersion = 1

// CapturesCompleteForEditing accepts an explicitly finalized timed session
// with fewer captures than its quota, while preserving fixed-count rules.
func CapturesCompleteForEditing(m Manifest) bool {
	if m.CompletedShots == m.ExpectedShots && m.ExpectedShots > 0 {
		return true
	}
	return m.Version == ModularManifestVersion && m.ProfileSnapshot != nil &&
		m.ProfileSnapshot.Modules.OutputEditing.Enabled && m.PhotoSession != nil &&
		m.PhotoSession.Status == PhotoSessionFinalized && m.CompletedShots > 0 &&
		m.CompletedShots < m.ExpectedShots && m.PhotoSession.SuccessfulStillPhotos == m.CompletedShots
}

// EditRecipe freezes the ordered capture-to-slot mapping and the exact
// session-owned frame definition selected for rendering. Capture IDs are
// ordered by frame slot index; original captures are never modified.
type EditRecipe struct {
	SchemaVersion         int       `json:"schema_version"`
	SelectedCaptureIDs    []string  `json:"selected_capture_ids"`
	UsingLegacyFrame      bool      `json:"using_legacy_frame"`
	FramePackageID        string    `json:"frame_package_id,omitempty"`
	FramePackageVersion   string    `json:"frame_package_version,omitempty"`
	FrameAssetFile        string    `json:"frame_asset_file"`
	FrameDefinitionSHA256 string    `json:"frame_definition_sha256"`
	FrameSlotCount        int       `json:"frame_slot_count"`
	FilterPresetIDs       []string  `json:"filter_preset_ids,omitempty"`
	ConfirmedAt           time.Time `json:"confirmed_at"`
	RecipeSHA256          string    `json:"recipe_sha256"`
}

// SealEditRecipe computes the stable digest stored alongside a recipe.
// Confirmation time and all selection/layout references are covered.
func SealEditRecipe(recipe EditRecipe) (EditRecipe, error) {
	recipe.RecipeSHA256 = ""
	data, err := json.Marshal(recipe)
	if err != nil {
		return EditRecipe{}, fmt.Errorf("encode edit recipe: %w", err)
	}
	sum := sha256.Sum256(data)
	recipe.RecipeSHA256 = hex.EncodeToString(sum[:])
	return recipe, nil
}

// SameEditRecipeSelection compares the immutable selection itself while
// ignoring the confirmation timestamp and digest supplied by the caller.
func SameEditRecipeSelection(saved, requested EditRecipe) bool {
	saved.ConfirmedAt, requested.ConfirmedAt = time.Time{}, time.Time{}
	saved.RecipeSHA256, requested.RecipeSHA256 = "", ""
	left, leftErr := json.Marshal(saved)
	right, rightErr := json.Marshal(requested)
	return leftErr == nil && rightErr == nil && string(left) == string(right)
}

// SameFrozenEditRecipe compares every persisted field, including confirmation
// time and digest. It is used to prevent a later manifest write from replacing
// or removing an already-confirmed recipe.
func SameFrozenEditRecipe(saved, candidate EditRecipe) bool {
	left, leftErr := json.Marshal(saved)
	right, rightErr := json.Marshal(candidate)
	return leftErr == nil && rightErr == nil && string(left) == string(right)
}

// FreezeEditRecipe appends the one confirmed edit recipe to a completed
// modular capture session. A different recipe can never replace it.
func FreezeEditRecipe(manifest *Manifest, recipe EditRecipe, confirmedAt time.Time) error {
	if manifest == nil {
		return errors.New("session manifest is required")
	}
	if manifest.Version != ModularManifestVersion || manifest.ProfileSnapshot == nil {
		return errors.New("edit recipes require a modular version-4 session manifest")
	}
	if (manifest.Phase != PhaseCapturing && manifest.Phase != PhaseEditing) ||
		!CapturesCompleteForEditing(*manifest) {
		return errors.New("edit recipe can only be frozen after all session captures are committed and before rendering")
	}
	if confirmedAt.IsZero() {
		return errors.New("edit recipe confirmation timestamp is required")
	}
	recipe.ConfirmedAt = confirmedAt.UTC()
	sealed, err := SealEditRecipe(recipe)
	if err != nil {
		return err
	}
	if manifest.EditRecipe != nil {
		if SameEditRecipeSelection(*manifest.EditRecipe, sealed) {
			return nil
		}
		return errors.New("session edit recipe is already frozen and cannot be changed")
	}
	previousUpdatedAt := manifest.UpdatedAt
	manifest.EditRecipe = &sealed
	manifest.UpdatedAt = sealed.ConfirmedAt
	if err := ValidateManifest(*manifest); err != nil {
		manifest.EditRecipe = nil
		manifest.UpdatedAt = previousUpdatedAt
		return fmt.Errorf("validate frozen edit recipe: %w", err)
	}
	return nil
}

func validateEditRecipe(manifest Manifest, recipe *EditRecipe) error {
	if recipe == nil {
		return nil
	}
	if manifest.Version != ModularManifestVersion || manifest.ProfileSnapshot == nil {
		return errors.New("edit recipe requires a version-4 modular profile snapshot")
	}
	if recipe.SchemaVersion != EditRecipeSchemaVersion {
		return fmt.Errorf("unsupported edit recipe schema version %d", recipe.SchemaVersion)
	}
	if manifest.Phase == PhasePreflight || !CapturesCompleteForEditing(manifest) {
		return errors.New("edit recipe requires all expected captures to be committed")
	}
	if recipe.ConfirmedAt.IsZero() || recipe.ConfirmedAt.Before(manifest.CreatedAt) ||
		recipe.ConfirmedAt.After(manifest.UpdatedAt) {
		return errors.New("edit recipe confirmation timestamp is invalid")
	}
	if len(recipe.SelectedCaptureIDs) < 1 || len(recipe.SelectedCaptureIDs) > 12 ||
		recipe.FrameSlotCount != len(recipe.SelectedCaptureIDs) {
		return errors.New("edit recipe must map exactly one selected capture to each frame slot")
	}
	seenCaptures := make(map[string]struct{}, len(recipe.SelectedCaptureIDs))
	reuseAllowed := manifest.CompletedShots > 0 && manifest.CompletedShots < recipe.FrameSlotCount
	framesForReuse := manifest.ProfileSnapshot.Frames
	if framesForReuse.UsingLegacyFrame {
		slots := framesForReuse.LegacySlotCount
		if slots == 0 {
			slots = manifest.ExpectedShots
		}
		reuseAllowed = reuseAllowed && slots > manifest.CompletedShots
	} else {
		for _, frame := range framesForReuse.AllowedPackages {
			if frame.SlotCount <= manifest.CompletedShots {
				reuseAllowed = false
			}
		}
	}
	if len(recipe.SelectedCaptureIDs) > manifest.ExpectedShots && !reuseAllowed {
		return errors.New("frame slots exceed the capture quota and photo repetition is not permitted")
	}
	for index, id := range recipe.SelectedCaptureIDs {
		if !strings.HasPrefix(id, "capture-") || !strings.HasSuffix(id, ".jpg") {
			return fmt.Errorf("edit recipe selected_capture_ids[%d] is invalid", index)
		}
		numberText := strings.TrimSuffix(strings.TrimPrefix(id, "capture-"), ".jpg")
		number, err := strconv.Atoi(numberText)
		if err != nil || number < 1 || number > manifest.CompletedShots ||
			id != fmt.Sprintf("capture-%02d.jpg", number) {
			return fmt.Errorf("edit recipe selected_capture_ids[%d] does not identify a committed capture", index)
		}
		if _, exists := seenCaptures[id]; exists && !reuseAllowed {
			return fmt.Errorf("edit recipe contains duplicate capture ID %q", id)
		}
		seenCaptures[id] = struct{}{}
	}

	frames := manifest.ProfileSnapshot.Frames
	if recipe.UsingLegacyFrame {
		if !frames.UsingLegacyFrame || recipe.FramePackageID != "" ||
			recipe.FramePackageVersion != "" || recipe.FrameAssetFile != FrameSnapshotFileName ||
			recipe.FrameDefinitionSHA256 != manifest.FrameConfigSHA256 ||
			recipe.FrameSlotCount < 1 || recipe.FrameSlotCount > manifest.ExpectedShots {
			return errors.New("edit recipe legacy frame reference does not match the immutable default frame")
		}
	} else {
		if frames.UsingLegacyFrame || strings.TrimSpace(recipe.FramePackageID) == "" ||
			strings.TrimSpace(recipe.FramePackageVersion) == "" || !validSHA256(recipe.FrameDefinitionSHA256) {
			return errors.New("edit recipe managed frame identity is invalid")
		}
		var selected *FramePackageSnapshot
		for index := range frames.AllowedPackages {
			frame := &frames.AllowedPackages[index]
			if frame.PackageID == recipe.FramePackageID {
				selected = frame
				break
			}
		}
		if selected == nil {
			return fmt.Errorf("edit recipe frame package %q is not in the immutable allowlist", recipe.FramePackageID)
		}
		if recipe.FramePackageVersion != selected.Version || recipe.FrameAssetFile != selected.AssetFile ||
			recipe.FrameDefinitionSHA256 != selected.DefinitionSHA256 || recipe.FrameSlotCount != selected.SlotCount {
			return fmt.Errorf("edit recipe frame metadata mismatch for %q: recipe(version=%q asset=%q sha256=%q slots=%d) profile(version=%q asset=%q sha256=%q slots=%d)", recipe.FramePackageID, recipe.FramePackageVersion, recipe.FrameAssetFile, recipe.FrameDefinitionSHA256, recipe.FrameSlotCount, selected.Version, selected.AssetFile, selected.DefinitionSHA256, selected.SlotCount)
		}
	}
	if len(recipe.FilterPresetIDs) > 1 {
		return errors.New("an edit recipe may select at most one filter preset for all photos")
	}
	if len(recipe.FilterPresetIDs) == 1 {
		preset := recipe.FilterPresetIDs[0]
		if !containsEditPreset(manifest.ProfileSnapshot.Editing.AllowedFilterPresets, preset) ||
			!containsEditPreset(manifest.ProfileSnapshot.Editing.SupportedFilters, preset) {
			return fmt.Errorf("filter preset %q is not enabled and supported by this session profile", preset)
		}
	}
	if !validSHA256(recipe.RecipeSHA256) {
		return errors.New("edit recipe recipe_sha256 must be a lowercase SHA-256 digest")
	}
	sealed, err := SealEditRecipe(*recipe)
	if err != nil {
		return err
	}
	if sealed.RecipeSHA256 != recipe.RecipeSHA256 {
		return errors.New("edit recipe digest does not match its content")
	}
	return nil
}

func containsEditPreset(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

// ResolveEditRecipeOverlay returns the verified session-owned overlay selected
// by the frozen frame recipe. Frames without overlays return an empty path.
func ResolveEditRecipeOverlay(sessionDir string, manifest Manifest) (string, error) {
	if err := ValidateManifest(manifest); err != nil {
		return "", fmt.Errorf("validate session manifest before resolving edit overlay: %w", err)
	}
	if manifest.EditRecipe == nil {
		return "", errors.New("session manifest has no frozen edit recipe")
	}
	if manifest.EditRecipe.UsingLegacyFrame {
		return "", nil
	}
	profile := manifest.ProfileSnapshot
	if err := ValidateFramePackageSnapshots(sessionDir, profile); err != nil {
		return "", fmt.Errorf("validate immutable frame assets before resolving overlay: %w", err)
	}
	for _, frame := range profile.Frames.AllowedPackages {
		if frame.PackageID != manifest.EditRecipe.FramePackageID {
			continue
		}
		if frame.OverlayAssetFile == "" {
			return "", nil
		}
		if manifest.EditRecipe.FrameAssetFile != frame.AssetFile ||
			manifest.EditRecipe.FrameDefinitionSHA256 != frame.DefinitionSHA256 {
			return "", errors.New("edit recipe frame identity does not match overlay profile")
		}
		return ReadFramePackageOverlaySnapshot(sessionDir, profile, frame.PackageID)
	}
	return "", fmt.Errorf("edit recipe frame package %q is not in the immutable allowlist", manifest.EditRecipe.FramePackageID)
}

// ResolveEditRecipeFrame returns only the verified, session-owned definition
// selected by the frozen recipe. It never reads a mutable installed package.
func ResolveEditRecipeFrame(sessionDir string, manifest Manifest) (string, error) {
	if err := ValidateManifest(manifest); err != nil {
		return "", fmt.Errorf("validate session manifest before resolving edit frame: %w", err)
	}
	if manifest.EditRecipe == nil {
		return "", errors.New("session manifest has no frozen edit recipe")
	}
	if manifest.EditRecipe.UsingLegacyFrame {
		path, _, err := ReadFrameSnapshot(sessionDir, manifest)
		if err != nil {
			return "", fmt.Errorf("read frozen legacy frame: %w", err)
		}
		return path, nil
	}
	path, err := ReadFramePackageSnapshot(sessionDir, manifest.ProfileSnapshot, manifest.EditRecipe.FramePackageID)
	if err != nil {
		return "", err
	}
	if filepath.Base(path) != manifest.EditRecipe.FrameAssetFile {
		return "", errors.New("resolved frame asset does not match the frozen edit recipe")
	}
	return path, nil
}
