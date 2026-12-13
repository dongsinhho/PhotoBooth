package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
	fakecamera "github.com/dongsinhho/PhotoBooth/internal/booth/camera/fake"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/framepackage"
	"github.com/dongsinhho/PhotoBooth/internal/booth/render"
	"github.com/dongsinhho/PhotoBooth/internal/booth/workflow"
)

// observeProfileCapabilities gathers current runtime facts without starting a
// customer session. Camera Open/Close is a bounded preflight probe; the runner
// opens its own provider instance for the actual capture lifecycle.
func observeProfileCapabilities(
	ctx context.Context,
	cfg stationconfig.StoreConfig,
	configPath string,
	demo bool,
	providerFactory func() camera.Provider,
) (workflow.ProfileCapabilities, error) {
	var observed workflow.ProfileCapabilities
	if ctx == nil {
		return observed, errors.New("profile observation context is required")
	}
	if err := ctx.Err(); err != nil {
		return observed, err
	}

	providerName := strings.TrimSpace(cfg.Camera.Provider)
	if demo {
		providerName = "fake"
		if providerFactory == nil {
			providerFactory = func() camera.Provider { return fakecamera.New() }
		}
	} else if providerFactory == nil {
		providerFactory = func() camera.Provider { return newConfiguredCameraProvider(cfg, nil) }
	}
	provider := providerFactory()
	if provider == nil {
		return observed, errors.New("camera provider factory returned nil")
	}
	probeCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	if err := provider.Open(probeCtx); err != nil {
		_ = provider.Close()
		return observed, fmt.Errorf("camera preflight open failed: %w", err)
	}
	info := provider.Info()
	closeErr := provider.Close()
	if closeErr != nil {
		return observed, fmt.Errorf("camera preflight close failed: %w", closeErr)
	}
	observed.CameraProvider = providerName
	observed.Camera = info.Capabilities

	// The current customer UI uses pointer input for both touch screens and
	// mouse devices. Only configured sources are later retained by ResolveProfile.
	observed.AvailableTriggers = []string{"touch", "mouse"}

	renderer := render.New()
	if len(cfg.Frame.AllowedPackages) == 0 {
		slots, err := renderer.SlotCount(ctx, cfg.Frame.ConfigPath)
		if err == nil && slots > 0 {
			if info, statErr := os.Stat(cfg.Frame.ConfigPath); statErr == nil && info.Mode().IsRegular() {
				observed.LegacyFrameReady = true
				observed.LegacyFrameSlotCount = slots
			}
		}
	} else {
		manager := framepackage.NewManager(filepath.Join(filepath.Dir(configPath), "frames"))
		installed, err := manager.List(ctx)
		if err != nil {
			return observed, fmt.Errorf("inspect installed frame packages: %w", err)
		}
		for _, item := range installed {
			observed.InstalledFrames = append(observed.InstalledFrames, workflow.FrameCapability{
				PackageID: item.PackageID, Version: item.PackageVersion,
				FramePath: item.FramePath, OverlayPath: item.OverlayPath, SlotCount: item.SlotCount,
			})
		}
	}

	// Expose only deterministic built-in presets implemented by the Go renderer.
	observed.SupportedFilters = render.SupportedFilterIDs()

	for _, path := range []string{cfg.Storage.SessionsDir, cfg.Storage.OutputDir} {
		if err := stationconfig.ValidateLocalStoragePath(path); err != nil {
			return observed, fmt.Errorf("local storage path is not ready: %w", err)
		}
		if err := inspectStorageRoot(path); err != nil {
			return observed, fmt.Errorf("local storage directory %q is not ready: %w", path, err)
		}
	}
	observed.LocalStorageReady = true

	// These integrations are not currently implemented. Keep the observation
	// false rather than treating configuration alone as proof of capability.
	observed.CloudExportReady = false
	observed.PrinterExportReady = false
	observed.PaymentVerifierReady = false
	observed.VideoRecordingReady = false
	return observed, nil
}

func resolveStationProfile(
	ctx context.Context,
	cfg stationconfig.StoreConfig,
	configPath string,
	demo bool,
	providerFactory func() camera.Provider,
) workflow.ProfileReadiness {
	effective := cfg
	if demo {
		effective.Camera.Provider = "fake"
		effective.Camera.Device = ""
		effective.Camera.Width = 640
		effective.Camera.Height = 480
		effective.Camera.FPS = 30
	}
	observed, err := observeProfileCapabilities(ctx, effective, configPath, demo, providerFactory)
	if err != nil {
		return workflow.ProfileReadiness{Problems: []string{err.Error()}}
	}
	return workflow.ResolveProfile(effective, observed)
}

func inspectStorageRoot(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("path is not a directory")
	}
	return nil
}
