//go:build linux

package delivery

import (
	"fmt"
	"io"
	"net"
)

const linuxLANHelperGate = "@photobooth-lan-helper-v1"

// An abstract Unix socket is shared across users in the network namespace,
// leaves no filesystem object, and is released by the kernel on process exit.
func acquireLANLease() (io.Closer, error) {
	lease, err := net.Listen("unix", "@photobooth-lan-delivery-v1")
	if err != nil {
		return nil, fmt.Errorf("acquire LAN coordination lease: %w", err)
	}
	gate, err := net.Listen("unix", linuxLANHelperGate)
	if err != nil {
		_ = lease.Close()
		return nil, fmt.Errorf("a previous LAN firewall operation is still running: %w", err)
	}
	if err := gate.Close(); err != nil {
		_ = lease.Close()
		return nil, fmt.Errorf("release LAN helper gate: %w", err)
	}
	return lease, nil
}
