package storage

import "networkworkbench/internal/domain"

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
	known := make(map[string]string, len(snapshotSources))
	for i, target := range []*string{&snap.Raw, &snap.StartupRaw, &snap.Main.Raw, &snap.Backup.Raw} {
		*target, err = s.readSource(tx, id, snapshotSources[i], known)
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
