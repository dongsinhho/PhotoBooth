//go:build linux

package delivery

import (
	"errors"
	"testing"
	"time"
)

func TestLinuxFirewallRunnerRejectsUnexpectedCommands(t *testing.T) {
	r := &linuxFirewallRunner{launch: func([]string) (<-chan linuxCommandResult, error) { t.Fatal("unexpected launch"); return nil, nil }, timeout: time.Second}
	for _, args := range [][]string{{"-F"}, {"-w", "5", "-S", "extra"}, {"-w", "5", "-A", "INPUT"}} {
		if _, err := r.Run(iptablesExecutable, args...); !errors.Is(err, errFirewallUnchanged) {
			t.Fatalf("unsafe args accepted: %v, %v", args, err)
		}
	}
}

func TestLinuxFirewallRunnerWaitsForTimedOutOperation(t *testing.T) {
	first := make(chan linuxCommandResult, 1)
	launches := 0
	r := &linuxFirewallRunner{timeout: time.Millisecond, launch: func([]string) (<-chan linuxCommandResult, error) {
		launches++
		if launches == 1 {
			return first, nil
		}
		done := make(chan linuxCommandResult, 1)
		done <- linuxCommandResult{output: []byte("ok")}
		return done, nil
	}}
	args := []string{"-w", "5", "-S"}
	if _, err := r.Run(iptablesExecutable, args...); err == nil {
		t.Fatal("expected timeout")
	}
	if _, err := r.Run(iptablesExecutable, args...); err == nil || launches != 1 {
		t.Fatal("started another operation while first was pending")
	}
	first <- linuxCommandResult{}
	if output, err := r.Run(iptablesExecutable, args...); err != nil || string(output) != "ok" || launches != 2 {
		t.Fatalf("retry after completion: %q, %v", output, err)
	}
}

func TestLinuxFirewallRunnerAcceptsOnlyExactRuleShape(t *testing.T) {
	m := &FirewallManager{ruleID: testRuleID}
	args := m.linuxRule("-A", testFirewallConfig())
	if !validLinuxFirewallCommand(iptablesExecutable, args) {
		t.Fatalf("expected generated rule to pass: %v", args)
	}
	args = append(args, "--extra")
	if validLinuxFirewallCommand(iptablesExecutable, args) {
		t.Fatal("accepted extra arguments")
	}
}
