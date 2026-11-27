package storage

import "networkworkbench/internal/domain"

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
