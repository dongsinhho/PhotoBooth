//go:build windows

package delivery

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

func TestFirewallUACUsesOnlySystemModulePath(t *testing.T) {
	secured, err := secureFirewallCommand(`C:\Windows\System32`, "powershell.exe", []string{"-NoProfile", "-NonInteractive", "-EncodedCommand", encodePowerShell("Write-Output 'ok'")})
	if err != nil {
		t.Fatal(err)
	}
	data, err := base64.StdEncoding.DecodeString(secured)
	if err != nil {
		t.Fatal(err)
	}
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(data[i*2:])
	}
	script := string(utf16.Decode(units))
	if !strings.Contains(script, `$env:PSModulePath='C:\Windows\System32\WindowsPowerShell\v1.0\Modules';`) {
		t.Fatalf("untrusted module paths not replaced: %s", script)
	}
}

func TestFirewallUACRunnerRejectsUnrecognizedCommands(t *testing.T) {
	runner := windowsFirewallRunner{}
	for _, request := range []struct {
		name string
		args []string
	}{
		{"cmd.exe", []string{"/c", "echo"}},
		{"powershell.exe", []string{"-File", "x.ps1"}},
		{"powershell.exe", []string{"-NoProfile", "-NonInteractive", "-EncodedCommand", "invalid!"}},
	} {
		if _, err := runner.Run(request.name, request.args...); !errors.Is(err, errFirewallUnchanged) {
			t.Fatalf("unsafe request not refused: %v", err)
		}
	}
}

func TestFirewallUACRunnerBlocksWhilePriorOperationRuns(t *testing.T) {
	runner := &windowsFirewallRunner{pending: windows.CurrentProcess()}
	defer func() { runner.pending = 0 }() // CurrentProcess is a pseudo-handle.
	_, err := runner.Run("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodePowerShell("test"))
	if err == nil || errors.Is(err, errFirewallUnchanged) {
		t.Fatalf("active prior operation was not blocked: %v", err)
	}
	runner.pending = 0
	runner.indeterminate = true
	_, err = runner.Run("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodePowerShell("test"))
	if err == nil || errors.Is(err, errFirewallUnchanged) {
		t.Fatalf("indeterminate prior operation was not blocked: %v", err)
	}
}

func TestFirewallUACCancellationDoesNotCreateCleanupWork(t *testing.T) {
	original := shellExecuteExCall
	t.Cleanup(func() { shellExecuteExCall = original })
	shellExecuteExCall = func(...uintptr) (uintptr, uintptr, error) { return 0, 0, windows.ERROR_CANCELLED }
	runner := &windowsFirewallRunner{}
	_, err := runner.Run("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodePowerShell("test"))
	if !errors.Is(err, errFirewallUnchanged) {
		t.Fatalf("canceled UAC was not reported as unchanged: %v", err)
	}
	if runner.pending != 0 || runner.indeterminate {
		t.Fatal("canceled UAC left helper pending")
	}
}

func TestWindowsElevatedRunnerWaitsForTimedOutOperation(t *testing.T) {
	first := make(chan windowsNativeResult, 1)
	launches := 0
	runner := &windowsNativeFirewallRunner{timeout: time.Millisecond, launch: func(string, string) <-chan windowsNativeResult {
		launches++
		if launches == 1 {
			return first
		}
		done := make(chan windowsNativeResult, 1)
		done <- windowsNativeResult{output: []byte("ok")}
		return done
	}}
	args := []string{"-NoProfile", "-NonInteractive", "-EncodedCommand", encodePowerShell("test")}
	if _, err := runner.Run("powershell.exe", args...); err == nil {
		t.Fatal("expected timeout")
	}
	if _, err := runner.Run("powershell.exe", args...); err == nil || launches != 1 {
		t.Fatal("started while previous command was pending")
	}
	first <- windowsNativeResult{}
	if output, err := runner.Run("powershell.exe", args...); err != nil || string(output) != "ok" || launches != 2 {
		t.Fatalf("retry: %q, %v", output, err)
	}
}

// Opt-in only. Run from an unelevated Windows process and approve UAC for
// both application and cleanup of a disposable rule; it opens no listener.
func TestLiveLANFirewallUAC(t *testing.T) {
	scope := liveFirewallScope(t)
	if windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("requires an unelevated caller")
	}
	manager := NewFirewallManager()
	err := manager.Apply(scope)
	if err != nil {
		if !errors.Is(err, errFirewallUnchanged) {
			if cleanup := manager.Remove(scope); cleanup != nil {
				t.Errorf("cleanup rule %s: %v", manager.ruleID, cleanup)
			}
		}
		t.Fatalf("apply temporary rule: %v", err)
	}
	t.Cleanup(func() {
		if err := manager.Remove(scope); err != nil {
			t.Errorf("cleanup rule %s: %v", manager.ruleID, err)
		}
		assertLiveRule(t, manager.ruleID, false)
	})
	assertLiveRule(t, manager.ruleID, true)
}
