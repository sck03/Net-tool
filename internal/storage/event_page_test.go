package storage

import (
	"networkworkbench/internal/domain"
	"testing"
)

func TestJobEventsUseBoundedSequenceReads(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	j := domain.Job{ID: domain.ID(), DeviceID: domain.ID()}
	for range 151 {
		j.Event("applying", -1, "event", "possible")
	}
	if err = s.Put("job", j.ID, j); err != nil {
		t.Fatal(err)
	}
	for _, after := range []int{0, 50, 100, 150, 151} {
		page, err := s.JobEvents(j.ID, after, 50)
		if err != nil || len(page.Items) != min(50, 151-after) || page.Next != min(after+50, 151) || page.Total != 151 {
			t.Fatalf("bad page at %d: %+v %v", after, page, err)
		}
		for i, event := range page.Items {
			if event.Sequence != after+i+1 {
				t.Fatal("event gap")
			}
		}
	}
	first := domain.Hash([]any{j.ID, 1})[:32]
	if _, err = s.db.Exec("UPDATE records SET body=x'000102' WHERE kind='event' AND id=?", first); err != nil {
		t.Fatal(err)
	}
	if _, err = s.JobEvents(j.ID, 100, 50); err != nil {
		t.Fatalf("later page decoded earlier event: %v", err)
	}
	if _, err = s.JobEvents(j.ID, 0, 50); err == nil {
		t.Fatal("corrupt requested event accepted")
	}
	if _, err = s.JobEvents(j.ID, -1, 50); err == nil {
		t.Fatal("invalid cursor accepted")
	}
}
