package commands

import (
	"slices"
	"strings"
	"testing"
)

func TestQueriesAreIsolatedAndReadOnly(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range Families() {
		if seen[f.ID] {
			t.Fatal("duplicate family")
		}
		seen[f.ID] = true
		queries := Queries(f.ID)
		local := map[string]bool{}
		for _, q := range queries {
			if local[q] || strings.ContainsAny(q, "\r\n;|?\\") || !(strings.HasPrefix(q, "display ") || strings.HasPrefix(q, "show ")) {
				t.Fatal("invalid query", q)
			}
			local[q] = true
		}
		queries[0] = "reboot"
		if Queries(f.ID)[0] == "reboot" {
			t.Fatal("shared allowlist mutated")
		}
	}
	if len(Queries("unknown")) != 0 {
		t.Fatal("unknown family inherited commands")
	}
}

func TestDHCPAndBorrowedAddressesStayVersionScoped(t *testing.T) {
	for _, family := range Families() {
		client, undo := "ip address dhcp-alloc", "undo ip address dhcp-alloc"
		if family.Vendor == "ruijie" {
			client, undo = "ip address dhcp", "no ip address dhcp"
		}
		for _, command := range []string{client, undo} {
			if !slices.ContainsFunc(Reference(family.ID), func(entry Entry) bool {
				return entry.Command == command && entry.Effect == "write" && entry.Category == "DHCP"
			}) {
				t.Fatal("missing vendor DHCP client recipe", family.ID, command)
			}
		}
		for _, entry := range Reference(family.ID) {
			if strings.Contains(entry.Command, "unnumbered") && family.ID != "comware7" {
				t.Fatal("MSR address borrowing leaked to another product", family.ID, entry)
			}
			if entry.Category == "DHCP" && (family.Vendor == "huawei" || family.ID == "rgos12") && !strings.Contains(entry.Evidence, "待核对") {
				t.Fatal("candidate promoted without release evidence", entry)
			}
		}
	}
}

func TestManualReferencesHaveBoundariesAndDoNotAuthorizeAutomation(t *testing.T) {
	for _, f := range Families() {
		seen := map[string]bool{}
		for _, entry := range Reference(f.ID) {
			if seen[entry.ID] || entry.Command == "" || entry.View == "" || entry.Scope == "" || entry.Source == "" || entry.Evidence == "" || entry.Category == "" {
				t.Fatalf("incomplete reference: %+v", entry)
			}
			seen[entry.ID] = true
			if entry.Effect != "read" && slices.Contains(Queries(f.ID), entry.Command) {
				t.Fatalf("interactive/write command entered query allowlist: %s", entry.Command)
			}
			if strings.ContainsAny(entry.Command, "\x00\x1b\r") {
				t.Fatal("hidden control in reference", entry.ID)
			}
			if f.ID == "comware5" && (strings.Contains(entry.Command, "class manage") || strings.HasPrefix(entry.Command, "nat outbound") || strings.HasPrefix(entry.Command, "ospf ")) {
				t.Fatal("MSR-specific example leaked into S5120 reference", entry.ID)
			}
		}
	}
	if len(Reference("unknown")) != 0 {
		t.Fatal("unknown platform inherited command recipes")
	}
}

