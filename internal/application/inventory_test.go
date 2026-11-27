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
