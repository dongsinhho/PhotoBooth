package delivery

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/lan"
)

// FirewallConfig is the complete, narrow inbound scope for guest downloads.
type FirewallConfig struct {
	InterfaceName string
	Address       net.IP
	ClientNetwork *net.IPNet
	Port          int
	Program       string
}

// CommandRunner is injectable so firewall behavior can be tested without
// changing the host operating system's firewall.
type CommandRunner interface {
	Run(name string, args ...string) ([]byte, error)
}

type systemCommandRunner struct{}

var errFirewallUnchanged = errors.New("firewall unchanged")

func (systemCommandRunner) Run(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return output, fmt.Errorf("%s failed: %w: %s", name, errors.Join(err, ctx.Err()), strings.TrimSpace(string(output)))
	}
	return output, nil
}

// FirewallManager owns only PhotoBooth's dedicated inbound delivery rule.
type FirewallManager struct {
	OS     string
	Runner CommandRunner
	ruleID string
}

func NewFirewallManager() *FirewallManager {
	return &FirewallManager{OS: runtime.GOOS, Runner: platformFirewallRunner(), ruleID: "PhotoBooth-LAN-Delivery-" + rand.Text()}
}

func (m *FirewallManager) Apply(config FirewallConfig) error {
	if err := validateFirewallConfig(config); err != nil {
		return errors.Join(errFirewallUnchanged, err)
	}
	if m.ruleID == "" {
		return fmt.Errorf("%w: LAN firewall rule identity is required", errFirewallUnchanged)
	}
	if (m.OS == "windows" || m.OS == "linux") && strings.HasPrefix(m.ruleID, "PhotoBooth-LAN-Delivery-V2-") {
		return fmt.Errorf("%w: coordinated firewall identity requires the LAN service lease", errFirewallUnchanged)
	}
	runner := m.runner()
	switch m.OS {
	case "windows":
		return m.applyWindows(runner, config, false)
	case "linux":
		return m.applyLinux(runner, config, false)
	default:
		return fmt.Errorf("%w: LAN firewall integration is unsupported on %s", errFirewallUnchanged, m.OS)
	}
}

// applyCoordinated is called only after LANService acquires its OS lease.
// Direct Apply never recovers rules, because it has no evidence of exclusivity.
func (m *FirewallManager) applyCoordinated(config FirewallConfig) error {
	if m.OS != "windows" && m.OS != "linux" {
		return m.Apply(config)
	}
	if err := validateFirewallConfig(config); err != nil {
		return errors.Join(errFirewallUnchanged, err)
	}
	if m.ruleID == "" {
		return fmt.Errorf("%w: LAN firewall rule identity is required", errFirewallUnchanged)
	}
	const legacyPrefix = "PhotoBooth-LAN-Delivery-"
	const coordinatedPrefix = legacyPrefix + "V2-"
	if !strings.HasPrefix(m.ruleID, legacyPrefix) {
		return fmt.Errorf("%w: invalid coordinated LAN rule identity", errFirewallUnchanged)
	}
	suffix := strings.TrimPrefix(m.ruleID, coordinatedPrefix)
	if suffix == m.ruleID {
		suffix = strings.TrimPrefix(m.ruleID, legacyPrefix)
	}
	if len(suffix) != 26 || strings.Trim(suffix, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") != "" {
		return fmt.Errorf("%w: invalid coordinated LAN rule identity", errFirewallUnchanged)
	}
	m.ruleID = coordinatedPrefix + suffix
	if m.OS == "windows" {
		return m.applyWindows(m.runner(), config, true)
	}
	return m.applyLinux(m.runner(), config, true)
}

// Remove deletes only the dedicated PhotoBooth rule. It never resets or
// flushes the host firewall and is safe to call repeatedly.
func (m *FirewallManager) Remove(config FirewallConfig) error {
	if err := validateFirewallConfig(config); err != nil {
		return err
	}
	if m.ruleID == "" {
		return errors.New("LAN firewall rule identity is required")
	}
	runner := m.runner()
	switch m.OS {
	case "windows":
		return m.removeWindows(runner)
	case "linux":
		return m.removeLinux(runner, config)
	default:
		return fmt.Errorf("LAN firewall integration is unsupported on %s", m.OS)
	}
}

func (m *FirewallManager) runner() CommandRunner {
	if m.Runner != nil {
		return m.Runner
	}
	return systemCommandRunner{}
}

