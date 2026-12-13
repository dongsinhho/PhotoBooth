package workflow

import (
	"path/filepath"
	"strings"
	"testing"

	fake "github.com/dongsinhho/PhotoBooth/internal/booth/camera/fake"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func TestDefaultEditRecipeSelectsExactSlotCountForPartialTimedSession(t *testing.T) {
	root := t.TempDir()
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultDigest := writeEditingFrame(t, defaultPath, 320, 480, 3)
	secondaryDigest := writeEditingFrame(t, secondaryPath, 420, 300, 2)
	_, cfg, workDir, outputDir := newTestRunner(t, fake.New(), defaultPath, nil)
	profile := modularEditingProfile(workDir, outputDir, defaultPath, secondaryPath, defaultDigest, secondaryDigest)
	manifest := session.Manifest{ExpectedShots: 3, ProfileSnapshot: profile}
	captures := []string{
		filepath.Join(root, "session", "captures", "capture-01.jpg"),
		filepath.Join(root, "session", "captures", "capture-02.jpg"),
	}
	recipe, err := defaultEditRecipe(manifest, captures)
	if err != nil {
		t.Fatalf("defaultEditRecipe: %v", err)
	}
	if recipe.FramePackageID != "secondary" || recipe.FrameSlotCount != 2 || len(recipe.SelectedCaptureIDs) != 2 {
		t.Fatalf("partial timed recipe=%+v, want exact two-slot secondary frame", recipe)
	}
	_ = cfg
}

func TestDefaultEditRecipeSelectsLegacyFrameSlotsFromLargerCaptureSet(t *testing.T) {
	profile := &session.ModularProfileSnapshot{Frames: session.FrameSelectionSnapshot{
		UsingLegacyFrame: true, LegacyDefinitionSHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", LegacySlotCount: 3,
	}}
	manifest := session.Manifest{ExpectedShots: 5, FrameConfigSHA256: profile.Frames.LegacyDefinitionSHA256, ProfileSnapshot: profile}
	captures := []string{
		filepath.Join("session", "captures", "capture-01.jpg"),
		filepath.Join("session", "captures", "capture-02.jpg"),
		filepath.Join("session", "captures", "capture-03.jpg"),
		filepath.Join("session", "captures", "capture-04.jpg"),
		filepath.Join("session", "captures", "capture-05.jpg"),
	}
	recipe, err := defaultEditRecipe(manifest, captures)
	if err != nil {
		t.Fatal(err)
	}
	if len(recipe.SelectedCaptureIDs) != 3 || recipe.FrameSlotCount != 3 || !strings.HasSuffix(recipe.SelectedCaptureIDs[2], "03.jpg") {
		t.Fatalf("legacy recipe=%+v, want first three of five captures", recipe)
	}
}
