package simulator

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/domain"
)

type countingRepository struct{ writes int }

func (*countingRepository) Get(string, string, any) error   { panic("unexpected read") }
func (r *countingRepository) Put(string, string, any) error { r.writes++; return nil }

func TestPlatformConfigurationSurvivesSaveAndReset(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		t.Run(platform, func(t *testing.T) {
			m := &machine{data: Initial(domain.Device{ID: "platform", Platform: platform})}
			s := &session{owner: New(&countingRepository{}), m: m}
			execute := func(command string, replies ...domain.Reply) string {
				t.Helper()
				out, err := s.Execute(context.Background(), domain.Step{Command: command, Replies: replies})
				if err != nil {
					t.Fatal(command, err)
				}
				return out
			}
			prefix := "version " + map[string]string{"comware5": "5.20", "comware7": "7.1.070"}[platform] + "\n"
			initial := execute("display current-configuration")
			if !strings.HasPrefix(initial, prefix) || initial != execute("display saved-configuration") {
				t.Fatal("new device has version drift or unsaved differences")
			}
			execute("sysname SAVED")
			execute("save force")
			execute("sysname UNSAVED")
			execute("reboot", domain.Reply{Answer: "n"}, domain.Reply{Answer: "y"})
			if m.data.State.Sysname != "SAVED" || execute("display current-configuration") != execute("display saved-configuration") {
				t.Fatal("save/reboot configuration drift")
			}
			execute("reset saved-configuration main", domain.Reply{Answer: "y"})
			execute("reset saved-configuration backup", domain.Reply{Answer: "y"})
			execute("reboot", domain.Reply{Answer: "n"}, domain.Reply{Answer: "y"})
			if output := execute("display current-configuration"); !strings.HasPrefix(output, prefix) || m.data.State.Sysname != "H3C" {
				t.Fatal("reset changed platform", output)
			}
		})
	}
}

func TestRejectedManualCommandsLeaveDataAndScopeUntouched(t *testing.T) {
	repo := &countingRepository{}
	m := &machine{data: Initial(domain.Device{ID: "validation", Platform: "comware5"})}
	s := &session{owner: New(repo), m: m}
	for _, tc := range []struct{ scope, object, command string }{
		{"system", "", "vlan 4095"}, {"system", "", "vlan invalid"}, {"system", "", "vlan 0"},
		{"system", "", "undo vlan 1"}, {"system", "", "undo vlan 10"},
		{"system", "", "sysname invalid name"}, {"vlan", "10", "name invalid name"},
		{"system", "", "local-user "}, {"system", "", "local-user valid unsupported"},
		{"system", "", "local-user valid class manage"}, {"user", "operator", "password simple "},
		{"interface", "GigabitEthernet1/0/1", "interface missing"},
		{"interface", "GigabitEthernet1/0/1", "port access vlan 4095"},
		{"interface", "GigabitEthernet1/0/1", "port access vlan invalid"},
		{"interface", "GigabitEthernet1/0/1", "port link-type invalid"},
		{"interface", "GigabitEthernet1/0/1", "description " + strings.Repeat("x", 81)},
		{"interface", "GigabitEthernet1/0/24", "port trunk pvid vlan 0"},
		{"interface", "GigabitEthernet1/0/24", "port trunk permit vlan 4095"},
		{"interface", "Vlan-interface1", "undo ip address nonsense"},
		{"system", "", "service-type nonsense"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			s.scope, s.object = tc.scope, tc.object
			before := domain.Hash(m.data)
			if _, err := s.Execute(context.Background(), domain.Step{Command: tc.command}); err == nil {
				t.Fatal("invalid command accepted")
			}
			if domain.Hash(m.data) != before || s.scope != tc.scope || s.object != tc.object || repo.writes != 0 {
				t.Fatal("rejected command changed state or view")
			}
		})
	}
}

func TestNoOpCommandsAvoidWritesButRetryDirtyState(t *testing.T) {
	repo := &countingRepository{}
	m := &machine{data: Initial(domain.Device{ID: "no-op", Platform: "comware5"})}
	s := &session{owner: New(repo), m: m}
	for _, cmd := range []string{"sysname LAB-SW01", "vlan 10", "interface GigabitEthernet1/0/1", "port access vlan 10", "undo shutdown"} {
		if _, err := s.Execute(context.Background(), domain.Step{Command: cmd}); err != nil {
			t.Fatal(err)
		}
	}
	if repo.writes != 0 {
		t.Fatal("no-op serialized the whole machine")
	}
	m.dirty = true
	if _, err := s.Execute(context.Background(), domain.Step{Command: "port access vlan 10"}); err != nil || repo.writes != 1 || m.dirty {
		t.Fatal("dirty state not retried", err)
	}
}

func TestManualCommandsRespectReadBudgets(t *testing.T) {
	for _, kind := range []string{"routes", "users", "vlans"} {
		t.Run(kind, func(t *testing.T) {
			m := &machine{data: Initial(domain.Device{Platform: "comware5"})}
			s := &session{m: m, scope: "system"}
			cmd := ""
			switch kind {
			case "routes":
				for i := range domain.MaxRoutes {
					m.data.State.Routes = append(m.data.State.Routes, domain.Route{Prefix: fmt.Sprintf("10.%d.%d.0/24", i/256, i%256), NextHop: "192.0.2.1"})
				}
				cmd = "ip route-static 198.51.100.0 24 192.0.2.1"
			case "users":
				for i := range domain.MaxSSHUsers {
					m.data.State.SSHUsers = append(m.data.State.SSHUsers, fmt.Sprintf("user%d", i))
				}
				cmd = "local-user extra"
			case "vlans":
				values, _ := comware.ParseVLANs("1 to 4094")
				for i := range 65 {
					name := fmt.Sprintf("GigabitEthernet1/0/%d", i)
					m.data.State.Interfaces[name] = domain.Interface{Name: name, Mode: "trunk", Allowed: values}
				}
				p := m.data.State.Interfaces["GigabitEthernet1/0/0"]
				p.Allowed = []int{1}
				m.data.State.Interfaces[p.Name] = p
				s.scope, s.object = "interface", p.Name
				cmd = "port trunk permit vlan 2 to 4094"
			}
			before := domain.Hash(m.data)
			if _, err := s.Execute(context.Background(), domain.Step{Command: cmd}); err == nil || domain.Hash(m.data) != before {
				t.Fatal("resource budget accepted or mutated", err)
			}
		})
	}
}