func validateFirewallConfig(c FirewallConfig) error {
	if strings.TrimSpace(c.InterfaceName) == "" || strings.ContainsAny(c.InterfaceName, "\r\n\x00") {
		return errors.New("a valid selected LAN interface name is required")
	}
	if c.Address == nil || c.Address.To4() == nil || !c.Address.IsPrivate() || c.Address.IsLoopback() || c.Address.IsUnspecified() || c.Address.IsMulticast() {
		return errors.New("firewall requires the selected private unicast IPv4 address")
	}
	if !lan.IsPrivateSubnet(c.ClientNetwork) || !c.ClientNetwork.Contains(c.Address) {
		return errors.New("firewall requires an explicit private client subnet containing the selected booth address")
	}
	if c.Port < 1024 || c.Port > 65535 {
		return errors.New("firewall port must be between 1024 and 65535")
	}
	return nil
}

func (m *FirewallManager) applyWindows(r CommandRunner, c FirewallConfig, recoverOrphan bool) error {
	if strings.ContainsAny(c.InterfaceName, "*?[]`") {
		return fmt.Errorf("%w: Windows firewall requires a literal interface alias", errFirewallUnchanged)
	}
	program := c.Program
	if program == "" {
		var err error
		program, err = os.Executable()
		if err != nil {
			return fmt.Errorf("%w: resolve PhotoBooth executable for firewall scope: %w", errFirewallUnchanged, err)
		}
	}
	prior := "$prior=@(Get-NetFirewallRule -PolicyStore PersistentStore | Where-Object { $_.Name.StartsWith('PhotoBooth-LAN-Delivery-', [StringComparison]::Ordinal) }); "
	if recoverOrphan {
		prior += "if ($prior.Count -gt 1) { throw 'Multiple PhotoBooth LAN rules require manual inspection' }; " +
			"if ($prior.Count -eq 1) { $old=$prior[0]; " +
			"if ($old.Name -cnotmatch '^PhotoBooth-LAN-Delivery-V2-[A-Z2-7]{26}$' -or $old.Group -cne 'PhotoBooth' -or $old.Description -cne $old.Name -or $old.Enabled -ne 'True' -or $old.Direction -ne 'Inbound' -or $old.Action -ne 'Allow' -or $old.EdgeTraversalPolicy -ne 'Block' -or [string]$old.Profile -notin @('Private','Public')) { throw 'Previous LAN rule is not safely recoverable' }; " +
			"$oa=@($old | Get-NetFirewallAddressFilter); $op=@($old | Get-NetFirewallPortFilter); $ox=@($old | Get-NetFirewallApplicationFilter); $oi=@($old | Get-NetFirewallInterfaceFilter); " +
			"if ($oa.Count -ne 1 -or $op.Count -ne 1 -or $ox.Count -ne 1 -or $oi.Count -ne 1 -or " +
			"($oa[0].LocalAddress -join ',') -notin @(" + psQuote(c.Address.String()) + "," + psQuote(c.Address.String()+"/32") + ") -or " +
			"($oa[0].RemoteAddress -join ',') -notin @(" + psQuote(c.ClientNetwork.String()) + "," + psQuote(c.ClientNetwork.IP.String()+"/"+net.IP(c.ClientNetwork.Mask).String()) + ") -or " +
			"($op[0].LocalPort -join ',') -ne '" + fmt.Sprint(c.Port) + "' -or [string]$op[0].Protocol -notin @('TCP','6') -or " +
			"$ox[0].Program -ne " + psQuote(program) + " -or ($oi[0].InterfaceAlias -join ',') -ne $alias) { throw 'Previous LAN rule scope differs; manual inspection is required' }; " +
			"$old | Remove-NetFirewallRule; " +
			"if (@(Get-NetFirewallRule -PolicyStore PersistentStore | Where-Object { $_.Name -ceq $old.Name }).Count -ne 0) { throw 'Previous LAN rule cleanup failed' } }; "
	} else {
		prior += "if ($prior.Count -gt 0) { throw 'An existing PhotoBooth LAN delivery rule requires inspection and cleanup before starting' }; "
	}
	script := "$ErrorActionPreference='Stop'; $ruleName=" + psQuote(m.ruleID) + "; $alias=" + psQuote(c.InterfaceName) + "; " + prior +
		"$profiles=@(Get-NetConnectionProfile | Where-Object { $_.InterfaceAlias -eq $alias }); " +
		"if ($profiles.Count -ne 1 -or $profiles[0].NetworkCategory -notin @('Private','Public')) { throw 'Selected interface must have one Private or Public profile' }; " +
		"$category=[string]$profiles[0].NetworkCategory; " +
		"$policy=Get-NetFirewallProfile -PolicyStore ActiveStore -Name $category; " +
		"if ($policy.Enabled -ne 'True' -or $policy.DefaultInboundAction -ne 'Block' -or " +
		"$policy.AllowLocalFirewallRules -eq 'False' -or $policy.AllowInboundRules -eq 'False' -or " +
		"$policy.DisabledInterfaceAliases -contains $alias) { throw 'Selected interface does not have an enabled default-block firewall with local rules allowed' }; " +
		"New-NetFirewallRule -PolicyStore PersistentStore -Name $ruleName -DisplayName 'PhotoBooth LAN Guest Delivery' " +
		"-Description $ruleName -Group 'PhotoBooth' -Direction Inbound -Action Allow -Enabled True -Profile $category -EdgeTraversalPolicy Block " +
		"-Protocol TCP -LocalPort " + fmt.Sprint(c.Port) +
		" -LocalAddress " + psQuote(c.Address.String()) +
		" -RemoteAddress " + psQuote(c.ClientNetwork.String()) +
		" -InterfaceAlias $alias -Program " + psQuote(program) + " | Out-Null; " +
		"$effective=Get-NetFirewallRule -PolicyStore ActiveStore -Name $ruleName; " +
		"if ($effective.Enabled -ne 'True' -or $effective.Direction -ne 'Inbound' -or $effective.Action -ne 'Allow' -or " +
		"$effective.Description -cne $ruleName -or [string]$effective.Profile -ne $category -or " +
		"$effective.EdgeTraversalPolicy -ne 'Block') { throw 'PhotoBooth rule is missing from the effective firewall policy' }; " +
		"$addresses=$effective | Get-NetFirewallAddressFilter; $ports=$effective | Get-NetFirewallPortFilter; " +
		"$app=$effective | Get-NetFirewallApplicationFilter; $iface=$effective | Get-NetFirewallInterfaceFilter; " +
		"if (($addresses.LocalAddress -join ',') -notin @(" + psQuote(c.Address.String()) + "," + psQuote(c.Address.String()+"/32") + ") -or " +
		"($addresses.RemoteAddress -join ',') -notin @(" + psQuote(c.ClientNetwork.String()) + "," +
		psQuote(c.ClientNetwork.IP.String()+"/"+net.IP(c.ClientNetwork.Mask).String()) + ") -or " +
		"($ports.LocalPort -join ',') -ne '" + fmt.Sprint(c.Port) + "' -or [string]$ports.Protocol -notin @('TCP','6') -or " +
		"$app.Program -ne " + psQuote(program) + " -or ($iface.InterfaceAlias -join ',') -ne $alias) " +
		"{ throw 'Effective PhotoBooth firewall rule differs from the selected scope' }"
	return runEncodedPowerShell(r, script)
}