func TestVersionSpecificRecipesAndQueryGroups(t *testing.T) {
	for _, family := range Families() {
		if len(familyQueryGroups[family.ID]) == 0 {
			t.Fatal("missing query composition", family.ID)
		}
		for _, group := range familyQueryGroups[family.ID] {
			if len(queryGroups[group]) == 0 {
				t.Fatal("unknown query group", group)
			}
		}
		entries := Reference(family.ID)
		for _, entry := range entries {
			if entry.Effect == "write" && entry.Notes == "" {
				t.Fatal("write recipe needs operation boundary", entry.ID)
			}
			if family.ID == "rgos12" && entry.Effect != "read" && !strings.Contains(entry.Evidence, "待核对") {
				t.Fatal("RGOS 12 inherited official RGOS 11 evidence", entry)
			}
			if family.ID == "vrp5" && entry.Command == "commit" {
				t.Fatal("candidate commit leaked to VRP 5")
			}
		}
	}
	for _, tc := range []struct{ platform, command string }{
		{"comware5", "undo shutdown"}, {"comware7", "local-user <用户名> class manage"},
		{"vrp5", "port link-type access\nport default vlan <VLAN_ID>"},
		{"vrp8", "commit"}, {"rgos11", "write memory"}, {"rgos12", "no shutdown"},
	} {
		if !slices.ContainsFunc(Reference(tc.platform), func(entry Entry) bool { return entry.Command == tc.command }) {
			t.Fatal("missing version recipe", tc)
		}
	}
	if slices.Contains(Queries("rgos12"), "show lacp summary") {
		t.Fatal("RGOS 11 extension implicitly enabled for RGOS 12")
	}
}

func TestReferenceIdentityAndIsolation(t *testing.T) {
	for _, family := range Families() {
		entries := Reference(family.ID)
		for _, entry := range entries {
			if entry.ID != referenceID(family.ID, entry.Category, entry.Command, entry.View) {
				t.Fatal("unstable command identity", entry.ID)
			}
		}
		entries[0].Command = "reboot"
		if Reference(family.ID)[0].Command == "reboot" {
			t.Fatal("shared reference mutated")
		}
	}
	if referenceID("vrp5", "VLAN", "vlan 10", "system") == referenceID("vrp8", "VLAN", "vlan 10", "system") {
		t.Fatal("identity must include version")
	}
}

func TestDiagnosticAndAuthenticationRecipesStayVersionScoped(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		if !slices.Contains(Queries(platform), "display counters rate inbound interface") {
			t.Fatal("missing reviewed counter query", platform)
		}
	}
	for _, entry := range Reference("comware5") {
		if strings.HasPrefix(entry.Command, "display counters rate ") && strings.Contains(entry.Command, "<接口编号>") {
			t.Fatal("Comware 7 rate syntax leaked into Comware 5", entry)
		}
	}
	for _, platform := range []string{"vrp5", "vrp8", "rgos11", "rgos12"} {
		if slices.Contains(Queries(platform), "display counters rate inbound interface") {
			t.Fatal("H3C command leaked into another vendor", platform)
		}
	}
	for _, platform := range []string{"rgos11", "rgos12"} {
		if !slices.ContainsFunc(Reference(platform), func(entry Entry) bool {
			return entry.Command == "login local" && strings.Contains(entry.Notes, "AAA 未开启")
		}) {
			t.Fatal("local authentication lost its AAA precondition", platform)
		}
	}
}

func TestSessionReferencesKeepVendorAndVersionBoundaries(t *testing.T) {
	for _, family := range Families() {
		readCommands := map[string]bool{}
		for _, entry := range Reference(family.ID) {
			if entry.Effect == "read" {
				if readCommands[entry.Command] {
					t.Fatal("duplicate query reference", family.ID, entry.Command)
				}
				readCommands[entry.Command] = true
			}
			if entry.Command == "display history-command all" && family.ID != "comware7" {
				t.Fatal("shared Comware 7 history leaked into another branch", family.ID)
			}
			if strings.Contains(entry.Command, "terminal no width") && family.Vendor != "ruijie" {
				t.Fatal("RGOS terminal syntax leaked into another vendor", family.ID)
			}
			if family.Vendor == "huawei" && entry.Command == "display users" && !strings.Contains(entry.Evidence, "待核对") {
				t.Fatal("candidate promoted without exact product/release evidence")
			}
		}
		for _, query := range Queries(family.ID) {
			if !readCommands[query] {
				t.Fatal("query disappeared from reference", family.ID, query)
			}
		}
	}
}

