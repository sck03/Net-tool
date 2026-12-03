package application_test

import (
	"context"
	"sync/atomic"
	"testing"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
)

// Embedding only the requested contracts models incremental driver development.
type readDriver struct{ ports.Driver }
type planningDriver struct {
	ports.Driver
	ports.ChangePlanner
}
type resetDriver struct {
	ports.Driver
	ports.ResetDriver
}

type countingConnector struct {
	ports.Connector
	calls *atomic.Int32
}
type countingSession struct {
	ports.Session
	calls *atomic.Int32
}

func (c countingConnector) Open(ctx context.Context, d domain.Device, e domain.Endpoint, cred domain.Credentials) (ports.Session, error) {
	session, err := c.Connector.Open(ctx, d, e, cred)
	if err != nil {
		return nil, err
	}
	return countingSession{session, c.calls}, nil
}
func (s countingSession) Execute(ctx context.Context, step domain.Step) (string, error) {
	s.calls.Add(1)
	return s.Session.Execute(ctx, step)
}

func withDriver(t *testing.T, driver ports.Driver) (fixture, *atomic.Int32) {
	t.Helper()
	f := setup(t, "comware5")
	f.s.Close()
	calls := &atomic.Int32{}
	registry := map[string]ports.Driver{"comware5": driver}
	f.s = application.New(f.db, storage.Secrets{Store: f.db}, countingConnector{f.sim, calls}, registry)
	t.Cleanup(f.s.Close)
	// Callers retain ownership of their map; changing it cannot alter a live service.
	delete(registry, "comware5")
	var err error
	f.snap, err = f.s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	return f, calls
}

func TestReadOnlyContractSupportsCollectionAndRejectsPlanning(t *testing.T) {
	f, calls := withDriver(t, readDriver{comware.Driver{Platform: "comware5"}})
	before := calls.Load()
	for _, kind := range []string{"change", "reset"} {
		if _, err := f.s.CreatePlan(f.d.ID, f.snap.ID, domain.Intent{}, kind, nil); err == nil {
			t.Fatalf("%s planning accepted without implementation", kind)
		}
	}
	if calls.Load() != before {
		t.Fatal("unsupported planning contacted device")
	}
	if _, err := f.s.RunQuery(context.Background(), f.d.ID, "display version"); err != nil {
		t.Fatal(err)
	}
}

func TestChangeWithoutPersistenceRejectsSaveBeforeClaim(t *testing.T) {
	f, calls := withDriver(t, planningDriver{comware.Driver{Platform: "comware5"}, comware.Driver{Platform: "comware5"}})
	p := plan(t, f, domain.Intent{Sysname: ptr("UNSAVED")})
	before := calls.Load()
	if _, err := f.s.Execute(p.ID, p.Digest, domain.ID(), true); err == nil {
		t.Fatal("save accepted without persistence implementation")
	}
	jobs, err := f.s.Jobs(f.d.ID, "")
	if err != nil || len(jobs.Items) != 0 || calls.Load() != before {
		t.Fatalf("rejected request claimed plan or contacted device: %v %v", jobs, err)
	}
	// Rejection must leave the plan usable for the supported operation.
	if j := execute(t, f, p, false); j.Status != "applied_unsaved" || j.Verified != "configuration_passed" {
		t.Fatalf("change requires unrelated contracts: %+v", j)
	}
}

func TestResetDoesNotRequireChangeOrPersistence(t *testing.T) {
	f, _ := withDriver(t, resetDriver{comware.Driver{Platform: "comware5"}, comware.Driver{Platform: "comware5"}})
	p, err := f.s.CreatePlan(f.d.ID, f.snap.ID, domain.Intent{}, "reset", nil)
	if err != nil {
		t.Fatal(err)
	}
	if j := execute(t, f, p, false); j.Status != "awaiting_bootstrap" {
		t.Fatalf("reset requires unrelated contracts: %+v", j)
	}
}

func TestUnsupportedStoredPlanRejectedBeforeClaim(t *testing.T) {
	for _, tc := range []struct {
		name, supported, unsupported string
		driver                       ports.Driver
	}{
		{"reset_missing", "change", "reset", planningDriver{comware.Driver{Platform: "comware5"}, comware.Driver{Platform: "comware5"}}},
		{"planner_missing", "reset", "change", resetDriver{comware.Driver{Platform: "comware5"}, comware.Driver{Platform: "comware5"}}},
		{"unknown_kind", "change", "unknown", planningDriver{comware.Driver{Platform: "comware5"}, comware.Driver{Platform: "comware5"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, calls := withDriver(t, tc.driver)
			p, err := f.s.CreatePlan(f.d.ID, f.snap.ID, domain.Intent{}, tc.supported, nil)
			if err != nil {
				t.Fatal(err)
			}
			p.Kind = tc.unsupported
			p.Seal()
			if err = f.db.Put("plan", p.ID, p); err != nil {
				t.Fatal(err)
			}
			before := calls.Load()
			if _, err = f.s.Execute(p.ID, p.Digest, domain.ID(), false); err == nil {
				t.Fatal("unsupported stored plan accepted")
			}
			jobs, err := f.s.Jobs(f.d.ID, "")
			if err != nil || len(jobs.Items) != 0 || calls.Load() != before {
				t.Fatalf("rejected plan claimed or sent commands: %v %v", jobs, err)
			}
		})
	}
}
