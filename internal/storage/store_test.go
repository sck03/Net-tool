package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func key() []byte { return bytes.Repeat([]byte{17}, 32) }
func TestEncryptionBindingAndWrongKey(t *testing.T) {
	directory := t.TempDir()
	s, err := New(directory, key())
	if err != nil {
		t.Fatal(err)
	}
	secret := "UNIQUE-CLEAR-TEXT-PASSWORD"
	if err = s.Put("secret", "one", secret); err != nil {
		t.Fatal(err)
	}
	var raw []byte
	if err = s.db.QueryRow("SELECT body FROM records WHERE id='one'").Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte(secret)) {
		t.Fatal("plaintext in database")
	}
	if _, err = s.db.Exec("INSERT INTO records(kind,id,body,updated) VALUES('secret','two',?,'now')", raw); err != nil {
		t.Fatal(err)
	}
	var value string
	if err = s.Get("secret", "two", &value); err == nil {
		t.Fatal("ciphertext moved to another ID without rejection")
	}
	s.Close()
	s, err = New(directory, bytes.Repeat([]byte{18}, 32))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.Get("secret", "one", &value); err == nil {
		t.Fatal("wrong key accepted")
	}
}
func TestArchiveRoundtripTamperingAndEmptyDestination(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := domain.ID()
	value := domain.Credentials{Username: "admin", Password: "never-plaintext"}
	if err = s.Put("secret", id, value); err != nil {
		t.Fatal(err)
	}
	password := "Backup Passphrase 2026"
	data, err := s.Export(password)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(value.Password)) {
		t.Fatal("archive plaintext leak")
	}
	dst, err := New(t.TempDir(), bytes.Repeat([]byte{25}, 32))
	if err != nil {
		t.Fatal(err)
	}
	defer dst.Close()
	if err = dst.Import(data, "incorrect"); err == nil {
		t.Fatal("wrong password accepted")
	}
	bad := append([]byte{}, data...)
	bad[len(bad)-1] ^= 1
	if err = dst.Import(bad, password); err == nil {
		t.Fatal("tampered backup accepted")
	}
	if err = dst.Import(data, password); err != nil {
		t.Fatal(err)
	}
	var actual domain.Credentials
	if err = dst.Get("secret", id, &actual); err != nil || actual != value {
		t.Fatal("restore failed", err)
	}
	if err = dst.Import(data, password); err == nil {
		t.Fatal("existing data overwritten")
	}
}
func TestCrashRecoveryAndPlanClaim(t *testing.T) {
	directory := t.TempDir()
	s, err := New(directory, key())
	if err != nil {
		t.Fatal(err)
	}
	j := domain.Job{ID: domain.ID(), PlanID: domain.ID(), RequestID: domain.ID(), DeviceID: domain.ID(), Status: "applying", At: domain.Now()}
	if _, err = s.Claim(j); err != nil {
		t.Fatal(err)
	}
	id, err := s.Claim(j)
	if err != nil || id != j.ID {
		t.Fatal("claim not idempotent")
	}
	j2 := j
	j2.RequestID = domain.ID()
	if _, err = s.Claim(j2); err == nil {
		t.Fatal("same plan claimed twice")
	}
	s.Close()
	s, err = New(directory, key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var recovered domain.Job
	if err = s.Get("job", j.ID, &recovered); err != nil {
		t.Fatal(err)
	}
	if recovered.Status != "recovery_required" || recovered.Applied != "unknown" || recovered.FinishedAt == "" {
		t.Fatalf("unsafe recovery: %+v", recovered)
	}
}
func TestInstanceLockAndSchemaForwardGuard(t *testing.T) {
	directory := t.TempDir()
	s, err := New(directory, key())
	if err != nil {
		t.Fatal(err)
	}
	if second, err := New(directory, key()); err == nil {
		second.Close()
		t.Fatal("parallel instance opened")
	}
	if _, err = s.db.Exec("PRAGMA user_version=99"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if second, err := New(directory, key()); err == nil {
		second.Close()
		t.Fatal("newer schema accepted")
	}
}
func TestNoSecretInWALOrDatabase(t *testing.T) {
	directory := t.TempDir()
	s, err := New(directory, key())
	if err != nil {
		t.Fatal(err)
	}
	secret := strings.Repeat("sensitive-value-", 20)
	defer s.Close()
	id := domain.ID()
	if err = putSnapshotFixture(s, domain.Snapshot{ID: id, DeviceID: domain.ID(), Raw: secret}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"metadata.db", "metadata.db-wal"} {
		b, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(b, []byte(secret)) {
			t.Fatal("secret present in " + name)
		}
	}
}
func TestUnknownRecordAndCorruptionNotTreatedAsEmpty(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := domain.ID()
	if err = s.Put("device", id, domain.Device{ID: id, Name: "a"}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE records SET body=x'000102'"); err != nil {
		t.Fatal(err)
	}
	var device domain.Device
	if err := s.Get("device", id, &device); err == nil {
		t.Fatal("corruption ignored")
	}
	if page, err := s.Devices("", 100); err != nil || len(page.Items) != 1 {
		t.Fatal("inventory decoded the unused device body", page, err)
	}
}
