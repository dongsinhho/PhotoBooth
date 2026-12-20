//go:build windows

package delivery

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestLANLeaseWaitsForOtherProcessHelperGate(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestLANHelperGateChild$", "-test.v")
	cmd.Env = append(os.Environ(), "PHOTOBOOTH_GATE_TEST_CHILD=1")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := make(chan bool, 1)
	go func() {
		s := bufio.NewScanner(stdout)
		for s.Scan() {
			if s.Text() == "GATE_READY" {
				ready <- true
				return
			}
		}
		ready <- false
	}()
	select {
	case ok := <-ready:
		if !ok {
			t.Fatal("helper gate child failed")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("helper gate child timed out")
	}
	if lease, err := acquireLANLease(); err == nil {
		_ = lease.Close()
		t.Fatal("lease passed an active helper gate")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	lease, err := acquireLANLease()
	if err != nil {
		t.Fatalf("lease after helper exit: %v", err)
	}
	if err := lease.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestWindowsFirewallCommandRejectsDeadOwner(t *testing.T) {
	sentinel := filepath.Join(t.TempDir(), "must-not-exist")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestWindowsFirewallOwnerChild$", "-test.v")
	cmd.Env = append(os.Environ(), "PHOTOBOOTH_OWNER_TEST_SENTINEL="+sentinel)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := make(chan string, 1)
	go func() {
		s := bufio.NewScanner(stdout)
		for s.Scan() {
			if strings.HasPrefix(s.Text(), "COMMAND:") {
				ready <- strings.TrimPrefix(s.Text(), "COMMAND:")
				return
			}
		}
		ready <- ""
	}()
	var command string
	select {
	case command = <-ready:
		if command == "" {
			t.Fatal("owner child failed")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("owner child timed out")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	systemDir, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	ps := exec.Command(filepath.Join(systemDir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-EncodedCommand", command)
	if output, err := ps.CombinedOutput(); err == nil {
		t.Fatalf("dead owner's command succeeded: %s", output)
	}
	if _, err := os.Stat(sentinel); !os.IsNotExist(err) {
		t.Fatalf("dead owner's command changed sentinel: %v", err)
	}
}

func TestWindowsFirewallOwnerChild(t *testing.T) {
	sentinel := os.Getenv("PHOTOBOOTH_OWNER_TEST_SENTINEL")
	if sentinel == "" {
		t.Skip("child only")
	}
	systemDir, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	command, err := secureFirewallCommand(systemDir, "powershell.exe", []string{"-NoProfile", "-NonInteractive", "-EncodedCommand", encodePowerShell("[IO.File]::WriteAllText(" + psQuote(sentinel) + ",'unexpected')")})
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("COMMAND:" + command)
	for {
		time.Sleep(time.Hour)
	}
}

func TestLANHelperGateChild(t *testing.T) {
	if os.Getenv("PHOTOBOOTH_GATE_TEST_CHILD") != "1" {
		t.Skip("child only")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	name, err := windows.UTF16PtrFromString(windowsLANHelperGate)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateMutex(nil, false, name)
	if err != nil && err != windows.ERROR_ALREADY_EXISTS {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	status, err := windows.WaitForSingleObject(h, 0)
	if err != nil || (status != windows.WAIT_OBJECT_0 && status != windows.WAIT_ABANDONED) {
		t.Fatal("could not acquire helper gate", err)
	}
	defer windows.ReleaseMutex(h)
	fmt.Println("GATE_READY")
	for {
		time.Sleep(time.Hour)
	}
}
