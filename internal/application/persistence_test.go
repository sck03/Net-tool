package application_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/adapters/simulator"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
)

type observedPersister struct {
	comware.Driver
	collections atomic.Int32
	savedID     string
	afterSave   func()
}

func (d *observedPersister) Collect(ctx context.Context, s ports.Session, id string) (domain.Snapshot, error) {
	d.collections.Add(1)
	return d.Driver.Collect(ctx, s, id)
}

func (d *observedPersister) Persist(ctx context.Context, s ports.Session, before domain.Snapshot) (domain.Snapshot, error) {
	saved, err := d.Driver.Persist(ctx, s, before)
	d.savedID = saved.ID
	if err == nil && d.afterSave != nil {
		d.afterSave()
	}
	return saved, err
}

type snapshotFailureRepository struct {
	ports.Repository
	fail atomic.Bool
}

func (r *snapshotFailureRepository) ArchiveSnapshot(snapshot domain.Snapshot, device domain.Device, job *domain.Job) error {
	if r.fail.Load() {
		return errors.New("test: snapshot archive unavailable")
	}
	return r.Repository.ArchiveSnapshot(snapshot, device, job)
}

func TestVerifiedSaveSnapshotIsReusedAndArchiveFailureIsVisible(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "archive failure"}[fail], func(t *testing.T) {
			f := setup(t, "comware5")
			f.s.Close()
			repo := &snapshotFailureRepository{Repository: f.db}
			driver := &observedPersister{Driver: comware.Driver{Platform: "comware5"}}
			driver.afterSave = func() { repo.fail.Store(fail) }
			f.s = application.New(repo, storage.Secrets{Store: f.db}, f.sim, map[string]ports.Driver{"comware5": driver})
			t.Cleanup(f.s.Close)
			if _, err := f.s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}); err != nil {
				t.Fatal(err)
			}
			p := plan(t, f, domain.Intent{Sysname: ptr("SAVED-ONCE")})
			driver.collections.Store(0)
			j := execute(t, f, p, true)
			if driver.collections.Load() != 2 {
				t.Fatalf("redundant device collection after verified save: %d", driver.collections.Load())
			}
			if j.Persisted != "confirmed" || j.Verified != "configuration_passed" {
				t.Fatalf("lost confirmed outcome: %+v", j)
			}
			for _, id := range j.EvidenceSnapshotIDs {
				if _, err := storedSnapshot(f.s, id); err != nil {
					t.Fatalf("dangling evidence %s: %v", id, err)
				}
			}
			if fail {
				if j.Status != "storage_failed" || j.Error == "" || j.AfterSnapshotID == driver.savedID {
					t.Fatalf("hidden archive failure: %+v", j)
				}
				sessions, err := f.s.Sessions()
				if err != nil || len(sessions) != 1 || sessions[0].LatestSnapshotID != "" {
					t.Fatalf("failed archive published a planning baseline: %+v %v", sessions, err)
				}
			} else {
				if j.Status != "persisted" || j.AfterSnapshotID != driver.savedID {
					t.Fatalf("verified evidence not reused: %+v", j)
				}
				saved, err := storedSnapshot(f.s, j.AfterSnapshotID)
				if err != nil || saved.Raw != saved.Main.Raw {
					t.Fatalf("wrong saved evidence: %+v %v", saved, err)
				}
			}
		})
	}
}

func TestAccessVLANResetRoundTrip(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		t.Run(platform, func(t *testing.T) {
			f := setup(t, platform)
			name := "GigabitEthernet1/0/1"
			if platform == "comware7" {
				// The stock MSR fixture has routed ports. Add a supported L2 port
				// explicitly rather than relying on implicit mode conversion.
				f.s.Close()
				machine := simulator.Initial(f.d)
				machine.State.Interfaces[name] = comware.DefaultInterface(name)
				if err := f.db.Put("sim", f.d.ID, machine); err != nil {
					t.Fatal(err)
				}
				f.sim = simulator.New(f.db)
				f.s = application.New(f.db, storage.Secrets{Store: f.db}, f.sim, map[string]ports.Driver{platform: comware.Driver{Platform: platform}})
				t.Cleanup(f.s.Close)
				if _, err := f.s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}); err != nil {
					t.Fatal(err)
				}
			}
			for _, vlan := range []int{20, 1} {
				intent := domain.Intent{Interfaces: []domain.InterfaceChange{{Name: name, AccessVLAN: &vlan}}}
				j := execute(t, f, plan(t, f, intent), true)
				if j.Status != "persisted" {
					t.Fatalf("VLAN %d: %+v", vlan, j)
				}
				if p := plan(t, f, intent); len(p.Diff) != 0 {
					t.Fatalf("VLAN %d not idempotent: %+v", vlan, p)
				}
			}
		})
	}
}

func TestVLANNameResetRoundTrip(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		t.Run(platform, func(t *testing.T) {
			f := setup(t, platform)
			for _, name := range []string{"OFFICE", ""} {
				intent := domain.Intent{VLANs: []domain.VLANChange{{ID: 20, Name: &name}}}
				job := execute(t, f, plan(t, f, intent), true)
				if job.Status != "persisted" {
					t.Fatalf("VLAN name %q: %+v", name, job)
				}
				snapshot, err := storedSnapshot(f.s, job.AfterSnapshotID)
				if err != nil || snapshot.State.VLANs[20] != name {
					t.Fatalf("name not read back: %q %v", snapshot.State.VLANs[20], err)
				}
				if p := plan(t, f, intent); len(p.Diff) != 0 {
					t.Fatalf("name not idempotent: %+v", p.Diff)
				}
			}
		})
	}
}
