package storage

import (
	"strings"
	"testing"
)

// Compare eight large records per operation, as in a multi-record archive or
// import. This measures compression allocation, not resident application memory.
func BenchmarkTransactionCompression(b *testing.B) {
	plain := []byte(strings.Repeat("interface GigabitEthernet1/0/1\n description fixture\n", 1280))
	for _, reuse := range []bool{false, true} {
		name := "per-record"
		if reuse {
			name = "per-transaction"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var packer recordPacker
				for range 8 {
					if !reuse {
						packer = recordPacker{}
					}
					if _, err := packer.pack(plain); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
