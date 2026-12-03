package application_test

import (
	"context"
	"networkworkbench/internal/domain"
	"testing"
)

func TestResetRejectsAllMixedChanges(t *testing.T) {
	f := setup(t, "comware7")
	for _, intent := range []domain.Intent{
		{Sysname: ptr("")}, {VLANs: []domain.VLANChange{{ID: 10}}},
		{Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet0/1"}}},
		{Routes: []domain.RouteChange{{Route: domain.Route{Prefix: "0.0.0.0/0", NextHop: "192.0.2.1"}}}},
		{SSH: &domain.SSHIntent{Username: "operator"}},
	} {
		if _, err := f.s.CreatePlan(f.d.ID, f.snap.ID, intent, "reset", nil); err == nil {
			t.Fatal("mixed reset intent accepted", intent)
		}
	}
	stats, err := f.db.StorageStats(context.Background())
	if err != nil || stats.Records["plan"] != 0 {
		t.Fatal("invalid reset stored a plan", stats, err)
	}
}

func TestBootstrapPlanValidatesBeforeStoringCredential(t *testing.T) {
	f := setup(t, "comware7")
	intent := domain.Intent{Interfaces: []domain.InterfaceChange{{Name: "GigabitEthernet0/1", IPv4: ptr("192.0.2.25/24")}}, SSH: &domain.SSHIntent{Username: "operator", Verification: domain.SSHVerification{Host: "192.0.2.25", Port: 22, Fingerprint: "SIMULATOR"}}}
	for _, c := range []domain.Credentials{
		{Username: "operator", Password: "short"},
		{Username: "other", Password: "Fixture-password-2026"},
		{Username: "operator", Password: "Fixture\u00a0password-2026"},
	} {
		if _, err := f.s.CreatePlan(f.d.ID, f.snap.ID, intent, "change", &c); err == nil {
			t.Fatal("invalid bootstrap accepted")
		}
	}
	c := domain.Credentials{Username: "operator", Password: "Fixture-password-2026"}
	invalid := intent
	invalid.Sysname = ptr("bad hostname")
	if _, err := f.s.CreatePlan(f.d.ID, f.snap.ID, invalid, "change", &c); err == nil {
		t.Fatal("invalid plan accepted")
	}
	stats, err := f.db.StorageStats(context.Background())
	if err != nil || stats.Records["secret"] != 0 || stats.Records["plan"] != 0 {
		t.Fatal("rejected preview wrote records", stats, err)
	}
	p, err := f.s.CreatePlan(f.d.ID, f.snap.ID, intent, "change", &c)
	if err != nil {
		t.Fatal(err)
	}
	if intent.SSH.SecretRef != "" || p.Intent.SSH.SecretRef == "" {
		t.Fatal("plan secret reference mutated request or was lost")
	}
	var stored domain.Credentials
	if err := f.db.Get("secret", p.Intent.SSH.SecretRef, &stored); err != nil || stored != c {
		t.Fatal("accepted plan lost credential", err)
	}
}
