package domain

import (
	"fmt"
	"testing"
)

func TestIPv4IntentSemantics(t *testing.T) {
	for _, host := range []string{"0.1.2.3", "127.0.0.1", "224.0.0.1", "240.0.0.1", "255.255.255.255", "::ffff:192.0.2.1"} {
		intent := Intent{Routes: []RouteChange{{Route: Route{Prefix: "0.0.0.0/0", NextHop: host}}}}
		if err := ValidateIntent(intent); err == nil {
			t.Fatalf("unusable next hop accepted: %s", host)
		}
		if err := ValidateIntent(Intent{SSH: &SSHIntent{Username: "admin", SecretRef: "secret", Verification: SSHVerification{Host: host, Port: 22, Fingerprint: "verified"}}}); err == nil {
			t.Fatalf("unusable management host accepted: %s", host)
		}
	}
	for _, address := range []string{"192.0.2.0/24", "192.0.2.255/24", "127.0.0.1/32", "255.255.255.255/32", "192.0.2.1/0"} {
		if err := ValidateIntent(Intent{Interfaces: []InterfaceChange{{Name: "LoopBack0", IPv4: &address}}}); err == nil {
			t.Fatalf("invalid host assignment accepted: %s", address)
		}
	}
	for _, address := range []string{"192.0.2.0/31", "192.0.2.1/31", "192.0.2.0/32", "10.0.0.1/24", "169.254.1.1/16"} {
		if err := ValidateIntent(Intent{Interfaces: []InterfaceChange{{Name: "LoopBack0", IPv4: &address}}}); err != nil {
			t.Fatalf("valid host assignment rejected: %s: %v", address, err)
		}
	}
	if err := ValidateIntent(Intent{Routes: []RouteChange{{Route: Route{Prefix: "192.0.2.0/24", NextHop: "255.255.255.255"}, Delete: true}}}); err != nil {
		t.Fatalf("cannot remove a pre-existing invalid route: %v", err)
	}
}

func TestIntentBoundsAggregateVLANWork(t *testing.T) {
	vlans := make([]int, MaxVLANID)
	for i := range vlans {
		vlans[i] = i + 1
	}
	intent := Intent{}
	for i := range 65 {
		intent.Interfaces = append(intent.Interfaces, InterfaceChange{Name: fmt.Sprintf("GigabitEthernet1/0/%d", i+1), AddVLANs: vlans})
	}
	if err := ValidateIntent(intent); err == nil {
		t.Fatal("aggregate VLAN work was not bounded")
	}
}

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

func TestSSHVerificationRejectsInvalidPorts(t *testing.T) {
	for _, port := range []int{0, -1, 65536} {
		intent := Intent{SSH: &SSHIntent{Username: "operator", SecretRef: "secret", Verification: SSHVerification{Host: "192.0.2.10", Port: port, Fingerprint: "verified"}}}
		if err := ValidateIntent(intent); err == nil {
			t.Fatalf("accepted port %d", port)
		}
	}
}
