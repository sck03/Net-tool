package simulator

import (
	"context"
	"testing"

	"networkworkbench/internal/domain"
)

func TestInvalidIPv4CommandsLeaveSimulatedStateUntouched(t *testing.T) {
	m := &machine{data: Initial(domain.Device{ID: "validation", Platform: "comware7"})}
	s := &session{m: m, scope: "system"}
	before := domain.Hash(m.data.State)
	for _, cmd := range []string{
		"ip route-static 198.51.100.0 24 255.255.255.255",
		"ip route-static 198.51.100.0 24 127.0.0.1",
	} {
		if _, err := s.Execute(context.Background(), domain.Step{Command: cmd}); err == nil {
			t.Fatalf("invalid route accepted: %s", cmd)
		}
	}
	s.scope, s.object = "interface", "GigabitEthernet0/0"
	for _, cmd := range []string{"ip address 192.0.2.255 24", "ip address 127.0.0.1 32"} {
		if _, err := s.Execute(context.Background(), domain.Step{Command: cmd}); err == nil {
			t.Fatalf("invalid interface address accepted: %s", cmd)
		}
	}
	if domain.Hash(m.data.State) != before {
		t.Fatal("rejected command changed simulated state")
	}
}
