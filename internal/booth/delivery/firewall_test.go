package delivery

import (
	"encoding/base64"
	"errors"
	"net"
	"strings"
	"testing"
)

type recordedCommand struct {
	name string
	args []string
}

type recordingRunner struct {
	commands []recordedCommand
	err      error
	respond  func([]string) ([]byte, error)
}

func (r *recordingRunner) Run(name string, args ...string) ([]byte, error) {
	r.commands = append(r.commands, recordedCommand{name: name, args: append([]string(nil), args...)})
	if r.respond != nil {
		return r.respond(args)
	}
	return nil, r.err
}

const testRuleID = "PhotoBooth-LAN-Delivery-test"
const testActiveUFW = "-P INPUT DROP\n-A INPUT -j ufw-before-input\n-A ufw-before-input -j ufw-user-input\n"

func testFirewallConfig() FirewallConfig {
	_, subnet, _ := net.ParseCIDR("192.168.1.0/24")
	return FirewallConfig{
		InterfaceName: "Ethernet",
		Address:       net.ParseIP("192.168.1.11"),
		ClientNetwork: subnet,
		Port:          8765,
		Program:       `C:\PhotoBooth\PhotoBooth.exe`,
	}
}

func TestFirewallApplyWindowsUsesNarrowPrivateRule(t *testing.T) {
	runner := &recordingRunner{}
	manager := &FirewallManager{OS: "windows", Runner: runner, ruleID: testRuleID}
	if err := manager.Apply(testFirewallConfig()); err != nil {
		t.Fatal(err)
	}
	if len(runner.commands) != 1 || runner.commands[0].name != "powershell.exe" {
		t.Fatalf("unexpected commands: %#v", runner.commands)
	}
	decoded, err := base64.StdEncoding.DecodeString(runner.commands[0].args[len(runner.commands[0].args)-1])
	if err != nil {
		t.Fatal(err)
	}
	plain := make([]byte, 0, len(decoded)/2)
	for i := 0; i+1 < len(decoded); i += 2 {
		plain = append(plain, decoded[i])
	}
	script := string(plain)
	for _, expected := range []string{testRuleID, "Get-NetFirewallProfile -PolicyStore ActiveStore", "-Profile $category",
		"An existing PhotoBooth LAN delivery rule requires inspection", "-PolicyStore PersistentStore",
		"-LocalAddress '192.168.1.11'", "-RemoteAddress '192.168.1.0/24'", "-InterfaceAlias $alias",
		"-LocalPort 8765", "-Program", "-EdgeTraversalPolicy Block"} {
		if !strings.Contains(script, expected) {
			t.Fatalf("rule missing %q: %s", expected, script)
		}
	}
	if strings.Contains(script, "Remove-NetFirewallRule") {
		t.Fatal("applying a rule must not remove existing rules")
	}
}

func TestWindowsCoordinatedRecoveryChecksExactScope(t *testing.T) {
	runner := &recordingRunner{}
	manager := &FirewallManager{OS: "windows", Runner: runner, ruleID: "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA"}
	if err := manager.applyCoordinated(testFirewallConfig()); err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(runner.commands[0].args[3])
	if err != nil {
		t.Fatal(err)
	}
	plain := make([]byte, 0, len(decoded)/2)
	for i := 0; i+1 < len(decoded); i += 2 {
		plain = append(plain, decoded[i])
	}
	script := string(plain)
	for _, expected := range []string{"Multiple PhotoBooth LAN rules require manual inspection", "PhotoBooth-LAN-Delivery-V2-", "$old.Group -cne 'PhotoBooth'", "$old.Description -cne $old.Name", "Previous LAN rule scope differs", "Get-NetFirewallAddressFilter", "Get-NetFirewallPortFilter", "Get-NetFirewallApplicationFilter", "Get-NetFirewallInterfaceFilter", "$old | Remove-NetFirewallRule", "Previous LAN rule cleanup failed"} {
		if !strings.Contains(script, expected) {
			t.Fatalf("recovery missing %q", expected)
		}
	}
}

func TestWindowsCoordinatedIdentityCannotBeUsedWithoutLease(t *testing.T) {
	runner := &recordingRunner{}
	manager := &FirewallManager{OS: "windows", Runner: runner, ruleID: "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA"}
	if err := manager.Apply(testFirewallConfig()); !errors.Is(err, errFirewallUnchanged) || len(runner.commands) != 0 {
		t.Fatalf("uncoordinated V2 rule was not refused: %v", err)
	}
}

