package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"time"

	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/delivery"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
	"github.com/skip2/go-qrcode"
)

const lanListenerPort = 8765
const guestPhotoArtifactID = "final-photo"

type GuestPhotoDownload struct {
	QRDataURL string `json:"qr_data_url"`
	ExpiresAt string `json:"expires_at"`
}

type LANListenerStatus struct {
	Running         bool `json:"running"`
	CleanupRequired bool `json:"cleanup_required"`
}

type lanListener interface {
	Start() error
	Stop(context.Context) error
	Status() (running, cleanupRequired bool)
	CreateGrant(sessionID, artifactID string, ttl time.Duration, now time.Time) (delivery.GuestDelivery, error)
}

// GetGuestPhotoDownload accepts only the current customer's UI capability.
// The listener and resolver choose the artifact without a WebView-supplied ID or path.
func (a *App) GetGuestPhotoDownload(token string) (*GuestPhotoDownload, error) {
	a.cameraLifecycleMu.Lock()
	defer a.cameraLifecycleMu.Unlock()
	if err := a.requireCustomer(); err != nil {
		return nil, err
	}
	sessionID, err := a.resolveCustomerSessionToken(token)
	if err != nil || !isPlayerSessionID(sessionID) {
		return nil, delivery.ErrGrantUnavailable
	}
	a.mu.Lock()
	current := a.player
	expiryMinutes := a.stationConfig.MediaDelivery.LinkExpiryMinutes
	ready := current.ID == sessionID && !a.playerRunning && !a.outputRetrying && current.OutputPath != "" &&
		(current.State == string(session.Completed) || current.State == string(session.PartialSuccess))
	a.mu.Unlock()
	if !ready {
		return nil, delivery.ErrGrantUnavailable
	}

	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	if a.lanService == nil || a.lanClosing {
		return nil, nil
	}
	if running, _ := a.lanService.Status(); !running {
		return nil, nil
	}
	ttl := delivery.DefaultGrantTTL
	if expiryMinutes > 0 {
		ttl = time.Duration(expiryMinutes) * time.Minute
	}
	grant, err := a.lanService.CreateGrant(sessionID, guestPhotoArtifactID, ttl, time.Now())
	if err != nil {
		return nil, delivery.ErrGrantUnavailable
	}
	png, err := qrcode.Encode(grant.URL, qrcode.Medium, 240)
	if err != nil {
		return nil, delivery.ErrGrantUnavailable
	}
	return &GuestPhotoDownload{
		QRDataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
		ExpiresAt: grant.ExpiresAt.Format(time.RFC3339Nano),
	}, nil
}

func resolveGuestPhoto(sessionsRoot, outputRoot, sessionID, artifactID string) (string, error) {
	if artifactID != guestPhotoArtifactID || !isPlayerSessionID(sessionID) {
		return "", delivery.ErrGrantUnavailable
	}
	sessionDir := filepath.Join(sessionsRoot, sessionID)
	if err := stationconfig.ValidateStorageChild(sessionsRoot, sessionDir); err != nil {
		return "", delivery.ErrGrantUnavailable
	}
	manifest, err := session.ReadManifest(sessionDir)
	if err != nil || manifest.Phase != session.PhaseOutputFinalized {
		return "", delivery.ErrGrantUnavailable
	}
	path, err := finalizedPhotoPathAt(outputRoot, sessionID)
	if err != nil || !sameLocalPath(manifest.OutputPath, path) {
		return "", delivery.ErrGrantUnavailable
	}
	return path, nil
}

func (a *App) GetLANListenerStatus() (LANListenerStatus, error) {
	if err := a.requireOperator(); err != nil {
		return LANListenerStatus{}, err
	}
	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	if a.lanService == nil {
		return LANListenerStatus{}, nil
	}
	running, cleanupRequired := a.lanService.Status()
	return LANListenerStatus{Running: running, CleanupRequired: cleanupRequired}, nil
}

func (a *App) SetLANListenerEnabled(enabled bool) error {
	return a.setLANListenerEnabled(enabled, delivery.DiscoverLANInterfaces, func(scope delivery.FirewallConfig, path string, resolve delivery.ArtifactResolver, limit int) (lanListener, error) {
		return delivery.NewLANService(delivery.LANServiceOptions{
			Scope: scope, Firewall: delivery.NewFirewallManager(), GrantStorePath: path,
			Resolve: resolve, DownloadLimit: limit,
		})
	})
}

