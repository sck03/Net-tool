package application_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"networkworkbench/internal/domain"
)

func TestTerminalCapacityIsSharedAndReleased(t *testing.T) {
	f := setup(t, "comware5")
	devices := make([]domain.Device, domain.MaxTerminalSessions+4)
	for i := range devices {
		d, err := f.s.SaveDevice(domain.Device{Name: fmt.Sprintf("Terminal%d", i), Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID())
		if err != nil {
			t.Fatal(err)
		}
		devices[i] = d
	}
	var wg sync.WaitGroup
	results := make(chan domain.TerminalInfo, len(devices))
	errors := make(chan error, len(devices))
	for _, d := range devices {
		wg.Go(func() {
			info, err := f.s.OpenTerminal(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil)
			if err != nil {
				errors <- err
			} else {
				results <- info
			}
		})
	}
	wg.Wait()
	close(results)
	close(errors)
	if len(results) != domain.MaxTerminalSessions {
		t.Fatalf("opened %d terminals", len(results))
	}
	for err := range errors {
		if !strings.Contains(err.Error(), "最多同时保留") {
			t.Fatal(err)
		}
	}
	// Reject before taking over an existing automatic connection.
	if _, err := f.s.OpenTerminal(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil); err == nil {
		t.Fatal("capacity bypassed")
	}
	if _, err := f.s.Collect(context.Background(), f.d.ID); err != nil {
		t.Fatal("rejected terminal destroyed automatic connection", err)
	}
	first := <-results
	if err := f.s.CloseTerminal(first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.OpenTerminal(context.Background(), f.d.ID, "missing", domain.Credentials{}, 100, 30, nil); err == nil {
		t.Fatal("invalid endpoint accepted")
	}
	if _, err := f.s.OpenTerminal(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil); err != nil {
		t.Fatal("closed/failed terminal leaked capacity", err)
	}
}
