package contract

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Canonical implements RFC 8785 for slice-1 JSON. Numbers must use integer
// syntax and have magnitude at most 2^53-1 for IEEE-754 interoperability.
func Canonical(value any) ([]byte, error) {
	var out strings.Builder
	if err := writeCanonical(&out, value); err != nil {
		return nil, err
	}
	return []byte(out.String()), nil
}

func compareUTF16(a, b string) int {
	return slices.Compare(utf16.Encode([]rune(a)), utf16.Encode([]rune(b)))
}

func writeCanonical(out *strings.Builder, value any) error {
	encoder := canonicalEncoder{out: out, active: make(map[any]bool)}
	return encoder.write(value)
}

type canonicalEncoder struct {
	out    *strings.Builder
	active map[any]bool
}

func (encoder canonicalEncoder) write(value any) error {
	out := encoder.out
	switch v := value.(type) {
	case nil:
		out.WriteString("null")
	case bool:
		out.WriteString(strconv.FormatBool(v))
	case json.Number:
		const max = 1<<53 - 1
		n, err := v.Int64()
		if err != nil || n < -max || n > max {
			return errors.New("canonical JSON requires a safe integer")
		}
		integer := strconv.FormatInt(n, 10)
		if string(v) != integer && v != "-0" {
			return errors.New("canonical JSON requires integer syntax")
		}
		out.WriteString(integer)
	case string:
		if !utf8.ValidString(v) {
			return errors.New("canonical JSON requires valid Unicode strings")
		}
		writeString(out, v)
	case []any:
		if v == nil {
			out.WriteString("null")
			return nil
		}
		if len(v) != 0 {
			key := struct {
				first *any
				len   int
			}{&v[0], len(v)}
			if encoder.active[key] {
				return errors.New("cyclic canonical JSON array")
			}
			encoder.active[key] = true
			defer delete(encoder.active, key)
		}
		out.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				out.WriteByte(',')
			}
			if err := encoder.write(item); err != nil {
				return err
			}
		}
		out.WriteByte(']')
	case *Object:
		if v == nil {
			out.WriteString("null")
			return nil
		}
		if encoder.active[v] {
			return errors.New("cyclic canonical JSON object")
		}
		encoder.active[v] = true
		defer delete(encoder.active, v)
		fields := slices.Clone(v.Fields)
		slices.SortFunc(fields, func(a, b Field) int { return compareUTF16(a.Name, b.Name) })
		out.WriteByte('{')
		for i, field := range fields {
			if !utf8.ValidString(field.Name) {
				return errors.New("canonical JSON requires valid Unicode member names")
			}
			if i > 0 {
				if field.Name == fields[i-1].Name {
					return errors.New("duplicate canonical JSON member")
				}
				out.WriteByte(',')
			}
			writeString(out, field.Name)
			out.WriteByte(':')
			if err := encoder.write(field.Value); err != nil {
				return err
			}
		}
		out.WriteByte('}')
	default:
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		// The token decoder replaces unpaired surrogate escapes. Reject them
		// before tokenization so they cannot collapse to the same digest.
		if bytes.Contains(data, []byte(`\u`)) && !jsontext.Value(data).IsValid(jsontext.AllowDuplicateNames(true)) {
			return errors.New("canonical JSON requires valid Unicode escapes")
		}
		tree, refusal := parse(data)
		if refusal != nil {
			return refusal
		}
		return encoder.write(tree)
	}
	return nil
}

func writeString(out *strings.Builder, str string) {
	const hex = "0123456789abcdef"
	out.WriteByte('"')
	for _, r := range str {
		switch r {
		case '"', '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case '\b':
			out.WriteString(`\b`)
		case '\t':
			out.WriteString(`\t`)
		case '\n':
			out.WriteString(`\n`)
		case '\f':
			out.WriteString(`\f`)
		case '\r':
			out.WriteString(`\r`)
		default:
			if r < 0x20 {
				out.WriteString(`\u00`)
				out.WriteByte(hex[r>>4])
				out.WriteByte(hex[r&15])
			} else {
				out.WriteRune(r)
			}
		}
	}
	out.WriteByte('"')
}