func (a *App) setLANListenerEnabled(enabled bool, discover func() ([]delivery.LANInterface, error), newListener func(delivery.FirewallConfig, string, delivery.ArtifactResolver, int) (lanListener, error)) error {
	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	if err := a.requireOperator(); err != nil {
		return err
	}
	if a.lanClosing {
		return errors.New("PhotoBooth is closing")
	}
	if !enabled {
		return a.stopLANListenerLocked()
	}
	if a.lanService != nil {
		if running, _ := a.lanService.Status(); running {
			return nil
		}
		return errors.New("stop the LAN listener to finish firewall cleanup before restarting")
	}
	selection, err := a.GetLANDeliverySelection()
	if err != nil {
		return err
	}
	if !selection.HTTPRiskAccepted || selection.InterfaceIndex <= 0 {
		return errors.New("save the reviewed LAN network and HTTP acknowledgement first")
	}
	if err := verifyLANSelection(selection, discover); err != nil {
		return err
	}
	address := net.ParseIP(selection.Address)
	_, subnet, err := net.ParseCIDR(selection.ClientSubnet)
	if err != nil {
		return err
	}
	a.mu.Lock()
	if a.playerRunning || a.settingsSaving || a.outputRetrying || a.retentionBusy {
		a.mu.Unlock()
		return ErrOperatorTransitionBusy
	}
	path := filepath.Join(filepath.Dir(a.settingsPath), "lan-grants.json")
	sessionsRoot, outputRoot := a.workDir, a.outputDir
	downloadLimit := a.stationConfig.MediaDelivery.DownloadLimit
	a.settingsSaving = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.settingsSaving = false
		a.mu.Unlock()
	}()
	service, err := newListener(delivery.FirewallConfig{
		InterfaceName: selection.InterfaceName, Address: address, ClientNetwork: subnet, Port: lanListenerPort,
	}, path, func(sessionID, artifactID string) (string, error) {
		return resolveGuestPhoto(sessionsRoot, outputRoot, sessionID, artifactID)
	}, downloadLimit)
	if err != nil {
		return err
	}
	if err := service.Start(); err != nil {
		if _, cleanup := service.Status(); cleanup {
			a.lanService = service
		}
		return fmt.Errorf("start LAN listener (the operating system must permit firewall changes): %w", err)
	}
	a.lanService = service
	return nil
}

func (a *App) stopLANListenerLocked() error {
	if a.lanService == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := a.lanService.Stop(ctx)
	if _, cleanup := a.lanService.Status(); !cleanup {
		a.lanService = nil
	}
	return err
}

func (a *App) closeLANListener() error {
	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	if err := a.stopLANListenerLocked(); err != nil {
		return err
	}
	a.lanClosing = true
	return nil
}

// LANDeliverySelection is operator-only configuration. Saving it does not
// enable delivery, start a listener or alter firewall policy.
type LANDeliverySelection struct {
	InterfaceIndex    int    `json:"interface_index"`
	InterfaceName     string `json:"interface_name"`
	Address           string `json:"address"`
	ClientSubnet      string `json:"client_subnet"`
	HTTPRiskAccepted  bool   `json:"http_risk_accepted"`
	LinkExpiryMinutes int    `json:"link_expiry_minutes"`
	DownloadLimit     int    `json:"download_limit"`
	Mode              string `json:"mode"`
}

func (a *App) ListLANInterfaces() ([]delivery.LANInterface, error) {
	if err := a.requireOperator(); err != nil {
		return nil, err
	}
	interfaces, err := delivery.DiscoverLANInterfaces()
	if err != nil {
		return nil, errors.New("could not inspect local network interfaces")
	}
	return interfaces, nil
}

