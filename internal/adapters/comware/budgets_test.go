package comware

import (
	"fmt"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestPlanBudgetsFinalRouteSetAndOrdersReplacements(t *testing.T) {
	var raw strings.Builder
	for i := range domain.MaxRoutes {
		fmt.Fprintf(&raw, "ip route-static 10.%d.%d.0 24 192.0.2.1\n", i/256, i%256)
	}
	raw.WriteString("return")
	state, err := ParseConfig(raw.String())
	if err != nil {
		t.Fatal(err)
	}
	snapshot := domain.Snapshot{Complete: true, State: state}
	before := domain.Hash(snapshot)
	intent := domain.Intent{Routes: []domain.RouteChange{{Route: domain.Route{Prefix: "198.51.100.0/24", NextHop: "192.0.2.1"}}}}
	if _, err := (Driver{}).Plan(snapshot.View(), intent); err == nil {
		t.Fatal("planned unreadable route count")
	}
	intent.Routes = append(intent.Routes, domain.RouteChange{Route: state.Routes[0], Delete: true})
	plan, err := (Driver{}).Plan(snapshot.View(), intent)
	if err != nil || len(plan.Steps) != 4 || !strings.HasPrefix(plan.Steps[1].Command, "undo ip route-static ") {
		t.Fatalf("replacement at limit was not ordered safely: %+v %v", plan.Steps, err)
	}
	if domain.Hash(snapshot) != before {
		t.Fatal("planning mutated the baseline")
	}
}

func TestPlanBudgetsUnchangedVLANMembershipsAndUsers(t *testing.T) {
	var raw strings.Builder
	for i := range 65 {
		fmt.Fprintf(&raw, "interface GigabitEthernet1/0/%d\n port link-type trunk\n", i+1)
		if i < 64 {
			raw.WriteString(" port trunk permit vlan all\n")
		}
		raw.WriteString("#\n")
	}
	raw.WriteString("return")
	state, err := ParseConfig(raw.String())
	if err != nil {
		t.Fatal(err)
	}
	vlans := make([]int, domain.MaxVLANID-1)
	for i := range vlans {
		vlans[i] = i + 2
	}
	intent := domain.Intent{Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet1/0/65", AddVLANs: vlans}}}
	snapshot := domain.Snapshot{Complete: true, State: state}
	if _, err := (Driver{}).Plan(snapshot.View(), intent); err == nil {
		t.Fatal("unchanged VLAN memberships ignored")
	}
	intent.Interfaces = append(intent.Interfaces, domain.InterfaceChange{Name: "GigabitEthernet1/0/1", RemoveVLANs: vlans})
	if _, err := (Driver{}).Plan(snapshot.View(), intent); err != nil {
		t.Fatalf("valid redistribution rejected: %v", err)
	}
	state.SSHUsers = make([]string, domain.MaxSSHUsers)
	intent = domain.Intent{SSH: &domain.SSHIntent{Username: "admin", SecretRef: "secret", Verification: domain.SSHVerification{Host: "192.0.2.1", Port: 22, Fingerprint: "verified"}}}
	if _, err := (Driver{}).Plan(domain.Snapshot{Complete: true, State: state}.View(), intent); err == nil {
		t.Fatal("unreadable user count accepted")
	}
}

func TestPlanPreservesReadableImplicitDefaultVLANs(t *testing.T) {
	var raw strings.Builder
	for i := range 128 {
		fmt.Fprintf(&raw, "interface GigabitEthernet1/0/%d\n port link-type trunk\n port trunk permit vlan 2 to 2049\n#\n", i+1)
	}
	raw.WriteString("return")
	state, err := ParseConfig(raw.String())
	if err != nil {
		t.Fatal(err)
	}
	s := domain.Snapshot{Complete: true, State: state}
	description := "updated"
	change := domain.InterfaceChange{Name: "GigabitEthernet1/0/1", Description: &description}
	if _, err := (Driver{}).Plan(s.View(), domain.Intent{Interfaces: []domain.InterfaceChange{change}}); err != nil {
		t.Fatalf("implicit default members blocked an unrelated edit: %v", err)
	}
	change.AddVLANs = []int{2050}
	if _, err := (Driver{}).Plan(s.View(), domain.Intent{Interfaces: []domain.InterfaceChange{change}}); err == nil {
		t.Fatal("growth beyond a full expansion budget accepted")
	}
}
