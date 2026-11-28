package application

import (
	"context"
	"errors"
	"testing"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/transport"
)

type takeoverRepository struct {
	ports.Repository
	ports.CredentialRepository
	fail bool
}

func (r *takeoverRepository) SaveDeviceCredentials(d domain.Device, id string, c domain.Credentials) error {
	if r.fail {
		return errors.New("injected settings failure")
	}
	return r.CredentialRepository.SaveDeviceCredentials(d, id, c)
}

type takeoverLease struct{ closed bool }

func (l *takeoverLease) Execute(context.Context, domain.Step) (string, error) { return "", nil }
func (l *takeoverLease) Close() error                                         { l.closed = true; return nil }

type takeoverConnector struct {
	transport.Connector
	previous *takeoverLease
	opened   bool
}

func (c *takeoverConnector) Open(context.Context, domain.Device, domain.Endpoint, domain.Credentials) (ports.Session, error) {
	panic("unexpected connect")
}
func (c *takeoverConnector) OpenTerminal(context.Context, domain.Device, domain.Endpoint, domain.Credentials, int, int) (ports.InteractiveSession, error) {
	if !c.previous.closed {
		panic("old stream was shared")
	}
	c.opened = true
	return nil, errors.New("injected network failure after takeover")
}

func TestTerminalTakeoverValidatesAndPersistsBeforeDisconnect(t *testing.T) {
	for _, failure := range []string{"credentials", "private-key", "fingerprint", "capacity", "storage", "network"} {
		t.Run(failure, func(t *testing.T) {
			s, db := regressionService(t)
			d, err := s.SaveDevice(domain.Device{Name: "SSH", Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "ssh", Host: "192.0.2.1", Port: 22}}}, domain.ID())
			if err != nil {
				t.Fatal(err)
			}
			old := &takeoverLease{}
			s.live[d.ID] = &live{session: old}
			connector := &takeoverConnector{previous: old}
			s.connector = connector
			s.repo = &takeoverRepository{Repository: db, CredentialRepository: db, fail: failure == "storage"}
			credentials := domain.Credentials{Username: "operator", Password: "fixture-password"}
			settings := &domain.SSHConnectionSettings{Fingerprint: "SHA256:fixture", SaveCredentials: true}
			switch failure {
			case "credentials":
				credentials.Password = ""
			case "private-key":
				credentials.Password, credentials.PrivateKey = "", "invalid-key"
			case "fingerprint":
				settings.Fingerprint = ""
			case "capacity":
				s.terminalSlots = domain.MaxTerminalSessions
			}
			_, err = s.OpenTerminal(context.Background(), d.ID, d.Endpoints[0].ID, credentials, 100, 30, settings)
			if err == nil {
				t.Fatal("expected rejection")
			}
			if old.closed != (failure == "network") || connector.opened != (failure == "network") {
				t.Fatal("validation failure destroyed connection or skipped takeover")
			}
			if failure != "network" && s.live[d.ID] == nil {
				t.Fatal("old lease lost")
			}
			wantSlots := 0
			if failure == "capacity" {
				wantSlots = domain.MaxTerminalSessions
			}
			if s.terminalSlots != wantSlots || len(s.gates) != 0 {
				t.Fatal("reservation leaked")
			}
			stored, err := s.Device(d.ID)
			if err != nil {
				t.Fatal(err)
			}
			if (stored.Endpoints[0].CredentialRef != "") != (failure == "network") {
				t.Fatal("settings committed before preflight, or lost after takeover")
			}
		})
	}
}
