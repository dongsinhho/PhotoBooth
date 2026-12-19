package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/dongsinhho/PhotoBooth/internal/booth/lan"
)

const (
	LegacySchemaVersion         = 1
	PrinterSchemaVersion        = 2
	CurrentSchemaVersion        = 3
	MediaDeliveryModeLocal      = "local"
	PrinterOrientationPortrait  = "portrait"
	PrinterOrientationLandscape = "landscape"
	PaymentModeDisabled         = "disabled" // Legacy v1/v2 payment policy.
	PaymentModeNotRequired      = "not_required"
	maxConfigBytes              = 64 << 10
	maxDimension                = 4096
	maxCaptureShots             = 12
	maxDuration                 = 5 * time.Minute
)

// StoreConfig is the versioned, local configuration for one PhotoBooth station.
// Media delivery remains local and payment is not required by default;
// unsupported network/payment modes fail validation instead of silently
// behaving as local/free mode. Printer fields are operator-managed.
// The Wails Windows Preview consumes them only when explicitly enabled; this
// software path is not evidence of physical printer acceptance.
type StoreConfig struct {
	SchemaVersion int                   `json:"schema_version"`
	Camera        CameraSettings        `json:"camera"`
	Capture       CaptureSettings       `json:"capture"`
	Frame         FrameSettings         `json:"frame"`
	Storage       StorageSettings       `json:"storage"`
	MediaDelivery MediaDeliverySettings `json:"media_delivery"`
	Payment       PaymentSettings       `json:"payment"`
	Printer       PrinterSettings       `json:"printer"`
	Modules       ModuleSettingsSet     `json:"modules"`
	Export        ExportSettings        `json:"export"`
}

