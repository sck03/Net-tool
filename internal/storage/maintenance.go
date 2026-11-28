package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"networkworkbench/internal/domain"
)

func (s *Store) StorageStats(ctx context.Context) (domain.StorageStats, error) {
	r := domain.StorageStats{Records: map[string]int{}}
	tx, err := s.readDB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return r, err
	}
	defer tx.Rollback()
	var pages, free, size int64
	for _, q := range []struct {
		sql    string
		target *int64
	}{
		{"PRAGMA page_count", &pages}, {"PRAGMA freelist_count", &free}, {"PRAGMA page_size", &size},
	} {
		if err := tx.QueryRowContext(ctx, q.sql).Scan(q.target); err != nil {
			return r, err
		}
	}
	r.DatabaseBytes, r.ReclaimableBytes = pages*size, free*size
	rows, err := tx.QueryContext(ctx, "SELECT kind,count(*),sum(length(body)+coalesce(length(summary),0)) FROM records GROUP BY kind")
	if err != nil {
		return r, err
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var count int
		var bytes int64
		if err := rows.Scan(&kind, &count, &bytes); err != nil {
			return r, err
		}
		r.Records[kind] = count
		r.RecordBytes += bytes
	}
	return r, rows.Err()
}

// Retention is explicit. Jobs, claims, their plans/snapshots/secrets and current
// session evidence are never discarded. Drafts expire after seven days; ordinary
// snapshots keep at least 20 per device and everything from the last 30 days.
func (s *Store) Maintain(ctx context.Context, protectedSnapshots, protectedSessions []string) (domain.MaintenanceResult, error) {
	r := domain.MaintenanceResult{Deleted: map[string]int{}}
	var err error
	r.Before, err = s.StorageStats(ctx)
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
	stats, err := s.StorageStats(ctx)
	if err != nil {
		return r, err
	}
	if stats.ReclaimableBytes >= 64<<20 || (stats.ReclaimableBytes >= 4<<20 && stats.ReclaimableBytes >= stats.DatabaseBytes/10) {
		if _, err = s.db.ExecContext(ctx, "VACUUM"); err != nil {
			return r, fmt.Errorf("记录已整理，数据库空间回收失败: %w", err)
		}
	}
	if _, err = s.db.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		return r, err
	}
	r.After, err = s.StorageStats(ctx)
	return r, err
}

