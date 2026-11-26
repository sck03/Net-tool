package application_test

import (
	"sync/atomic"
	"testing"
	"time"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/application"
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
