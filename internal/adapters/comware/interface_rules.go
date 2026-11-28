package comware

import (
	"fmt"
	"net/netip"

	"networkworkbench/internal/domain"
)

func interfaceIPv4Constraints(platform string) domain.InterfaceIPv4Constraints {
	if platform == "comware7" {
		return domain.InterfaceIPv4Constraints{MaxPrefixLength: 31, HostPrefixInterfaces: []string{"LoopBack"}}
	}
	return domain.InterfaceIPv4Constraints{MaxPrefixLength: 32, HostPrefixInterfaces: []string{}}
}

// SwitchportMode discards fields that cannot survive a configuration round trip.
// Repeating the current mode is a no-op; changing mode starts with VLAN 1.
func SwitchportMode(p domain.Interface, mode string) (domain.Interface, error) {
	if (p.Mode != "access" && p.Mode != "trunk") || (mode != "access" && mode != "trunk") {
		return p, fmt.Errorf("接口二三层模式切换未认证")
	}
	if p.Mode != mode {
		p.Mode, p.AccessVLAN, p.PVID, p.Allowed = mode, 1, 1, []int{1}
	}
	return p, nil
}

// ValidateInterfaceIPv4 holds platform rules shared by planning and simulation.
// Address syntax is also checked by domain.ValidateIntent at both boundaries.
func ValidateInterfaceIPv4(platform string, p domain.Interface, address string) error {
	if p.Mode != "route" {
		return fmt.Errorf("IPv4 仅支持已识别的三层接口；不隐式切换端口模式")
	}
	if address != "" {
		prefix, err := netip.ParsePrefix(address)
		if err != nil || !domain.ValidIPv4Interface(prefix) {
			return fmt.Errorf("接口 IPv4 地址无效")
		}
		if limit := interfaceIPv4Constraints(platform).MaxPrefixFor(p.Name); prefix.Bits() > limit {
			return fmt.Errorf("当前接口 %s 的 IPv4 前缀须在 /1–/%d 之间", p.Name, limit)
		}
	}
	return nil
}