type CameraSettings struct {
	Provider string  `json:"provider"`
	Device   string  `json:"device,omitempty"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	FPS      float64 `json:"fps"`
}

type CaptureSettings struct {
	Shots           int           `json:"shots"`
	Countdown       string        `json:"countdown"`
	Interval        string        `json:"interval"`
	SessionDuration string        `json:"session_duration"`
	TriggerSources  []string      `json:"trigger_sources"`
	Video           VideoSettings `json:"video"`
}

type VideoSettings struct {
	Enabled bool `json:"enabled"`
}

type FrameSettings struct {
	ConfigPath           string   `json:"config_path"`
	AllowedPackages      []string `json:"allowed_packages"`
	DefaultPackage       string   `json:"default_package"`
	AllowedFilterPresets []string `json:"allowed_filter_presets"`
	DefaultFilterPreset  string   `json:"default_filter_preset"`
}

type StorageSettings struct {
	SessionsDir          string `json:"sessions_dir"`
	OutputDir            string `json:"output_dir"`
	SessionRetentionDays int    `json:"session_retention_days,omitempty"`
	OutputRetentionDays  int    `json:"output_retention_days,omitempty"`
}

type MediaDeliverySettings struct {
	Mode              string `json:"mode"`
	InterfaceIndex    int    `json:"interface_index,omitempty"`
	InterfaceName     string `json:"interface_name,omitempty"`
	Address           string `json:"address,omitempty"`
	ClientSubnet      string `json:"client_subnet,omitempty"`
	HTTPRiskAccepted  bool   `json:"http_risk_accepted,omitempty"`
	LinkExpiryMinutes int    `json:"link_expiry_minutes,omitempty"`
	DownloadLimit     int    `json:"download_limit,omitempty"`
}

type PaymentSettings struct {
	Mode     string                  `json:"mode"`
	QR       PaymentQRSettings       `json:"qr"`
	Verifier PaymentVerifierSettings `json:"verifier"`
}

type PaymentQRSettings struct {
	Enabled bool   `json:"enabled"`
	Payload string `json:"payload"`
	Label   string `json:"label"`
}

type PaymentVerifierSettings struct {
	Provider    string `json:"provider"`
	EndpointRef string `json:"endpoint_ref"`
}

type ModuleSettings struct {
	Enabled bool `json:"enabled"`
	Locked  bool `json:"locked"`
}

type ModuleSettingsSet struct {
	Payment       ModuleSettings `json:"payment"`
	PhotoSession  ModuleSettings `json:"photo_session"`
	OutputEditing ModuleSettings `json:"output_editing"`
	SaveExport    ModuleSettings `json:"save_export"`
}

type ExportSettings struct {
	Local   LocalExportSettings   `json:"local"`
	Cloud   CloudExportSettings   `json:"cloud"`
	Printer PrinterExportSettings `json:"printer"`
}

type LocalExportSettings struct {
	Enabled bool `json:"enabled"`
}

type CloudExportSettings struct {
	Enabled   bool   `json:"enabled"`
	Provider  string `json:"provider"`
	TargetRef string `json:"target_ref"`
}

type PrinterExportSettings struct {
	Enabled bool `json:"enabled"`
}

// PrinterSettings is operator-managed configuration for one station-local
// printer queue. It remains disabled unless the operator explicitly enables it.
// QueueName and MediaForm are required only when Enabled is true.
type PrinterSettings struct {
	Enabled   bool   `json:"enabled"`
	QueueName string `json:"queue_name,omitempty"`
	// MediaForm is the exact form name understood by the selected Windows
	// printer driver (DEVMODEW.dmFormName), not a friendly size alias.
	MediaForm   string                   `json:"media_form,omitempty"`
	Orientation string                   `json:"orientation"`
	Transform   PrinterTransformSettings `json:"transform"`
}

// PrinterTransformSettings contains per-queue compatibility transforms.
// Do not copy values from a virtual port to physical hardware without acceptance.
type PrinterTransformSettings struct {
	FlipVertical bool `json:"flip_vertical"`
}

// Defaults returns current local/offline defaults. Paths remain relative in this
// value; Load resolves them from the directory containing the config file.
func Defaults() StoreConfig {
	return StoreConfig{
		SchemaVersion: CurrentSchemaVersion,
		Camera:        CameraSettings{Provider: "fake", Width: 1280, Height: 720, FPS: 30},
		Capture: CaptureSettings{
			Shots: 3, Countdown: "3s", Interval: "1s", SessionDuration: "60s",
			TriggerSources: []string{"touch", "mouse"}, Video: VideoSettings{Enabled: false},
		},
		Frame: FrameSettings{
			ConfigPath:      filepath.Join("frames", "photo-strip-v1.json"),
			AllowedPackages: []string{}, AllowedFilterPresets: []string{},
		},
		Storage: StorageSettings{
			SessionsDir: filepath.Join("data", "sessions"),
			OutputDir:   filepath.Join("data", "output"),
		},
		MediaDelivery: MediaDeliverySettings{Mode: MediaDeliveryModeLocal},
		Payment: PaymentSettings{
			Mode:     PaymentModeNotRequired,
			QR:       PaymentQRSettings{Enabled: false},
			Verifier: PaymentVerifierSettings{Provider: "none"},
		},
		Modules: ModuleSettingsSet{
			Payment:       ModuleSettings{Enabled: false, Locked: true},
			PhotoSession:  ModuleSettings{Enabled: true, Locked: true},
			OutputEditing: ModuleSettings{Enabled: true, Locked: false},
			SaveExport:    ModuleSettings{Enabled: true, Locked: true},
		},
		Export: ExportSettings{
			Local:   LocalExportSettings{Enabled: true},
			Cloud:   CloudExportSettings{Enabled: false, Provider: "none"},
			Printer: PrinterExportSettings{Enabled: false},
		},
		Printer: PrinterSettings{
			Enabled: false, Orientation: PrinterOrientationPortrait,
		},
	}
}

// Load reads a strict JSON config. Unknown properties, multiple JSON documents,
// oversized files and unsupported schema versions are rejected. Schema v1 is
// migrated in memory to the current version; Load never rewrites the source.
// Missing fields inherit defaults, and relative paths resolve from the config
// file's directory.
func Load(path string) (StoreConfig, error) {
	var cfg StoreConfig
	path = strings.TrimSpace(path)
	if path == "" {
		return cfg, errors.New("store config path is required")
	}
	file, err := os.Open(path)
	if err != nil {
		return cfg, fmt.Errorf("open store config: %w", err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return cfg, fmt.Errorf("stat store config: %w", err)
	}
	if !info.Mode().IsRegular() {
		return cfg, errors.New("store config must be a regular file")
	}
	if info.Size() > maxConfigBytes {
		return cfg, fmt.Errorf("store config exceeds the %d-byte limit", maxConfigBytes)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxConfigBytes+1))
	if err != nil {
		return cfg, fmt.Errorf("read store config: %w", err)
	}
	if len(data) > maxConfigBytes {
		return cfg, fmt.Errorf("store config exceeds the %d-byte limit", maxConfigBytes)
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(data, &envelope); err != nil {
		return cfg, fmt.Errorf("parse store config JSON: %w", err)
	}
	rawVersion, ok := envelope["schema_version"]
	if !ok {
		return cfg, errors.New("store config must include schema_version")
	}
	if strings.TrimSpace(string(rawVersion)) == "" || strings.TrimSpace(string(rawVersion)) == "null" {
		return cfg, errors.New("store config schema_version must be an integer")
	}
	var schemaVersion int
	if err := json.Unmarshal(rawVersion, &schemaVersion); err != nil {
		return cfg, fmt.Errorf("store config schema_version must be an integer: %w", err)
	}
	if schemaVersion < LegacySchemaVersion || schemaVersion > CurrentSchemaVersion {
		return cfg, fmt.Errorf("unsupported store config schema_version %d (supported: %d through %d)", schemaVersion, LegacySchemaVersion, CurrentSchemaVersion)
	}
	if schemaVersion < CurrentSchemaVersion {
		if schemaVersion == LegacySchemaVersion {
			if _, hasPrinter := envelope["printer"]; hasPrinter {
				return cfg, errors.New("store config schema_version 1 cannot contain printer settings; use schema_version 2")
			}
		}
		for _, field := range []string{"modules", "export"} {
			if _, exists := envelope[field]; exists {
				return cfg, fmt.Errorf("store config schema_version %d cannot contain %s settings; use schema_version %d", schemaVersion, field, CurrentSchemaVersion)
			}
		}
		if schemaVersion < PrinterSchemaVersion {
			if _, exists := envelope["printer"]; exists {
				return cfg, errors.New("store config schema_version 1 cannot contain printer settings; use schema_version 2")
			}
		}
		if _, exists := envelope["capture"]; exists {
			var fields map[string]json.RawMessage
			_ = json.Unmarshal(envelope["capture"], &fields)
			for _, field := range []string{"session_duration", "trigger_sources", "video"} {
				if _, found := fields[field]; found && schemaVersion < CurrentSchemaVersion {
					return cfg, fmt.Errorf("store config schema_version %d cannot contain capture.%s", schemaVersion, field)
				}
			}
		}
		if _, exists := envelope["frame"]; exists {
			var fields map[string]json.RawMessage
			_ = json.Unmarshal(envelope["frame"], &fields)
			for _, field := range []string{"allowed_packages", "default_package", "allowed_filter_presets", "default_filter_preset"} {
				if _, found := fields[field]; found && schemaVersion < CurrentSchemaVersion {
					return cfg, fmt.Errorf("store config schema_version %d cannot contain frame.%s", schemaVersion, field)
				}
			}
		}
		if _, exists := envelope["payment"]; exists {
			var fields map[string]json.RawMessage
			_ = json.Unmarshal(envelope["payment"], &fields)
			for _, field := range []string{"qr", "verifier"} {
				if _, found := fields[field]; found {
					return cfg, fmt.Errorf("store config schema_version %d cannot contain payment.%s", schemaVersion, field)
				}
			}
		}
	}

	cfg = Defaults()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return StoreConfig{}, fmt.Errorf("decode store config: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return StoreConfig{}, errors.New("store config must contain exactly one JSON document")
		}
		return StoreConfig{}, fmt.Errorf("read trailing store config data: %w", err)
	}
	if err := migrateStoreConfig(&cfg, schemaVersion); err != nil {
		return StoreConfig{}, err
	}
	cfg.Payment.Mode = normalizePaymentMode(cfg.Payment.Mode)
	if err := cfg.Validate(); err != nil {
		return StoreConfig{}, err
	}

	base, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return StoreConfig{}, fmt.Errorf("resolve store config directory: %w", err)
	}
	cfg.Frame.ConfigPath = resolvePath(base, cfg.Frame.ConfigPath)
	cfg.Storage.SessionsDir = resolvePath(base, cfg.Storage.SessionsDir)
	cfg.Storage.OutputDir = resolvePath(base, cfg.Storage.OutputDir)
	if err := validateLocalStoragePath(cfg.Storage.SessionsDir); err != nil {
		return StoreConfig{}, fmt.Errorf("storage.sessions_dir: %w", err)
	}
	if err := validateLocalStoragePath(cfg.Storage.OutputDir); err != nil {
		return StoreConfig{}, fmt.Errorf("storage.output_dir: %w", err)
	}
	if err := ValidateDistinctStorageRoots(cfg.Storage.SessionsDir, cfg.Storage.OutputDir); err != nil {
		return StoreConfig{}, err
	}
	return cfg, nil
}

func normalizePaymentMode(mode string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == PaymentModeDisabled || mode == "" {
		return PaymentModeNotRequired
	}
	return mode
}

// migrateStoreConfig upgrades older supported schemas in memory. Load never
// rewrites the source file; the next explicit Save persists the current schema.
func migrateStoreConfig(cfg *StoreConfig, sourceVersion int) error {
	if cfg == nil {
		return errors.New("store config is required for migration")
	}
	switch sourceVersion {
	case LegacySchemaVersion:
		cfg.Printer = PrinterSettings{
			Enabled: false, Orientation: PrinterOrientationPortrait,
		}
		if cfg.Payment.Mode == "disabled" {
			cfg.Payment.Mode = PaymentModeNotRequired
		}
		cfg.SchemaVersion = CurrentSchemaVersion
	case PrinterSchemaVersion:
		// Schema v2 did not contain module/export policy. Keep its existing
		// printer settings and derive the independent export switch from them.
		cfg.Export.Printer.Enabled = cfg.Printer.Enabled
		if cfg.Payment.Mode == PaymentModeDisabled {
			cfg.Payment.Mode = PaymentModeNotRequired
		}
		cfg.SchemaVersion = CurrentSchemaVersion
	case CurrentSchemaVersion:
		// Schema v3 already contains explicit module and export policy.
	default:
		return fmt.Errorf("cannot migrate unsupported store config schema_version %d", sourceVersion)
	}
	return nil
}

// Save validates and atomically persists a station config. Paths contained
// inside the config directory are stored relatively to keep station folders
// portable; paths outside it remain absolute.
func Save(path string, cfg StoreConfig) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return errors.New("store config path is required")
	}
	cfg.Payment.Mode = normalizePaymentMode(cfg.Payment.Mode)
	if err := cfg.Validate(); err != nil {
		return err
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve store config path: %w", err)
	}
	base := filepath.Dir(absolutePath)
	resolvedSessions := resolvePath(base, cfg.Storage.SessionsDir)
	resolvedOutput := resolvePath(base, cfg.Storage.OutputDir)
	if err := validateLocalStoragePath(resolvedSessions); err != nil {
		return fmt.Errorf("storage.sessions_dir: %w", err)
	}
	if err := validateLocalStoragePath(resolvedOutput); err != nil {
		return fmt.Errorf("storage.output_dir: %w", err)
	}
	if err := ValidateDistinctStorageRoots(resolvedSessions, resolvedOutput); err != nil {
		return err
	}
	persisted := cfg
	persisted.Frame.ConfigPath = portablePath(base, cfg.Frame.ConfigPath)
	persisted.Storage.SessionsDir = portablePath(base, cfg.Storage.SessionsDir)
	persisted.Storage.OutputDir = portablePath(base, cfg.Storage.OutputDir)

	data, err := json.MarshalIndent(persisted, "", "  ")
	if err != nil {
		return fmt.Errorf("encode store config: %w", err)
	}
	if len(data) > maxConfigBytes {
		return fmt.Errorf("encoded store config exceeds the %d-byte limit", maxConfigBytes)
	}
	if err := os.MkdirAll(base, 0o700); err != nil {
		return fmt.Errorf("create store config directory: %w", err)
	}
	temp, err := os.CreateTemp(base, ".store-config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary store config: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return fmt.Errorf("secure temporary store config: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return fmt.Errorf("write temporary store config: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return fmt.Errorf("flush temporary store config: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close temporary store config: %w", err)
	}
	if err := os.Rename(tempPath, absolutePath); err != nil {
		return fmt.Errorf("replace store config: %w", err)
	}
	return nil
}

func portablePath(base, value string) string {
	if !filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	relative, err := filepath.Rel(base, value)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return filepath.Clean(value)
	}
	return relative
}

func resolvePath(base, value string) string {
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return filepath.Clean(filepath.Join(base, value))
}

// Validate checks currently implemented modes and configuration boundaries.
// Frame-file existence and slot-count matching remain the workflow's job.
func (cfg StoreConfig) Validate() error {
	if cfg.SchemaVersion != CurrentSchemaVersion {
		return fmt.Errorf("unsupported store config schema_version %d (supported: %d)", cfg.SchemaVersion, CurrentSchemaVersion)
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Camera.Provider)) {
	case "fake", "windowsmf", "v4l2":
	default:
		return fmt.Errorf("unsupported camera.provider %q (choose fake, windowsmf or v4l2)", cfg.Camera.Provider)
	}
	if cfg.Camera.Width < 1 || cfg.Camera.Width > maxDimension {
		return fmt.Errorf("camera.width must be between 1 and %d", maxDimension)
	}
	if cfg.Camera.Height < 1 || cfg.Camera.Height > maxDimension {
		return fmt.Errorf("camera.height must be between 1 and %d", maxDimension)
	}
	if math.IsNaN(cfg.Camera.FPS) || math.IsInf(cfg.Camera.FPS, 0) || cfg.Camera.FPS <= 0 || cfg.Camera.FPS > 120 {
		return errors.New("camera.fps must be greater than 0 and at most 120")
	}
	if cfg.Capture.Shots < 1 || cfg.Capture.Shots > maxCaptureShots {
		return fmt.Errorf("capture.shots must be between 1 and %d", maxCaptureShots)
	}
	if _, err := parseDuration("capture.countdown", cfg.Capture.Countdown); err != nil {
		return err
	}
	if _, err := parseDuration("capture.interval", cfg.Capture.Interval); err != nil {
		return err
	}
	if strings.TrimSpace(cfg.Frame.ConfigPath) == "" {
		return errors.New("frame.config_path is required")
	}
	if strings.TrimSpace(cfg.Storage.SessionsDir) == "" {
		return errors.New("storage.sessions_dir is required")
	}
	if strings.TrimSpace(cfg.Storage.OutputDir) == "" {
		return errors.New("storage.output_dir is required")
	}
	if err := validateLocalStoragePath(cfg.Storage.SessionsDir); err != nil {
		return fmt.Errorf("storage.sessions_dir: %w", err)
	}
	if err := validateLocalStoragePath(cfg.Storage.OutputDir); err != nil {
		return fmt.Errorf("storage.output_dir: %w", err)
	}
	if err := ValidateDistinctStorageRoots(cfg.Storage.SessionsDir, cfg.Storage.OutputDir); err != nil {
		return err
	}
	if cfg.Storage.SessionRetentionDays < 0 || cfg.Storage.SessionRetentionDays > 3650 {
		return errors.New("storage.session_retention_days must be 0 (disabled) or between 1 and 3650")
	}
	if cfg.Storage.OutputRetentionDays < 0 || cfg.Storage.OutputRetentionDays > 3650 {
		return errors.New("storage.output_retention_days must be 0 (disabled) or between 1 and 3650")
	}
	if mode := strings.ToLower(strings.TrimSpace(cfg.MediaDelivery.Mode)); mode != MediaDeliveryModeLocal {
		return fmt.Errorf("unsupported media_delivery.mode %q (only local is implemented)", cfg.MediaDelivery.Mode)
	}
	if cfg.MediaDelivery.LinkExpiryMinutes < 0 || cfg.MediaDelivery.LinkExpiryMinutes > 1440 {
		return errors.New("media_delivery.link_expiry_minutes must be 0 (default) or 1 to 1440")
	}
	if cfg.MediaDelivery.DownloadLimit < 0 || cfg.MediaDelivery.DownloadLimit > 20 {
		return errors.New("media_delivery.download_limit must be 0 (default) or 1 to 20")
	}
	if cfg.MediaDelivery.InterfaceIndex != 0 || cfg.MediaDelivery.InterfaceName != "" ||
		cfg.MediaDelivery.Address != "" || cfg.MediaDelivery.ClientSubnet != "" ||
		cfg.MediaDelivery.HTTPRiskAccepted {
		ip := net.ParseIP(strings.TrimSpace(cfg.MediaDelivery.Address))
		_, subnet, subnetErr := net.ParseCIDR(strings.TrimSpace(cfg.MediaDelivery.ClientSubnet))
		if cfg.MediaDelivery.InterfaceIndex <= 0 || strings.TrimSpace(cfg.MediaDelivery.InterfaceName) == "" ||
			ip == nil || ip.To4() == nil || subnetErr != nil || !lan.IsPrivateSubnet(subnet) ||
			!subnet.Contains(ip) || !cfg.MediaDelivery.HTTPRiskAccepted {
			return errors.New("media_delivery LAN selection must contain a private IPv4 interface, matching subnet and HTTP risk acknowledgement")
		}
	}
	if mode := strings.ToLower(strings.TrimSpace(cfg.Payment.Mode)); mode != PaymentModeNotRequired {
		return fmt.Errorf("unsupported payment.mode %q (only not_required is implemented)", cfg.Payment.Mode)
	}
	if !cfg.Modules.SaveExport.Enabled {
		return errors.New("modules.save_export must remain enabled while local output is the required delivery baseline")
	}
	if cfg.Modules.Payment.Enabled {
		return errors.New("modules.payment cannot be enabled until a trusted payment verifier is implemented")
	}
	if _, err := parsePositiveDuration("capture.session_duration", cfg.Capture.SessionDuration); err != nil {
		return err
	}
	if len(cfg.Capture.TriggerSources) == 0 {
		return errors.New("capture.trigger_sources must include at least one supported source")
	}
	seenTriggers := map[string]bool{}
	for _, source := range cfg.Capture.TriggerSources {
		source = strings.TrimSpace(source)
		if source != "touch" && source != "mouse" && source != "accessory" {
			return fmt.Errorf("unsupported capture.trigger_sources entry %q", source)
		}
		if seenTriggers[source] {
			return fmt.Errorf("duplicate capture.trigger_sources entry %q", source)
		}
		seenTriggers[source] = true
	}
	if cfg.Capture.Video.Enabled {
		return errors.New("capture.video.enabled requires a supported recording capability; none is implemented")
	}
	if cfg.Payment.QR.Enabled && strings.TrimSpace(cfg.Payment.QR.Payload) == "" {
		return errors.New("payment.qr.payload is required when payment.qr.enabled is true")
	}
	if cfg.Payment.Verifier.Provider != "none" || cfg.Payment.Verifier.EndpointRef != "" {
		return errors.New("payment verifier configuration is unsupported until a trusted provider is implemented")
	}
	if !cfg.Export.Local.Enabled {
		return errors.New("export.local.enabled must remain true")
	}
	if cfg.Export.Cloud.Enabled || cfg.Export.Cloud.Provider != "none" || cfg.Export.Cloud.TargetRef != "" {
		return errors.New("cloud export is not implemented")
	}
	if cfg.Export.Printer.Enabled && !cfg.Printer.Enabled {
		return errors.New("export.printer.enabled requires printer.enabled and a configured queue")
	}
	if err := validateStringAllowlist("frame.allowed_packages", cfg.Frame.AllowedPackages); err != nil {
		return err
	}
	if err := validateStringAllowlist("frame.allowed_filter_presets", cfg.Frame.AllowedFilterPresets); err != nil {
		return err
	}
	if cfg.Frame.DefaultPackage != "" && !containsString(cfg.Frame.AllowedPackages, cfg.Frame.DefaultPackage) {
		return errors.New("frame.default_package must belong to frame.allowed_packages")
	}
	if cfg.Frame.DefaultFilterPreset != "" && !containsString(cfg.Frame.AllowedFilterPresets, cfg.Frame.DefaultFilterPreset) {
		return errors.New("frame.default_filter_preset must belong to frame.allowed_filter_presets")
	}
	if err := validatePrinterSettings(cfg.Printer); err != nil {
		return err
	}
	return nil
}

func validateStringAllowlist(field string, values []string) error {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if value == "" || value != strings.TrimSpace(value) || containsControlCharacters(value) {
			return fmt.Errorf("%s entries must be non-empty, trimmed identifiers without control characters", field)
		}
		if seen[value] {
			return fmt.Errorf("%s contains duplicate identifier %q", field, value)
		}
		seen[value] = true
	}
	return nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func validatePrinterSettings(settings PrinterSettings) error {
	if settings.QueueName != strings.TrimSpace(settings.QueueName) ||
		len(settings.QueueName) > 256 || containsControlCharacters(settings.QueueName) {
		return errors.New("printer.queue_name must be trimmed, contain no control characters and be at most 256 bytes")
	}
	formUnits := len(utf16.Encode([]rune(settings.MediaForm)))
	if settings.MediaForm != strings.TrimSpace(settings.MediaForm) ||
		len(settings.MediaForm) > 128 || formUnits > 31 || containsControlCharacters(settings.MediaForm) {
		return errors.New("printer.media_form must be trimmed, contain no control characters and fit within the 31 UTF-16 code units available in DEVMODEW")
	}
	switch settings.Orientation {
	case PrinterOrientationPortrait, PrinterOrientationLandscape:
	default:
		return fmt.Errorf("unsupported printer.orientation %q (choose portrait or landscape)", settings.Orientation)
	}
	if settings.Enabled {
		if settings.QueueName == "" {
			return errors.New("printer.queue_name is required when printer.enabled is true")
		}
		if settings.MediaForm == "" {
			return errors.New("printer.media_form is required when printer.enabled is true")
		}
	}
	return nil
}

func containsControlCharacters(value string) bool {
	return strings.IndexFunc(value, unicode.IsControl) >= 0
}

func (cfg StoreConfig) CountdownDuration() (time.Duration, error) {
	return parseDuration("capture.countdown", cfg.Capture.Countdown)
}

func (cfg StoreConfig) IntervalDuration() (time.Duration, error) {
	return parseDuration("capture.interval", cfg.Capture.Interval)
}

// SessionDuration returns the configured active capture window. Unlike the
// countdown and inter-shot interval, its maximum is a product policy decision
// and is intentionally not constrained by maxDuration.
func (cfg StoreConfig) SessionDuration() (time.Duration, error) {
	return parsePositiveDuration("capture.session_duration", cfg.Capture.SessionDuration)
}

func parseDuration(field, value string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, fmt.Errorf("%s is required (use \"0s\" to disable)", field)
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a Go duration such as \"3s\" or \"0s\": %w", field, err)
	}
	if duration < 0 || duration > maxDuration {
		return 0, fmt.Errorf("%s must be between 0 and %s", field, maxDuration)
	}
	return duration, nil
}

// parsePositiveDuration validates a session window independently of the
// shorter countdown/interval limit. time.Duration's int64 range is the bound;
// product-level maximums remain a separately reviewable policy decision.
func parsePositiveDuration(field, value string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, fmt.Errorf("%s is required", field)
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid Go duration: %w", field, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("%s must be greater than 0", field)
	}
	return duration, nil
}

// ValidateLocalStoragePath checks an absolute or working-directory-relative
// storage root against the current platform's known network-filesystem rules.
// Call it again near the time of output creation; config validation alone
// cannot protect against mounts or directory links changing while the app runs.
func ValidateLocalStoragePath(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return errors.New("storage path is required")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve storage path: %w", err)
	}
	return validateLocalStoragePath(absolute)
}
