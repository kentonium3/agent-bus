package adminsettings

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Failure reasons. Every one is reported under admin_settings_invalid.
const (
	ReasonUnreadable         = "unreadable"
	ReasonUnsafeMode         = "unsafe_mode"
	ReasonSyntax             = "syntax"
	ReasonDuplicateMember    = "duplicate_member"
	ReasonCaseFoldedMember   = "case_folded_member"
	ReasonUnknownMember      = "unknown_member"
	ReasonMissingMember      = "missing_member"
	ReasonWrongType          = "wrong_type"
	ReasonOutOfBounds        = "out_of_bounds"
	ReasonVersionUnsupported = "version_unsupported"
	ReasonHatMismatch        = "hat_mismatch"
	ReasonInvalidID          = "invalid_id"
)

// Failure is one reason the file is refused. Pointer is the JSON pointer of
// the member, and Data carries what the reason needs: the allowed bounds,
// the expected type or value, the byte offset or the path.
// A syntax failure's offset is the 0-based index of the first invalid byte for
// input that is not UTF-8, and encoding/json's count of bytes read otherwise.
type Failure struct {
	Pointer string         `json:"pointer"`
	Reason  string         `json:"reason"`
	Data    map[string]any `json:"data,omitempty"`
}

var (
	slugID    = regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)
	programID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
)

// Parse validates data as the settings file of the bus whose endpoint.json
// names hat. Malformed JSON, or bytes that are not UTF-8, is one failure.
// Otherwise every independently detectable failure is returned, in document
// order, with absent required members last.
func Parse(data []byte, hat string) (*Settings, []Failure) {
	for offset := 0; offset < len(data); {
		r, size := utf8.DecodeRune(data[offset:])
		if r == utf8.RuneError && size == 1 { // encoding/json would silently replace the byte.
			return nil, []Failure{{Pointer: "", Reason: ReasonSyntax, Data: map[string]any{"offset": int64(offset)}}}
		}
		offset += size
	}
	var probe json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		offset := int64(0)
		if syntax := new(json.SyntaxError); errors.As(err, &syntax) {
			offset = syntax.Offset
		}
		return nil, []Failure{{Pointer: "", Reason: ReasonSyntax, Data: map[string]any{"offset": offset}}}
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	root, err := read(decoder)
	if err != nil { // Unreachable after the probe; kept so a decoder change cannot pass bad input.
		return nil, []Failure{{Pointer: "", Reason: ReasonSyntax, Data: map[string]any{"offset": decoder.InputOffset()}}}
	}
	w := &walker{hat: hat}
	file := w.root(root)
	if len(w.failures) != 0 {
		return nil, w.failures
	}
	return &Settings{file: file, raw: slices.Clone(data)}, nil
}

// node is a parsed JSON value that keeps duplicate members and their order.
// An array's members are named by their index.
type node struct {
	kind    string // object, array, string, number, boolean or null
	text    string // the string value or the number literal
	members []member
}

type member struct {
	name  string
	value node
}

func read(decoder *json.Decoder) (node, error) {
	token, err := decoder.Token()
	if err != nil {
		return node{}, err
	}
	switch value := token.(type) {
	case json.Delim:
		out := node{kind: "array"}
		if value == '{' {
			out.kind = "object"
		}
		for decoder.More() {
			name := strconv.Itoa(len(out.members))
			if out.kind == "object" {
				key, err := decoder.Token()
				if err != nil {
					return node{}, err
				}
				name, _ = key.(string)
			}
			child, err := read(decoder)
			if err != nil {
				return node{}, err
			}
			out.members = append(out.members, member{name, child})
		}
		_, err := decoder.Token()
		return out, err
	case string:
		return node{kind: "string", text: value}, nil
	case json.Number:
		return node{kind: "number", text: string(value)}, nil
	case bool:
		return node{kind: "boolean"}, nil
	}
	return node{kind: "null"}, nil
}

type walker struct {
	hat      string
	failures []Failure
}

func (w *walker) fail(pointer, reason string, data map[string]any) {
	w.failures = append(w.failures, Failure{Pointer: pointer, Reason: reason, Data: data})
}

// scan reports the duplicate members of every object in a value the walker
// does not read: an unknown member's value, or one of the wrong type.
func (w *walker) scan(n node, at string) {
	switch n.kind {
	case "object":
		w.object(n, at, nil, func(_ string, value node, here string) { w.scan(value, here) })
	case "array":
		for _, m := range n.members {
			w.scan(m.value, at+pointer(m.name))
		}
	}
}

func (w *walker) wrongType(n node, at, expected string) {
	w.fail(at, ReasonWrongType, map[string]any{"expected": expected})
	w.scan(n, at)
}

