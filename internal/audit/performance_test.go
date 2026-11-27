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
