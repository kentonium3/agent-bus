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
// names hat. Malformed JSON is one failure. Otherwise every independently
// detectable failure is returned, in document order, with absent required
// members last.
func Parse(data []byte, hat string) (*Settings, []Failure) {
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
			var name string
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
			if out.kind == "object" {
				out.members = append(out.members, member{name, child})
			}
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

// object visits every member of an object, duplicates included, and returns
// the names it saw.
func (w *walker) object(n node, at string, visit func(name string, value node, at string)) []string {
	if n.kind != "object" {
		w.fail(at, ReasonWrongType, map[string]any{"expected": "object"})
		return nil
	}
	var seen []string
	for _, m := range n.members {
		here := at + pointer(m.name)
		if slices.Contains(seen, m.name) {
			w.fail(here, ReasonDuplicateMember, nil)
		}
		seen = append(seen, m.name)
		visit(m.name, m.value, here)
	}
	return seen
}

// unknown reports a member that is not one of known.
func (w *walker) unknown(name, at string, known []string) {
	for _, candidate := range known {
		if strings.EqualFold(name, candidate) {
			w.fail(at, ReasonCaseFoldedMember, map[string]any{"expected": candidate})
			return
		}
	}
	w.fail(at, ReasonUnknownMember, nil)
}

// integral reads a JSON number with no fractional part, as the schema's
// "integer" does.
func (w *walker) integral(n node, at string) (float64, bool) {
	value, err := strconv.ParseFloat(n.text, 64)
	if n.kind != "number" || err == nil && value != math.Trunc(value) {
		w.fail(at, ReasonWrongType, map[string]any{"expected": "integer"})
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

// timers reads the timers named by names from a fixed-member object. Any
// other member goes to other, or is unknown.
func (w *walker) timers(n node, at string, names []string, other func(name string, value node, at string) bool) Values {
	out := Values{}
	w.object(n, at, func(name string, value node, here string) {
		t, ok := timerNamed(name)
		if !ok || !slices.Contains(names, name) {
			if other == nil || !other(name, value, here) {
				w.unknown(name, here, names)
			}
			return
		}
		if v, ok := w.integer(value, here, t.min, t.max); ok {
			out[name] = v
		}
	})
	return out
}

// keyed visits an object whose member names are IDs.
func (w *walker) keyed(n node, at string, id *regexp.Regexp, visit func(name string, value node, at string)) {
	w.object(n, at, func(name string, value node, here string) {
		if !id.MatchString(name) {
			w.fail(here, ReasonInvalidID, map[string]any{"pattern": id.String()})
		}
		visit(name, value, here)
	})
}

func (w *walker) roles(n node, at string, min int) map[string]int {
	out := map[string]int{}
	w.keyed(n, at, slugID, func(role string, value node, here string) {
		if v, ok := w.integer(value, here, min, 64); ok {
			out[role] = v
		}
	})
	return out
}

func (w *walker) root(n node) File {
	file := File{Projects: map[string]Project{}, ProgramFloors: map[string]Values{}}
	known := []string{"schema_version", "hat", SourceDefaults, SourceProjects, programFloors}
	seen := w.object(n, "", func(name string, value node, at string) {
		switch name {
		case "schema_version":
			if version, ok := w.integral(value, at); ok && version != SchemaVersion {
				w.fail(at, ReasonVersionUnsupported, map[string]any{"supported": []int{SchemaVersion}})
			}
		case "hat":
			if value.kind != "string" {
				w.fail(at, ReasonWrongType, map[string]any{"expected": "string"})
			} else if value.text != w.hat {
				w.fail(at, ReasonHatMismatch, map[string]any{"expected": w.hat})
			}
			file.Hat = value.text
		case SourceDefaults:
			file.Defaults = w.timers(value, at, timerNames(), nil)
		case SourceProjects:
			w.keyed(value, at, slugID, func(project string, entry node, at string) {
				var p Project
				groups := append(timerNames(), roleLimits, roleCapacity)
				p.Timers = w.timers(entry, at, groups, func(name string, value node, at string) bool {
					switch name {
					case roleLimits:
						p.RoleLimits = w.roles(value, at, 1)
					case roleCapacity:
						p.RoleCapacity = w.roles(value, at, 0)
					default:
						return false
					}
					return true
				})
				file.Projects[project] = p
			})
		case programFloors:
			w.keyed(value, at, programID, func(program string, entry node, at string) {
				file.ProgramFloors[program] = w.timers(entry, at, floorNames, nil)
			})
		default:
			w.unknown(name, at, known)
		}
	})
	for _, required := range known[:2] {
		if n.kind == "object" && !slices.Contains(seen, required) {
			w.fail(pointer(required), ReasonMissingMember, nil)
		}
	}
	return file
}
