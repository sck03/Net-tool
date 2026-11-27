package storage

import (
	"encoding/json"
	"networkworkbench/internal/domain"
)

func (s *Store) SaveDeviceCredentials(d domain.Device, ref string, c domain.Credentials) error {
	if err := domain.ValidateCredentials(c); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range []struct {
		kind, id string
		value    any
	}{{"secret", ref, c}, {"device", d.ID, d}} {
		body, err := json.Marshal(r.value)
		if err != nil {
			return err
		}
		body, err = s.encrypt(r.kind, r.id, body)
		if err != nil {
			return err
		}
		if _, err = tx.Exec("INSERT INTO records(kind,id,body,updated) VALUES(?,?,?,?) ON CONFLICT(kind,id) DO UPDATE SET revision=excluded.revision,body=excluded.body,updated=excluded.updated", r.kind, r.id, body, domain.Now()); err != nil {
			return err
		}
	}
	return tx.Commit()
}
