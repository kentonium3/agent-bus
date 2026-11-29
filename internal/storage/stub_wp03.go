package storage

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"go.etcd.io/bbolt"
)

type Bolt struct{}

var _ = bbolt.Open
var _ Engine = (*Bolt)(nil)

func Create(root string, meta Meta, families []Family, first func(s *Store, tx *Tx) error) (*Store, error) {
	return nil, contract.ErrNotBuilt
}
func Open(root string, families []Family, opts Options) (*Store, error) {
	return nil, contract.ErrNotBuilt
}
func (s *Store) Close() error                    { return contract.ErrNotBuilt }
func (s *Store) Update(fn func(*Tx) error) error { return contract.ErrNotBuilt }
func (s *Store) View(fn func(*Tx) error) error   { return contract.ErrNotBuilt }

// Owner lends an owner-bound handle once per name. A second call panics.
func (s *Store) Owner(name string) *Owned { panic(contract.ErrNotBuilt) }
func (o *Owned) In(tx *Tx) *Bucket        { panic(contract.ErrNotBuilt) }

// PutRecord stamps generation, revision, created_at, updated_at and last_change.
func (b *Bucket) PutRecord(family string, key []any, rec any) error { return contract.ErrNotBuilt }

// PutIndex accepts nil, a string, or an unsigned integer as its target.
func (b *Bucket) PutIndex(family string, key []any, target any) error { return contract.ErrNotBuilt }
func (b *Bucket) Get(family string, key []any) ([]byte, bool, error) {
	return nil, false, contract.ErrNotBuilt
}
func (b *Bucket) Put(family string, key []any, raw []byte) error { return contract.ErrNotBuilt }
func (b *Bucket) Delete(family string, key []any) error          { return contract.ErrNotBuilt }

// Scan accepts zero through n-1 key parts. An empty prefix scans the family.
func (b *Bucket) Scan(family string, prefix []any, fn func(key []any, raw []byte) error) error {
	return contract.ErrNotBuilt
}

// ScanTo iterates from the start through the inclusive leading-part bound.
func (b *Bucket) ScanTo(family string, upper []any, fn func(key []any, raw []byte) error) error {
	return contract.ErrNotBuilt
}
func (tx *Tx) Reservation(scope []any, key string) (*Reservation, bool, error) {
	return nil, false, contract.ErrNotBuilt
}
func (tx *Tx) Reserve(scope []any, key string, r Reservation) error { return contract.ErrNotBuilt }
func (tx *Tx) Replay(scope []any, key string) error                 { return contract.ErrNotBuilt }
func (tx *Tx) Now() time.Time                                       { panic(contract.ErrNotBuilt) }
func (tx *Tx) SetNow(now time.Time)                                 { panic(contract.ErrNotBuilt) }
func (tx *Tx) Change(change Change)                                 { panic(contract.ErrNotBuilt) }
func (tx *Tx) CurrentChange() Change                                { panic(contract.ErrNotBuilt) }
func (tx *Tx) Generation() uint64                                   { panic(contract.ErrNotBuilt) }
func (tx *Tx) Meta() (Meta, error)                                  { return Meta{}, contract.ErrNotBuilt }

// Wrote reports, after Update returns, whether the transaction committed
// writes, including writes from OnCommitting. It returns false on rollback
// or commit failure. A committing refusal can return an error from Update
// with Wrote still true.
func (tx *Tx) Wrote() bool { panic(contract.ErrNotBuilt) }

// OnCommitting registers a callback run once, before commit, in registration order.
func (tx *Tx) OnCommitting(fn func(*Tx) error) { panic(contract.ErrNotBuilt) }

// OnCommitted publishes in-memory changes after durable commit and before the
// next writer starts. Callbacks run synchronously in registration order. They
// cannot access the transaction or reenter the store.
func (tx *Tx) OnCommitted(fn func()) { panic(contract.ErrNotBuilt) }

func OpenBolt(path string, timeout time.Duration) (*Bolt, error) { return nil, contract.ErrNotBuilt }
func (b *Bolt) Begin(writable bool) (EngineTx, error)            { return nil, contract.ErrNotBuilt }
func (b *Bolt) Close() error                                     { return contract.ErrNotBuilt }
