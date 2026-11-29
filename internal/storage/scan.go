package storage

import (
	"bytes"
	"errors"
	"slices"

	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
)

// leadingKey extends the key with valid filler parts so both full and partial
// keys use exactly the same validation and encoding.
func leadingKey(owner, family string, layout []keylayout.PartKind, parts []any) ([]byte, error) {
	if len(parts) == 0 {
		return nil, nil
	}
	full := slices.Clone(parts)
	suffixBytes := 0
	for _, kind := range layout[len(parts):] {
		if kind == keylayout.PartString {
			full = append(full, "_")
			suffixBytes += 2
		} else {
			full = append(full, uint64(0))
			suffixBytes += 9
		}
	}
	raw, err := keylayout.Encode(owner, family, full)
	if err != nil {
		return nil, err
	}
	return raw[:len(raw)-suffixBytes], nil
}

// Scan accepts zero through n-1 parts. Collect entries before writing to the
// scanned family, since writes can invalidate the cursor.
func (b *Bucket) Scan(family string, prefix []any, fn func([]any, []byte) error) error {
	return b.scan(family, prefix, false, fn)
}

// ScanTo reads from the beginning through the inclusive leading-part bound.
// Collect entries before writing to the scanned family.
func (b *Bucket) ScanTo(family string, upper []any, fn func([]any, []byte) error) error {
	return b.scan(family, upper, true, fn)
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
	encoded, err := leadingKey(owner, family, layout, bound)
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
			leading, err := leadingKey(owner, family, layout, parts[:n])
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
