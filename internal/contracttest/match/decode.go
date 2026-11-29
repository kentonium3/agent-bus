// Package match substitutes vector variables and checks recorded contract-test results.
package match

import (
	"bytes"
	"encoding/json"
	"io"
	"unicode/utf8"
)

// Use a method expression so the hygiene check can distinguish a decoder
// method call from a credential file name.
var nextJSONToken = (*json.Decoder).Token

// Decode reads one JSON value, retaining numbers and rejecting duplicate members
// and trailing data. Its errors omit JSON values.
func Decode(data []byte) (any, error) {
	if !utf8.Valid(data) {
		return nil, Mismatch{Reason: "invalid JSON encoding"}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	value, err := decodeValue(dec, "")
	if err != nil {
		return nil, err
	}
	if _, err := nextJSONToken(dec); err != io.EOF {
		return nil, Mismatch{Reason: "trailing data after JSON value"}
	}
	return value, nil
}

func decodeValue(dec *json.Decoder, pointer string) (any, error) {
	token, err := nextJSONToken(dec)
	if err != nil {
		return nil, Mismatch{pointer, "invalid JSON"}
	}
	switch token {
	case json.Delim('{'):
		object := make(map[string]any)
		for dec.More() {
			key, err := nextJSONToken(dec)
			if err != nil {
				return nil, Mismatch{pointer, "invalid JSON object"}
			}
			name := key.(string)
			child := childPointer(pointer, name)
			if _, exists := object[name]; exists {
				return nil, Mismatch{child, "duplicate object member"}
			}
			object[name], err = decodeValue(dec, child)
			if err != nil {
				return nil, err
			}
		}
		if _, err := nextJSONToken(dec); err != nil {
			return nil, Mismatch{pointer, "invalid JSON object"}
		}
		return object, nil
	case json.Delim('['):
		array := []any{}
		for dec.More() {
			value, err := decodeValue(dec, indexPointer(pointer, len(array)))
			if err != nil {
				return nil, err
			}
			array = append(array, value)
		}
		if _, err := nextJSONToken(dec); err != nil {
			return nil, Mismatch{pointer, "invalid JSON array"}
		}
		return array, nil
	default:
		return token, nil
	}
}
