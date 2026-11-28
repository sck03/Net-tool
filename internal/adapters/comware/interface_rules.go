package comware

import (
	"fmt"
	"net/netip"
	"strings"

	"networkworkbench/internal/domain"
)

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
		if platform == "comware7" && !strings.HasPrefix(p.Name, "LoopBack") && prefix.Bits() == 32 {
			return fmt.Errorf("当前 MSR Comware 7 规划仅允许 LoopBack 接口使用 /32，其他三层接口须使用 /1–/31")
		}
	}
	return nil
}
