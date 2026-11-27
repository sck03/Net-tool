package storage

import (
	"database/sql"
	"fmt"
	"slices"

	"networkworkbench/internal/domain"
)

var snapshotSources = [...]string{"running", "startup", "main", "backup"}

type snapshotSource struct {
	SnapshotID string `json:"snapshotId"`
	Source     string `json:"source"`
	Raw        string `json:"raw,omitempty"`
	Ref        string `json:"ref,omitempty"`
}

func sourceID(id, source string) string { return domain.Hash([]string{id, source})[:32] }

func (s *Store) writeSnapshot(tx *sql.Tx, snap domain.Snapshot, packer *recordPacker) error {
	texts := [...]string{snap.Raw, snap.StartupRaw, snap.Main.Raw, snap.Backup.Raw}
	for i, source := range snapshotSources {
		record := snapshotSource{SnapshotID: snap.ID, Source: source, Raw: texts[i]}
		for previous := 0; previous < i; previous++ {
			if texts[previous] == texts[i] {
				record.Raw, record.Ref = "", snapshotSources[previous]
				break
			}
		}
		if err := s.putRecord(tx, "source", sourceID(snap.ID, source), record, packer); err != nil {
			return err
		}
	}
	return s.putRecord(tx, "snapshot", snap.ID, snap.View(), packer)
}

// The observation and its ownership are indivisible, including a crash between
// two job checkpoints. No failed attempt can leave a dangling evidence link.
func (s *Store) ArchiveSnapshot(snap domain.Snapshot, device domain.Device, job *domain.Job) error {
	if snap.ID == "" || snap.DeviceID != device.ID || (job != nil && job.DeviceID != device.ID) {
		return fmt.Errorf("快照、设备与作业标识不一致")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var packer recordPacker
	if err = s.writeSnapshot(tx, snap, &packer); err != nil {
		return err
	}
	var check domain.SnapshotView
	if err = s.getRecord(tx, "snapshot", snap.ID, &check); err != nil {
		return err
	}
	if check.ID != snap.ID || check.Fingerprint != snap.Fingerprint {
		return fmt.Errorf("快照读回校验失败")
	}
	if err = s.putRecord(tx, "device", device.ID, device, &packer); err != nil {
		return err
	}
	var next domain.Job
	if job != nil {
		var exists bool
		if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM records WHERE kind='job' AND id=? AND device=? AND pending=1)", job.ID, device.ID).Scan(&exists); err != nil {
			return err
		}
		if !exists || job.FinishedAt != "" {
			return fmt.Errorf("快照所属作业不存在或已结束")
		}
		next = *job
		next.EvidenceSnapshotIDs = slices.Clone(job.EvidenceSnapshotIDs)
		if !slices.Contains(next.EvidenceSnapshotIDs, snap.ID) {
			next.EvidenceSnapshotIDs = append(next.EvidenceSnapshotIDs, snap.ID)
		}
		if err = s.writeJob(tx, next, domain.Now(), &packer); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	if job != nil {
		next.Events = nil
		*job = next
	}
	return nil
}

func (s *Store) SnapshotView(id string) (domain.SnapshotView, error) {
	var view domain.SnapshotView
	err := s.getRecord(s.readDB, "snapshot", id, &view)
	return view, err
}

func (s *Store) readSource(db recordReader, id, source string, known map[string]string) (string, error) {
	if !slices.Contains(snapshotSources[:], source) {
		return "", fmt.Errorf("未知配置来源")
	}
	for range len(snapshotSources) {
		if text, ok := known[source]; ok {
			return text, nil
		}
		var record snapshotSource
		if err := s.getRecord(db, "source", sourceID(id, source), &record); err != nil {
			return "", err
		}
		if record.SnapshotID != id || record.Source != source || !validSourceRef(record) {
			return "", fmt.Errorf("配置来源记录损坏")
		}
		if record.Ref == "" {
			if known != nil {
				known[source] = record.Raw
			}
			return record.Raw, nil
		}
		source = record.Ref
	}
	return "", fmt.Errorf("配置来源引用过深")
}

func validSourceRef(record snapshotSource) bool {
	if record.Ref == "" {
		return true
	}
	index := slices.Index(snapshotSources[:], record.Source)
	ref := slices.Index(snapshotSources[:], record.Ref)
	return record.Raw == "" && ref >= 0 && ref < index
}

func (s *Store) SnapshotSource(id, source string) (string, error) {
	tx, err := s.readDB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	text, err := s.readSource(tx, id, source, nil)
	if err != nil {
		return "", err
	}
	return text, tx.Commit()
}

func (s *Store) loadSnapshot(id string, snap *domain.Snapshot) error {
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

func (s *Store) validateSnapshotSources(tx *sql.Tx) error {
	var invalid bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM records r WHERE
		(r.kind='snapshot' AND (SELECT count(*) FROM records x WHERE x.kind='source' AND x.device=r.id) != 4)
		OR (r.kind='source' AND NOT EXISTS(SELECT 1 FROM records x WHERE x.kind='snapshot' AND x.id=r.device)))`).Scan(&invalid)
	if err != nil {
		return err
	}
	if invalid {
		return fmt.Errorf("备份快照来源不完整或无所属快照")
	}
	return nil
}
