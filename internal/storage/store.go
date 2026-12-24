package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const storeFile = "store.db"

// ErrLiveJoinIntentCorrupt signals that a restore reset could not import a live
// join intent. The restore candidate update must roll back before retrying.
var ErrLiveJoinIntentCorrupt = errors.New("damaged live join intent")

func Create(root string, meta Meta, families []Family, first func(*Store, *Tx) error) (*Store, error) {
	s, ordered, err := newStore(families)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(root, storeFile)
	unlock, err := LockRoot(root)
	if err != nil {
		return nil, err
	}
	f, err := platform.CreateOwnerOnly(path)
	if err != nil {
		return nil, errors.Join(err, unlock())
	}
	if err := f.Close(); err != nil {
		return nil, errors.Join(err, os.Remove(path), unlock())
	}
	engine, err := openBoltOnce(path, openTimeout, os.OpenFile, false)
	if err != nil {
		return nil, errors.Join(err, os.Remove(path), unlock())
	}
	s.engine = engine
	if err := s.create(meta, ordered, first); err != nil {
		return nil, errors.Join(err, s.Close(), os.Remove(path), unlock())
	}
	engine.unlock = unlock
	return s, nil
}

func (s *Store) create(meta Meta, ordered []Family, first func(*Store, *Tx) error) error {
	engine, err := s.engine.Begin(true)
	if err != nil {
		return err
	}
	defer engine.Rollback()
	for _, owner := range ownerNames {
		if err := engine.CreateOwner(owner); err != nil {
			return err
		}
	}
	for _, registered := range ordered {
		owner, family, _ := strings.Cut(registered.Name, "/")
		if err := engine.CreateFamily(owner, family); err != nil {
			return err
		}
	}
	tx := &Tx{store: s, engine: engine, writable: true, generation: 1, wrote: true}
	tx.SetNow(platform.SystemClock{}.Now())
	tx.Change(Change{By: "command", Name: "controller.configure", Actor: meta.LastChange.Actor})
	meta.RecordMeta = tx.stamp(RecordMeta{ID: "meta"}, 1)
	meta.FormatVersion, meta.IdentityEpoch = CurrentFormat, 1
	if err := tx.writeMeta(meta); err != nil {
		return err
	}
	if first != nil {
		if err := first(s, tx); err != nil {
			return err
		}
	}
	return tx.commit()
}

func Open(root string, families []Family, opts Options) (*Store, error) {
	start := time.Now()
	s, ordered, err := newStore(families)
	if err != nil {
		return nil, err
	}
	openFile := opts.OpenFile
	if openFile == nil {
		openFile = os.OpenFile
	}
	path := filepath.Join(root, storeFile)
	unlock, err := lockRoot(root, opts.ReadOnly)
	if err != nil {
		return nil, err
	}
	if !opts.ReadOnly {
		if err := PendingRestore(root); err != nil {
			return nil, errors.Join(err, unlock())
		}
	}
	s.engine, err = openLockedBolt(path, openTimeout, openFile, opts.ReadOnly, unlock)
	if err != nil {
		return nil, err
	}
	s.clock = opts.Clock
	if err := s.validate(ordered, CurrentFormat); err != nil {
		s.Close()
		return nil, err
	}
	s.recordReopen(start)
	return s, nil
}

func (s *Store) recordReopen(start time.Time) {
	s.reopenTime = time.Since(start)
	s.reopenRecorded = true
}

// ReopenTime reports the measured duration of the strict open. A created store
// reports zero, as can a reopen that completes within one clock tick.
func (s *Store) ReopenTime() time.Duration { return s.reopenTime }

func (s *Store) validate(ordered []Family, format int) error {
	tx, err := s.engine.Begin(false)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	version, err := readFormat(tx)
	if err != nil {
		return err
	}
	if version != format {
		return FormatRequired(version)
	}
	return s.validateFamilies(tx, ordered)
}

func (s *Store) validateFamilies(tx EngineTx, ordered []Family) error {
	for _, registered := range ordered {
		owner, family, _ := strings.Cut(registered.Name, "/")
		if present, err := tx.HasFamily(owner, family); err != nil || !present && !registered.Additive {
			return corrupt(owner, family)
		}
		b := &Bucket{&Owned{s, owner}, &Tx{store: s, engine: tx}}
		if err := b.Scan(family, nil, func(_ []any, value []byte) error {
			if _, refusal := contract.Decode(value, registered.Shape); refusal != nil {
				return refusal
			}
			return nil
		}); err != nil {
			return corrupt(owner, family)
		}
	}
	return nil
}

func corrupt(owner, family string) *contract.Refusal {
	return contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"bucket": owner, "family": family})
}

func (s *Store) Close() error { return s.engine.Close() }

// Owner lends an owner-bound handle once per name.
func (s *Store) Owner(name string) *Owned {
	s.ownerMu.Lock()
	defer s.ownerMu.Unlock()
	if owned, known := s.owners[name]; !known || owned != nil {
		panic(fmt.Sprintf("unknown or already claimed storage owner %q", name))
	}
	owned := &Owned{s, name}
	s.owners[name] = owned
	return owned
}

func (o *Owned) In(tx *Tx) *Bucket {
	if o.store != tx.store {
		panic("storage handle belongs to a different store")
	}
	return &Bucket{o, tx}
}
