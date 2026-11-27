package application

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/adapters/simulator"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/session/cli"
	"networkworkbench/internal/storage"
)

func regressionService(t *testing.T) (*Service, *storage.Store) {
	t.Helper()
	db, err := storage.New(t.TempDir(), []byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	s := New(db, storage.Secrets{Store: db}, simulator.New(db), map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}, "comware7": comware.Driver{Platform: "comware7"}})
	t.Cleanup(func() { s.Close(); db.Close() })
	return s, db
}

func TestConnectionCredentialsReuseAndExclusiveAuthentication(t *testing.T) {
	s, db := regressionService(t)
	d, err := s.SaveDevice(domain.Device{Name: "SSH", Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "ssh", Host: "192.0.2.1", Port: 22}}})
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Credentials{Username: "operator", Password: "fixture-password"}
	d, err = s.SaveConnection(d.ID, d.Endpoints[0].ID, "SHA256:fixture", false, &c)
	if err != nil {
		t.Fatal(err)
	}
	ref := d.Endpoints[0].CredentialRef
	for _, invalid := range []domain.Credentials{{}, {Username: "operator"}, {Username: "operator", Password: "password", PrivateKey: "hidden-key"}} {
		if _, err := s.StoreCredentials(invalid); err == nil {
			t.Fatal("invalid secret stored")
		}
		if _, err := s.SaveConnection(d.ID, d.Endpoints[0].ID, "SHA256:fixture", false, &invalid); err == nil {
			t.Fatal("invalid credential replaced saved reference")
		}
	}
	d, err = s.SaveConnection(d.ID, d.Endpoints[0].ID, "SHA256:fixture", true, nil)
	if err != nil || d.Endpoints[0].CredentialRef != ref {
		t.Fatalf("reuse replaced reference: %+v %v", d, err)
	}
	_, resolved, err := s.resolveConnection(d, d.Endpoints[0].ID, domain.Credentials{})
	if err != nil || resolved != c {
		t.Fatalf("reuse lost secret: %+v %v", resolved, err)
	}
	var saved domain.Credentials
	if err := db.Get("secret", ref, &saved); err != nil || saved != c {
		t.Fatal("saved credential changed", err)
	}
}

func TestClosedTransportInvalidatesLeaseAndAllowsReconnect(t *testing.T) {
	s, _ := regressionService(t)
	d, err := s.SaveDevice(domain.Device{Name: "Simulation", Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "sim"}}})
	if err != nil {
		t.Fatal(err)
	}
	local, remote := net.Pipe()
	session := cli.New(local)
	defer session.Close()
	s.live[d.ID] = &live{session: session, endpoint: d.Endpoints[0], driver: comware.Driver{Platform: "comware5"}, latest: "old-snapshot", id: "old-lease"}
	remote.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := session.Execute(ctx, domain.Step{Command: "display version"}); err == nil {
		t.Fatal("closed transport accepted query")
	}
	deadline := time.Now().Add(time.Second)
	for !session.Closed() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	infos, err := s.Sessions()
	if err != nil || len(infos) != 1 || infos[0].Connected || infos[0].LatestSnapshotID != "" {
		t.Fatalf("stale lease: %+v %v", infos, err)
	}
	if _, err := s.CreatePlan(d.ID, "old-snapshot", domain.Intent{}, "change"); err == nil {
		t.Fatal("closed session authorizes plan")
	}
	if _, err := s.Connect(ctx, d.ID, d.Endpoints[0].ID, domain.Credentials{}); err != nil {
		t.Fatal("reconnect still blocked", err)
	}
}

func TestExistingSimulatorPlatformCannotBeChanged(t *testing.T) {
	s, _ := regressionService(t)
	d, err := s.SaveDevice(domain.Device{Name: "Simulation", Platform: "comware5", Endpoints: []domain.Endpoint{{Kind: "sim"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Disconnect(d.ID); err != nil {
		t.Fatal(err)
	}
	d.Platform = "comware7"
	if _, err := s.SaveDevice(d); err == nil {
		t.Fatal("changed platform of persisted simulator")
	}
	if _, err := s.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{}); err != nil {
		t.Fatal("original scenario no longer reconnects", err)
	}
}
