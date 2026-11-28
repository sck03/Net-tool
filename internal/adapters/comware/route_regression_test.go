package comware

import (
	"fmt"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestNumericMasksPreserveRouteAndInterfaceSemantics(t *testing.T) {
	for _, bits := range []int{0, 24, 31, 32} {
		state, err := ParseConfig(fmt.Sprintf("ip route-static 192.0.2.9 %d 198.51.100.1\ninterface Vlan-interface20\n ip address 192.0.2.9 %d\n#\nreturn", bits, bits))
		if err != nil || len(state.Routes) != 1 || len(state.Unknown) != 0 {
			t.Fatalf("numeric /%d: %+v %v", bits, state, err)
		}
		port := state.Interfaces["Vlan-interface20"]
		if port.IPv4 != fmt.Sprintf("192.0.2.9/%d", bits) || len(port.Unknown) != 0 {
			t.Fatalf("interface address changed: %+v", port)
		}
		intent := domain.Intent{Routes: []domain.RouteChange{{Route: state.Routes[0]}}}
		p, err := (Driver{}).Plan(domain.Snapshot{Complete: true, State: state}.View(), intent)
		if err != nil || len(p.Steps) != 0 {
			t.Fatalf("numeric route re-added: %+v %v", p, err)
		}
	}
	for _, mask := range []string{"33", "-1", "+24", "24x", "255.0.255.0"} {
		state, err := ParseConfig("ip route-static 192.0.2.0 " + mask + " 198.51.100.1\nreturn")
		if err != nil || len(state.Routes) != 0 || len(state.Unknown) != 1 {
			t.Fatalf("invalid mask lost: %s %+v %v", mask, state, err)
		}
	}
}

func BenchmarkPlanStaticRoutes(b *testing.B) {
	s := domain.Snapshot{Complete: true}
	var intent domain.Intent
	for i := range 4096 {
		r := domain.Route{Prefix: fmt.Sprintf("10.%d.%d.0/24", i/256, i%256), NextHop: "192.0.2.1"}
		s.State.Routes = append(s.State.Routes, r)
		intent.Routes = append(intent.Routes, domain.RouteChange{Route: r})
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		p, err := (Driver{}).Plan(s.View(), intent)
		if err != nil || len(p.Steps) != 0 {
			b.Fatal("existing routes changed", err)
		}
	}
}

func TestUnsupportedStaticRouteAttributesBlockRoutePlanning(t *testing.T) {
	for _, command := range []string{
		"ip route-static 192.0.2.0 24 198.51.100.1 preference 120",
		"ip route-static 192.0.2.0 24 198.51.100.1 description backup",
		"ip route-static default-preference 120",
		"ip\troute-static vpn-instance BLUE 192.0.2.0 24 198.51.100.1",
	} {
		t.Run(command, func(t *testing.T) {
			state, err := ParseConfig(command + "\nreturn")
			if err != nil {
				t.Fatal(err)
			}
			for _, remove := range []bool{false, true} {
				intent := domain.Intent{Routes: []domain.RouteChange{{Route: domain.Route{Prefix: "192.0.2.0/24", NextHop: "198.51.100.1"}, Delete: remove}}}
				if _, err := (Driver{}).Plan(domain.Snapshot{Complete: true, State: state}.View(), intent); err == nil {
					t.Fatalf("unsupported route interpreted as absent: %s delete=%v", command, remove)
				}
			}
			name := "RENAMED"
			if _, err := (Driver{}).Plan(domain.Snapshot{Complete: true, State: state}.View(), domain.Intent{Sysname: &name}); err != nil {
				t.Fatalf("unrelated change blocked: %v", err)
			}
		})
	}
}

func TestStaticRoutePrefixIsCanonicalAndIdempotent(t *testing.T) {
	state, err := ParseConfig("ip route-static 192.0.2.9 255.255.255.0 198.51.100.1\nreturn")
	if err != nil {
		t.Fatal(err)
	}
	intent := domain.Intent{Routes: []domain.RouteChange{{Route: domain.Route{Prefix: "192.0.2.0/24", NextHop: "198.51.100.1"}}}}
	plan, err := (Driver{}).Plan(domain.Snapshot{Complete: true, State: state}.View(), intent)
	if err != nil || len(plan.Steps) != 0 {
		t.Fatalf("existing route re-added: %+v %v", plan, err)
	}
	intent.Routes[0].Delete = true
	plan, err = (Driver{}).Plan(domain.Snapshot{Complete: true, State: state}.View(), intent)
	if err != nil || len(plan.Steps) != 3 || !strings.HasPrefix(plan.Steps[1].Command, "undo ip route-static 192.0.2.0 ") {
		t.Fatalf("delete missed existing route: %+v %v", plan, err)
	}
}