// object walks an object in document order and returns the known names it
// saw. A repeated name is reported once. With known set, visit gets only
// those members: one that differs from a single known name only by case is
// reported and then visited under that name, at its own pointer, and any
// other is unknown. With known nil the names are IDs and all are visited.
func (w *walker) object(n node, at string, known []string, visit func(name string, value node, at string)) []string {
	if n.kind != "object" {
		w.wrongType(n, at, "object")
		return nil
	}
	var seen []string
	count := map[string]int{}
	for _, m := range n.members {
		name, here := m.name, at+pointer(m.name)
		if count[name]++; count[name] == 2 {
			w.fail(here, ReasonDuplicateMember, nil)
		}
		if known != nil && !slices.Contains(known, name) {
			var folded []string
			for _, candidate := range known {
				if strings.EqualFold(name, candidate) {
					folded = append(folded, candidate)
				}
			}
			if len(folded) != 1 {
				w.fail(here, ReasonUnknownMember, nil)
				w.scan(m.value, here)
				continue
			}
			name = folded[0]
			w.fail(here, ReasonCaseFoldedMember, map[string]any{"expected": name})
		}
		seen = append(seen, name)
		visit(name, m.value, here)
	}
	return seen
}

// integral reads a JSON number with no fractional part, as the schema's
// "integer" does. Known limitation: the check is in float64, so a literal
// within rounding of an integer, such as 1.0000000000000001 or 1e-400, passes.
func (w *walker) integral(n node, at string) (float64, bool) {
	value, err := strconv.ParseFloat(n.text, 64)
	if n.kind != "number" || err == nil && value != math.Trunc(value) {
		w.wrongType(n, at, "integer")
		return 0, false
	}
	return value, true // An overflowing literal is ±Inf, which every bound refuses.
}

func (w *walker) integer(n node, at string, min, max int) (int, bool) {
	value, ok := w.integral(n, at)
	if ok && (value < float64(min) || value > float64(max)) {
		w.fail(at, ReasonOutOfBounds, map[string]any{"bounds": map[string]int{"min": min, "max": max}})
		return 0, false
	}
	return int(value), ok
}

// timers reads the timers among the known members of a fixed-member
// object. Any other known member goes to other.
func (w *walker) timers(n node, at string, known []string, other func(name string, value node, at string)) Values {
	out := Values{}
	w.object(n, at, known, func(name string, value node, here string) {
		t, ok := timerNamed(name)
		if !ok {
			other(name, value, here)
		} else if v, ok := w.integer(value, here, t.min, t.max); ok {
			out[name] = v
		}
	})
	return out
}

// keyed visits an object whose member names are IDs.
func (w *walker) keyed(n node, at string, id *regexp.Regexp, visit func(name string, value node, at string)) {
	w.object(n, at, nil, func(name string, value node, here string) {
		if !id.MatchString(name) {
			w.fail(here, ReasonInvalidID, map[string]any{"pattern": id.String()})
		}
		visit(name, value, here)
	})
}

func (w *walker) roles(n node, at, group string) map[string]int {
	out := map[string]int{}
	min, max, _ := Bounds(group)
	w.keyed(n, at, slugID, func(role string, value node, here string) {
		if v, ok := w.integer(value, here, min, max); ok {
			out[role] = v
		}
	})
	return out
}

func (w *walker) root(n node) File {
	file := File{Projects: map[string]Project{}, ProgramFloors: map[string]Values{}}
	known := []string{"schema_version", "hat", SourceDefaults, SourceProjects, programFloors, SourceSignalDelivery}
	seen := w.object(n, "", known, func(name string, value node, at string) {
		switch name {
		case "schema_version":
			if version, ok := w.integral(value, at); ok && version != SchemaVersion {
				w.fail(at, ReasonVersionUnsupported, map[string]any{"supported": []int{SchemaVersion}})
			}
		case "hat":
			if value.kind != "string" {
				w.wrongType(value, at, "string")
				break
			}
			if !slugID.MatchString(value.text) {
				w.fail(at, ReasonInvalidID, map[string]any{"pattern": slugID.String()})
			}
			if value.text != w.hat {
				w.fail(at, ReasonHatMismatch, map[string]any{"expected": w.hat})
			}
			file.Hat = value.text
		case SourceDefaults:
			file.Defaults = w.timers(value, at, timerNames(), nil)
		case SourceProjects:
			w.keyed(value, at, slugID, func(project string, entry node, at string) {
				var p Project
				p.Timers = w.timers(entry, at, append(timerNames(), roleLimits, roleCapacity, seatMaximum), func(name string, value node, at string) {
					switch name {
					case roleLimits:
						p.RoleLimits = w.roles(value, at, name)
					case roleCapacity:
						p.RoleCapacity = w.roles(value, at, name)
					default:
						if v, ok := w.integer(value, at, 1, 64); ok {
							p.SeatMaximum = &v
						}
					}
				})
				file.Projects[project] = p
			})
		case programFloors:
			w.keyed(value, at, programID, func(program string, entry node, at string) {
				file.ProgramFloors[program] = w.timers(entry, at, floorNames, nil)
			})
		case SourceSignalDelivery:
			file.SignalDelivery = w.signals(value, at)
		}
	})
	for _, required := range known[:2] {
		if n.kind == "object" && !slices.Contains(seen, required) {
			w.fail(pointer(required), ReasonMissingMember, nil)
		}
	}
	return file
}