// Candidate IDs stay in transaction-local SQLite tables; Go never loads the
// whole history or decrypts job/plan bodies to resolve their references.
func (s *Store) maintenancePlan(ctx context.Context, tx *sql.Tx, snapshots, sessions []string) (domain.MaintenancePreview, error) {
	result := domain.MaintenancePreview{Candidates: map[string]int{}}
	for _, query := range []string{
		"CREATE TEMP TABLE protected_records(kind TEXT,id TEXT,PRIMARY KEY(kind,id)) WITHOUT ROWID",
		"CREATE TEMP TABLE prune_records(kind TEXT,id TEXT,PRIMARY KEY(kind,id)) WITHOUT ROWID",
	} {
		if _, err := tx.ExecContext(ctx, query); err != nil {
			return result, err
		}
	}
	for kind, ids := range map[string][]string{"snapshot": snapshots, "session": sessions} {
		for _, id := range ids {
			if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO protected_records VALUES(?,?)", kind, id); err != nil {
				return result, err
			}
		}
	}
	now := time.Now().UTC()
	cutoff := func(days int) string { return now.AddDate(0, 0, -days).Format("2006-01-02T15:04:05.000000000Z") }
	// Claims and jobs protect plans; live sessions protect their current drafts.
	if _, err := tx.ExecContext(ctx, `INSERT INTO prune_records
  SELECT 'plan',p.id FROM records p WHERE p.kind='plan' AND p.updated<?
  AND NOT EXISTS(SELECT 1 FROM claims c WHERE c.plan=p.id)
  AND NOT EXISTS(SELECT 1 FROM record_refs r WHERE r.target_kind='plan' AND r.target_id=p.id)
  AND NOT EXISTS(SELECT 1 FROM record_refs r JOIN protected_records x ON x.kind=r.target_kind AND x.id=r.target_id WHERE r.kind='plan' AND r.id=p.id)`, cutoff(7)); err != nil {
		return result, err
	}
	// Evidence survives ordinary retention, including interrupted job windows.
	if _, err := tx.ExecContext(ctx, `INSERT INTO prune_records
  SELECT 'snapshot',p.id FROM (SELECT id,device,updated,row_number() OVER(PARTITION BY device ORDER BY revision DESC) AS position FROM records WHERE kind='snapshot') p
  WHERE p.updated<? AND (p.position>20 OR NOT EXISTS(SELECT 1 FROM records d WHERE d.kind='device' AND d.id=p.device))
  AND NOT EXISTS(SELECT 1 FROM protected_records x WHERE x.kind='snapshot' AND x.id=p.id)
  AND NOT EXISTS(SELECT 1 FROM record_refs r WHERE r.target_kind='snapshot' AND r.target_id=p.id
   AND NOT EXISTS(SELECT 1 FROM prune_records x WHERE x.kind=r.kind AND x.id=r.id))
  AND NOT EXISTS(SELECT 1 FROM records j WHERE j.kind='job' AND j.device=p.device AND j.observed_from!='' AND p.updated>=j.observed_from AND (j.observed_until='' OR p.updated<=j.observed_until))`, cutoff(30)); err != nil {
		return result, err
	}
	for _, query := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO prune_records SELECT 'source',s.id FROM records s JOIN prune_records p ON p.kind='snapshot' AND p.id=s.device WHERE s.kind='source'`, nil},
		{`INSERT INTO prune_records SELECT 'secret',s.id FROM records s WHERE s.kind='secret' AND s.updated<?
   AND NOT EXISTS(SELECT 1 FROM record_refs r WHERE r.target_kind='secret' AND r.target_id=s.id
    AND NOT EXISTS(SELECT 1 FROM prune_records p WHERE p.kind=r.kind AND p.id=r.id))`, []any{cutoff(1)}},
		{`INSERT INTO prune_records SELECT 'sim',s.id FROM records s WHERE s.kind='sim' AND NOT EXISTS(SELECT 1 FROM records d WHERE d.kind='device' AND d.id=s.id)`, nil},
	} {
		if _, err := tx.ExecContext(ctx, query.sql, query.args...); err != nil {
			return result, err
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT p.kind,count(*),sum(length(r.body)+coalesce(length(r.summary),0)) FROM prune_records p JOIN records r ON r.kind=p.kind AND r.id=p.id GROUP BY p.kind`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var count int
		var bytes int64
		if err := rows.Scan(&kind, &count, &bytes); err != nil {
			return result, err
		}
		result.Candidates[kind] = count
		result.RecordBytes += bytes
	}
	return result, rows.Err()
}

func (s *Store) PreviewMaintenance(ctx context.Context, snapshots, sessions []string) (domain.MaintenancePreview, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MaintenancePreview{}, err
	}
	defer tx.Rollback() // Preview also rolls back temporary tables.
	return s.maintenancePlan(ctx, tx, snapshots, sessions)
}

func (s *Store) pruneRecords(ctx context.Context, tx *sql.Tx, snapshots, sessions []string, deleted map[string]int) error {
	preview, err := s.maintenancePlan(ctx, tx, snapshots, sessions)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM records WHERE (kind,id) IN (SELECT kind,id FROM prune_records)`); err != nil {
		return err
	}
	for kind, count := range preview.Candidates {
		deleted[kind] = count
	}
	for _, table := range []string{"prune_records", "protected_records"} {
		if _, err := tx.ExecContext(ctx, "DROP TABLE "+table); err != nil {
			return err
		}
	}
	return nil
}
