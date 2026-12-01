package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"networkworkbench/internal/adapters/commands"
	"slices"
	"strings"
	"testing"
)

func hasFinding(r AuditReport, code string) bool {
	return slices.ContainsFunc(r.Findings, func(f AuditFinding) bool { return f.Code == code })
}
func TestAuditSharedSubnetAndPoolReservation(t *testing.T) {
	input := AuditInput{Devices: []AuditDevice{
		{Name: "gateway", Platform: "comware7", Config: `interface Route-Aggregation 2
 ip address 10.40.0.1 255.255.254.0
quit
dhcp server ip-pool staff
 network 10.40.0.0 mask 255.255.254.0
 address range 10.40.0.10 10.40.1.200
 class selected range 10.40.1.201 10.40.1.240
 forbidden-ip 10.40.0.50
quit`},
		{Name: "switch", Platform: "comware5", Config: `interface Vlan-interface1
 ip address 10.40.0.2 23
#
ip route-static 10.40.1.0 255.255.255.0 10.40.1.254
interface Bridge-Aggregation1
 dhcp-snooping trust
#`},
	}, Reserved: []string{"10.40.0.50", "10.40.1.220"}}
	r, err := ReviewConfigs(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Addresses) != 2 || r.Addresses[1].Network != "10.40.0.0/23" {
		t.Fatal(r.Addresses)
	}
	if !hasFinding(r, "onlink-specific-route") || !hasFinding(r, "dhcp-static-overlap") || hasFinding(r, "version-syntax") {
		t.Fatal(r.Findings)
	}
	for _, f := range r.Findings {
		if f.Code == "dhcp-static-overlap" && strings.Contains(f.Message, "10.40.0.50") {
			t.Fatal("ignored pool exclusion")
		}
	}
	input.Devices[0].Config += "\ndhcp server forbidden-ip 10.40.1.201 10.40.1.240\n"
	r, err = ReviewConfigs(context.Background(), input)
	if err != nil || hasFinding(r, "dhcp-static-overlap") {
		t.Fatalf("global exclusion: %v %+v", err, r.Findings)
	}
}

func TestAuditVersionAndModelBoundariesAndRedaction(t *testing.T) {
	d := AuditDevice{Name: "device", Platform: "comware5", Model: "S5120-28C-EI", Config: `interface Vlan-interface 1
 ip address 172.20.10.1 24
quit
line vty 0 4
 authorization-attribute user-role network-admin
 password simple DO-NOT-ECHO-9
 ppp chap user PRIVATE-ACCOUNT
quit
link-aggregation global load-sharing mode source-ip source-mac
broadcast-suppression 20
undo info-center enable`}
	r, e := ReviewConfigs(context.Background(), AuditInput{Devices: []AuditDevice{d}})
	if e != nil {
		t.Fatal(e)
	}
	for _, code := range []string{"version-syntax", "lag-hash-combination", "broadcast-percent", "plaintext-secret", "logging-disabled"} {
		if !hasFinding(r, code) {
			t.Fatal("missing", code)
		}
	}
	b, _ := json.Marshal(r)
	if strings.Contains(string(b), "DO-NOT-ECHO") || strings.Contains(string(b), "PRIVATE-ACCOUNT") {
		t.Fatal("raw credential leaked")
	}
	d.Platform = "comware7"
	r, _ = ReviewConfigs(context.Background(), AuditInput{Devices: []AuditDevice{d}})
	if hasFinding(r, "version-syntax") || hasFinding(r, "lag-hash-combination") {
		t.Fatal("V5 rules leaked to V7")
	}
	d.Platform = "comware5"
	d.Model = "other-model"
	r, _ = ReviewConfigs(context.Background(), AuditInput{Devices: []AuditDevice{d}})
	if hasFinding(r, "lag-hash-combination") {
		t.Fatal("S5120 rule applied to unknown hardware")
	}
}

func TestAuditInputLimitsAndMaskChecks(t *testing.T) {
	for _, mask := range []string{"255.0.255.0", "33", "-1", "nonsense"} {
		if _, ok := auditPrefix("10.0.0.1", mask); ok {
			t.Fatal("accepted", mask)
		}
	}
	for _, in := range []AuditInput{
		{}, {Devices: []AuditDevice{{Name: "x", Platform: "vrp8", Config: "text"}}},
		{Devices: []AuditDevice{{Name: "x", Platform: "comware5", Config: strings.Repeat("x", 512*1024+1)}}},
		{Devices: []AuditDevice{{Name: "x", Platform: "comware5", Config: "text"}}, Reserved: []string{"2001:db8::1"}},
		{Devices: []AuditDevice{{Name: "x", Platform: "comware5", Config: "text"}, {Name: "x", Platform: "comware7", Config: "text"}}},
	} {
		if _, err := ReviewConfigs(context.Background(), in); err == nil {
			t.Fatal("accepted invalid input")
		}
	}
}

