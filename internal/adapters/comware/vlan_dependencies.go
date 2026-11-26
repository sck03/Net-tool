package comware

import (
	"fmt"
	"strconv"
	"strings"

	"networkworkbench/internal/domain"
)

// Resolve changed interfaces over the read-only observation while checking each
// port once. Scratch space follows the intent size, not the entire snapshot.
func checkVLANDeletions(state domain.State, changes map[string]domain.Interface, deleted map[int]bool) error {
	var removing [4095]bool
	needed := false
	for id := range deleted {
		if _, exists := state.VLANs[id]; exists {
			removing[id] = true // Intent validation bounds IDs before planning.
			needed = true
		}
	}
	if !needed {
		return nil
	}
	if len(state.Unknown) > 0 {
		return fmt.Errorf("存在未建模的全局配置，无法证明 VLAN 无隐藏引用")
	}
	check := func(id int) error {
		if id < 1 || id >= len(removing) {
			return fmt.Errorf("接口 VLAN 依赖无效，无法安全删除 VLAN")
		}
		if removing[id] {
			return fmt.Errorf("VLAN %d 仍有接口引用", id)
		}
		return nil
	}
	for name, port := range state.Interfaces {
		if next, ok := changes[name]; ok {
			port = next
		}
		if len(port.Unknown) > 0 || (port.Mode != "access" && port.Mode != "trunk" && port.Mode != "route") {
			return fmt.Errorf("接口 %s 含未建模配置或模式，无法证明 VLAN 无隐藏引用", name)
		}
		if suffix, ok := strings.CutPrefix(name, "Vlan-interface"); ok {
			id, _ := strconv.Atoi(suffix)
			if err := check(id); err != nil {
				return err
			}
		}
		switch port.Mode {
		case "access":
			if err := check(port.AccessVLAN); err != nil {
				return err
			}
		case "trunk":
			if err := check(port.PVID); err != nil {
				return err
			}
			for _, id := range port.Allowed {
				if err := check(id); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
