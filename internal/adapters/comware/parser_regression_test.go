package comware

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestConfigRequiresStandaloneTerminator(t *testing.T) {
	for _, raw := range []string{"sysname return", "sysname LAB\n description return", "sysname LAB\nreturn extra", "return\n#"} {
		if _, err := ParseConfig(raw); err == nil {
			t.Errorf("accepted incomplete configuration %q", raw)
		}
	}
	if _, err := ParseConfig("sysname LAB\r\nreturn \r\n\t"); err != nil {
		t.Fatal(err)
	}
}

func TestMalformedPortVLANsRemainUnknownAndBlockPlanning(t *testing.T) {
	for _, command := range []string{"port access vlan", "port access vlan bad", "port access vlan 0", "port access vlan 4095", "port trunk pvid vlan -1", "port trunk pvid vlan 4095", "port trunk pvid vlan bad"} {
		state, err := ParseConfig("interface GigabitEthernet1/0/1\n " + command + "\n#\nreturn")
		if err != nil {
			t.Fatal(err)
		}
		port := state.Interfaces["GigabitEthernet1/0/1"]
		if !slices.Contains(port.Unknown, command) || port.AccessVLAN != 1 || port.PVID != 1 {
			t.Fatalf("invalid VLAN became a resource: %+v", port)
		}
		mode := "trunk"
		if _, err := (Driver{}).Plan(domain.Snapshot{Complete: true, State: state}.View(), domain.Intent{Interfaces: []domain.InterfaceChange{{Name: port.Name, Mode: &mode}}}); err == nil {
			t.Fatal("unparsed VLAN permitted a structural change")
		}
	}
}

func TestVLANListBoundariesAndNormalization(t *testing.T) {
	for _, value := range []string{"", " \t", "all 1", "1,2", "1-2", "-1", "4094 to 4095"} {
		if _, err := ParseVLANs(value); err == nil {
			t.Errorf("accepted invalid VLAN list %q", value)
		}
	}
	for _, value := range []string{"all", " all \t", "1 to 4094", "4094 2 to 4093 1 1"} {
		got, err := ParseVLANs(value)
		if err != nil || len(got) != 4094 || got[0] != 1 || got[4093] != 4094 || !slices.IsSorted(got) {
			t.Errorf("incorrect full range %q: len=%d err=%v", value, len(got), err)
		}
	}
}

func TestVLANUnionDoesNotMutateIntentOrObservedState(t *testing.T) {
	a, b := []int{30, 1, 30}, []int{20, 1, 10}
	if got := union(a, b); !slices.Equal(got, []int{1, 10, 20, 30}) {
		t.Fatal("incorrect VLAN union", got)
	}
	if !slices.Equal(a, []int{30, 1, 30}) || !slices.Equal(b, []int{20, 1, 10}) {
		t.Fatal("combining VLAN lists changed the input")
	}
}

func BenchmarkParseVLANs(b *testing.B) {
	for _, value := range []string{"1 10 to 12 12", "1 to 4094", "all"} {
		b.Run(value, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := ParseVLANs(value); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkParseTrunkConfiguration(b *testing.B) {
	var raw strings.Builder
	for i := 1; i <= 48; i++ {
		fmt.Fprintf(&raw, "interface GigabitEthernet1/0/%d\n port link-type trunk\n port trunk permit vlan all\n#\n", i)
	}
	raw.WriteString("return")
	config := raw.String()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ParseConfig(config); err != nil {
			b.Fatal(err)
		}
	}
}
