package storage

import (
	"context"
	"encoding/json"
	"networkworkbench/internal/domain"
	"testing"
)

func TestDeviceReferencesFollowUpdateAndRollback(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	secret := domain.ID()
	if err := s.Put("secret", secret, domain.Credentials{Password: "fixture"}); err != nil {
		t.Fatal(err)
	}
	d := domain.Device{ID: domain.ID(), Endpoints: []domain.Endpoint{{CredentialRef: secret}}}
	if err := s.Put("device", d.ID, d); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE records SET updated='2000-01-01T00:00:00.000000000Z'"); err != nil {
		t.Fatal(err)
	}
	preview, err := s.PreviewMaintenance(context.Background(), nil, nil)
	if err != nil || preview.Candidates["secret"] != 0 {
		t.Fatal("referenced secret selected", preview, err)
	}
	if _, err := s.db.Exec("CREATE TRIGGER reject_reference BEFORE DELETE ON record_refs BEGIN SELECT RAISE(ABORT,'fixture'); END"); err != nil {
		t.Fatal(err)
	}
	d.Endpoints = nil
	if err := s.Put("device", d.ID, d); err == nil {
		t.Fatal("partial owner/index update accepted")
	}
	var old domain.Device
	if err := s.Get("device", d.ID, &old); err != nil || len(old.Endpoints) != 1 {
		t.Fatal("owner escaped rollback", err)
	}
	if _, err := s.db.Exec("DROP TRIGGER reject_reference"); err != nil {
		t.Fatal(err)
	}
	if err := s.Put("device", d.ID, d); err != nil {
		t.Fatal(err)
	}
	preview, err = s.PreviewMaintenance(context.Background(), nil, nil)
	if err != nil || preview.Candidates["secret"] != 1 {
		t.Fatal("stale credential reference retained", preview, err)
	}
}

func TestBackupDeviceValidationRejectsAmbiguousEndpoints(t *testing.T) {
	d := domain.Device{ID: domain.ID(), Name: "fixture", Platform: "comware5", Endpoints: []domain.Endpoint{
		{ID: "same", Kind: "ssh", Host: "192.0.2.1", Port: 22}, {ID: "same", Kind: "ssh", Host: "192.0.2.2", Port: 22},
	}}
	body, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateBackupRecord(backupRecord{Kind: "device", ID: d.ID, Body: body, Updated: domain.Now()}); err == nil {
		t.Fatal("ambiguous backup accepted")
	}
}
