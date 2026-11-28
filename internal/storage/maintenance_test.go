package storage

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestStorageStatsTotalsAndCancellation(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d := domain.Device{ID: domain.ID(), Name: "fixture"}
	if err := s.Put("device", d.ID, d); err != nil {
		t.Fatal(err)
	}
	if err := s.Put("secret", domain.ID(), domain.Credentials{Username: "operator", Password: "fixture"}); err != nil {
		t.Fatal(err)
	}
	stats, err := s.StorageStats(context.Background())
	if err != nil || stats.Records["device"] != 1 || stats.Records["secret"] != 1 {
		t.Fatal(stats, err)
	}
	var total int64
	if err := s.readDB.QueryRow("SELECT sum(length(body)+coalesce(length(summary),0)) FROM records").Scan(&total); err != nil || total != stats.RecordBytes {
		t.Fatal(total, stats.RecordBytes, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.StorageStats(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal("ignored cancellation", err)
	}
}

func TestCredentialReferenceAndSecretCommitAtomically(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d := domain.Device{ID: domain.ID(), Name: "original"}
	if err := s.Put("device", d.ID, d); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("CREATE TRIGGER reject_device BEFORE UPDATE ON records WHEN new.kind='device' BEGIN SELECT RAISE(ABORT,'fixture failure'); END"); err != nil {
		t.Fatal(err)
	}
	ref := domain.ID()
	d.Name = "replacement"
	if err := s.SaveDeviceCredentials(d, ref, domain.Credentials{Username: "operator", Password: "password"}); err == nil {
		t.Fatal("expected injected failure")
	}
	var count int
	s.db.QueryRow("SELECT count(*) FROM records WHERE kind='secret'").Scan(&count)
	if count != 0 {
		t.Fatal("orphan secret after failed transaction")
	}
	var got domain.Device
	if err := s.Get("device", d.ID, &got); err != nil || got.Name != "original" {
		t.Fatalf("device changed: %+v %v", got, err)
	}
}

func TestMaintenanceProtectsEvidenceClaimsAndCurrentSession(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	put := func(kind, id string, v any) {
		t.Helper()
		if kind == "snapshot" {
			if err := putSnapshotFixture(s, v.(domain.Snapshot)); err != nil {
				t.Fatal(err)
			}
			return
		}
		if err := s.Put(kind, id, v); err != nil {
			t.Fatal(err)
		}
	}
	d := domain.Device{ID: domain.ID()}
	put("device", d.ID, d)
	var ids []string
	for range 26 {
		id := domain.ID()
		ids = append(ids, id)
		put("snapshot", id, domain.Snapshot{ID: id, DeviceID: d.ID, Raw: strings.Repeat("interface sample\n", 4096)})
	}
	secret, orphan, recent := domain.ID(), domain.ID(), domain.ID()
	for _, id := range []string{secret, orphan, recent} {
		put("secret", id, domain.Credentials{Username: "fixture", Password: "password"})
	}
	p := domain.Plan{ID: domain.ID(), DeviceID: d.ID, SnapshotID: ids[0], Intent: domain.Intent{SSH: &domain.SSHIntent{SecretRef: secret}}}
	put("plan", p.ID, p)
	j := domain.Job{ID: domain.ID(), PlanID: p.ID, RequestID: domain.ID(), DeviceID: d.ID, AfterSnapshotID: ids[1], FinishedAt: domain.Now()}
	j.EvidenceSnapshotIDs = []string{ids[4]}
	if _, err := s.Claim(j); err != nil {
		t.Fatal(err)
	}
	current := domain.Plan{ID: domain.ID(), SessionID: "active", SnapshotID: ids[2]}
	put("plan", current.ID, current)
	draft := domain.Plan{ID: domain.ID()}
	put("plan", draft.ID, draft)
	if _, err := s.db.Exec("UPDATE records SET updated='2000-01-01T00:00:00.000000000Z'"); err != nil {
		t.Fatal(err)
	}
	put("secret", recent, domain.Credentials{Username: "new", Password: "password"})
	before, err := s.StorageStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	preview, err := s.PreviewMaintenance(context.Background(), []string{ids[3]}, []string{"active"})
	if err != nil {
		t.Fatal(err)
	}
	after, err := s.StorageStats(context.Background())
	if err != nil || before.RecordBytes != after.RecordBytes {
		t.Fatal("preview modified storage", err)
	}
	if preview.Candidates["snapshot"] != 1 || preview.Candidates["plan"] != 1 || preview.RecordBytes == 0 {
		t.Fatal("wrong preview", preview)
	}
	result, err := s.Maintain(context.Background(), []string{ids[3]}, []string{"active"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Deleted["plan"] != 1 || result.Deleted["snapshot"] != 1 || result.Deleted["secret"] != 1 {
		t.Fatalf("wrong retention: %+v", result.Deleted)
	}
	for _, id := range []string{ids[0], ids[1], ids[2], ids[3], ids[4]} {
		var snap domain.Snapshot
		if err := s.loadSnapshotBaseline(id, &snap); err != nil {
			t.Fatal("protected evidence deleted", err)
		}
	}
	if id, err := s.ClaimedJob(j.RequestID); err != nil || id != j.ID {
		t.Fatal("idempotency claim deleted", err)
	}
	if _, err := s.Claim(domain.Job{ID: domain.ID(), PlanID: p.ID, RequestID: domain.ID()}); err == nil {
		t.Fatal("consumed plan replayed after maintenance")
	}
	if result.After.RecordBytes > 200000 {
		t.Fatalf("compression missing: %d", result.After.RecordBytes)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Maintain(ctx, nil, nil); err == nil {
		t.Fatal("maintenance ignored cancellation")
	}
}

func TestBackupRejectsRemovedReorderedAndTruncatedFrames(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for range 2 {
		if err := s.Put("secret", domain.ID(), domain.Credentials{Username: "user", Password: "secret"}); err != nil {
			t.Fatal(err)
		}
	}
	password := "Frame integrity passphrase"
	data, err := s.Export(password)
	if err != nil {
		t.Fatal(err)
	}
	a := backupHeaderSize
	b := a + 4 + int(binary.BigEndian.Uint32(data[a:a+4]))
	c := b + 4 + int(binary.BigEndian.Uint32(data[b:b+4]))
	reorder := append(bytes.Clone(data[:a]), data[b:c]...)
	reorder = append(reorder, data[a:b]...)
	reorder = append(reorder, data[c:]...)
	removed := append(bytes.Clone(data[:b]), data[c:]...)
	for name, bad := range map[string][]byte{"reordered": reorder, "removed": removed, "missing-final": data[:c], "partial": data[:len(data)-1], "suffix": append(bytes.Clone(data), 1)} {
		t.Run(name, func(t *testing.T) {
			dst, err := New(t.TempDir(), key())
			if err != nil {
				t.Fatal(err)
			}
			defer dst.Close()
			if err := dst.Import(bad, password); err == nil {
				t.Fatal("accepted damaged archive")
			}
			var count int
			dst.db.QueryRow("SELECT count(*) FROM records").Scan(&count)
			if count != 0 {
				t.Fatal("partial restore committed")
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.ExportTo(ctx, &bytes.Buffer{}, password); err == nil {
		t.Fatal("ignored cancellation")
	}
}

func TestCurrentRawRecordsAndBoundsDecompression(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir, key())
	if err != nil {
		t.Fatal(err)
	}
	id := domain.ID()
	plain, _ := json.Marshal(strings.Repeat("fixture", 2000))
	nonce := make([]byte, s.aead.NonceSize())
	body := s.aead.Seal(nonce, nonce, plain, []byte("networkbench/1/secret/"+id))
	if _, err := s.db.Exec("INSERT INTO records(kind,id,body,updated) VALUES('secret',?,?,?)", id, body, domain.Now()); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = New(dir, key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var got string
	if err := s.Get("secret", id, &got); err != nil || got != strings.Repeat("fixture", 2000) {
		t.Fatal("raw content lost", err)
	}
	var packer recordPacker
	packed, err := packer.pack(plain)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := unpackRecord(packed, 1024); err == nil {
		t.Fatal("decompression budget bypassed")
	}
}

func TestMaintenancePreservesInterruptedJobWindow(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	device, snapshot := domain.ID(), domain.ID()
	registered := domain.ID()
	if err := putSnapshotFixture(s, domain.Snapshot{ID: registered, DeviceID: device}); err != nil {
		t.Fatal(err)
	}
	if err := putSnapshotFixture(s, domain.Snapshot{ID: snapshot, DeviceID: device}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE records SET updated='2000-01-01T12:00:00.000000000Z' WHERE id=?", snapshot); err != nil {
		t.Fatal(err)
	}
	j := domain.Job{ID: domain.ID(), PlanID: domain.ID(), DeviceID: device, RequestID: domain.ID(), At: "2000-01-01T11:00:00.000000000Z", FinishedAt: "2000-01-01T13:00:00.000000000Z"}
	j.EvidenceSnapshotIDs = []string{registered}
	j.Status = "recovery_required"
	if _, err := s.Claim(j); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Maintain(context.Background(), nil, nil); err != nil {
		t.Fatal(err)
	}
	var got domain.Snapshot
	if err := s.loadSnapshotBaseline(snapshot, &got); err != nil {
		t.Fatal("partially registered intermediate evidence removed", err)
	}
}
