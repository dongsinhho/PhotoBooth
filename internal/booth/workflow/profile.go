package workflow

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
)

// FrameCapability is observed metadata for an installed frame package that has
// already passed framepackage.Manager verification.
type FrameCapability struct {
	PackageID   string
	Version     string
	FramePath   string
	OverlayPath string
	SlotCount   int
}

// ProfileCapabilities contains runtime facts observed by the caller. Resolving
// a profile performs no I/O and never opens devices or calls providers.
type ProfileCapabilities struct {
	CameraProvider       string
	Camera               camera.Capabilities
	AvailableTriggers    []string
	LegacyFrameReady     bool
	LegacyFrameSlotCount int
	InstalledFrames      []FrameCapability
	SupportedFilters     []string
	LocalStorageReady    bool
	CloudExportReady     bool
	PrinterExportReady   bool
	PaymentVerifierReady bool
	VideoRecordingReady  bool
}

// ResolvedProfile is the effective, read-only policy for one prospective
// session. Customer-choice flags are derived from module lock settings.
type ResolvedProfile struct {
	Modules                 stationconfig.ModuleSettingsSet
	SessionDuration         time.Duration
	StillPhotoQuota         int
	TriggerSources          []string
	Frame                   FrameCapability
	UsingLegacyFrame        bool
	FilterPreset            string
	CustomerCanChooseFrame  bool
	CustomerCanChooseFilter bool
	PaymentRequired         bool
	CloudExportEnabled      bool
	PrinterExportEnabled    bool
	VideoRecordingEnabled   bool
}

type ProfileReadiness struct {
	Ready    bool
	Resolved ResolvedProfile
	Observed ProfileCapabilities
	Problems []string
}

