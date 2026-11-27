package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"networkworkbench/internal/domain"
)

func (s *Store) StorageStats() (domain.StorageStats, error) {
	r := domain.StorageStats{Records: map[string]int{}}
	var pages, free, size int64
	for _, q := range []struct {
		sql    string
		target *int64
	}{
		{"PRAGMA page_count", &pages}, {"PRAGMA freelist_count", &free}, {"PRAGMA page_size", &size},
		{"SELECT coalesce(sum(length(body)+coalesce(length(summary),0)),0) FROM records", &r.RecordBytes},
	} {
		if err := s.db.QueryRow(q.sql).Scan(q.target); err != nil {
			return r, err
		}
	}
	r.DatabaseBytes, r.ReclaimableBytes = pages*size, free*size
	rows, err := s.db.Query("SELECT kind,count(*) FROM records GROUP BY kind")
	if err != nil {
		return r, err
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var count int
		if err := rows.Scan(&kind, &count); err != nil {
			return r, err
		}
		r.Records[kind] = count
	}
	return r, rows.Err()
}

// Retention is explicit. Jobs, claims, their plans/snapshots/secrets and current
// session evidence are never discarded. Drafts expire after seven days; ordinary
// snapshots keep at least 20 per device and everything from the last 30 days.
func (s *Store) Maintain(ctx context.Context, protectedSnapshots, protectedSessions []string) (domain.MaintenanceResult, error) {
	r := domain.MaintenanceResult{Deleted: map[string]int{}}
	var err error
	r.Before, err = s.StorageStats()
	if err != nil {
		return r, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return r, err
	}
	defer tx.Rollback()
	if err = s.pruneRecords(ctx, tx, protectedSnapshots, protectedSessions, r.Deleted); err != nil {
		return r, err
	}
	if err = tx.Commit(); err != nil {
		return r, err
	}
	// VACUUM must run outside the transaction. The application excludes mutations
	// for the entire maintenance operation, including page reclamation.
	if _, err = s.db.ExecContext(ctx, "VACUUM"); err != nil {
		return r, fmt.Errorf("记录已整理，数据库空间回收失败: %w", err)
	}
	if _, err = s.db.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		return r, err
	}
	r.After, err = s.StorageStats()
	return r, err
}

func (s *Store) pruneRecords(ctx context.Context, tx *sql.Tx, snapshots, sessions []string, deleted map[string]int) error {
	type meta struct{ kind, id, device, updated string }
	rows, err := tx.Query("SELECT kind,id,device,updated FROM records ORDER BY revision DESC")
	if err != nil {
		return err
	}
	var records []meta
	for rows.Next() {
		var m meta
		if err = rows.Scan(&m.kind, &m.id, &m.device, &m.updated); err != nil {
			rows.Close()
			return err
		}
		records = append(records, m)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	load := func(m meta, value any) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		var body []byte
		if err := tx.QueryRow("SELECT body FROM records WHERE kind=? AND id=?", m.kind, m.id).Scan(&body); err != nil {
			return err
		}
		plain, err := s.decrypt(m.kind, m.id, body)
		if err != nil {
			return err
		}
		return json.Unmarshal(plain, value)
	}
	devices, keepPlans, keepSnapshots, keepSessions, keepSecrets := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, id := range snapshots {
		keepSnapshots[id] = true
	}
	for _, id := range sessions {
		keepSessions[id] = true
	}
	for _, m := range records {
		switch m.kind {
		case "device":
			var d domain.Device
			if err := load(m, &d); err != nil {
				return err
			}
			devices[m.id] = true
			for _, e := range d.Endpoints {
				keepSecrets[e.CredentialRef] = true
			}
		case "job":
			var j domain.Job
			if err := load(m, &j); err != nil {
				return err
			}
			keepPlans[j.PlanID], keepSnapshots[j.AfterSnapshotID] = true, true
			for _, id := range j.EvidenceSnapshotIDs {
				keepSnapshots[id] = true
			}
			// Earlier jobs have no explicit list of intermediate observations.
			// Conservatively protect their device snapshots from the execution
			// time window rather than silently pruning historical job evidence.
			if len(j.EvidenceSnapshotIDs) == 0 && j.DeviceID != "" && j.At != "" {
				end := j.FinishedAt
				if end == "" {
					end = domain.Now()
				}
				evidence, err := tx.QueryContext(ctx, "SELECT id FROM records WHERE kind='snapshot' AND device=? AND updated>=? AND updated<=?", j.DeviceID, j.At, end)
				if err != nil {
					return err
				}
				for evidence.Next() {
					var id string
					if err = evidence.Scan(&id); err != nil {
						evidence.Close()
						return err
					}
					keepSnapshots[id] = true
				}
				err = evidence.Err()
				evidence.Close()
				if err != nil {
					return err
				}
			}
		}
	}
	claims, err := tx.Query("SELECT plan FROM claims")
	if err != nil {
		return err
	}
	for claims.Next() {
		var id string
		if err = claims.Scan(&id); err != nil {
			claims.Close()
			return err
		}
		keepPlans[id] = true
	}
	err = claims.Err()
	claims.Close()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	cutoff := func(days int) string { return now.AddDate(0, 0, -days).Format("2006-01-02T15:04:05.000000000Z") }
	drop := map[string]bool{}
	for _, m := range records {
		if m.kind != "plan" {
			continue
		}
		var p domain.Plan
		if err := load(m, &p); err != nil {
			return err
		}
		if !keepPlans[m.id] && !keepSessions[p.SessionID] && m.updated < cutoff(7) {
			drop[m.kind+"/"+m.id] = true
			continue
		}
		keepSnapshots[p.SnapshotID] = true
		if p.Intent.SSH != nil {
			keepSecrets[p.Intent.SSH.SecretRef] = true
		}
		for _, step := range p.Steps {
			keepSecrets[step.SecretRef] = true
		}
	}
	counts := map[string]int{}
	for _, m := range records {
		switch m.kind {
		case "snapshot":
			counts[m.device]++
			if !keepSnapshots[m.id] && m.updated < cutoff(30) && (counts[m.device] > 20 || !devices[m.device]) {
				drop[m.kind+"/"+m.id] = true
			}
		case "secret":
			if !keepSecrets[m.id] && m.updated < cutoff(1) {
				drop[m.kind+"/"+m.id] = true
			}
		case "sim":
			if !devices[m.id] {
				drop[m.kind+"/"+m.id] = true
			}
		}
	}
	for _, m := range records {
		if drop[m.kind+"/"+m.id] {
			if _, err := tx.Exec("DELETE FROM records WHERE kind=? AND id=?", m.kind, m.id); err != nil {
				return err
			}
			deleted[m.kind]++
			continue
		}
		// Repack earlier records in place without changing history revisions.
		if err := ctx.Err(); err != nil {
			return err
		}
		var body []byte
		if err := tx.QueryRow("SELECT body FROM records WHERE kind=? AND id=?", m.kind, m.id).Scan(&body); err != nil {
			return err
		}
		plain, err := s.decrypt(m.kind, m.id, body)
		if err != nil {
			return err
		}
		packed, err := s.encrypt(m.kind, m.id, plain)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE records SET body=? WHERE kind=? AND id=?", packed, m.kind, m.id); err != nil {
			return err
		}
	}
	return nil
}
