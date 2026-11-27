package application_test

import (
	"fmt"
	"strings"
	"testing"

	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/storage"
)

// Include encrypted SQLite reads and JSON projection; exclude fixture creation.
func BenchmarkSnapshotHistory(b *testing.B) {
	db, err := storage.New(b.TempDir(), []byte(strings.Repeat("k", 32)))
	if err != nil {
		b.Fatal(err)
	}
	s := application.New(db, nil, nil, nil)
	b.Cleanup(func() { s.Close(); db.Close() })
	for i := range 120 {
		snap := domain.Snapshot{ID: fmt.Sprintf("%032d", i), DeviceID: "device", At: domain.Now(), Raw: strings.Repeat("x", 128<<10), Complete: true}
		if err := db.ArchiveSnapshot(snap, domain.Device{ID: snap.DeviceID}, nil); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := s.Snapshots("device", ""); err != nil {
			b.Fatal(err)
		}
	}
}
