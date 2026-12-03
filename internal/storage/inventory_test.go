package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"networkworkbench/internal/domain"
)

func inventoryFixture() domain.Device {
	return domain.Device{ID: domain.ID(), Name: "Fixture", Platform: "comware5", CreatedAt: domain.Now(), Endpoints: []domain.Endpoint{{ID: domain.ID(), Kind: "ssh", Host: "2001:db8::1", Port: 22}}}
}

func TestInventoryDeletionRollsBackAllState(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d := inventoryFixture()
	if _, err := s.CreateDevice(d); err != nil {
		t.Fatal(err)
	}
	if err := s.Put("sim", d.ID, struct{}{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("CREATE TRIGGER refuse_sim_delete BEFORE DELETE ON records WHEN OLD.kind='sim' BEGIN SELECT RAISE(ABORT,'injected delete failure'); END"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteDevice(d.ID); err == nil {
		t.Fatal("injected failure ignored")
	}
	for _, kind := range []string{"device", "sim"} {
		var value any
		if err := s.Get(kind, d.ID, &value); err != nil {
			t.Fatalf("partial deletion: %s %v", kind, err)
		}
	}
	other := d
	other.ID = domain.ID()
	if _, err := s.CreateDevice(other); err == nil {
		t.Fatal("rollback lost endpoint ownership")
	}
	if _, err := s.db.Exec("DROP TRIGGER refuse_sim_delete"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteDevice(d.ID); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"device", "sim"} {
		var value any
		if err := s.Get(kind, d.ID, &value); !errors.Is(err, ErrNotFound) {
			t.Fatalf("deletion incomplete: %s %v", kind, err)
		}
	}
	if _, err := s.CreateDevice(d); err == nil {
		t.Fatal("deleted creation claim was reusable")
	}
	if _, err := s.CreateDevice(other); err != nil {
		t.Fatal("endpoint not released", err)
	}
	if err := s.DeleteDevice(d.ID); err != nil {
		t.Fatal("repeated delete failed", err)
	}
}

func TestInventoryBackupRekeysOwnershipAndKeepsCreationClaims(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d := inventoryFixture()
	if _, err := s.CreateDevice(d); err != nil {
		t.Fatal(err)
	}
	deleted := inventoryFixture()
	deleted.Endpoints[0].Port = 2222
	if _, err := s.CreateDevice(deleted); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteDevice(deleted.ID); err != nil {
		t.Fatal(err)
	}
	var before []byte
	if err := s.db.QueryRow("SELECT endpoint FROM endpoint_owners").Scan(&before); err != nil {
		t.Fatal(err)
	}
	archive, err := s.Export("Inventory backup passphrase")
	if err != nil {
		t.Fatal(err)
	}
	restored, err := New(t.TempDir(), bytes.Repeat([]byte{42}, 32))
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err := restored.Import(archive, "Inventory backup passphrase"); err != nil {
		t.Fatal(err)
	}
	page, err := restored.Devices("", 100)
	if err != nil || len(page.Items) != 1 || page.Items[0] != d.Summary() {
		t.Fatal("restore did not rebuild device summary", page, err)
	}
	var encrypted []byte
	if err := restored.db.QueryRow("SELECT summary FROM records WHERE kind='device' AND id=?", d.ID).Scan(&encrypted); err != nil || bytes.Contains(encrypted, []byte(d.Name)) {
		t.Fatal("summary missing or contains plaintext device name", err)
	}
	var after []byte
	if err := restored.db.QueryRow("SELECT endpoint FROM endpoint_owners").Scan(&after); err != nil || bytes.Equal(before, after) {
		t.Fatalf("endpoint index not re-keyed: %v", err)
	}
	if got, err := restored.CreateDevice(d); err != nil || got.ID != d.ID {
		t.Fatal("restore lost accepted request", err)
	}
	if _, err := restored.CreateDevice(deleted); err == nil {
		t.Fatal("restore lost deletion claim")
	}
	duplicate := d
	duplicate.ID = domain.ID()
	duplicate.Endpoints = append([]domain.Endpoint(nil), d.Endpoints...)
	duplicate.Endpoints[0].Host = "2001:0db8::1"
	if _, err := restored.CreateDevice(duplicate); err == nil {
		t.Fatal("restore lost endpoint ownership")
	}
	// Credentials and snapshot identity writes must obey the same index transaction.
	ref := domain.ID()
	if err := restored.SaveDeviceCredentials(duplicate, ref, domain.Credentials{Username: "test", Password: "fixture"}); err == nil {
		t.Fatal("credentials bypassed ownership")
	}
	var credential domain.Credentials
	if err := restored.Get("secret", ref, &credential); !errors.Is(err, ErrNotFound) {
		t.Fatal("credential transaction partly committed", err)
	}
}

func TestInventoryRestoreRejectsConflictingEndpointsAtomically(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var records []backupRecord
	for range 2 {
		d := inventoryFixture()
		body, _ := json.Marshal(d)
		records = append(records, backupRecord{Kind: "device", ID: d.ID, Updated: domain.Now(), Body: body})
	}
	plain, _ := json.Marshal(records)
	archive, err := sealBackup(plain, "Conflicting endpoint passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Import(archive, "Conflicting endpoint passphrase"); err == nil {
		t.Fatal("conflicting restore accepted")
	}
	for _, table := range []string{"records", "endpoint_owners"} {
		var count int
		if err := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("partial restore %s: %d %v", table, count, err)
		}
	}
}

func TestStorageStatsLeavesWriterAvailable(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	tx, err := s.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	result := make(chan error, 1)
	go func() { _, err := s.StorageStats(context.Background()); result <- err }()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("statistics waited for writer connection")
	}
}

// Interrupting a statement retires modernc's physical connection. The next
// writer must still enforce cascading ownership cleanup and contention limits.
func TestCancelledWriterKeepsConnectionSettingsAndEndpointCleanup(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "data # 测试 %"), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d := inventoryFixture()
	if _, err := s.CreateDevice(d); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = s.db.ExecContext(ctx, "WITH RECURSIVE x(a) AS (VALUES(1) UNION ALL SELECT a+1 FROM x WHERE a<100000000) SELECT sum(a) FROM x")
	if err == nil || ctx.Err() == nil {
		t.Fatalf("query was not interrupted: %v", err)
	}
	for pragma, want := range map[string]int{"foreign_keys": 1, "busy_timeout": 5000, "synchronous": 2} {
		var got int
		if err := s.db.QueryRow("PRAGMA " + pragma).Scan(&got); err != nil || got != want {
			t.Fatalf("%s=%d, want %d: %v", pragma, got, want, err)
		}
	}
	var stored domain.Device
	if err := s.Get("device", d.ID, &stored); err != nil {
		t.Fatal("reader did not open the same escaped path", err)
	}
	if err := s.DeleteDevice(d.ID); err != nil {
		t.Fatal(err)
	}
	d.ID = domain.ID()
	if _, err := s.CreateDevice(d); err != nil {
		t.Fatal("deleted endpoint still owned after reconnect", err)
	}
}
