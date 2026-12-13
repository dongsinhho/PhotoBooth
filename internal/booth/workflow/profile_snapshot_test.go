package workflow

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func TestBuildModularProfileSnapshotCapturesVerifiedLegacyFrameAndPolicy(t *testing.T) {
	root := t.TempDir()
	cfg := stationconfig.Defaults()
	cfg.Frame.ConfigPath = filepath.Join(root, "frame.json")
	cfg.Storage.SessionsDir = filepath.Join(root, "sessions")
	cfg.Storage.OutputDir = filepath.Join(root, "output")
	for _, path := range []string{cfg.Storage.SessionsDir, cfg.Storage.OutputDir} {
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(cfg.Frame.ConfigPath, []byte("{\"schema_version\":1}"), 0o600); err != nil {
		t.Fatal(err)
	}
	readiness := ProfileReadiness{
		Ready:    true,
		Resolved: ResolvedProfile{UsingLegacyFrame: true, Frame: FrameCapability{FramePath: cfg.Frame.ConfigPath, SlotCount: cfg.Capture.Shots}, TriggerSources: []string{"touch", "mouse"}},
		Observed: ProfileCapabilities{CameraProvider: "fake", Camera: camera.Capabilities{StillCapture: true}, LegacyFrameReady: true, LegacyFrameSlotCount: cfg.Capture.Shots},
	}
	snapshot, err := BuildModularProfileSnapshot(cfg, readiness)
	if err != nil {
		t.Fatalf("build profile snapshot: %v", err)
	}
	data, err := os.ReadFile(cfg.Frame.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if snapshot.Frames.LegacyDefinitionSHA256 != hex.EncodeToString(sum[:]) {
		t.Fatal("legacy frame digest does not match the verified definition")
	}
	if snapshot.PhotoSession.StillPhotoQuota != cfg.Capture.Shots ||
		snapshot.PhotoSession.DurationNanoseconds != int64(60*time.Second) ||
		snapshot.SaveExport.SessionsRoot != cfg.Storage.SessionsDir ||
		snapshot.SaveExport.LocalOutputRoot != cfg.Storage.OutputDir {
		t.Fatalf("profile snapshot omitted configured session policy: %+v", snapshot)
	}
}

func TestBuildModularProfileSnapshotPreservesSecondaryFrameSlotCount(t *testing.T) {
	root := t.TempDir()
	cfg := stationconfig.Defaults()
	cfg.Frame.ConfigPath = filepath.Join(root, "default.json")
	cfg.Frame.AllowedPackages = []string{"strip-classic", "grid-five"}
	cfg.Frame.DefaultPackage = "strip-classic"
	cfg.Storage.SessionsDir = filepath.Join(root, "sessions")
	cfg.Storage.OutputDir = filepath.Join(root, "output")
	for _, path := range []string{cfg.Storage.SessionsDir, cfg.Storage.OutputDir} {
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	defaultPath := filepath.Join(root, "strip.json")
	secondaryPath := filepath.Join(root, "grid.json")
	for _, path := range []string{defaultPath, secondaryPath} {
		if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	readiness := ProfileReadiness{
		Ready:    true,
		Resolved: ResolvedProfile{Frame: FrameCapability{PackageID: "strip-classic", Version: "1.0.0", FramePath: defaultPath, SlotCount: 3}, TriggerSources: []string{"touch"}},
		Observed: ProfileCapabilities{CameraProvider: "fake", Camera: camera.Capabilities{StillCapture: true}, InstalledFrames: []FrameCapability{
			{PackageID: "strip-classic", Version: "1.0.0", FramePath: defaultPath, SlotCount: 3},
			{PackageID: "grid-five", Version: "2.0.0", FramePath: secondaryPath, SlotCount: 5},
		}},
	}
	snapshot, err := BuildModularProfileSnapshot(cfg, readiness)
	if err != nil {
		t.Fatalf("build managed frame profile snapshot: %v", err)
	}
	if len(snapshot.Frames.AllowedPackages) != 2 || snapshot.Frames.AllowedPackages[1].SlotCount != 5 {
		t.Fatalf("secondary frame slot count was not retained: %+v", snapshot.Frames)
	}
}

func TestNewSessionManifestUsesVersion4ForModularProfileSnapshot(t *testing.T) {
	root := t.TempDir()
	framePath := filepath.Join(root, "frame.json")
	frameBytes := []byte("{\"schema_version\":1}")
	if err := os.WriteFile(framePath, frameBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := Config{
		SessionID:       "0123456789abcdef0123456789abcdef",
		FrameConfigPath: framePath, CaptureCount: 3,
		Countdown: 3 * time.Second, Interval: time.Second,
		CaptureWidth: 1280, CaptureHeight: 720, ConfigSchemaVersion: 3,
		CameraProvider: "fake", CameraFPS: 30,
		MediaDeliveryMode: "local", PaymentMode: "not_required",
		ProfileSnapshot: &session.ModularProfileSnapshot{
			SchemaVersion: session.ModularProfileSchemaVersion,
			PhotoSession:  session.PhotoSessionSnapshot{DurationNanoseconds: int64(60 * time.Second), StillPhotoQuota: 3, TriggerSources: []string{"touch"}},
			Camera:        session.CameraProfileSnapshot{Provider: "fake", Width: 1280, Height: 720, FPS: 30, StillCaptureAvailable: true},
			Frames: session.FrameSelectionSnapshot{UsingLegacyFrame: true, LegacySlotCount: 3, LegacyDefinitionSHA256: func() string {
				sum := sha256.Sum256(frameBytes)
				return hex.EncodeToString(sum[:])
			}()},
			Payment:    session.PaymentProfileSnapshot{Mode: "not_required"},
			SaveExport: session.SaveExportProfileSnapshot{SessionsRoot: filepath.Join(root, "sessions"), LocalOutputRoot: filepath.Join(root, "output"), LocalEnabled: true, MediaDeliveryMode: "local"},
		},
	}
	manifest, err := NewSessionManifestFromFrameBytes(cfg, frameBytes)
	if err != nil {
		t.Fatalf("build session manifest: %v", err)
	}
	if manifest.Version != session.ModularManifestVersion || manifest.ProfileSnapshot == nil {
		t.Fatalf("expected version-4 manifest with profile snapshot, got version %d", manifest.Version)
	}
}
