//go:build linux

package delivery

import (
	"os"
	"time"
)

func configureLiveFirewallManager(m *FirewallManager) *FirewallManager {
	if path := os.Getenv("PHOTOBOOTH_FIREWALL_HELPER_TEST_PATH"); path != "" && os.Geteuid() == 0 {
		m.Runner = &linuxFirewallRunner{timeout: 30 * time.Second, launch: func(args []string) (<-chan linuxCommandResult, error) { return launchLinuxFirewallAt(path, args) }}
	}
	return m
}
