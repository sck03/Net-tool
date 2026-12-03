package storage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

func (s *Store) Devices(cursor string, limit int) (domain.Page[domain.DeviceSummary], error) {
	raw, err := s.recordPage("device", "", cursor, limit)
	page := domain.Page[domain.DeviceSummary]{Items: make([]domain.DeviceSummary, 0, len(raw.Items)), Next: raw.Next}
	if err != nil {
		return page, err
	}
	for _, body := range raw.Items {
		var summary domain.DeviceSummary
		if err := json.Unmarshal(body, &summary); err != nil {
			return page, err
		}
		page.Items = append(page.Items, summary)
	}
	return page, nil
}

func (s *Store) CreateDevice(device domain.Device) (domain.Device, error) {
	if !domain.ValidID(device.ID) {
		return device, fmt.Errorf("新建档案标识无效")
	}
	if err := domain.ValidateDevice(device); err != nil {
		return device, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return device, err
	}
	defer tx.Rollback()
	var accepted domain.Device
	if err = s.getRecord(tx, "device", device.ID, &accepted); err == nil {
		return accepted, nil
	}
	if !errors.Is(err, ports.ErrNotFound) {
		return device, err
	}
	var claimed bool
	if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM records WHERE kind='device-create' AND id=?)", device.ID).Scan(&claimed); err != nil {
		return device, err
	}
	if claimed {
		return device, fmt.Errorf("该新建请求的档案已删除；请关闭窗口后重新新建")
	}
	var packer recordPacker
	if err = s.putRecord(tx, "device-create", device.ID, struct{}{}, &packer); err != nil {
		return device, err
	}
	if err = s.putRecord(tx, "device", device.ID, device, &packer); err != nil {
		return device, err
	}
	return device, tx.Commit()
}

func (s *Store) DeleteDevice(id string) error {
	// One statement/transaction: a failure deleting simulator data also rolls back
	// the inventory and its cascading ownership index. Historical evidence stays.
	_, err := s.db.Exec("DELETE FROM records WHERE id=? AND kind IN ('device','sim')", id)
	return err
}

// Enforce ownership on every write path (including credentials, collection and
// import). HMAC prevents the searchable index from exposing network addresses.
func (s *Store) syncEndpointOwners(db recordWriter, kind, id string, body []byte) error {
	if kind != "device" {
		return nil
	}
	var device domain.Device
	if err := json.Unmarshal(body, &device); err != nil {
		return err
	}
	if _, err := db.Exec("DELETE FROM endpoint_owners WHERE id=?", id); err != nil {
		return err
	}
	for _, endpoint := range device.Endpoints {
		if endpoint.Kind == "sim" {
			continue
		}
		mac := hmac.New(sha256.New, s.identityKey)
		mac.Write([]byte("endpoint/" + domain.EndpointKey(endpoint)))
		if _, err := db.Exec("INSERT INTO endpoint_owners(endpoint,id) VALUES(?,?)", mac.Sum(nil), id); err != nil {
			return fmt.Errorf("接入端点归属写入失败；同一端点不可属于多个档案: %w", err)
		}
	}
	return nil
}
