package contract

import (
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

var pointerEscape = strings.NewReplacer("~", "~0", "/", "~1")

func pointer(path, name string) string { return path + "/" + pointerEscape.Replace(name) }

func invalid(path, reason string) *Refusal {
	return Refuse(CodeRequestInvalid).WithData(map[string]any{"pointer": path, "reason": reason})
}

func parse(data []byte) (any, *Refusal) {
	if !utf8.Valid(data) {
		return nil, invalid("", "not_json")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var duplicate *Refusal
	value, err := readValue(dec, "", &duplicate)
	if err == nil {
		if _, err = dec.Token(); err == io.EOF {
			return value, duplicate
		}
	}
	return nil, invalid("", "not_json")
}

func readValue(dec *json.Decoder, path string, duplicate **Refusal) (any, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		obj := &Object{path: path}
		seen := make(map[string]bool)
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			name := key.(string)
			if seen[name] && *duplicate == nil {
				*duplicate = invalid(path, "duplicate_member")
			}
			seen[name] = true
			value, err := readValue(dec, pointer(path, name), duplicate)
			if err != nil {
				return nil, err
			}
			obj.Fields = append(obj.Fields, Field{name, value})
		}
		_, err = dec.Token()
		return obj, err
	case json.Delim('['):
		items := []any{}
		for dec.More() {
			value, err := readValue(dec, pointer(path, strconv.Itoa(len(items))), duplicate)
			if err != nil {
				return nil, err
			}
			items = append(items, value)
		}
		_, err = dec.Token()
		return items, err
	default:
		return token, nil
	}
}

func Decode(data []byte, shape *Shape) (any, *Refusal) {
	return DecodeWithReport(data, shape, nil)
}

func DecodeWithReport(data []byte, shape *Shape, report func(*Refusal) *Refusal) (any, *Refusal) {
	value, refusal := parse(data)
	if refusal == nil {
		refusal = shape.validate(value, "")
	}
	if refusal == nil {
		return value, nil
	}
	if report != nil {
		refusal = report(refusal)
	}
	return nil, refusal
}

// DecodeQuery preserves wire order and rejects malformed syntax before checking members.
func DecodeQuery(rawQuery string, shape *Shape) (map[string]string, *Refusal) {
	obj := &Object{}
	values := make(map[string]string)
	var duplicate *Refusal
	for part := range strings.SplitSeq(rawQuery, "&") {
		params, err := url.ParseQuery(part)
		if err != nil {
			return nil, invalid("", "format")
		}
		for name, entries := range params {
			raw := entries[0]
			if !utf8.ValidString(name) || !utf8.ValidString(raw) {
				return nil, invalid("", "format")
			}
			if _, exists := values[name]; exists && duplicate == nil {
				duplicate = invalid(obj.Pointer(name), "duplicate_member")
			}
			values[name] = raw
			var value any = raw
			switch member := shape.member(name); {
			case member != nil && member.Kind == Integer:
				value = json.Number(raw)
			case member != nil && member.Kind == Boolean:
				if raw == "true" || raw == "false" {
					value = raw == "true"
				}
			}
			obj.Fields = append(obj.Fields, Field{name, value})
		}
	}
	if duplicate != nil {
		return nil, duplicate
	}
	if refusal := shape.validateObject(obj, false); refusal != nil {
		return nil, refusal
	}
	return values, nil
}
