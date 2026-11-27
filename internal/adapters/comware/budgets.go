package comware

import (
	"fmt"

	"networkworkbench/internal/domain"
)

// Check the whole resulting interface set, including unchanged interfaces.
// Unknown raw lines retain their independent byte/line/work limits at collection.
func checkFinalInterfaces(state domain.State, changes map[string]domain.Interface) error {
	if len(state.Interfaces) > domain.MaxInterfaces {
		return fmt.Errorf("接口总量超过 %d 个读取上限", domain.MaxInterfaces)
	}
	before, expanded := 0, 0
	for name, old := range state.Interfaces {
		before += vlanReadCost(old)
		next, ok := changes[name]
		if !ok {
			next = old
		}
		expanded += vlanReadCost(next)
	}
	// A complete baseline can include implicit VLAN 1 members that did not spend
	// parser expansion budget. Preserve no-op/shrinking plans at that boundary,
	// while preventing any further growth beyond the supported total.
	if expanded > domain.MaxVLANExpansion && expanded > before {
		return fmt.Errorf("变更后累计 Trunk VLAN 超过 %d 项读取上限", domain.MaxVLANExpansion)
	}
	return nil
}

func vlanReadCost(p domain.Interface) int {
	if p.Mode != "trunk" || len(p.Allowed) == 1 && p.Allowed[0] == 1 {
		return 0
	}
	n := len(p.Allowed)
	if !contains(p.Allowed, 1) {
		n++
	}
	return n
}