func (m *FirewallManager) removeWindows(r CommandRunner) error {
	script := "$ErrorActionPreference='Stop'; $ruleName=" + psQuote(m.ruleID) + "; " +
		"$rule=Get-NetFirewallRule -PolicyStore PersistentStore | Where-Object { $_.Name -ceq $ruleName }; " +
		"if ($rule) { if ($rule.Description -cne $ruleName -or $rule.Group -cne 'PhotoBooth') { throw 'Firewall rule ownership mismatch' }; " +
		"$rule | Remove-NetFirewallRule }"
	return runEncodedPowerShell(r, script)
}

func runEncodedPowerShell(r CommandRunner, script string) error {
	encoded := encodePowerShell(script)
	_, err := r.Run("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", encoded)
	return err
}

func psQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func encodePowerShell(script string) string {
	// PowerShell -EncodedCommand requires UTF-16LE. Keep this helper local to
	// avoid introducing a platform-specific dependency into the package.
	utf16 := make([]byte, 0, len(script)*2)
	for _, r := range script {
		if r <= 0xffff {
			utf16 = append(utf16, byte(r), byte(r>>8))
		} else {
			r -= 0x10000
			hi, lo := rune(0xd800+(r>>10)), rune(0xdc00+(r&0x3ff))
			utf16 = append(utf16, byte(hi), byte(hi>>8), byte(lo), byte(lo>>8))
		}
	}
	return base64.StdEncoding.EncodeToString(utf16)
}

