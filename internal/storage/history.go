package storage

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"networkworkbench/internal/domain"
)

// Index only opaque device IDs; names, addresses and summary fields stay encrypted.
// Both normal writes and restore derive these columns from the authenticated body.
func (s *Store) historyMetadata(kind, id string, body []byte, packer *recordPacker) (string, []byte, error) {
	if kind == "device" {
		var device domain.Device
		if err := json.Unmarshal(body, &device); err != nil {
			return "", nil, err
		}
		plain, err := json.Marshal(device.Summary())
		if err != nil {
			return "", nil, err
		}
		encrypted, err := s.encrypt("device-summary", id, plain, packer)
		return "", encrypted, err
	}
	if kind == "source" {
		var source snapshotSource
		if err := json.Unmarshal(body, &source); err != nil {
			return "", nil, err
		}
		if source.SnapshotID == "" || !slices.Contains(snapshotSources[:], source.Source) || id != sourceID(source.SnapshotID, source.Source) || !validSourceRef(source) {
			return "", nil, fmt.Errorf("快照来源标识无效")
		}
		return source.SnapshotID, nil, nil
	}
	if kind == "event" {
		var event jobEvent
		if err := json.Unmarshal(body, &event); err != nil {
			return "", nil, err
		}
		if event.Event.Sequence < 1 || id != domain.Hash([]any{event.JobID, event.Event.Sequence})[:32] {
			return "", nil, fmt.Errorf("作业事件标识无效")
		}
		return event.JobID, nil, nil
	}
	if kind != "snapshot" && kind != "job" {
		return "", nil, nil
	}
	var summary domain.SnapshotSummary
	if err := json.Unmarshal(body, &summary); err != nil {
		return "", nil, err
	}
	if summary.ID != id {
		return "", nil, fmt.Errorf("历史记录标识不一致")
	}
	if kind == "job" {
		return summary.DeviceID, nil, nil
	}
	plain, err := json.Marshal(summary)
	if err != nil {
		return "", nil, err
	}
	encrypted, err := s.encrypt("snapshot-summary", id, plain, packer)
	return summary.DeviceID, encrypted, err
}

func historyCursor(kind, device string, revision int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(kind + "\x00" + device + "\x00" + strconv.FormatInt(revision, 10)))
}

func (s *Store) History(kind, device, cursor string, limit int) (domain.Page[json.RawMessage], error) {
	if kind != "snapshot" && kind != "job" {
		return domain.Page[json.RawMessage]{}, fmt.Errorf("历史查询类型无效")
	}
	return s.recordPage(kind, device, cursor, limit)
}

func (s *Store) recordPage(kind, device, cursor string, limit int) (domain.Page[json.RawMessage], error) {
	page := domain.Page[json.RawMessage]{Items: []json.RawMessage{}}
	if strings.ContainsRune(device, '\x00') || limit < 1 || limit > 100 {
		return page, fmt.Errorf("历史查询范围无效")
	}
	query := "SELECT revision,id,body FROM records WHERE kind=?"
	if kind == "snapshot" || kind == "device" {
		query = "SELECT revision,id,summary FROM records WHERE kind=?"
	}
	args := []any{kind}
	if device != "" {
		query += " AND device=?"
		args = append(args, device)
	}
	if cursor != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(cursor)
		prefix := kind + "\x00" + device + "\x00"
		if err != nil || !strings.HasPrefix(string(decoded), prefix) {
			return page, fmt.Errorf("历史游标不属于当前设备或类型")
		}
		revision, err := strconv.ParseInt(strings.TrimPrefix(string(decoded), prefix), 10, 64)
		if err != nil || revision <= 0 {
			return page, fmt.Errorf("历史游标无效")
		}
		query += " AND revision<?"
		args = append(args, revision)
	}
	query += " ORDER BY revision DESC LIMIT ?"
	args = append(args, limit+1)
	rows, err := s.readDB.Query(query, args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	var last int64
	for rows.Next() {
		// The extra row is only an existence check; never decode its body.
		if len(page.Items) == limit {
			page.Next = historyCursor(kind, device, last)
			break
		}
		var id string
		var encrypted []byte
		if err := rows.Scan(&last, &id, &encrypted); err != nil {
			return page, err
		}
		aadKind := kind
		if kind == "snapshot" || kind == "device" {
			aadKind = kind + "-summary"
		}
		plain, err := s.decrypt(aadKind, id, encrypted)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, plain)
	}
	return page, rows.Err()
}
