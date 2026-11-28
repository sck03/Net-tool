package application_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/adapters/discovery"
	"networkworkbench/internal/adapters/readonly"
	"networkworkbench/internal/adapters/simulator"
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
)

// Test only: map a physical inventory endpoint to a local synthetic device.
// The application still sees an SSH channel, so simulation write capabilities
// must remain disabled after automatic detection.
type discoveredFixture struct {
	connector ports.Connector
	platform  string
}

func (f discoveredFixture) Open(ctx context.Context, d domain.Device, e domain.Endpoint, c domain.Credentials) (ports.Session, error) {
	d.Platform = f.platform
	e.Kind = "sim"
	return f.connector.Open(ctx, d, e, domain.Credentials{})
}

func TestAutomaticDiscoverySelectsDriverAndPersistsFullVersion(t *testing.T) {
	for _, family := range commands.Families() {
		t.Run(family.ID, func(t *testing.T) {
			db, err := storage.New(t.TempDir(), []byte(strings.Repeat("k", 32)))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			drivers := map[string]ports.Driver{}
			for _, f := range commands.Families() {
				if f.ReadOnly {
					drivers[f.ID] = readonly.Driver{Platform: f.ID}
				} else {
					drivers[f.ID] = comware.Driver{Platform: f.ID}
				}
			}
			s := application.New(db, storage.Secrets{Store: db}, discoveredFixture{simulator.New(db), family.ID}, drivers, application.WithPlatformDetector(discovery.Detector{}))
			defer s.Close()
			d, err := s.SaveDevice(domain.Device{Name: "Auto", Platform: domain.AutoPlatform, Endpoints: []domain.Endpoint{{Kind: "ssh", Host: "192.0.2.1", Port: 22}}}, domain.ID())
			if err != nil {
				t.Fatal(err)
			}
			if queries, err := s.ReadCommands(d.ID); err != nil || len(queries) != 0 {
				t.Fatal("undetected platform inherited queries", queries, err)
			}
			snap, err := s.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{Username: "fixture", Password: "fixture-password"})
			if err != nil || snap.Identity.OS != family.ID || snap.Identity.Software == "" {
				t.Fatalf("discovery: %+v %v", snap.Identity, err)
			}
			saved, err := s.Device(d.ID)
			if err != nil || saved.Platform != domain.AutoPlatform || saved.Identity == nil || *saved.Identity != snap.Identity {
				t.Fatalf("version or auto preference lost: %+v %v", saved, err)
			}
			queries, err := s.ReadCommands(d.ID)
			if err != nil || !slices.Equal(queries, commands.Queries(family.ID)) {
				t.Fatal("wrong discovered query family", queries, err)
			}
			infos, err := s.Sessions()
			if err != nil || len(infos) != 1 || !infos[0].Connected {
				t.Fatal("missing live session", infos, err)
			}
			for _, cap := range infos[0].Capabilities {
				if cap.Enabled && !strings.HasSuffix(string(cap.ID), ".read") {
					t.Fatal("auto detection enabled uncertified writes", cap)
				}
			}
			if _, err := s.SaveDevice(domain.Device{Name: "Invalid Auto Simulation", Platform: domain.AutoPlatform, Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID()); err == nil {
				t.Fatal("automatic simulation has no scenario definition")
			}
		})
	}
}

func TestManualFamilyMismatchStopsCollection(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	s := application.New(f.db, storage.Secrets{Store: f.db}, discoveredFixture{f.sim, "comware5"}, map[string]ports.Driver{"comware7": comware.Driver{Platform: "comware7"}})
	defer s.Close()
	d, err := s.SaveDevice(domain.Device{Name: "Manual mismatch", Platform: "comware7", Endpoints: []domain.Endpoint{{Kind: "ssh", Host: "192.0.2.2", Port: 22}}}, domain.ID())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{Username: "fixture", Password: "fixture-password"}); err == nil {
		t.Fatal("manual selection bypassed actual version")
	}
	infos, err := s.Sessions()
	if err != nil {
		t.Fatal(err)
	}
	for _, info := range infos {
		if info.Connected {
			t.Fatal("mismatch left a live session")
		}
	}
}
