//go:build windows

package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/delivery"
	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

// Opt-in separate-device smoke. The report directory is disposable and must
// be private to the operator; it temporarily contains a bearer URL.
func TestLiveWailsExternalLAN(t *testing.T) {
	if os.Getenv("PHOTOBOOTH_LAN_EXTERNAL_SMOKE") != "1" {
		t.Skip("requires a separate authorized LAN client")
	}
	report := os.Getenv("PHOTOBOOTH_LAN_EXTERNAL_REPORT_DIR")
	if info, err := os.Stat(report); err != nil || !info.IsDir() {
		t.Fatal("a disposable report directory is required")
	}
	app := NewApp()
	app.playerDataDir = t.TempDir()
	candidates, err := delivery.DiscoverLANInterfaces()
	if err != nil {
		t.Fatal(err)
	}
	var selected LANDeliverySelection
	for _, c := range candidates {
		if c.Name == os.Getenv("PHOTOBOOTH_FIREWALL_TEST_INTERFACE") && c.Address == os.Getenv("PHOTOBOOTH_FIREWALL_TEST_ADDRESS") {
			selected = LANDeliverySelection{InterfaceIndex: c.Index, InterfaceName: c.Name, Address: c.Address, ClientSubnet: c.ClientSubnet, HTTPRiskAccepted: true}
			break
		}
	}
	if _, err := app.SaveLANDeliverySelection(selected); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.closeLANListener(); err != nil {
			t.Errorf("stop listener: %v", err)
		}
	})
	if err := app.SetLANListenerEnabled(true); err != nil {
		t.Fatal(err)
	}
	id := "11223344556677889900112233445566"
	_, manifest := seedInterruptedWailsSession(t, app, id, session.PhaseOutputFinalized, app.playerShotCount, true)
	photo := writeLANFixture(t, manifest.OutputPath, color.RGBA{G: 180, B: 70, A: 255})
	token, err := newCustomerSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	app.player = PlayerSession{ID: id, CustomerToken: token, State: string(session.Completed), OutputPath: manifest.OutputPath}
	app.ctx = context.Background()
	qr, err := app.GetGuestPhotoDownload(token)
	app.ctx = nil
	if err != nil || qr == nil {
		t.Fatalf("issue guest QR: %v", err)
	}
	grant, err := app.lanService.CreateGrant(id, guestPhotoArtifactID, delivery.DefaultGrantTTL, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	urlPath := filepath.Join(report, "url.txt")
	t.Cleanup(func() { _ = os.Remove(urlPath) })
	if err := os.WriteFile(urlPath, []byte(grant.URL), 0o600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(photo)
	if err := os.WriteFile(filepath.Join(report, "expected.sha256"), []byte(fmt.Sprintf("%x", digest)), 0o600); err != nil {
		t.Fatal(err)
	}
	fmt.Println("EXTERNAL_LAN_READY")
	for deadline := time.Now().Add(3 * time.Minute); time.Now().Before(deadline); time.Sleep(250 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(report, "done")); err == nil {
			return
		}
	}
	t.Fatal("external client did not signal completion")
}
