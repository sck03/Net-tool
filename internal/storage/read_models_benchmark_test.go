package storage

import (
	"encoding/json"
	"networkworkbench/internal/domain"
	"strings"
	"testing"
)

func BenchmarkReadModels(b *testing.B) {
	s, err := New(b.TempDir(), key())
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	j := domain.Job{ID: domain.ID(), DeviceID: domain.ID()}
	for range 10000 {
		j.Event("applying", 1, "observed command", "confirmed")
	}
	if err = s.Put("job", j.ID, j); err != nil {
		b.Fatal(err)
	}
	raw := strings.Repeat("interface GigabitEthernet1/0/1\n description Office East\n#\n", 20000)
	snap := domain.Snapshot{ID: domain.ID(), DeviceID: j.DeviceID, Raw: raw, Main: domain.ConfigFile{Raw: raw}, Backup: domain.ConfigFile{Raw: raw}}
	if err = s.Put("snapshot", snap.ID, snap); err != nil {
		b.Fatal(err)
	}
	for name, run := range map[string]func() error{
		"FullJob10000":   func() error { return fullEventsBaseline(s, j.ID) },
		"EventPage50":    func() error { _, err := s.JobEvents(j.ID, 9950, 50); return err },
		"FullSnapshot":   func() error { var value domain.Snapshot; return s.Get("snapshot", snap.ID, &value) },
		"SnapshotView":   func() error { _, err := s.SnapshotView(snap.ID); return err },
		"SnapshotSource": func() error { _, err := s.SnapshotSource(snap.ID, "running"); return err },
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := run(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// Retain the former full-stream algorithm only as a performance comparison.
func fullEventsBaseline(s *Store, id string) error {
	if _, err := s.JobStatus(id); err != nil {
		return err
	}
	rows, err := s.readDB.Query("SELECT id,body FROM records WHERE kind='event' AND device=? ORDER BY revision", id)
	if err != nil {
		return err
	}
	defer rows.Close()
	events := []domain.Event{}
	for rows.Next() {
		var key string
		var body []byte
		if err = rows.Scan(&key, &body); err != nil {
			return err
		}
		plain, err := s.decrypt("event", key, body)
		if err != nil {
			return err
		}
		var record jobEvent
		if err = json.Unmarshal(plain, &record); err != nil {
			return err
		}
		events = append(events, record.Event)
	}
	return rows.Err()
}
