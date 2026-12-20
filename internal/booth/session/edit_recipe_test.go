package session

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func editRecipeTestProfile(defaultDigest, secondaryDigest string) *ModularProfileSnapshot {
	return &ModularProfileSnapshot{
		SchemaVersion: ModularProfileSchemaVersion,
		PhotoSession: PhotoSessionSnapshot{
			DurationNanoseconds: int64(time.Minute), StillPhotoQuota: 3,
			TriggerSources: []string{"touch"},
		},
		Camera: CameraProfileSnapshot{
			Provider: "test-camera", Width: 640, Height: 480, FPS: 30,
			StillCaptureAvailable: true, PreviewAvailable: true,
		},
		Frames: FrameSelectionSnapshot{
			DefaultPackageID: "default",
			AllowedPackages: []FramePackageSnapshot{
				{PackageID: "default", Version: "1.0.0", DefinitionPath: "default.json",
					AssetFile: "frame-package-000.json", DefinitionSHA256: defaultDigest, SlotCount: 3},
				{PackageID: "secondary", Version: "2.0.0", DefinitionPath: "secondary.json",
					AssetFile: "frame-package-001.json", DefinitionSHA256: secondaryDigest, SlotCount: 2},
			},
		},
		Payment: PaymentProfileSnapshot{Mode: "not_required"},
		SaveExport: SaveExportProfileSnapshot{
			SessionsRoot: "sessions", LocalOutputRoot: "output", LocalEnabled: true,
			MediaDeliveryMode: "local",
		},
	}
}

func editRecipeTestManifest(profile *ModularProfileSnapshot, defaultDigest string) Manifest {
	m := NewManifest("0123456789abcdef0123456789abcdef", 3, "frame.json", defaultDigest, strings.Repeat("a", 64))
	m.Version = ModularManifestVersion
	m.FrameSnapshotFile = FrameSnapshotFileName
	m.FrameSnapshotSHA256 = defaultDigest
	m.ProfileSnapshot = profile
	m.Phase = PhaseCapturing
	m.CompletedShots = 3
	return m
}

func testDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestFreezeEditRecipeAllowsSecondaryFrameWithDifferentSlotCount(t *testing.T) {
	defaultBytes := []byte(`{"name":"default"}`)
	secondaryBytes := []byte(`{"name":"two-slot-secondary"}`)
	profile := editRecipeTestProfile(testDigest(defaultBytes), testDigest(secondaryBytes))
	manifest := editRecipeTestManifest(profile, testDigest(defaultBytes))

	recipe := EditRecipe{
		SchemaVersion:      EditRecipeSchemaVersion,
		SelectedCaptureIDs: []string{"capture-01.jpg", "capture-03.jpg"},
		FramePackageID:     "secondary", FramePackageVersion: "2.0.0",
		FrameAssetFile: "frame-package-001.json", FrameDefinitionSHA256: testDigest(secondaryBytes),
		FrameSlotCount: 2,
	}
	if err := FreezeEditRecipe(&manifest, recipe, time.Now().UTC()); err != nil {
		t.Fatalf("FreezeEditRecipe: %v", err)
	}
	if err := ValidateManifest(manifest); err != nil {
		t.Fatalf("ValidateManifest: %v", err)
	}
	if got := manifest.EditRecipe.SelectedCaptureIDs; len(got) != 2 || got[0] != "capture-01.jpg" || got[1] != "capture-03.jpg" {
		t.Fatalf("selected capture mapping=%v", got)
	}
	if manifest.EditRecipe.FrameSlotCount == manifest.ExpectedShots {
		t.Fatal("secondary frame slot count should be independent from the capture quota")
	}
}

func TestFreezeEditRecipeRejectsMutationAfterConfirmation(t *testing.T) {
	defaultBytes := []byte(`{"name":"default"}`)
	secondaryBytes := []byte(`{"name":"secondary"}`)
	profile := editRecipeTestProfile(testDigest(defaultBytes), testDigest(secondaryBytes))
	manifest := editRecipeTestManifest(profile, testDigest(defaultBytes))
	first := EditRecipe{
		SchemaVersion:      EditRecipeSchemaVersion,
		SelectedCaptureIDs: []string{"capture-01.jpg", "capture-02.jpg", "capture-03.jpg"},
		FramePackageID:     "default", FramePackageVersion: "1.0.0",
		FrameAssetFile: "frame-package-000.json", FrameDefinitionSHA256: testDigest(defaultBytes),
		FrameSlotCount: 3,
	}
	if err := FreezeEditRecipe(&manifest, first, time.Now().UTC()); err != nil {
		t.Fatalf("freeze first recipe: %v", err)
	}
	changed := first
	changed.SelectedCaptureIDs = []string{"capture-01.jpg", "capture-03.jpg"}
	changed.FramePackageID = "secondary"
	changed.FramePackageVersion = "2.0.0"
	changed.FrameAssetFile = "frame-package-001.json"
	changed.FrameDefinitionSHA256 = testDigest(secondaryBytes)
	changed.FrameSlotCount = 2
	if err := FreezeEditRecipe(&manifest, changed, time.Now().UTC().Add(time.Second)); err == nil {
		t.Fatal("expected a different confirmed edit recipe to be rejected")
	}
	if manifest.EditRecipe.FramePackageID != "default" {
		t.Fatalf("frozen frame package was mutated: %+v", manifest.EditRecipe)
	}
}

