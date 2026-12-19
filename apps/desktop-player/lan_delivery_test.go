package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/delivery"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

func TestLANDeliveryConfigurationRequiresOperator(t *testing.T) {
	app := NewApp()
	app.ctx = context.Background() // Model a running Wails host without an authenticated operator.
	if _, err := app.ListLANInterfaces(); err == nil {
		t.Fatal("expected LAN interface discovery to require Operator Mode")
	}
	if _, err := app.GetLANDeliverySelection(); err == nil {
		t.Fatal("expected reading LAN delivery selection to require Operator Mode")
	}
	if _, err := app.SaveLANDeliverySelection(LANDeliverySelection{}); err == nil {
		t.Fatal("expected saving LAN delivery selection to require Operator Mode")
	}
	if _, err := app.GetLANListenerStatus(); err == nil {
		t.Fatal("expected listener status to require Operator Mode")
	}
	for _, enabled := range []bool{true, false} {
		if err := app.SetLANListenerEnabled(enabled); err == nil {
			t.Fatal("expected changing listener state to require Operator Mode")
		}
	}
}

type testLANListener struct {
	running bool
	cleanup bool
	stopErr error
	grant   func(string, string, time.Duration, time.Time) (delivery.GuestDelivery, error)
}

func (l *testLANListener) Start() error {
	l.running = true
	return nil
}

func (l *testLANListener) Stop(context.Context) error {
	l.running = false
	l.cleanup = l.stopErr != nil
	return l.stopErr
}

func (l *testLANListener) Status() (bool, bool) { return l.running, l.cleanup }

func (l *testLANListener) CreateGrant(id, artifact string, ttl time.Duration, now time.Time) (delivery.GuestDelivery, error) {
	return l.grant(id, artifact, ttl, now)
}

func TestLANDeliveryListenerIsExplicitAndRecoversCleanup(t *testing.T) {
	app := NewApp()
	app.playerDataDir = t.TempDir()
	candidate := delivery.LANInterface{Index: 4, Name: "Guest Wi-Fi", Address: "192.168.20.10", ClientSubnet: "192.168.20.0/24"}
	discover := func() ([]delivery.LANInterface, error) { return []delivery.LANInterface{candidate}, nil }
	selection := LANDeliverySelection{
		InterfaceIndex: candidate.Index, InterfaceName: candidate.Name, Address: candidate.Address,
		ClientSubnet: candidate.ClientSubnet, HTTPRiskAccepted: true, LinkExpiryMinutes: 45, DownloadLimit: 7,
	}
	listener := &testLANListener{}
	factory := func(scope delivery.FirewallConfig, path string, _ delivery.ArtifactResolver, limit int) (lanListener, error) {
		if scope.InterfaceName != selection.InterfaceName || scope.Address.String() != selection.Address ||
			scope.ClientNetwork.String() != selection.ClientSubnet || scope.Port != lanListenerPort ||
			path != filepath.Join(app.playerDataDir, "lan-grants.json") || limit != 7 {
			t.Fatalf("unexpected scope %+v or path %q", scope, path)
		}
		return listener, nil
	}
	if err := app.setLANListenerEnabled(true, discover, factory); err == nil {
		t.Fatal("start without saved selection succeeded")
	}
	if _, err := app.saveLANDeliverySelection(selection, discover); err != nil {
		t.Fatal(err)
	}
	if status, err := app.GetLANListenerStatus(); err != nil || status != (LANListenerStatus{}) {
		t.Fatalf("saving alone changed listener state: %+v, %v", status, err)
	}
	candidate.ClientSubnet = "192.168.20.0/25"
	if err := app.setLANListenerEnabled(true, discover, factory); err == nil {
		t.Fatal("start with changed subnet succeeded")
	}
	candidate.ClientSubnet = selection.ClientSubnet
	if err := app.setLANListenerEnabled(true, discover, factory); err != nil {
		t.Fatal(err)
	}
	if status, err := app.GetLANListenerStatus(); err != nil || !status.Running {
		t.Fatalf("start status: %+v, %v", status, err)
	}
	if _, err := app.saveLANDeliverySelection(selection, discover); err == nil {
		t.Fatal("saved a selection while the listener was running")
	}
	listener.stopErr = errors.New("firewall removal failed")
	if err := app.closeLANListener(); !errors.Is(err, listener.stopErr) {
		t.Fatalf("close with pending cleanup: %v", err)
	}
	if status, err := app.GetLANListenerStatus(); err != nil || status.Running || !status.CleanupRequired {
		t.Fatalf("cleanup status: %+v, %v", status, err)
	}
	if err := app.setLANListenerEnabled(true, discover, factory); err == nil {
		t.Fatal("restarted with pending cleanup")
	}
	listener.stopErr = nil
	if err := app.SetLANListenerEnabled(false); err != nil {
		t.Fatal(err)
	}
	if status, err := app.GetLANListenerStatus(); err != nil || status != (LANListenerStatus{}) {
		t.Fatalf("stop status: %+v, %v", status, err)
	}
	restarted := NewApp()
	restarted.playerDataDir = app.playerDataDir
	saved, err := restarted.GetLANDeliverySelection()
	if err != nil || saved.Mode != "local" {
		t.Fatalf("saved mode after start/stop: %q, %v", saved.Mode, err)
	}
	if status, err := restarted.GetLANListenerStatus(); err != nil || status != (LANListenerStatus{}) {
		t.Fatalf("restart status: %+v, %v", status, err)
	}
}

