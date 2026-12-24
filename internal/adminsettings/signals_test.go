package adminsettings

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/core"
)

func signalPolicy(t *testing.T, s *Settings, level string) SignalPolicy {
	t.Helper()
	policy, on := s.SignalPolicy("power", level)
	if !on {
		t.Fatalf("power is off for %s", level)
	}
	return policy
}

// Risk: the owner's default for urgent is changed by accident. This is the
// one test that states the value; every other test reads the constants.
func TestUrgentDefaultIsTheOwnersChoice(t *testing.T) {
	if DefaultUrgentDeliver != "leads_then_seats" || DefaultUrgentLeadStepSeconds != 120 {
		t.Errorf("urgent default = %s, %d seconds", DefaultUrgentDeliver, DefaultUrgentLeadStepSeconds)
	}
}

// Risk: turning a type on with no policy leaves a level without one, or a
// type nobody turned on is treated as on, so a producer's report reaches
// sessions the admin never chose (FR-006, FR-007).
func TestSignalTypeOnResolvesToTheDefaults(t *testing.T) {
	on := parse(t, body(`"signal_delivery":{"power":{}}`))
	want := SignalPolicy{Type: "power", Level: "notice", Deliver: Sourced[string]{Value: core.DeliverLeads, Source: SourceBuiltIn}}
	if got := signalPolicy(t, on, "notice"); !reflect.DeepEqual(got, want) {
		t.Errorf("notice = %+v", got)
	}
	want = SignalPolicy{Type: "power", Level: "urgent", Deliver: Sourced[string]{Value: DefaultUrgentDeliver, Source: SourceBuiltIn},
		LeadStepSeconds: &Sourced[int]{Value: DefaultUrgentLeadStepSeconds, Source: SourceBuiltIn}}
	if got := signalPolicy(t, on, "urgent"); !reflect.DeepEqual(got, want) {
		t.Errorf("urgent = %+v, step %+v", got, got.LeadStepSeconds)
	}
	// clear goes to everyone who was told: it has no policy, and the type is still on.
	if got, isOn := on.SignalPolicy("power", "clear"); !isOn || !reflect.DeepEqual(got, SignalPolicy{}) {
		t.Errorf("clear = %+v, on %t", got, isOn)
	}
	for name, off := range map[string]*Settings{
		"no file": nil, "the default file": parse(t, string(Encode(Default(testHat)))), "an empty group": parse(t, body(`"signal_delivery":{}`)),
	} {
		if got, isOn := off.SignalPolicy("power", "urgent"); isOn || !reflect.DeepEqual(got, SignalPolicy{}) || len(off.SignalPolicies()) != 0 {
			t.Errorf("%s: power is on: %+v", name, got)
		}
	}
	if strings.Contains(string(Encode(Default(testHat))), "signal") {
		t.Error("a new root's default file mentions signals")
	}
}

// Risk: a policy the admin set is ignored, reported with the wrong source, or
// keeps a lead step it does not use (SC-004: one edit changes who hears).
func TestEachSignalPolicyCanBeSet(t *testing.T) {
	set := func(member string) Sourced[string] {
		return Sourced[string]{Source: SourceSignalDelivery, Pointer: "/signal_delivery/power/" + member + "/deliver"}
	}
	for _, tc := range []struct {
		level, entry, deliver string
		step                  *Sourced[int]
	}{
		{"notice", `"notice":{"deliver":"leads"}`, core.DeliverLeads, nil},
		{"notice", `"notice":{"deliver":"all"}`, core.DeliverAll, nil},
		{"urgent", `"urgent":{"deliver":"leads"}`, core.DeliverLeads, nil},
		{"urgent", `"urgent":{"deliver":"all"}`, core.DeliverAll, nil},
		{"urgent", `"urgent":{"deliver":"leads_then_seats"}`, core.DeliverLeadsThenSeats, &Sourced[int]{Value: DefaultUrgentLeadStepSeconds, Source: SourceBuiltIn}},
		{"urgent", `"urgent":{"deliver":"leads_then_seats","lead_step_seconds":30}`, core.DeliverLeadsThenSeats,
			&Sourced[int]{30, SourceSignalDelivery, "/signal_delivery/power/urgent/lead_step_seconds"}},
		{"urgent", `"urgent":{"lead_step_seconds":300,"deliver":"leads_then_seats"}`, core.DeliverLeadsThenSeats,
			&Sourced[int]{300, SourceSignalDelivery, "/signal_delivery/power/urgent/lead_step_seconds"}},
	} {
		want := SignalPolicy{Type: "power", Level: tc.level, Deliver: set(tc.level), LeadStepSeconds: tc.step}
		want.Deliver.Value = tc.deliver
		if got := signalPolicy(t, parse(t, body(`"signal_delivery":{"power":{`+tc.entry+`}}`)), tc.level); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v, step %+v", tc.entry, got, got.LeadStepSeconds)
		}
	}
	// Setting one level leaves the other on its default.
	one := parse(t, body(`"signal_delivery":{"power":{"notice":{"deliver":"all"}}}`))
	if got := signalPolicy(t, one, "urgent"); got.Deliver.Value != DefaultUrgentDeliver || got.Deliver.Source != SourceBuiltIn {
		t.Errorf("urgent beside a set notice = %+v", got)
	}
}

