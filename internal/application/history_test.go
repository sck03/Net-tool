package application_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
)

func TestSnapshotHistoryBoundsAndDeviceIsolation(t *testing.T) {
	f := setup(t, "comware5")
	var latest []string
	for i := range 40 {
		snap := f.snap
		snap.ID = fmt.Sprintf("%032d", i)
		if err := f.db.ArchiveSnapshot(snap, f.d, nil); err != nil {
			t.Fatal(err)
		}
		latest = append(latest, snap.ID)
		snap.ID = domain.ID()
		snap.DeviceID = "another-device"
		if err := f.db.ArchiveSnapshot(snap, domain.Device{ID: snap.DeviceID}, nil); err != nil {
			t.Fatal(err)
		}
	}
	history, err := f.s.Snapshots(f.d.ID, "")
	if err != nil || len(history.Items) != 30 {
		t.Fatalf("history: %d %v", len(history.Items), err)
	}
	for i, summary := range history.Items {
		if summary.ID != latest[len(latest)-1-i] || summary.DeviceID != f.d.ID {
			t.Fatalf("wrong order or device at %d: %+v", i, summary)
		}
	}
	encoded, err := json.Marshal(history.Items[0])
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil || len(fields) != 4 {
		t.Fatalf("history exposes fields beyond its read model: %s", encoded)
	}
}

func TestExecuteDoesNotReadUnrelatedJobHistory(t *testing.T) {
	f := setup(t, "comware5")
	p := plan(t, f, domain.Intent{Sysname: ptr("INDEXED")})
	// Another device's historical job must not interfere with this request.
	other := domain.Job{ID: domain.ID(), DeviceID: "another-device", FinishedAt: domain.Now()}
	if err := f.db.Put("job", other.ID, other); err != nil {
		t.Fatal(err)
	}
	request := domain.ID()
	j, err := f.s.Execute(p.ID, p.Digest, request, false)
	if err != nil {
		t.Fatal(err)
	}
	if result := wait(t, f.s, j); result.Status != "applied_unsaved" {
		t.Fatalf("%+v", result)
	}
	repeated, err := f.s.Execute(p.ID, p.Digest, request, false)
	if err != nil || repeated.ID != j.ID {
		t.Fatalf("repeat: %+v %v", repeated, err)
	}
	if _, err := f.s.Execute(p.ID, p.Digest, request, true); err == nil {
		t.Fatal("changed save choice accepted for consumed request")
	}
	if page, err := f.s.Jobs(f.d.ID, ""); err != nil || len(page.Items) != 1 || page.Items[0].ID != j.ID {
		t.Fatalf("unrelated history included: %+v %v", page, err)
	}
}

type failIdentityRepo struct {
	ports.Repository
	fail atomic.Bool
}

func (r *failIdentityRepo) ArchiveSnapshot(snapshot domain.Snapshot, device domain.Device, job *domain.Job) error {
	if r.fail.Load() {
		return errors.New("identity write failed")
	}
	return r.Repository.ArchiveSnapshot(snapshot, device, job)
}

func TestFailedIdentityWriteDoesNotPublishSnapshot(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	repo := &failIdentityRepo{Repository: f.db}
	s := application.New(repo, storage.Secrets{Store: f.db}, f.sim, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
	defer s.Close()
	if _, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}); err != nil {
		t.Fatal(err)
	}
	repo.fail.Store(true)
	snap, err := s.Collect(context.Background(), f.d.ID)
	if err == nil {
		t.Fatal("failed device write ignored")
	}
	sessions, err := s.Sessions()
	if err != nil || len(sessions) != 1 || sessions[0].LatestSnapshotID != "" {
		t.Fatalf("failed collection published: %+v %v", sessions, err)
	}
	if _, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{Sysname: ptr("UNSAFE")}, "change"); err == nil {
		t.Fatal("failed collection became a planning baseline")
	}
	repo.fail.Store(false)
	if _, err := s.Collect(context.Background(), f.d.ID); err != nil {
		t.Fatal(err)
	}
}
