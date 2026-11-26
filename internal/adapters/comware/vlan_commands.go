package comware

import (
	"strconv"
	"strings"
)

// S5120-EI R2220 and MSR V7 R0821 accept at most ten VLAN IDs/ranges per
// permit/undo command. Input is sorted and unique after set operations.
// Use explicit ranges, never "all", so future VLANs are not authorized.
func trunkVLANCommands(prefix string, vlans []int) []string {
	var commands []string
	var line strings.Builder
	groups := 0
	for i := 0; i < len(vlans); i++ {
		if groups == 0 {
			line.WriteString(prefix)
		} else {
			line.WriteByte(' ')
		}
		start := vlans[i]
		for i+1 < len(vlans) && vlans[i+1] == vlans[i]+1 {
			i++
		}
		line.WriteString(strconv.Itoa(start))
		if vlans[i] != start {
			line.WriteString(" to ")
			line.WriteString(strconv.Itoa(vlans[i]))
		}
		groups++
		if groups == 10 || i == len(vlans)-1 {
			commands = append(commands, line.String())
			line.Reset()
			groups = 0
		}
	}
	return commands
}