// Risk: a mistake in the group is accepted, or reported without its place
// and reason, so the admin learns of it when the power fails (NFR-005).
func TestSignalDeliveryMistakesAreReported(t *testing.T) {
	expected := func(text string) map[string]any { return map[string]any{"expected": text} }
	bounds := map[string]any{"bounds": map[string]int{"min": 30, "max": 300}}
	step := expected("deliver leads_then_seats")
	for input, want := range map[string][]Failure{
		`[]`:                                          {{"/signal_delivery", ReasonWrongType, expected("object")}},
		`{"weather":{}}`:                              {{"/signal_delivery/weather", ReasonUnknownMember, nil}},
		`{"Power":{}}`:                                {{"/signal_delivery/Power", ReasonCaseFoldedMember, expected("power")}},
		`{"power":7}`:                                 {{"/signal_delivery/power", ReasonWrongType, expected("object")}},
		`{"power":{"clear":{"deliver":"all"}}}`:       {{"/signal_delivery/power/clear", ReasonUnknownMember, nil}},
		`{"power":{"notice":"leads"}}`:                {{"/signal_delivery/power/notice", ReasonWrongType, expected("object")}},
		`{"power":{"notice":{}}}`:                     {{"/signal_delivery/power/notice/deliver", ReasonMissingMember, nil}},
		`{"power":{"notice":{"deliver":7}}}`:          {{"/signal_delivery/power/notice/deliver", ReasonWrongType, expected("string")}},
		`{"power":{"urgent":{"deliver":"everyone"}}}`: {{"/signal_delivery/power/urgent/deliver", ReasonOutOfBounds, expected("leads, all or leads_then_seats")}},
		// notice has no deadline to work a lead step back from.
		`{"power":{"notice":{"deliver":"leads_then_seats"}}}`:                          {{"/signal_delivery/power/notice/deliver", ReasonOutOfBounds, expected("leads or all")}},
		`{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":29}}}`:   {{"/signal_delivery/power/urgent/lead_step_seconds", ReasonOutOfBounds, bounds}},
		`{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":301}}}`:  {{"/signal_delivery/power/urgent/lead_step_seconds", ReasonOutOfBounds, bounds}},
		`{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":"2m"}}}`: {{"/signal_delivery/power/urgent/lead_step_seconds", ReasonWrongType, expected("integer")}},
		// A lead step belongs to leads_then_seats alone, wherever it is written.
		`{"power":{"urgent":{"lead_step_seconds":120,"deliver":"all"}}}`:   {{"/signal_delivery/power/urgent/lead_step_seconds", ReasonUnknownMember, step}},
		`{"power":{"urgent":{"deliver":"leads","lead_step_seconds":120}}}`: {{"/signal_delivery/power/urgent/lead_step_seconds", ReasonUnknownMember, step}},
		`{"power":{"urgent":{"deliver":"all","quiet":true}}}`:              {{"/signal_delivery/power/urgent/quiet", ReasonUnknownMember, nil}},
		// One mistake does not hide another.
		`{"power":{"notice":{"deliver":"leads_then_seats","lead_step_seconds":10}},"ups":{}}`: {
			{"/signal_delivery/power/notice/deliver", ReasonOutOfBounds, expected("leads or all")},
			{"/signal_delivery/power/notice/lead_step_seconds", ReasonUnknownMember, step},
			{"/signal_delivery/ups", ReasonUnknownMember, nil}},
	} {
		settings, failures := Parse([]byte(body(`"signal_delivery":`+input)), testHat)
		if settings != nil || !reflect.DeepEqual(failures, want) {
			t.Errorf("%s:\n got %+v\nwant %+v", input, failures, want)
		}
	}
}

// Risk: the encoder drops or rewrites the group, so a migration or a restore
// that writes the file again turns the signal off.
func TestSignalDeliveryEncodesUnchanged(t *testing.T) {
	set := map[string]map[string]SignalLevel{"power": {
		"notice": {Deliver: core.DeliverAll}, "urgent": {Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 45}}}
	for _, group := range []map[string]map[string]SignalLevel{{}, {"power": {}}, set} {
		want := Encode(File{Hat: testHat, SignalDelivery: group})
		settings := parse(t, string(want))
		if got := settings.File(); !reflect.DeepEqual(got.SignalDelivery, group) || !bytes.Equal(Encode(got), want) {
			t.Errorf("round trip changed the group:\n%s\n%s", want, Encode(got))
		}
	}
	text := `"signal_delivery": {
    "power": {
      "notice": {
        "deliver": "all"
      },
      "urgent": {
        "deliver": "leads_then_seats",
        "lead_step_seconds": 45
      }
    }
  }`
	if got := string(Encode(File{Hat: testHat, SignalDelivery: set})); !strings.Contains(got, text) {
		t.Errorf("encoded group:\n%s", got)
	}
}

// Risk: the admin cannot see which policy is in force, or whether it is the
// file's or the default, without reading the code; or a root with no signal
// type gets a new member in its check answer.
func TestCheckPrintsTheSignalPolicies(t *testing.T) {
	check := parse(t, body(`"signal_delivery":{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":60}}}`)).Check(nil)
	raw, err := json.Marshal(check.SignalDelivery)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"type":"power","level":"notice","deliver":{"value":"leads","source":"built_in"}},` +
		`{"type":"power","level":"urgent","deliver":{"value":"leads_then_seats","source":"signal_delivery","pointer":"/signal_delivery/power/urgent/deliver"},` +
		`"lead_step_seconds":{"value":60,"source":"signal_delivery","pointer":"/signal_delivery/power/urgent/lead_step_seconds"}}]`
	if string(raw) != want {
		t.Errorf("signal policies:\n got %s\nwant %s", raw, want)
	}
	if raw, _ := json.Marshal(parse(t, body("")).Check(nil)); strings.Contains(string(raw), "signal") {
		t.Errorf("a check with no signal type on: %s", raw)
	}
}

// Risk: the lead step's range lives in two places and they drift apart.
func TestLeadStepBounds(t *testing.T) {
	if min, max, ok := Bounds("lead_step_seconds"); !ok || min != 30 || max != 300 {
		t.Errorf("bounds = %d to %d, %t", min, max, ok)
	}
}
