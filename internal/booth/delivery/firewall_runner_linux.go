//go:build linux

package delivery

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"time"
)

type linuxCommandResult struct {
	output []byte
	err    error
}
type linuxFirewallRunner struct {
	mu      sync.Mutex
	pending <-chan linuxCommandResult
	launch  func([]string) (<-chan linuxCommandResult, error)
	timeout time.Duration
}

func platformFirewallRunner() CommandRunner {
	return &linuxFirewallRunner{launch: launchLinuxFirewall, timeout: 30 * time.Second}
}

func (r *linuxFirewallRunner) Run(name string, args ...string) ([]byte, error) {
	if !validLinuxFirewallCommand(name, args) {
		return nil, fmt.Errorf("%w: invalid Ubuntu firewall command", errFirewallUnchanged)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending != nil {
		select {
		case <-r.pending:
			r.pending = nil
		default:
			return nil, errors.New("the previous Ubuntu firewall operation is still running; retry cleanup later")
		}
	}
	result, err := r.launch(args)
	if err != nil {
		return nil, fmt.Errorf("%w: start Ubuntu authorization: %w", errFirewallUnchanged, err)
	}
	select {
	case finished := <-result:
		return finished.output, finished.err
	case <-time.After(r.timeout):
		r.pending = result
		return nil, errors.New("Ubuntu firewall authorization has not finished; retry cleanup later")
	}
}

func validLinuxFirewallCommand(name string, args []string) bool {
	if name != iptablesExecutable || len(args) < 3 || args[0] != "-w" || args[1] != "5" {
		return false
	}
	if args[2] == "-S" {
		return len(args) == 3
	}
	if len(args) != 20 || (args[2] != "-A" && args[2] != "-C" && args[2] != "-D") {
		return false
	}
	return args[3] == "ufw-user-input" && args[4] == "-i" && args[6] == "-s" && args[8] == "-d" &&
		args[10] == "-p" && args[11] == "tcp" && args[12] == "--dport" && args[14] == "-m" && args[15] == "comment" && args[16] == "--comment" && args[18] == "-j" && args[19] == "ACCEPT"
}

func launchLinuxFirewall(args []string) (<-chan linuxCommandResult, error) {
	return launchLinuxFirewallAt("/usr/lib/photobooth/lan-firewall-helper", args)
}

func launchLinuxFirewallAt(helper string, args []string) (<-chan linuxCommandResult, error) {
	if err := trustedLinuxHelper(helper); err != nil {
		return nil, err
	}
	if os.Geteuid() != 0 {
		exe, err := os.Executable()
		if err != nil || exe != "/usr/lib/photobooth/PhotoBooth" {
			return nil, errors.New("Ubuntu LAN delivery requires the installed PhotoBooth package")
		}
	}
	start, err := linuxProcessStart(os.Getpid())
	if err != nil {
		return nil, err
	}
	parameters := append([]string{strconv.Itoa(os.Getpid()), start}, args...)
	var cmd *exec.Cmd
	if os.Geteuid() == 0 {
		cmd = exec.Command(helper, parameters...)
	} else {
		cmd = exec.Command("/usr/bin/pkexec", append([]string{helper}, parameters...)...)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	var output boundedCommandOutput
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	result := make(chan linuxCommandResult, 1)
	go func() {
		err := cmd.Wait()
		data, truncated := output.Bytes()
		if truncated {
			err = errors.Join(err, errors.New("Ubuntu firewall output exceeded its size limit"))
		}
		if err != nil {
			err = fmt.Errorf("Ubuntu firewall authorization failed: %w: %s", err, string(data))
		}
		result <- linuxCommandResult{output: data, err: err}
	}()
	return result, nil
}

type boundedCommandOutput struct {
	mu        sync.Mutex
	data      bytes.Buffer
	truncated bool
}

func (b *boundedCommandOutput) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	remaining := (1 << 20) - b.data.Len()
	if len(p) > remaining {
		b.truncated = true
	}
	if remaining > 0 {
		if len(p) > remaining {
			p = p[:remaining]
		}
		_, _ = b.data.Write(p)
	}
	return n, nil
}
func (b *boundedCommandOutput) Bytes() ([]byte, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]byte(nil), b.data.Bytes()...), b.truncated
}
