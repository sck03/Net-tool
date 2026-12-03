package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

type budgetConnector struct {
	ports.Connector
	started chan struct{}
	resume  chan struct{}
}

func (c *budgetConnector) Open(ctx context.Context, d domain.Device, e domain.Endpoint, credentials domain.Credentials) (ports.Session, error) {
	if d.Name == "FailOpen" {
		return nil, errors.New("injected open failure")
	}
	c.started <- struct{}{}
	select {
	case <-c.resume:
		return c.Connector.Open(ctx, d, e, credentials)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestAutomaticConnectionCapacityIncludesPendingAndReleases(t *testing.T) {
	s, _ := regressionService(t)
	connector := &budgetConnector{s.connector, make(chan struct{}, domain.MaxConnections*2), make(chan struct{})}
	s.connector = connector
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	devices := make([]domain.Device, domain.MaxConnections+4)
	for i := range devices {
		d, err := s.SaveDevice(domain.Device{Name: fmt.Sprintf("Budget%d", i), Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID())
		if err != nil {
			t.Fatal(err)
		}
		devices[i] = d
	}
	var wg sync.WaitGroup
	rejected := make(chan error, len(devices))
	accepted := make(chan domain.Snapshot, len(devices))
	for _, d := range devices {
		wg.Go(func() {
			snap, err := s.Connect(ctx, d.ID, d.Endpoints[0].ID, domain.Credentials{})
			if err != nil {
				rejected <- err
			} else {
				accepted <- snap
			}
		})
	}
	for range domain.MaxConnections {
		select {
		case <-connector.started:
		case <-ctx.Done():
			t.Fatal("pending opens did not start")
		}
	}
	for range 4 {
		select {
		case err := <-rejected:
			if !strings.Contains(err.Error(), "最多同时保留") {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal("pending opens bypassed the budget")
		}
	}
	close(connector.resume)
	wg.Wait()
	if len(accepted) != domain.MaxConnections || s.connecting != 0 {
		t.Fatal("live/pending reservation mismatch")
	}
	snap := <-accepted
	if _, err := s.Collect(ctx, snap.DeviceID); err != nil {
		t.Fatal("rejection destroyed an existing lease", err)
	}
	if err := s.Disconnect(snap.DeviceID); err != nil {
		t.Fatal(err)
	}
	failure, err := s.SaveDevice(domain.Device{Name: "FailOpen", Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Connect(ctx, failure.ID, failure.Endpoints[0].ID, domain.Credentials{}); err == nil || s.connecting != 0 {
		t.Fatal("failed open leaked capacity")
	}
	d, _ := s.Device(snap.DeviceID)
	if _, err := s.Connect(ctx, d.ID, d.Endpoints[0].ID, domain.Credentials{}); err != nil {
		t.Fatal("disconnect did not release capacity", err)
	}
	// Dead transports are reclaimed even without a Sessions refresh.
	s.live[d.ID].session.Close()
	if _, err := s.Connect(ctx, d.ID, d.Endpoints[0].ID, domain.Credentials{}); err != nil {
		t.Fatal("dead lease retained capacity", err)
	}
}

type planningRepository struct{ ports.Repository }

func (r planningRepository) Get(kind, id string, value any) error {
	if kind == "snapshot" {
		return errors.New("planning decoded original text")
	}
	return r.Repository.Get(kind, id, value)
}
func (planningRepository) SnapshotSource(string, string) (string, error) {
	return "", errors.New("planning read original text")
}

func TestPlansUseStructuredSnapshotAndPreserveUnsavedWarning(t *testing.T) {
	s, db := regressionService(t)
	s.repo = planningRepository{db}
	d, err := s.SaveDevice(domain.Device{Name: "Planning", Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID())
	if err != nil {
		t.Fatal(err)
	}
	snap, err := s.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	snap.Main.Raw, snap.Main.Status = "different saved configuration", "complete"
	if err := db.ArchiveSnapshot(snap, d, nil); err != nil {
		t.Fatal(err)
	}
	name := "Changed"
	p, err := s.CreatePlan(d.ID, snap.ID, domain.Intent{Sysname: &name}, "change", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(p.Warnings, " "), "其他未保存") {
		t.Fatal("unsaved warning lost")
	}
	if _, err := s.CreatePlan(d.ID, snap.ID, domain.Intent{}, "reset", nil); err != nil {
		t.Fatal(err)
	}
}

func TestTerminalCapacityReplacesOwnEndedTranscript(t *testing.T) {
	s, _ := regressionService(t)
	var target domain.Device
	var oldID string
	for i := range domain.MaxTerminalSessions {
		d, err := s.SaveDevice(domain.Device{Name: fmt.Sprintf("TerminalBudget%d", i), Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID())
		if err != nil {
			t.Fatal(err)
		}
		info, err := s.OpenTerminal(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			target, oldID = d, info.ID
		}
	}
	s.manual[target.ID].session.Close()
	deadline := time.Now().Add(2 * time.Second)
	for {
		s.mu.Lock()
		_, busy := s.gates[target.ID]
		s.mu.Unlock()
		if !busy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("ended stream did not release device gate")
		}
		time.Sleep(time.Millisecond)
	}
	info, err := s.OpenTerminal(context.Background(), target.ID, target.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil)
	if err != nil || info.ID == oldID {
		t.Fatal("ended transcript blocked replacement", err)
	}
	s.mu.Lock()
	slots := s.terminalSlots
	s.mu.Unlock()
	if slots != domain.MaxTerminalSessions {
		t.Fatal("replacement leaked or lost a slot")
	}
}
