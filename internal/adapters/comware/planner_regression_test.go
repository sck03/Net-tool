package comware

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestInterfaceAddressMaskRespectsReviewedBranch(t *testing.T) {
	for _, tc := range []struct {
		platform, name, address string
		reject                  bool
	}{
		{"comware7", "GigabitEthernet1/0/1", "192.0.2.1/32", true},
		{"comware7", "Vlan-interface20", "192.0.2.1/32", true},
		{"comware7", "Route-Aggregation1", "192.0.2.1/32", true},
		{"comware7", "LoopBack0", "192.0.2.1/32", false},
		{"comware7", "GigabitEthernet1/0/1", "192.0.2.1/31", false},
		{"comware5", "Vlan-interface20", "192.0.2.1/32", false},
	} {
		t.Run(tc.platform+"/"+tc.name+"/"+tc.address, func(t *testing.T) {
			port := DefaultInterface(tc.name)
			port.Mode = "route"
			snapshot := domain.Snapshot{Complete: true, Identity: domain.Identity{OS: tc.platform}, State: domain.State{
				Interfaces: map[string]domain.Interface{port.Name: port}, VLANs: map[int]string{1: "", 20: ""},
			}}
			_, err := (Driver{Platform: tc.platform}).Plan(snapshot.View(), domain.Intent{Interfaces: []domain.InterfaceChange{{Name: port.Name, IPv4: &tc.address}}})
			if (err != nil) != tc.reject {
				t.Fatalf("address %s reject=%v error=%v", tc.address, tc.reject, err)
			}
		})
	}
}

func trunkSnapshot(ports int) domain.Snapshot {
	s := domain.Snapshot{Complete: true, State: domain.State{VLANs: map[int]string{}, Interfaces: map[string]domain.Interface{}}}
	for id := 1; id <= 4094; id++ {
		s.State.VLANs[id] = ""
	}
	for n := 1; n <= ports; n++ {
		name := fmt.Sprintf("GigabitEthernet1/0/%d", n)
		s.State.Interfaces[name] = domain.Interface{Name: name, Mode: "trunk", Enabled: true, PVID: 1, Allowed: []int{1}}
	}
	return s
}

func TestTrunkCommandsRespectManualRangeLimit(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		for _, count := range []int{10, 11, 21, 2046} {
			t.Run(fmt.Sprintf("%s/%d", platform, count), func(t *testing.T) {
				s := trunkSnapshot(1)
				values := make([]int, count)
				for i := range values {
					values[i] = 2 * (i + 1)
				}
				for _, remove := range []bool{false, true} {
					change := domain.InterfaceChange{Name: "GigabitEthernet1/0/1", AddVLANs: values}
					prefix := "port trunk permit vlan "
					if remove {
						port := s.State.Interfaces[change.Name]
						port.Allowed = append([]int{1}, values...)
						s.State.Interfaces[change.Name] = port
						change.AddVLANs, change.RemoveVLANs = nil, values
						prefix = "undo " + prefix
					}
					p, err := (Driver{Platform: platform}).Plan(s.View(), domain.Intent{Interfaces: []domain.InterfaceChange{change}})
					if err != nil {
						t.Fatal(err)
					}
					var actual []int
					commands := 0
					for _, step := range p.Steps {
						if !strings.HasPrefix(step.Command, prefix) {
							continue
						}
						words := strings.TrimPrefix(step.Command, prefix)
						if len(strings.Fields(words)) > 10 {
							t.Fatalf("manual permits at most 10 discrete IDs: %s", step.Command)
						}
						ids, err := ParseVLANs(words)
						if err != nil {
							t.Fatal(err)
						}
						actual = append(actual, ids...)
						commands++
					}
					if !slices.Equal(actual, values) || commands != (count+9)/10 {
						t.Fatalf("VLAN coverage/chunking changed: %d commands", commands)
					}
				}
			})
		}
	}
}

func TestTrunkContiguousRangesAreCompactAndOrdered(t *testing.T) {
	s := trunkSnapshot(1)
	port := s.State.Interfaces["GigabitEthernet1/0/1"]
	port.Allowed = []int{1, 4094}
	s.State.Interfaces[port.Name] = port
	values := make([]int, 4092)
	for i := range values {
		values[i] = 4093 - i
	} // Input order must not affect output.
	pvid := 2
	p, err := (Driver{}).Plan(s.View(), domain.Intent{Interfaces: []domain.InterfaceChange{{Name: port.Name, AddVLANs: values, RemoveVLANs: []int{4094}, PVID: &pvid}}})
	if err != nil {
		t.Fatal(err)
	}
	var commands []string
	for _, step := range p.Steps {
		commands = append(commands, step.Command)
	}
	want := []string{"system-view", "interface " + port.Name, "port trunk permit vlan 2 to 4093", "port trunk pvid vlan 2", "undo port trunk permit vlan 4094", "quit", "return"}
	if !slices.Equal(commands, want) {
		t.Fatalf("unexpected commands: %v", commands)
	}
	if !slices.Equal(s.State.Interfaces[port.Name].Allowed, []int{1, 4094}) || values[0] != 4093 {
		t.Fatal("planner mutated inputs")
	}
}

func BenchmarkPlanTrunkVLANs(b *testing.B) {
	s := trunkSnapshot(48)
	var intent domain.Intent
	for name, port := range s.State.Interfaces {
		change := domain.InterfaceChange{Name: name}
		for id := 2; id <= 4094; id++ {
			if id%2 == 0 {
				change.AddVLANs = append(change.AddVLANs, id)
			} else {
				change.RemoveVLANs = append(change.RemoveVLANs, id)
				port.Allowed = append(port.Allowed, id)
			}
		}
		s.State.Interfaces[name] = port
		intent.Interfaces = append(intent.Interfaces, change)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := (Driver{}).Plan(s.View(), intent); err != nil {
			b.Fatal(err)
		}
	}
}

func TestAccessVLANResetUsesUndo(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		t.Run(platform, func(t *testing.T) {
			port := DefaultInterface("GigabitEthernet1/0/1")
			port.AccessVLAN = 20
			s := domain.Snapshot{Complete: true, Identity: domain.Identity{OS: platform}, State: domain.State{
				VLANs: map[int]string{1: "", 20: ""}, Interfaces: map[string]domain.Interface{port.Name: port},
			}}
			vlan := 1
			intent := domain.Intent{Interfaces: []domain.InterfaceChange{{Name: port.Name, AccessVLAN: &vlan}}}
			p, err := (Driver{Platform: platform}).Plan(s.View(), intent)
			if err != nil {
				t.Fatal(err)
			}
			var commands []string
			for _, step := range p.Steps {
				commands = append(commands, step.Command)
			}
			want := []string{"system-view", "interface " + port.Name, "undo port access vlan", "quit", "return"}
			if !slices.Equal(commands, want) {
				t.Fatalf("reset command: %v", commands)
			}
			port.AccessVLAN = 1
			s.State.Interfaces[port.Name] = port
			p, err = (Driver{Platform: platform}).Plan(s.View(), intent)
			if err != nil || len(p.Steps) != 0 {
				t.Fatalf("reset is not idempotent: %+v %v", p, err)
			}
		})
	}
}
