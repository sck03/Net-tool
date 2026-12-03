package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func auditDHCP(t *testing.T, platform, config string, reserved ...string) AuditReport {
	t.Helper()
	report, err := ReviewConfigs(context.Background(), AuditInput{Devices: []AuditDevice{{Name: "gateway", Platform: platform, Config: config}}, Reserved: reserved})
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestDHCPClassBoundariesAndExclusions(t *testing.T) {
	report := auditDHCP(t, "comware7", `dhcp server ip-pool clients
 network 172.23.0.0 mask 24
 address range 172.23.0.10 172.23.0.99
 class selected range 172.23.0.200 172.23.0.229
 forbidden-ip-range 172.23.0.205 172.23.0.210
 quit
 dhcp server forbidden-ip 172.23.0.229
 `, "172.23.0.9", "172.23.0.10", "172.23.0.99", "172.23.0.100", "172.23.0.200", "172.23.0.205", "172.23.0.210", "172.23.0.228", "172.23.0.229", "172.23.0.230")
	overlaps := 0
	for _, f := range report.Findings {
		if f.Code != "dhcp-static-overlap" {
			continue
		}
		overlaps++
		for _, outside := range []string{"172.23.0.9 ", "172.23.0.100 ", "172.23.0.205 ", "172.23.0.210 ", "172.23.0.229 ", "172.23.0.230 "} {
			if strings.Contains(f.Message, outside) {
				t.Fatal("invented allocation", f)
			}
		}
	}
	if overlaps != 4 || len(report.DHCP) != 4 {
		t.Fatalf("overlaps=%d ranges=%+v", overlaps, report.DHCP)
	}
}

func TestDHCPStaticBindingsAreReportedWithoutClientIdentity(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		binding := "static-bind ip-address 10.73.0.20 mask 255.255.255.0\n static-bind mac-address 0011-2233-4455"
		if platform == "comware7" {
			binding = "static-bind ip-address 10.73.0.20 hardware-address 0011-2233-4455"
		}
		report := auditDHCP(t, platform, "dhcp server ip-pool reserved\n "+binding+"\nquit\ndhcp server ip-pool clients\n network 10.73.0.0 24\nquit", "10.73.0.20")
		raw, _ := json.Marshal(report)
		if strings.Contains(string(raw), "0011-2233-4455") || hasFinding(report, "unparsed-pool") || hasFinding(report, "dhcp-static-overlap") || !hasFinding(report, "reserved-bound") {
			t.Fatalf("%s: %s", platform, raw)
		}
	}
}

func TestDHCPCrossDeviceBindingsWarnWithBothOwners(t *testing.T) {
	input := AuditInput{Devices: []AuditDevice{
		{Name: "router-a", Platform: "comware7", Config: "dhcp server ip-pool reserved-a\n static-bind ip-address 192.0.2.25 hardware-address 0011-2233-4455\n quit"},
		{Name: "router-b", Platform: "comware7", Config: "dhcp server ip-pool reserved-b\n static-bind ip-address 192.0.2.25 hardware-address 0011-2233-4466\n quit"},
	}}
	report, err := ReviewConfigs(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	for _, finding := range report.Findings {
		if finding.Code != "dhcp-binding-cross-device" {
			continue
		}
		for _, text := range []string{"router-a", "router-b", "reserved-a", "reserved-b", "192.0.2.25", "VRF"} {
			if !strings.Contains(finding.Message, text) {
				t.Fatal("missing conflict context", finding)
			}
		}
		if strings.Contains(finding.Message, "0011") || finding.Severity != "warning" {
			t.Fatal("unexpected identity disclosure or severity", finding)
		}
		return
	}
	t.Fatal("cross-device duplicate binding was missed")
}

func TestDHCPInvalidRangesAreNeverExpandedToWholeSubnet(t *testing.T) {
	for _, command := range []string{
		"address range",
		"address range 10.74.0.99 10.74.0.10",
		"address range 10.74.0.10 broken",
		"class special range 10.74.0.200",
		"network 10.74.1.0 mask 24 secondary",
		"forbidden-ip-range bad",
		"address range 10.75.0.10 10.75.0.20",
	} {
		report := auditDHCP(t, "comware7", "dhcp server ip-pool users\n network 10.74.0.0 24\n "+command+"\nquit", "10.74.0.50")
		if hasFinding(report, "dhcp-static-overlap") || (!hasFinding(report, "dhcp-unparsed") && !hasFinding(report, "dhcp-range-outside-network")) {
			t.Fatalf("%s: %+v", command, report)
		}
		if report.DHCP[len(report.DHCP)-1].Kind != "unparsed" {
			t.Fatal("missing incomplete row")
		}
	}
}

func TestDHCPRangeReplacementAndNetworkOnlyFallback(t *testing.T) {
	report := auditDHCP(t, "comware7", `dhcp server ip-pool users
 network 10.76.0.0 24
 class Selected range 10.76.0.100 10.76.0.120
 class selected range 10.76.0.200 10.76.0.220
 quit`, "10.76.0.110", "10.76.0.210")
	if len(report.DHCP) != 1 || report.DHCP[0].Start != "10.76.0.200" {
		t.Fatal(report.DHCP)
	}
	for _, f := range report.Findings {
		if f.Code == "dhcp-static-overlap" && strings.Contains(f.Message, "10.76.0.110") {
			t.Fatal(f)
		}
	}
	report = auditDHCP(t, "comware7", "dhcp server ip-pool users\n network 0.0.0.0 0\nquit", "10.76.0.110")
	if !hasFinding(report, "dhcp-static-overlap") || len(report.DHCP) != 1 || report.DHCP[0].End != "255.255.255.255" {
		t.Fatal(report)
	}
}

func TestDHCPAddressBudgetAppliesWithinSingleLine(t *testing.T) {
	config := "dhcp server ip-pool users\n network 10.77.0.0 24\n forbidden-ip " + strings.Repeat("10.77.0.20 ", 1025)
	_, err := ReviewConfigs(context.Background(), AuditInput{Devices: []AuditDevice{{Name: "one", Platform: "comware7", Config: config}}})
	if err == nil || !strings.Contains(err.Error(), "1024") {
		t.Fatal(err)
	}
}

func BenchmarkDHCPExclusions(b *testing.B) {
	var config strings.Builder
	config.WriteString("dhcp server ip-pool users\n network 10.0.0.0 8\n")
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&config, " forbidden-ip 10.0.%d.%d\n", i/256, i%256)
	}
	input := AuditInput{Devices: []AuditDevice{{Name: "one", Platform: "comware7", Config: config.String()}}}
	for i := 0; i < 256; i++ {
		input.Reserved = append(input.Reserved, fmt.Sprintf("10.1.0.%d", i))
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ReviewConfigs(context.Background(), input); err != nil {
			b.Fatal(err)
		}
	}
}
