package match

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

// Mismatch identifies the JSON pointer or expectation field and a safe reason
// for a failure. Reasons omit string values from the compared documents.
type Mismatch struct{ Pointer, Reason string }

// Error reports the location and reason of a failed match.
func (m Mismatch) Error() string {
	if m.Pointer == "" {
		return m.Reason
	}
	return strconv.Quote(m.Pointer) + ": " + m.Reason
}

// Equal compares decoded JSON with exact object members, array order and
// lengths, and numeric equality by decimal value. The first difference is
// reported in deterministic pointer order.
func Equal(a, b any) (ok bool, diff Mismatch) {
	diff = compare(a, b, "")
	return diff.Reason == "", diff
}

func compare(a, b any, ptr string) Mismatch {
	ak, bk := kind(a), kind(b)
	if ak != bk {
		return Mismatch{ptr, "kind differs (" + ak + " vs " + bk + ")"}
	}
	switch av := a.(type) {
	case map[string]any:
		bv := b.(map[string]any)
		expected, actual := slices.Sorted(maps.Keys(av)), slices.Sorted(maps.Keys(bv))
		for i := 0; i < len(expected) || i < len(actual); i++ {
			switch {
			case i == len(actual) || (i < len(expected) && expected[i] < actual[i]):
				return Mismatch{childPointer(ptr, expected[i]), "member missing"}
			case i == len(expected) || actual[i] < expected[i]:
				return Mismatch{childPointer(ptr, actual[i]), "extra member"}
			}
		}
		for _, key := range expected {
			if diff := compare(av[key], bv[key], childPointer(ptr, key)); diff.Reason != "" {
				return diff
			}
		}
	case []any:
		bv := b.([]any)
		if len(av) != len(bv) {
			return Mismatch{ptr, fmt.Sprintf("array length differs (%d vs %d)", len(av), len(bv))}
		}
		for i := range av {
			if diff := compare(av[i], bv[i], indexPointer(ptr, i)); diff.Reason != "" {
				return diff
			}
		}
	case json.Number:
		if !equalNumbers(string(av), string(b.(json.Number))) {
			return Mismatch{ptr, "number differs"}
		}
	case string:
		bv := b.(string)
		if av != bv {
			return Mismatch{ptr, fmt.Sprintf("string differs (len %d vs %d)", len(av), len(bv))}
		}
	case bool:
		if av != b.(bool) {
			return Mismatch{ptr, "boolean differs"}
		}
	case nil:
	default:
		return Mismatch{ptr, "unsupported JSON kind"}
	}
	return Mismatch{}
}

func equalNumbers(a, b string) bool {
	// Rat expands powers of ten and limits their magnitude. Compare decimal
	// coefficients and exponents directly when that expansion could be large.
	if !wideExponent(a) && !wideExponent(b) {
		left, leftOK := new(big.Rat).SetString(a)
		right, rightOK := new(big.Rat).SetString(b)
		if leftOK && rightOK {
			return left.Cmp(right) == 0
		}
	}
	if !json.Valid([]byte(a)) || !json.Valid([]byte(b)) {
		return false
	}
	left, leftExponent := decimalParts(a)
	right, rightExponent := decimalParts(b)
	return left == right && leftExponent.Cmp(rightExponent) == 0
}

func wideExponent(number string) bool {
	i := strings.IndexAny(number, "eE")
	return i >= 0 && len(strings.TrimLeft(number[i+1:], "+-0")) > 4
}

func decimalParts(number string) (string, *big.Int) {
	exponent := new(big.Int)
	if i := strings.IndexAny(number, "eE"); i >= 0 {
		exponent.SetString(number[i+1:], 10)
		number = number[:i]
	}
	digits, negative := strings.CutPrefix(number, "-")
	integer, fraction, _ := strings.Cut(digits, ".")
	digits = strings.TrimLeft(integer+fraction, "0")
	if digits == "" {
		return "", new(big.Int)
	}
	coefficient := strings.TrimRight(digits, "0")
	exponent.Add(exponent, big.NewInt(int64(len(digits)-len(coefficient)-len(fraction))))
	if negative {
		coefficient = "-" + coefficient
	}
	return coefficient, exponent
}

func kind(v any) string {
	switch v.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case json.Number:
		return "number"
	case string:
		return "string"
	case bool:
		return "boolean"
	case nil:
		return "null"
	default:
		return "unsupported"
	}
}

func cloneJSON(v any) any {
	switch v := v.(type) {
	case map[string]any:
		copy := make(map[string]any, len(v))
		for key, item := range v {
			copy[key] = cloneJSON(item)
		}
		return copy
	case []any:
		copy := make([]any, len(v))
		for i, item := range v {
			copy[i] = cloneJSON(item)
		}
		return copy
	default:
		return v
	}
}
