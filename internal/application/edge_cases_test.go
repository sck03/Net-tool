package application_test

import (
	"context"
	"testing"
	"time"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/adapters/simulator"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
)

type blockedConnector struct {
	ports.Connector
	entered chan struct{}
}

func (c blockedConnector) Open(ctx context.Context, d domain.Device, e domain.Endpoint, cred domain.Credentials) (ports.Session, error) {
	session, err := c.Connector.Open(ctx, d, e, cred)
	return blockedSession{Session: session, entered: c.entered}, err
}

type blockedSession struct {
	ports.Session
	entered chan struct{}
}

func (s blockedSession) Execute(ctx context.Context, step domain.Step) (string, error) {
	if step.Command == "sysname WAIT" {
		close(s.entered)
		<-ctx.Done()
		return "", ctx.Err()
	}
	return s.Session.Execute(ctx, step)
}
func TestCancellationAndDeviceLease(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	entered := make(chan struct{})
	s := application.New(f.db, storage.Secrets{Store: f.db}, blockedConnector{Connector: f.sim, entered: entered}, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
	defer s.Close()
	snap, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{Sysname: ptr("WAIT")}, "change", nil)
	if err != nil {
		t.Fatal(err)
	}
	j, err := s.Execute(p.ID, p.Digest, domain.ID(), false)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		t.Fatal("step did not start")
	}
	if _, err = s.Collect(context.Background(), f.d.ID); err == nil {
		t.Fatal("read entered while writer held lease")
	}
	if _, err = s.RunQuery(context.Background(), f.d.ID, "display version"); err == nil {
		t.Fatal("terminal entered write lease")
	}
	infos, err := s.Sessions()
	if err != nil || infos[0].LatestSnapshotID != "" {
		t.Errorf("in-flight write exposed preflight baseline: %+v, %v", infos, err)
	}
	if err = s.Cancel(j.ID); err != nil {
		t.Fatal(err)
	}
	j = wait(t, s, j)
	if j.Status != "interrupted" || j.Applied != "unknown" || j.Persisted != "not_requested" {
		t.Fatalf("%+v", j)
	}
	infos, err = s.Sessions()
	if err != nil || infos[0].LatestSnapshotID != "" {
		t.Fatalf("cancelled write exposed preflight baseline: %+v, %v", infos, err)
	}
}
func TestProtectedUnchangedInterfaceDoesNotBreakSaveVerification(t *testing.T) {
	f := setup(t, "comware5")
	if err := f.s.Disconnect(f.d.ID); err != nil {
		t.Fatal(err)
	}
	d, _ := f.s.Device(f.d.ID)
	d.ProtectedInterfaces = []string{"GigabitEthernet1/0/24"}
	d, err := f.s.SaveDevice(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{}); err != nil {
		t.Fatal(err)
	}
	j := execute(t, f, plan(t, f, domain.Intent{Sysname: ptr("SAVE-WITH-POLICY")}), true)
	if j.Status != "persisted" {
		t.Fatalf("local policy was compared as device config: %+v", j)
	}
}
func TestResetDistinctMissingAndAbsentPointers(t *testing.T) {
	for _, variant := range []string{"distinct", "main_only", "both_absent"} {
		t.Run(variant, func(t *testing.T) {
			f := setup(t, "comware5")
			f.s.Close()
			machine := simulator.Initial(f.d)
			switch variant {
			case "distinct":
				machine.Backup = "flash:/backup.cfg"
				machine.Files[machine.Backup] = machine.Files[machine.Main]
			case "main_only":
				machine.Backup = ""
			case "both_absent":
				machine.Main = ""
				machine.Backup = ""
				machine.Files = map[string]simulator.StartupConfig{}
			}
			if err := f.db.Put("sim", f.d.ID, machine); err != nil {
				t.Fatal(err)
			}
			sim := simulator.New(f.db)
			s := application.New(f.db, storage.Secrets{Store: f.db}, sim, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
			defer s.Close()
			snap, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
			if err != nil {
				t.Fatal(err)
			}
			p, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{}, "reset", nil)
			if err != nil {
				t.Fatal(err)
			}
			j, err := s.Execute(p.ID, p.Digest, domain.ID(), false)
			if err != nil {
				t.Fatal(err)
			}
			j = wait(t, s, j)
			if j.Status != "awaiting_bootstrap" {
				t.Fatalf("%+v", j)
			}
		})
	}
}
