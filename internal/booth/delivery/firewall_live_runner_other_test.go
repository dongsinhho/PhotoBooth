//go:build !linux

package delivery

func configureLiveFirewallManager(m *FirewallManager) *FirewallManager { return m }
