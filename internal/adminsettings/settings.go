// Package adminsettings parses, validates, encodes and resolves the admin
// settings file of a bus root. It reads no store: callers supply the hat and
// each project's program membership.
package adminsettings

import (
	"maps"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/core"
)

const (
	FileName      = "admin-settings.json"
	SchemaVersion = 1

	// Sources of an effective value.
	SourceBuiltIn       = "built_in"
	SourceDefaults      = "defaults"
	SourceProjects      = "projects"
	SourceProgramFloors = "program_floors"

	roleLimits, roleCapacity, programFloors = "role_limits", "role_capacity", "program_floors"
	seatMaximum                             = "seat_maximum"
	longTimer                               = 31536000
)

// timer is one of the 14 timers and thresholds. The name is the JSON name of
// its core.Expiry member, and the bounds are today's policy bounds.
type timer struct {
	name              string
	min, max, builtIn int
	field             func(*core.Expiry) *int
}

var timers = []timer{
	{"session_lease_seconds", 1, longTimer, 90, func(e *core.Expiry) *int { return &e.SessionLeaseSeconds }},
	{"heartbeat_seconds", 1, 3600, 30, func(e *core.Expiry) *int { return &e.HeartbeatSeconds }},
	{"observation_interval_seconds", 1, 3600, 30, func(e *core.Expiry) *int { return &e.ObservationIntervalSeconds }},
	{"handover_lease_seconds", 1, longTimer, 300, func(e *core.Expiry) *int { return &e.HandoverLeaseSeconds }},
	{"join_intent_seconds", 1, longTimer, 1800, func(e *core.Expiry) *int { return &e.JoinIntentSeconds }},
	{"launch_join_seconds", 1, longTimer, 120, func(e *core.Expiry) *int { return &e.LaunchJoinSeconds }},
	{"retirement_seconds", 1, longTimer, 604800, func(e *core.Expiry) *int { return &e.RetirementSeconds }},
	{"stall_not_begun_seconds", 1, longTimer, 900, func(e *core.Expiry) *int { return &e.StallNotBegunSeconds }},
	{"stall_inactive_seconds", 1, longTimer, 3600, func(e *core.Expiry) *int { return &e.StallInactiveSeconds }},
	{"commitment_window_seconds", 1, longTimer, 3600, func(e *core.Expiry) *int { return &e.CommitmentWindowSeconds }},
	{"commitment_unresponsive_windows", 1, 100, 3, func(e *core.Expiry) *int { return &e.CommitmentUnresponsiveWindows }},
	{"commitment_abandoned_seconds", 1, longTimer, 86400, func(e *core.Expiry) *int { return &e.CommitmentAbandonedSeconds }},
	{"commitment_away_limit_seconds", 1, longTimer, 259200, func(e *core.Expiry) *int { return &e.CommitmentAwayLimitSeconds }},
	{"lead_absent_seconds", 1, longTimer, 600, func(e *core.Expiry) *int { return &e.LeadAbsentSeconds }},
}

// floorNames are the two thresholds a program may bound from below.
var floorNames = []string{"commitment_unresponsive_windows", "lead_absent_seconds"}

func timerNames() []string {
	names := make([]string, len(timers))
	for i, t := range timers {
		names[i] = t.name
	}
	return names
}

func timerNamed(name string) (timer, bool) {
	i := slices.IndexFunc(timers, func(t timer) bool { return t.name == name })
	if i < 0 {
		return timer{}, false
	}
	return timers[i], true
}

// Bounds returns the lowest and highest value of a setting: a timer or
// threshold by its name, and one role's entry in the role limit or role
// capacity group by the group's name, and a project's seat maximum. The file
// and the export converter both read their bounds here.
func Bounds(name string) (min, max int, ok bool) {
	if t, found := timerNamed(name); found {
		return t.min, t.max, true
	}
	switch name {
	case roleLimits:
		return 1, 64, true
	case roleCapacity:
		return 0, 64, true
	case seatMaximum:
		return 1, 64, true
	case leadStep:
		return 30, 300, true
	}
	return 0, 0, false
}

