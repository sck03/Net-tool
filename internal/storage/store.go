// Package storage keeps all record bodies encrypted within SQLite transactions.
package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gofrs/flock"
	_ "modernc.org/sqlite"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

var ErrNotFound = ports.ErrNotFound

type Store struct {
	db          *sql.DB
	readDB      *sql.DB
	aead        cipher.AEAD
	lock        *flock.Flock
	mu          sync.Mutex
	identityKey []byte
}

func New(directory string, key []byte) (*Store, error) {
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}
	lock := flock.New(filepath.Join(directory, "instance.lock"))
	ok, err := lock.TryLock()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("数据目录已被另一个 NetWorkbench 进程使用")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		lock.Close()
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		lock.Close()
		return nil, err
	}
	db, err := openDatabase(directory, false)
	if err != nil {
		lock.Close()
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, aead: aead, lock: lock}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("networkworkbench/identity-index/v1"))
	s.identityKey = mac.Sum(nil)
	if err = initializeSchema(db); err != nil {
		s.Close()
		return nil, err
	}
	if _, err = db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		s.Close()
		return nil, err
	}
	// Bounded WAL readers leave the serialized writer available during history,
	// source reads and streaming backup.
	s.readDB, err = openDatabase(directory, true)
	if err != nil {
		s.Close()
		return nil, err
	}
	s.readDB.SetMaxOpenConns(2)
	if err = s.recoverJobs(); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

// DSN pragmas run on every physical connection, including replacements after
// cancellation. One-time Exec calls cannot establish connection pool invariants.
func openDatabase(directory string, readOnly bool) (*sql.DB, error) {
	path, err := filepath.Abs(filepath.Join(directory, "metadata.db"))
	if err != nil {
		return nil, err
	}
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	query := url.Values{"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "synchronous(FULL)"}}
	if readOnly {
		query.Set("mode", "ro")
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: query.Encode()}
	return sql.Open("sqlite", dsn.String())
}

func (s *Store) encrypt(kind, id string, b []byte, packer *recordPacker) ([]byte, error) {
	var err error
	b, err = packer.pack(b)
	if err != nil {
		return nil, err
	}
	n := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(n); err != nil {
		return nil, err
	}
	return s.aead.Seal(n, n, b, []byte("networkbench/1/"+kind+"/"+id)), nil
}
func (s *Store) decrypt(kind, id string, b []byte) ([]byte, error) {
	n := s.aead.NonceSize()
	if len(b) < n {
		return nil, fmt.Errorf("加密记录损坏")
	}
	p, err := s.aead.Open(nil, b[:n], b[n:], []byte("networkbench/1/"+kind+"/"+id))
	if err != nil {
		return nil, fmt.Errorf("数据密钥不匹配或记录损坏")
	}
	return unpackRecord(p, maxRecord)
}
func (s *Store) Put(kind, id string, value any) error {
	if kind == "snapshot" || kind == "job" {
		return fmt.Errorf("快照和作业必须通过类型化原子归档接口写入")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var packer recordPacker
	if err = s.putRecord(tx, kind, id, value, &packer); err != nil {
		return err
	}
	return tx.Commit()
}

type recordWriter interface {
	Exec(string, ...any) (sql.Result, error)
}
type recordReader interface{ QueryRow(string, ...any) *sql.Row }

func (s *Store) putRecord(db recordWriter, kind, id string, value any, packer *recordPacker) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(b) > maxRecord {
		return fmt.Errorf("记录超过 16 MiB")
	}
	device, summary, err := s.historyMetadata(kind, id, b, packer)
	if err != nil {
		return err
	}
	identity, err := s.identityIndex(kind, id, b)
	if err != nil {
		return err
	}
	plain := b
	b, err = s.encrypt(kind, id, b, packer)
	if err != nil {
		return err
	}
	_, err = db.Exec("INSERT INTO records(kind,id,body,updated,device,summary,identity) VALUES(?,?,?,?,?,?,?) ON CONFLICT(kind,id) DO UPDATE SET revision=excluded.revision,body=excluded.body,updated=excluded.updated,device=excluded.device,summary=excluded.summary,identity=excluded.identity", kind, id, b, domain.Now(), device, summary, identity)
	if err != nil && identity != nil {
		return fmt.Errorf("设备身份归档失败；同一硬件不可关联多个档案: %w", err)
	}
	if err != nil {
		return err
	}
	if err := s.syncEndpointOwners(db, kind, id, plain); err != nil {
		return err
	}
	return syncReferences(db, kind, id, plain)
}
func (s *Store) Get(kind, id string, value any) error {
	if snap, ok := value.(*domain.Snapshot); kind == "snapshot" && ok {
		return s.loadSnapshot(id, snap)
	}
	return s.getRecord(s.readDB, kind, id, value)
}

func (s *Store) getRecord(db recordReader, kind, id string, value any) error {
	var b []byte
	err := db.QueryRow("SELECT body FROM records WHERE kind=? AND id=?", kind, id).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	b, err = s.decrypt(kind, id, b)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, value)
}
func (s *Store) Records(kind string) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		rows, err := s.readDB.Query("SELECT id,body FROM records WHERE kind=? ORDER BY revision DESC", kind)
		if err != nil {
			yield(nil, err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			var b []byte
			if err = rows.Scan(&id, &b); err != nil {
				yield(nil, err)
				return
			}
			plain, err := s.decrypt(kind, id, b)
			if !yield(plain, err) || err != nil {
				return
			}
		}
		if err = rows.Err(); err != nil {
			yield(nil, err)
		}
	}
}

func (s *Store) ClaimedJob(requestID string) (string, error) {
	var id string
	err := s.db.QueryRow("SELECT job FROM claims WHERE request=?", requestID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}
func (s *Store) Claim(j domain.Job) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var job, plan string
	err = tx.QueryRow("SELECT job,plan FROM claims WHERE request=?", j.RequestID).Scan(&job, &plan)
	if err == nil {
		if plan != j.PlanID {
			return "", fmt.Errorf("请求编号已用于另一计划")
		}
		return job, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	err = tx.QueryRow("SELECT job FROM claims WHERE plan=?", j.PlanID).Scan(&job)
	if err == nil {
		return "", fmt.Errorf("计划已消费，请重新采集和规划")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if _, err = tx.Exec("INSERT INTO claims VALUES(?,?,?)", j.PlanID, j.RequestID, j.ID); err != nil {
		return "", err
	}
	var packer recordPacker
	if err = s.writeJob(tx, j, j.At, &packer); err != nil {
		return "", err
	}
	return j.ID, tx.Commit()
}
func (s *Store) Close() error {
	if s.readDB != nil {
		s.readDB.Close()
	}
	err := s.db.Close()
	e := s.lock.Close()
	if err != nil {
		return err
	}
	return e
}

// Secret records use the same authenticated encryption and have opaque references.
type Secrets struct{ Store *Store }

func (s Secrets) Put(id string, c domain.Credentials) error { return s.Store.Put("secret", id, c) }
func (s Secrets) Get(id string) (domain.Credentials, error) {
	var c domain.Credentials
	err := s.Store.Get("secret", id, &c)
	return c, err
}
