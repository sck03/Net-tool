package storage

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"golang.org/x/crypto/argon2"
	"networkworkbench/internal/domain"
)

const (
	maxBackup         = 64 << 20 // Exact serialized plaintext limit, including JSON metadata.
	maxBackupRecords  = 100000
	backupMagic       = "NWBK2"
	backupHeaderSize  = 5 + 16 + 12 // Magic, salt, AES-GCM nonce.
	MaxBackupFileSize = maxBackup + backupHeaderSize + 16
)

type backupRecord struct {
	Kind    string          `json:"kind"`
	ID      string          `json:"id"`
	Updated string          `json:"updated"`
	Body    json.RawMessage `json:"body"`
}

// Marshal only one record at a time; the bounded JSON buffer is the only retained
// plaintext collection. Limit checking includes wrappers, escapes and separators.
type backupBuffer struct{ bytes.Buffer }

func (b *backupBuffer) WriteByte(c byte) error {
	if b.Len() >= maxBackup+backupHeaderSize {
		return fmt.Errorf("导出数据超过 64 MiB")
	}
	return b.Buffer.WriteByte(c)
}

func (b *backupBuffer) Write(p []byte) (int, error) {
	if len(p) > maxBackup+backupHeaderSize-b.Len() {
		return 0, fmt.Errorf("导出数据超过 64 MiB")
	}
	return b.Buffer.Write(p)
}

// Export holds one read transaction so records and timestamps form one snapshot.
func (s *Store) Export(password string) ([]byte, error) {
	if len(password) < 12 || len(password) > 1024 {
		return nil, fmt.Errorf("导出口令需要 12–1024 字节")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Reinsert oldest first on restore; revisions remain local to each database.
	rows, err := tx.Query("SELECT kind,id,updated,body FROM records ORDER BY revision")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// Reserve the authenticated header so AES-GCM can seal the JSON in place.
	plain := backupBuffer{*bytes.NewBuffer(make([]byte, backupHeaderSize, 32<<10))}
	plain.WriteByte('[')
	encoder := json.NewEncoder(&plain)
	count := 0
	for rows.Next() {
		var r backupRecord
		var body []byte
		if err := rows.Scan(&r.Kind, &r.ID, &r.Updated, &body); err != nil {
			return nil, err
		}
		if count == maxBackupRecords {
			return nil, fmt.Errorf("记录数量过多")
		}
		r.Body, err = s.decrypt(r.Kind, r.ID, body)
		if err != nil {
			return nil, err
		}
		if err := validateBackupRecord(r); err != nil {
			return nil, err
		}
		if count > 0 {
			if _, err := plain.Write([]byte(",")); err != nil {
				return nil, err
			}
		}
		if err := encoder.Encode(r); err != nil {
			return nil, err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if _, err := plain.Write([]byte("]")); err != nil {
		return nil, err
	}
	header := plain.Bytes()[:backupHeaderSize]
	copy(header, backupMagic)
	if _, err := rand.Read(header[5:]); err != nil {
		return nil, err
	}
	return backupCipher(password, header[5:21]).Seal(header, header[21:33], plain.Bytes()[backupHeaderSize:], header), nil
}

func backupCipher(password string, salt []byte) cipher.AEAD {
	key := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	block, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCM(block)
	return aead
}

func (s *Store) Import(data []byte, password string) error {
	if len(data) > MaxBackupFileSize || len(data) < backupHeaderSize+16 || string(data[:5]) != backupMagic {
		return fmt.Errorf("备份格式或大小无效；仅支持当前 NWBK2 格式")
	}
	if len(password) > 1024 {
		return fmt.Errorf("口令过长")
	}
	plain, err := backupCipher(password, data[5:21]).Open(nil, data[21:33], data[33:], data[:33])
	if err != nil {
		return fmt.Errorf("口令错误或备份已损坏")
	}
	dec := json.NewDecoder(bytes.NewReader(plain))
	dec.DisallowUnknownFields()
	if token, err := dec.Token(); err != nil || token != json.Delim('[') {
		return fmt.Errorf("备份内容无效")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var occupied bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM records) OR EXISTS(SELECT 1 FROM claims)").Scan(&occupied); err != nil {
		return err
	}
	if occupied {
		return fmt.Errorf("恢复须使用空数据目录，避免覆盖现有记录")
	}
	insert, err := tx.Prepare("INSERT INTO records(kind,id,body,updated,device,summary) VALUES(?,?,?,?,?,?)")
	if err != nil {
		return err
	}
	defer insert.Close()
	for count := 0; dec.More(); count++ {
		if count == maxBackupRecords {
			return fmt.Errorf("记录数量过多")
		}
		var r backupRecord
		if err := dec.Decode(&r); err != nil {
			return fmt.Errorf("备份内容无效: %w", err)
		}
		if err := validateBackupRecord(r); err != nil {
			return err
		}
		if r.Kind == "job" {
			var j domain.Job
			if err := json.Unmarshal(r.Body, &j); err != nil {
				return err
			}
			if j.ID != r.ID || !validRecordID(j.PlanID) || j.RequestID == "" || len(j.RequestID) > 128 {
				return fmt.Errorf("备份作业标识无效")
			}
			if j.FinishedAt == "" {
				recoverJob(&j)
				r.Body, err = json.Marshal(j)
				if err != nil {
					return err
				}
				if len(r.Body) > maxRecord {
					return fmt.Errorf("恢复后的作业超过 16 MiB")
				}
			}
			// Conflicts invalidate the entire restore; never silently drop claims.
			if _, err := tx.Exec("INSERT INTO claims VALUES(?,?,?)", j.PlanID, j.RequestID, j.ID); err != nil {
				return err
			}
		}
		device, summary, err := s.historyMetadata(r.Kind, r.ID, r.Body)
		if err != nil {
			return err
		}
		body, err := s.encrypt(r.Kind, r.ID, r.Body)
		if err != nil {
			return err
		}
		if _, err := insert.Exec(r.Kind, r.ID, body, r.Updated, device, summary); err != nil {
			return err
		}
	}
	if token, err := dec.Token(); err != nil || token != json.Delim(']') {
		return fmt.Errorf("备份内容无效")
	}
	if dec.Decode(new(any)) != io.EOF {
		return fmt.Errorf("备份尾部无效")
	}
	return tx.Commit()
}

func validRecordID(id string) bool {
	if len(id) != 32 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func validateBackupRecord(r backupRecord) error {
	switch r.Kind {
	case "device", "snapshot", "plan", "job", "secret", "sim":
	default:
		return fmt.Errorf("备份记录类型无效")
	}
	if !validRecordID(r.ID) || len(r.Body) > maxRecord || !json.Valid(r.Body) {
		return fmt.Errorf("备份记录无效或超过 16 MiB")
	}
	const layout = "2006-01-02T15:04:05.000000000Z"
	stamp, err := time.Parse(layout, r.Updated)
	if err != nil || stamp.Format(layout) != r.Updated {
		return fmt.Errorf("备份排序时间无效")
	}
	return nil
}
