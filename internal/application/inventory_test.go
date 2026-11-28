package application_test

import (
	"sync/atomic"
	"testing"
	"time"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
)

type pausedDeviceRead struct {
	ports.Repository
	pause   atomic.Bool
	entered chan struct{}
	resume  chan struct{}
}

func (r *pausedDeviceRead) Get(kind, id string, value any) error {
	err := r.Repository.Get(kind, id, value)
	if kind == "device" && r.pause.CompareAndSwap(true, false) {
		close(r.entered)
		<-r.resume
	}
	return err
}

func TestDeleteCannotRaceWithDeviceUpdate(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	repo := &pausedDeviceRead{Repository: f.db, entered: make(chan struct{}), resume: make(chan struct{})}
	repo.pause.Store(true)
	s := application.New(repo, storage.Secrets{Store: f.db}, f.sim, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
	defer s.Close()
	done := make(chan error, 1)
	go func() { _, err := s.SaveDevice(f.d); done <- err }()
	select {
	case <-repo.entered:
	case <-time.After(2 * time.Second):
		close(repo.resume)
		t.Fatal("update did not start")
	}
	deleteErr := s.DeleteDevice(f.d.ID)
	close(repo.resume)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if deleteErr == nil {
		t.Fatal("delete succeeded while update could recreate the same device")
	}
	if err := s.DeleteDevice(f.d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Device(f.d.ID); err == nil {
		t.Fatal("deleted device still exists")
	}
}

func TestSaveDeviceRejectsDuplicateEndpointIDs(t *testing.T) {
	f := setup(t, "comware5")
	d := domain.Device{Name: "duplicate", Platform: "comware5", Endpoints: []domain.Endpoint{
		{ID: "same", Kind: "ssh", Host: "192.0.2.1", Port: 22},
		{ID: "same", Kind: "ssh", Host: "192.0.2.2", Port: 22},
	}}
	if _, err := f.s.SaveDevice(d); err == nil {
		t.Fatal("ambiguous endpoint identifiers accepted")
	}
	d.Endpoints[0].ID, d.Endpoints[1].ID = "", ""
	saved, err := f.s.SaveDevice(d)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Endpoints[0].ID == "" || saved.Endpoints[0].ID == saved.Endpoints[1].ID {
		t.Fatal("missing unique IDs", saved)
	}
	if d.Endpoints[0].ID != "" {
		t.Fatal("save mutated input endpoints")
	}
}

func TestForgetCredentialsPreservesOtherReferences(t *testing.T) {
	f := setup(t, "comware5")
	d, err := f.s.SaveDevice(domain.Device{Name: "ssh", Platform: "comware5", Endpoints: []domain.Endpoint{
		{Kind: "ssh", Host: "192.0.2.1", Port: 22},
		{Kind: "ssh", Host: "192.0.2.2", Port: 22},
	}})
	if err != nil {
		t.Fatal(err)
	}
	d, err = f.s.SaveConnection(d.ID, d.Endpoints[0].ID, "fingerprint", true, &domain.Credentials{Username: "admin", Password: "test-only"})
	if err != nil {
		t.Fatal(err)
	}
	secret := d.Endpoints[0].CredentialRef
	d.Endpoints[1].CredentialRef = secret
	d, err = f.s.SaveDevice(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = f.s.ForgetCredentials(d.ID, d.Endpoints[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := f.s.Device(d.ID)
	if err != nil || saved.Endpoints[0].CredentialRef != "" || saved.Endpoints[1].CredentialRef != secret || saved.Endpoints[0].Fingerprint != "fingerprint" || !saved.Endpoints[0].LegacySSH {
		t.Fatalf("forget damaged endpoint settings: %+v %v", saved, err)
	}
	if _, err := (storage.Secrets{Store: f.db}).Get(secret); err != nil {
		t.Fatalf("shared secret deleted: %v", err)
	}
	if _, err := f.s.ForgetCredentials(d.ID, "missing"); err == nil {
		t.Fatal("unknown endpoint accepted")
	}
	if _, err := f.s.ForgetCredentials(f.d.ID, f.d.Endpoints[0].ID); err == nil {
		t.Fatal("sim endpoint accepted")
	}
}

func TestSaveDeviceKeepsEndpointOwnershipAcrossInventoryUpdates(t *testing.T) {
	f := setup(t, "comware5")
	d, err := f.s.SaveDevice(domain.Device{Name: "Owner", Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "ssh", Host: "Switch.example", Port: 22}}})
	if err != nil {
		t.Fatal(err)
	}
	d.Name = "Renamed"
	if _, err := f.s.SaveDevice(d); err != nil {
		t.Fatal("same owner update rejected", err)
	}
	other := domain.Device{Name: "Duplicate", Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "ssh", Host: "switch.example", Port: 22}}}
	if _, err := f.s.SaveDevice(other); err == nil {
		t.Fatal("duplicate physical endpoint accepted")
	}
	other.Endpoints[0].Port = 2222
	if _, err := f.s.SaveDevice(other); err != nil {
		t.Fatal("distinct port rejected", err)
	}
	if err := f.s.DeleteDevice(d.ID); err != nil {
		t.Fatal(err)
	}
	other.Endpoints[0].Port = 22
	if _, err := f.s.SaveDevice(other); err != nil {
		t.Fatal("deleted endpoint ownership retained", err)
	}
}
