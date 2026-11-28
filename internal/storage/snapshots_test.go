package storage

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestArchiveSnapshotRollsBackEveryOwnerOnFailure(t *testing.T) {
	for _, kind := range []string{"source", "device", "job"} {
		t.Run(kind, func(t *testing.T) {
			s, err := New(t.TempDir(), key())
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			d := domain.Device{ID: domain.ID(), Name: "original"}
			if err = s.Put("device", d.ID, d); err != nil {
				t.Fatal(err)
			}
			j := domain.Job{ID: domain.ID(), DeviceID: d.ID, PlanID: domain.ID(), RequestID: domain.ID(), At: domain.Now()}
			if _, err = s.Claim(j); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec("CREATE TRIGGER reject_archive BEFORE INSERT ON records WHEN NEW.kind='" + kind + "' BEGIN SELECT RAISE(ABORT, 'archive failure'); END"); err != nil {
				t.Fatal(err)
			}
			d.Name = "changed"
			snap := domain.Snapshot{ID: domain.ID(), DeviceID: d.ID, Raw: "evidence", Fingerprint: "fingerprint"}
			j.Event("verifying", -1, "observed", "confirmed")
			if err = s.ArchiveSnapshot(snap, d, &j); err == nil {
				t.Fatal("injected failure ignored")
			}
			if len(j.EvidenceSnapshotIDs) != 0 || len(j.Events) != 1 {
				t.Fatalf("caller mutated on rollback: %+v", j)
			}
			if _, err = s.SnapshotView(snap.ID); !errors.Is(err, ErrNotFound) {
				t.Fatalf("orphan snapshot: %v", err)
			}
			if _, err = s.SnapshotSource(snap.ID, "running"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("orphan source: %v", err)
			}
			var stored domain.Device
			if err = s.Get("device", d.ID, &stored); err != nil || stored.Name != "original" {
				t.Fatalf("identity committed separately: %+v %v", stored, err)
			}
			status, err := s.JobStatus(j.ID)
			if err != nil || len(status.EvidenceSnapshotIDs) != 0 || status.EventCount != 0 {
				t.Fatalf("job committed separately: %+v %v", status, err)
			}
		})
	}
}

func TestArchivedEvidenceSurvivesInterruptedJobAndMaintenance(t *testing.T) {
	directory := t.TempDir()
	s, err := New(directory, key())
	if err != nil {
		t.Fatal(err)
	}
	d := domain.Device{ID: domain.ID()}
	j := domain.Job{ID: domain.ID(), DeviceID: d.ID, PlanID: domain.ID(), RequestID: domain.ID(), At: domain.Now()}
	if _, err = s.Claim(j); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		snap := domain.Snapshot{ID: domain.ID(), DeviceID: d.ID, Raw: "evidence"}
		if err = s.ArchiveSnapshot(snap, d, &j); err != nil {
			t.Fatal(err)
		}
	}
	// Restart without any subsequent application checkpoint.
	s.Close()
	s, err = New(directory, key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	status, err := s.JobStatus(j.ID)
	if err != nil || !slices.Equal(status.EvidenceSnapshotIDs, j.EvidenceSnapshotIDs) || status.Status != "recovery_required" {
		t.Fatalf("lost ownership: %+v %v", status, err)
	}
	if _, err = s.db.Exec("UPDATE records SET updated='2000-01-01T00:00:00.000000000Z' WHERE kind='snapshot'"); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteDevice(d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Maintain(context.Background(), nil, nil); err != nil {
		t.Fatal(err)
	}
	for _, id := range j.EvidenceSnapshotIDs {
		text, err := s.SnapshotSource(id, "running")
		if err != nil || text != "evidence" {
			t.Fatalf("evidence pruned: %q %v", text, err)
		}
	}
}

func TestSnapshotViewAndSourceReadOnlyRequestedRecord(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	snap := domain.Snapshot{ID: domain.ID(), DeviceID: domain.ID(), Raw: strings.Repeat("running\n", 8192), Main: domain.ConfigFile{Raw: "saved"}}
	if err = putSnapshotFixture(s, snap); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE records SET body=x'000102' WHERE kind='source' AND id=?", sourceID(snap.ID, "running")); err != nil {
		t.Fatal(err)
	}
	if view, err := s.SnapshotView(snap.ID); err != nil || view.ID != snap.ID {
		t.Fatalf("view loaded unrequested source: %+v %v", view, err)
	}
	if text, err := s.SnapshotSource(snap.ID, "main"); err != nil || text != "saved" {
		t.Fatalf("source loaded other text: %q %v", text, err)
	}
	if _, err = s.SnapshotSource(snap.ID, "running"); err == nil {
		t.Fatal("corrupt source accepted")
	}
	if err = s.DeleteDevice(snap.DeviceID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE records SET updated='2000-01-01T00:00:00.000000000Z' WHERE kind='snapshot'"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Maintain(context.Background(), nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SnapshotSource(snap.ID, "main"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("orphan source retained: %v", err)
	}
}

func TestSnapshotSourcesRestoreTogetherOrRollback(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	snap := domain.Snapshot{ID: domain.ID(), DeviceID: domain.ID(), Raw: "running 中文", StartupRaw: "startup", Main: domain.ConfigFile{Path: "main.cfg", Raw: "main"}, Backup: domain.ConfigFile{Path: "backup.cfg", Raw: "backup"}}
	if err = putSnapshotFixture(s, snap); err != nil {
		t.Fatal(err)
	}
	for _, missing := range []bool{false, true} {
		if missing {
			if _, err = s.db.Exec("DELETE FROM records WHERE kind='source' AND id=?", sourceID(snap.ID, "backup")); err != nil {
				t.Fatal(err)
			}
		}
		archive, err := s.Export("Snapshot sources backup passphrase")
		if err != nil {
			t.Fatal(err)
		}
		restored, err := New(t.TempDir(), key())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { restored.Close() })
		err = restored.Import(archive, "Snapshot sources backup passphrase")
		if missing {
			if err == nil {
				t.Fatal("incomplete source set imported")
			}
			var count int
			if err = restored.db.QueryRow("SELECT count(*) FROM records").Scan(&count); err != nil || count != 0 {
				t.Fatalf("restore partially committed: %d %v", count, err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		var got domain.Snapshot
		if err = restored.loadSnapshotBaseline(snap.ID, &got); err != nil || !reflect.DeepEqual(got, snap) {
			t.Fatalf("snapshot roundtrip: %+v %v", got, err)
		}
	}
}