func TestFirewallLinuxRefusesResidualLANRule(t *testing.T) {
	for _, marker := range []string{"--comment PhotoBooth-LAN-Delivery-old", "--comment \"PhotoBooth-LAN-Delivery-old\""} {
		runner := &recordingRunner{respond: func([]string) ([]byte, error) {
			return []byte(testActiveUFW + "-A ufw-user-input -m comment " + marker + " -j ACCEPT\n"), nil
		}}
		manager := &FirewallManager{OS: "linux", Runner: runner, ruleID: testRuleID}
		if err := manager.Apply(testFirewallConfig()); err == nil || len(runner.commands) != 1 {
			t.Fatalf("residual rule reached mutation: err=%v commands=%v", err, runner.commands)
		}
	}
}

func TestLinuxCoordinatedRecoveryRequiresOneExactRule(t *testing.T) {
	const oldID = "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA"
	for _, tc := range []struct {
		name                           string
		id                             string
		mismatch, multiple, wantRemove bool
	}{
		{"exact", oldID, false, false, true},
		{"legacy", "PhotoBooth-LAN-Delivery-AAAAAAAAAAAAAAAAAAAAAAAAAA", false, false, false},
		{"scope", oldID, true, false, false},
		{"multiple", oldID, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			present, removed := true, false
			runner := &recordingRunner{respond: func(args []string) ([]byte, error) {
				switch args[2] {
				case "-S":
					rules := testActiveUFW
					if present {
						rules += "-A ufw-user-input -m comment --comment \"" + tc.id + "\" -j ACCEPT\n"
						if tc.multiple {
							rules += "-A ufw-user-input -m comment --comment \"" + tc.id + "\" -j ACCEPT\n"
						}
					}
					return []byte(rules), nil
				case "-C":
					if present && tc.mismatch {
						return nil, errors.New("scope mismatch")
					}
					return nil, nil
				case "-D":
					present = false
					removed = true
					return nil, nil
				default:
					return nil, nil
				}
			}}
			manager := &FirewallManager{OS: "linux", Runner: runner, ruleID: "PhotoBooth-LAN-Delivery-BBBBBBBBBBBBBBBBBBBBBBBBBB"}
			err := manager.applyCoordinated(testFirewallConfig())
			if tc.wantRemove && err != nil {
				t.Fatalf("exact rule: %v", err)
			}
			if !tc.wantRemove && err == nil {
				t.Fatal("ambiguous rule accepted")
			}
			if removed != tc.wantRemove {
				t.Fatalf("removed=%t, want %t", removed, tc.wantRemove)
			}
		})
	}
}

func TestFirewallRejectsWindowsWildcardAlias(t *testing.T) {
	runner := &recordingRunner{}
	config := testFirewallConfig()
	config.InterfaceName = "Ethernet*"
	if err := (&FirewallManager{OS: "windows", Runner: runner, ruleID: testRuleID}).Apply(config); err == nil || len(runner.commands) != 0 {
		t.Fatalf("wildcard interface alias reached firewall: err=%v, commands=%v", err, runner.commands)
	}
}

func TestFirewallApplyLinuxUsesInterfaceAndSubnetScope(t *testing.T) {
	runner := &recordingRunner{respond: func([]string) ([]byte, error) { return []byte(testActiveUFW), nil }}
	manager := &FirewallManager{OS: "linux", Runner: runner, ruleID: testRuleID}
	if err := manager.Apply(testFirewallConfig()); err != nil {
		t.Fatal(err)
	}
	if len(runner.commands) != 3 {
		t.Fatalf("expected policy readback, scoped add, and verification, got %#v", runner.commands)
	}
	add := strings.Join(runner.commands[1].args, " ")
	for _, expected := range []string{"-A ufw-user-input -i Ethernet", "-s 192.168.1.0/24", "-d 192.168.1.11/32",
		"-p tcp --dport 8765", "--comment " + testRuleID, "-j ACCEPT"} {
		if !strings.Contains(add, expected) {
			t.Fatalf("missing %q in %q", expected, add)
		}
	}
	if check := strings.Join(runner.commands[2].args, " "); check != strings.Replace(add, " -A ", " -C ", 1) {
		t.Fatalf("verification checks different scope: %s", check)
	}
}

