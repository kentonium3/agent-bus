package adminsettings

import (
	"slices"

	"github.com/kentonium3/agent-bus/internal/core"
)

const (
	// SourceSignalDelivery is the group that turns signal types on, and the
	// source of a value it sets.
	SourceSignalDelivery = "signal_delivery"

	deliver, leadStep = "deliver", "lead_step_seconds"

	// The urgent policy of a type that is on and sets none: leads first, then
	// seats when the lead step ends. Kent, the owner, chose it on 2026-12-24.
	DefaultUrgentDeliver         = core.DeliverLeadsThenSeats
	DefaultUrgentLeadStepSeconds = 120
)

// signalTypes are the signal types the file can turn on.
var signalTypes = []string{"power"}

// signalLevel is a level with a policy. clear has none: it goes to everyone
// who was told. leadStep is the built-in lead step, and is 0 for a level that
// cannot use leads_then_seats because it has no deadline to work back from.
type signalLevel struct {
	name, builtIn string
	leadStep      int
	allowed       string
}

var signalLevels = []signalLevel{
	{"notice", core.DeliverLeads, 0, "leads or all"},
	{"urgent", DefaultUrgentDeliver, DefaultUrgentLeadStepSeconds, "leads, all or leads_then_seats"},
}

func signalLevelNamed(name string) (signalLevel, bool) {
	i := slices.IndexFunc(signalLevels, func(l signalLevel) bool { return l.name == name })
	if i < 0 {
		return signalLevel{}, false
	}
	return signalLevels[i], true
}

// SignalLevel is what the file sets for one level of a type. A
// LeadStepSeconds of 0 is unset.
type SignalLevel struct {
	Deliver         string
	LeadStepSeconds int
}

// Sourced is an effective value with where it came from. Pointer is the JSON
// pointer of the member that set it, and is empty for a built-in.
type Sourced[T any] struct {
	Value   T      `json:"value"`
	Source  string `json:"source"`
	Pointer string `json:"pointer,omitempty"`
}

// SignalPolicy is the effective policy of one level of a signal type that is
// on. LeadStepSeconds is set only when Deliver is leads_then_seats.
type SignalPolicy struct {
	Type            string          `json:"type"`
	Level           string          `json:"level"`
	Deliver         Sourced[string] `json:"deliver"`
	LeadStepSeconds *Sourced[int]   `json:"lead_step_seconds,omitempty"`
}

// SignalPolicy returns the policy of level for signalType, and whether the
// file turns the type on. A value the file does not set is the built-in. The
// policy is zero when the type is off or the level has none, as clear.
func (s *Settings) SignalPolicy(signalType, level string) (SignalPolicy, bool) {
	levels, on := s.data().SignalDelivery[signalType]
	l, known := signalLevelNamed(level)
	if !on || !known {
		return SignalPolicy{}, on
	}
	set, at := levels[level], pointer(SourceSignalDelivery, signalType, level)
	out := SignalPolicy{Type: signalType, Level: level, Deliver: Sourced[string]{Value: l.builtIn, Source: SourceBuiltIn}}
	if set.Deliver != "" {
		out.Deliver = Sourced[string]{set.Deliver, SourceSignalDelivery, at + pointer(deliver)}
	}
	if out.Deliver.Value == core.DeliverLeadsThenSeats {
		out.LeadStepSeconds = &Sourced[int]{Value: l.leadStep, Source: SourceBuiltIn}
		if set.LeadStepSeconds != 0 {
			out.LeadStepSeconds = &Sourced[int]{set.LeadStepSeconds, SourceSignalDelivery, at + pointer(leadStep)}
		}
	}
	return out, true
}

// SignalPolicies lists the policy of every level of every type that is on.
func (s *Settings) SignalPolicies() []SignalPolicy {
	var out []SignalPolicy
	for _, signalType := range signalTypes {
		for _, l := range signalLevels {
			if policy, on := s.SignalPolicy(signalType, l.name); on {
				out = append(out, policy)
			}
		}
	}
	return out
}

// signals reads the signal_delivery group. deliver is required in a level,
// and a lead step is refused beside any other policy than leads_then_seats.
func (w *walker) signals(n node, at string) map[string]map[string]SignalLevel {
	out := map[string]map[string]SignalLevel{}
	levelNames := []string{signalLevels[0].name, signalLevels[1].name}
	w.object(n, at, signalTypes, func(signalType string, entry node, at string) {
		levels := map[string]SignalLevel{}
		w.object(entry, at, levelNames, func(level string, value node, at string) {
			l, _ := signalLevelNamed(level)
			var set SignalLevel
			stepped := false
			for _, m := range value.members {
				stepped = stepped || m.name == deliver && m.value.text == core.DeliverLeadsThenSeats && l.leadStep != 0
			}
			seen := w.object(value, at, []string{deliver, leadStep}, func(name string, v node, at string) {
				switch {
				case name == leadStep && !stepped:
					w.fail(at, ReasonUnknownMember, map[string]any{"expected": deliver + " " + core.DeliverLeadsThenSeats})
					w.scan(v, at)
				case name == leadStep:
					min, max, _ := Bounds(leadStep)
					set.LeadStepSeconds, _ = w.integer(v, at, min, max)
				case v.kind != "string":
					w.wrongType(v, at, "string")
				case v.text != core.DeliverLeads && v.text != core.DeliverAll && !(v.text == core.DeliverLeadsThenSeats && l.leadStep != 0):
					w.fail(at, ReasonOutOfBounds, map[string]any{"expected": l.allowed})
				default:
					set.Deliver = v.text
				}
			})
			if value.kind == "object" && !slices.Contains(seen, deliver) {
				w.fail(at+pointer(deliver), ReasonMissingMember, nil)
			}
			levels[level] = set
		})
		out[signalType] = levels
	})
	return out
}

func encodeSignals(group map[string]map[string]SignalLevel) map[string]any {
	out := map[string]any{}
	for signalType, levels := range group {
		entry := map[string]any{}
		for level, set := range levels {
			entry[level] = map[string]any{deliver: set.Deliver}
			if set.LeadStepSeconds != 0 {
				entry[level].(map[string]any)[leadStep] = set.LeadStepSeconds
			}
		}
		out[signalType] = entry
	}
	return out
}
