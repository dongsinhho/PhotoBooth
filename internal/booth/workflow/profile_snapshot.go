package workflow

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"

	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func BuildModularProfileSnapshot(cfg stationconfig.StoreConfig, readiness ProfileReadiness) (*session.ModularProfileSnapshot, error) {
	if !readiness.Ready {
		return nil, fmt.Errorf("cannot snapshot a station profile that is not ready: %v", readiness.Problems)
	}
	resolved, observed := readiness.Resolved, readiness.Observed
	duration, err := cfg.SessionDuration()
	if err != nil {
		return nil, err
	}
	snapshot := &session.ModularProfileSnapshot{
		SchemaVersion: session.ModularProfileSchemaVersion,
		Modules: session.ModuleSettingsSnapshot{
			Payment:       session.ModulePolicySnapshot{Enabled: cfg.Modules.Payment.Enabled, Locked: cfg.Modules.Payment.Locked},
			PhotoSession:  session.ModulePolicySnapshot{Enabled: cfg.Modules.PhotoSession.Enabled, Locked: cfg.Modules.PhotoSession.Locked},
			OutputEditing: session.ModulePolicySnapshot{Enabled: cfg.Modules.OutputEditing.Enabled, Locked: cfg.Modules.OutputEditing.Locked},
			SaveExport:    session.ModulePolicySnapshot{Enabled: cfg.Modules.SaveExport.Enabled, Locked: cfg.Modules.SaveExport.Locked},
		},
		PhotoSession: session.PhotoSessionSnapshot{
			DurationNanoseconds: int64(duration), StillPhotoQuota: cfg.Capture.Shots,
			TriggerSources:        append([]string(nil), resolved.TriggerSources...),
			VideoRecordingEnabled: resolved.VideoRecordingEnabled,
		},
		Camera: session.CameraProfileSnapshot{
			Provider: observed.CameraProvider, Device: cfg.Camera.Device,
			Width: cfg.Camera.Width, Height: cfg.Camera.Height, FPS: cfg.Camera.FPS,
			StillCaptureAvailable: observed.Camera.StillCapture, PreviewAvailable: observed.Camera.Preview,
		},
		Frames: session.FrameSelectionSnapshot{UsingLegacyFrame: resolved.UsingLegacyFrame},
		Editing: session.EditingProfileSnapshot{
			DefaultFilterPreset:  resolved.FilterPreset,
			AllowedFilterPresets: append([]string(nil), cfg.Frame.AllowedFilterPresets...),
			SupportedFilters:     append([]string(nil), observed.SupportedFilters...),
		},
		Payment: session.PaymentProfileSnapshot{
			Enabled: cfg.Modules.Payment.Enabled, Required: resolved.PaymentRequired,
			Mode: cfg.Payment.Mode, VerifierProvider: cfg.Payment.Verifier.Provider,
			VerifierEndpointRef: cfg.Payment.Verifier.EndpointRef,
		},
		SaveExport: session.SaveExportProfileSnapshot{
			SessionsRoot: cfg.Storage.SessionsDir, LocalOutputRoot: cfg.Storage.OutputDir,
			LocalEnabled: cfg.Export.Local.Enabled, CloudEnabled: resolved.CloudExportEnabled,
			CloudProvider: cfg.Export.Cloud.Provider, CloudTargetRef: cfg.Export.Cloud.TargetRef,
			PrinterEnabled: resolved.PrinterExportEnabled, PrinterSettingsEnabled: cfg.Printer.Enabled,
			PrinterFlipVertical: cfg.Printer.Transform.FlipVertical, PrinterQueue: cfg.Printer.QueueName,
			PrinterMediaForm: cfg.Printer.MediaForm, PrinterOrientation: cfg.Printer.Orientation,
			MediaDeliveryMode: cfg.MediaDelivery.Mode,
		},
	}
	countdown, err := cfg.CountdownDuration()
	if err != nil {
		return nil, err
	}
	interval, err := cfg.IntervalDuration()
	if err != nil {
		return nil, err
	}
	snapshot.PhotoSession.CountdownNanoseconds = int64(countdown)
	snapshot.PhotoSession.IntervalNanoseconds = int64(interval)

	if resolved.UsingLegacyFrame {
		hash, err := hashDefinitionFile(resolved.Frame.FramePath)
		if err != nil {
			return nil, fmt.Errorf("hash legacy frame definition: %w", err)
		}
		snapshot.Frames.AllowedPackages = nil
		snapshot.Frames.DefaultPackageID = ""
		snapshot.Frames.LegacyDefinitionSHA256 = hash
		snapshot.Frames.LegacySlotCount = resolved.Frame.SlotCount
	} else {
		snapshot.Frames.DefaultPackageID = cfg.Frame.DefaultPackage
		installed := make(map[string]FrameCapability, len(observed.InstalledFrames))
		for _, item := range observed.InstalledFrames {
			installed[item.PackageID] = item
		}
		for _, id := range cfg.Frame.AllowedPackages {
			item, ok := installed[id]
			if !ok {
				return nil, fmt.Errorf("allowlisted frame package %q disappeared while creating profile snapshot", id)
			}
			hash, err := hashDefinitionFile(item.FramePath)
			if err != nil {
				return nil, fmt.Errorf("hash frame package %q definition: %w", id, err)
			}
			frame := session.FramePackageSnapshot{
				PackageID: item.PackageID, Version: item.Version, DefinitionPath: item.FramePath, OverlayPath: item.OverlayPath,
				AssetFile:        fmt.Sprintf("frame-package-%03d.json", len(snapshot.Frames.AllowedPackages)),
				DefinitionSHA256: hash, SlotCount: item.SlotCount,
			}
			if item.OverlayPath != "" {
				frame.OverlayAssetFile = fmt.Sprintf("frame-package-%03d-overlay.png", len(snapshot.Frames.AllowedPackages))
				frame.OverlaySHA256, err = hashBoundedOverlayFile(item.OverlayPath)
				if err != nil {
					return nil, fmt.Errorf("hash frame package %q overlay: %w", id, err)
				}
			}
			snapshot.Frames.AllowedPackages = append(snapshot.Frames.AllowedPackages, frame)
		}
	}
	if err := session.ValidateModularProfileSnapshot(snapshot, cfg.Capture.Shots); err != nil {
		return nil, err
	}
	return snapshot, nil
}

func hashBoundedOverlayFile(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 4<<20 {
		return "", fmt.Errorf("overlay must be a bounded regular file no larger than 4 MiB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(data) == 0 || len(data) > 4<<20 {
		return "", fmt.Errorf("overlay size is outside the supported limit")
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func hashDefinitionFile(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 1<<20 {
		return "", fmt.Errorf("definition must be a regular file no larger than 1 MiB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(data) == 0 || len(data) > 1<<20 {
		return "", fmt.Errorf("definition size is outside the supported limit")
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