func TestFirewallLinuxRefusesInactiveUFW(t *testing.T) {
	runner := &recordingRunner{respond: func([]string) ([]byte, error) { return []byte("-P INPUT ACCEPT\n"), nil }}
	manager := &FirewallManager{OS: "linux", Runner: runner, ruleID: testRuleID}
	if err := manager.Apply(testFirewallConfig()); err == nil || len(runner.commands) != 1 {
		t.Fatalf("inactive UFW reached rule mutation: err=%v, commands=%v", err, runner.commands)
	}
}

func TestFirewallRemoveOnlyRemovesOwnedRule(t *testing.T) {
	for _, osName := range []string{"windows", "linux"} {
		t.Run(osName, func(t *testing.T) {
			runner := &recordingRunner{}
			manager := &FirewallManager{OS: osName, Runner: runner, ruleID: testRuleID}
			if err := manager.Remove(testFirewallConfig()); err != nil {
				t.Fatal(err)
			}
			if len(runner.commands) != 1 {
				t.Fatalf("unexpected command count: %d", len(runner.commands))
			}
			if osName == "linux" && !strings.Contains(strings.Join(runner.commands[0].args, " "), "-D ufw-user-input -i Ethernet -s 192.168.1.0/24 -d 192.168.1.11/32 -p tcp --dport 8765 -m comment --comment "+testRuleID+" -j ACCEPT") {
				t.Fatal("Linux removal must delete only the exact PhotoBooth rule")
			}
		})
	}
}

func TestFirewallLinuxCleanupDistinguishesMissingFromFailedRemoval(t *testing.T) {
	deleteErr := errors.New("delete failed")
	var remaining []byte
	runner := &recordingRunner{respond: func(args []string) ([]byte, error) {
		if args[2] == "-D" {
			return nil, deleteErr
		}
		return remaining, nil
	}}
	manager := &FirewallManager{OS: "linux", Runner: runner, ruleID: testRuleID}
	remaining = []byte("-A ufw-user-input -m comment --comment Other-rule -j ACCEPT\n")
	if err := manager.Remove(testFirewallConfig()); err != nil {
		t.Fatalf("already absent: %v", err)
	}
	remaining = []byte("-A ufw-user-input -m comment --comment \"" + testRuleID + "\" -j ACCEPT\n")
	if err := manager.Remove(testFirewallConfig()); !errors.Is(err, deleteErr) {
		t.Fatalf("remaining rule: %v", err)
	}
}

func TestFirewallRejectsUnsafeScopeBeforeExecuting(t *testing.T) {
	cases := []struct {
		name string
		edit func(*FirewallConfig)
	}{
		{"public address", func(c *FirewallConfig) { c.Address = net.ParseIP("8.8.8.8") }},
		{"wildcard address", func(c *FirewallConfig) { c.Address = net.ParseIP("0.0.0.0") }},
		{"missing subnet", func(c *FirewallConfig) { c.ClientNetwork = nil }},
		{"public range inside subnet", func(c *FirewallConfig) {
			_, c.ClientNetwork, _ = net.ParseCIDR("192.168.0.0/15")
		}},
		{"subnet mismatch", func(c *FirewallConfig) { _, n, _ := net.ParseCIDR("10.0.0.0/24"); c.ClientNetwork = n }},
		{"unsafe interface", func(c *FirewallConfig) { c.InterfaceName = "Ethernet\nufw reset" }},
		{"invalid port", func(c *FirewallConfig) { c.Port = 80 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config := testFirewallConfig()
			tc.edit(&config)
			runner := &recordingRunner{}
			err := (&FirewallManager{OS: "linux", Runner: runner, ruleID: testRuleID}).Apply(config)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if len(runner.commands) != 0 {
				t.Fatalf("unsafe config executed commands: %#v", runner.commands)
			}
		})
	}
}

func TestFirewallApplyPropagatesPlatformFailure(t *testing.T) {
	runner := &recordingRunner{err: errors.New("permission denied")}
	err := (&FirewallManager{OS: "linux", Runner: runner, ruleID: testRuleID}).Apply(testFirewallConfig())
	if !errors.Is(err, errFirewallUnchanged) || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("expected permission error, got %v", err)
	}
}
