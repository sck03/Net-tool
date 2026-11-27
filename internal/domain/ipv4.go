package domain

import "net/netip"

// ValidIPv4Unicast accepts on-link and private addresses, but not this-network,
// loopback, multicast or reserved/broadcast destinations. A next hop or management
// host has no prefix, so its directed-broadcast status requires network context.
func ValidIPv4Unicast(a netip.Addr) bool {
	if !a.Is4() {
		return false
	}
	b := a.As4()
	return b[0] != 0 && b[0] != 127 && b[0] < 224
}

// ValidIPv4Interface rejects network/broadcast addresses for /1–/30.
// Both addresses of a /31 and an individual /32 are valid host assignments.
func ValidIPv4Interface(p netip.Prefix) bool {
	if !p.IsValid() || !ValidIPv4Unicast(p.Addr()) || p.Bits() == 0 {
		return false
	}
	if p.Bits() >= 31 {
		return true
	}
	b := p.Addr().As4()
	n := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	hostMask := uint32(1)<<(32-p.Bits()) - 1
	host := n & hostMask
	return host != 0 && host != hostMask
}