// Names lists every setting name the file can hold: the 14 timers and
// thresholds, then the role limit, role capacity and program floor groups,
// then the signal group and its lead step, then a project's seat maximum.
// deliver is left out on purpose: it is an ordinary word, and the
// everyday-surface scan matches whole words.
func Names() []string {
	return append(timerNames(), roleLimits, roleCapacity, programFloors, SourceSignalDelivery, leadStep, seatMaximum)
}

// Values holds what one group sets, by setting name. An absent name is unset.
type Values map[string]int

// Project is one entry of the projects group. A nil SeatMaximum is unset:
// the project has no limit on its seats.
type Project struct {
	Timers       Values
	RoleLimits   map[string]int
	RoleCapacity map[string]int
	SeatMaximum  *int
}

// File is the content of the settings file. Its schema_version is SchemaVersion.
// SignalDelivery holds, by signal type and then level, what the optional
// signal group sets: nil is a file without the group, and a type it names is on.
type File struct {
	Hat            string
	Defaults       Values
	Projects       map[string]Project
	ProgramFloors  map[string]Values
	SignalDelivery map[string]map[string]SignalLevel
}

// Default returns the complete file of built-in values for hat.
func Default(hat string) File {
	defaults := Values{}
	for _, t := range timers {
		defaults[t.name] = t.builtIn
	}
	return File{Hat: hat, Defaults: defaults}
}

// Settings is one validated, immutable settings file. A nil *Settings
// resolves every lookup to the built-in value.
type Settings struct {
	file File
	raw  []byte
}

// Bytes returns the exact bytes the settings were parsed from.
func (s *Settings) Bytes() []byte {
	if s == nil {
		return nil
	}
	return slices.Clone(s.raw)
}

// File returns a copy of the parsed content.
func (s *Settings) File() File {
	if s == nil {
		return File{}
	}
	out := File{Hat: s.file.Hat, Defaults: maps.Clone(s.file.Defaults), Projects: map[string]Project{}, ProgramFloors: map[string]Values{}}
	for id, p := range s.file.Projects {
		entry := Project{Timers: maps.Clone(p.Timers), RoleLimits: maps.Clone(p.RoleLimits), RoleCapacity: maps.Clone(p.RoleCapacity)}
		if p.SeatMaximum != nil {
			entry.SeatMaximum = new(*p.SeatMaximum)
		}
		out.Projects[id] = entry
	}
	for id, floors := range s.file.ProgramFloors {
		out.ProgramFloors[id] = maps.Clone(floors)
	}
	if s.file.SignalDelivery != nil {
		out.SignalDelivery = map[string]map[string]SignalLevel{}
	}
	for signalType, levels := range s.file.SignalDelivery {
		out.SignalDelivery[signalType] = maps.Clone(levels)
	}
	return out
}

// Value is one effective value with where it came from. Pointer is the JSON
// pointer of the member that set it, and is empty for a built-in.
type Value struct {
	Name    string `json:"name"`
	Value   int    `json:"value"`
	Source  string `json:"source"`
	Pointer string `json:"pointer,omitempty"`
}

// Effective is the resolved timer set of one project: Values in Names order,
// and the same numbers as a core.Expiry with all 14 members set.
type Effective struct {
	Expiry core.Expiry
	Values []Value
}

func pointer(parts ...string) string {
	var b strings.Builder
	for _, part := range parts {
		b.WriteString("/" + strings.NewReplacer("~", "~0", "/", "~1").Replace(part))
	}
	return b.String()
}

func (s *Settings) data() File {
	if s == nil {
		return File{}
	}
	return s.file
}

// base resolves a timer without floors: project entry, else defaults, else built-in.
func (s *Settings) base(project string, t timer) Value {
	file := s.data()
	if entry, ok := file.Projects[project]; ok {
		if v, ok := entry.Timers[t.name]; ok {
			return Value{t.name, v, SourceProjects, pointer("projects", project, t.name)}
		}
	}
	if v, ok := file.Defaults[t.name]; ok {
		return Value{t.name, v, SourceDefaults, pointer("defaults", t.name)}
	}
	return Value{Name: t.name, Value: t.builtIn, Source: SourceBuiltIn}
}

