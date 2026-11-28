package simulator

import (
	"context"
	"reflect"
	"testing"
	"time"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/domain"
)

func TestSwitchportModeRoundTrip(t *testing.T) {
	for _, reboot := range []bool{false, true} {
		m := &machine{data: Initial(domain.Device{Platform: "comware5"})}
		s := &session{owner: New(&countingRepository{}), m: m}
		execute := func(command string, replies ...domain.Reply) {
			t.Helper()
			if _, err := s.Execute(context.Background(), domain.Step{Command: command, Replies: replies}); err != nil {
				t.Fatal(command, err)
			}
		}
		execute("interface GigabitEthernet1/0/1")
		execute("port link-type trunk")
		execute("port trunk permit vlan 10")
		execute("port trunk pvid vlan 10")
		if reboot {
			execute("save force")
			execute("reboot", domain.Reply{Answer: "n"}, domain.Reply{Answer: "y"})
			execute("interface GigabitEthernet1/0/1")
		}
		execute("port link-type access")
		p := m.data.State.Interfaces["GigabitEthernet1/0/1"]
		if p.AccessVLAN != 1 || p.PVID != 1 || !reflect.DeepEqual(p.Allowed, []int{1}) {
			t.Fatalf("hidden fields survived: %+v", p)
		}
		parsed, err := comware.ParseConfig(m.data.render())
		if err != nil || !reflect.DeepEqual(parsed, m.data.State) {
			t.Fatal("render/parse drift", err)
		}
	}
}

func TestInterfaceIPv4RejectsInvalidModesAndPlatformMasks(t *testing.T) {
	for _, tc := range []struct{ platform, name, command string }{
		{"comware5", "GigabitEthernet1/0/1", "ip address 192.0.2.1 24"},
		{"comware5", "GigabitEthernet1/0/1", "undo ip address"},
		{"comware7", "GigabitEthernet0/1", "ip address 192.0.2.1 32"},
	} {
		m := &machine{data: Initial(domain.Device{Platform: tc.platform})}
		repo := &countingRepository{}
		s := &session{owner: New(repo), m: m, scope: "interface", object: tc.name}
		before := domain.Hash(m.data)
		if _, err := s.Execute(context.Background(), domain.Step{Command: tc.command}); err == nil {
			t.Fatal("accepted", tc)
		}
		if domain.Hash(m.data) != before || repo.writes != 0 {
			t.Fatal("rejected command changed state")
		}
	}
}

func TestClosedDoesNotWaitForConfigurationLock(t *testing.T) {
	m := &machine{}
	s := &session{m: m}
	m.mu.Lock()
	done := make(chan bool, 1)
	go func() { done <- s.Closed() }()
	select {
	case closed := <-done:
		if closed {
			t.Error("new session closed")
		}
	case <-time.After(time.Second):
		t.Error("state query waited on configuration I/O")
	}
	m.mu.Unlock()
}

func TestPlannedModeChangesRetainExplicitVLANIntent(t *testing.T) {
	m := &machine{data: Initial(domain.Device{Platform: "comware5"})}
	s := &session{owner: New(&countingRepository{}), m: m}
	driver := comware.Driver{Platform: "comware5"}
	trunk, access, one, ten := "trunk", "access", 1, 10
	for _, change := range []domain.InterfaceChange{
		{Mode: &trunk, PVID: &ten, AddVLANs: []int{10}},
		{PVID: &one, RemoveVLANs: []int{10}},
		{Mode: &access, AccessVLAN: &ten},
	} {
		change.Name = "GigabitEthernet1/0/1"
		before, err := driver.Collect(context.Background(), s, "device")
		if err != nil {
			t.Fatal(err)
		}
		plan, err := driver.Plan(before.View(), domain.Intent{Interfaces: []domain.InterfaceChange{change}})
		if err != nil {
			t.Fatal(err)
		}
		for _, step := range plan.Steps {
			if _, err := s.Execute(context.Background(), step); err != nil {
				t.Fatal(step.Command, err)
			}
		}
	}
	if p := m.data.State.Interfaces["GigabitEthernet1/0/1"]; p.Mode != "access" || p.AccessVLAN != 10 {
		t.Fatalf("lost explicit VLAN: %+v", p)
	}
}
