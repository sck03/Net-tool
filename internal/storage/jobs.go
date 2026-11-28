package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"networkworkbench/internal/domain"
)

// Events are immutable encrypted records. Job bodies are bounded summaries;
// a checkpoint atomically appends only new events and updates the summary.
type jobEvent struct {
	JobID string       `json:"jobId"`
	Event domain.Event `json:"event"`
}

func (s *Store) SaveJob(j domain.Job) error {
	if j.ID == "" {
		return fmt.Errorf("作业标识为空")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var packer recordPacker
	if err := s.writeJob(tx, j, domain.Now(), &packer); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) JobStatus(id string) (domain.Job, error) {
	var j domain.Job
	err := s.getRecord(s.readDB, "job", id, &j)
	return j, err
}

func (s *Store) writeJob(tx *sql.Tx, j domain.Job, updated string, packer *recordPacker) error {
	var previous []byte
	count := 0
	err := tx.QueryRow("SELECT body FROM records WHERE kind='job' AND id=?", j.ID).Scan(&previous)
	if err == nil {
		plain, e := s.decrypt("job", j.ID, previous)
		if e != nil {
			return e
		}
		var old domain.Job
		if e = json.Unmarshal(plain, &old); e != nil {
			return e
		}
		count = old.EventCount
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	j.EventCount = max(j.EventCount, len(j.Events))
	missing := j.EventCount - count
	if missing < 0 || missing > len(j.Events) {
		return fmt.Errorf("作业事件序列不连续")
	}
	for _, event := range j.Events[len(j.Events)-missing:] {
		count++
		if event.Sequence != count {
			return fmt.Errorf("作业事件序列不连续")
		}
		id := domain.Hash([]any{j.ID, count})[:32]
		plain, err := json.Marshal(jobEvent{j.ID, event})
		if err != nil {
			return err
		}
		body, err := s.encrypt("event", id, plain, packer)
		if err != nil {
			return err
		}
		if _, err = tx.Exec("INSERT INTO records(kind,id,body,updated,device) VALUES('event',?,?,?,?)", id, body, event.At, j.ID); err != nil {
			return err
		}
	}
	j.Events = []domain.Event{}
	plain, err := json.Marshal(j)
	if err != nil {
		return err
	}
	body, err := s.encrypt("job", j.ID, plain, packer)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO records(kind,id,body,updated,device,pending) VALUES('job',?,?,?,?,?) ON CONFLICT(kind,id) DO UPDATE SET revision=excluded.revision,body=excluded.body,updated=excluded.updated,device=excluded.device,pending=excluded.pending", j.ID, body, updated, j.DeviceID, j.FinishedAt == "")
	if err != nil {
		return err
	}
	return syncReferences(tx, "job", j.ID, plain)
}

func (s *Store) recoverJobs() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = s.recoverJobsTx(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) validateJobEvents(tx *sql.Tx) error {
	var orphan bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM records e WHERE e.kind='event' AND NOT EXISTS(SELECT 1 FROM records j WHERE j.kind='job' AND j.id=e.device))").Scan(&orphan); err != nil {
		return err
	}
	if orphan {
		return fmt.Errorf("备份含无所属作业的事件")
	}
	rows, err := tx.Query("SELECT j.id,j.body,(SELECT count(*) FROM records e WHERE e.kind='event' AND e.device=j.id) FROM records j WHERE j.kind='job'")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var body []byte
		var count int
		if err := rows.Scan(&id, &body, &count); err != nil {
			return err
		}
		plain, err := s.decrypt("job", id, body)
		if err != nil {
			return err
		}
		var j domain.Job
		if err = json.Unmarshal(plain, &j); err != nil {
			return err
		}
		if count != j.EventCount {
			return fmt.Errorf("备份作业事件不完整")
		}
	}
	return rows.Err()
}

func (s *Store) recoverJobsTx(tx *sql.Tx) error {
	const batchSize = 64
	var packer recordPacker
	for {
		rows, err := tx.Query("SELECT id,body FROM records WHERE kind='job' AND pending=1 ORDER BY id LIMIT ?", batchSize)
		if err != nil {
			return err
		}
		jobs := make([]domain.Job, 0, batchSize)
		for rows.Next() {
			var id string
			var body []byte
			if err = rows.Scan(&id, &body); err != nil {
				break
			}
			var plain []byte
			if plain, err = s.decrypt("job", id, body); err != nil {
				break
			}
			var j domain.Job
			if err = json.Unmarshal(plain, &j); err != nil {
				break
			}
			jobs = append(jobs, j)
		}
		scanErr := rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		if scanErr != nil {
			return scanErr
		}
		for _, j := range jobs {
			recoverJob(&j)
			if err = s.writeJob(tx, j, domain.Now(), &packer); err != nil {
				return err
			}
		}
		// Recovered jobs are no longer pending, so the next page needs no growing
		// cursor set and never holds a reader open while writing this transaction.
		if len(jobs) < batchSize {
			return nil
		}
	}
}