func TestLANDeliveryRejectsOutOfRangePolicy(t *testing.T) {
	app := NewApp()
	app.playerDataDir = t.TempDir()
	candidate := delivery.LANInterface{Index: 4, Name: "Guest Wi-Fi", Address: "192.168.20.10", ClientSubnet: "192.168.20.0/24"}
	discover := func() ([]delivery.LANInterface, error) { return []delivery.LANInterface{candidate}, nil }
	selection := LANDeliverySelection{InterfaceIndex: 4, InterfaceName: candidate.Name, Address: candidate.Address, ClientSubnet: candidate.ClientSubnet, HTTPRiskAccepted: true}
	for _, policy := range [][2]int{{-1, 3}, {1441, 3}, {15, -1}, {15, 21}} {
		selection.LinkExpiryMinutes, selection.DownloadLimit = policy[0], policy[1]
		if _, err := app.saveLANDeliverySelection(selection, discover); err == nil {
			t.Fatalf("accepted policy %v", policy)
		}
	}
}

func TestGuestPhotoDownloadUsesOnlyCurrentFinalizedLocalOutput(t *testing.T) {
	app := NewApp()
	app.playerDataDir = t.TempDir()
	if err := app.preparePlayerPaths(); err != nil {
		t.Fatal(err)
	}
	current := "0123456789abcdef0123456789abcdef"
	other := "fedcba9876543210fedcba9876543210"
	currentDir, manifest := seedInterruptedWailsSession(t, app, current, session.PhaseOutputFinalized, app.playerShotCount, true)
	_, otherManifest := seedInterruptedWailsSession(t, app, other, session.PhaseOutputFinalized, app.playerShotCount, true)
	app.stationConfig.MediaDelivery.LinkExpiryMinutes = 45
	app.ctx = context.Background()
	app.player = PlayerSession{ID: current, CustomerToken: "current-preview-token", State: string(session.Completed), OutputPath: manifest.OutputPath}
	if result, err := app.GetGuestPhotoDownload(app.player.CustomerToken); err != nil || result != nil {
		t.Fatalf("local-only returned a guest download: result=%+v err=%v", result, err)
	}
	var calls int
	var expiresAt time.Time
	testURL := "http://192.168.1.2:8765/d/" + strings.Repeat("b", 64)
	app.lanService = &testLANListener{running: true, grant: func(id, artifact string, ttl time.Duration, now time.Time) (delivery.GuestDelivery, error) {
		calls++
		if id != current || artifact != guestPhotoArtifactID || ttl != 45*time.Minute {
			t.Fatalf("unexpected scope or TTL: %s %s %s", id, artifact, ttl)
		}
		path, err := resolveGuestPhoto(app.workDir, app.outputDir, id, artifact)
		if err != nil {
			return delivery.GuestDelivery{}, err
		}
		if path != app.player.OutputPath {
			t.Fatalf("resolved %q, want %q", path, app.player.OutputPath)
		}
		expiresAt = now.UTC().Add(ttl)
		return delivery.GuestDelivery{URL: testURL, ExpiresAt: expiresAt}, nil
	}}
	for _, invalid := range []string{"", current, other, "previous-preview-token"} {
		if _, err := app.GetGuestPhotoDownload(invalid); !errors.Is(err, delivery.ErrGrantUnavailable) {
			t.Fatalf("unauthorized token accepted: %v", err)
		}
	}
	app.player.OutputPath = ""
	if _, err := app.GetGuestPhotoDownload(app.player.CustomerToken); !errors.Is(err, delivery.ErrGrantUnavailable) || calls != 0 {
		t.Fatalf("guest grant attempted before Local Save: calls=%d err=%v", calls, err)
	}
	app.player.OutputPath = manifest.OutputPath
	result, err := app.GetGuestPhotoDownload(app.player.CustomerToken)
	if err != nil || result == nil || result.ExpiresAt != expiresAt.Format(time.RFC3339Nano) {
		t.Fatalf("expected valid expiring QR: err=%v", err)
	}
	data, ok := strings.CutPrefix(result.QRDataURL, "data:image/png;base64,")
	_, imageErr := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	if !ok || imageErr != nil {
		t.Fatalf("invalid QR PNG: %v", imageErr)
	}
	writeGuestQRTestReport(t, "binding-fixture", *result, testURL)
	manifest.OutputPath = otherManifest.OutputPath
	if err := session.WriteManifest(currentDir, manifest); err != nil {
		t.Fatal(err)
	}
	if _, err := app.GetGuestPhotoDownload(app.player.CustomerToken); !errors.Is(err, delivery.ErrGrantUnavailable) {
		t.Fatalf("manifest pointed at another session's photo: %v", err)
	}
	if _, err := resolveGuestPhoto(app.workDir, app.outputDir, other, "rendered.jpg"); !errors.Is(err, delivery.ErrGrantUnavailable) {
		t.Fatalf("unexpected artifact accepted: %v", err)
	}
}

