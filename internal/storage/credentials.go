package storage

import "networkworkbench/internal/domain"

func (s *Store) SaveDeviceCredentials(d domain.Device, ref string, c domain.Credentials) error {
	if err := domain.ValidateCredentials(c); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var packer recordPacker
	for _, r := range []struct {
		kind, id string
		value    any
	}{{"secret", ref, c}, {"device", d.ID, d}} {
		if err = s.putRecord(tx, r.kind, r.id, r.value, &packer); err != nil {
			return err
		}
	}
	return tx.Commit()
}
