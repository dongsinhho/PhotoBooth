package delivery

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Run only on an authorized test host with an explicitly selected test scope.
// This test checks residual-rule refusal and cleanup without opening a socket.
func TestLiveLANFirewallScopeAndCleanup(t *testing.T) {
	scope := liveFirewallScope(t)
	rule, unaffected := configureLiveFirewallManager(NewFirewallManager()), configureLiveFirewallManager(NewFirewallManager())
	for _, firewall := range []*FirewallManager{rule, unaffected} {
		t.Cleanup(func() {
			if err := firewall.Remove(scope); err != nil {
				t.Errorf("remove test rule %s: %v", firewall.ruleID, err)
			}
			assertLiveRule(t, firewall.ruleID, false)
		})
	}
	if err := rule.Apply(scope); err != nil {
		t.Fatalf("apply first test rule: %v", err)
	}
	assertLiveRule(t, rule.ruleID, true)
	if err := unaffected.Apply(scope); err == nil {
		t.Fatal("a second LAN rule was allowed while the first remained")
	}
	assertLiveRule(t, rule.ruleID, true)
	assertLiveRule(t, unaffected.ruleID, false)
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		attempt := configureLiveFirewallManager(NewFirewallManager())
		t.Cleanup(func() {
			if err := attempt.Remove(scope); err != nil {
				t.Errorf("cleanup attempted rule: %v", err)
			}
		})
		lease, err := acquireLANLease()
		if err != nil {
			t.Fatal(err)
		}
		if err := attempt.applyCoordinated(scope); err == nil {
			_ = lease.Close()
			t.Fatal("legacy rule was recovered automatically")
		}
		assertLiveRule(t, rule.ruleID, true)
		if err := lease.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := rule.Remove(scope); err != nil {
			t.Fatal(err)
		}
		assertLiveRule(t, rule.ruleID, false)
	}
	if err := unaffected.Apply(scope); err != nil {
		t.Fatalf("apply after cleanup: %v", err)
	}
	assertLiveRule(t, unaffected.ruleID, true)
}

func liveFirewallScope(t *testing.T) FirewallConfig {
	t.Helper()
	if os.Getenv("PHOTOBOOTH_FIREWALL_SMOKE") != "1" {
		t.Skip("requires explicit opt-in on a firewall test host")
	}
	address := os.Getenv("PHOTOBOOTH_FIREWALL_TEST_ADDRESS")
	interfaceName := os.Getenv("PHOTOBOOTH_FIREWALL_TEST_INTERFACE")
	port, err := strconv.Atoi(os.Getenv("PHOTOBOOTH_FIREWALL_TEST_PORT"))
	if address == "" || interfaceName == "" || err != nil || port < 49152 || port > 65535 {
		t.Fatal("specify the test interface, its private IPv4 address, and an unused port from 49152 to 65535")
	}
	candidates, err := DiscoverLANInterfaces()
	if err != nil {
		t.Fatal(err)
	}
	var scope FirewallConfig
	for _, candidate := range candidates {
		if candidate.Name == interfaceName && candidate.Address == address {
			_, subnet, err := net.ParseCIDR(candidate.ClientSubnet)
			if err != nil {
				t.Fatal(err)
			}
			scope = FirewallConfig{InterfaceName: interfaceName, Address: net.ParseIP(address), ClientNetwork: subnet, Port: port}
			break
		}
	}
	if err := validateFirewallConfig(scope); err != nil {
		t.Fatalf("selected test scope is not available: %v", err)
	}
	return scope
}

