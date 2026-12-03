package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"networkworkbench/internal/domain"
)

func TestInventoryUsesWriteOrderAcrossClockTiesAndReopen(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir, key())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"z", "a", "m"} {
		if err := s.Put("device", id, domain.Device{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	// Wall time can tie or go backwards; updating an existing record is latest.
	if _, err := s.db.Exec("UPDATE records SET updated='2099-01-01T00:00:00.000000000Z'"); err != nil {
		t.Fatal(err)
	}
	if err := s.Put("device", "z", domain.Device{ID: "z"}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = New(dir, key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var got []string
	cursor := ""
	for {
		page, err := s.Devices(cursor, 2)
		if err != nil {
			t.Fatal(err)
		}
		for _, device := range page.Items {
			got = append(got, device.ID)
		}
		if page.Next == "" {
			break
		}
		if cursor == page.Next || len(got) > 3 {
			t.Fatal("inventory cursor did not advance")
		}
		if _, err := s.History("snapshot", "", page.Next, 2); err == nil {
			t.Fatal("inventory cursor accepted for snapshot history")
		}
		cursor = page.Next
	}
	if !slices.Equal(got, []string{"z", "m", "a"}) {
		t.Fatalf("wrong write order: %v", got)
	}
}

func TestSchemaRejectsOtherVersionsWithoutChangingRecords(t *testing.T) {
	for _, version := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 99} {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			dir := t.TempDir()
			s, err := New(dir, key())
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Put("device", "preserved", domain.Device{ID: "preserved", Name: "original"}); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(fmt.Sprintf("PRAGMA user_version=%d", version)); err != nil {
				t.Fatal(err)
			}
			s.Close()
			for range 2 {
				if opened, err := New(dir, key()); err == nil {
					opened.Close()
					t.Fatal("unsupported schema accepted")
				}
			}
			db, err := sql.Open("sqlite", filepath.Join(dir, "metadata.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var got, count int
			if err := db.QueryRow("PRAGMA user_version").Scan(&got); err != nil || got != version {
				t.Fatalf("version changed: %d %v", got, err)
			}
			if err := db.QueryRow("SELECT count(*) FROM records WHERE id='preserved'").Scan(&count); err != nil || count != 1 {
				t.Fatalf("data changed: %d %v", count, err)
			}
		})
	}
}

func TestInventoryPageReleasesConnectionAndSkipsOtherRecords(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, id := range []string{"older", "newer"} {
		if err := s.Put("device", id, domain.Device{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.Exec("UPDATE records SET summary=x'000102',updated='2000' WHERE id='older'"); err != nil {
		t.Fatal(err)
	}
	page, err := s.Devices("", 1)
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != "newer" || page.Next == "" {
		t.Fatal("page decoded the corrupt older record or lost its cursor", page, err)
	}
	if _, err := s.Devices(page.Next, 1); err == nil {
		t.Fatal("corrupt summary was treated as an empty page")
	}
	done := make(chan error, 1)
	go func() { done <- s.Put("device", "third", domain.Device{ID: "third"}) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("paged inventory leaked database cursor")
	}
	if _, err := s.ClaimedJob("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing claim: %v", err)
	}
	j := domain.Job{ID: domain.ID(), RequestID: domain.ID(), PlanID: domain.ID()}
	if _, err := s.Claim(j); err != nil {
		t.Fatal(err)
	}
	if id, err := s.ClaimedJob(j.RequestID); err != nil || id != j.ID {
		t.Fatalf("claim lookup: %s %v", id, err)
	}
}

func TestCorruptJobOnStartupReleasesStore(t *testing.T) {
	directory := t.TempDir()
	s, err := New(directory, key())
	if err != nil {
		t.Fatal(err)
	}
	id := domain.ID()
	if err := s.SaveJob(domain.Job{ID: id}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE records SET body=x'000102' WHERE kind='job' AND id=?", id); err != nil {
		t.Fatal(err)
	}
	s.Close()
	done := make(chan error, 1)
	go func() {
		opened, err := New(directory, key())
		if opened != nil {
			opened.Close()
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("corrupted job accepted")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("startup cleanup blocked on its own read cursor")
	}
}
