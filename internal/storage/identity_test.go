package storage

import (
	"bytes"
	"sync"
	"testing"

	"networkworkbench/internal/domain"
)

func TestConcurrentIdentityArchiveIsUniqueAndAtomic(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Go(func() {
			d := domain.Device{ID: domain.ID(), Name: "fixture", Platform: "comware5", Endpoints: []domain.Endpoint{{ID: domain.ID(), Kind: "sim"}}, Identity: &domain.Identity{Serial: "fixture-hardware"}}
			results <- s.ArchiveSnapshot(domain.Snapshot{ID: domain.ID(), DeviceID: d.ID}, d, nil)
		})
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("%d owners accepted", success)
	}
	for kind, want := range map[string]int{"device": 1, "snapshot": 1, "source": 4} {
		var count int
		if err := s.db.QueryRow("SELECT count(*) FROM records WHERE kind=?", kind).Scan(&count); err != nil || count != want {
			t.Fatalf("partial %s archive: %d %v", kind, count, err)
		}
	}
	var digest []byte
	if err := s.db.QueryRow("SELECT identity FROM records WHERE kind='device'").Scan(&digest); err != nil || bytes.Contains(digest, []byte("fixture-hardware")) {
		t.Fatalf("identity index: %v", err)
	}
	archive, err := s.Export("Identity backup test passphrase")
	if err != nil {
		t.Fatal(err)
	}
	restored, err := New(t.TempDir(), bytes.Repeat([]byte{42}, 32))
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err := restored.Import(archive, "Identity backup test passphrase"); err != nil {
		t.Fatal(err)
	}
	var after []byte
	if err := restored.db.QueryRow("SELECT identity FROM records WHERE kind='device'").Scan(&after); err != nil || bytes.Equal(digest, after) {
		t.Fatalf("index was not re-keyed: %v", err)
	}
	d := domain.Device{ID: domain.ID(), Name: "fixture", Platform: "comware5", Endpoints: []domain.Endpoint{{ID: domain.ID(), Kind: "sim"}}, Identity: &domain.Identity{Serial: "fixture-hardware"}}
	if err := restored.Put("device", d.ID, d); err == nil {
		t.Fatal("restored uniqueness lost")
	}
	ref := domain.ID()
	if err := restored.SaveDeviceCredentials(d, ref, domain.Credentials{Username: "operator", Password: "fixture-password"}); err == nil {
		t.Fatal("credential transaction bypassed identity uniqueness")
	}
	var credential domain.Credentials
	if err := restored.Get("secret", ref, &credential); err != ErrNotFound {
		t.Fatalf("credential survived rejected identity: %v", err)
	}
}

func TestSnapshotSourcesDeduplicateAndRestore(t *testing.T) {
	s, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d := domain.Device{ID: domain.ID(), Name: "fixture", Platform: "comware5", Endpoints: []domain.Endpoint{{ID: domain.ID(), Kind: "sim"}}}
	raw := "same configuration\nreturn"
	snap := domain.Snapshot{ID: domain.ID(), DeviceID: d.ID, Raw: raw, StartupRaw: raw, Main: domain.ConfigFile{Raw: raw}, Backup: domain.ConfigFile{Raw: raw}}
	if err := s.ArchiveSnapshot(snap, d, nil); err != nil {
		t.Fatal(err)
	}
	for _, source := range snapshotSources {
		var record snapshotSource
		if err := s.getRecord(s.readDB, "source", sourceID(snap.ID, source), &record); err != nil {
			t.Fatal(err)
		}
		if source != "running" && (record.Raw != "" || record.Ref != "running") {
			t.Fatalf("raw duplicated: %+v", record)
		}
		if value, err := s.SnapshotSource(snap.ID, source); err != nil || value != raw {
			t.Fatalf("reference read: %q %v", value, err)
		}
	}
	archive, err := s.Export("Dedup backup test passphrase")
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(t.TempDir(), key())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Import(archive, "Dedup backup test passphrase"); err != nil {
		t.Fatal(err)
	}
	var got domain.Snapshot
	if err := r.loadSnapshotBaseline(snap.ID, &got); err != nil || got.Backup.Raw != raw || got.StartupRaw != raw {
		t.Fatalf("dedup restore: %v", err)
	}
	if err := s.Put("snapshot", snap.ID, snap); err == nil {
		t.Fatal("generic write bypasses archive")
	}
	for _, invalid := range []snapshotSource{{Source: "backup", Ref: "backup"}, {Source: "running", Ref: "main"}, {Source: "backup", Ref: "other"}, {Source: "backup", Ref: "running", Raw: "ambiguous"}} {
		if validSourceRef(invalid) {
			t.Fatalf("invalid source reference: %+v", invalid)
		}
	}
}
