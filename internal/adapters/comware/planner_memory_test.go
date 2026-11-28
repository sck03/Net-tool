package comware

import (
	"fmt"
	"testing"

	"networkworkbench/internal/domain"
)

func TestPlanningLeavesObservedResourcesUnchanged(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		s := trunkSnapshot(8)
		delete(s.State.VLANs, 20)
		name, description := "Engineering", "uplink"
		before := domain.Hash(s)
		intent := domain.Intent{
			VLANs:      []domain.VLANChange{{ID: 20, Name: &name}},
			Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet1/0/1", Description: &description, AddVLANs: []int{20}}},
		}
		first, err := (Driver{Platform: platform}).Plan(s.View(), intent)
		if err != nil {
			t.Fatal(err)
		}
		second, err := (Driver{Platform: platform}).Plan(s.View(), intent)
		if err != nil || domain.Hash(first) != domain.Hash(second) || domain.Hash(s) != before {
			t.Fatalf("planning changed its input: %s %v", platform, err)
		}
		intent.VLANs = append(intent.VLANs, domain.VLANChange{ID: 1, Delete: true})
		if _, err := (Driver{Platform: platform}).Plan(s.View(), intent); err == nil || domain.Hash(s) != before {
			t.Fatal("rejected plan changed its input")
		}
	}
}

func BenchmarkPlanSparseChange(b *testing.B) {
	for _, ports := range []int{48, domain.MaxInterfaces} {
		s := trunkSnapshot(ports)
		name, description := "Renamed", "updated"
		for label, intent := range map[string]domain.Intent{
			"sysname":     {Sysname: &name},
			"description": {Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet1/0/1", Description: &description}}},
		} {
			b.Run(fmt.Sprintf("%d/%s", ports, label), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, err := (Driver{}).Plan(s.View(), intent); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
