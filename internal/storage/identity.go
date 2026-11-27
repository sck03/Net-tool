package storage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"networkworkbench/internal/domain"
)

// Equality is indexed with a data-directory-specific key. Serial numbers stay
// inside encrypted records; the unique index enforces ownership in every write
// path, including restore and concurrent collections.
func (s *Store) identityIndex(kind, id string, body []byte) ([]byte, error) {
	if kind != "device" {
		return nil, nil
	}
	var device domain.Device
	if err := json.Unmarshal(body, &device); err != nil {
		return nil, err
	}
	if device.ID != id {
		return nil, fmt.Errorf("设备记录标识不一致")
	}
	if device.Identity == nil || device.Identity.Serial == "" {
		return nil, nil
	}
	mac := hmac.New(sha256.New, s.identityKey)
	mac.Write([]byte(device.Identity.Serial))
	return mac.Sum(nil), nil
}
