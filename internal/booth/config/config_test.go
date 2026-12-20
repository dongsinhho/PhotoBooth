package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeConfig(t *testing.T, dir, name, contents string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaultsAreLocalOfflineAndValid(t *testing.T) {
	cfg := Defaults()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Defaults().Validate(): %v", err)
	}
	if cfg.SchemaVersion != CurrentSchemaVersion || cfg.Camera.Provider != "fake" ||
		cfg.MediaDelivery.Mode != "local" || cfg.Payment.Mode != PaymentModeNotRequired ||
		cfg.Printer.Enabled || cfg.Printer.QueueName != "" || cfg.Printer.MediaForm != "" ||
		cfg.Printer.Orientation != PrinterOrientationPortrait || cfg.Printer.Transform.FlipVertical {
		t.Fatalf("unexpected safe defaults: %+v", cfg)
	}
	countdown, err := cfg.CountdownDuration()
	if err != nil || countdown != 3*time.Second {
		t.Fatalf("countdown=%s err=%v", countdown, err)
	}
	interval, err := cfg.IntervalDuration()
	if err != nil || interval != time.Second {
		t.Fatalf("interval=%s err=%v", interval, err)
	}
}

func TestLoadPartialConfigInheritsDefaultsAndResolvesRelativePaths(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "config.json", `{
		"schema_version": 1,
		"capture": {"shots": 5, "countdown": "0s"}
	}`)

	cfg, err := Load(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Capture.Shots != 5 || cfg.Capture.Interval != "1s" {
		t.Fatalf("partial capture config did not inherit defaults: %+v", cfg.Capture)
	}
	if cfg.Camera.Provider != "fake" || cfg.Camera.Width != 1280 || cfg.Camera.Height != 720 {
		t.Fatalf("camera defaults were lost: %+v", cfg.Camera)
	}
	if cfg.SchemaVersion != CurrentSchemaVersion || cfg.Printer.Enabled ||
		cfg.Printer.Orientation != PrinterOrientationPortrait {
		t.Fatalf("schema-v1 migration did not preserve safe printer defaults: %+v", cfg.Printer)
	}
	if cfg.Capture.Countdown != "0s" {
		t.Fatalf("countdown=%q, want 0s", cfg.Capture.Countdown)
	}
	if !filepath.IsAbs(cfg.Frame.ConfigPath) || !filepath.IsAbs(cfg.Storage.OutputDir) || !filepath.IsAbs(cfg.Storage.SessionsDir) {
		t.Fatalf("paths should be absolute after loading: %+v", cfg)
	}
	duration, err := cfg.CountdownDuration()
	if err != nil || duration != 0 {
		t.Fatalf("CountdownDuration()=%s, %v", duration, err)
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "config.json", `{"schema_version":1,"capture":{"shots":3,"shotz":2}}`)
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("Load() error=%v, want unknown-field error", err)
	}
}

func TestLoadRejectsUnsupportedSchemaVersion(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "config.json", `{"schema_version":999}`)
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "unsupported store config schema_version") {
		t.Fatalf("Load() error=%v, want unsupported version", err)
	}
}

func TestLoadRequiresSchemaVersion(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "config.json", `{"capture":{"shots":3}}`)
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "must include schema_version") {
		t.Fatalf("Load() error=%v, want missing version error", err)
	}
}

func TestLoadRejectsTrailingJSONDocument(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "config.json", `{"schema_version":1} {"schema_version":1}`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() should reject a second JSON document")
	}
}

func TestLoadRejectsOversizedConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "large.json")
	if err := os.WriteFile(path, []byte(`{"schema_version":1,"padding":"`+strings.Repeat("x", maxConfigBytes)+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("Load() error=%v, want size-limit error", err)
	}
}

