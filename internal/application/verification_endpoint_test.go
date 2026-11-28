package application_test

import (
	"context"
	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
	"testing"
)

type verificationConnector struct {
	ports.Connector
	endpoint chan domain.Endpoint
}

func (c verificationConnector) Open(ctx context.Context, d domain.Device, e domain.Endpoint, credentials domain.Credentials) (ports.Session, error) {
	if e.Host != "" {
		c.endpoint <- e
	}
	return c.Connector.Open(ctx, d, e, credentials)
}
func TestBootstrapVerificationUsesRequestedConnectionPolicy(t *testing.T) {
	f := setup(t, "comware7")
	f.s.Close()
	captured := make(chan domain.Endpoint, 1)
	s := application.New(f.db, storage.Secrets{Store: f.db}, verificationConnector{f.sim, captured}, map[string]ports.Driver{"comware7": comware.Driver{Platform: "comware7"}})
	defer s.Close()
	snap, err := s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	secret, err := s.StoreCredentials(domain.Credentials{Username: "operator", Password: "Fixture-password-2026"})
	if err != nil {
		t.Fatal(err)
	}
	intent := domain.Intent{Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet0/1", IPv4: ptr("192.0.2.12/24")}}, SSH: &domain.SSHIntent{
		Username: "operator", SecretRef: secret, Verification: domain.SSHVerification{Host: "192.0.2.12", Port: 2222, Fingerprint: "SIMULATOR", LegacySSH: true},
	}}
	plan, err := s.CreatePlan(f.d.ID, snap.ID, intent, "change")
	if err != nil {
		t.Fatal(err)
	}
	j, err := s.Execute(plan.ID, plan.Digest, domain.ID(), false)
	if err != nil {
		t.Fatal(err)
	}
	j = wait(t, s, j)
	if j.Verified != "management_passed" {
		t.Fatal(j)
	}
	select {
	case e := <-captured:
		if e.Kind != "sim" || e.Host != "192.0.2.12" || e.Port != 2222 || !e.LegacySSH || e.Fingerprint != "SIMULATOR" {
			t.Fatal(e)
		}
	default:
		t.Fatal("verification session was not opened")
	}
}
