// Package keylayout encodes and decodes keys for the slice-1 store families.
package keylayout

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// PartKind identifies the type of one part of a store key.
type PartKind int

const (
	// PartString is a non-empty UTF-8 string without NUL bytes.
	PartString PartKind = iota
	// PartUint64 is an eight-byte big-endian unsigned integer.
	PartUint64
)

// ErrUnknownFamily indicates a bucket and family with no registered layout.
var ErrUnknownFamily = errors.New("unknown store family")

// These layouts follow the Stored records section of the slice-1 surfaces contract.
var layouts = map[string]map[string][]PartKind{
	"storage": {
		"meta":       {PartString},
		"migrations": {PartUint64},
		"retry_keys": {PartString},
	},
	"identity": {
		"credentials":        {PartString},
		"credential_by_hash": {PartString},
		"registration_keys":  {PartString},
		"lockouts":           {PartString},
	},
	"governance": {
		"projects":       {PartString},
		"roles":          {PartString, PartString},
		"policies":       {PartString, PartUint64},
		"policy_current": {PartString},
		"approvals":      {PartString},
		"programs":       {PartString},
	},
	"membership": {
		"agents":                  {PartString},
		"join_intents":            {PartString},
		"sessions":                {PartString},
		"session_by_conversation": {PartString, PartString, PartString, PartString},
		"acknowledgements":        {PartString, PartString},
		"seats":                   {PartString},
		"deadlines":               {PartUint64, PartString, PartString},
		"seat_numbers":            {PartString, PartString},
		"join_seats":              {PartString},
	},
	"messaging": {
		"capacity":    {PartString, PartString, PartString},
		"messages":    {PartUint64},
		"message_ids": {PartString},
		"deliveries":  {PartString},
		"inbox":       {PartString, PartUint64, PartString},
		"cursors":     {PartString},
		"obligations": {PartString, PartString},
		"deadlines":   {PartUint64, PartString, PartString},
	},
	"manager": {
		"alerts":         {PartString, PartString, PartUint64},
		"commitments":    {PartString, PartString},
		"operator_steps": {PartString, PartString},
		"lead_absence":   {PartString},
		"waits":          {PartString, PartString},
		"signals":        {PartString},
	},
	"status": {
		"observations": {PartString, PartString},
		"counters":     {PartString},
	},
}

// Layout returns an independently owned copy of the key part types.
func Layout(bucket, family string) ([]PartKind, error) {
	layout, ok := layouts[bucket][family]
	if !ok {
		return nil, fmt.Errorf("%s/%s: %w", bucket, family, ErrUnknownFamily)
	}
	return slices.Clone(layout), nil
}

// Encode validates a typed key and joins its encoded parts with NUL separators.
// A json.Number part must be a plain decimal integer token containing only
// digits, with no sign, exponent, or fraction.
func Encode(bucket, family string, key []any) ([]byte, error) {
	return encode(bucket, family, key, false)
}

// EncodeLeading encodes zero or more leading parts without a trailing separator.
func EncodeLeading(bucket, family string, key []any) ([]byte, error) {
	return encode(bucket, family, key, true)
}

func encode(bucket, family string, key []any, leading bool) ([]byte, error) {
	layout, ok := layouts[bucket][family]
	if !ok {
		return nil, fmt.Errorf("%s/%s key %v: %w", bucket, family, key, ErrUnknownFamily)
	}
	if len(key) > len(layout) || !leading && len(key) != len(layout) {
		return nil, fmt.Errorf("%s/%s key %v: got %d parts, want %d", bucket, family, key, len(key), len(layout))
	}

	var raw []byte
	for i, value := range key {
		if i > 0 {
			raw = append(raw, 0)
		}
		switch layout[i] {
		case PartString:
			part, ok := value.(string)
			if !ok || part == "" || !utf8.ValidString(part) || strings.IndexByte(part, 0) >= 0 {
				return nil, invalidPart(bucket, family, key, layout, i, "must be a non-empty UTF-8 string without NUL")
			}
			raw = append(raw, part...)
		case PartUint64:
			part, ok := asUint64(value)
			if !ok {
				return nil, invalidPart(bucket, family, key, layout, i, "is not an accepted uint64")
			}
			raw = binary.BigEndian.AppendUint64(raw, part)
		}
	}
	return raw, nil
}

func invalidPart(bucket, family string, key []any, layout []PartKind, index int, reason string) error {
	// Preserve the padded key shown in invalid scan bound diagnostics.
	if len(key) < len(layout) {
		key = slices.Clone(key)
		for _, kind := range layout[len(key):] {
			if kind == PartString {
				key = append(key, "_")
			} else {
				key = append(key, uint64(0))
			}
		}
	}
	return fmt.Errorf("%s/%s key %v: part %d %s", bucket, family, key, index+1, reason)
}

func asUint64(value any) (uint64, bool) {
	switch n := value.(type) {
	case uint64:
		return n, true
	case int:
		if n >= 0 {
			return uint64(n), true
		}
	case int64:
		if n >= 0 {
			return uint64(n), true
		}
	case json.Number:
		number, err := strconv.ParseUint(string(n), 10, 64)
		return number, err == nil
	case float64:
		if n >= 0 && n < 1<<53 && math.Trunc(n) == n {
			return uint64(n), true
		}
	}
	return 0, false
}

// Decode validates an encoded key and returns its string and uint64 parts.
func Decode(bucket, family string, raw []byte) ([]any, error) {
	layout, ok := layouts[bucket][family]
	if !ok {
		return nil, fmt.Errorf("%s/%s key %x: %w", bucket, family, raw, ErrUnknownFamily)
	}
	key := make([]any, 0, len(layout))
	remaining := raw
	for i, kind := range layout {
		if i > 0 {
			if len(remaining) == 0 || remaining[0] != 0 {
				return nil, fmt.Errorf("%s/%s key %x: missing separator before part %d", bucket, family, raw, i+1)
			}
			remaining = remaining[1:]
		}
		switch kind {
		case PartString:
			end := bytes.IndexByte(remaining, 0)
			if end == -1 {
				end = len(remaining)
			}
			part := remaining[:end]
			if len(part) == 0 || !utf8.Valid(part) {
				return nil, fmt.Errorf("%s/%s key %x: part %d must be a non-empty UTF-8 string", bucket, family, raw, i+1)
			}
			key = append(key, string(part))
			remaining = remaining[end:]
		case PartUint64:
			if len(remaining) < 8 {
				return nil, fmt.Errorf("%s/%s key %x: truncated uint64 in part %d", bucket, family, raw, i+1)
			}
			key = append(key, binary.BigEndian.Uint64(remaining))
			remaining = remaining[8:]
		}
	}
	if len(remaining) != 0 {
		return nil, fmt.Errorf("%s/%s key %x: trailing bytes", bucket, family, raw)
	}
	return key, nil
}
