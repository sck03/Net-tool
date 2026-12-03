package storage

import (
	"iter"
	"networkworkbench/internal/domain"
)

// Tests that reconstruct archived evidence can scan bodies; production uses
// typed, bounded pages and never exposes a full-table read port.
func (s *Store) Records(kind string) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		rows, err := s.readDB.Query("SELECT id,body FROM records WHERE kind=? ORDER BY revision DESC", kind)
		if err != nil {
			yield(nil, err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			var body []byte
			if err := rows.Scan(&id, &body); err != nil {
				yield(nil, err)
				return
			}
			plain, err := s.decrypt(kind, id, body)
			if !yield(plain, err) || err != nil {
				return
			}
		}
		if err := rows.Err(); err != nil {
			yield(nil, err)
		}
	}
}

// Full reconstruction is needed only for evidence round trips and the former
// read-path benchmark. Production reads structured evidence or one source.
func (s *Store) loadSnapshotBaseline(id string, snap *domain.Snapshot) error {
	tx, err := s.readDB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = s.getRecord(tx, "snapshot", id, snap); err != nil {
		return err
	}
	for i, target := range []*string{&snap.Raw, &snap.StartupRaw, &snap.Main.Raw, &snap.Backup.Raw} {
		*target, err = s.readSource(tx, id, snapshotSources[i])
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Storage tests intentionally construct detached evidence to exercise restore
// and retention. Production callers must use ArchiveSnapshot with its owner.
func putSnapshotFixture(s *Store, snap domain.Snapshot) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var packer recordPacker
	if err = s.writeSnapshot(tx, snap, &packer); err != nil {
		return err
	}
	return tx.Commit()
}
