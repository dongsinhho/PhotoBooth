//go:build linux

package delivery

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// RunLinuxFirewallHelper executes only one narrowly scoped iptables command.
// The packaged executable invoking this function must be root-owned and not
// writable by non-root users. It is not a general-purpose root shell.
func RunLinuxFirewallHelper(args []string) error {
	if os.Geteuid() != 0 || len(args) < 5 {
		return errors.New("invalid LAN firewall helper request")
	}
	pid, err := strconv.Atoi(args[0])
	if err != nil || pid <= 1 || pid != os.Getppid() {
		return errors.New("invalid LAN firewall helper parent")
	}
	if !validLinuxFirewallCommand(iptablesExecutable, args[2:]) || !validLinuxHelperScope(args[2:]) {
		return errors.New("invalid LAN firewall helper command")
	}
	gate, err := net.Listen("unix", linuxLANHelperGate)
	if err != nil {
		return errors.New("another LAN firewall operation is active")
	}
	defer gate.Close()
	start, err := linuxProcessStart(pid)
	if err != nil || start != args[1] {
		return errors.New("requesting process no longer exists")
	}
	if rawUID := os.Getenv("PKEXEC_UID"); rawUID != "" {
		uid, err := strconv.ParseUint(rawUID, 10, 32)
		if err != nil {
			return errors.New("invalid authorization identity")
		}
		info, err := os.Stat(fmt.Sprintf("/proc/%d", pid))
		if err != nil {
			return errors.New("cannot inspect requesting process")
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || uint64(stat.Uid) != uid {
			return errors.New("authorization identity does not own the requesting process")
		}
		ownerExe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
		if err != nil || ownerExe != "/usr/lib/photobooth/PhotoBooth" {
			return errors.New("requester is not the installed PhotoBooth application")
		}
	}
	cmd := exec.Command(iptablesExecutable, args[2:]...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	// Keep the gate open in the iptables child as well. If the helper dies,
	// the child is killed and normally retains the gate until it exits.
	unixGate, ok := gate.(*net.UnixListener)
	if !ok {
		return errors.New("invalid LAN firewall helper gate")
	}
	gateFile, err := unixGate.File()
	if err != nil {
		return fmt.Errorf("duplicate firewall helper gate: %w", err)
	}
	defer gateFile.Close()
	cmd.ExtraFiles = []*os.File{gateFile}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("iptables failed: %w", err)
	}
	return nil
}

func linuxProcessStart(pid int) (string, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil || len(data) > 8192 {
		return "", errors.New("cannot read process identity")
	}
	end := strings.LastIndexByte(string(data), ')')
	if end < 0 {
		return "", errors.New("invalid process identity")
	}
	fields := strings.Fields(string(data[end+1:]))
	if len(fields) <= 19 {
		return "", errors.New("incomplete process identity")
	}
	if _, err := strconv.ParseUint(fields[19], 10, 64); err != nil {
		return "", errors.New("invalid process start time")
	}
	return fields[19], nil
}

func trustedLinuxHelper(path string) error {
	if !filepath.IsAbs(path) {
		return errors.New("LAN firewall helper path is not absolute")
	}
	for current := filepath.Clean(path); ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil {
			return fmt.Errorf("LAN firewall helper is unavailable: %w", err)
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || stat.Uid != 0 || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o022 != 0 {
			return errors.New("LAN firewall helper path is not protected by root ownership")
		}
		if current == path && !info.Mode().IsRegular() {
			return errors.New("LAN firewall helper is not a regular file")
		}
		if current == "/" {
			break
		}
		if current != path && !info.IsDir() {
			return errors.New("LAN firewall helper parent is not a directory")
		}
	}
	return nil
}

func validLinuxHelperScope(args []string) bool {
	if len(args) == 3 && args[2] == "-S" {
		return true
	}
	if len(args) != 20 {
		return false
	}
	address, localNet, err := net.ParseCIDR(args[9])
	if err != nil || localNet.String() != address.String()+"/32" {
		return false
	}
	_, subnet, err := net.ParseCIDR(args[7])
	if err != nil {
		return false
	}
	port, err := strconv.Atoi(args[13])
	if err != nil {
		return false
	}
	config := FirewallConfig{InterfaceName: args[5], Address: address, ClientNetwork: subnet, Port: port}
	if validateFirewallConfig(config) != nil || strings.HasPrefix(config.InterfaceName, "-") || strings.ContainsAny(config.InterfaceName, "+! \t") || len(config.InterfaceName) > 15 {
		return false
	}
	const prefix = "PhotoBooth-LAN-Delivery-"
	id := args[17]
	if !strings.HasPrefix(id, prefix) {
		return false
	}
	suffix := strings.TrimPrefix(id, prefix)
	suffix = strings.TrimPrefix(suffix, "V2-")
	return len(suffix) == 26 && strings.Trim(suffix, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") == ""
}
