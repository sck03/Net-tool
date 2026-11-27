package comware

import (
	"strconv"
)

// S5120-EI R2220 and MSR V7 R0821 accept at most ten VLAN IDs/ranges per
// permit/undo command. Input is sorted and unique after set operations.
// Use explicit ranges, never "all", so future VLANs are not authorized.
func trunkVLANCommands(prefix string, vlans []int) []string {
	commands := make([]string, 0, (len(vlans)+9)/10)
	line := make([]byte, 0, len(prefix)+100)
	groups := 0
	for i := 0; i < len(vlans); i++ {
		if groups == 0 {
			line = append(line, prefix...)
		} else {
			line = append(line, ' ')
		}
		start := vlans[i]
		for i+1 < len(vlans) && vlans[i+1] == vlans[i]+1 {
			i++
		}
		line = strconv.AppendInt(line, int64(start), 10)
		if vlans[i] != start {
			line = append(line, " to "...)
			line = strconv.AppendInt(line, int64(vlans[i]), 10)
		}
		groups++
		if groups == 10 || i == len(vlans)-1 {
			commands = append(commands, string(line))
			line = line[:0]
			groups = 0
		}
	}
	return commands
}
