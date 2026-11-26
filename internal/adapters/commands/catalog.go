// Package commands owns reviewed query candidates, independent of UI and transport.
// Availability is OS-family scoped, not a claim of model/firmware certification.
package commands

import "slices"

type Family struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Vendor   string `json:"vendor"`
	ReadOnly bool   `json:"readOnly"`
}

var families = []Family{
	{"comware5", "H3C Comware 5", "h3c", false},
	{"comware7", "H3C Comware 7", "h3c", false},
	{"vrp5", "华为 VRP 5 · 自动化只读试验", "huawei", true},
	{"vrp8", "华为 VRP 8 · 自动化只读试验", "huawei", true},
	{"rgos11", "锐捷 RGOS 11 · 自动化只读试验", "ruijie", true},
	{"rgos12", "锐捷 RGOS 12 · 自动化只读试验", "ruijie", true},
}

func Families() []Family { return slices.Clone(families) }

func Lookup(id string) (Family, bool) {
	for _, f := range families {
		if f.ID == id {
			return f, true
		}
	}
	return Family{}, false
}

// Return a fresh slice so callers cannot modify the terminal allowlist.
// No abbreviations, parameters, pipes, confirmation replies or write commands.
func Queries(id string) []string {
	out := []string{}
	for _, group := range familyQueryGroups[id] {
		out = append(out, queryGroups[group]...)
	}
	return out
}

// Explicit family composition prevents new version branches silently inheriting
// another family's device-specific commands. Groups are data, not CLI fallbacks.
var familyQueryGroups = map[string][]string{
	"comware5": {"display", "h3c", "h3c-counters", "s5120-dhcp"},
	"comware7": {"display", "h3c", "h3c-counters", "msr7"},
	"vrp5":     {"display", "huawei"},
	"vrp8":     {"display", "huawei"},
	"rgos11":   {"show", "rgos11"},
	"rgos12":   {"show", "rgos12"},
}

var queryGroups = map[string][]string{
	"s5120-dhcp": {"display dhcp-snooping trust", "display dhcp-snooping"},
	// S5120-EI R2220 and MSR V7 R0821 Ethernet command references. The common
	// unparameterized forms avoid assuming the same per-interface rate syntax.
	"h3c-counters": {"display counters inbound interface", "display counters outbound interface", "display counters rate inbound interface", "display counters rate outbound interface"},
	"display":      {"display version", "display current-configuration", "display startup", "display interface brief", "display ip interface brief", "display ip routing-table", "display ipv6 routing-table", "display arp", "display mac-address", "display vlan", "display stp brief", "display lldp neighbor brief", "display ospf peer", "display bgp peer", "display acl all", "display logbuffer", "display clock"},
	"h3c":          {"display device manuinfo", "display irf", "display saved-configuration", "display interface", "display ip interface", "display link-aggregation summary", "display link-aggregation verbose", "display ssh server status", "display ssh server session", "display ssh user-information", "display port hybrid", "display port trunk"},
	"msr7":         {"display pppoe-client session summary", "display ospf", "display ospf interface", "display ospf lsdb", "display ospf routing", "display nat all", "display nat outbound", "display nat session", "display nat statistics", "display dhcp server pool", "display dhcp server ip-in-use", "display dhcp server statistics"},
	"huawei":       {"display device", "display esn", "display saved-configuration", "display interface", "display ip interface", "display eth-trunk", "display ssh server status"},
	"show":         {"show version", "show running-config", "show startup-config", "show interfaces", "show ip interface brief", "show ip route", "show ipv6 route", "show arp", "show mac-address-table", "show vlan", "show spanning-tree", "show lldp neighbors", "show ip ospf neighbor", "show ip bgp summary", "show access-lists", "show logging", "show clock"},
	"rgos11":       {"show interfaces description", "show interfaces status", "show interfaces trunk", "show interfaces switchport", "show lacp summary", "show lldp neighbors detail", "show mac-address-table count", "show users"},
	// RGOS 12 remains a candidate; the RGOS 11 manual does not certify it.
	"rgos12": {"show interfaces description", "show interfaces status", "show interfaces trunk", "show users"},
}
