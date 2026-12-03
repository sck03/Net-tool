package storage

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

// Test-only encoder can construct authenticated malformed payloads. Production
// export validates and seals its bounded record stream directly.
func sealBackup(plain []byte, password string) ([]byte, error) {
	header := make([]byte, backupHeaderSize)
	copy(header, backupMagic)
	if _, err := rand.Read(header[backupSaltOffset:]); err != nil {
		return nil, err
	}
	aead := backupCipher(password, header[backupSaltOffset:backupNonceOffset])
	out := bytes.NewBuffer(header)
	var records []json.RawMessage
	if err := json.Unmarshal(plain, &records); err != nil {
		records = []json.RawMessage{plain}
	}
	for i, record := range records {
		if _, err := writeBackupFrame(&recordPacker{}, out, aead, header, uint32(i), record); err != nil {
			return nil, err
		}
	}
	_, err := writeBackupFrame(&recordPacker{}, out, aead, header, uint32(len(records)), nil)
	return out.Bytes(), err
}

func TestBackupInterruptedJobsAndAtomicRejection(t *testing.T) {
	password := "Backup regression passphrase"
	j := domain.Job{ID: domain.ID(), PlanID: domain.ID(), RequestID: domain.ID(), At: domain.Now(), Status: "applying", Applied: "applied", Verified: "passed", Persisted: "saved"}
	body, _ := json.Marshal(j)
	record := backupRecord{Kind: "job", ID: j.ID, Updated: domain.Now(), Body: body}
	conflict := func(samePlan bool) backupRecord {
		other := j
		other.ID = domain.ID()
		if samePlan {
			other.RequestID = domain.ID()
		} else {
			other.PlanID = domain.ID()
		}
		body, _ := json.Marshal(other)
		return backupRecord{Kind: "job", ID: other.ID, Updated: domain.Now(), Body: body}
	}
	for _, tc := range []struct {
		name      string
		records   []backupRecord
		suffix    string
		wantError bool
	}{
		{"interrupted", []backupRecord{record}, "", false},
		{"duplicate record", []backupRecord{record, record}, "", true},
		{"conflicting request", []backupRecord{record, conflict(false)}, "", true},
		{"conflicting plan", []backupRecord{record, conflict(true)}, "", true},
		{"trailing content", []backupRecord{record}, " {}", true},
		{"invalid timestamp", []backupRecord{{Kind: "secret", ID: domain.ID(), Updated: "2026-11-07T00:00:00Z", Body: json.RawMessage(`{}`)}}, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst, err := New(t.TempDir(), key())
			if err != nil {
				t.Fatal(err)
			}
			defer dst.Close()
			plain, _ := json.Marshal(tc.records)
			data, err := sealBackup(append(plain, tc.suffix...), password)
			if err != nil {
				t.Fatal(err)
			}
			err = dst.Import(data, password)
			if tc.wantError {
				if err == nil {
					t.Fatal("invalid restore accepted")
				}
				for _, table := range []string{"records", "claims"} {
					var count int
					if err := dst.db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
						t.Fatalf("restore not atomic: %s %d %v", table, count, err)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := readJobEvents(t, dst, j.ID)
			if got.FinishedAt == "" || got.Status != "recovery_required" || got.Applied != "unknown" || got.Persisted != "unknown" || got.Verified != "not_checked" || len(got.Events) != 1 {
				t.Fatalf("unsafe restored job: %+v", got)
			}
			if id, err := dst.ClaimedJob(j.RequestID); err != nil || id != j.ID {
				t.Fatalf("claim lost: %s %v", id, err)
			}
			j2 := j
			j2.RequestID = domain.ID()
			if _, err := dst.Claim(j2); err == nil {
				t.Fatal("restored plan can execute again")
			}
		})
	}
}

func TestBackupStreamsBeyondFormer64MiBLimit(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// Plaintext plus record envelopes exceeds the former aggregate limit.
	body := json.RawMessage(`"` + strings.Repeat("x", maxRecord-2) + `"`)
	for range 4 {
		if err := s.Put("secret", domain.ID(), body); err != nil {
			t.Fatal(err)
		}
	}
	data, err := s.Export("Backup regression passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > 1<<20 {
		t.Fatalf("record compression missing: %d", len(data))
	}
	dst, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer dst.Close()
	if err := dst.Import(data, "Backup regression passphrase"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := dst.db.QueryRow("SELECT count(*) FROM records").Scan(&count); err != nil || count != 4 {
		t.Fatalf("lost records: %d %v", count, err)
	}

}

func TestBackupPreservesHistoryAndCompletedOutcome(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// IDs intentionally sort opposite to insertion order, as happens with random IDs.
	ids := []string{"ffffffffffffffffffffffffffffffff", "00000000000000000000000000000000"}
	for i, id := range ids {
		if err := putSnapshotFixture(s, domain.Snapshot{ID: id, DeviceID: domain.ID(), At: domain.Now()}); err != nil {
			t.Fatal(err)
		}
		stamp := []string{"2026-11-07T10:00:00.100000000Z", "2026-11-07T10:00:00.110000000Z"}[i]
		if _, err := s.db.Exec("UPDATE records SET updated=? WHERE id=?", stamp, id); err != nil {
			t.Fatal(err)
		}
	}
	j := domain.Job{ID: domain.ID(), PlanID: domain.ID(), DeviceID: domain.ID(), RequestID: domain.ID(), At: domain.Now(), FinishedAt: domain.Now(), Status: "succeeded", Applied: "applied", Verified: "passed", Persisted: "saved"}
	if _, err := s.Claim(j); err != nil {
		t.Fatal(err)
	}
	data, err := s.Export("Backup regression passphrase")
	if err != nil {
		t.Fatal(err)
	}
	dst, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer dst.Close()
	if err := dst.Import(data, "Backup regression passphrase"); err != nil {
		t.Fatal(err)
	}
	var restored domain.Job
	if err := dst.Get("job", j.ID, &restored); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(restored, j) {
		j.Events = []domain.Event{}
		if !reflect.DeepEqual(restored, j) {
			t.Errorf("completed outcome was rewritten: %+v", restored)
		}
	}
	var got []string
	for b, err := range dst.Records("snapshot") {
		if err != nil {
			t.Fatal(err)
		}
		var snap domain.Snapshot
		if err := json.Unmarshal(b, &snap); err != nil {
			t.Fatal(err)
		}
		got = append(got, snap.ID)
	}
	if !slices.Equal(got, []string{ids[1], ids[0]}) {
		t.Errorf("history reordered during restore: %v", got)
	}
	for _, id := range ids {
		var before, after string
		if err := s.db.QueryRow("SELECT updated FROM records WHERE id=?", id).Scan(&before); err != nil {
			t.Fatal(err)
		}
		if err := dst.db.QueryRow("SELECT updated FROM records WHERE id=?", id).Scan(&after); err != nil {
			t.Fatal(err)
		}
		if before != after {
			t.Errorf("timestamp rewritten: %s => %s", before, after)
		}
	}
}

func BenchmarkBackupExport(b *testing.B) {
	s, err := New(b.TempDir(), key())
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	payload := make([]byte, 64<<10)
	for i := range payload {
		payload[i] = 'x'
	}
	for range 100 {
		id := domain.ID()
		if err := putSnapshotFixture(s, domain.Snapshot{ID: id, DeviceID: "benchmark-device", Raw: string(payload)}); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if err := s.ExportTo(context.Background(), io.Discard, "Benchmark backup passphrase"); err != nil {
			b.Fatal(err)
		}
	}
}