// ResolveProfile validates the persisted policy against observed runtime
// capabilities. An empty frame allowlist is never interpreted as wildcard:
// legacy frame config is accepted only when the caller independently verified
// that exact configured frame file and its definition.
func ResolveProfile(cfg stationconfig.StoreConfig, available ProfileCapabilities) ProfileReadiness {
	result := ProfileReadiness{Resolved: ResolvedProfile{}, Observed: available}
	addProblem := func(format string, args ...any) {
		result.Problems = append(result.Problems, fmt.Sprintf(format, args...))
	}

	if err := cfg.Validate(); err != nil {
		addProblem("station configuration is invalid: %v", err)
		return result
	}

	duration, err := cfg.SessionDuration()
	if err != nil {
		addProblem("session duration is invalid: %v", err)
	} else {
		result.Resolved.SessionDuration = duration
	}
	result.Resolved.Modules = cfg.Modules
	result.Resolved.StillPhotoQuota = cfg.Capture.Shots

	if !available.Camera.StillCapture {
		addProblem("camera provider %q does not currently advertise still capture", cfg.Camera.Provider)
	} else if !strings.EqualFold(strings.TrimSpace(available.CameraProvider), strings.TrimSpace(cfg.Camera.Provider)) {
		addProblem("configured camera provider %q does not match ready provider %q", cfg.Camera.Provider, available.CameraProvider)
	} else if len(available.Camera.Resolution) > 0 {
		resolutionSupported := false
		for _, resolution := range available.Camera.Resolution {
			if resolution.Width == cfg.Camera.Width && resolution.Height == cfg.Camera.Height {
				resolutionSupported = true
				break
			}
		}
		if !resolutionSupported {
			addProblem("camera provider %q does not advertise configured resolution %dx%d",
				cfg.Camera.Provider, cfg.Camera.Width, cfg.Camera.Height)
		}
	}

	for _, configured := range cfg.Capture.TriggerSources {
		if slices.Contains(available.AvailableTriggers, configured) {
			result.Resolved.TriggerSources = append(result.Resolved.TriggerSources, configured)
		} else {
			// A configured input is part of the operator's requested station
			// contract. Do not silently drop it and start with fewer triggers.
			addProblem("configured photo trigger source %q is not currently available", configured)
		}
	}
	if len(result.Resolved.TriggerSources) == 0 {
		addProblem("none of the configured trigger sources are currently available")
	}

	if !available.LocalStorageReady {
		addProblem("local storage is not ready")
	}
	if cfg.Export.Cloud.Enabled && !available.CloudExportReady {
		addProblem("cloud export is enabled but its target is not ready")
	}
	if cfg.Export.Printer.Enabled && !available.PrinterExportReady {
		addProblem("printer export is enabled but its configured queue is not ready")
	}
	if cfg.Modules.Payment.Enabled && !available.PaymentVerifierReady {
		addProblem("payment is required but no trusted verifier is ready")
	}
	if cfg.Capture.Video.Enabled && !available.VideoRecordingReady {
		addProblem("video recording is enabled but no recording capability is ready")
	}

	if len(cfg.Frame.AllowedPackages) == 0 {
		if !available.LegacyFrameReady || available.LegacyFrameSlotCount < 1 {
			addProblem("no allowlisted frame package or verified legacy frame is available; Operator setup is required")
		} else if available.LegacyFrameSlotCount > cfg.Capture.Shots {
			addProblem("verified legacy frame defines %d slots but the still-photo quota is only %d",
				available.LegacyFrameSlotCount, cfg.Capture.Shots)
		} else {
			result.Resolved.UsingLegacyFrame = true
			result.Resolved.Frame = FrameCapability{
				FramePath: cfg.Frame.ConfigPath,
				SlotCount: available.LegacyFrameSlotCount,
			}
		}
	} else {
		if cfg.Frame.DefaultPackage == "" {
			addProblem("frame.default_package is required when frame packages are allowlisted")
		} else {
			installedByID := make(map[string]FrameCapability, len(available.InstalledFrames))
			for _, installed := range available.InstalledFrames {
				if installed.PackageID != "" && installed.Version != "" &&
					installed.FramePath != "" && installed.SlotCount > 0 {
					installedByID[installed.PackageID] = installed
				}
			}
			for _, allowedID := range cfg.Frame.AllowedPackages {
				if _, ok := installedByID[allowedID]; !ok {
					addProblem("allowlisted frame package %q is not installed and verified", allowedID)
				}
			}
			if selected, ok := installedByID[cfg.Frame.DefaultPackage]; ok &&
				slices.Contains(cfg.Frame.AllowedPackages, cfg.Frame.DefaultPackage) {
				if selected.SlotCount > cfg.Capture.Shots {
					addProblem("default frame package %q defines %d slots but the still-photo quota is only %d",
						cfg.Frame.DefaultPackage, selected.SlotCount, cfg.Capture.Shots)
				}
				result.Resolved.Frame = selected
			} else {
				addProblem("default frame package %q is not installed and verified; Operator setup is required", cfg.Frame.DefaultPackage)
			}
		}
	}

	if !cfg.Modules.OutputEditing.Enabled && result.Resolved.Frame.SlotCount != cfg.Capture.Shots {
		addProblem("output editing is disabled, so the default frame must use all %d captured photos (currently %d slots)", cfg.Capture.Shots, result.Resolved.Frame.SlotCount)
	}

	if cfg.Modules.OutputEditing.Locked && len(cfg.Frame.AllowedFilterPresets) > 0 &&
		cfg.Frame.DefaultFilterPreset == "" {
		addProblem("frame.default_filter_preset is required when editing is locked and filter presets are allowlisted")
	}
	if cfg.Frame.DefaultFilterPreset != "" {
		if !slices.Contains(available.SupportedFilters, cfg.Frame.DefaultFilterPreset) {
			addProblem("default filter preset %q is not currently supported", cfg.Frame.DefaultFilterPreset)
		} else {
			result.Resolved.FilterPreset = cfg.Frame.DefaultFilterPreset
		}
	}
	for _, preset := range cfg.Frame.AllowedFilterPresets {
		if !slices.Contains(available.SupportedFilters, preset) {
			addProblem("allowlisted filter preset %q is not currently supported", preset)
		}
	}

	result.Resolved.CustomerCanChooseFrame = !cfg.Modules.OutputEditing.Locked &&
		len(cfg.Frame.AllowedPackages) > 1
	result.Resolved.CustomerCanChooseFilter = !cfg.Modules.OutputEditing.Locked &&
		len(cfg.Frame.AllowedFilterPresets) > 0
	result.Resolved.PaymentRequired = cfg.Payment.Mode != stationconfig.PaymentModeNotRequired
	result.Resolved.CloudExportEnabled = cfg.Export.Cloud.Enabled
	result.Resolved.PrinterExportEnabled = cfg.Export.Printer.Enabled
	result.Resolved.VideoRecordingEnabled = cfg.Capture.Video.Enabled

	result.Ready = len(result.Problems) == 0
	return result
}
