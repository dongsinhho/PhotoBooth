package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/framepackage"
	"github.com/dongsinhho/PhotoBooth/internal/booth/output"
	"github.com/dongsinhho/PhotoBooth/internal/booth/render"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
	"github.com/dongsinhho/PhotoBooth/internal/booth/workflow"
)

type failingEditingOutput struct{}

func (failingEditingOutput) Dispatch(context.Context, output.Job) (output.DispatchResult, error) {
	return output.DispatchResult{}, errors.New("injected local output failure")
}

// TestCustomerEditingFlowWithSecondaryFrameAndCrashRecovery exercises the
// customer-facing Wails API boundary with real immutable frame packages. The
// default frame has three slots while the allowed secondary frame has two.
func TestCustomerEditingFlowWithSecondaryFrameAndCrashRecovery(t *testing.T) {
	testCustomerEditingFlow(t, 3, "")
}

func TestPartialTimedEditingFlowWithSecondaryFrameAndCrashRecovery(t *testing.T) {
	testCustomerEditingFlow(t, 2, "")
}

func TestPartialTimedEditingOutputRetryAfterRestart(t *testing.T) {
	testCustomerEditingFlow(t, 2, "restart")
}

func TestPartialTimedEditingOutputRetrySameSession(t *testing.T) {
	testCustomerEditingFlow(t, 2, "same")
}

func TestSingleCaptureRepeatedAcrossFrameAfterRecovery(t *testing.T) {
	testCustomerEditingFlow(t, 1, "")
}

