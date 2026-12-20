package workflow

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera/fake"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/output"
	"github.com/dongsinhho/PhotoBooth/internal/booth/render"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func writeEditingFrame(t *testing.T, path string, width, height int, slotCount int) string {
	t.Helper()
	slots := make([]render.SlotConfig, slotCount)
	for index := range slots {
		slots[index] = render.SlotConfig{
			ID: "slot-" + string(rune('1'+index)),
			X:  10, Y: 10 + index*100, Width: width - 20, Height: 80, Fit: "cover",
		}
	}
	data, err := json.Marshal(render.Config{
		SchemaVersion: 1,
		Canvas:        render.CanvasConfig{Width: width, Height: height, Background: "#FFFFFF"},
		Slots:         slots,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return editingDigest(data)
}

func editingDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func modularEditingProfile(workDir, outputDir, defaultPath, secondaryPath, defaultDigest, secondaryDigest string) *session.ModularProfileSnapshot {
	return &session.ModularProfileSnapshot{
		SchemaVersion: session.ModularProfileSchemaVersion,
		Modules: session.ModuleSettingsSnapshot{
			PhotoSession:  session.ModulePolicySnapshot{Enabled: true},
			OutputEditing: session.ModulePolicySnapshot{Enabled: true},
			SaveExport:    session.ModulePolicySnapshot{Enabled: true},
		},
		PhotoSession: session.PhotoSessionSnapshot{
			DurationNanoseconds: int64(time.Minute), StillPhotoQuota: 3,
			TriggerSources: []string{"touch", "mouse"},
		},
		Camera: session.CameraProfileSnapshot{
			Provider: "fake", Width: 640, Height: 480, FPS: 30,
			StillCaptureAvailable: true, PreviewAvailable: true,
		},
		Frames: session.FrameSelectionSnapshot{
			DefaultPackageID: "default",
			AllowedPackages: []session.FramePackageSnapshot{
				{PackageID: "default", Version: "1.0.0", DefinitionPath: defaultPath,
					AssetFile: "frame-package-000.json", DefinitionSHA256: defaultDigest, SlotCount: 3},
				{PackageID: "secondary", Version: "2.0.0", DefinitionPath: secondaryPath,
					AssetFile: "frame-package-001.json", DefinitionSHA256: secondaryDigest, SlotCount: 2},
			},
		},
		Payment: session.PaymentProfileSnapshot{Mode: stationconfig.PaymentModeNotRequired},
		SaveExport: session.SaveExportProfileSnapshot{
			SessionsRoot: workDir, LocalOutputRoot: outputDir,
			LocalEnabled: true, MediaDeliveryMode: stationconfig.MediaDeliveryModeLocal,
		},
	}
}

func secondaryFrameEditRecipe(secondaryDigest string) *session.EditRecipe {
	return &session.EditRecipe{
		SchemaVersion:      session.EditRecipeSchemaVersion,
		SelectedCaptureIDs: []string{"capture-01.jpg", "capture-03.jpg"},
		FramePackageID:     "secondary", FramePackageVersion: "2.0.0",
		FrameAssetFile: "frame-package-001.json", FrameDefinitionSHA256: secondaryDigest,
		FrameSlotCount: 2,
	}
}

func TestRunRendersSelectedSecondaryFrameAndCaptureMapping(t *testing.T) {
	root := t.TempDir()
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultDigest := writeEditingFrame(t, defaultPath, 320, 480, 3)
	secondaryDigest := writeEditingFrame(t, secondaryPath, 420, 300, 2)

	cam := fake.New()
	runner, cfg, workDir, outputDir := newTestRunner(t, cam, defaultPath, nil)
	profile := modularEditingProfile(workDir, outputDir, defaultPath, secondaryPath, defaultDigest, secondaryDigest)
	cfg.ProfileSnapshot = profile
	cfg.EditRecipe = secondaryFrameEditRecipe(secondaryDigest)

	result, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.State != session.Completed {
		t.Fatalf("state=%s, want completed", result.State)
	}
	manifest, err := session.ReadManifest(filepath.Join(workDir, result.SessionID))
	if err != nil {
		t.Fatalf("ReadManifest: %v", err)
	}
	if manifest.EditRecipe == nil {
		t.Fatal("session did not persist the confirmed edit recipe")
	}
	if manifest.EditRecipe.FramePackageID != "secondary" ||
		manifest.EditRecipe.FrameAssetFile != "frame-package-001.json" ||
		manifest.EditRecipe.FrameSlotCount != 2 {
		t.Fatalf("unexpected frozen recipe: %+v", manifest.EditRecipe)
	}
	if got := manifest.EditRecipe.SelectedCaptureIDs; len(got) != 2 ||
		got[0] != "capture-01.jpg" || got[1] != "capture-03.jpg" {
		t.Fatalf("selected capture mapping=%v", got)
	}
	file, err := os.Open(result.RenderedPath)
	if err != nil {
		t.Fatalf("open rendered image: %v", err)
	}
	defer file.Close()
	imageConfig, err := jpeg.DecodeConfig(file)
	if err != nil {
		t.Fatalf("decode rendered image config: %v", err)
	}
	if imageConfig.Width != 420 || imageConfig.Height != 300 {
		t.Fatalf("render dimensions=%dx%d, want selected secondary frame 420x300", imageConfig.Width, imageConfig.Height)
	}
}

type failFirstRender struct {
	delegate Renderer
	calls    int
}

func (r *failFirstRender) SlotCount(ctx context.Context, path string) (int, error) {
	return r.delegate.SlotCount(ctx, path)
}

func (r *failFirstRender) Render(ctx context.Context, framePath string, inputs []string, outputPath string) error {
	r.calls++
	if r.calls == 1 {
		return errors.New("injected render interruption")
	}
	return r.delegate.Render(ctx, framePath, inputs, outputPath)
}

func TestResumeRendersFrozenFrameAfterOriginalPackageRemoval(t *testing.T) {
	root := t.TempDir()
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultDigest := writeEditingFrame(t, defaultPath, 320, 480, 3)
	secondaryDigest := writeEditingFrame(t, secondaryPath, 420, 300, 2)

	runner, cfg, workDir, outputDir := newTestRunner(t, fake.New(), defaultPath, nil)
	profile := modularEditingProfile(workDir, outputDir, defaultPath, secondaryPath, defaultDigest, secondaryDigest)
	cfg.ProfileSnapshot = profile
	cfg.EditRecipe = secondaryFrameEditRecipe(secondaryDigest)
	renderer := &failFirstRender{delegate: render.New()}
	runner.Renderer = renderer

	first, err := runner.Run(context.Background(), cfg)
	if err == nil || first.State != session.Failed {
		t.Fatalf("first Run result=%+v err=%v, want injected render failure", first, err)
	}
	sessionDir := filepath.Join(workDir, first.SessionID)
	manifest, err := session.ReadManifest(sessionDir)
	if err != nil {
		t.Fatalf("read interrupted manifest: %v", err)
	}
	if manifest.EditRecipe == nil || manifest.EditRecipe.FramePackageID != "secondary" {
		t.Fatalf("frozen recipe was not persisted before rendering: %+v", manifest.EditRecipe)
	}

	// Simulate package uninstall/update after the session began. Recovery must
	// depend solely on the immutable session-owned frame definition.
	if err := os.Remove(defaultPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(secondaryPath); err != nil {
		t.Fatal(err)
	}
	runner.Camera = nil
	cfg.ProfileSnapshot = nil
	cfg.EditRecipe = nil
	cfg.ResumeSession = true
	cfg.ResumeCaptureCount = cfg.CaptureCount
	cfg.SessionID = first.SessionID

	recovered, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("resume after source package removal: %v", err)
	}
	if recovered.State != session.Completed {
		t.Fatalf("recovered state=%s, want completed", recovered.State)
	}
	finalManifest, err := session.ReadManifest(sessionDir)
	if err != nil {
		t.Fatalf("read recovered manifest: %v", err)
	}
	if finalManifest.EditRecipe == nil || finalManifest.EditRecipe.FramePackageID != "secondary" {
		t.Fatalf("recovery changed frozen edit recipe: %+v", finalManifest.EditRecipe)
	}
	file, err := os.Open(recovered.RenderedPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	imageConfig, err := jpeg.DecodeConfig(file)
	if err != nil {
		t.Fatal(err)
	}
	if imageConfig.Width != 420 || imageConfig.Height != 300 {
		t.Fatalf("recovered render dimensions=%dx%d, want 420x300", imageConfig.Width, imageConfig.Height)
	}
	if renderer.calls != 2 {
		t.Fatalf("render calls=%d, want one failed and one resumed render", renderer.calls)
	}
	// The original local output is dispatched exactly once after recovery.
	if _, err := os.Stat(filepath.Join(outputDir, recovered.SessionID, "photo.jpg")); err != nil {
		t.Fatalf("local output missing after recovery: %v", err)
	}
}

func TestPrepareSessionEditRejectsSelectionWhenOutputEditingIsLocked(t *testing.T) {
	manifest := session.Manifest{
		Version: session.ModularManifestVersion,
		ProfileSnapshot: &session.ModularProfileSnapshot{
			Modules: session.ModuleSettingsSnapshot{
				OutputEditing: session.ModulePolicySnapshot{Enabled: true, Locked: true},
			},
		},
	}
	requested := &session.EditRecipe{SchemaVersion: session.EditRecipeSchemaVersion}
	_, _, err := prepareSessionEdit(context.Background(), t.TempDir(), &manifest, requested, nil, render.New())
	if err == nil || err.Error() != "output editing is locked by the station profile; customer edit selections are not accepted" {
		t.Fatalf("prepareSessionEdit error=%v, want locked editing rejection", err)
	}
}

func writeEditingOverlay(t *testing.T, path string, width, height int) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 20; y < 60 && y < height; y++ {
		for x := 20; x < 100 && x < width; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 20, B: 20, A: 220})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestPreviewSessionEditMatchesFinalRenderWithoutMutatingSession(t *testing.T) {
	root := t.TempDir()
	previewTempRoot := t.TempDir()
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultDigest := writeEditingFrame(t, defaultPath, 320, 480, 3)
	secondaryDigest := writeEditingFrame(t, secondaryPath, 420, 300, 2)

	runner, cfg, workDir, _ := newTestRunner(t, fake.New(), defaultPath, nil)
	cfg.ProfileSnapshot = modularEditingProfile(workDir, filepath.Join(root, "output"), defaultPath, secondaryPath, defaultDigest, secondaryDigest)
	cfg.ProfileSnapshot.Editing.AllowedFilterPresets = []string{"sepia"}
	cfg.ProfileSnapshot.Editing.SupportedFilters = []string{"sepia"}
	overlayPath := filepath.Join(root, "secondary-overlay.png")
	overlayDigest := writeEditingOverlay(t, overlayPath, 420, 300)
	secondary := &cfg.ProfileSnapshot.Frames.AllowedPackages[1]
	secondary.OverlayPath = overlayPath
	secondary.OverlayAssetFile = "frame-package-001-overlay.png"
	secondary.OverlaySHA256 = overlayDigest
	cfg.EditRecipe = secondaryFrameEditRecipe(secondaryDigest)
	cfg.EditRecipe.FilterPresetIDs = []string{"sepia"}
	result, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	sessionDir := filepath.Join(workDir, result.SessionID)
	manifestPath := filepath.Join(sessionDir, session.ManifestFileName)
	manifestBefore, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	finalBefore, err := os.ReadFile(result.RenderedPath)
	if err != nil {
		t.Fatal(err)
	}
	entriesBefore, err := os.ReadDir(sessionDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", previewTempRoot)
	t.Setenv("TMP", previewTempRoot)
	t.Setenv("TEMP", previewTempRoot)

	preview, err := PreviewSessionEdit(context.Background(), workDir, result.SessionID, *cfg.EditRecipe, render.New())
	if err != nil {
		t.Fatalf("PreviewSessionEdit: %v", err)
	}
	if preview.Width != 420 || preview.Height != 300 {
		t.Fatalf("preview dimensions=%dx%d, want 420x300", preview.Width, preview.Height)
	}
	if preview.RecipeSHA256 == "" {
		t.Fatal("preview did not return a recipe digest")
	}
	if !bytes.Equal(preview.JPEG, finalBefore) {
		t.Fatal("preview JPEG differs from final render for the same recipe")
	}

	manifestAfter, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	finalAfter, err := os.ReadFile(result.RenderedPath)
	if err != nil {
		t.Fatal(err)
	}
	entriesAfter, err := os.ReadDir(sessionDir)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(manifestBefore, manifestAfter) {
		t.Fatal("preview mutated the durable session manifest")
	}
	if !bytes.Equal(finalBefore, finalAfter) {
		t.Fatal("preview overwrote or changed rendered.jpg")
	}
	if len(entriesBefore) != len(entriesAfter) {
		t.Fatalf("preview changed session artifact count: before=%d after=%d", len(entriesBefore), len(entriesAfter))
	}
	for index := range entriesBefore {
		if entriesBefore[index].Name() != entriesAfter[index].Name() {
			t.Fatalf("preview changed session artifacts: before=%q after=%q", entriesBefore[index].Name(), entriesAfter[index].Name())
		}
	}
	tempEntries, err := os.ReadDir(previewTempRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(tempEntries) != 0 {
		t.Fatalf("preview left temporary artifacts behind: %+v", tempEntries)
	}
}

func TestPreviewSessionEditRejectsInvalidCandidateWithoutMutation(t *testing.T) {
	root := t.TempDir()
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultDigest := writeEditingFrame(t, defaultPath, 320, 480, 3)
	secondaryDigest := writeEditingFrame(t, secondaryPath, 420, 300, 2)

	runner, cfg, workDir, _ := newTestRunner(t, fake.New(), defaultPath, nil)
	cfg.ProfileSnapshot = modularEditingProfile(workDir, filepath.Join(root, "output"), defaultPath, secondaryPath, defaultDigest, secondaryDigest)
	cfg.EditRecipe = secondaryFrameEditRecipe(secondaryDigest)
	result, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	sessionDir := filepath.Join(workDir, result.SessionID)
	manifestPath := filepath.Join(sessionDir, session.ManifestFileName)
	before, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}

	invalid := *cfg.EditRecipe
	invalid.SelectedCaptureIDs = []string{"capture-01.jpg"}
	if _, err := PreviewSessionEdit(context.Background(), workDir, result.SessionID, invalid, render.New()); err == nil {
		t.Fatal("expected preview to reject a capture mapping that does not fill every frame slot")
	}
	after, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("rejected preview candidate mutated the session manifest")
	}
}

func TestFixedCountCaptureAllowsSmallerFrameWhenEditingIsEnabled(t *testing.T) {
	root := t.TempDir()
	framePath := filepath.Join(root, "three-slot.json")
	frameDigest := writeEditingFrame(t, framePath, 320, 480, 3)
	runner, cfg, workDir, _ := newTestRunner(t, fake.New(), framePath, nil)
	cfg.CaptureCount = 5
	profile := modularEditingProfile(workDir, filepath.Join(root, "output"), framePath, filepath.Join(root, "unused-secondary.json"), frameDigest, strings.Repeat("a", 64))
	profile.PhotoSession.StillPhotoQuota = 5
	profile.Frames.AllowedPackages = profile.Frames.AllowedPackages[:1]
	cfg.ProfileSnapshot = profile
	cfg.DeferEditing = true
	result, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Run with five captures and three-slot editing frame: %v", err)
	}
	if result.State != session.Editing || len(result.CapturePaths) != 5 {
		t.Fatalf("result state/captures=%s/%d, want editing/5", result.State, len(result.CapturePaths))
	}
}

func TestPreviewSessionEditRejectsMultipleFilterPresets(t *testing.T) {
	root := t.TempDir()
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultDigest := writeEditingFrame(t, defaultPath, 320, 480, 3)
	secondaryDigest := writeEditingFrame(t, secondaryPath, 420, 300, 2)

	runner, cfg, workDir, _ := newTestRunner(t, fake.New(), defaultPath, nil)
	profile := modularEditingProfile(workDir, filepath.Join(root, "output"), defaultPath, secondaryPath, defaultDigest, secondaryDigest)
	profile.Editing.AllowedFilterPresets = []string{"sepia", "grayscale"}
	profile.Editing.SupportedFilters = []string{"sepia", "grayscale"}
	cfg.ProfileSnapshot = profile
	cfg.DeferEditing = true
	captured, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	recipe := *secondaryFrameEditRecipe(secondaryDigest)
	recipe.FilterPresetIDs = []string{"sepia", "grayscale"}
	if _, err := PreviewSessionEdit(context.Background(), workDir, captured.SessionID, recipe, render.New()); err == nil ||
		!strings.Contains(err.Error(), "at most one filter") {
		t.Fatalf("PreviewSessionEdit error=%v, want multiple-filter rejection", err)
	}
	manifest, err := session.ReadManifest(filepath.Join(workDir, captured.SessionID))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.EditRecipe != nil || manifest.Phase != session.PhaseEditing {
		t.Fatalf("rejected multi-filter candidate mutated session: phase=%s recipe=%+v", manifest.Phase, manifest.EditRecipe)
	}
}

func TestPreviewSessionEditRejectsDisabledOutputEditing(t *testing.T) {
	root := t.TempDir()
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultDigest := writeEditingFrame(t, defaultPath, 320, 480, 3)
	secondaryDigest := writeEditingFrame(t, secondaryPath, 420, 300, 2)

	runner, cfg, workDir, _ := newTestRunner(t, fake.New(), defaultPath, nil)
	profile := modularEditingProfile(workDir, filepath.Join(root, "output"), defaultPath, secondaryPath, defaultDigest, secondaryDigest)
	profile.Modules.OutputEditing.Enabled = false
	cfg.ProfileSnapshot = profile
	cfg.EditRecipe = secondaryFrameEditRecipe(secondaryDigest)
	result, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, err := PreviewSessionEdit(context.Background(), workDir, result.SessionID, *cfg.EditRecipe, render.New()); err == nil ||
		err.Error() != "output editing is disabled by the station profile" {
		t.Fatalf("PreviewSessionEdit error=%v, want disabled editing rejection", err)
	}
}

func TestDeferredEditingWaitsForCustomerConfirmationBeforeRenderAndOutput(t *testing.T) {
	root := t.TempDir()
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultDigest := writeEditingFrame(t, defaultPath, 320, 480, 3)
	secondaryDigest := writeEditingFrame(t, secondaryPath, 420, 300, 2)

	runner, cfg, workDir, outputDir := newTestRunner(t, fake.New(), defaultPath, nil)
	cfg.ProfileSnapshot = modularEditingProfile(workDir, outputDir, defaultPath, secondaryPath, defaultDigest, secondaryDigest)
	cfg.DeferEditing = true

	captured, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if captured.State != session.Editing {
		t.Fatalf("state=%s, want editing", captured.State)
	}
	sessionDir := filepath.Join(workDir, captured.SessionID)
	manifest, err := session.ReadManifest(sessionDir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Phase != session.PhaseEditing || manifest.EditRecipe != nil {
		t.Fatalf("manifest phase/recipe=%s/%+v, want editing with no frozen recipe", manifest.Phase, manifest.EditRecipe)
	}
	if _, err := os.Stat(filepath.Join(sessionDir, "rendered.jpg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rendered image exists before customer confirmation: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outputDir, captured.SessionID, "photo.jpg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("local output exists before customer confirmation: %v", err)
	}
	scan, err := session.InspectRecoveryRoot(workDir)
	if err != nil {
		t.Fatal(err)
	}
	foundPending := false
	for _, item := range scan.Items {
		if item.SessionID == captured.SessionID {
			foundPending = item.Status == session.RecoveryEditingPending
		}
	}
	if !foundPending {
		t.Fatal("editing session was not classified as editing_pending during recovery scan")
	}

	recipe := *secondaryFrameEditRecipe(secondaryDigest)
	preview, err := PreviewSessionEdit(context.Background(), workDir, captured.SessionID, recipe, render.New())
	if err != nil {
		t.Fatalf("preview candidate edit: %v", err)
	}
	if preview.Width != 420 || preview.Height != 300 {
		t.Fatalf("preview dimensions=%dx%d, want secondary frame 420x300", preview.Width, preview.Height)
	}

	finalized, err := FinalizeSessionEdit(context.Background(), workDir, captured.SessionID, recipe, render.New(), output.NewLocal(outputDir))
	if err != nil {
		t.Fatalf("FinalizeSessionEdit: %v", err)
	}
	if finalized.State != session.Completed || finalized.OutputPath == "" {
		t.Fatalf("finalized result=%+v, want completed with local output", finalized)
	}
	manifest, err = session.ReadManifest(sessionDir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Phase != session.PhaseOutputFinalized || manifest.EditRecipe == nil ||
		manifest.EditRecipe.FramePackageID != "secondary" || manifest.EditRecipe.FrameSlotCount != 2 {
		t.Fatalf("unexpected finalized manifest: phase=%s recipe=%+v", manifest.Phase, manifest.EditRecipe)
	}
	if _, err := os.Stat(filepath.Join(outputDir, captured.SessionID, "photo.jpg")); err != nil {
		t.Fatalf("final local output missing: %v", err)
	}
	if _, err := FinalizeSessionEdit(context.Background(), workDir, captured.SessionID, recipe, render.New(), output.NewLocal(outputDir)); err == nil {
		t.Fatal("duplicate confirmation unexpectedly succeeded after render/output boundary")
	}
}

func TestFinalizeSessionEditCanResumeSameFrozenRecipeAfterRenderFailure(t *testing.T) {
	root := t.TempDir()
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultDigest := writeEditingFrame(t, defaultPath, 320, 480, 3)
	secondaryDigest := writeEditingFrame(t, secondaryPath, 420, 300, 2)

	runner, cfg, workDir, outputDir := newTestRunner(t, fake.New(), defaultPath, nil)
	cfg.ProfileSnapshot = modularEditingProfile(workDir, outputDir, defaultPath, secondaryPath, defaultDigest, secondaryDigest)
	cfg.DeferEditing = true
	captured, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	recipe := *secondaryFrameEditRecipe(secondaryDigest)
	renderer := &failFirstRender{delegate: render.New()}
	first, err := FinalizeSessionEdit(context.Background(), workDir, captured.SessionID, recipe, renderer, output.NewLocal(outputDir))
	if err == nil || first.State != session.Failed {
		t.Fatalf("first finalize=%+v err=%v, want injected render failure", first, err)
	}
	sessionDir := filepath.Join(workDir, captured.SessionID)
	manifest, err := session.ReadManifest(sessionDir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Phase != session.PhaseEditing || manifest.EditRecipe == nil {
		t.Fatalf("failed render did not preserve editing phase and frozen recipe: %+v", manifest)
	}
	if _, err := PreviewSessionEdit(context.Background(), workDir, captured.SessionID, recipe, render.New()); err != nil {
		t.Fatalf("preview frozen selection after render failure: %v", err)
	}
	changed := recipe
	changed.SelectedCaptureIDs = append([]string(nil), recipe.SelectedCaptureIDs...)
	changed.SelectedCaptureIDs[0], changed.SelectedCaptureIDs[1] = changed.SelectedCaptureIDs[1], changed.SelectedCaptureIDs[0]
	if _, err := PreviewSessionEdit(context.Background(), workDir, captured.SessionID, changed, render.New()); err == nil {
		t.Fatal("preview accepted a different selection after the recipe was frozen")
	}
	second, err := FinalizeSessionEdit(context.Background(), workDir, captured.SessionID, recipe, renderer, output.NewLocal(outputDir))
	if err != nil {
		t.Fatalf("resume same confirmed recipe: %v", err)
	}
	if second.State != session.Completed || renderer.calls != 2 {
		t.Fatalf("second finalize=%+v render calls=%d", second, renderer.calls)
	}
}

func TestEditingEnabledFiveCapturesThreeSelectedFinalizeAndSaveLocally(t *testing.T) {
	root := t.TempDir()
	framePath := filepath.Join(root, "three-slot.json")
	frameDigest := writeEditingFrame(t, framePath, 320, 480, 3)
	runner, cfg, workDir, outputDir := newTestRunner(t, fake.New(), framePath, nil)
	cfg.CaptureCount = 5
	profile := modularEditingProfile(workDir, outputDir, framePath, filepath.Join(root, "unused-secondary.json"), frameDigest, strings.Repeat("a", 64))
	profile.PhotoSession.StillPhotoQuota = 5
	profile.Frames.AllowedPackages = profile.Frames.AllowedPackages[:1]
	cfg.ProfileSnapshot = profile
	cfg.DeferEditing = true

	captured, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("capture five originals with editing enabled: %v", err)
	}
	if captured.State != session.Editing || len(captured.CapturePaths) != 5 {
		t.Fatalf("capture result state/count=%s/%d, want editing/5", captured.State, len(captured.CapturePaths))
	}
	for _, path := range captured.CapturePaths {
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			t.Fatalf("original capture missing or invalid: %s info=%v err=%v", path, info, err)
		}
	}

	recipe := session.EditRecipe{
		SchemaVersion:      session.EditRecipeSchemaVersion,
		SelectedCaptureIDs: []string{"capture-01.jpg", "capture-03.jpg", "capture-05.jpg"},
		FramePackageID:     "default", FramePackageVersion: "1.0.0",
		FrameAssetFile: "frame-package-000.json", FrameDefinitionSHA256: frameDigest,
		FrameSlotCount: 3,
	}
	finalized, err := FinalizeSessionEdit(context.Background(), workDir, captured.SessionID, recipe, render.New(), output.NewLocal(outputDir))
	if err != nil {
		t.Fatalf("finalize selected three-photo composition: %v", err)
	}
	if finalized.State != session.Completed || finalized.OutputPath == "" {
		t.Fatalf("finalized result=%+v, want completed with local output", finalized)
	}
	for _, name := range []string{"capture-01.jpg", "capture-02.jpg", "capture-03.jpg", "capture-04.jpg", "capture-05.jpg", "rendered.jpg"} {
		path := filepath.Join(workDir, captured.SessionID, "captures", name)
		if name == "rendered.jpg" {
			path = filepath.Join(workDir, captured.SessionID, name)
		}
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			t.Fatalf("session artifact %s missing or invalid: info=%v err=%v", name, info, err)
		}
	}
	manifest, err := session.ReadManifest(filepath.Join(workDir, captured.SessionID))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Phase != session.PhaseOutputFinalized || manifest.EditRecipe == nil || len(manifest.EditRecipe.SelectedCaptureIDs) != 3 || manifest.CompletedShots != 5 {
		t.Fatalf("final manifest does not preserve quota and selected composition: phase=%s recipe=%+v completed=%d", manifest.Phase, manifest.EditRecipe, manifest.CompletedShots)
	}
	if info, err := os.Stat(finalized.OutputPath); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		t.Fatalf("published local JPEG missing or invalid: path=%s info=%v err=%v", finalized.OutputPath, info, err)
	}
}

func TestEditingDisabledAutoComposesAndSavesLocally(t *testing.T) {
	root := t.TempDir()
	framePath := filepath.Join(root, "three-slot.json")
	frameDigest := writeEditingFrame(t, framePath, 320, 480, 3)
	runner, cfg, workDir, outputDir := newTestRunner(t, fake.New(), framePath, nil)
	profile := modularEditingProfile(workDir, outputDir, framePath, filepath.Join(root, "unused-secondary.json"), frameDigest, strings.Repeat("a", 64))
	profile.Modules.OutputEditing.Enabled = false
	profile.Frames.AllowedPackages = profile.Frames.AllowedPackages[:1]
	cfg.ProfileSnapshot = profile

	result, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("automatic composition with editing disabled: %v", err)
	}
	if result.State != session.Completed || result.OutputPath == "" || len(result.CapturePaths) != 3 {
		t.Fatalf("auto-compose result=%+v, want completed/3 captures/local output", result)
	}
	for _, path := range result.CapturePaths {
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			t.Fatalf("original capture missing or invalid: %s info=%v err=%v", path, info, err)
		}
	}
	sessionDir := filepath.Join(workDir, result.SessionID)
	for _, name := range []string{"rendered.jpg", "manifest.json"} {
		if info, err := os.Stat(filepath.Join(sessionDir, name)); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			t.Fatalf("auto-compose session artifact %s missing or invalid: info=%v err=%v", name, info, err)
		}
	}
	manifest, err := session.ReadManifest(sessionDir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Phase != session.PhaseOutputFinalized || manifest.EditRecipe == nil || len(manifest.EditRecipe.SelectedCaptureIDs) != 3 || manifest.CompletedShots != 3 {
		t.Fatalf("auto-compose manifest=%+v, want finalized recipe covering all three captures", manifest)
	}
	if info, err := os.Stat(result.OutputPath); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		t.Fatalf("auto-composed local JPEG missing or invalid: path=%s info=%v err=%v", result.OutputPath, info, err)
	}
	published, err := os.ReadFile(result.OutputPath)
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := os.ReadFile(filepath.Join(sessionDir, "rendered.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(published, rendered) {
		t.Fatal("published local JPEG differs from the finalized auto-composed render")
	}
}
