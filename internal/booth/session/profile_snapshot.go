package session

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

const (
	ModularProfileSchemaVersion = 1
	maxProfileFramePackages     = 64
	maxProfileFilterPresets     = 64
)

// ModularProfileSnapshot is the non-secret, immutable station policy captured
// when a modular session starts. It deliberately stores references and digests,
// never payment QR payloads, credentials, or verifier secrets.
type ModularProfileSnapshot struct {
	SchemaVersion int                       `json:"schema_version"`
	Modules       ModuleSettingsSnapshot    `json:"modules"`
	PhotoSession  PhotoSessionSnapshot      `json:"photo_session"`
	Camera        CameraProfileSnapshot     `json:"camera"`
	Frames        FrameSelectionSnapshot    `json:"frames"`
	Editing       EditingProfileSnapshot    `json:"editing"`
	Payment       PaymentProfileSnapshot    `json:"payment"`
	SaveExport    SaveExportProfileSnapshot `json:"save_export"`
}

type ModulePolicySnapshot struct {
	Enabled bool `json:"enabled"`
	Locked  bool `json:"locked"`
}

type ModuleSettingsSnapshot struct {
	Payment       ModulePolicySnapshot `json:"payment"`
	PhotoSession  ModulePolicySnapshot `json:"photo_session"`
	OutputEditing ModulePolicySnapshot `json:"output_editing"`
	SaveExport    ModulePolicySnapshot `json:"save_export"`
}

type PhotoSessionSnapshot struct {
	DurationNanoseconds   int64    `json:"duration_ns"`
	StillPhotoQuota       int      `json:"still_photo_quota"`
	CountdownNanoseconds  int64    `json:"countdown_ns"`
	IntervalNanoseconds   int64    `json:"interval_ns"`
	TriggerSources        []string `json:"trigger_sources"`
	VideoRecordingEnabled bool     `json:"video_recording_enabled"`
}

type CameraProfileSnapshot struct {
	Provider              string  `json:"provider"`
	Device                string  `json:"device,omitempty"`
	Width                 int     `json:"width"`
	Height                int     `json:"height"`
	FPS                   float64 `json:"fps"`
	StillCaptureAvailable bool    `json:"still_capture_available"`
	PreviewAvailable      bool    `json:"preview_available"`
}

type FramePackageSnapshot struct {
	PackageID        string `json:"package_id"`
	Version          string `json:"version"`
	DefinitionPath   string `json:"definition_path"`
	AssetFile        string `json:"asset_file"`
	DefinitionSHA256 string `json:"definition_sha256"`
	OverlayPath      string `json:"-"`
	OverlayAssetFile string `json:"overlay_asset_file,omitempty"`
	OverlaySHA256    string `json:"overlay_sha256,omitempty"`
	SlotCount        int    `json:"slot_count"`
}

type FrameSelectionSnapshot struct {
	UsingLegacyFrame       bool                   `json:"using_legacy_frame"`
	LegacyDefinitionSHA256 string                 `json:"legacy_definition_sha256,omitempty"`
	LegacySlotCount        int                    `json:"legacy_slot_count,omitempty"`
	DefaultPackageID       string                 `json:"default_package_id,omitempty"`
	AllowedPackages        []FramePackageSnapshot `json:"allowed_packages,omitempty"`
}

type EditingProfileSnapshot struct {
	DefaultFilterPreset  string   `json:"default_filter_preset,omitempty"`
	AllowedFilterPresets []string `json:"allowed_filter_presets,omitempty"`
	SupportedFilters     []string `json:"supported_filters,omitempty"`
}

type PaymentProfileSnapshot struct {
	Enabled             bool   `json:"enabled"`
	Required            bool   `json:"required"`
	Mode                string `json:"mode"`
	VerifierProvider    string `json:"verifier_provider,omitempty"`
	VerifierEndpointRef string `json:"verifier_endpoint_ref,omitempty"`
}

