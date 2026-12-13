package workflow

import (
	"strings"
	"testing"

	"github.com/dongsinhho/PhotoBooth/internal/booth/camera"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
)

func readyProfileCapabilities() ProfileCapabilities {
	return ProfileCapabilities{
		CameraProvider:       "fake",
		Camera:               camera.Capabilities{StillCapture: true, Preview: true},
		AvailableTriggers:    []string{"touch", "mouse"},
		LegacyFrameReady:     true,
		LegacyFrameSlotCount: 3,
		LocalStorageReady:    true,
	}
}

func TestResolveProfileReadyWithVerifiedLegacyFrame(t *testing.T) {
	cfg := stationconfig.Defaults()
	got := ResolveProfile(cfg, readyProfileCapabilities())
	if !got.Ready {
		t.Fatalf("ResolveProfile not ready: %v", got.Problems)
	}
	if !got.Resolved.UsingLegacyFrame || got.Resolved.Frame.FramePath != cfg.Frame.ConfigPath {
		t.Fatalf("legacy frame was not resolved: %+v", got.Resolved.Frame)
	}
	if got.Resolved.SessionDuration.String() != "1m0s" || got.Resolved.StillPhotoQuota != cfg.Capture.Shots {
		t.Fatalf("session policy mismatch: %+v", got.Resolved)
	}
	if got.Resolved.CustomerCanChooseFrame || got.Resolved.CustomerCanChooseFilter {
		t.Fatalf("empty allowlists must not enable customer choice: %+v", got.Resolved)
	}
}

func TestResolveProfileRequiresFullSlotFrameWhenEditingIsDisabled(t *testing.T) {
	cfg := stationconfig.Defaults()
	cfg.Modules.OutputEditing.Enabled = false
	cfg.Capture.Shots = 5
	available := readyProfileCapabilities()
	available.LegacyFrameSlotCount = 3
	got := ResolveProfile(cfg, available)
	if got.Ready {
		t.Fatal("auto-compose must reject a default frame that cannot consume every fixed-count capture")
	}
	if !strings.Contains(strings.Join(got.Problems, "\n"), "default frame must use all 5 captured photos") {
		t.Fatalf("missing auto-compose frame constraint: %v", got.Problems)
	}
	available.LegacyFrameSlotCount = 5
	got = ResolveProfile(cfg, available)
	if !got.Ready {
		t.Fatalf("auto-compose should be ready when frame slots match the capture quota: %v", got.Problems)
	}
}

func TestResolveProfileRejectsUnsupportedCameraResolution(t *testing.T) {
	cfg := stationconfig.Defaults()
	available := readyProfileCapabilities()
	available.Camera.Resolution = []camera.Resolution{{Width: 640, Height: 480}}
	got := ResolveProfile(cfg, available)
	if got.Ready {
		t.Fatal("configured resolution not advertised by camera must block readiness")
	}
	if !strings.Contains(strings.Join(got.Problems, "\n"), "does not advertise configured resolution") {
		t.Fatalf("missing resolution readiness problem: %v", got.Problems)
	}
}

func TestResolveProfileBlocksWhenLegacyFrameCannotBeVerified(t *testing.T) {
	cfg := stationconfig.Defaults()
	available := readyProfileCapabilities()
	available.LegacyFrameReady = false
	got := ResolveProfile(cfg, available)
	if got.Ready {
		t.Fatal("profile without an allowlisted package or verified legacy frame must not be ready")
	}
	if !strings.Contains(strings.Join(got.Problems, "\n"), "Operator setup is required") {
		t.Fatalf("missing actionable frame readiness problem: %v", got.Problems)
	}
}

func TestResolveProfileRequiresAllowlistedInstalledDefaultFrame(t *testing.T) {
	cfg := stationconfig.Defaults()
	cfg.Frame.AllowedPackages = []string{"strip-classic"}
	cfg.Frame.DefaultPackage = "strip-classic"
	available := readyProfileCapabilities()
	available.LegacyFrameReady = false
	available.InstalledFrames = []FrameCapability{
		{PackageID: "strip-classic", Version: "1.0.0", FramePath: "frames/packages/strip-classic/1.0.0/definition.json", SlotCount: 3},
		{PackageID: "other-frame", Version: "1.0.0", FramePath: "frames/packages/other-frame/1.0.0/definition.json", SlotCount: 4},
	}
	got := ResolveProfile(cfg, available)
	if !got.Ready {
		t.Fatalf("installed default frame should resolve: %v", got.Problems)
	}
	if got.Resolved.Frame.PackageID != "strip-classic" || got.Resolved.Frame.SlotCount != 3 {
		t.Fatalf("wrong frame selected: %+v", got.Resolved.Frame)
	}
}

func TestResolveProfileRejectsUnresolvedDefaultPackage(t *testing.T) {
	cfg := stationconfig.Defaults()
	cfg.Frame.AllowedPackages = []string{"strip-classic"}
	cfg.Frame.DefaultPackage = "strip-classic"
	available := readyProfileCapabilities()
	available.LegacyFrameReady = true
	got := ResolveProfile(cfg, available)
	if got.Ready {
		t.Fatal("uninstalled default package must block readiness, not fall back to legacy frame")
	}
	if !strings.Contains(strings.Join(got.Problems, "\n"), "not installed and verified") {
		t.Fatalf("missing package problem: %v", got.Problems)
	}
}

