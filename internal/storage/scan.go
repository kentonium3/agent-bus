package storage

import (
	"bytes"
	"errors"

	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
)

// Scan accepts zero through n-1 parts. Collect entries before writing to the
// scanned family, since writes can invalidate the cursor.
func (b *Bucket) Scan(family string, prefix []any, fn func([]any, []byte) error) error {
	return b.scan(family, prefix, false, fn)
}

// DeleteScanned collects matching keys in scan order before deleting any of
// them. A nil selector matches every row.
func (b *Bucket) DeleteScanned(family string, selectKey func([]any, []byte) (bool, error)) error {
	var keys [][]any
	if err := b.Scan(family, nil, func(key []any, raw []byte) error {
		if selectKey != nil {
			match, err := selectKey(key, raw)
			if err != nil || !match {
				return err
			}
		}
		keys = append(keys, key)
		return nil
	}); err != nil {
		return err
	}
	for _, key := range keys {
		if err := b.Delete(family, key); err != nil {
			return err
		}
	}
	return nil
}

// ScanTo reads from the beginning through the inclusive leading-part bound.
// Collect entries before writing to the scanned family.
func (b *Bucket) ScanTo(family string, upper []any, fn func([]any, []byte) error) error {
	return b.scan(family, upper, true, fn)
}

// ScanFrom reads in ascending order from the inclusive leading-part bound.
// Collect entries before writing to the scanned family.
func (b *Bucket) ScanFrom(family string, lower []any, fn func([]any, []byte) error) error {
	if _, err := b.family(family); err != nil {
		return err
	}
	if len(lower) == 0 {
		return errors.New("invalid storage scan key length")
	}
	owner := b.owner.name
	start, err := keylayout.EncodeLeading(owner, family, lower)
	if err != nil {
		return err
	}
	return b.tx.engine.Scan(owner, family, start, func(key, value []byte) (bool, error) {
		parts, err := keylayout.Decode(owner, family, key)
		if err != nil {
			return false, err
		}
		return true, fn(parts, value)
	})
}

func (b *Bucket) scan(family string, bound []any, through bool, fn func([]any, []byte) error) error {
	if _, err := b.family(family); err != nil {
		return err
	}
	owner := b.owner.name
	layout, err := keylayout.Layout(owner, family)
	if err != nil {
		return err
	}
	n := len(bound)
	if n > len(layout) || through && n == 0 || !through && n == len(layout) {
		return errors.New("invalid storage scan key length")
	}
	var start []byte
	encoded, err := keylayout.EncodeLeading(owner, family, bound)
	if err != nil {
		return err
	}
	if !through && n != 0 {
		start = append(encoded, 0)
	}
	return b.tx.engine.Scan(owner, family, start, func(key, value []byte) (bool, error) {
		if !bytes.HasPrefix(key, start) {
			return false, nil
		}
		parts, err := keylayout.Decode(owner, family, key)
		if err != nil {
			return false, err
		}
		if through {
			leading, err := keylayout.EncodeLeading(owner, family, parts[:n])
			if err != nil || bytes.Compare(leading, encoded) > 0 {
				return false, err
			}
		}
		return true, fn(parts, value)
	})
}

// LastKey returns the highest encoded key in the family, or nil if empty.
func (b *Bucket) LastKey(family string) ([]any, error) {
	if _, err := b.family(family); err != nil {
		return nil, err
	}
	key, err := b.tx.engine.LastKey(b.owner.name, family)
	if err != nil || key == nil {
		return nil, err
	}
	return keylayout.Decode(b.owner.name, family, key)
}