const iptablesExecutable = "/usr/sbin/iptables"

func (m *FirewallManager) applyLinux(r CommandRunner, c FirewallConfig, recoverOrphan bool) error {
	// iptables interprets a trailing '+' as an interface wildcard.
	if strings.HasPrefix(c.InterfaceName, "-") || strings.ContainsAny(c.InterfaceName, "+! \t") || len(c.InterfaceName) > 15 {
		return fmt.Errorf("%w: Ubuntu firewall requires a literal Linux interface name", errFirewallUnchanged)
	}
	rules, err := r.Run(iptablesExecutable, "-w", "5", "-S")
	if err != nil {
		return fmt.Errorf("%w: inspect Ubuntu firewall: %w", errFirewallUnchanged, err)
	}
	for _, line := range []string{"-P INPUT DROP", "-A INPUT -j ufw-before-input", "-A ufw-before-input -j ufw-user-input"} {
		if !strings.Contains("\n"+string(rules), "\n"+line+"\n") {
			return fmt.Errorf("%w: Ubuntu LAN delivery requires an active default-deny UFW ruleset", errFirewallUnchanged)
		}
	}
	if containsLANRuleMarker(rules) {
		if !recoverOrphan {
			return errors.New("a prior PhotoBooth firewall rule must be cleaned up first")
		}
		matches := linuxLANRuleIDs.FindAllStringSubmatch(string(rules), -1)
		if len(matches) != 1 || !strings.HasPrefix(matches[0][1], "PhotoBooth-LAN-Delivery-V2-") {
			return errors.New("previous PhotoBooth firewall rules require manual inspection")
		}
		old := &FirewallManager{OS: "linux", Runner: r, ruleID: matches[0][1]}
		if _, err := r.Run(iptablesExecutable, old.linuxRule("-C", c)...); err != nil {
			return fmt.Errorf("previous LAN rule differs from the selected scope: %w", err)
		}
		if _, err := r.Run(iptablesExecutable, old.linuxRule("-D", c)...); err != nil {
			return fmt.Errorf("remove previous LAN rule: %w", err)
		}
		rules, err = r.Run(iptablesExecutable, "-w", "5", "-S")
		if err != nil || containsLANRuleMarker(rules) {
			return errors.Join(errors.New("previous LAN rule cleanup could not be verified"), err)
		}
	}
	// Use a transient rule in the active UFW chain. Deleting the complete
	// specification with a unique comment preserves identically scoped rules.
	if _, err := r.Run(iptablesExecutable, m.linuxRule("-A", c)...); err != nil {
		return err
	}
	_, err = r.Run(iptablesExecutable, m.linuxRule("-C", c)...)
	return err
}

var linuxLANRuleIDs = regexp.MustCompile(`--comment "?(PhotoBooth-LAN-Delivery-(?:V2-)?[A-Z2-7]{26})"?(?:\s|$)`)

func containsLANRuleMarker(rules []byte) bool {
	snapshot := string(rules)
	return strings.Contains(snapshot, "--comment PhotoBooth-LAN-Delivery-") ||
		strings.Contains(snapshot, "--comment \"PhotoBooth-LAN-Delivery-")
}

func (m *FirewallManager) removeLinux(r CommandRunner, c FirewallConfig) error {
	_, deleteErr := r.Run(iptablesExecutable, m.linuxRule("-D", c)...)
	if deleteErr == nil {
		return nil
	}
	rules, err := r.Run(iptablesExecutable, "-w", "5", "-S")
	if err == nil && !containsRuleMarker(rules, m.ruleID) {
		return nil
	}
	return errors.Join(deleteErr, err)
}

func (m *FirewallManager) linuxRule(action string, c FirewallConfig) []string {
	return []string{"-w", "5", action, "ufw-user-input", "-i", c.InterfaceName,
		"-s", c.ClientNetwork.String(), "-d", c.Address.String() + "/32", "-p", "tcp",
		"--dport", fmt.Sprint(c.Port), "-m", "comment", "--comment", m.ruleID, "-j", "ACCEPT"}
}

func containsRuleMarker(rules []byte, ruleID string) bool {
	// iptables versions can quote the comment when printing the ruleset.
	snapshot := string(rules)
	return strings.Contains(snapshot, "--comment "+ruleID+" ") ||
		strings.Contains(snapshot, "--comment \""+ruleID+"\" ")
}
