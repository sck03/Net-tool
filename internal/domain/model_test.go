package domain

import "testing"

func TestTrunkVLANIntentRejectsUnboundedDuplicateAndConflictingLists(t *testing.T) {
	oversized := make([]int, 4095)
	for i := range oversized {
		oversized[i] = 10
	}
	for name, change := range map[string]InterfaceChange{
		"oversized-add":    {AddVLANs: oversized},
		"oversized-remove": {RemoveVLANs: oversized},
		"duplicate-add":    {AddVLANs: []int{10, 10}},
		"duplicate-remove": {RemoveVLANs: []int{10, 10}},
		"conflict":         {AddVLANs: []int{10}, RemoveVLANs: []int{10}},
	} {
		t.Run(name, func(t *testing.T) {
			change.Name = "GigabitEthernet1/0/1"
			if err := ValidateIntent(Intent{Interfaces: []InterfaceChange{change}}); err == nil {
				t.Fatal("invalid VLAN lists accepted")
			}
		})
	}
	full := make([]int, 4094)
	for i := range full {
		full[i] = i + 1
	}
	if err := ValidateIntent(Intent{Interfaces: []InterfaceChange{{Name: "GigabitEthernet1/0/1", AddVLANs: full}}}); err != nil {
		t.Fatal(err)
	}
}
