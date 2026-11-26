package storage

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestHistoryPaginationIsolationAndProjection(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var ids []string
	for i := range 65 {
		id := fmt.Sprintf("%032d", i)
		ids = append(ids, id)
		if err := s.Put("snapshot", id, domain.Snapshot{ID: id, DeviceID: "target", Raw: strings.Repeat("sensitive", 8192), Complete: true}); err != nil {
			t.Fatal(err)
		}
	}
	other := domain.ID()
	if err := s.Put("snapshot", other, domain.Snapshot{ID: other, DeviceID: "other"}); err != nil {
		t.Fatal(err)
	}
	// Neither an unrelated corrupt summary nor large raw configuration is read.
	if _, err := s.db.Exec("UPDATE records SET summary=x'00' WHERE device='other'"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE records SET body=x'00' WHERE device='target'"); err != nil {
		t.Fatal(err)
	}
	var got []string
	cursor := ""
	for _, want := range []int{30, 30, 5} {
		page, err := s.History("snapshot", "target", cursor, 30)
		if err != nil || len(page.Items) != want {
			t.Fatalf("page: %+v %v", page, err)
		}
		for _, body := range page.Items {
			var summary domain.SnapshotSummary
			if err := json.Unmarshal(body, &summary); err != nil {
				t.Fatal(err)
			}
			if len(body) > 256 || !summary.Complete || summary.DeviceID != "target" {
				t.Fatalf("bad projection: %s", body)
			}
			got = append(got, summary.ID)
		}
		if want == 30 && page.Next == "" {
			t.Fatal("missing cursor")
		}
		cursor = page.Next
	}
	slices.Reverse(ids)
	if cursor != "" || !slices.Equal(got, ids) {
		t.Fatalf("lost or duplicated history: %v %s", got, cursor)
	}
	first, err := s.History("snapshot", "target", "", 30)
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range [][3]string{{"job", "target", first.Next}, {"snapshot", "other", first.Next}, {"snapshot", "target", "invalid"}, {"snapshot", "", ""}} {
		if _, err := s.History(query[0], query[1], query[2], 30); err == nil {
			t.Fatalf("invalid scope accepted: %v", query)
		}
	}
	if _, err := s.History("snapshot", "other", "", 30); err == nil {
		t.Fatal("current device corruption hidden")
	}
}

func TestHistoryMetadataUpdatesAndRestore(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := domain.ID()
	snap := domain.Snapshot{ID: id, DeviceID: "old", Raw: "original"}
	if err := s.Put("snapshot", id, snap); err != nil {
		t.Fatal(err)
	}
	snap.DeviceID = "new"
	snap.Complete = true
	if err := s.Put("snapshot", id, snap); err != nil {
		t.Fatal(err)
	}
	old, err := s.History("snapshot", "old", "", 30)
	if err != nil || len(old.Items) != 0 {
		t.Fatalf("stale scope: %+v %v", old, err)
	}
	job := domain.Job{ID: domain.ID(), DeviceID: "new", PlanID: domain.ID(), RequestID: domain.ID(), At: domain.Now()}
	if _, err := s.Claim(job); err != nil {
		t.Fatal(err)
	}
	job.FinishedAt = domain.Now()
	job.Status = "persisted"
	if err := s.Put("job", job.ID, job); err != nil {
		t.Fatal(err)
	}
	backup, err := s.Export("long-enough-password")
	if err != nil {
		t.Fatal(err)
	}
	restored, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err := restored.Import(backup, "long-enough-password"); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"snapshot", "job"} {
		before, err := s.History(kind, "new", "", 30)
		if err != nil {
			t.Fatal(err)
		}
		after, err := restored.History(kind, "new", "", 30)
		if err != nil || len(after.Items) != 1 || string(after.Items[0]) != string(before.Items[0]) {
			t.Fatalf("restore lost index/projection: %s %+v %v", kind, after, err)
		}
	}
}
