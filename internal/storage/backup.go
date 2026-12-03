package storage

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"golang.org/x/crypto/argon2"
	"networkworkbench/internal/domain"
)

const (
	maxBackupRecords        = 10000000
	backupMagic             = "NWBK10"
	backupSaltOffset        = len(backupMagic)
	backupNonceOffset       = backupSaltOffset + 16
	backupHeaderSize        = backupNonceOffset + 12
	maxBackupRecord         = maxRecord + 1024
	MaxBackupFileSize int64 = 64 << 30
)

type backupRecord struct {
	Kind    string          `json:"kind"`
	ID      string          `json:"id"`
	Updated string          `json:"updated"`
	Body    json.RawMessage `json:"body"`
}

func backupCipher(password string, salt []byte) cipher.AEAD {
	key := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	block, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCM(block)
	return aead
}

// A fresh salt gives each archive its own key. Sequential nonces authenticate
// ordering; an authenticated empty final frame detects truncation, including
// removal of complete records. The header is AAD for every frame.
func backupNonce(header []byte, sequence uint32) []byte {
	nonce := bytes.Clone(header[backupNonceOffset:backupHeaderSize])
	binary.BigEndian.PutUint32(nonce[8:], sequence)
	return nonce
}
func writeBackupFrame(packer *recordPacker, w io.Writer, aead cipher.AEAD, header []byte, sequence uint32, plain []byte) (int64, error) {
	packed, err := packer.pack(plain)
	if err != nil {
		return 0, err
	}
	body := aead.Seal(nil, backupNonce(header, sequence), packed, header)
	if len(body) > maxBackupRecord+aead.Overhead() {
		return 0, fmt.Errorf("备份记录超过大小限制")
	}
	frame := make([]byte, 4, len(body)+4)
	binary.BigEndian.PutUint32(frame, uint32(len(body)))
	frame = append(frame, body...)
	return io.Copy(w, bytes.NewReader(frame))
}