func TestFreezeEditRecipeRejectsDuplicateOrUncommittedCaptures(t *testing.T) {
	defaultBytes := []byte(`{"name":"default"}`)
	profile := editRecipeTestProfile(testDigest(defaultBytes), testDigest([]byte(`{"name":"secondary"}`)))
	manifest := editRecipeTestManifest(profile, testDigest(defaultBytes))
	recipe := EditRecipe{
		SchemaVersion:      EditRecipeSchemaVersion,
		SelectedCaptureIDs: []string{"capture-01.jpg", "capture-01.jpg", "capture-03.jpg"},
		FramePackageID:     "default", FramePackageVersion: "1.0.0",
		FrameAssetFile: "frame-package-000.json", FrameDefinitionSHA256: testDigest(defaultBytes),
		FrameSlotCount: 3,
	}
	if err := FreezeEditRecipe(&manifest, recipe, time.Now().UTC()); err == nil {
		t.Fatal("expected duplicate selected captures to be rejected")
	}
	if manifest.EditRecipe != nil {
		t.Fatal("invalid recipe was attached to the manifest")
	}
	recipe.SelectedCaptureIDs = []string{"capture-01.jpg", "capture-02.jpg", "capture-04.jpg"}
	if err := FreezeEditRecipe(&manifest, recipe, time.Now().UTC()); err == nil {
		t.Fatal("expected an uncommitted capture reference to be rejected")
	}
}