func (a *App) GetLANDeliverySelection() (LANDeliverySelection, error) {
	if err := a.requireOperator(); err != nil {
		return LANDeliverySelection{}, err
	}
	if err := a.preparePlayerPaths(); err != nil {
		return LANDeliverySelection{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.stationConfig.MediaDelivery
	if cfg.LinkExpiryMinutes == 0 {
		cfg.LinkExpiryMinutes = 15
	}
	if cfg.DownloadLimit == 0 {
		cfg.DownloadLimit = delivery.DefaultDownloadLimit
	}
	return LANDeliverySelection{
		InterfaceIndex:    cfg.InterfaceIndex,
		InterfaceName:     cfg.InterfaceName,
		Address:           cfg.Address,
		ClientSubnet:      cfg.ClientSubnet,
		HTTPRiskAccepted:  cfg.HTTPRiskAccepted,
		LinkExpiryMinutes: cfg.LinkExpiryMinutes,
		DownloadLimit:     cfg.DownloadLimit,
		Mode:              cfg.Mode,
	}, nil
}

// SaveLANDeliverySelection persists a reviewed interface/subnet selection and
// HTTP risk acknowledgement, while deliberately leaving mode local.
func (a *App) SaveLANDeliverySelection(selection LANDeliverySelection) (LANDeliverySelection, error) {
	return a.saveLANDeliverySelection(selection, delivery.DiscoverLANInterfaces)
}

func (a *App) saveLANDeliverySelection(selection LANDeliverySelection, discover func() ([]delivery.LANInterface, error)) (LANDeliverySelection, error) {
	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	if err := a.requireOperator(); err != nil {
		return LANDeliverySelection{}, err
	}
	if a.lanService != nil || a.lanClosing {
		return LANDeliverySelection{}, errors.New("stop the LAN listener before changing the network")
	}
	if err := a.preparePlayerPaths(); err != nil {
		return LANDeliverySelection{}, err
	}
	if selection.InterfaceIndex <= 0 || strings.TrimSpace(selection.InterfaceName) == "" {
		return LANDeliverySelection{}, errors.New("select an active LAN interface")
	}
	ip := net.ParseIP(strings.TrimSpace(selection.Address))
	if ip == nil || ip.To4() == nil || !ip.IsPrivate() {
		return LANDeliverySelection{}, errors.New("select a private IPv4 address")
	}
	_, subnet, err := net.ParseCIDR(strings.TrimSpace(selection.ClientSubnet))
	if err != nil || subnet == nil || !subnet.Contains(ip) {
		return LANDeliverySelection{}, errors.New("the selected trusted subnet must contain the booth IPv4 address")
	}
	if !selection.HTTPRiskAccepted {
		return LANDeliverySelection{}, errors.New("acknowledge the trusted-LAN HTTP security risk before saving")
	}
	a.mu.Lock()
	if a.playerRunning || a.settingsSaving || a.outputRetrying || a.retentionBusy {
		a.mu.Unlock()
		return LANDeliverySelection{}, errors.New("LAN settings cannot be changed while the booth is busy")
	}
	cfg := a.stationConfig
	configPath := a.settingsPath
	a.settingsSaving = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.settingsSaving = false
		a.mu.Unlock()
	}()

	selection.Address = ip.String()
	selection.ClientSubnet = subnet.String()
	if err := verifyLANSelection(selection, discover); err != nil {
		return LANDeliverySelection{}, err
	}

	if configPath == "" {
		return LANDeliverySelection{}, errors.New("station settings path is not initialized")
	}
	cfg.MediaDelivery.InterfaceIndex = selection.InterfaceIndex
	cfg.MediaDelivery.InterfaceName = selection.InterfaceName
	cfg.MediaDelivery.Address = ip.String()
	cfg.MediaDelivery.ClientSubnet = subnet.String()
	cfg.MediaDelivery.HTTPRiskAccepted = true
	if selection.LinkExpiryMinutes == 0 {
		selection.LinkExpiryMinutes = 15
	}
	if selection.DownloadLimit == 0 {
		selection.DownloadLimit = delivery.DefaultDownloadLimit
	}
	cfg.MediaDelivery.LinkExpiryMinutes = selection.LinkExpiryMinutes
	cfg.MediaDelivery.DownloadLimit = selection.DownloadLimit
	cfg.MediaDelivery.Mode = stationconfig.MediaDeliveryModeLocal
	if err := cfg.Validate(); err != nil {
		return LANDeliverySelection{}, err
	}
	if err := stationconfig.Save(configPath, cfg); err != nil {
		return LANDeliverySelection{}, fmt.Errorf("save LAN delivery selection: %w", err)
	}
	a.mu.Lock()
	a.stationConfig = cfg
	a.mu.Unlock()
	selection.Mode = stationconfig.MediaDeliveryModeLocal
	return selection, nil
}

func verifyLANSelection(selection LANDeliverySelection, discover func() ([]delivery.LANInterface, error)) error {
	candidates, err := discover()
	if err != nil {
		return fmt.Errorf("verify selected network interface: %w", err)
	}
	for _, candidate := range candidates {
		if candidate.Index == selection.InterfaceIndex && candidate.Name == selection.InterfaceName &&
			candidate.Address == selection.Address && candidate.ClientSubnet == selection.ClientSubnet {
			return nil
		}
	}
	return errors.New("selected interface or subnet changed; refresh the interface list and select again")
}
