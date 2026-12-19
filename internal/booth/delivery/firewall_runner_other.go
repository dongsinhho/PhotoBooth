//go:build !windows && !linux

package delivery

func platformFirewallRunner() CommandRunner { return systemCommandRunner{} }