// ExportTo keeps one consistent transaction and only one plaintext record in
// memory. No aggregate plaintext buffer or 64 MiB archive ceiling is involved.
func (s *Store) ExportTo(ctx context.Context, w io.Writer, password string) error {
	if len(password) < 12 || len(password) > 1024 {
		return fmt.Errorf("导出口令需要 12–1024 字节")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	header := make([]byte, backupHeaderSize)
	copy(header, backupMagic)
	if _, err := rand.Read(header[backupSaltOffset:]); err != nil {
		return err
	}
	aead := backupCipher(password, header[backupSaltOffset:backupNonceOffset])
	if _, err := io.Copy(w, bytes.NewReader(header)); err != nil {
		return err
	}
	tx, err := s.readDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "SELECT kind,id,updated,body FROM records ORDER BY revision")
	if err != nil {
		return err
	}
	defer rows.Close()
	var count uint32
	var packer recordPacker
	total := int64(backupHeaderSize)
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		if count == maxBackupRecords {
			return fmt.Errorf("记录数量过多")
		}
		var r backupRecord
		var body []byte
		if err := rows.Scan(&r.Kind, &r.ID, &r.Updated, &body); err != nil {
			return err
		}
		r.Body, err = s.decrypt(r.Kind, r.ID, body)
		if err != nil {
			return err
		}
		if err := validateBackupRecord(r); err != nil {
			return err
		}
		var plain bytes.Buffer
		encoder := json.NewEncoder(&plain)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(r); err != nil {
			return err
		}
		if plain.Len() > maxBackupRecord {
			return fmt.Errorf("备份记录超过大小限制")
		}
		n, err := writeBackupFrame(&packer, w, aead, header, count, plain.Bytes())
		if err != nil {
			return err
		}
		total += n
		count++
		if total > MaxBackupFileSize-20 {
			return fmt.Errorf("备份超过 64 GiB 上限；请分开保存不同数据目录的归档")
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = writeBackupFrame(&packer, w, aead, header, count, nil)
	return err
}

func (s *Store) ImportFrom(ctx context.Context, reader io.Reader, password string) error {
	if len(password) > 1024 {
		return fmt.Errorf("口令过长")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// A limited reader bounds adversarial files even when the source is a stream.
	source := &io.LimitedReader{R: reader, N: MaxBackupFileSize + 1}
	header := make([]byte, backupHeaderSize)
	if _, err := io.ReadFull(source, header); err != nil || string(header[:backupSaltOffset]) != backupMagic {
		return fmt.Errorf("备份格式无效；仅支持当前 %s 格式", backupMagic)
	}
	aead := backupCipher(password, header[backupSaltOffset:backupNonceOffset])
	tx, err := s.db.BeginTx(ctx, nil)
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
	insert, err := tx.Prepare("INSERT INTO records(kind,id,body,updated,device,summary,pending,identity) VALUES(?,?,?,?,?,?,?,?)")
	if err != nil {
		return err
	}
	defer insert.Close()
	// Canonical event IDs let the existing index prove sequence continuity.
	// No per-job map grows with the archive, including interleaved jobs.
	predecessor, err := tx.Prepare("SELECT EXISTS(SELECT 1 FROM records WHERE kind='event' AND id=?)")
	if err != nil {
		return err
	}
	defer predecessor.Close()
	var packer recordPacker
	for sequence := uint32(0); sequence <= maxBackupRecords; sequence++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		var length uint32
		if err := binary.Read(source, binary.BigEndian, &length); err != nil {
			return fmt.Errorf("备份缺少经过认证的结束记录: %w", err)
		}
		if length < uint32(aead.Overhead()) || length > uint32(maxBackupRecord+aead.Overhead()) {
			return fmt.Errorf("备份记录长度无效")
		}
		body := make([]byte, int(length))
		if _, err := io.ReadFull(source, body); err != nil {
			return fmt.Errorf("备份记录不完整: %w", err)
		}
		packed, err := aead.Open(nil, backupNonce(header, sequence), body, header)
		if err != nil {
			return fmt.Errorf("口令错误或备份已损坏")
		}
		if len(packed) == 0 {
			var extra [1]byte
			n, err := source.Read(extra[:])
			if n != 0 || err != io.EOF || source.N <= 0 {
				return fmt.Errorf("备份尾部或大小无效")
			}
			if err := s.validateJobEvents(tx); err != nil {
				return err
			}
			if err := s.validateSnapshotSources(tx); err != nil {
				return err
			}
			if err := s.recoverJobsTx(tx); err != nil {
				return err
			}
			return tx.Commit()
		}
		if sequence == maxBackupRecords {
			return fmt.Errorf("记录数量过多")
		}
		plain, err := unpackRecord(packed, maxBackupRecord)
		if err != nil {
			return err
		}
		var r backupRecord
		dec := json.NewDecoder(bytes.NewReader(plain))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&r); err != nil {
			return fmt.Errorf("备份内容无效: %w", err)
		}
		if dec.Decode(new(any)) != io.EOF {
			return fmt.Errorf("备份记录尾部无效")
		}
		if err := validateBackupRecord(r); err != nil {
			return err
		}
		if r.Kind == "event" {
			var event jobEvent
			if err := json.Unmarshal(r.Body, &event); err != nil {
				return err
			}
			if event.Event.Sequence < 1 {
				return fmt.Errorf("备份作业事件次序无效")
			}
			if event.Event.Sequence > 1 {
				var exists bool
				if err := predecessor.QueryRow(domain.Hash([]any{event.JobID, event.Event.Sequence - 1})[:32]).Scan(&exists); err != nil {
					return err
				}
				if !exists {
					return fmt.Errorf("备份作业事件次序无效")
				}
			}
		}
		pending := false
		if r.Kind == "job" {
			var j domain.Job
			if err := json.Unmarshal(r.Body, &j); err != nil {
				return err
			}
			if j.ID != r.ID || !domain.ValidID(j.PlanID) || j.RequestID == "" || len(j.RequestID) > 128 {
				return fmt.Errorf("备份作业标识无效")
			}
			if len(j.Events) != 0 || j.EventCount < 0 {
				return fmt.Errorf("备份作业应使用独立事件记录")
			}
			pending = j.FinishedAt == ""
			if _, err := tx.Exec("INSERT INTO claims VALUES(?,?,?)", j.PlanID, j.RequestID, j.ID); err != nil {
				return err
			}
		}
		device, summary, err := s.historyMetadata(r.Kind, r.ID, r.Body, &packer)
		if err != nil {
			return err
		}
		encrypted, err := s.encrypt(r.Kind, r.ID, r.Body, &packer)
		if err != nil {
			return err
		}
		identity, err := s.identityIndex(r.Kind, r.ID, r.Body)
		if err != nil {
			return err
		}
		if _, err := insert.Exec(r.Kind, r.ID, encrypted, r.Updated, device, summary, pending, identity); err != nil {
			return err
		}
		if err := s.syncEndpointOwners(tx, r.Kind, r.ID, r.Body); err != nil {
			return err
		}
		if err := syncReferences(tx, r.Kind, r.ID, r.Body); err != nil {
			return err
		}
	}
	return fmt.Errorf("备份未正常结束")
}

func validateBackupRecord(r backupRecord) error {
	switch r.Kind {
	case "device", "device-create", "snapshot", "source", "plan", "job", "event", "secret", "sim":
	default:
		return fmt.Errorf("备份记录类型无效")
	}
	if !domain.ValidID(r.ID) || len(r.Body) > maxRecord || !json.Valid(r.Body) {
		return fmt.Errorf("备份记录无效或超过 16 MiB")
	}
	if r.Kind == "device" {
		var device domain.Device
		if err := json.Unmarshal(r.Body, &device); err != nil {
			return err
		}
		if device.ID != r.ID {
			return fmt.Errorf("备份设备标识不一致")
		}
		if err := domain.ValidateDevice(device); err != nil {
			return fmt.Errorf("备份设备无效: %w", err)
		}
	}
	const layout = "2006-01-02T15:04:05.000000000Z"
	stamp, err := time.Parse(layout, r.Updated)
	if err != nil || stamp.Format(layout) != r.Updated {
		return fmt.Errorf("备份排序时间无效")
	}
	return nil
}
