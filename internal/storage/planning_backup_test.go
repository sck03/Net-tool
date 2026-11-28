package storage

import (
	"encoding/json"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestSnapshotViewPersistsRunningComparison(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, tc := range []struct {
		status, running, main string
		differs               bool
	}{
		{"complete", "\n same \n", "same", false},
		{"complete", "changed", "saved", true},
		{"absent", "changed", "", false},
		{"unreadable", "changed", "partial", false},
	} {
		snap := domain.Snapshot{ID: domain.ID(), DeviceID: domain.ID(), Raw: tc.running, Main: domain.ConfigFile{Status: tc.status, Raw: tc.main}}
		if err := putSnapshotFixture(s, snap); err != nil {
			t.Fatal(err)
		}
		view, err := s.SnapshotView(snap.ID)
		if err != nil || view.RunningDiffersFromMain != tc.differs {
			t.Fatalf("comparison: %+v %v", view, err)
		}
		var full domain.Snapshot
		if err := s.loadSnapshotBaseline(snap.ID, &full); err != nil || full.View().RunningDiffersFromMain != tc.differs {
			t.Fatal("full/view comparison diverged", err)
		}
	}
}

func TestBackupEventContinuityAcrossInterleavedJobs(t *testing.T) {
	stamp := domain.Now()
	jobs := []domain.Job{
		{ID: domain.ID(), PlanID: domain.ID(), RequestID: domain.ID(), At: stamp, FinishedAt: stamp, EventCount: 2},
		{ID: domain.ID(), PlanID: domain.ID(), RequestID: domain.ID(), At: stamp, FinishedAt: stamp, EventCount: 2},
	}
	record := func(kind, id string, value any) backupRecord {
		body, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return backupRecord{Kind: kind, ID: id, Updated: stamp, Body: body}
	}
	event := func(job, sequence int) backupRecord {
		return record("event", domain.Hash([]any{jobs[job].ID, sequence})[:32], jobEvent{JobID: jobs[job].ID, Event: domain.Event{Sequence: sequence, At: stamp}})
	}
	events := []backupRecord{event(0, 1), event(1, 1), event(0, 2), event(1, 2)}
	for _, tc := range []struct {
		name   string
		events []backupRecord
		valid  bool
	}{
		{"interleaved", events, true},
		{"gap", events[1:], false},
		{"out of order", []backupRecord{events[2], events[0], events[1], events[3]}, false},
		{"duplicate", append(append([]backupRecord{}, events...), events[0]), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := New(t.TempDir(), key())
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			records := append([]backupRecord{record("job", jobs[0].ID, jobs[0]), record("job", jobs[1].ID, jobs[1])}, tc.events...)
			plain, _ := json.Marshal(records)
			archive, err := sealBackup(plain, "interleaved backup password")
			if err != nil {
				t.Fatal(err)
			}
			err = s.Import(archive, "interleaved backup password")
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v error=%v", tc.valid, err)
			}
			if !tc.valid {
				var count int
				if err := s.db.QueryRow("SELECT (SELECT count(*) FROM records)+(SELECT count(*) FROM claims)").Scan(&count); err != nil || count != 0 {
					t.Fatal("failed import was not atomic", err)
				}
			}
		})
	}
}

func TestRecoveryBatchesAllPendingJobs(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for range 130 {
		job := domain.Job{ID: domain.ID(), PlanID: domain.ID(), RequestID: domain.ID(), At: domain.Now(), Status: domain.JobStatusApplying}
		if err := s.SaveJob(job); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.recoverJobs(); err != nil {
		t.Fatal(err)
	}
	count := 0
	for body, err := range s.Records("job") {
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), `"status":"recovery_required"`) {
			t.Fatal("pending job missed")
		}
		count++
	}
	if count != 130 {
		t.Fatalf("recovered %d jobs", count)
	}
}
