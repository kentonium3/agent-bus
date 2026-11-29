package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
)

type FamilyStat struct {
	Name, Owner    string
	Kind           FamilyKind
	Records        int
	LastGeneration uint64
}

type MetaPage struct {
	Items []RecordMeta
	Next  string
}

var (
	ErrNotListable   = errors.New("storage family does not list record metadata")
	ErrUnknownCursor = errors.New("storage record cursor not found")
)

func (s *Store) Registered() []Family {
	return slices.SortedFunc(maps.Values(s.families), func(a, b Family) int {
		return strings.Compare(a.Name, b.Name)
	})
}

func (tx *Tx) FamilyStats() ([]FamilyStat, error) {
	stats := make([]FamilyStat, 0, len(tx.store.families))
	for _, family := range tx.store.Registered() {
		owner, name, _ := strings.Cut(family.Name, "/")
		stat := FamilyStat{Name: family.Name, Owner: owner, Kind: family.Kind}
		err := tx.engine.Scan(owner, name, nil, func(_, raw []byte) (bool, error) {
			stat.Records++
			if family.Kind == Record {
				var stamp struct {
					Generation uint64 `json:"generation"`
				}
				if err := json.Unmarshal(raw, &stamp); err != nil {
					return false, corrupt(owner, name)
				}
				stat.LastGeneration = max(stat.LastGeneration, stamp.Generation)
			}
			return true, nil
		})
		if err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}
	return stats, nil
}

func (tx *Tx) InspectRecords(family, afterID string, limit int) (MetaPage, error) {
	registered, ok := tx.store.families[family]
	if !ok {
		return MetaPage{}, fmt.Errorf("unknown storage family %q: %w", family, fs.ErrNotExist)
	}
	if registered.Kind == Index || family == "storage/"+retryFamily {
		return MetaPage{}, ErrNotListable
	}
	if limit < 1 || limit > 100 {
		return MetaPage{}, errors.New("storage record page limit must be between 1 and 100")
	}
	owner, name, _ := strings.Cut(family, "/")
	page := MetaPage{Items: make([]RecordMeta, 0, limit)}
	found := afterID == ""
	err := tx.engine.Scan(owner, name, nil, func(_, raw []byte) (bool, error) {
		if len(page.Items) == limit {
			page.Next = page.Items[limit-1].ID
			return false, nil
		}
		var meta RecordMeta
		if err := json.Unmarshal(raw, &meta); err != nil {
			return false, corrupt(owner, name)
		}
		if found {
			page.Items = append(page.Items, meta)
		} else {
			found = meta.ID == afterID
		}
		return true, nil
	})
	if err != nil {
		return MetaPage{}, err
	}
	if !found {
		return MetaPage{}, ErrUnknownCursor
	}
	return page, nil
}

func (s *Store) FileBytes() (int64, error) {
	bolt, ok := s.engine.(*Bolt)
	if !ok {
		return 0, nil
	}
	info, err := os.Stat(bolt.db.Path())
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
