//go:build windows

package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/delivery"
)

// This opt-in integration test uses the real Wails App bindings in separate
// processes, not a Wails window. Run elevated on an authorized test host.
func TestLiveWailsLANCrashRecovery(t *testing.T) {
	if os.Getenv("PHOTOBOOTH_LAN_LISTENER_SMOKE") != "1" {
		t.Skip("requires explicit live LAN opt-in")
	}
	address := os.Getenv("PHOTOBOOTH_FIREWALL_TEST_ADDRESS")
	if address == "" || os.Getenv("PHOTOBOOTH_FIREWALL_TEST_INTERFACE") == "" {
		t.Fatal("select a test interface and address")
	}
	target := net.JoinHostPort(address, fmt.Sprint(lanListenerPort))
	if conn, err := net.DialTimeout("tcp4", target, time.Second); err == nil {
		_ = conn.Close()
		t.Fatal("test port is already listening")
	}
	root := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestLiveWailsLANCrashChild$", "-test.v")
	cmd.Env = append(os.Environ(), "PHOTOBOOTH_LAN_CRASH_CHILD_DIR="+root)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	app := NewApp()
	app.playerDataDir = root
	childStarted, finished := false, false
	t.Cleanup(func() {
		if status, err := app.GetLANListenerStatus(); err == nil && (status.Running || status.CleanupRequired) {
			if err := app.SetLANListenerEnabled(false); err != nil {
				t.Errorf("cleanup active test listener: %v", err)
			}
		} else if childStarted && !finished {
			if err := app.SetLANListenerEnabled(true); err != nil {
				t.Errorf("recover test rule for cleanup: %v", err)
			} else if err := app.SetLANListenerEnabled(false); err != nil {
				t.Errorf("remove recovered test rule: %v", err)
			}
		}
	})
	ready := make(chan bool, 1)
	go func() {
		s := bufio.NewScanner(stdout)
		for s.Scan() {
			if s.Text() == "WAILS_LAN_READY" {
				ready <- true
				return
			}
		}
		ready <- false
	}()
	select {
	case ok := <-ready:
		if !ok {
			t.Fatal("child failed before starting listener")
		}
	case <-time.After(90 * time.Second):
		t.Fatal("child startup timed out")
	}
	childStarted = true
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	if conn, err := net.DialTimeout("tcp4", target, time.Second); err == nil {
		_ = conn.Close()
		t.Fatal("socket remained open after child exit")
	}
	if err := app.SetLANListenerEnabled(true); err != nil {
		t.Fatalf("start after forced exit: %v", err)
	}
	if status, err := app.GetLANListenerStatus(); err != nil || !status.Running {
		t.Fatalf("recovered listener status: %+v, %v", status, err)
	}
	if err := app.SetLANListenerEnabled(false); err != nil {
		t.Fatalf("stop recovered listener: %v", err)
	}
	finished = true
	if conn, err := net.DialTimeout("tcp4", target, time.Second); err == nil {
		_ = conn.Close()
		t.Fatal("socket remained open after stop")
	}
}

func TestLiveWailsLANCrashChild(t *testing.T) {
	root := os.Getenv("PHOTOBOOTH_LAN_CRASH_CHILD_DIR")
	if root == "" {
		t.Skip("child only")
	}
	app := NewApp()
	app.playerDataDir = root
	defer app.closeLANListener()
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
	if err := app.SetLANListenerEnabled(true); err != nil {
		t.Fatal(err)
	}
	fmt.Println("WAILS_LAN_READY")
	for {
		time.Sleep(time.Hour)
	}
}
