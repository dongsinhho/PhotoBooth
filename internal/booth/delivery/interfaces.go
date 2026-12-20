package delivery

import (
	"net"
	"sort"

	"github.com/dongsinhho/PhotoBooth/internal/booth/lan"
)

// LANInterface describes an active interface with a private IPv4 address.
// It is discovery metadata only; it does not enable a listener or change the
// operating-system firewall.
type LANInterface struct {
	Index        int    `json:"index"`
	Name         string `json:"name"`
	Address      string `json:"address"`
	ClientSubnet string `json:"client_subnet"`
}

// DiscoverLANInterfaces returns active, non-loopback interfaces with at least
// one private unicast IPv4 address. The operator must explicitly choose the
// interface and confirm that its subnet is the intended guest network.
func DiscoverLANInterfaces() ([]LANInterface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	return LANInterfacesFrom(interfaces)
}

// LANInterfacesFrom is separated from OS discovery to keep eligibility and
// subnet derivation deterministic in tests.
func LANInterfacesFrom(interfaces []net.Interface) ([]LANInterface, error) {
	result := make([]LANInterface, 0)
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Index <= 0 {
			continue
		}
		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}
		result = append(result, lanInterfacesForAddresses(iface, addresses)...)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name != result[j].Name {
			return result[i].Name < result[j].Name
		}
		return result[i].Address < result[j].Address
	})
	return result, nil
}

func lanInterfacesForAddresses(iface net.Interface, addresses []net.Addr) []LANInterface {
	result := make([]LANInterface, 0, len(addresses))
	for _, address := range addresses {
		ipNet, ok := address.(*net.IPNet)
		if !ok || ipNet == nil || ipNet.IP == nil || ipNet.Mask == nil {
			continue
		}
		ipv4 := ipNet.IP.To4()
		if ipv4 == nil || ipv4.IsLoopback() || ipv4.IsUnspecified() || ipv4.IsMulticast() || !ipv4.IsPrivate() {
			continue
		}
		mask := ipNet.Mask
		if len(mask) == net.IPv6len {
			mask = mask[net.IPv6len-net.IPv4len:]
		}
		if len(mask) != net.IPv4len {
			continue
		}
		subnet := &net.IPNet{IP: ipv4.Mask(mask), Mask: mask}
		if !lan.IsPrivateSubnet(subnet) {
			continue
		}
		result = append(result, LANInterface{
			Index: iface.Index, Name: iface.Name,
			Address: ipv4.String(), ClientSubnet: subnet.String(),
		})
	}
	return result
}