// Effective resolves every timer for project: its own entry, else defaults,
// else the built-in. The highest floor among programs, the programs the
// caller says the project belongs to, then applies as a minimum; a value a
// floor raised reports that floor as its source. An empty project resolves
// the defaults alone.
func (s *Settings) Effective(project string, programs []string) Effective {
	var out Effective
	floors := s.data().ProgramFloors
	for _, t := range timers {
		value := s.base(project, t)
		for _, program := range programs {
			if floor, ok := floors[program][t.name]; ok && floor > value.Value {
				value = Value{t.name, floor, SourceProgramFloors, pointer(programFloors, program, t.name)}
			}
		}
		*t.field(&out.Expiry) = value.Value
		out.Values = append(out.Values, value)
	}
	return out
}

func (s *Settings) role(project, role, group string, builtIn int) Value {
	entry := s.data().Projects[project]
	set := entry.RoleLimits
	if group == roleCapacity {
		set = entry.RoleCapacity
	}
	if v, ok := set[role]; ok {
		return Value{group, v, SourceProjects, pointer("projects", project, group, role)}
	}
	return Value{Name: group, Value: builtIn, Source: SourceBuiltIn}
}

// RoleLimit returns the role's limit: the project's entry, else the built-in 1.
func (s *Settings) RoleLimit(project, role string) Value { return s.role(project, role, roleLimits, 1) }

// RoleCapacity returns the role's capacity: the project's entry, else the built-in 0.
func (s *Settings) RoleCapacity(project, role string) Value {
	return s.role(project, role, roleCapacity, 0)
}

// SeatMaximum returns the most seats the project may hold, and whether the
// file sets one. Unset is no limit: the value is then 0 from the built-in.
func (s *Settings) SeatMaximum(project string) (Value, bool) {
	if limit := s.data().Projects[project].SeatMaximum; limit != nil {
		return Value{seatMaximum, *limit, SourceProjects, pointer("projects", project, seatMaximum)}, true
	}
	return Value{Name: seatMaximum, Source: SourceBuiltIn}, false
}

// Warning kinds and reasons. A warning never refuses a file.
const (
	KindCombination = "combination_warning"
	KindShortLease  = "short_lease"

	ReasonHeartbeatNotBelowLease    = "heartbeat_not_below_lease"
	ReasonObservationAboveHeartbeat = "observation_above_heartbeat"
	ReasonOrdinaryClients           = "ordinary_clients"
	ReasonHostedTick                = "hosted_tick"

	ordinaryLease, hostedLease = 90, 45
)

// Warning reports a risky effective timer set. Project is empty for the
// defaults. Seconds is the effective lease of a short_lease warning.
type Warning struct {
	Kind     string   `json:"kind"`
	Project  string   `json:"project,omitempty"`
	Reason   string   `json:"reason"`
	Seconds  int      `json:"seconds,omitempty"`
	Pointers []string `json:"pointers,omitempty"`
}

// Warnings checks the defaults, then every project of the file and every
// project in named, which may have no entry in the file, once each in name
// order. A project that only inherits a risky default is reported too.
func (s *Settings) Warnings(named []string) []Warning {
	var out []Warning
	projects := slices.Collect(maps.Keys(s.data().Projects))
	projects = slices.Compact(slices.Sorted(slices.Values(append(projects, named...))))
	for _, project := range append([]string{""}, projects...) {
		lease, heartbeat, observation := s.base(project, timers[0]), s.base(project, timers[1]), s.base(project, timers[2])
		add := func(kind, reason string, seconds int, involved ...Value) {
			warning := Warning{Kind: kind, Project: project, Reason: reason, Seconds: seconds}
			for _, v := range involved {
				if v.Pointer != "" {
					warning.Pointers = append(warning.Pointers, v.Pointer)
				}
			}
			out = append(out, warning)
		}
		if heartbeat.Value >= lease.Value {
			add(KindCombination, ReasonHeartbeatNotBelowLease, 0, heartbeat, lease)
		}
		if observation.Value > heartbeat.Value {
			add(KindCombination, ReasonObservationAboveHeartbeat, 0, observation, heartbeat)
		}
		if lease.Value < ordinaryLease {
			add(KindShortLease, ReasonOrdinaryClients, lease.Value, lease)
		}
		if lease.Value < hostedLease {
			add(KindShortLease, ReasonHostedTick, lease.Value, lease)
		}
	}
	return out
}
