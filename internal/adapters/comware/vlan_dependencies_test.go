package comware

import (
	"fmt"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestVLANDeletionChecksFinalDependencies(t *testing.T) {
	for _, tc := range []struct {
		name, config string
		change       domain.InterfaceChange
		wantError    bool
	}{
		{"access", "interface GigabitEthernet1/0/1\n port access vlan 20", domain.InterfaceChange{}, true},
		{"trunk allowed", "interface GigabitEthernet1/0/1\n port link-type trunk\n port trunk permit vlan 20", domain.InterfaceChange{}, true},
		{"trunk pvid", "interface GigabitEthernet1/0/1\n port link-type trunk\n port trunk pvid vlan 20", domain.InterfaceChange{}, true},
		{"SVI", "interface Vlan-interface20", domain.InterfaceChange{}, true},
		{"unknown interface", "interface GigabitEthernet1/0/1\n qos apply policy custom inbound", domain.InterfaceChange{}, true},
		{"unmodeled mode", "interface GigabitEthernet1/0/1\n port link-type hybrid", domain.InterfaceChange{}, true},
		{"global unknown", "voice vlan 20 enable", domain.InterfaceChange{}, true},
		{"unreferenced", "interface GigabitEthernet1/0/1", domain.InterfaceChange{}, false},
		{"remove final reference", "interface GigabitEthernet1/0/1\n port link-type trunk\n port trunk permit vlan 20", domain.InterfaceChange{Name: "GigabitEthernet1/0/1", RemoveVLANs: []int{20}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state, err := ParseConfig("vlan 20\n#\n" + tc.config + "\n#\nreturn")
			if err != nil {
				t.Fatal(err)
			}
			intent := domain.Intent{VLANs: []domain.VLANChange{{ID: 20, Delete: true}}}
			if tc.change.Name != "" {
				intent.Interfaces = []domain.InterfaceChange{tc.change}
			}
			before := domain.Hash(state)
			plan, err := (Driver{}).Plan(domain.Snapshot{Complete: true, State: state}.View(), intent)
			if (err != nil) != tc.wantError {
				t.Fatalf("Plan error=%v, wantError=%v", err, tc.wantError)
			}
			if domain.Hash(state) != before {
				t.Fatal("planning mutated observed dependencies")
			}
			if !tc.wantError && !strings.Contains(fmt.Sprint(plan.Steps), "undo vlan 20") {
				t.Fatal("missing deletion")
			}
		})
	}
}

func TestDefaultCheckRejectsExplicitNonDefaultResources(t *testing.T) {
	for _, config := range []string{
		"vlan 1\n name CUSTOM",
		"interface GigabitEthernet1/0/1\n port link-type hybrid",
		"interface GigabitEthernet1/0/1\n port link-type unexpected",
		"interface GigabitEthernet1/0/1\n port trunk permit vlan 20",
		"interface GigabitEthernet1/0/1\n undo port trunk permit vlan 1",
	} {
		t.Run(config, func(t *testing.T) {
			state, err := ParseConfig(config + "\n#\nreturn")
			if err != nil {
				t.Fatal(err)
			}
			snapshot := domain.Snapshot{Complete: true, State: state, Main: domain.ConfigFile{Status: "absent"}, Backup: domain.ConfigFile{Status: "absent"}}
			if err := (Driver{}).CheckDefault(snapshot); err == nil {
				t.Fatal("non-default configuration accepted after reset")
			}
		})
	}
}

func TestVLANNameResetIsExplicitAndIdempotent(t *testing.T) {
	state, _ := ParseConfig("vlan 20\n name OFFICE\n#\nreturn")
	snapshot := domain.Snapshot{Complete: true, State: state}
	for _, platform := range []string{"comware5", "comware7"} {
		t.Run(platform, func(t *testing.T) {
			for _, name := range []*string{nil, new(string)} {
				intent := domain.Intent{VLANs: []domain.VLANChange{{ID: 20, Name: name}}}
				plan, err := (Driver{Platform: platform}).Plan(snapshot.View(), intent)
				if err != nil {
					t.Fatal(err)
				}
				if name == nil && len(plan.Steps) != 0 {
					t.Fatal("omitted name must preserve the current name")
				}
				if name != nil && !strings.Contains(fmt.Sprint(plan.Steps), "undo name") {
					t.Fatal("empty explicit name must restore the default")
				}
			}
		})
	}
	state.VLANs[20] = ""
	plan, err := (Driver{}).Plan(snapshot.View(), domain.Intent{VLANs: []domain.VLANChange{{ID: 20, Name: new(string)}}})
	if err != nil || len(plan.Steps) != 0 {
		t.Fatalf("default name must be idempotent: %v %v", plan.Steps, err)
	}
}

func BenchmarkPlanDeleteVLANs(b *testing.B) {
	snapshot := trunkSnapshot(512)
	var intent domain.Intent
	for id := 2; id <= 4094; id++ {
		intent.VLANs = append(intent.VLANs, domain.VLANChange{ID: id, Delete: true})
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := (Driver{}).Plan(snapshot.View(), intent); err != nil {
			b.Fatal(err)
		}
	}
}
