package comware

import "slices"

// VLAN IDs are validated at the parser/domain boundaries. A bounded membership
// table avoids hash allocations and repeated sorting; callers retain their input.
func union(a, b []int) []int {
	var members [4095]bool
	for _, values := range [][]int{a, b} {
		for _, id := range values {
			members[id] = true
		}
	}
	out := make([]int, 0, min(len(a)+len(b), 4094))
	for id := 1; id <= 4094; id++ {
		if members[id] {
			out = append(out, id)
		}
	}
	return out
}

func filterVLANs(a, b []int, keepMembers bool) []int {
	var members [4095]bool
	for _, id := range b {
		members[id] = true
	}
	out := make([]int, 0, len(a))
	for _, id := range a {
		if members[id] == keepMembers {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func subtract(a, b []int) []int    { return filterVLANs(a, b, false) }
func intersect(a, b []int) []int   { return filterVLANs(a, b, true) }
func contains(a []int, v int) bool { return slices.Contains(a, v) }
