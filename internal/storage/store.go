package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const storeFile = "store.db"

func Create(root string, meta Meta, families []Family, first func(*Store, *Tx) error) (*Store, error) {
	s, ordered, err := newStore(families)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(root, storeFile)
	f, err := platform.CreateOwnerOnly(path)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, errors.Join(err, os.Remove(path))
	}
	engine, err := OpenBolt(path, time.Second)
	if err != nil {
		return nil, errors.Join(err, os.Remove(path))
	}
	s.engine = engine
	if err := s.create(meta, ordered, first); err != nil {
		return nil, errors.Join(err, s.Close(), os.Remove(path))
	}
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
	meta.FormatVersion = 1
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
	s, ordered, err := newStore(families)
	if err != nil {
		return nil, err
	}
	openFile := opts.OpenFile
	if openFile == nil {
		openFile = os.OpenFile
	}
	s.engine, err = openBolt(filepath.Join(root, storeFile), time.Second, openFile, opts.ReadOnly)
	if err != nil {
		return nil, err
	}
	s.clock = opts.Clock
	if err := s.validate(ordered); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) validate(ordered []Family) error {
	tx, err := s.engine.Begin(false)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	raw, err := tx.Get("storage", "meta", []byte("meta"))
	if err != nil {
		return corrupt("storage", "meta")
	}
	decoded, refusal := contract.Decode(raw, &contract.Shape{Kind: contract.ObjectKind, Open: true})
	if refusal != nil {
		return corrupt("storage", "meta")
	}
	value, _ := decoded.(*contract.Object).Get("format_version")
	version, integer := value.(json.Number)
	if !integer || strings.ContainsAny(string(version), ".eE") {
		return corrupt("storage", "meta")
	}
	if version != "1" {
		var from any = version
		if number, err := strconv.Atoi(string(version)); err == nil {
			from = number
		}
		return contract.Refuse(contract.CodeMigrationRequired).WithData(map[string]any{"from_version": from})
	}
	for _, registered := range ordered {
		owner, family, _ := strings.Cut(registered.Name, "/")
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
