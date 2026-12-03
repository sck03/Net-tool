package application_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
)

type observedQueries struct {
	ports.Connector
	calls atomic.Int32
	fail  atomic.Bool
}

func (c *observedQueries) Open(ctx context.Context, d domain.Device, e domain.Endpoint, creds domain.Credentials) (ports.Session, error) {
	s, err := c.Connector.Open(ctx, d, e, creds)
	if err != nil {
		return nil, err
	}
	return observedQuerySession{Session: s, owner: c}, nil
}

type observedQuerySession struct {
	ports.Session
	owner *observedQueries
}

func (s observedQuerySession) Execute(ctx context.Context, step domain.Step) (string, error) {
	s.owner.calls.Add(1)
	if s.owner.fail.Load() {
		return "partial response", errors.New("query interrupted")
	}
	return s.Session.Execute(ctx, step)
}

func TestQueryPreflightAndFailedExecutionBaseline(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	connector := &observedQueries{Connector: f.sim}
	s := application.New(f.db, storage.Secrets{Store: f.db}, connector, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
	defer s.Close()
	snap, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{Sysname: ptr("PLANNED")}, "change", nil)
	if err != nil {
		t.Fatal(err)
	}
	connector.calls.Store(0)
	for _, q := range []string{"", "reboot", "display version\nreboot", "display version;reboot", "display version\x03", "display version "} {
		if _, err := s.RunQuery(context.Background(), f.d.ID, q); err == nil {
			t.Fatalf("accepted non-catalog command %q", q)
		}
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.RunQuery(cancelled, f.d.ID, "display version"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled preflight: %v", err)
	}
	infos, err := s.Sessions()
	if err != nil || len(infos) != 1 || infos[0].LatestSnapshotID != snap.ID || connector.calls.Load() != 0 {
		t.Fatalf("preflight changed baseline or sent bytes: %+v, %v, %d", infos, err, connector.calls.Load())
	}
	connector.fail.Store(true)
	if output, err := s.RunQuery(context.Background(), f.d.ID, "display version"); err == nil || output != "partial response" {
		t.Fatalf("failed query: %q, %v", output, err)
	}
	infos, err = s.Sessions()
	if err != nil || infos[0].LatestSnapshotID != "" || connector.calls.Load() != 1 {
		t.Fatalf("failed execution kept baseline: %+v, %v", infos, err)
	}
	if _, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{}, "change", nil); err == nil {
		t.Fatal("failed query allowed planning from stale snapshot")
	}
	if _, err := s.Execute(p.ID, p.Digest, domain.ID(), false); err == nil {
		t.Fatal("failed query allowed a previously reviewed plan")
	}
	connector.fail.Store(false)
	snap, err = s.Collect(context.Background(), f.d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{}, "change", nil); err != nil {
		t.Fatal("recollection did not restore planning", err)
	}
}

func TestFailedRecollectionInvalidatesPreviousPlans(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	connector := &observedQueries{Connector: f.sim}
	s := application.New(f.db, storage.Secrets{Store: f.db}, connector, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
	defer s.Close()
	snap, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{Sysname: ptr("OLD-PLAN")}, "change", nil)
	if err != nil {
		t.Fatal(err)
	}
	connector.fail.Store(true)
	if _, err := s.Collect(context.Background(), f.d.ID); err == nil {
		t.Fatal("expected collection failure")
	}
	if _, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{}, "change", nil); err == nil {
		t.Fatal("failed collection left a current snapshot")
	}
	if _, err := s.Execute(p.ID, p.Digest, domain.ID(), false); err == nil {
		t.Fatal("old plan remained executable after failed recollection")
	}
}

type sharedQueryDriver struct {
	comware.Driver
	queries []string
}

func (d sharedQueryDriver) ReadCommands() []string { return d.queries }

func TestQueryCatalogCannotBeModifiedByCaller(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	driver := sharedQueryDriver{queries: []string{"display version"}}
	s := application.New(f.db, storage.Secrets{Store: f.db}, f.sim, map[string]ports.Driver{"comware5": driver})
	defer s.Close()
	queries, err := s.ReadCommands(f.d.ID)
	if err != nil {
		t.Fatal(err)
	}
	queries[0] = "reboot"
	if driver.queries[0] != "display version" {
		t.Fatal("caller mutated driver's allowlist")
	}
}
