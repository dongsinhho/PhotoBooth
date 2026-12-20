package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
	fakecamera "github.com/dongsinhho/PhotoBooth/internal/booth/camera/fake"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
)

func TestResolveStationProfileObservesCameraLegacyFrameAndLocalStorage(t *testing.T) {
	root := t.TempDir()
	cfg := stationconfig.Defaults()
	cfg.Camera.Provider = "fake"
	cfg.Camera.Width, cfg.Camera.Height, cfg.Camera.FPS = 640, 480, 15
	cfg.Frame.ConfigPath = filepath.Join(root, "frame.json")
	cfg.Storage.SessionsDir = filepath.Join(root, "sessions")
	cfg.Storage.OutputDir = filepath.Join(root, "output")
	if err := os.MkdirAll(cfg.Storage.SessionsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cfg.Storage.OutputDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg.Frame.ConfigPath, embeddedSampleFrame, 0o600); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(root, "store-config-v1.json")
	factory := func() camera.Provider { return fakecamera.New() }

	got := resolveStationProfile(context.Background(), cfg, configPath, false, factory)
	if !got.Ready {
		t.Fatalf("profile should be ready, problems: %v", got.Problems)
	}
	if !got.Resolved.UsingLegacyFrame || got.Resolved.Frame.SlotCount != cfg.Capture.Shots {
		t.Fatalf("legacy frame not resolved: %+v", got.Resolved.Frame)
	}
	if got.Resolved.PaymentRequired || got.Resolved.CloudExportEnabled || got.Resolved.PrinterExportEnabled {
		t.Fatalf("unexpected effective optional modules: %+v", got.Resolved)
	}
}

func TestResolveStationProfileRejectsMissingLegacyFrame(t *testing.T) {
	root := t.TempDir()
	cfg := stationconfig.Defaults()
	cfg.Camera.Provider = "fake"
	cfg.Camera.Width, cfg.Camera.Height = 640, 480
	cfg.Frame.ConfigPath = filepath.Join(root, "missing-frame.json")
	cfg.Storage.SessionsDir = filepath.Join(root, "sessions")
	cfg.Storage.OutputDir = filepath.Join(root, "output")
	_ = os.MkdirAll(cfg.Storage.SessionsDir, 0o700)
	_ = os.MkdirAll(cfg.Storage.OutputDir, 0o700)

	got := resolveStationProfile(context.Background(), cfg, filepath.Join(root, "store-config-v1.json"), false,
		func() camera.Provider { return fakecamera.New() })
	if got.Ready {
		t.Fatal("profile with missing legacy frame must not be ready")
	}
	if !strings.Contains(strings.Join(got.Problems, "\n"), "verified legacy frame") {
		t.Fatalf("missing actionable frame problem: %v", got.Problems)
	}
}

func TestResolveStationProfileDemoUsesSyntheticCameraCapabilities(t *testing.T) {
	root := t.TempDir()
	cfg := stationconfig.Defaults()
	cfg.Camera.Provider = "windowsmf"
	cfg.Camera.Width, cfg.Camera.Height = 1280, 720
	cfg.Frame.ConfigPath = filepath.Join(root, "frame.json")
	cfg.Storage.SessionsDir = filepath.Join(root, "sessions")
	cfg.Storage.OutputDir = filepath.Join(root, "output")
	_ = os.MkdirAll(cfg.Storage.SessionsDir, 0o700)
	_ = os.MkdirAll(cfg.Storage.OutputDir, 0o700)
	if err := os.WriteFile(cfg.Frame.ConfigPath, embeddedSampleFrame, 0o600); err != nil {
		t.Fatal(err)
	}
	got := resolveStationProfile(context.Background(), cfg, filepath.Join(root, "store-config-v1.json"), true, nil)
	if !got.Ready {
		t.Fatalf("demo profile should resolve against synthetic camera: %v", got.Problems)
	}
	if got.Resolved.Frame.SlotCount != cfg.Capture.Shots {
		t.Fatalf("demo frame slots = %d, want %d", got.Resolved.Frame.SlotCount, cfg.Capture.Shots)
	}
}
