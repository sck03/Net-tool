package application_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/adapters/simulator"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
)

type fixture struct {
	s    *application.Service
	db   *storage.Store
	sim  *simulator.Connector
	d    domain.Device
	snap domain.Snapshot
}

// Tests reconstruct full evidence through the same bounded read API as the UI.
func storedSnapshot(s *application.Service, id string) (domain.Snapshot, error) {
	view, err := s.SnapshotView(id)
	if err != nil {
		return domain.Snapshot{}, err
	}
	body, err := json.Marshal(view)
	if err != nil {
		return domain.Snapshot{}, err
	}
	var snap domain.Snapshot
	if err := json.Unmarshal(body, &snap); err != nil {
		return snap, err
	}
	for source, target := range map[string]*string{"running": &snap.Raw, "startup": &snap.StartupRaw, "main": &snap.Main.Raw, "backup": &snap.Backup.Raw} {
		*target, err = s.SnapshotSource(id, source)
		if err != nil {
			return snap, err
		}
	}
	return snap, nil
}

func setup(t *testing.T, platform string) fixture {
	t.Helper()
	db, err := storage.New(t.TempDir(), []byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	sim := simulator.New(db)
	s := application.New(db, storage.Secrets{Store: db}, sim, map[string]ports.Driver{platform: comware.Driver{Platform: platform}})
	t.Cleanup(func() { s.Close(); db.Close() })
	d, err := s.SaveDevice(domain.Device{Name: "Test", Platform: platform, Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID())
	if err != nil {
		t.Fatal(err)
	}
	snap, err := s.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{})
	if err != nil || !snap.Complete {
		t.Fatalf("connect: %v %+v", err, snap.Problems)
	}
	return fixture{s, db, sim, d, snap}
}
func ptr[T any](v T) *T { return &v }
func plan(t *testing.T, f fixture, i domain.Intent) domain.Plan {
	t.Helper()
	snap, err := f.s.Collect(context.Background(), f.d.ID)
	if err != nil {
		t.Fatal(err)
	}
	p, err := f.s.CreatePlan(f.d.ID, snap.ID, i, "change", nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func wait(t *testing.T, s *application.Service, j domain.Job) domain.Job {
	t.Helper()
	until := time.Now().Add(10 * time.Second)
	for time.Now().Before(until) {
		var err error
		j, err = s.JobStatus(j.ID)
		if err != nil {
			t.Fatal(err)
		}
		if j.FinishedAt != "" {
			for len(j.Events) < j.EventCount {
				page, err := s.JobEvents(j.ID, len(j.Events))
				if err != nil || len(page.Items) == 0 {
					t.Fatalf("incomplete event stream: %+v %v", page, err)
				}
				j.Events = append(j.Events, page.Items...)
			}
			return j
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("job timeout: %+v", j)
	return j
}
func execute(t *testing.T, f fixture, p domain.Plan, save bool) domain.Job {
	t.Helper()
	j, err := f.s.Execute(p.ID, p.Digest, domain.ID(), save)
	if err != nil {
		t.Fatal(err)
	}
	return wait(t, f.s, j)
}

func TestChangeRoundTripAndIdempotence(t *testing.T) {
	f := setup(t, "comware5")
	intent := domain.Intent{Sysname: ptr("CORE01"), Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet1/0/1", Description: ptr("Office East"), AccessVLAN: ptr(20)}}, VLANs: []domain.VLANChange{{ID: 20, Name: ptr("STAFF")}}}
	p := plan(t, f, intent)
	if len(p.Diff) != 5 || !p.Executable {
		t.Fatalf("unexpected plan %+v", p)
	}
	j := execute(t, f, p, true)
	if j.Status != "persisted" || j.Applied != "applied" || j.Verified != "configuration_passed" || j.Persisted != "confirmed" {
		t.Fatalf("outcome %+v", j)
	}
	same := plan(t, f, intent)
	if len(same.Steps) != 0 || len(same.Diff) != 0 {
		t.Fatalf("not idempotent: %+v", same)
	}
	raw, err := storedSnapshot(f.s, j.AfterSnapshotID)
	if err != nil {
		t.Fatal(err)
	}
	if raw.State.Interfaces["GigabitEthernet1/0/24"].Description != "Uplink" {
		t.Fatal("unmanaged port changed")
	}
}
func TestRoutingRoundTrip(t *testing.T) {
	f := setup(t, "comware7")
	p := plan(t, f, domain.Intent{Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet0/1", IPv4: ptr("198.51.100.1/24")}}, Routes: []domain.RouteChange{{Route: domain.Route{Prefix: "203.0.113.0/24", NextHop: "198.51.100.254"}}}})
	j := execute(t, f, p, true)
	if j.Status != "persisted" {
		t.Fatalf("%+v", j)
	}
}
func TestTrunkKeepsUnmanagedVLANs(t *testing.T) {
	f := setup(t, "comware5")
	intent := domain.Intent{Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet1/0/24", AddVLANs: []int{20}, RemoveVLANs: []int{10}}}}
	j := execute(t, f, plan(t, f, intent), false)
	if j.Status != "applied_unsaved" {
		t.Fatalf("%+v", j)
	}
	s, _ := storedSnapshot(f.s, j.AfterSnapshotID)
	allowed := s.State.Interfaces["GigabitEthernet1/0/24"].Allowed
	if len(allowed) != 2 || allowed[0] != 1 || allowed[1] != 20 {
		t.Fatalf("unexpected allowed: %v", allowed)
	}
	if p := plan(t, f, intent); len(p.Diff) != 0 {
		t.Fatal("trunk not idempotent")
	}
}

func TestTrunkRangeBatchesRoundTrip(t *testing.T) {
	f := setup(t, "comware5")
	var values []int
	for id := 20; id <= 60; id += 2 {
		values = append(values, id)
	}
	for _, remove := range []bool{false, true} {
		change := domain.InterfaceChange{Name: "GigabitEthernet1/0/24", AddVLANs: values}
		if remove {
			change.AddVLANs, change.RemoveVLANs = nil, values
		}
		intent := domain.Intent{Interfaces: []domain.InterfaceChange{change}}
		j := execute(t, f, plan(t, f, intent), false)
		if j.Status != "applied_unsaved" {
			t.Fatalf("%+v", j)
		}
		if p := plan(t, f, intent); len(p.Diff) != 0 {
			t.Fatal("batched plan not idempotent")
		}
		after, err := storedSnapshot(f.s, j.AfterSnapshotID)
		if err != nil {
			t.Fatal(err)
		}
		allowed := after.State.Interfaces[change.Name].Allowed
		if len(allowed) < 2 || allowed[0] != 1 || allowed[1] != 10 {
			t.Fatalf("unmanaged VLAN lost: %v", allowed)
		}
	}
}
func TestInvalidInputsAndDependencies(t *testing.T) {
	f := setup(t, "comware5")
	tests := map[string]domain.Intent{"injection": {Sysname: ptr("ok\nreboot")}, "description": {Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet1/0/1", Description: ptr("room\rreboot")}}}, "missing_port": {Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet9/9/9", Enabled: ptr(false)}}}, "bad_vlan": {VLANs: []domain.VLANChange{{ID: 4095}}}, "referenced_vlan": {VLANs: []domain.VLANChange{{ID: 10, Delete: true}}}, "pvid_removed": {Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet1/0/24", RemoveVLANs: []int{1}}}}, "bad_route": {Routes: []domain.RouteChange{{Route: domain.Route{Prefix: "203.0.113.1/24", NextHop: "192.0.2.1"}}}}, "l2_ip": {Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet1/0/1", IPv4: ptr("192.0.2.1/24")}}}}
	for name, i := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := f.s.CreatePlan(f.d.ID, f.snap.ID, i, "change", nil); err == nil {
				t.Fatal("invalid intent accepted")
			}
		})
	}
}
func TestFailedApplyAndSaveHaveDifferentOutcomes(t *testing.T) {
	for _, fault := range []string{"command", "save", "verify"} {
		t.Run(fault, func(t *testing.T) {
			f := setup(t, "comware5")
			p := plan(t, f, domain.Intent{Sysname: ptr("CHANGED")})
			if err := f.sim.Fault(f.d.ID, fault); err != nil {
				t.Fatal(err)
			}
			j := execute(t, f, p, true)
			switch fault {
			case "command":
				if j.Status != "interrupted" || j.Persisted != "not_attempted" {
					t.Fatalf("%+v", j)
				}
			case "save":
				if j.Status != "save_uncertain" || j.Applied != "applied" || j.Verified != "configuration_passed" || j.Persisted != "unknown" {
					t.Fatalf("%+v", j)
				}
			case "verify":
				if j.Status != "verification_failed" || j.Persisted != "not_attempted" {
					t.Fatalf("%+v", j)
				}
			}
		})
	}
}
func TestDriftPreventsAnyWrite(t *testing.T) {
	f := setup(t, "comware5")
	p := plan(t, f, domain.Intent{Sysname: ptr("PLANNED")})
	external, err := f.sim.Open(context.Background(), f.d, f.d.Endpoints[0], domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	defer external.Close()
	if _, err = external.Execute(context.Background(), domain.Step{Command: "sysname EXTERNAL"}); err != nil {
		t.Fatal(err)
	}
	j := execute(t, f, p, false)
	if j.Status != "stale" || j.Applied != "not_started" {
		t.Fatalf("%+v", j)
	}
}
func TestPlanInvalidationAndConsumption(t *testing.T) {
	f := setup(t, "comware5")
	p := plan(t, f, domain.Intent{Sysname: ptr("NEW")})
	if _, err := f.s.Execute(p.ID, "tampered", domain.ID(), false); err == nil {
		t.Fatal("digest ignored")
	}
	if err := f.s.Disconnect(f.d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Execute(p.ID, p.Digest, domain.ID(), false); err == nil {
		t.Fatal("reconnection did not invalidate plan")
	}
	p = plan(t, f, domain.Intent{Sysname: ptr("NEW")})
	request := domain.ID()
	j, err := f.s.Execute(p.ID, p.Digest, request, false)
	if err != nil {
		t.Fatal(err)
	}
	repeated, err := f.s.Execute(p.ID, p.Digest, request, false)
	if err != nil || repeated.ID != j.ID {
		t.Fatal("idempotency failed", err)
	}
	wait(t, f.s, j)
	if _, err = f.s.Execute(p.ID, p.Digest, domain.ID(), false); err == nil {
		t.Fatal("consumed plan executed again")
	}
	p = plan(t, f, domain.Intent{Sysname: ptr("NEW2")})
	if _, err = f.s.RunQuery(context.Background(), f.d.ID, "display version"); err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.Execute(p.ID, p.Digest, domain.ID(), false); err == nil {
		t.Fatal("terminal takeover did not invalidate plan")
	}
}
func TestResetSharedStartupThenBootstrap(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		t.Run(platform, func(t *testing.T) {
			f := setup(t, platform)
			p, err := f.s.CreatePlan(f.d.ID, f.snap.ID, domain.Intent{}, "reset", nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(p.Steps) != 3 {
				t.Fatalf("both main and backup must be cleared: %+v", p)
			}
			if _, err = f.s.Execute(p.ID, p.Digest, domain.ID(), true); err == nil {
				t.Fatal("reset allowed saving old running")
			}
			j := execute(t, f, p, false)
			if j.Status != "awaiting_bootstrap" || j.Verified != "default_verified" {
				t.Fatalf("%+v", j)
			}
			snap, err := storedSnapshot(f.s, j.AfterSnapshotID)
			if err != nil {
				t.Fatal(err)
			}
			if snap.Main.Status != "absent" || snap.Backup.Status != "absent" {
				t.Fatal("startup not cleared")
			}
			secret := domain.Credentials{Username: "engineer", Password: "Unique-Password_123"}
			iface := "Vlan-interface1"
			if platform == "comware7" {
				iface = "GigabitEthernet0/0"
			}
			intent := domain.Intent{Sysname: ptr("FRESH"), Interfaces: []domain.InterfaceChange{{Name: iface, IPv4: ptr("192.0.2.12/24")}}, SSH: &domain.SSHIntent{Username: secret.Username, Verification: domain.SSHVerification{Host: "192.0.2.12", Port: 22, Fingerprint: "SIMULATOR"}}}
			p, err = f.s.CreatePlan(f.d.ID, snap.ID, intent, "change", &secret)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(p)
			if strings.Contains(string(b), secret.Password) {
				t.Fatal("secret leaked in plan")
			}
			j = execute(t, f, p, true)
			if j.Status != "persisted" || j.Verified != "management_passed" {
				t.Fatalf("%+v", j)
			}
			b, _ = json.Marshal(j)
			if strings.Contains(string(b), secret.Password) {
				t.Fatal("secret leaked in job")
			}
		})
	}
}

type uncertified struct{ comware.Driver }

func (uncertified) Capabilities(id domain.Identity, _ string) []domain.Capability {
	return comware.Driver{Platform: "comware5"}.Capabilities(id, "ssh")
}
func TestUncertifiedProfileNeverWrites(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	s := application.New(f.db, storage.Secrets{Store: f.db}, f.sim, map[string]ports.Driver{"comware5": uncertified{comware.Driver{Platform: "comware5"}}})
	defer s.Close()
	snap, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{Sysname: ptr("NO")}, "change", nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Executable {
		t.Fatal("uncertified write enabled")
	}
	if _, err = s.Execute(p.ID, p.Digest, domain.ID(), false); err == nil {
		t.Fatal("write not blocked")
	}
}
func TestProtectedPortAndReadOnlyTerminal(t *testing.T) {
	f := setup(t, "comware5")
	if err := f.s.Disconnect(f.d.ID); err != nil {
		t.Fatal(err)
	}
	d, _ := f.s.Device(f.d.ID)
	d.ProtectedInterfaces = []string{"GigabitEthernet1/0/24"}
	if _, err := f.s.SaveDevice(d, ""); err != nil {
		t.Fatal(err)
	}
	snap, err := f.s.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.CreatePlan(d.ID, snap.ID, domain.Intent{Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet1/0/24", Enabled: ptr(false)}}}, "change", nil); err == nil {
		t.Fatal("protected port modified")
	}
	if _, err = f.s.RunQuery(context.Background(), d.ID, "reboot"); err == nil {
		t.Fatal("terminal accepted write")
	}
}

func TestSnapshotHistoryExcludesRawConfiguration(t *testing.T) {
	f := setup(t, "comware5")
	snap := f.snap
	snap.Raw = "running-secret"
	snap.Main.Raw = "main-secret"
	snap.Backup.Raw = "backup-secret"
	snap.StartupRaw = "startup-secret"
	snap.State.Unknown = []string{"unknown-secret"}
	if err := f.db.ArchiveSnapshot(snap, f.d, nil); err != nil {
		t.Fatal(err)
	}
	history, err := f.s.Snapshots(f.d.ID, "")
	if err != nil || len(history.Items) != 1 {
		t.Fatalf("history: %v %v", history, err)
	}
	b, err := json.Marshal(history)
	if err != nil || strings.Contains(string(b), "-secret") {
		t.Fatalf("raw configuration leaked into history: %s %v", b, err)
	}
	stored, err := storedSnapshot(f.s, snap.ID)
	if err != nil || stored.StartupRaw != snap.StartupRaw || stored.Raw != snap.Raw {
		t.Fatalf("history projection changed stored evidence: %+v %v", stored, err)
	}
}

type failRepo struct {
	ports.Repository
	fail atomic.Bool
}

func (f *failRepo) SaveJob(j domain.Job) error {
	if f.fail.Load() {
		return errors.New("disk full")
	}
	return f.Repository.SaveJob(j)
}
func TestCheckpointStorageFailureStopsBeforeMutation(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	repo := &failRepo{Repository: f.db}
	s := application.New(repo, storage.Secrets{Store: f.db}, f.sim, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
	defer s.Close()
	snap, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.CreatePlan(f.d.ID, snap.ID, domain.Intent{Sysname: ptr("MUST-NOT-APPLY")}, "change", nil)
	if err != nil {
		t.Fatal(err)
	}
	repo.fail.Store(true)
	j, err := s.Execute(p.ID, p.Digest, domain.ID(), false)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	repo.fail.Store(false)
	snap, err = s.Collect(context.Background(), f.d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snap.State.Sysname != "LAB-SW01" {
		t.Fatal("mutation occurred after failed checkpoint")
	}
	var durable domain.Job
	_ = f.db.Get("job", j.ID, &durable)
	if durable.Status != "queued" {
		t.Fatalf("last durable state unexpected: %+v", durable)
	}
}