func TestAuditDHCPAndOverlapAreNotTenantSpecific(t *testing.T) {
	r, e := ReviewConfigs(context.Background(), AuditInput{Devices: []AuditDevice{
		{Name: "a", Platform: "comware7", Config: "interface GigabitEthernet 0/0\n ip address 172.22.0.1 23\nquit\n"},
		{Name: "b", Platform: "comware5", Config: "interface Vlan-interface 4\n ip address 172.22.1.1 24\nquit\n"},
	}, Reserved: []string{"172.22.1.1", "10.0.0.5"}})
	if e != nil || !hasFinding(r, "overlapping-masks") || !hasFinding(r, "reserved-in-use") || !hasFinding(r, "reserved-unmapped") {
		t.Fatalf("%v %+v", e, r)
	}
	if slices.Contains(commands.Queries("comware5"), "display pppoe-client session summary") || !slices.Contains(commands.Queries("comware7"), "display pppoe-client session summary") {
		t.Fatal("PPPoE query branch mismatch")
	}
}

func TestAuditNATPublicationAndReturnPaths(t *testing.T) {
	r, err := ReviewConfigs(context.Background(), AuditInput{Devices: []AuditDevice{
		{Name: "edge-a", Platform: "comware7", Config: `interface Dialer1
 nat server protocol tcp global current-interface 443 inside 10.60.0.20 443
#
interface Dialer2
 nat server protocol tcp global 203.0.113.2 8443 inside 10.60.0.20 443
#`},
		{Name: "edge-b", Platform: "comware7", Config: `interface Dialer3
 nat server protocol tcp global current-interface 443 inside 10.60.0.20 443
#
interface Dialer4
 nat server protocol tcp global current-interface 8443 inside server-group 1
#`},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"nat-interface-address", "nat-dialer-fixed-address", "nat-return-path", "nat-multiple-interfaces", "nat-multiple-devices", "nat-server-unparsed"} {
		if !hasFinding(r, code) {
			t.Fatal("missing", code, r.Findings)
		}
	}
}

func TestAuditSeparateNATTargetsAndUndoDoNotWarnAsShared(t *testing.T) {
	r, err := ReviewConfigs(context.Background(), AuditInput{Devices: []AuditDevice{
		{Name: "one", Platform: "comware7", Config: "interface Dialer1\n nat server protocol tcp global current-interface 443 inside 172.30.0.10 443\nquit\n"},
		{Name: "two", Platform: "comware7", Config: "interface Dialer2\n nat server protocol tcp global current-interface 443 inside 172.30.0.11 443\n undo nat server protocol tcp global current-interface 8443\nquit\n"},
	}})
	if err != nil || hasFinding(r, "nat-multiple-devices") || hasFinding(r, "nat-multiple-interfaces") || hasFinding(r, "nat-server-unparsed") {
		t.Fatalf("%v %+v", err, r.Findings)
	}
}

func TestAuditFindingsAreBounded(t *testing.T) {
	var devices []AuditDevice
	var config strings.Builder
	for i := 1; i <= 128; i++ {
		fmt.Fprintf(&config, "interface LoopBack%d\n ip address 10.0.0.%d 24\nquit\n", i, i)
	}
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		devices = append(devices, AuditDevice{Name: name, Platform: "comware7", Config: config.String()})
	}
	r, err := ReviewConfigs(context.Background(), AuditInput{Devices: devices})
	if err != nil || len(r.Findings) > 514 || !hasFinding(r, "findings-truncated") {
		t.Fatalf("%v: %d", err, len(r.Findings))
	}
}

func TestAuditClassRangeDoesNotInventOrdinaryPool(t *testing.T) {
	r, err := ReviewConfigs(context.Background(), AuditInput{Devices: []AuditDevice{{Name: "router", Platform: "comware7", Config: "dhcp server ip-pool users\n network 10.44.0.0 mask 255.255.255.0\n class special range 10.44.0.200 10.44.0.220\nquit\n"}}, Reserved: []string{"10.44.0.10"}})
	if err != nil || hasFinding(r, "dhcp-static-overlap") || !hasFinding(r, "dhcp-no-public-range") {
		t.Fatalf("%v %+v", err, r.Findings)
	}
}
