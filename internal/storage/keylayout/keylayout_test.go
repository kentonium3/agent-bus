package keylayout

import (
	"encoding/json"
	"errors"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSchemaLayouts(t *testing.T) {
	files, err := filepath.Glob("../../../docs/design/slice-1-contracts/schemas/store/*.schema.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("find store schemas: %v (%d files)", err, len(files))
	}
	schemas := make(map[string]bool, len(files))
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".schema.json")
		bucket, family, ok := strings.Cut(name, "-")
		if !ok {
			t.Fatalf("unexpected schema filename %s", name)
		}
		if _, err := Layout(bucket, family); err != nil {
			t.Errorf("schema %s has no layout: %v", name, err)
		}
		schemas[name] = true
	}
	for bucket, families := range layouts {
		for family := range families {
			if !schemas[bucket+"-"+family] {
				t.Errorf("layout %s/%s has no schema", bucket, family)
			}
		}
	}
}

func TestRoundTrips(t *testing.T) {
	for bucket, families := range map[string]map[string]string{
		"storage":    {"meta": "S", "migrations": "U", "retry_keys": "S"},
		"identity":   {"credentials": "S", "credential_by_hash": "S", "registration_keys": "S", "lockouts": "S"},
		"governance": {"projects": "S", "roles": "SS", "policies": "SU", "policy_current": "S", "approvals": "S", "programs": "S"},
		"membership": {"agents": "S", "join_intents": "S", "sessions": "S", "session_by_conversation": "SSSS", "acknowledgements": "SS", "seats": "S", "deadlines": "USS",
			"seat_numbers": "SS", "join_seats": "S"},
		"messaging": {"messages": "U", "message_ids": "S", "deliveries": "S", "inbox": "SUS", "cursors": "S", "obligations": "SS", "deadlines": "USS"},
		"manager":   {"alerts": "SSU"},
		"status":    {"observations": "SS", "counters": "S"},
	} {
		for family, shape := range families {
			t.Run(bucket+"/"+family, func(t *testing.T) {
				var key []any
				for i, part := range shape {
					if part == 'U' {
						key = append(key, uint64(0x0000FF0000000100))
					} else {
						key = append(key, "clé"+string(rune('A'+i)))
					}
				}
				raw, err := Encode(bucket, family, key)
				if err != nil {
					t.Fatal(err)
				}
				got, err := Decode(bucket, family, raw)
				if err != nil || !reflect.DeepEqual(got, key) {
					t.Fatalf("Decode = %v, %v, want %v", got, err, key)
				}
				for i, part := range key {
					if _, ok := part.(string); ok {
						key[i] = ""
						if _, err := Encode(bucket, family, key); err == nil {
							t.Errorf("Encode accepted empty string at part %d", i)
						}
						key[i] = part
					}
				}
			})
		}
	}
}

func TestIntegerEncoding(t *testing.T) {
	for _, input := range []any{uint64(256), int(256), int64(256), json.Number("256"), float64(256)} {
		raw, err := Encode("messaging", "messages", []any{input})
		want := []byte{0, 0, 0, 0, 0, 0, 1, 0}
		if err != nil || !reflect.DeepEqual(raw, want) {
			t.Errorf("Encode(%T) = %x, %v, want %x", input, raw, err, want)
		}
	}
	raw, err := Encode("governance", "policies", []any{"policy", json.Number("18446744073709551615")})
	want := []byte{'p', 'o', 'l', 'i', 'c', 'y', 0, 255, 255, 255, 255, 255, 255, 255, 255}
	if err != nil || !reflect.DeepEqual(raw, want) {
		t.Fatalf("Encode = %x, %v, want %x", raw, err, want)
	}
}

func TestEncodeRejectsMalformedParts(t *testing.T) {
	tests := []struct {
		name string
		key  []any
	}{
		{"wrong count", []any{"policy"}},
		{"NUL", []any{"pol\x00icy", uint64(0)}},
		{"empty string", []any{"", uint64(0)}},
		{"invalid UTF-8", []any{"\xff", uint64(0)}},
		{"negative int", []any{"policy", -1}},
		{"negative int64", []any{"policy", int64(-1)}},
		{"fractional float64", []any{"policy", 1.5}},
		{"negative float64", []any{"policy", -1.0}},
		{"float64 at precision limit", []any{"policy", float64(1 << 53)}},
		{"NaN", []any{"policy", math.NaN()}},
		{"infinity", []any{"policy", math.Inf(1)}},
		{"float32", []any{"policy", float32(1)}},
		{"fractional JSON number", []any{"policy", json.Number("1.5")}},
		{"JSON number with exponent", []any{"policy", json.Number("1e3")}},
		{"JSON number with zero fractional part", []any{"policy", json.Number("1.0")}},
		{"out of range JSON number", []any{"policy", json.Number("18446744073709551616")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Encode("governance", "policies", tt.key); err == nil {
				t.Fatal("Encode accepted invalid key")
			}
		})
	}
}

func TestDecodeRejectsMalformedKeys(t *testing.T) {
	tests := []struct {
		name           string
		bucket, family string
		raw            []byte
	}{
		{"trailing bytes", "messaging", "messages", make([]byte, 9)},
		{"missing separator", "membership", "deadlines", []byte("\x00\x00\x00\x00\x00\x00\x00\x01a\x00b")},
		{"truncated uint64", "messaging", "messages", make([]byte, 7)},
		{"invalid UTF-8", "identity", "credentials", []byte{0xff}},
		{"empty string", "identity", "credentials", nil},
		{"empty final segment", "governance", "roles", []byte("role\x00")},
		{"extra separator", "governance", "roles", []byte("role\x00\x00name")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Decode(tt.bucket, tt.family, tt.raw); err == nil {
				t.Fatal("Decode accepted invalid key")
			}
		})
	}
}

func TestUnknownFamily(t *testing.T) {
	_, layoutErr := Layout("identity", "missing")
	_, encodeErr := Encode("missing", "credentials", nil)
	_, decodeErr := Decode("messaging", "credentials", nil)
	for _, err := range []error{layoutErr, encodeErr, decodeErr} {
		if !errors.Is(err, ErrUnknownFamily) {
			t.Errorf("got %v, want ErrUnknownFamily", err)
		}
	}
}

func TestLayoutCanBeModifiedIndependently(t *testing.T) {
	layout, err := Layout("governance", "policies")
	if err != nil || !reflect.DeepEqual(layout, []PartKind{PartString, PartUint64}) {
		t.Fatalf("Layout = %v, %v", layout, err)
	}
	layout[0] = PartUint64
	again, err := Layout("governance", "policies")
	if err != nil || again[0] != PartString {
		t.Fatalf("Layout after modifying result = %v, %v", again, err)
	}
}
