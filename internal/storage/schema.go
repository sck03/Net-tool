package storage

import (
	"database/sql"
	"fmt"

	"networkworkbench/internal/domain"
)

const schemaVersion = 13
const maxRecord = 16 << 20

// Pre-production layouts are deliberately not migrated. Never delete user data.
func initializeSchema(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == schemaVersion {
		return nil
	}
	if version != 0 {
		return fmt.Errorf("数据库版本 %d 不受支持；本审阅版仅使用版本 %d，请选择新的空数据目录", version, schemaVersion)
	}
	var objects int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'").Scan(&objects); err != nil {
		return err
	}
	if objects != 0 {
		return fmt.Errorf("数据目录含未标记版本的数据库，请选择新的空数据目录")
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`CREATE TABLE records (revision INTEGER PRIMARY KEY AUTOINCREMENT,kind TEXT NOT NULL,id TEXT NOT NULL,body BLOB NOT NULL,updated TEXT NOT NULL,device TEXT NOT NULL DEFAULT '',summary BLOB,pending INTEGER NOT NULL DEFAULT 0,identity BLOB,observed_from TEXT NOT NULL DEFAULT '',observed_until TEXT NOT NULL DEFAULT '',UNIQUE(kind,id));
		CREATE TABLE claims (plan TEXT PRIMARY KEY,request TEXT UNIQUE NOT NULL,job TEXT NOT NULL);
		CREATE INDEX records_recent ON records(kind,revision DESC);
		CREATE INDEX records_history ON records(kind,device,revision DESC);
		CREATE INDEX snapshot_observed ON records(device,updated) WHERE kind='snapshot';
		CREATE INDEX unfinished_jobs ON records(id) WHERE kind='job' AND pending=1;
		CREATE UNIQUE INDEX device_identity ON records(identity) WHERE kind='device' AND identity IS NOT NULL;
		CREATE INDEX recovery_windows ON records(device,observed_from,observed_until) WHERE kind='job' AND observed_from!='';
		CREATE TABLE record_refs (kind TEXT NOT NULL,id TEXT NOT NULL,target_kind TEXT NOT NULL,target_id TEXT NOT NULL,
			PRIMARY KEY(kind,id,target_kind,target_id),FOREIGN KEY(kind,id) REFERENCES records(kind,id) ON DELETE CASCADE) WITHOUT ROWID;
		CREATE INDEX referenced_record ON record_refs(target_kind,target_id);
		CREATE TABLE endpoint_owners (endpoint BLOB PRIMARY KEY,kind TEXT NOT NULL DEFAULT 'device' CHECK(kind='device'),id TEXT NOT NULL,
 FOREIGN KEY(kind,id) REFERENCES records(kind,id) ON DELETE CASCADE) WITHOUT ROWID;
 CREATE INDEX endpoints_by_device ON endpoint_owners(id);`)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", schemaVersion)); err != nil {
		return err
	}
	return tx.Commit()
}

// Both crash recovery and backup import preserve completed outcomes.
func recoverJob(j *domain.Job) {
	if j.FinishedAt != "" {
		return
	}
	j.Applied, j.Verified = "unknown", "not_checked"
	// The durable checkpoint already records whether saving was attempted.
	// An interrupted apply must not turn an unrequested save into uncertainty.
	switch j.Persisted {
	case domain.PersistedNotRequested, domain.PersistedNotAttempted, domain.PersistedUnknown, domain.PersistedConfirmed:
	default:
		j.Persisted = domain.PersistedUnknown
	}
	j.FinishedAt = domain.Now()
	j.Recovery = "作业在完成前中断或从备份恢复。重新连接并采集，禁止自动重放。"
	j.Event("recovery_required", -1, j.Recovery, "possible")
}
