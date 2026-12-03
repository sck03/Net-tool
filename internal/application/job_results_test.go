package application_test

import (
	"context"
	"errors"
	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type finalFailureRepository struct {
	*storage.Store
	fail        atomic.Bool
	finalWrites atomic.Int32
}

func (r *finalFailureRepository) SaveJob(j domain.Job) error {
	if j.FinishedAt != "" {
		r.finalWrites.Add(1)
		if r.fail.Load() {
			return errors.New("test: disk unavailable")
		}
	}
	return r.Store.SaveJob(j)
}

func TestFinalJobResultRetriesWithoutDuplicatingEventsOrLosingOutcome(t *testing.T) {
	for _, trigger := range []string{"background", "maintenance", "shutdown"} {
		t.Run(trigger, func(t *testing.T) { checkFinalResultRetry(t, trigger) })
	}
}

func checkFinalResultRetry(t *testing.T, trigger string) {
	f := setup(t, "comware5")
	f.s.Close()
	repo := &finalFailureRepository{Store: f.db}
	s := application.New(repo, storage.Secrets{Store: f.db}, f.sim, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
	defer s.Close()
	snapshot, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.CreatePlan(f.d.ID, snapshot.ID, domain.Intent{Sysname: ptr("RETRY-RESULT")}, "change", nil)
	if err != nil {
		t.Fatal(err)
	}
	repo.fail.Store(true)
	j, err := s.Execute(p.ID, p.Digest, domain.ID(), true)
	if err != nil {
		t.Fatal(err)
	}
	j = wait(t, s, j)
	if !j.RecordPending || !j.Summary().RecordPending || !strings.Contains(j.Error, "写入失败") {
		t.Fatal("volatile failure hidden", j)
	}
	if j.Persisted != "confirmed" {
		t.Fatal("device outcome lost", j)
	}
	repo.fail.Store(false)
	// Observe background recovery without reading through application status;
	// completed UI jobs need not keep polling to make their result durable.
	if trigger == "shutdown" {
		s.Close()
	}
	deadline := time.Now().Add(4 * time.Second)
	for {
		if trigger == "maintenance" {
			_, err = s.MaintainStorage()
		}
		durable, readErr := f.db.JobStatus(j.ID)
		if readErr == nil && durable.FinishedAt != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	durable, err := f.db.JobStatus(j.ID)
	if err != nil || durable.FinishedAt == "" || durable.Error != "" || durable.Status != "persisted" {
		t.Fatalf("retry failed: %+v %v", durable, err)
	}
	recovered, err := s.JobStatus(j.ID)
	if err != nil || recovered.RecordPending || recovered.Error != "" {
		t.Fatal("recovered status still pending", recovered, err)
	}
	events, err := s.JobEvents(j.ID, 0)
	if err != nil || events.Total != j.EventCount || len(events.Items) != j.EventCount {
		t.Fatal("events duplicated or lost", events, err)
	}
	writes := repo.finalWrites.Load()
	s.Close()
	if repo.finalWrites.Load() != writes {
		t.Fatal("durable result retained in volatile cache")
	}
}

func TestEarlyFailurePreservesRequestedSaveState(t *testing.T) {
	f := setup(t, "comware5")
	p := plan(t, f, domain.Intent{Sysname: ptr("FAIL-BEFORE-SAVE")})
	if err := f.sim.Fault(f.d.ID, "command"); err != nil {
		t.Fatal(err)
	}
	j := execute(t, f, p, true)
	if j.Status != "interrupted" || !j.SaveRequested || j.Persisted != "not_attempted" {
		t.Fatalf("requested save mislabeled: %+v", j)
	}
}