func TestValidateRejectsInvalidAndUnimplementedSettings(t *testing.T) {
	tests := []struct {
		name string
		edit func(*StoreConfig)
		want string
	}{
		{"too many shots", func(c *StoreConfig) { c.Capture.Shots = 13 }, "capture.shots"},
		{"invalid camera size", func(c *StoreConfig) { c.Camera.Width = 5000 }, "camera.width"},
		{"invalid fps", func(c *StoreConfig) { c.Camera.FPS = 0 }, "camera.fps"},
		{"negative countdown", func(c *StoreConfig) { c.Capture.Countdown = "-1s" }, "capture.countdown"},
		{"invalid interval", func(c *StoreConfig) { c.Capture.Interval = "soon" }, "capture.interval"},
		{"media mode not implemented", func(c *StoreConfig) { c.MediaDelivery.Mode = "cloud" }, "only local is implemented"},
		{"payment mode not implemented", func(c *StoreConfig) { c.Payment.Mode = "qr" }, "only not_required is implemented"},
		{"unknown provider", func(c *StoreConfig) { c.Camera.Provider = "dslr" }, "unsupported camera.provider"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Defaults()
			tt.edit(&cfg)
			err := cfg.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() error=%v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestValidateAcceptsV4L2Provider(t *testing.T) {
	cfg := Defaults()
	cfg.Camera.Provider = "v4l2"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() with v4l2 provider: %v", err)
	}
}

func TestLoadRejectsDirectoryAndMissingPath(t *testing.T) {
	if _, err := Load(""); err == nil {
		t.Fatal("Load empty path should fail")
	}
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("Load directory should fail")
	}
}
func TestLoadDefaultFramePathIsRelativeToConfigDirectory(t *testing.T) {
	dir := t.TempDir()
	framesDir := filepath.Join(dir, "frames")
	if err := os.MkdirAll(framesDir, 0o700); err != nil {
		t.Fatal(err)
	}
	frame := filepath.Join(framesDir, "photo-strip-v1.json")
	if err := os.WriteFile(frame, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	configPath := writeConfig(t, dir, "store.json", `{"schema_version":1}`)
	cfg, err := Load(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Frame.ConfigPath != frame {
		t.Fatalf("default frame path=%q, want sibling frame %q", cfg.Frame.ConfigPath, frame)
	}
}
func TestLoadRejectsNullSchemaVersion(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "store.json", `{"schema_version":null}`)
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "schema_version must be an integer") {
		t.Fatalf("Load() error=%v, want non-null integer schema version", err)
	}
}
func TestSaveRoundTripsAndStoresOwnedPathsRelative(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "frames"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := Defaults()
	cfg.Frame.ConfigPath = filepath.Join(dir, "frames", "photo-strip-v1.json")
	cfg.Storage.SessionsDir = filepath.Join(dir, "sessions")
	cfg.Storage.OutputDir = filepath.Join(dir, "photos")
	if err := Save(filepath.Join(dir, "store.json"), cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), dir) {
		t.Fatalf("paths inside the config folder should be stored relatively: %s", data)
	}
	got, err := Load(filepath.Join(dir, "store.json"))
	if err != nil {
		t.Fatalf("Load after Save: %v", err)
	}
	if got.Frame.ConfigPath != cfg.Frame.ConfigPath || got.Storage.SessionsDir != cfg.Storage.SessionsDir || got.Storage.OutputDir != cfg.Storage.OutputDir {
		t.Fatalf("round-trip paths got=%+v want=%+v", got, cfg)
	}
}

func TestSaveRejectsInvalidConfigWithoutReplacingExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "store.json", `{"schema_version":1}`)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg := Defaults()
	cfg.Capture.Shots = 0
	if err := Save(path, cfg); err == nil {
		t.Fatal("Save should reject invalid config")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatalf("invalid save changed existing config: before=%s after=%s", before, after)
	}
}
func TestStorageRetentionDefaultsDisabledAndRejectsUnsafeRanges(t *testing.T) {
	cfg := Defaults()
	if cfg.Storage.SessionRetentionDays != 0 || cfg.Storage.OutputRetentionDays != 0 {
		t.Fatalf("retention must default to disabled; got session=%d output=%d",
			cfg.Storage.SessionRetentionDays, cfg.Storage.OutputRetentionDays)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config should validate: %v", err)
	}
	tests := []struct {
		name string
		edit func(*StoreConfig)
		want string
	}{
		{"negative session retention", func(c *StoreConfig) { c.Storage.SessionRetentionDays = -1 }, "storage.session_retention_days"},
		{"too large session retention", func(c *StoreConfig) { c.Storage.SessionRetentionDays = 3651 }, "storage.session_retention_days"},
		{"negative output retention", func(c *StoreConfig) { c.Storage.OutputRetentionDays = -1 }, "storage.output_retention_days"},
		{"too large output retention", func(c *StoreConfig) { c.Storage.OutputRetentionDays = 3651 }, "storage.output_retention_days"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Defaults()
			tt.edit(&cfg)
			if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate error=%v, want %s", err, tt.want)
			}
		})
	}
}

