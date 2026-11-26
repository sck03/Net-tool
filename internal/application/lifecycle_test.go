package application_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
)

type closingConnector struct {
	ports.Connector
	entered   chan struct{}
	release   chan struct{}
	closed    atomic.Int32
	blockOpen bool
}

func (c *closingConnector) Open(ctx context.Context, d domain.Device, e domain.Endpoint, cred domain.Credentials) (ports.Session, error) {
	if c.blockOpen {
		close(c.entered)
		<-ctx.Done()
		<-c.release
		return nil, ctx.Err()
	}
	s, err := c.Connector.Open(ctx, d, e, cred)
	return &closingSession{Session: s, owner: c}, err
}

type closingSession struct {
	ports.Session
	owner *closingConnector
}

func (s *closingSession) Execute(ctx context.Context, step domain.Step) (string, error) {
	if s.owner.entered != nil {
		close(s.owner.entered)
		<-ctx.Done()
		<-s.owner.release
		return "", ctx.Err()
	}
	return s.Session.Execute(ctx, step)
}
func (s *closingSession) Close() error {
	s.owner.closed.Add(1)
	return s.Session.Close()
}
func TestCloseCancelsAndWaitsForForegroundOperations(t *testing.T) {
	for _, operation := range []string{"connect", "collect", "terminal"} {
		t.Run(operation, func(t *testing.T) {
			f := setup(t, "comware5")
			f.s.Close()
			c := &closingConnector{Connector: f.sim, release: make(chan struct{})}
			s := application.New(f.db, storage.Secrets{Store: f.db}, c, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
			if operation != "connect" {
				if _, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}); err != nil {
					t.Fatal(err)
				}
			}
			c.entered = make(chan struct{})
			c.blockOpen = operation == "connect"
			done := make(chan error, 1)
			go func() {
				var err error
				switch operation {
				case "connect":
					_, err = s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
				case "collect":
					_, err = s.Collect(context.Background(), f.d.ID)
				case "terminal":
					_, err = s.RunQuery(context.Background(), f.d.ID, "display version")
				}
				done <- err
			}()
			select {
			case <-c.entered:
			case <-time.After(3 * time.Second):
				t.Fatal("operation did not start")
			}
			closed := make(chan struct{})
			go func() { s.Close(); close(closed) }()
			select {
			case <-closed:
				t.Fatal("Close returned before operation drained")
			case <-time.After(30 * time.Millisecond):
			}
			close(c.release)
			select {
			case <-closed:
			case <-time.After(3 * time.Second):
				t.Fatal("Close did not cancel operation")
			}
			if err := <-done; err == nil {
				t.Fatal("operation succeeded during shutdown")
			}
			s.Close()
			wantClosed := int32(1)
			if operation == "connect" {
				wantClosed = 0
			}
			if c.closed.Load() != wantClosed {
				t.Fatal("session was not closed exactly once")
			}
			if _, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}); err == nil {
				t.Fatal("new operation admitted after shutdown")
			}
		})
	}
}