func TestResolveProfileRejectsMissingNonDefaultAllowlistedPackage(t *testing.T) {
	cfg := stationconfig.Defaults()
	cfg.Frame.AllowedPackages = []string{"frame-a", "frame-b"}
	cfg.Frame.DefaultPackage = "frame-a"
	available := readyProfileCapabilities()
	available.LegacyFrameReady = false
	available.InstalledFrames = []FrameCapability{
		{PackageID: "frame-a", Version: "1", FramePath: "a.json", SlotCount: 2},
	}
	got := ResolveProfile(cfg, available)
	if got.Ready {
		t.Fatal("every customer-selectable allowlisted frame must be installed and verified")
	}
	if !strings.Contains(strings.Join(got.Problems, "\n"), "allowlisted frame package \"frame-b\"") {
		t.Fatalf("missing unavailable allowlist problem: %v", got.Problems)
	}
}

func TestResolveProfileEnforcesEditingLockForCustomerChoices(t *testing.T) {
	cfg := stationconfig.Defaults()
	cfg.Modules.OutputEditing.Locked = true
	cfg.Frame.AllowedPackages = []string{"frame-a", "frame-b"}
	cfg.Frame.DefaultPackage = "frame-a"
	cfg.Frame.AllowedFilterPresets = []string{"mono"}
	cfg.Capture.Shots = 2
	cfg.Frame.DefaultFilterPreset = "mono"
	available := readyProfileCapabilities()
	available.LegacyFrameReady = false
	available.InstalledFrames = []FrameCapability{
		{PackageID: "frame-a", Version: "1", FramePath: "a.json", SlotCount: 2},
		{PackageID: "frame-b", Version: "1", FramePath: "b.json", SlotCount: 4},
	}
	available.SupportedFilters = []string{"mono"}
	got := ResolveProfile(cfg, available)
	if !got.Ready {
		t.Fatalf("profile should be ready: %v", got.Problems)
	}
	if got.Resolved.CustomerCanChooseFrame || got.Resolved.CustomerCanChooseFilter {
		t.Fatalf("locked editing must hide customer choices: %+v", got.Resolved)
	}
}

func TestResolveProfileRequiresDefaultFilterWhenEditingLocked(t *testing.T) {
	cfg := stationconfig.Defaults()
	cfg.Modules.OutputEditing.Locked = true
	cfg.Frame.AllowedFilterPresets = []string{"mono"}
	available := readyProfileCapabilities()
	available.SupportedFilters = []string{"mono"}
	got := ResolveProfile(cfg, available)
	if got.Ready {
		t.Fatal("locked editing with allowlisted filters requires an explicit default preset")
	}
	if !strings.Contains(strings.Join(got.Problems, "\\n"), "default_filter_preset is required") {
		t.Fatalf("missing default-filter readiness problem: %v", got.Problems)
	}
}

func TestResolveProfileReportsUnavailableRuntimeCapabilities(t *testing.T) {
	cfg := stationconfig.Defaults()
	available := readyProfileCapabilities()
	available.Camera.StillCapture = false
	available.AvailableTriggers = nil
	available.LocalStorageReady = false
	got := ResolveProfile(cfg, available)
	if got.Ready {
		t.Fatal("profile with unavailable camera, triggers and local storage must not be ready")
	}
	joined := strings.Join(got.Problems, "\n")
	for _, want := range []string{"still capture", "trigger sources", "local storage"} {
		if !strings.Contains(joined, want) {
			t.Errorf("readiness problems %q do not include %q", joined, want)
		}
	}
}

func TestResolveProfileAllowsSecondaryFrameWithDifferentSlotCount(t *testing.T) {
	cfg := stationconfig.Defaults()
	cfg.Modules.OutputEditing.Locked = false
	cfg.Frame.AllowedPackages = []string{"strip-classic", "grid-five"}
	cfg.Frame.DefaultPackage = "strip-classic"
	cfg.Capture.Shots = 3

	available := readyProfileCapabilities()
	available.LegacyFrameReady = false
	available.InstalledFrames = []FrameCapability{
		{PackageID: "strip-classic", Version: "1.0.0", FramePath: "frames/strip-classic/1.0.0/definition.json", SlotCount: 3},
		{PackageID: "grid-five", Version: "2.1.0", FramePath: "frames/grid-five/2.1.0/definition.json", SlotCount: 5},
	}

	got := ResolveProfile(cfg, available)
	if !got.Ready {
		t.Fatalf("secondary frame with a different slot count must remain selectable: %v", got.Problems)
	}
	if !got.Resolved.CustomerCanChooseFrame {
		t.Fatal("unlocked editing with multiple verified frames should allow customer frame choice")
	}
	if got.Resolved.Frame.PackageID != "strip-classic" || got.Resolved.Frame.SlotCount != cfg.Capture.Shots {
		t.Fatalf("default frame must still match the still-photo quota: %+v", got.Resolved.Frame)
	}
}

func TestResolveProfileFailsClosedWhenConfiguredAccessoryAdapterIsUnavailable(t *testing.T) {
	cfg := stationconfig.Defaults()
	cfg.Capture.TriggerSources = []string{"touch", "accessory"}
	available := readyProfileCapabilities()
	got := ResolveProfile(cfg, available)
	if got.Ready {
		t.Fatal("profile must not silently drop a configured accessory trigger")
	}
	if !strings.Contains(strings.Join(got.Problems, "\n"), "configured photo trigger source \"accessory\" is not currently available") {
		t.Fatalf("missing accessory readiness problem: %v", got.Problems)
	}
	available.AvailableTriggers = append(available.AvailableTriggers, "accessory")
	got = ResolveProfile(cfg, available)
	if !got.Ready {
		t.Fatalf("profile should become ready when the adapter is registered: %v", got.Problems)
	}
	if len(got.Resolved.TriggerSources) != 2 || got.Resolved.TriggerSources[1] != "accessory" {
		t.Fatalf("resolved trigger sources = %v, want touch + accessory", got.Resolved.TriggerSources)
	}
}