type SaveExportProfileSnapshot struct {
	SessionsRoot           string `json:"sessions_root"`
	LocalOutputRoot        string `json:"local_output_root"`
	LocalEnabled           bool   `json:"local_enabled"`
	CloudEnabled           bool   `json:"cloud_enabled"`
	CloudProvider          string `json:"cloud_provider,omitempty"`
	CloudTargetRef         string `json:"cloud_target_ref,omitempty"`
	PrinterEnabled         bool   `json:"printer_enabled"`
	PrinterSettingsEnabled bool   `json:"printer_settings_enabled"`
	PrinterFlipVertical    bool   `json:"printer_flip_vertical"`
	PrinterQueue           string `json:"printer_queue,omitempty"`
	PrinterMediaForm       string `json:"printer_media_form,omitempty"`
	PrinterOrientation     string `json:"printer_orientation,omitempty"`
	MediaDeliveryMode      string `json:"media_delivery_mode"`
}

func isKnownEditFilterPreset(id string) bool {
	switch id {
	case "grayscale", "mono", "sepia", "brightness", "contrast", "saturation", "warm", "cool", "vintage", "matte":
		return true
	default:
		return false
	}
}

func ValidateModularProfileSnapshot(snapshot *ModularProfileSnapshot, expectedShots int) error {
	if snapshot == nil {
		return errors.New("modular profile snapshot is required")
	}
	if snapshot.SchemaVersion != ModularProfileSchemaVersion {
		return fmt.Errorf("unsupported modular profile snapshot schema version %d", snapshot.SchemaVersion)
	}
	if expectedShots < 1 || expectedShots > 12 || snapshot.PhotoSession.StillPhotoQuota != expectedShots {
		return errors.New("modular profile still-photo quota must match the session expected shot count")
	}
	if snapshot.PhotoSession.DurationNanoseconds <= 0 {
		return errors.New("modular profile session duration must be greater than zero")
	}
	if snapshot.PhotoSession.CountdownNanoseconds < 0 || snapshot.PhotoSession.IntervalNanoseconds < 0 {
		return errors.New("modular profile countdown and interval cannot be negative")
	}
	if len(snapshot.PhotoSession.TriggerSources) == 0 || len(snapshot.PhotoSession.TriggerSources) > 8 {
		return errors.New("modular profile must contain between 1 and 8 trigger sources")
	}
	if strings.TrimSpace(snapshot.Camera.Provider) == "" || len(snapshot.Camera.Provider) > 128 ||
		snapshot.Camera.Width < 1 || snapshot.Camera.Width > 4096 ||
		snapshot.Camera.Height < 1 || snapshot.Camera.Height > 4096 ||
		snapshot.Camera.FPS <= 0 || math.IsNaN(snapshot.Camera.FPS) || math.IsInf(snapshot.Camera.FPS, 0) {
		return errors.New("modular profile camera identity, dimensions and frame rate are invalid")
	}
	if snapshot.Frames.UsingLegacyFrame {
		if snapshot.Frames.DefaultPackageID != "" || len(snapshot.Frames.AllowedPackages) != 0 ||
			!validSHA256(snapshot.Frames.LegacyDefinitionSHA256) ||
			snapshot.Frames.LegacySlotCount < 0 || snapshot.Frames.LegacySlotCount > expectedShots {
			return errors.New("legacy frame profile requires only a valid legacy definition digest")
		}
	} else {
		if snapshot.Frames.LegacyDefinitionSHA256 != "" || snapshot.Frames.LegacySlotCount != 0 {
			return errors.New("managed frame profile cannot contain legacy frame metadata")
		}
		if strings.TrimSpace(snapshot.Frames.DefaultPackageID) == "" || len(snapshot.Frames.AllowedPackages) == 0 ||
			len(snapshot.Frames.AllowedPackages) > maxProfileFramePackages {
			return errors.New("managed frame profile requires a default and between 1 and 64 allowed packages")
		}
		seen := make(map[string]struct{}, len(snapshot.Frames.AllowedPackages))
		defaultFound := false
		for index, frame := range snapshot.Frames.AllowedPackages {
			if strings.TrimSpace(frame.PackageID) == "" || len(frame.PackageID) > 128 ||
				strings.TrimSpace(frame.Version) == "" || len(frame.Version) > 64 ||
				strings.TrimSpace(frame.DefinitionPath) == "" || len(frame.DefinitionPath) > 2048 ||
				frame.AssetFile != fmt.Sprintf("frame-package-%03d.json", index) ||
				!validSHA256(frame.DefinitionSHA256) || frame.SlotCount < 1 || frame.SlotCount > 12 {
				return fmt.Errorf("modular profile allowed_packages[%d] metadata is invalid", index)
			}
			if _, exists := seen[frame.PackageID]; exists {
				return fmt.Errorf("modular profile contains duplicate frame package %q", frame.PackageID)
			}
			seen[frame.PackageID] = struct{}{}
			if frame.OverlayAssetFile == "" && frame.OverlaySHA256 != "" || frame.OverlayAssetFile != "" && (!IsFramePackageOverlaySnapshotName(frame.OverlayAssetFile) || frame.OverlayAssetFile != fmt.Sprintf("frame-package-%03d-overlay.png", index) || !validSHA256(frame.OverlaySHA256)) {
				return fmt.Errorf("modular profile allowed_packages[%d] overlay metadata is invalid", index)
			}
			if frame.PackageID == snapshot.Frames.DefaultPackageID {
				defaultFound = true
				if frame.SlotCount > expectedShots {
					return errors.New("modular profile default frame cannot require more slots than the still-photo quota")
				}
			}
		}
		if !defaultFound {
			return errors.New("modular profile default frame must be in the allowed package list")
		}
	}
	if len(snapshot.Editing.AllowedFilterPresets) > maxProfileFilterPresets ||
		len(snapshot.Editing.SupportedFilters) > maxProfileFilterPresets {
		return errors.New("modular profile contains too many filter presets")
	}
	seenSupportedFilters := make(map[string]struct{}, len(snapshot.Editing.SupportedFilters))
	for _, preset := range snapshot.Editing.SupportedFilters {
		if !isKnownEditFilterPreset(preset) {
			return fmt.Errorf("modular profile contains unsupported filter implementation %q", preset)
		}
		if _, exists := seenSupportedFilters[preset]; exists {
			return fmt.Errorf("modular profile contains duplicate supported filter %q", preset)
		}
		seenSupportedFilters[preset] = struct{}{}
	}
	seenFilters := make(map[string]struct{}, len(snapshot.Editing.AllowedFilterPresets))
	for _, preset := range snapshot.Editing.AllowedFilterPresets {
		if strings.TrimSpace(preset) == "" || len(preset) > 64 {
			return errors.New("modular profile contains an invalid allowed filter preset")
		}
		if _, exists := seenFilters[preset]; exists {
			return fmt.Errorf("modular profile contains duplicate filter preset %q", preset)
		}
		seenFilters[preset] = struct{}{}
		if !containsEditPreset(snapshot.Editing.SupportedFilters, preset) {
			return fmt.Errorf("modular profile filter preset %q is not supported", preset)
		}
	}
	if snapshot.Editing.DefaultFilterPreset != "" && !containsEditPreset(snapshot.Editing.AllowedFilterPresets, snapshot.Editing.DefaultFilterPreset) {
		return errors.New("modular profile default filter preset must be allowlisted")
	}
	if strings.TrimSpace(snapshot.Payment.Mode) == "" || strings.TrimSpace(snapshot.SaveExport.MediaDeliveryMode) == "" {
		return errors.New("modular profile payment and media delivery modes are required")
	}
	if strings.TrimSpace(snapshot.SaveExport.SessionsRoot) == "" || len(snapshot.SaveExport.SessionsRoot) > 4096 ||
		strings.TrimSpace(snapshot.SaveExport.LocalOutputRoot) == "" || len(snapshot.SaveExport.LocalOutputRoot) > 4096 {
		return errors.New("modular profile session and local output roots are required and must be bounded")
	}
	if len(snapshot.Payment.VerifierProvider) > 128 || len(snapshot.Payment.VerifierEndpointRef) > 512 ||
		len(snapshot.SaveExport.CloudProvider) > 128 || len(snapshot.SaveExport.CloudTargetRef) > 512 ||
		len(snapshot.SaveExport.PrinterQueue) > 256 || len(snapshot.SaveExport.PrinterMediaForm) > 128 {
		return errors.New("modular profile provider/target references exceed their supported limits")
	}
	return nil
}
