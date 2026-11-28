package audit

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func largestAuditFixture() AuditInput {
	var input AuditInput
	for d := 0; d < 16; d++ {
		var config strings.Builder
		for ip := 0; ip < 256; ip++ {
			fmt.Fprintf(&config, "interface LoopBack%d\n ip address 10.%d.%d.1 24\nquit\n", ip, d, ip)
		}
		for pool := 0; pool < 128; pool++ {
			fmt.Fprintf(&config, "dhcp server ip-pool pool%d\n network 172.%d.%d.0 mask 24\nquit\n", pool, 16+d, pool)
		}
		input.Devices = append(input.Devices, AuditDevice{Name: fmt.Sprintf("device-%d", d), Platform: "comware7", Config: config.String()})
	}
	return input
}
func TestAuditCancellationAndMaximumResourceFixture(t *testing.T) {
	input := largestAuditFixture()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReviewConfigs(ctx, input); err != context.Canceled {
		t.Fatalf("ignored cancellation: %v", err)
	}
	r, err := ReviewConfigs(context.Background(), input)
	if err != nil || len(r.Addresses) != 4096 || len(r.Findings) != 1 {
		t.Fatalf("maximum fixture: addresses=%d findings=%d err=%v", len(r.Addresses), len(r.Findings), err)
	}
}
func BenchmarkMaximumAudit(b *testing.B) {
	input := largestAuditFixture()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := ReviewConfigs(context.Background(), input); err != nil {
			b.Fatal(err)
		}
	}
}

func repeatedAddressFixture() AuditInput {
	var input AuditInput
	for device := range 16 {
		var config strings.Builder
		for iface := range 256 {
			fmt.Fprintf(&config, "interface LoopBack%d\n ip address 192.0.2.1 24\nquit\n", iface)
		}
		input.Devices = append(input.Devices, AuditDevice{Name: fmt.Sprintf("device-%d", device), Platform: "comware7", Config: config.String()})
	}
	return input
}
func TestAuditRepeatedAddressRetainsAllDistinctDevicePairs(t *testing.T) {
	r, err := ReviewConfigs(context.Background(), repeatedAddressFixture())
	if err != nil {
		t.Fatal(err)
	}
	duplicates := 0
	for _, f := range r.Findings {
		if f.Code == "duplicate-address" {
			duplicates++
		}
	}
	// 120 pairs between devices and 16 within-device duplicates.
	if duplicates != 136 || len(r.Addresses) != 4096 {
		t.Fatalf("lost findings or inventory: %d %d", duplicates, len(r.Addresses))
	}
}
func BenchmarkAuditRepeatedAddress(b *testing.B) {
	input := repeatedAddressFixture()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ReviewConfigs(context.Background(), input); err != nil {
			b.Fatal(err)
		}
	}
}
func TestAuditOverlappingMasksAreDeduplicatedBeforeFormatting(t *testing.T) {
	input := AuditInput{}
	for device, bits := range []int{16, 24} {
		var config strings.Builder
		for iface := range 256 {
			fmt.Fprintf(&config, "interface LoopBack%d\n ip address 10.0.0.%d %d\nquit\n", iface, iface%254+1, bits)
		}
		input.Devices = append(input.Devices, AuditDevice{Name: fmt.Sprintf("device-%d", device), Platform: "comware7", Config: config.String()})
	}
	r, err := ReviewConfigs(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	overlaps := 0
	for _, f := range r.Findings {
		if f.Code == "overlapping-masks" {
			overlaps++
		}
	}
	if overlaps != 1 {
		t.Fatalf("overlap semantics changed: %d", overlaps)
	}
}
