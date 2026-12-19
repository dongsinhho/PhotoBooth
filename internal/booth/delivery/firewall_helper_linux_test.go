//go:build linux

package delivery

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

func TestLinuxHelperRejectsUntrustedLocation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "helper")
	if err := os.WriteFile(path, []byte("fixture"), 0o777); err != nil { t.Fatal(err) }
	if err := trustedLinuxHelper(path); err == nil { t.Fatal("accepted helper under a writable temporary directory") }
}

func TestLinuxLANLeaseRefusesActiveHelper(t *testing.T) {
	gate, err := net.Listen("unix", linuxLANHelperGate)
	if err != nil {
		t.Fatal(err)
	}
	if lease, err := acquireLANLease(); err == nil {
		_ = lease.Close()
		_ = gate.Close()
		t.Fatal("lease ignored active helper")
	}
	if err := gate.Close(); err != nil {
		t.Fatal(err)
	}
	lease, err := acquireLANLease()
	if err != nil {
		t.Fatal(err)
	}
	if err := lease.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestLinuxHelperGateCanSurviveParentDescriptorClose(t *testing.T) {
	gate, err := net.Listen("unix", linuxLANHelperGate)
	if err != nil {
		t.Fatal(err)
	}
	file, err := gate.(*net.UnixListener).File()
	if err != nil {
		_ = gate.Close()
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sleep", "30")
	cmd.ExtraFiles = []*os.File{file}
	if err := cmd.Start(); err != nil {
		_ = file.Close()
		_ = gate.Close()
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	_ = file.Close()
	_ = gate.Close()
	if lease, err := acquireLANLease(); err == nil {
		_ = lease.Close()
		t.Fatal("inherited helper gate did not remain held")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	lease, err := acquireLANLease()
	if err != nil {
		t.Fatal(err)
	}
	_ = lease.Close()
}

func TestLinuxHelperRejectsMismatchedParentIdentity(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("root is needed to exercise helper entry")
	}
	err := RunLinuxFirewallHelper([]string{strconv.Itoa(os.Getppid()), "0", "-w", "5", "-S"})
	if err == nil {
		t.Fatal("accepted incorrect parent start time")
	}
}

func TestLinuxHelperRejectsWrongAuthorizedUID(t *testing.T) {
	if os.Geteuid() != 0 { t.Skip("root is needed to exercise helper entry") }
	start, err := linuxProcessStart(os.Getppid()); if err != nil { t.Fatal(err) }
	t.Setenv("PKEXEC_UID", "4294967294")
	if err := RunLinuxFirewallHelper([]string{strconv.Itoa(os.Getppid()), start, "-w", "5", "-S"}); err == nil { t.Fatal("accepted a mismatched authorization identity") }
}

func TestLinuxHelperValidatesNarrowScope(t *testing.T) {
	m := &FirewallManager{ruleID: "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA"}
	args := m.linuxRule("-A", testFirewallConfig())
	if !validLinuxFirewallCommand(iptablesExecutable, args) || !validLinuxHelperScope(args) {
		t.Fatal("valid scoped command refused")
	}
	for _, tc := range []struct {
		index int
		value string
	}{{5, "eth+"}, {7, "0.0.0.0/0"}, {9, "8.8.8.8/32"}, {13, "80"}, {17, "other-rule"}} {
		bad := append([]string(nil), args...)
		bad[tc.index] = tc.value
		if validLinuxHelperScope(bad) {
			t.Fatalf("accepted unsafe parameter %d=%q", tc.index, tc.value)
		}
	}
}

func TestLinuxProcessStartIdentity(t *testing.T) {
	start, err := linuxProcessStart(os.Getpid())
	if err != nil || start == "" {
		t.Fatalf("own process identity: %q, %v", start, err)
	}
	if _, err := linuxProcessStart(2147483647); err == nil {
		t.Fatal("missing process accepted")
	}
}
