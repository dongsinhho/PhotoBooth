//go:build windows

package delivery

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

// Execute the actual generated PowerShell with in-process mock firewall
// cmdlets. The marker is touched only if Remove-NetFirewallRule is reached.
func TestWindowsRecoveryPowerShellRequiresMatchingRule(t *testing.T) {
	tests := []struct {
		name, id, group, local, remote, port, program, iface string
		multiple, remove                                     bool
	}{
		{"exact", "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA", "PhotoBooth", "192.168.1.11", "192.168.1.0/24", "8765", `C:\PhotoBooth\PhotoBooth.exe`, "Ethernet", false, true},
		{"legacy", "PhotoBooth-LAN-Delivery-AAAAAAAAAAAAAAAAAAAAAAAAAA", "PhotoBooth", "192.168.1.11", "192.168.1.0/24", "8765", `C:\PhotoBooth\PhotoBooth.exe`, "Ethernet", false, false},
		{"ownership", "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA", "Other", "192.168.1.11", "192.168.1.0/24", "8765", `C:\PhotoBooth\PhotoBooth.exe`, "Ethernet", false, false},
		{"address", "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA", "PhotoBooth", "192.168.1.12", "192.168.1.0/24", "8765", `C:\PhotoBooth\PhotoBooth.exe`, "Ethernet", false, false},
		{"subnet", "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA", "PhotoBooth", "192.168.1.11", "192.168.1.0/25", "8765", `C:\PhotoBooth\PhotoBooth.exe`, "Ethernet", false, false},
		{"port", "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA", "PhotoBooth", "192.168.1.11", "192.168.1.0/24", "8766", `C:\PhotoBooth\PhotoBooth.exe`, "Ethernet", false, false},
		{"program", "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA", "PhotoBooth", "192.168.1.11", "192.168.1.0/24", "8765", `C:\Other\Other.exe`, "Ethernet", false, false},
		{"interface", "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA", "PhotoBooth", "192.168.1.11", "192.168.1.0/24", "8765", `C:\PhotoBooth\PhotoBooth.exe`, "Wi-Fi", false, false},
		{"multiple", "PhotoBooth-LAN-Delivery-V2-AAAAAAAAAAAAAAAAAAAAAAAAAA", "PhotoBooth", "192.168.1.11", "192.168.1.0/24", "8765", `C:\PhotoBooth\PhotoBooth.exe`, "Ethernet", true, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runner := &recordingRunner{}
			manager := &FirewallManager{OS: "windows", Runner: runner, ruleID: "PhotoBooth-LAN-Delivery-V2-BBBBBBBBBBBBBBBBBBBBBBBBBB"}
			if err := manager.applyCoordinated(testFirewallConfig()); err != nil {
				t.Fatal(err)
			}
			encoded := runner.commands[0].args[3]
			data, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatal(err)
			}
			units := make([]uint16, len(data)/2)
			for i := range units {
				units[i] = binary.LittleEndian.Uint16(data[2*i:])
			}
			marker := filepath.Join(t.TempDir(), "removed")
			mock := fmt.Sprintf(`$script:removed=$false; $script:rule=[pscustomobject]@{Name=%s;Description=%s;Group=%s;Enabled='True';Direction='Inbound';Action='Allow';EdgeTraversalPolicy='Block';Profile='Private'};
function Get-NetFirewallRule { param($PolicyStore,$Name) if (-not $script:removed) { $script:rule; %s } }
function Get-NetFirewallAddressFilter { process { [pscustomobject]@{LocalAddress=%s;RemoteAddress=%s} } }
function Get-NetFirewallPortFilter { process { [pscustomobject]@{LocalPort=%s;Protocol='TCP'} } }
function Get-NetFirewallApplicationFilter { process { [pscustomobject]@{Program=%s} } }
function Get-NetFirewallInterfaceFilter { process { [pscustomobject]@{InterfaceAlias=%s} } }
function Remove-NetFirewallRule { process { $script:removed=$true; [IO.File]::WriteAllText(%s,'removed') } }
function Get-NetConnectionProfile { throw 'end of recovery check' }
`, psQuote(tc.id), psQuote(tc.id), psQuote(tc.group), map[bool]string{true: "$script:rule", false: ""}[tc.multiple], psQuote(tc.local), psQuote(tc.remote), psQuote(tc.port), psQuote(tc.program), psQuote(tc.iface), psQuote(marker))
			_ = runEncodedPowerShell(systemCommandRunner{}, mock+string(utf16.Decode(units)))
			_, err = os.Stat(marker)
			if got := err == nil; got != tc.remove {
				t.Fatalf("removed=%t, want %t, stat=%v", got, tc.remove, err)
			}
		})
	}
}