func TestResolveEditRecipeFrameUsesSessionOwnedPackageAfterSourceRemoval(t *testing.T) {
	defaultBytes := []byte(`{"name":"default"}`)
	secondaryBytes := []byte(`{"name":"secondary"}`)
	defaultSource := filepath.Join(t.TempDir(), "default.json")
	secondarySource := filepath.Join(t.TempDir(), "secondary.json")
	if err := os.WriteFile(defaultSource, defaultBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secondarySource, secondaryBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	profile := editRecipeTestProfile(testDigest(defaultBytes), testDigest(secondaryBytes))
	profile.Frames.AllowedPackages[0].DefinitionPath = defaultSource
	profile.Frames.AllowedPackages[1].DefinitionPath = secondarySource
	sessionDir := filepath.Join(t.TempDir(), "0123456789abcdef0123456789abcdef")
	if err := os.Mkdir(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := WriteFramePackageSnapshots(sessionDir, profile); err != nil {
		t.Fatalf("WriteFramePackageSnapshots: %v", err)
	}
	if err := os.Remove(defaultSource); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(secondarySource); err != nil {
		t.Fatal(err)
	}

	manifest := editRecipeTestManifest(profile, testDigest(defaultBytes))
	recipe := EditRecipe{
		SchemaVersion:      EditRecipeSchemaVersion,
		SelectedCaptureIDs: []string{"capture-01.jpg", "capture-03.jpg"},
		FramePackageID:     "secondary", FramePackageVersion: "2.0.0",
		FrameAssetFile: "frame-package-001.json", FrameDefinitionSHA256: testDigest(secondaryBytes),
		FrameSlotCount: 2,
	}
	if err := FreezeEditRecipe(&manifest, recipe, time.Now().UTC()); err != nil {
		t.Fatalf("FreezeEditRecipe: %v", err)
	}
	path, err := ResolveEditRecipeFrame(sessionDir, manifest)
	if err != nil {
		t.Fatalf("ResolveEditRecipeFrame after uninstall: %v", err)
	}
	if filepath.Base(path) != "frame-package-001.json" {
		t.Fatalf("resolved frame path=%q", path)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(secondaryBytes) {
		t.Fatalf("session-owned frame bytes mismatch: err=%v data=%q", err, data)
	}
}

func TestWriteManifestKeepsConfirmedEditRecipeImmutable(t *testing.T) {
	defaultBytes := []byte(`{"name":"default"}`)
	secondaryBytes := []byte(`{"name":"secondary"}`)
	profile := editRecipeTestProfile(testDigest(defaultBytes), testDigest(secondaryBytes))
	manifest := editRecipeTestManifest(profile, testDigest(defaultBytes))

	root := t.TempDir()
	sessionDir := filepath.Join(root, manifest.SessionID)
	if err := os.Mkdir(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	initial := EditRecipe{
		SchemaVersion:      EditRecipeSchemaVersion,
		SelectedCaptureIDs: []string{"capture-01.jpg", "capture-02.jpg", "capture-03.jpg"},
		FramePackageID:     "default", FramePackageVersion: "1.0.0",
		FrameAssetFile: "frame-package-000.json", FrameDefinitionSHA256: testDigest(defaultBytes),
		FrameSlotCount: 3,
	}
	if err := FreezeEditRecipe(&manifest, initial, time.Now().UTC()); err != nil {
		t.Fatalf("FreezeEditRecipe: %v", err)
	}
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatalf("initial WriteManifest: %v", err)
	}

	changed := manifest
	confirmedAt := manifest.UpdatedAt.Add(time.Second)
	replacement, err := SealEditRecipe(EditRecipe{
		SchemaVersion:      EditRecipeSchemaVersion,
		SelectedCaptureIDs: []string{"capture-01.jpg", "capture-03.jpg"},
		FramePackageID:     "secondary", FramePackageVersion: "2.0.0",
		FrameAssetFile: "frame-package-001.json", FrameDefinitionSHA256: testDigest(secondaryBytes),
		FrameSlotCount: 2, ConfirmedAt: confirmedAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	changed.EditRecipe = &replacement
	changed.UpdatedAt = confirmedAt
	if err := WriteManifest(sessionDir, changed); err == nil {
		t.Fatal("expected WriteManifest to reject a different frozen edit recipe")
	}

	removed := manifest
	removed.EditRecipe = nil
	removed.UpdatedAt = manifest.UpdatedAt.Add(time.Second)
	if err := WriteManifest(sessionDir, removed); err == nil {
		t.Fatal("expected WriteManifest to reject removing the frozen edit recipe")
	}

	// Ordinary lifecycle updates may still advance the manifest while retaining
	// the exact confirmed recipe bytes.
	advanced := manifest
	advanced.Phase = PhaseRendered
	advanced.RenderedAt = manifest.UpdatedAt.Add(time.Second)
	advanced.UpdatedAt = advanced.RenderedAt
	if err := WriteManifest(sessionDir, advanced); err != nil {
		t.Fatalf("WriteManifest with unchanged recipe and advanced phase: %v", err)
	}
	reloaded, err := ReadManifest(sessionDir)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.EditRecipe == nil || !SameFrozenEditRecipe(*manifest.EditRecipe, *reloaded.EditRecipe) {
		t.Fatal("confirmed recipe changed during normal manifest lifecycle update")
	}
}

func TestRepeatCaptureIntoLargerThanQuotaFrame(t *testing.T) {
	for _, slots := range []int{4, 5} {
		t.Run(fmt.Sprint(slots), func(t *testing.T) {
			digest := testDigest([]byte("default"))
			other := testDigest([]byte("larger"))
			profile := editRecipeTestProfile(digest, other)
			profile.Frames.AllowedPackages[1].SlotCount = slots
			m := editRecipeTestManifest(profile, digest)
			m.CompletedShots = 1
			m.ProfileSnapshot.Modules.OutputEditing.Enabled = true
			m.PhotoSession = &PhotoSessionRuntimeSnapshot{Status: PhotoSessionFinalized, SuccessfulStillPhotos: 1}
			ids := make([]string, slots)
			for i := range ids {
				ids[i] = "capture-01.jpg"
			}
			recipe := EditRecipe{SchemaVersion: EditRecipeSchemaVersion, SelectedCaptureIDs: ids, FramePackageID: "secondary", FramePackageVersion: "2.0.0", FrameAssetFile: "frame-package-001.json", FrameDefinitionSHA256: other, FrameSlotCount: slots}
			recipe.ConfirmedAt = m.UpdatedAt
			sealed, err := SealEditRecipe(recipe)
			if err != nil {
				t.Fatal(err)
			}
			m.EditRecipe = &sealed
			if err := validateEditRecipe(m, m.EditRecipe); err != nil {
				t.Fatalf("repeat into %d slots: %v", slots, err)
			}

			m.ProfileSnapshot.Frames.AllowedPackages[0].SlotCount = 1
			if err := validateEditRecipe(m, m.EditRecipe); err == nil {
				t.Fatal("repetition must be rejected when a frame fits")
			}
		})
	}
}