func TestStorageRetentionRoundTripsWithoutChangingDefaultPolicy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "store.json")
	cfg := Defaults()
	cfg.Storage.SessionsDir = filepath.Join(dir, "sessions")
	cfg.Storage.OutputDir = filepath.Join(dir, "output")
	cfg.Storage.SessionRetentionDays = 7
	cfg.Storage.OutputRetentionDays = 30
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Storage.SessionRetentionDays != 7 || got.Storage.OutputRetentionDays != 30 {
		t.Fatalf("retention did not round trip: %+v", got.Storage)
	}

	// Existing/partial schema-v1 profiles that omit the new fields inherit the
	// safe default: cleanup remains disabled until an operator opts in.
	partial := writeConfig(t, dir, "partial.json", `{"schema_version":1}`)
	got, err = Load(partial)
	if err != nil {
		t.Fatal(err)
	}
	if got.Storage.SessionRetentionDays != 0 || got.Storage.OutputRetentionDays != 0 {
		t.Fatalf("omitted retention policy must stay disabled: %+v", got.Storage)
	}
}

func TestStoreConfigV3DefaultsAndModuleContracts(t *testing.T) {
	cfg := Defaults()
	if cfg.SchemaVersion != 3 || cfg.Payment.Mode != PaymentModeNotRequired {
		t.Fatalf("unexpected schema/payment defaults: version=%d payment=%q", cfg.SchemaVersion, cfg.Payment.Mode)
	}
	if cfg.Modules.Payment.Enabled || !cfg.Modules.PhotoSession.Enabled ||
		!cfg.Modules.OutputEditing.Enabled || !cfg.Modules.SaveExport.Enabled {
		t.Fatalf("unexpected module defaults: %+v", cfg.Modules)
	}
	if !cfg.Export.Local.Enabled || cfg.Export.Cloud.Enabled || cfg.Export.Printer.Enabled {
		t.Fatalf("unexpected export defaults: %+v", cfg.Export)
	}
	if cfg.Capture.SessionDuration != "60s" || len(cfg.Capture.TriggerSources) == 0 || cfg.Capture.Video.Enabled {
		t.Fatalf("unexpected session defaults: %+v", cfg.Capture)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("v3 defaults should validate: %v", err)
	}
}

func TestLoadMigratesV2ToV3PreservingPrinterAndNormalizingPayment(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "legacy-v2.json", `{
		"schema_version": 2,
		"payment": {"mode": "disabled"},
		"printer": {
			"enabled": true,
			"queue_name": "DS-RX1",
			"media_form": "6x4",
			"orientation": "landscape",
			"transform": {"flip_vertical": true}
		}
	}`)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load v2: %v", err)
	}
	if cfg.SchemaVersion != 3 || cfg.Payment.Mode != PaymentModeNotRequired {
		t.Fatalf("v2 migration version/payment=%d/%q", cfg.SchemaVersion, cfg.Payment.Mode)
	}
	if cfg.Printer.QueueName != "DS-RX1" || !cfg.Printer.Enabled || !cfg.Export.Printer.Enabled ||
		cfg.Printer.MediaForm != "6x4" || cfg.Printer.Orientation != PrinterOrientationLandscape ||
		!cfg.Printer.Transform.FlipVertical {
		t.Fatalf("v2 printer config was not preserved: printer=%+v export=%+v", cfg.Printer, cfg.Export)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("Load rewrote the v2 source file")
	}

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save migrated v3: %v", err)
	}
	persisted, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(persisted), `"schema_version": 3`) ||
		!strings.Contains(string(persisted), `"mode": "not_required"`) {
		t.Fatalf("explicit Save did not persist v3 normalized config: %s", persisted)
	}
}

