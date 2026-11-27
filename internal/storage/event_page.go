package storage

import (
	"encoding/json"
	"fmt"
	"strings"

	"networkworkbench/internal/domain"
)

// Sequence-derived IDs allow direct indexed reads of only the requested events,
// without OFFSET scans, decryption of earlier pages or an unbounded cache.
func (s *Store) JobEvents(id string, after, limit int) (domain.EventPage, error) {
	page := domain.EventPage{Items: []domain.Event{}, Next: after}
	if after < 0 || limit < 1 || limit > 100 {
		return page, fmt.Errorf("事件分页范围无效")
	}
	j, err := s.JobStatus(id)
	if err != nil {
		return page, err
	}
	page.Total = j.EventCount
	if after >= page.Total {
		return page, nil
	}
	count := min(limit, page.Total-after)
	args := make([]any, count)
	for i := range args {
		args[i] = domain.Hash([]any{id, after + i + 1})[:32]
	}
	rows, err := s.readDB.Query("SELECT id,body FROM records WHERE kind='event' AND id IN ("+strings.TrimSuffix(strings.Repeat("?,", count), ",")+")", args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	page.Items = make([]domain.Event, count)
	for rows.Next() {
		var key string
		var body []byte
		if err = rows.Scan(&key, &body); err != nil {
			return page, err
		}
		plain, err := s.decrypt("event", key, body)
		if err != nil {
			return page, err
		}
		var record jobEvent
		if err = json.Unmarshal(plain, &record); err != nil {
			return page, err
		}
		index := record.Event.Sequence - after - 1
		if record.JobID != id || index < 0 || index >= count || key != args[index] {
			return page, fmt.Errorf("作业事件损坏")
		}
		page.Items[index] = record.Event
	}
	if err = rows.Err(); err != nil {
		return page, err
	}
	for _, event := range page.Items {
		if event.Sequence == 0 {
			return page, fmt.Errorf("作业事件不完整")
		}
	}
	page.Next += count
	return page, nil
}
