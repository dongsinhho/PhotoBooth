//go:build windows

package delivery

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Only the firewall manager's internally generated PowerShell command is
// accepted. UAC approves a separate short-lived elevated process; the kiosk
// itself remains unelevated. No untrusted script file or output file is used.
type windowsFirewallRunner struct {
	mu            sync.Mutex
	pending       windows.Handle
	indeterminate bool
}

func platformFirewallRunner() CommandRunner {
	if windows.GetCurrentProcessToken().IsElevated() {
		return &windowsNativeFirewallRunner{}
	}
	return &windowsFirewallRunner{}
}

type windowsNativeFirewallRunner struct {
	mu      sync.Mutex
	pending <-chan windowsNativeResult
	launch  func(string, string) <-chan windowsNativeResult
	timeout time.Duration
}

type windowsNativeResult struct {
	output []byte
	err    error
}

func (r *windowsNativeFirewallRunner) Run(name string, args ...string) ([]byte, error) {
	systemDir, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, fmt.Errorf("%w: locate Windows PowerShell: %w", errFirewallUnchanged, err)
	}
	secured, err := secureFirewallCommand(systemDir, name, args)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending != nil {
		select {
		case <-r.pending:
			r.pending = nil
		default:
			return nil, errors.New("the previous Windows firewall operation is still running; retry cleanup later")
		}
	}
	launch := r.launch
	if launch == nil {
		launch = launchWindowsNativeFirewall
	}
	timeout := r.timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	result := launch(filepath.Join(systemDir, "WindowsPowerShell", "v1.0", "powershell.exe"), secured)
	select {
	case completed := <-result:
		return completed.output, completed.err
	case <-time.After(timeout):
		r.pending = result
		return nil, errors.New("Windows firewall helper has not finished; retry cleanup later")
	}
}

func launchWindowsNativeFirewall(path, secured string) <-chan windowsNativeResult {
	cmd := exec.Command(path, "-NoProfile", "-NonInteractive", "-EncodedCommand", secured)
	result := make(chan windowsNativeResult, 1)
	go func() { output, err := cmd.CombinedOutput(); result <- windowsNativeResult{output: output, err: err} }()
	return result
}

type shellExecuteInfo struct {
	Size          uint32
	Mask          uint32
	Window        windows.Handle
	Verb          *uint16
	File          *uint16
	Parameters    *uint16
	Directory     *uint16
	Show          int32
	Instance      windows.Handle
	IDList        uintptr
	Class         *uint16
	ClassKey      windows.Handle
	HotKey        uint32
	IconOrMonitor windows.Handle
	Process       windows.Handle
}

var shellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
var shellExecuteExCall = shellExecuteEx.Call

func (r *windowsFirewallRunner) Run(name string, args ...string) ([]byte, error) {
	systemDir, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, fmt.Errorf("%w: locate Windows PowerShell: %w", errFirewallUnchanged, err)
	}
	secured, err := secureFirewallCommand(systemDir, name, args)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.indeterminate {
		return nil, errors.New("the previous Windows firewall operation has an unknown state; inspect firewall policy manually")
	}
	if r.pending != 0 {
		status, err := windows.WaitForSingleObject(r.pending, 0)
		if err != nil || status != windows.WAIT_OBJECT_0 {
			return nil, errors.New("the previous Windows firewall operation is still running; retry cleanup later")
		}
		_ = windows.CloseHandle(r.pending)
		r.pending = 0
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(filepath.Join(systemDir, "WindowsPowerShell", "v1.0", "powershell.exe"))
	if err != nil {
		return nil, fmt.Errorf("%w: invalid PowerShell path", errFirewallUnchanged)
	}
	params, err := windows.UTF16PtrFromString("-NoProfile -NonInteractive -EncodedCommand " + secured)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid firewall command", errFirewallUnchanged)
	}
	info := shellExecuteInfo{Mask: 0x00000040, Verb: verb, File: file, Parameters: params, Show: 0}
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, callErr := shellExecuteExCall(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		if errors.Is(callErr, windows.ERROR_CANCELLED) {
			return nil, fmt.Errorf("%w: Windows administrator approval was canceled", errFirewallUnchanged)
		}
		return nil, fmt.Errorf("%w: start Windows firewall helper: %v", errFirewallUnchanged, callErr)
	}
	if info.Process == 0 {
		r.indeterminate = true
		return nil, errors.New("Windows firewall helper returned no process handle; inspect firewall policy manually")
	}
	status, err := windows.WaitForSingleObject(info.Process, 30000)
	if err != nil || status != windows.WAIT_OBJECT_0 {
		// Keep the handle and refuse further mutations until this process has
		// actually exited. A timed-out elevated command must not race rollback.
		r.pending = info.Process
		return nil, errors.New("Windows firewall helper has not finished; retry cleanup later")
	}
	defer windows.CloseHandle(info.Process)
	var code uint32
	if err := windows.GetExitCodeProcess(info.Process, &code); err != nil {
		return nil, fmt.Errorf("inspect Windows firewall helper: %w", err)
	}
	if code != 0 {
		return nil, fmt.Errorf("Windows firewall helper failed (exit code %d)", code)
	}
	return nil, nil
}

func secureFirewallCommand(systemDir, name string, args []string) (string, error) {
	if !strings.EqualFold(name, "powershell.exe") || len(args) != 4 || args[0] != "-NoProfile" || args[1] != "-NonInteractive" || args[2] != "-EncodedCommand" {
		return "", fmt.Errorf("%w: invalid firewall elevation request", errFirewallUnchanged)
	}
	decoded, err := base64.StdEncoding.DecodeString(args[3])
	if err != nil || len(decoded) == 0 || len(decoded) > 16000 || len(decoded)%2 != 0 {
		return "", fmt.Errorf("%w: invalid firewall command encoding", errFirewallUnchanged)
	}
	units := make([]uint16, len(decoded)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(decoded[i*2:])
	}
	moduleDir := filepath.Join(systemDir, "WindowsPowerShell", "v1.0", "Modules")
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(windows.CurrentProcess(), &created, &exited, &kernel, &user); err != nil {
		return "", fmt.Errorf("%w: inspect firewall helper owner: %w", errFirewallUnchanged, err)
	}
	ticks := (uint64(created.HighDateTime)<<32 | uint64(created.LowDateTime)) + 504911232000000000
	// Once the gate is held, a new booth process cannot pass its lease
	// preflight until this command exits. Reject a late UAC approval after the
	// requesting process has died or its PID has been reused.
	script := "$env:PSModulePath=" + psQuote(moduleDir) + "; $ErrorActionPreference='Stop'; " +
		"$gate=[System.Threading.Mutex]::new($false," + psQuote(windowsLANHelperGate) + "); $owned=$false; " +
		"try { try { $owned=$gate.WaitOne(30000) } catch [System.Threading.AbandonedMutexException] { $owned=$true }; " +
		"if (-not $owned) { throw 'Another firewall operation is active' }; " +
		"$owner=Get-Process -Id " + fmt.Sprint(os.Getpid()) + " -ErrorAction Stop; " +
		"if ($owner.HasExited -or $owner.StartTime.ToUniversalTime().Ticks -ne " + fmt.Sprint(ticks) + ") { throw 'The requesting process is no longer running' }; " +
		string(utf16.Decode(units)) + " } finally { if ($owned) { $gate.ReleaseMutex() }; $gate.Dispose() }"
	return encodePowerShell(script), nil
}