func TestVLANReferencesKeepReplacementAndRangeSemantics(t *testing.T) {
	for _, f := range Families() {
		for _, e := range Reference(f.ID) {
			if e.Command == "no switchport trunk allowed vlan" && (f.Vendor != "ruijie" || !strings.Contains(e.Notes, "允许所有 VLAN")) {
				t.Fatal("lost RGOS default boundary", e)
			}
			if strings.Contains(e.Command, "allowed vlan only") && (f.Vendor != "ruijie" || e.Effect != "write") {
				t.Fatal("replacement must stay RGOS write", e)
			}
			if strings.HasPrefix(e.Command, "undo port trunk permit vlan") && !strings.Contains(e.Notes, "10") {
				t.Fatal("lost reviewed range limit", e)
			}
			if (f.Vendor == "huawei" || f.ID == "rgos12") && e.Category == "VLAN 与交换" && !strings.Contains(e.Evidence, "待核对") {
				t.Fatal("candidate promoted without evidence", e)
			}
		}
	}
}

func TestAggregationReferencesDoNotMixModeSemantics(t *testing.T) {
	for _, f := range Families() {
		for _, e := range Reference(f.ID) {
			if e.Category != "链路聚合" {
				continue
			}
			if strings.Contains(e.Command, "route-aggregation") && f.ID != "comware7" {
				t.Fatal("MSR layer-3 query leaked", e)
			}
			if e.Command == "undo link-aggregation mode" {
				if f.Vendor != "h3c" || !strings.Contains(e.Notes, "静态聚合") {
					t.Fatal("lost static default", e)
				}
				if f.ID == "comware5" && !strings.Contains(e.Notes, "先移除全部成员") {
					t.Fatal("lost S5120 precondition", e)
				}
				if f.ID == "comware7" && !strings.Contains(e.Notes, "选中端口可能变为非选中") {
					t.Fatal("lost MSR mode transition boundary", e)
				}
			}
			if e.Command == "mode lacp-static" && (f.Vendor != "huawei" || !strings.Contains(e.Evidence, "待核对") || !strings.Contains(e.Notes, "仍运行 LACP")) {
				t.Fatal("Huawei mode mislabeled", e)
			}
			if e.Command == "port-group <聚合编号>" && (f.Vendor != "ruijie" || !strings.Contains(e.Notes, "静态 AP")) {
				t.Fatal("RGOS static member mislabeled", e)
			}
			if f.ID == "rgos12" && !strings.Contains(e.Evidence, "待核对") {
				t.Fatal("RGOS 11 evidence promoted to 12", e)
			}
		}
	}
}

func TestVLANDeletionAndNameResetStayVendorScoped(t *testing.T) {
	for _, family := range Families() {
		deletion, reset := "undo vlan <VLAN_ID>", "undo name"
		if family.Vendor == "ruijie" {
			deletion, reset = "no vlan <VLAN_ID>", "no name"
		}
		for _, command := range []string{deletion, reset} {
			entry := slices.IndexFunc(Reference(family.ID), func(e Entry) bool { return e.Command == command && e.Category == "VLAN 与交换" })
			if entry < 0 {
				t.Fatalf("missing VLAN recipe for %s: %s", family.ID, command)
			}
			if slices.Contains(Queries(family.ID), command) {
				t.Fatal("destructive reference entered query allowlist")
			}
		}
	}
}

func TestSecondaryAddressReferencesKeepVendorSemantics(t *testing.T) {
	for _, f := range Families() {
		suffix, undo := " sub", "undo "
		if f.Vendor == "ruijie" {
			suffix, undo = " secondary", "no "
		}
		command := "ip address <IPv4地址> <子网掩码>" + suffix
		for _, expected := range []string{command, undo + command} {
			i := slices.IndexFunc(Reference(f.ID), func(e Entry) bool { return e.Command == expected })
			if i < 0 || slices.Contains(Queries(f.ID), expected) {
				t.Fatalf("missing or automated secondary recipe %s %s", f.ID, expected)
			}
			entry := Reference(f.ID)[i]
			if (f.Vendor == "huawei" || f.ID == "rgos12") && !strings.Contains(entry.Evidence, "待核对") {
				t.Fatal("candidate promoted without version evidence", entry)
			}
		}
	}
}