// The parent retains the precise generated rule ID and always removes it.
// This simulates a process crash; it does not implement production recovery.
func TestLiveLANFirewallForcedExit(t *testing.T) {
	scope := liveFirewallScope(t)
	owner := configureLiveFirewallManager(NewFirewallManager())
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		owner.ruleID = strings.Replace(owner.ruleID, "PhotoBooth-LAN-Delivery-", "PhotoBooth-LAN-Delivery-V2-", 1)
	}
	t.Cleanup(func() {
		if err := owner.Remove(scope); err != nil {
			t.Errorf("cleanup: %v", err)
		}
		assertLiveRule(t, owner.ruleID, false)
	})
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestLiveLANFirewallForcedExitChild$", "-test.v")
	cmd.Env = append(os.Environ(), "PHOTOBOOTH_FIREWALL_CHILD_ID="+owner.ruleID)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := make(chan bool, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if scanner.Text() == "RULE_READY" {
				ready <- true
				return
			}
		}
		ready <- false
	}()
	select {
	case ok := <-ready:
		if !ok {
			_ = cmd.Wait()
			t.Fatalf("child exited before rule ready: %s", stderr.String())
		}
	case <-time.After(60 * time.Second):
		t.Fatal("child did not create its rule in time")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	assertLiveRule(t, owner.ruleID, true)
	other := configureLiveFirewallManager(NewFirewallManager())
	t.Cleanup(func() {
		if err := other.Remove(scope); err != nil {
			t.Errorf("cleanup second test rule: %v", err)
		}
	})
	if err := other.Apply(scope); err == nil {
		t.Fatal("residual rule was not detected")
	}
	assertLiveRule(t, owner.ruleID, true)
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		lease, err := acquireLANLease()
		if err != nil {
			t.Fatal(err)
		}
		defer lease.Close()
		wrongScope := scope
		wrongScope.Port++
		if err := other.applyCoordinated(wrongScope); err == nil {
			t.Fatal("recovered a rule with a mismatched scope")
		}
		assertLiveRule(t, owner.ruleID, true)
		if err := other.applyCoordinated(scope); err != nil {
			t.Fatalf("recover exact orphan: %v", err)
		}
		assertLiveRule(t, owner.ruleID, false)
		assertLiveRule(t, other.ruleID, true)
		if err := other.Remove(scope); err != nil {
			t.Fatal(err)
		}
	} else if err := owner.Remove(scope); err != nil {
		t.Fatal(err)
	}
	assertLiveRule(t, owner.ruleID, false)
}

func TestLiveLANFirewallForcedExitChild(t *testing.T) {
	id := os.Getenv("PHOTOBOOTH_FIREWALL_CHILD_ID")
	if id == "" {
		t.Skip("child only")
	}
	scope := liveFirewallScope(t)
	manager := configureLiveFirewallManager(&FirewallManager{OS: runtime.GOOS, ruleID: id})
	lease, err := acquireLANLease()
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close()
	if err := manager.applyCoordinated(scope); err != nil {
		t.Fatal(err)
	}
	fmt.Println("RULE_READY")
	for {
		time.Sleep(time.Hour)
	}
}

func assertLiveRule(t *testing.T, ruleID string, want bool) {
	t.Helper()
	runner := systemCommandRunner{}
	switch runtime.GOOS {
	case "windows":
		script := "$ErrorActionPreference='Stop'; $id=" + psQuote(ruleID) + "; " +
			"foreach ($store in @('PersistentStore','ActiveStore')) { " +
			"$rules=@(Get-NetFirewallRule -PolicyStore $store | Where-Object { $_.Name -ceq $id }); " +
			fmt.Sprintf("if ($rules.Count -ne %d) { throw ('Unexpected rule count in ' + $store) } }", boolCount(want))
		if err := runEncodedPowerShell(runner, script); err != nil {
			t.Errorf("Windows rule %s present=%t: %v", ruleID, want, err)
		}
	case "linux":
		rules, err := runner.Run(iptablesExecutable, "-w", "5", "-S")
		if err != nil {
			t.Errorf("inspect Ubuntu firewall: %v", err)
		} else if got := containsRuleMarker(rules, ruleID); got != want {
			t.Errorf("Ubuntu rule %s present=%t, want %t", strings.TrimSpace(ruleID), got, want)
		}
	default:
		t.Fatalf("unsupported live firewall test OS: %s", runtime.GOOS)
	}
}

func boolCount(present bool) int {
	if present {
		return 1
	}
	return 0
}
