package audit

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// An exhaustive pairwise oracle verifies the indexed algorithm on mixed masks,
// repeated addresses and devices. Normalize ordering, not conflict identity.
func TestIndexedConflictsMatchPairwiseOracle(t *testing.T) {
	random := rand.New(rand.NewPCG(37, 1))
	for trial := 0; trial < 200; trial++ {
		all := []auditIP{}
		for i := 0; i < 30; i++ {
			a := netip.AddrFrom4([4]byte{10, 0, byte(random.IntN(2)), byte(random.IntN(8) + 1)})
			all = append(all, auditIP{device: fmt.Sprintf("device-%d", random.IntN(4)), prefix: netip.PrefixFrom(a, 16+random.IntN(13))})
		}
		expected, actual := map[string]bool{}, map[string]bool{}
		key := func(code, a, b string, values ...string) string {
			devices := []string{a, b}
			slices.Sort(devices)
			slices.Sort(values)
			return code + "|" + strings.Join(devices, "/") + "|" + strings.Join(values, "/")
		}
		for i, a := range all {
			for _, b := range all[i+1:] {
				if a.prefix.Addr() == b.prefix.Addr() {
					expected[key("duplicate-address", a.device, b.device, a.prefix.Addr().String())] = true
				} else if a.prefix.Bits() != b.prefix.Bits() && a.prefix.Overlaps(b.prefix) {
					expected[key("overlapping-masks", a.device, b.device, a.prefix.Masked().String(), b.prefix.Masked().String())] = true
				}
			}
		}
		err := addressConflictRules(context.Background(), all, func(code, _, devices, message string) {
			names := strings.Split(devices, " / ")
			words := strings.Fields(message)
			if code == "duplicate-address" {
				actual[key(code, names[0], names[1], words[1])] = true
			} else {
				actual[key(code, names[0], names[1], words[1], words[3])] = true
			}
		}, func() bool { return false })
		if err != nil || !reflect.DeepEqual(expected, actual) {
			t.Fatalf("trial %d: err=%v expected=%v actual=%v", trial, err, expected, actual)
		}
	}
}