func TestLiveWailsLANListener(t *testing.T) {
	if os.Getenv("PHOTOBOOTH_LAN_LISTENER_SMOKE") != "1" {
		t.Skip("requires explicit opt-in on an authorized firewall test host")
	}
	app := NewApp()
	app.playerDataDir = t.TempDir()
	candidates, err := app.ListLANInterfaces()
	if err != nil {
		t.Fatal(err)
	}
	var chosen LANDeliverySelection
	for _, candidate := range candidates {
		if candidate.Name == os.Getenv("PHOTOBOOTH_FIREWALL_TEST_INTERFACE") &&
			candidate.Address == os.Getenv("PHOTOBOOTH_FIREWALL_TEST_ADDRESS") {
			chosen = LANDeliverySelection{
				InterfaceIndex: candidate.Index, InterfaceName: candidate.Name, Address: candidate.Address,
				ClientSubnet: candidate.ClientSubnet, HTTPRiskAccepted: true, LinkExpiryMinutes: 2, DownloadLimit: 5,
			}
			break
		}
	}
	if _, err := app.SaveLANDeliverySelection(chosen); err != nil {
		t.Fatalf("save live test selection: %v", err)
	}
	target := net.JoinHostPort(chosen.Address, fmt.Sprint(lanListenerPort))
	requireLocalOnly := func(booth *App) {
		t.Helper()
		selection, err := booth.GetLANDeliverySelection()
		if err != nil || selection.Mode != "local" {
			t.Fatalf("persisted mode = %q, err = %v", selection.Mode, err)
		}
		status, err := booth.GetLANListenerStatus()
		if err != nil || status != (LANListenerStatus{}) {
			t.Fatalf("local-only listener status = %+v, err = %v", status, err)
		}
		if conn, err := net.DialTimeout("tcp4", target, time.Second); err == nil {
			conn.Close()
			t.Fatal("LAN socket accepted connections in local-only mode")
		}
	}
	requireLocalOnly(app)
	t.Cleanup(func() {
		if err := app.closeLANListener(); err != nil {
			t.Errorf("cleanup live LAN test: %v", err)
		}
	})
	if err := app.SetLANListenerEnabled(true); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	fetch := func(url string, wantStatus int, want []byte) {
		t.Helper()
		response, err := client.Get(url)
		if err != nil {
			t.Fatal("could not connect to the test listener")
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil || response.StatusCode != wantStatus {
			t.Fatalf("HTTP %d, want %d; read error = %v", response.StatusCode, wantStatus, err)
		}
		if want != nil && (!bytes.Equal(body, want) || response.Header.Get("Content-Type") != "image/jpeg" ||
			response.Header.Get("Content-Disposition") != `attachment; filename="photobooth.jpg"` ||
			response.Header.Get("Cache-Control") != "no-store") {
			t.Fatal("download did not return the expected JPEG attachment")
		}
	}
	fetch("http://"+target+"/", http.StatusNotFound, nil)

	// Distinct generated JPEGs and durable manifests exercise the same Wails
	// grant binding and download route without a camera or any guest data.
	var firstURL string
	for i, fixture := range []color.RGBA{{R: 200, A: 255}, {B: 210, A: 255}} {
		id := fmt.Sprintf("%032x", i+1)
		_, manifest := seedInterruptedWailsSession(t, app, id, session.PhaseOutputFinalized, app.playerShotCount, true)
		photo := writeLANFixture(t, manifest.OutputPath, fixture)
		token, err := newCustomerSessionToken()
		if err != nil {
			t.Fatal(err)
		}
		app.player = PlayerSession{ID: id, CustomerToken: token, State: string(session.Completed), OutputPath: manifest.OutputPath}
		app.ctx = context.Background()
		issuedAt := time.Now()
		qr, err := app.GetGuestPhotoDownload(token)
		app.ctx = nil
		if err != nil || qr == nil {
			t.Fatalf("issue QR for saved fixture %d: %v", i+1, err)
		}
		grant, err := app.lanService.CreateGrant(id, guestPhotoArtifactID, delivery.DefaultGrantTTL, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if grant.ExpiresAt.Before(issuedAt.Add(2*time.Minute)) || grant.ExpiresAt.After(time.Now().Add(2*time.Minute)) ||
			qr.ExpiresAt != grant.ExpiresAt.Format(time.RFC3339Nano) {
			t.Fatal("customer QR did not use the configured two-minute grant")
		}
		writeGuestQRTestReport(t, fmt.Sprintf("fixture-%d", i+1), *qr, grant.URL)
		if i == 0 {
			firstURL = grant.URL
		} else if grant.URL == firstURL {
			t.Fatal("two sessions received the same URL")
		}
		for lookup := 0; lookup < 5; lookup++ {
			fetch(grant.URL, http.StatusOK, photo)
		}
		fetch(grant.URL, http.StatusNotFound, nil)
	}
	t.Log("two finalized sessions downloaded the correct JPEG; sixth GET returned 404 for each")

	expiringID := fmt.Sprintf("%032x", 3)
	_, manifest := seedInterruptedWailsSession(t, app, expiringID, session.PhaseOutputFinalized, app.playerShotCount, true)
	expiring, err := app.lanService.CreateGrant(expiringID, guestPhotoArtifactID, time.Second, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	photo, err := os.ReadFile(manifest.OutputPath)
	if err != nil {
		t.Fatal(err)
	}
	fetch(expiring.URL, http.StatusOK, photo)
	time.Sleep(time.Until(expiring.ExpiresAt) + 25*time.Millisecond)
	fetch(expiring.URL, http.StatusNotFound, nil)
	t.Log("short-lived test grant returned 404 after expiry")

	if err := app.SetLANListenerEnabled(false); err != nil {
		t.Fatal(err)
	}
	restarted := NewApp()
	restarted.playerDataDir = app.playerDataDir
	requireLocalOnly(restarted)
	t.Log("reloaded station mode stayed local; listener was closed")
}

func writeGuestQRTestReport(t *testing.T, fixture string, qr GuestPhotoDownload, url string) {
	t.Helper()
	reportDir := os.Getenv("PHOTOBOOTH_LAN_QR_REPORT_DIR")
	if reportDir == "" {
		return
	}
	encoded, ok := strings.CutPrefix(qr.QRDataURL, "data:image/png;base64,")
	if !ok {
		t.Fatal("QR is not an inline PNG")
	}
	qrPNG, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(reportDir, fixture)
	if err := os.WriteFile(name+".png", qrPNG, 0o600); err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x\n", sha256.Sum256([]byte(url)))
	if err := os.WriteFile(name+".sha256", []byte(digest), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLANDeliverySaveReloadsOnlyReviewedNetwork(t *testing.T) {
	app := NewApp()
	app.playerDataDir = t.TempDir()
	candidate := delivery.LANInterface{
		Index: 4, Name: "Guest Wi-Fi", Address: "192.168.20.10", ClientSubnet: "192.168.20.0/24",
	}
	discover := func() ([]delivery.LANInterface, error) {
		return []delivery.LANInterface{candidate}, nil
	}
	selection := LANDeliverySelection{
		InterfaceIndex: candidate.Index, InterfaceName: candidate.Name,
		Address: candidate.Address, ClientSubnet: candidate.ClientSubnet,
		HTTPRiskAccepted: true, LinkExpiryMinutes: 45, DownloadLimit: 7, Mode: "lan",
	}
	saved, err := app.saveLANDeliverySelection(selection, discover)
	if err != nil {
		t.Fatal(err)
	}
	want := selection
	want.Mode = "local"
	if saved != want {
		t.Fatalf("saved selection = %+v, want %+v", saved, want)
	}

	candidate.ClientSubnet = "192.168.20.0/25"
	if _, err := app.saveLANDeliverySelection(selection, discover); err == nil {
		t.Fatal("stale network selection was accepted")
	}
	selection.ClientSubnet = candidate.ClientSubnet
	selection.HTTPRiskAccepted = false
	if _, err := app.saveLANDeliverySelection(selection, discover); err == nil {
		t.Fatal("network selection without HTTP acknowledgement was accepted")
	}

	restarted := NewApp()
	restarted.playerDataDir = app.playerDataDir
	got, err := restarted.GetLANDeliverySelection()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("reloaded selection = %+v, want %+v", got, want)
	}
}

func writeLANFixture(t *testing.T, path string, fixture color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 48, 48))
	for y := 0; y < 48; y++ {
		for x := 0; x < 48; x++ {
			img.SetRGBA(x, y, fixture)
		}
	}
	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, img, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, photo.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return photo.Bytes()
}
