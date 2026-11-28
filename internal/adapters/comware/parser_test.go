package comware

import (
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestIdentityDoesNotMatchSimilarModel(t *testing.T) {
	for _, model := range []string{"S5120V2-28P-EI", "S5120-28C-SI", "MSR3610-X1"} {
		id := ParseIdentity("H3C "+model+"\nComware Software, Version 5.20, Release 2220", "Serial: test", "Mode: standalone")
		if id.Model != "" {
			t.Fatal("near model incorrectly matched")
		}
	}
	id := ParseIdentity("H3C S5120-28C-EI\nComware Software, Version 5.20, Release 2220P99", "Serial: test", " 1 Master\n 2 Standby")
	if id.Mode != "irf" || !strings.Contains(id.Software, "2220P99") {
		t.Fatalf("%+v", id)
	}
}
func TestUnknownFieldsRemainAndPreventUnsafeDeletion(t *testing.T) {
	raw := "sysname Test\n#\nvlan 20\n#\ninterface GigabitEthernet1/0/1\n port access vlan 1\n qos apply policy unseen inbound\n#\nacl number 3000\n rule permit ip\n#\nreturn"
	state, err := ParseConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Unknown) != 2 || len(state.Interfaces["GigabitEthernet1/0/1"].Unknown) != 1 {
		t.Fatal("unknown text was lost")
	}
	_, err = Driver{}.Plan(domain.Snapshot{Complete: true, State: state}.View(), domain.Intent{VLANs: []domain.VLANChange{{ID: 20, Delete: true}}})
	if err == nil {
		t.Fatal("unproven dependency ignored")
	}
}
func TestConfigCompletenessAndVLANRanges(t *testing.T) {
	if _, err := ParseConfig("sysname Partial\n#"); err == nil {
		t.Fatal("partial config accepted")
	}
	for _, input := range []string{"0", "4095", "1 to", "10 to 5", "1 bad", "1 to 99999999"} {
		if _, err := ParseVLANs(input); err == nil {
			t.Fatal("invalid VLAN range", input)
		}
	}
	vs, err := ParseVLANs("1 10 to 12 12")
	if err != nil || len(vs) != 4 {
		t.Fatal(vs, err)
	}
}
func TestNoPhysicalCapabilityAutomaticallyCertified(t *testing.T) {
	id := domain.Identity{Vendor: "h3c", Model: "S5120-28C-EI", OS: "comware5", Software: "Comware 5.20 R2220", Serial: "REAL", Mode: "standalone"}
	for _, kind := range []string{"ssh", "serial", "sim"} {
		for _, c := range (Driver{}).Capabilities(id, kind) {
			if c.Enabled && !strings.HasSuffix(string(c.ID), ".read") {
				t.Fatal("real device write unexpectedly enabled")
			}
		}
	}
}
func TestDefaultCheckRejectsAutoconfigAndUnknown(t *testing.T) {
	state, _ := ParseConfig("sysname H3C\n#\nreturn")
	s := domain.Snapshot{Complete: true, State: state, Main: domain.ConfigFile{Status: "absent"}, Backup: domain.ConfigFile{Status: "absent"}}
	if err := (Driver{}).CheckDefault(s); err != nil {
		t.Fatal(err)
	}
	s.State.Unknown = []string{"dhcp client enable"}
	if err := (Driver{}).CheckDefault(s); err == nil {
		t.Fatal("autoconfiguration accepted")
	}
}
