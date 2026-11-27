package comware

import (
	"fmt"
	"strings"
	"testing"
)

func TestParseConfigBoundsExpandedResources(t *testing.T) {
	if _, err := ParseVLANs(strings.Repeat("1 to 4094 ", 10000)); err == nil {
		t.Fatal("overlapping ranges bypass work budget")
	}
	for _, command := range []string{"port trunk permit vlan 1", "undo port trunk permit vlan 1"} {
		raw := "interface GigabitEthernet1/0/1\n port trunk permit vlan all\n" + strings.Repeat(" "+command+"\n", 400) + "return"
		if _, err := ParseConfig(raw); err == nil || !strings.Contains(err.Error(), "集合处理") {
			t.Fatalf("repeated small updates bypass merge budget: %v", err)
		}
	}
	for _, tc := range []struct {
		name, line string
		count      int
		want       string
	}{
		{"interfaces", "interface GigabitEthernet1/0/%d\n#\n", 513, "接口数量"},
		{"vlan expansion", "interface GigabitEthernet1/0/%d\n port link-type trunk\n port trunk permit vlan all\n#\n", 65, "累计 VLAN"},
		{"routes", "ip route-static 0.0.0.0 0 192.0.2.1\n", 4097, "静态路由"},
		{"lines", "#\n", 32769, "32768 行"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw strings.Builder
			for i := range tc.count {
				if strings.Contains(tc.line, "%d") {
					fmt.Fprintf(&raw, tc.line, i+1)
				} else {
					raw.WriteString(tc.line)
				}
			}
			raw.WriteString("return")
			state, err := ParseConfig(raw.String())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("unbounded parser: %v", err)
			}
			if len(state.Interfaces) > 512 || len(state.Routes) > 4096 {
				t.Fatal("partial result exceeds budget")
			}
		})
	}
}