func testCustomerEditingFlow(t *testing.T, wantCaptures int, retryOutput string) {
	t.Helper()
	dataDir := strings.TrimSpace(os.Getenv("PHOTOBOOTH_ACCEPTANCE_DATA_DIR"))
	if dataDir == "" {
		dataDir = t.TempDir()
	} else {
		if err := os.RemoveAll(dataDir); err != nil {
			t.Fatalf("reset explicit acceptance data directory: %v", err)
		}
		if err := os.MkdirAll(dataDir, 0o700); err != nil {
			t.Fatalf("create explicit acceptance data directory: %v", err)
		}
	}
	operator := NewApp()
	operator.playerDataDir = dataDir
	settings, err := operator.GetPlayerSettings()
	if err != nil {
		t.Fatalf("initialize station settings: %v", err)
	}

	frameBytes, err := os.ReadFile(settings.FramePath)
	if err != nil {
		t.Fatalf("read default frame: %v", err)
	}
	var definition map[string]any
	if err := json.Unmarshal(frameBytes, &definition); err != nil {
		t.Fatalf("decode default frame: %v", err)
	}
	slots, ok := definition["slots"].([]any)
	if !ok || len(slots) != 3 {
		t.Fatalf("default fixture must have three slots, got %#v", definition["slots"])
	}
	twoSlotDefinition := make(map[string]any, len(definition))
	for key, value := range definition {
		twoSlotDefinition[key] = value
	}
	twoSlotDefinition["slots"] = slots[:2]
	twoSlotBytes, err := json.MarshalIndent(twoSlotDefinition, "", "  ")
	if err != nil {
		t.Fatalf("encode secondary frame: %v", err)
	}
	twoSlotPath := filepath.Join(dataDir, "two-slot-frame.json")
	if err := os.WriteFile(twoSlotPath, twoSlotBytes, 0o600); err != nil {
		t.Fatalf("write secondary frame: %v", err)
	}

	for _, fixture := range []struct {
		id, name, framePath string
	}{
		{id: "three-photo-frame", name: "Three photo default", framePath: settings.FramePath},
		{id: "two-photo-frame", name: "Two photo alternative", framePath: twoSlotPath},
	} {
		archivePath := filepath.Join(dataDir, fixture.id+framepackage.ArchiveExtension)
		if _, err := framepackage.CreatePackage(context.Background(), framepackage.CreateOptions{
			FramePath: fixture.framePath, OutputPath: archivePath,
			PackageID: fixture.id, PackageVersion: "1.0.0",
			Name: fixture.name, Description: "Customer editing integration fixture",
			Author: "PhotoBooth test", License: "CC0-1.0",
		}); err != nil {
			t.Fatalf("create %s package: %v", fixture.id, err)
		}
		if _, err := operator.InstallFramePackage(archivePath); err != nil {
			t.Fatalf("install %s package through Wails API: %v", fixture.id, err)
		}
	}

	cfg, err := stationconfig.Load(settings.ConfigPath)
	if err != nil {
		t.Fatalf("load station config: %v", err)
	}
	cfg.Frame.AllowedPackages = []string{"three-photo-frame", "two-photo-frame"}
	cfg.Frame.DefaultPackage = "three-photo-frame"
	if err := stationconfig.Save(settings.ConfigPath, cfg); err != nil {
		t.Fatalf("save frame allowlist: %v", err)
	}

	// Recreate the app as a process restart would: only the durable station
	// config and session files survive; in-memory customer state is gone.
	customer := NewApp()
	customer.playerDataDir = dataDir
	loadedSettings, err := customer.GetPlayerSettings()
	if err != nil {
		t.Fatalf("reload station settings: %v", err)
	}
	if loadedSettings.ShotCount != 3 {
		t.Fatalf("default still-photo quota=%d, want 3", loadedSettings.ShotCount)
	}
	started, err := customer.StartDemoPhotoSession()
	if err != nil {
		t.Fatalf("StartDemoPhotoSession: %v", err)
	}
	driveTimedPhotoSessionCount(t, customer, started, wantCaptures)

	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		state := customer.CurrentPhotoSession()
		if state.State == string(session.Editing) {
			break
		}
		if state.State == string(session.Failed) || state.State == string(session.Cancelled) || state.State == string(session.TimedOut) {
			t.Fatalf("demo capture did not reach Editing: %+v", state)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if state := customer.CurrentPhotoSession(); state.State != string(session.Editing) {
		t.Fatalf("demo capture timed out before Editing: %+v", state)
	}

	sessionDir := filepath.Join(customer.workDir, started.ID)
	assertNoPublishedPhoto := func(stage string) {
		t.Helper()
		if _, err := os.Stat(filepath.Join(sessionDir, "rendered.jpg")); !os.IsNotExist(err) {
			t.Fatalf("%s: final render must not exist before customer confirmation; stat err=%v", stage, err)
		}
		entries, err := os.ReadDir(customer.outputDir)
		if err != nil {
			t.Fatalf("%s: inspect local output root: %v", stage, err)
		}
		if len(entries) != 0 {
			t.Fatalf("%s: local output must remain empty before confirmation, found %d entries", stage, len(entries))
		}
	}
	assertNoPublishedPhoto("after capture")
	options, err := customer.GetPhotoSessionEditingOptions(started.ID)
	if err != nil {
		t.Fatalf("GetPhotoSessionEditingOptions: %v", err)
	}
	wantDefault := "three-photo-frame"
	if wantCaptures == 2 {
		wantDefault = "two-photo-frame"
	}
	if len(options.Captures) != wantCaptures || len(options.Frames) != 2 || options.DefaultFrameID != wantDefault {
		t.Fatalf("unexpected customer editing catalog: %+v", options)
	}
	frameByID := make(map[string]PhotoEditFrameOption, len(options.Frames))
	for _, frame := range options.Frames {
		frameByID[frame.ID] = frame
	}
	defaultFrame, hasDefault := frameByID["three-photo-frame"]
	secondaryFrame, hasSecondary := frameByID["two-photo-frame"]
	if !hasDefault || !hasSecondary || defaultFrame.SlotCount != 3 || secondaryFrame.SlotCount != 2 {
		t.Fatalf("allowlisted frame slot counts were not preserved: %+v", options.Frames)
	}

	// Simulate a crash after capture but before customer confirmation.
	recovered := NewApp()
	recovered.playerDataDir = dataDir
	if _, err := recovered.GetPlayerSettings(); err != nil {
		t.Fatalf("initialize restarted app: %v", err)
	}
	restored, err := recovered.ContinueRecoveredPhotoEditing(started.ID)
	if err != nil {
		t.Fatalf("ContinueRecoveredPhotoEditing: %v", err)
	}
	if restored.State != string(session.Editing) || restored.Captured != wantCaptures || len(restored.CapturePreviews) != wantCaptures {
		t.Fatalf("recovered customer editing state is incomplete: %+v", restored)
	}
	recoveredOptions, err := recovered.GetPhotoSessionEditingOptions(restored.ID)
	if err != nil {
		t.Fatalf("GetPhotoSessionEditingOptions after recovery: %v", err)
	}
	if len(recoveredOptions.Frames) != 2 || recoveredOptions.Frames[1].SlotCount != 2 {
		t.Fatalf("recovery lost the secondary frame allowlist: %+v", recoveredOptions.Frames)
	}
	assertNoPublishedPhoto("after editing recovery")

	recipe := PhotoEditRecipeRequest{
		SchemaVersion:         session.EditRecipeSchemaVersion,
		SelectedCaptureIDs:    []string{"capture-01.jpg", fmt.Sprintf("capture-%02d.jpg", wantCaptures)},
		FramePackageID:        secondaryFrame.ID,
		FramePackageVersion:   secondaryFrame.Version,
		FrameAssetFile:        secondaryFrame.AssetFile,
		FrameDefinitionSHA256: secondaryFrame.DefinitionSHA256,
		FrameSlotCount:        secondaryFrame.SlotCount,
	}
	if wantCaptures == 2 {
		duplicate := recipe
		duplicate.SelectedCaptureIDs = []string{"capture-01.jpg", "capture-01.jpg"}
		if _, err := recovered.PreviewPhotoSessionEdit(restored.ID, duplicate); err == nil {
			t.Fatal("repeated capture accepted despite a compatible frame")
		}
	}
	preview, err := recovered.PreviewPhotoSessionEdit(restored.ID, recipe)
	if err != nil {
		t.Fatalf("PreviewPhotoSessionEdit for two-slot secondary frame: %v", err)
	}
	if preview.DataURL == "" || preview.Width != secondaryFrame.CanvasWidth || preview.Height != secondaryFrame.CanvasHeight {
		t.Fatalf("secondary frame preview is incomplete or has wrong dimensions: preview=%+v frame=%+v", preview, secondaryFrame)
	}
	assertNoPublishedPhoto("after non-mutating preview")
	if os.Getenv("PHOTOBOOTH_LEAVE_EDITING_PENDING") == "1" {
		t.Logf("left recoverable editing_pending fixture at %s", dataDir)
		return
	}

	var final PlayerSession
	if retryOutput != "" {
		result, dispatchErr := workflow.FinalizeSessionEdit(context.Background(), customer.workDir, started.ID, recipe.domainRecipe(), render.New(), failingEditingOutput{})
		if dispatchErr == nil || result.RenderedPath == "" {
			t.Fatalf("expected rendered session with injected output failure: result=%+v err=%v", result, dispatchErr)
		}
		before, readErr := os.ReadFile(result.RenderedPath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if retryOutput == "restart" {
			restarted := NewApp()
			restarted.playerDataDir = dataDir
			if _, err := restarted.GetPlayerSettings(); err != nil {
				t.Fatal(err)
			}
			final, err = restarted.RetryRecoveredPhotoOutput(started.ID)
		} else {
			recovered.mu.Lock()
			recovered.player.State = string(session.Failed)
			recovered.player.RenderedPath = result.RenderedPath
			recovered.mu.Unlock()
			final, err = recovered.RetryPhotoOutput(restored.ID)
		}
		after, readErr := os.ReadFile(result.RenderedPath)
		if readErr != nil || !bytes.Equal(before, after) {
			t.Fatalf("retry changed rendered image: %v", readErr)
		}
	} else {
		final, err = recovered.ConfirmPhotoSessionEdit(restored.ID, recipe)
	}
	if err != nil {
		t.Fatalf("ConfirmPhotoSessionEdit: %v", err)
	}
	if final.State != string(session.Completed) || final.OutputPath == "" || final.Captured != wantCaptures {
		t.Fatalf("confirmed editing session did not complete local output: %+v", final)
	}
	if info, err := os.Stat(final.OutputPath); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		t.Fatalf("confirmed local output is missing: path=%s info=%v err=%v", final.OutputPath, info, err)
	}
	manifest, err := session.ReadManifest(sessionDir)
	if err != nil {
		t.Fatalf("read finalized manifest: %v", err)
	}
	if manifest.EditRecipe == nil || manifest.EditRecipe.FramePackageID != secondaryFrame.ID ||
		manifest.EditRecipe.FrameSlotCount != 2 || len(manifest.EditRecipe.SelectedCaptureIDs) != 2 {
		t.Fatalf("finalized manifest does not preserve the confirmed two-slot recipe: %+v", manifest.EditRecipe)
	}
	renderedBytes, err := os.ReadFile(filepath.Join(sessionDir, "rendered.jpg"))
	if err != nil {
		t.Fatalf("confirmed final render is missing: %v", err)
	}
	previewBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(preview.DataURL, "data:image/jpeg;base64,"))
	if err != nil {
		t.Fatalf("decode customer preview: %v", err)
	}
	if !bytes.Equal(previewBytes, renderedBytes) {
		t.Fatal("customer preview JPEG does not byte-match the confirmed final render")
	}
	if manifest.Phase != session.PhaseOutputFinalized {
		t.Fatalf("manifest phase=%q, want output finalized", manifest.Phase)
	}
	if manifest.ExpectedShots != 3 || manifest.CompletedShots != wantCaptures {
		t.Fatalf("finalized manifest changed quota or capture count: %+v", manifest)
	}
	scan, err := session.InspectRecoveryRoot(customer.workDir)
	if err != nil {
		t.Fatalf("inspect finalized recovery: %v", err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != session.RecoveryFinalized {
		t.Fatalf("finalized session was not classified safely: %+v", scan.Items)
	}
	if len(final.CapturePreviews) != wantCaptures {
		t.Fatalf("original capture previews were not preserved: %d", len(final.CapturePreviews))
	}
	if final.Message == "" {
		t.Fatal("final customer status message must be populated")
	}
}
