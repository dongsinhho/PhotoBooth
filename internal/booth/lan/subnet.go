package lan

import "net"

// IsPrivateSubnet reports whether the entire canonical IPv4 network is
// contained in an RFC 1918 range.
func IsPrivateSubnet(network *net.IPNet) bool {
	if network == nil {
		return false
	}
	ip := network.IP.To4()
	prefix, bits := network.Mask.Size()
	if ip == nil || bits != 32 || !ip.Equal(ip.Mask(network.Mask)) {
		return false
	}
	return ip[0] == 10 && prefix >= 8 ||
		ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31 && prefix >= 12 ||
		ip[0] == 192 && ip[1] == 168 && prefix >= 16
}
