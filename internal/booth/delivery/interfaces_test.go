package delivery

import (
	"net"
	"testing"
)

func TestLANInterfacesForAddressesFiltersAndDerivesPrivateIPv4Subnets(t *testing.T) {
	iface := net.Interface{Index: 4, Name: "wifi"}
	got := lanInterfacesForAddresses(iface, []net.Addr{
		mustCIDR(t, "192.168.10.21/24"),
		mustCIDR(t, "fe80::1/64"),
		mustCIDR(t, "8.8.8.8/24"),
		mustCIDR(t, "127.0.0.1/8"),
		mustCIDR(t, "169.254.10.2/16"),
	})
	if len(got) != 1 {
		t.Fatalf("expected one eligible address, got %#v", got)
	}
	if got[0].Index != 4 || got[0].Name != "wifi" || got[0].Address != "192.168.10.21" || got[0].ClientSubnet != "192.168.10.0/24" {
		t.Fatalf("unexpected LAN candidate: %#v", got[0])
	}
}

func TestLANInterfacesFromSkipsDownAndLoopbackInterfaces(t *testing.T) {
	interfaces := []net.Interface{
		{Index: 1, Name: "lo", Flags: net.FlagUp | net.FlagLoopback},
		{Index: 2, Name: "down"},
	}
	got, err := LANInterfacesFrom(interfaces)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no candidates, got %#v", got)
	}
}

func mustCIDR(t *testing.T, value string) net.Addr {
	t.Helper()
	ip, network, err := net.ParseCIDR(value)
	if err != nil {
		t.Fatal(err)
	}
	return &net.IPNet{IP: ip, Mask: network.Mask}
}

func TestDiscoverLANInterfacesReturnsOnlyPrivateUnicastIPv4(t *testing.T) {
	got, err := DiscoverLANInterfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range got {
		ip := net.ParseIP(candidate.Address)
		if ip == nil || ip.To4() == nil || !ip.IsPrivate() || ip.IsLoopback() || ip.IsMulticast() {
			t.Fatalf("discovery returned an ineligible address: %#v", candidate)
		}
		_, subnet, err := net.ParseCIDR(candidate.ClientSubnet)
		if err != nil || !subnet.Contains(ip) {
			t.Fatalf("candidate subnet %q does not contain address %q", candidate.ClientSubnet, candidate.Address)
		}
	}
}
