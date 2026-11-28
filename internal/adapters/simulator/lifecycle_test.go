package simulator

import (
	"context"
	"errors"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
	"strings"
	"testing"
)

type failingStateRepository struct {
	ports.Repository
	fail bool
}

func (r *failingStateRepository) Put(kind, id string, v any) error {
	if r.fail {
		return errors.New("disk unavailable")
	}
	return r.Repository.Put(kind, id, v)
}

func TestSimulatorEvictsOnlyLastDurableSession(t *testing.T) {
	db, err := storage.New(t.TempDir(), []byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := &failingStateRepository{Repository: db}
	c := New(repo)
	d := domain.Device{ID: "lifecycle", Platform: "comware5"}
	open := func() ports.Session {
		s, err := c.Open(context.Background(), d, domain.Endpoint{Kind: "sim"}, domain.Credentials{})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	a, b := open(), open()
	a.Close()
	a.Close()
	if len(c.machines) != 1 {
		t.Fatal("active shared state evicted")
	}
	b.Execute(context.Background(), domain.Step{Command: "system-view"})
	if _, err := b.Execute(context.Background(), domain.Step{Command: "sysname KEPT"}); err != nil {
		t.Fatal(err)
	}
	if err := b.Close(); err != nil || len(c.machines) != 0 {
		t.Fatal("idle state retained", err)
	}
	a = open()
	if output, err := a.Execute(context.Background(), domain.Step{Command: "display current-configuration"}); err != nil || !strings.Contains(output, "KEPT") {
		t.Fatal("reconnect lost state", err)
	}
	a.Execute(context.Background(), domain.Step{Command: "system-view"})
	repo.fail = true
	if _, err := a.Execute(context.Background(), domain.Step{Command: "sysname DIRTY"}); err == nil {
		t.Fatal("write failure hidden")
	}
	if err := a.Close(); err == nil || len(c.machines) != 1 {
		t.Fatal("sole dirty state evicted")
	}
	repo.fail = false
	b = open()
	if output, err := b.Execute(context.Background(), domain.Step{Command: "display current-configuration"}); err != nil || !strings.Contains(output, "DIRTY") {
		t.Fatal("dirty state lost", err)
	}
	if err := b.Close(); err != nil || len(c.machines) != 0 {
		t.Fatal("recovered state not evicted", err)
	}
}
