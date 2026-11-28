// Package ports defines the small contracts consumed by application use cases.
package ports

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"networkworkbench/internal/domain"
)

var ErrNotFound = errors.New("记录不存在")

type Session interface {
	// Execute must return when its context is cancelled; shutdown waits for it.
	// Explicit device rejection at a valid prompt uses domain.ErrCommandRejected.
	Execute(context.Context, domain.Step) (string, error)
	Close() error
}
type Connector interface {
	// Open must honor cancellation and release resources on failure.
	Open(context.Context, domain.Device, domain.Endpoint, domain.Credentials) (Session, error)
}

// ValidateConnection checks local transport inputs without opening a stream.
// Connectors that support it let takeover reject malformed keys before closing.
type ConnectionValidator interface {
	ValidateConnection(domain.Endpoint, domain.Credentials) error
}

// Transport failure closes a session; command rejection at a valid prompt does not.
// Closed must be a nonblocking state read, independent of execution and I/O.
type SessionState interface{ Closed() bool }
type DeviceForgetter interface{ Forget(string) }

// Commits the endpoint reference and its encrypted secret together.
type CredentialRepository interface {
	SaveDeviceCredentials(domain.Device, string, domain.Credentials) error
}

type PlatformDetector interface {
	Detect(context.Context, Session) (string, error)
}

// Interactive sessions never interpret prompts, commands, or confirmation replies.
type InteractiveSession interface {
	Position() (cursor, sequence uint64)
	Done() <-chan struct{}
	Read(cursor uint64) (domain.TerminalOutput, error)
	Write(context.Context, uint64, []byte) error
	Resize(context.Context, int, int) error
	Close() error
}
type TerminalConnector interface {
	OpenTerminal(context.Context, domain.Device, domain.Endpoint, domain.Credentials, int, int) (InteractiveSession, error)
}
type Driver interface {
	Version() string
	Collect(context.Context, Session, string) (domain.Snapshot, error)
	Capabilities(domain.Identity, string) []domain.Capability
	ReadCommands() []string
}

// Optional contracts describe implementation support, not device certification.
// A read-only Driver need not provide placeholder write methods.
type ChangePlanner interface {
	Plan(domain.SnapshotView, domain.Intent) (domain.Plan, error)
}
type ConfigPersister interface {
	// Return the verified post-save evidence so the application can store it
	// without repeating device I/O. An error never confirms persistence.
	Persist(context.Context, Session, domain.Snapshot) (domain.Snapshot, error)
}
type ResetDriver interface {
	Reset(domain.SnapshotView) (domain.Plan, error)
	Reboot() domain.Step
	CheckDefault(domain.Snapshot) error
}
type RecordRepository interface {
	Put(kind, id string, value any) error
	Get(kind, id string, value any) error
	// Records streams most recently written first, independent of wall time.
	// Stop iteration before calling another
	// repository method: implementations may hold a database read transaction.
	Records(kind string) iter.Seq2[[]byte, error]
}
type HistoryRepository interface {
	// History returns snapshot/job summaries; an empty device selects all devices.
	// Newest first. The cursor belongs to this kind/device and is not a timestamp.
	History(kind, device, cursor string, limit int) (domain.Page[json.RawMessage], error)
}
type JobRepository interface {
	SaveJob(domain.Job) error
	// JobStatus and Get exclude event bodies. Read events through bounded pages.
	JobStatus(id string) (domain.Job, error)
	JobEvents(id string, after, limit int) (domain.EventPage, error)
	ClaimedJob(requestID string) (string, error)
	Claim(domain.Job) (string, error)
}
type SnapshotRepository interface {
	// ArchiveSnapshot commits the observation, device identity and optional job
	// evidence together. It updates job only after a successful commit.
	ArchiveSnapshot(domain.Snapshot, domain.Device, *domain.Job) error
	SnapshotView(id string) (domain.SnapshotView, error)
	SnapshotSource(id, source string) (string, error)
}
type InventoryRepository interface {
	// The caller supplies a stable creation ID. Replays return the accepted device;
	// deletion keeps the claim so a delayed create cannot resurrect it.
	CreateDevice(domain.Device) (domain.Device, error)
	// DeleteDevice atomically removes the inventory, endpoint ownership and simulator.
	DeleteDevice(string) error
}

type Repository interface {
	InventoryRepository
	RecordRepository
	HistoryRepository
	JobRepository
	SnapshotRepository
	Close() error
}
type Secrets interface {
	Put(string, domain.Credentials) error
	Get(string) (domain.Credentials, error)
}

type MaintenanceRepository interface {
	StorageStats(context.Context) (domain.StorageStats, error)
	PreviewMaintenance(context.Context, []string, []string) (domain.MaintenancePreview, error)
	Maintain(context.Context, []string, []string) (domain.MaintenanceResult, error)
}

type BackupRepository interface {
	ExportTo(context.Context, io.Writer, string) error
	ImportFrom(context.Context, io.Reader, string) error
}