func TestV3ValidationRejectsUnsupportedCapabilitiesAndUnsafeModuleSettings(t *testing.T) {
	tests := []struct {
		name string
		edit func(*StoreConfig)
		want string
	}{
		{"required payment", func(c *StoreConfig) { c.Payment.Mode = "required"; c.Modules.Payment.Enabled = true }, "unsupported payment.mode"},
		{"video without adapter", func(c *StoreConfig) { c.Capture.Video.Enabled = true }, "recording capability"},
		{"unknown trigger", func(c *StoreConfig) { c.Capture.TriggerSources = []string{"bluetooth-device"} }, "unsupported capture.trigger_sources"},
		{"empty triggers", func(c *StoreConfig) { c.Capture.TriggerSources = nil }, "capture.trigger_sources"},
		{"zero session duration", func(c *StoreConfig) { c.Capture.SessionDuration = "0s" }, "greater than 0"},
		{"local export disabled", func(c *StoreConfig) { c.Export.Local.Enabled = false }, "export.local.enabled"},
		{"cloud export enabled", func(c *StoreConfig) { c.Export.Cloud.Enabled = true; c.Export.Cloud.Provider = "selfhosted" }, "cloud export is not implemented"},
		{"printer export without printer", func(c *StoreConfig) { c.Export.Printer.Enabled = true }, "export.printer.enabled"},
		{"default frame outside allowlist", func(c *StoreConfig) { c.Frame.DefaultPackage = "not-installed" }, "frame.default_package"},
		{"duplicate filter", func(c *StoreConfig) { c.Frame.AllowedFilterPresets = []string{"mono", "mono"} }, "duplicate identifier"},
		{"payment QR cannot authorize", func(c *StoreConfig) { c.Payment.QR.Enabled = true; c.Payment.QR.Payload = "https://example.invalid/qr" }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Defaults()
			tt.edit(&cfg)
			err := cfg.Validate()
			if tt.want == "" {
				if err != nil {
					t.Fatalf("Validate() error=%v, want valid display-only QR", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() error=%v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestV3ValidationAllowsOptionalCustomerModulesToBeDisabled(t *testing.T) {
	for _, edit := range []func(*StoreConfig){
		func(c *StoreConfig) { c.Modules.PhotoSession.Enabled = false },
		func(c *StoreConfig) { c.Modules.OutputEditing.Enabled = false },
		func(c *StoreConfig) { c.Modules.PhotoSession.Enabled = false; c.Modules.OutputEditing.Enabled = false },
	} {
		cfg := Defaults()
		edit(&cfg)
		if err := cfg.Validate(); err != nil {
			t.Fatalf("optional module configuration should be valid: %v", err)
		}
	}
}

func TestCanonicalStoreConfigV3ExampleLoads(t *testing.T) {
	path := filepath.Join("..", "..", "..", "examples", "store-config-v3.json")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load canonical schema-v3 example: %v", err)
	}
	if cfg.SchemaVersion != CurrentSchemaVersion || cfg.Payment.Mode != PaymentModeNotRequired ||
		!cfg.Modules.PhotoSession.Enabled || !cfg.Modules.OutputEditing.Enabled ||
		!cfg.Modules.SaveExport.Enabled || !cfg.Export.Local.Enabled ||
		cfg.Export.Cloud.Enabled || cfg.Export.Printer.Enabled {
		t.Fatalf("canonical schema-v3 profile has unexpected policy: %+v", cfg)
	}
}

func TestLoadRejectsV3OnlyFieldsInLegacySchemas(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"v1 session duration", `{"schema_version":1,"capture":{"session_duration":"90s"}}`, "capture.session_duration"},
		{"v2 trigger sources", `{"schema_version":2,"capture":{"trigger_sources":["touch"]}}`, "capture.trigger_sources"},
		{"v2 frame allowlist", `{"schema_version":2,"frame":{"allowed_packages":[]}}`, "frame.allowed_packages"},
		{"v2 payment QR", `{"schema_version":2,"payment":{"qr":{"enabled":false}}}`, "payment.qr"},
		{"v2 module policy", `{"schema_version":2,"modules":{}}`, "modules"},
		{"v2 export policy", `{"schema_version":2,"export":{}}`, "export"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, t.TempDir(), "legacy.json", tt.body)
			if _, err := Load(path); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Load error=%v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestSessionDurationDoesNotReuseCountdownIntervalLimit(t *testing.T) {
	cfg := Defaults()
	cfg.Capture.SessionDuration = "10m"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("10-minute session duration should not inherit the countdown/interval cap: %v", err)
	}
	got, err := cfg.SessionDuration()
	if err != nil {
		t.Fatalf("SessionDuration: %v", err)
	}
	if got != 10*time.Minute {
		t.Fatalf("SessionDuration() = %s, want 10m", got)
	}
}

func TestSessionDurationRequiresPositiveValidDuration(t *testing.T) {
	for _, value := range []string{"", "0s", "-1s", "not-a-duration"} {
		t.Run(value, func(t *testing.T) {
			cfg := Defaults()
			cfg.Capture.SessionDuration = value
			if _, err := cfg.SessionDuration(); err == nil {
				t.Fatalf("SessionDuration() accepted invalid value %q", value)
			}
		})
	}
}

func TestValidateAcceptsAccessoryTriggerSourceForRuntimeAdapterResolution(t *testing.T) {
	cfg := Defaults()
	cfg.Capture.TriggerSources = []string{"touch", "accessory"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("accessory is a supported trigger contract: %v", err)
	}
}

func TestMediaDeliveryLANSelectionRequiresCompletePrivateNetworkAndRiskAcknowledgement(t *testing.T) {
	cfg := Defaults()
	cfg.MediaDelivery.InterfaceIndex = 4
	cfg.MediaDelivery.InterfaceName = "Wi-Fi"
	cfg.MediaDelivery.Address = "192.168.10.21"
	cfg.MediaDelivery.ClientSubnet = "192.168.10.0/24"
	cfg.MediaDelivery.HTTPRiskAccepted = true
	if err := cfg.Validate(); err != nil {
		t.Fatalf("valid local-only LAN selection should pass: %v", err)
	}
	if cfg.MediaDelivery.Mode != MediaDeliveryModeLocal {
		t.Fatalf("saving a network selection must not enable LAN mode: %q", cfg.MediaDelivery.Mode)
	}

	tests := []struct {
		name string
		edit func(*StoreConfig)
	}{
		{"missing risk acknowledgement", func(c *StoreConfig) { c.MediaDelivery.HTTPRiskAccepted = false }},
		{"public address", func(c *StoreConfig) { c.MediaDelivery.Address = "8.8.8.8" }},
		{"subnet does not contain address", func(c *StoreConfig) { c.MediaDelivery.ClientSubnet = "192.168.20.0/24" }},
		{"subnet includes public addresses", func(c *StoreConfig) { c.MediaDelivery.ClientSubnet = "192.168.0.0/15" }},
		{"missing interface identity", func(c *StoreConfig) { c.MediaDelivery.InterfaceName = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidate := cfg
			tt.edit(&candidate)
			if err := candidate.Validate(); err == nil {
				t.Fatal("expected invalid LAN selection to fail validation")
			}
		})
	}
}

func TestMediaDeliveryLANSelectionPersistsLocallyWithoutEnablingLAN(t *testing.T) {
	cfg := Defaults()
	cfg.MediaDelivery.InterfaceIndex = 7
	cfg.MediaDelivery.InterfaceName = "Ethernet"
	cfg.MediaDelivery.Address = "10.20.30.4"
	cfg.MediaDelivery.ClientSubnet = "10.20.0.0/16"
	cfg.MediaDelivery.HTTPRiskAccepted = true
	cfg.MediaDelivery.LinkExpiryMinutes = 45
	cfg.MediaDelivery.DownloadLimit = 7
	path := filepath.Join(t.TempDir(), "store-config-v1.json")
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save(): %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	if loaded.MediaDelivery.InterfaceIndex != 7 ||
		loaded.MediaDelivery.InterfaceName != "Ethernet" ||
		loaded.MediaDelivery.Address != "10.20.30.4" ||
		loaded.MediaDelivery.ClientSubnet != "10.20.0.0/16" ||
		!loaded.MediaDelivery.HTTPRiskAccepted || loaded.MediaDelivery.LinkExpiryMinutes != 45 || loaded.MediaDelivery.DownloadLimit != 7 {
		t.Fatalf("LAN selection did not round-trip: %+v", loaded.MediaDelivery)
	}
	if loaded.MediaDelivery.Mode != MediaDeliveryModeLocal {
		t.Fatalf("LAN selection persistence must not enable delivery: %q", loaded.MediaDelivery.Mode)
	}
}

func TestLANGrantPolicyBounds(t *testing.T) {
	for _, value := range []int{-1, 1441} {
		cfg := Defaults()
		cfg.MediaDelivery.LinkExpiryMinutes = value
		if err := cfg.Validate(); err == nil {
			t.Fatalf("accepted expiry %d", value)
		}
	}
	for _, value := range []int{-1, 21} {
		cfg := Defaults()
		cfg.MediaDelivery.DownloadLimit = value
		if err := cfg.Validate(); err == nil {
			t.Fatalf("accepted limit %d", value)
		}
	}
	for _, policy := range [][2]int{{0, 0}, {1, 1}, {1440, 20}} {
		cfg := Defaults()
		cfg.MediaDelivery.LinkExpiryMinutes, cfg.MediaDelivery.DownloadLimit = policy[0], policy[1]
		if err := cfg.Validate(); err != nil {
			t.Fatalf("policy %v rejected: %v", policy, err)
		}
	}
}
