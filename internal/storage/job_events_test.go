package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"networkworkbench/internal/domain"
	"testing"
	"time"
)

func TestCheckpointsAppendEventsAndRecoverOnlyPending(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir, key())
	if err != nil {
		t.Fatal(err)
	}
	j := domain.Job{ID: domain.ID(), PlanID: domain.ID(), DeviceID: domain.ID(), RequestID: domain.ID(), At: domain.Now()}
	if _, err = s.Claim(j); err != nil {
		t.Fatal(err)
	}
	var original []byte
	for i := 0; i < 80; i++ {
		j.Event("applying", i, "checkpoint", "possible")
		if err = s.Put("job", j.ID, j); err != nil {
			t.Fatal(err)
		}
		j.Events = nil
		if i == 0 {
			s.db.QueryRow("SELECT body FROM records WHERE kind='event' ORDER BY revision LIMIT 1").Scan(&original)
		}
	}
	var last []byte
	s.db.QueryRow("SELECT body FROM records WHERE kind='event' ORDER BY revision LIMIT 1").Scan(&last)
	if !bytes.Equal(original, last) {
		t.Fatal("old event was rewritten")
	}
	page, err := s.History("job", j.DeviceID, "", 30)
	if err != nil {
		t.Fatal(err)
	}
	var summary domain.Job
	json.Unmarshal(page.Items[0], &summary)
	if summary.EventCount != 80 || len(summary.Events) != 0 || len(page.Items[0]) > 2048 {
		t.Fatal("history loaded full events")
	}
	s.Close()
	s, err = New(dir, key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	recovered := readJobEvents(t, s, j.ID)
	if recovered.Status != "recovery_required" || len(recovered.Events) != 81 {
		t.Fatalf("recovery lost events: %+v", recovered)
	}
	archive, err := s.Export("Event stream backup passphrase")
	if err != nil {
		t.Fatal(err)
	}
	restored, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err = restored.Import(archive, "Event stream backup passphrase"); err != nil {
		t.Fatal(err)
	}
	copy := readJobEvents(t, restored, j.ID)
	if copy.EventCount != 81 || len(copy.Events) != 81 || copy.Status != recovered.Status {
		t.Fatal("archive lost job events or rewrote a finished result")
	}
}

func readJobEvents(t *testing.T, s *Store, id string) domain.Job {
	t.Helper()
	j, err := s.JobStatus(id)
	if err != nil {
		t.Fatal(err)
	}
	for len(j.Events) < j.EventCount {
		page, err := s.JobEvents(id, len(j.Events), 50)
		if err != nil || len(page.Items) == 0 {
			t.Fatalf("incomplete events: %+v %v", page, err)
		}
		j.Events = append(j.Events, page.Items...)
	}
	return j
}

type pausedBackup struct {
	ready  chan struct{}
	resume chan struct{}
	calls  int
}

func (w *pausedBackup) Write(b []byte) (int, error) {
	w.calls++
	if w.calls == 2 {
		close(w.ready)
		<-w.resume
	}
	return len(b), nil
}
func TestSlowBackupDoesNotBlockCheckpoint(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	j := domain.Job{ID: domain.ID(), PlanID: domain.ID(), RequestID: domain.ID(), At: domain.Now()}
	if _, err = s.Claim(j); err != nil {
		t.Fatal(err)
	}
	writer := &pausedBackup{ready: make(chan struct{}), resume: make(chan struct{})}
	done := make(chan error, 1)
	go func() { done <- s.ExportTo(context.Background(), writer, "Slow backup regression passphrase") }()
	select {
	case <-writer.ready:
	case <-time.After(5 * time.Second):
		t.Fatal("backup never started")
	}
	write := make(chan error, 1)
	go func() { j.Event("applying", 0, "before command", "possible"); write <- s.Put("job", j.ID, j) }()
	select {
	case err := <-write:
		close(writer.resume)
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		close(writer.resume)
		t.Fatal("backup blocked writer")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err = s.ExportTo(context.Background(), io.Discard, "Current backup regression passphrase"); err != nil {
		t.Fatal(err)
	}
}
