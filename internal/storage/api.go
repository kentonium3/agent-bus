package storage

import (
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type FamilyKind uint8

const (
	Record FamilyKind = iota
	Index
)

type Family struct {
	Name     string // qualified by owner, as owner/family
	Kind     FamilyKind
	Shape    *contract.Shape
	Additive bool // May be absent in older stores; never set for a frozen format-3 or earlier family.
}
type Meta struct {
	RecordMeta
	FormatVersion         int    `json:"format_version"`
	Hat                   string `json:"hat"`
	BusOrigin             string `json:"bus_origin"`
	IdentityEpoch         uint64 `json:"identity_epoch,omitempty"`
	LastRestoreGeneration uint64 `json:"last_restore_generation,omitempty"`
}
type RecordMeta struct {
	SchemaVersion int    `json:"schema_version"`
	ID            string `json:"id"`
	Revision      uint64 `json:"revision"`
	Generation    uint64 `json:"generation"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
	LastChange    Change `json:"last_change"`
}
type Change struct {
	By    string  `json:"by"`
	Name  string  `json:"name"`
	Actor *string `json:"actor"`
}
type Options struct {
	Clock    platform.Clock
	OpenFile func(string, int, os.FileMode) (*os.File, error)
	ReadOnly bool // Open an existing store with a shared lock and disallow writes.
}
type Store struct {
	engine   Engine
	families map[string]Family
	owners   map[string]*Owned
	ownerMu  sync.Mutex
	writerMu sync.Mutex // keeps post-commit callbacks in writer order
	clock    platform.Clock

	reopenTime     time.Duration
	reopenRecorded bool
}
type Owned struct {
	store *Store
	name  string
}
type Bucket struct {
	owner *Owned
	tx    *Tx
}
type Tx struct {
	store           *Store
	engine          EngineTx
	now             time.Time
	change          Change
	generation      uint64
	writable, wrote bool
	committed       bool
	rolledBack      bool
	onCommitting    []func(*Tx) error
	onCommitted     []func()
	scratch         map[any]any

	skipEmptyCommit bool
	migration       bool
	migrationSource *Store
	migrationEpoch  uint64
	rules           []string
}

// Reservation describes a stored retry receipt. Reserve sets State to
// "committed", CommittedAt to the transaction time at millisecond precision,
// and Replays to zero. Replay increments only the stored replay count.
type Reservation struct {
	Operation    string
	IntentSHA256 string
	Owner        string
	State        string
	Result       ReservedResult
	CommittedAt  time.Time
	Replays      uint64
}
type ReservedResult struct {
	Status     string          `json:"status"`
	Code       string          `json:"code"`
	HTTPStatus int             `json:"http_status"`
	Data       json.RawMessage `json:"data"`
}

// Engine is the persistence adapter. EngineTx addresses raw nested buckets;
// component code has access only to an owner-bound Bucket.
type Engine interface {
	Begin(writable bool) (EngineTx, error)
	Close() error
}
type EngineTx interface {
	CreateOwner(owner string) error // Creates a bucket even if it has no registered families.
	CreateFamily(owner, family string) error
	HasFamily(owner, family string) (bool, error)
	Get(owner, family string, key []byte) ([]byte, error)
	Put(owner, family string, key, value []byte) error
	Delete(owner, family string, key []byte) error
	Scan(owner, family string, start []byte, fn func(key, value []byte) (more bool, err error)) error
	LastKey(owner, family string) ([]byte, error)
	Commit() error
	Rollback() error
}
