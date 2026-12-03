package storage

import (
	"networkworkbench/internal/domain"
	"testing"
)

func TestPlanCredentialTransactionRollsBackOnPlanFailure(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c := domain.Credentials{Username: "operator", Password: "Fixture-password-2026"}
	p := domain.Plan{ID: domain.ID(), Kind: "change", Intent: domain.Intent{SSH: &domain.SSHIntent{Username: c.Username, SecretRef: domain.ID()}}}
	if _, err := s.db.Exec(`CREATE TEMP TRIGGER reject_plan BEFORE INSERT ON records WHEN NEW.kind='plan' BEGIN SELECT RAISE(ABORT, 'fixture plan write failed'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.SavePlan(p, &c); err == nil {
		t.Fatal("injected failure accepted")
	}
	var records, references int
	if err := s.db.QueryRow("SELECT count(*) FROM records").Scan(&records); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow("SELECT count(*) FROM record_refs").Scan(&references); err != nil {
		t.Fatal(err)
	}
	if records != 0 || references != 0 {
		t.Fatal("failed plan left credential or references", records, references)
	}
	if _, err := s.db.Exec("DROP TRIGGER reject_plan"); err != nil {
		t.Fatal(err)
	}
	if err := s.SavePlan(p, &c); err != nil {
		t.Fatal(err)
	}
	var stored domain.Credentials
	if err := s.Get("secret", p.Intent.SSH.SecretRef, &stored); err != nil || stored != c {
		t.Fatal(stored, err)
	}
}
