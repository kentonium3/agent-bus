package core

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"
	"time"
)

func TestViewMembers(t *testing.T) {
	data, err := os.ReadFile("../../docs/design/slice-1-contracts/schemas/common.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		// A zero view carries exactly the required members; optional ones (away, retirement) are omitted.
		Defs map[string]struct{ Required []string } `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	for name, view := range map[string]any{"session_view": SessionView{}, "intent_view": IntentView{}, "agent_view": AgentView{}} {
		data, err := json.Marshal(view)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		if got, want := slices.Sorted(maps.Keys(fields)), slices.Sorted(slices.Values(schema.Defs[name].Required)); !slices.Equal(got, want) {
			t.Errorf("%s members = %v, want %v", name, got, want)
		}
	}
}

func TestDueOrder(t *testing.T) {
	now := time.Unix(0, 0)
	items := []Due{
		{Deadline: now, Rule: RuleIntentDeadline, Subject: "a"},
		{Deadline: now.Add(-time.Second), Rule: RuleIntentDeadline, Subject: "z"},
		{Deadline: now, Rule: RuleRetirement, Subject: "a"},
		{Deadline: now, Rule: RuleNotBegun, Subject: "z"},
		{Deadline: now, Rule: RuleDeliveryStalled, Subject: "a"},
		{Deadline: now, Rule: "handover_uncertain", Subject: "z"},
		{Deadline: now, Rule: "handover_uncertain", Subject: "a"},
		{Deadline: now, Rule: RuleSessionLease, Subject: "z"},
		{Deadline: now, Rule: RuleSessionLease, Subject: "a"},
		// Risk: at the 72-hour tie the owner is judged before its hold ends (D109).
		{Deadline: now, Rule: RuleCommitmentAbandoned, Subject: "a"},
		{Deadline: now, Rule: RuleAwayHold, Subject: "z"},
	}
	want := []Due{items[1], items[8], items[7], items[2], items[10], items[3], items[4], items[6], items[5], items[0], items[9]}
	slices.SortFunc(items, CompareDue)
	if !slices.Equal(items, want) {
		t.Fatalf("order = %+v, want %+v", items, want)
	}
}

// Risk: a signal rule runs ahead of an existing rule at the same instant, or
// the three run out of order, so a lead step tells seats about a level that
// had already settled lower, or an expiry replaces a level about to be sent.
func TestSignalRulesFollowEveryOtherRule(t *testing.T) {
	now := time.Unix(0, 0)
	items := []Due{
		{Deadline: now, Rule: RuleSignalExpired, Subject: "power"},
		{Deadline: now, Rule: RuleSignalLeadStep, Subject: "power"},
		{Deadline: now, Rule: RuleSignalSettled, Subject: "power"},
		{Deadline: now, Rule: RuleWaitExpired, Subject: "z"},
		{Deadline: now, Rule: RuleLeadAbsent, Subject: "z"},
		{Deadline: now.Add(-time.Second), Rule: RuleSignalExpired, Subject: "power"},
	}
	want := []Due{items[5], items[4], items[3], items[2], items[1], items[0]}
	slices.SortFunc(items, CompareDue)
	if !slices.Equal(items, want) {
		t.Fatalf("order = %+v, want %+v", items, want)
	}
}

// Risk: a signal alert is encoded with a member the event schema forbids at
// its level (a null or empty deadline, expiry or lead step), or an alert of
// another rule gains a signal member, so strict readers refuse the message.
func TestAlertEventOmitsAbsentSignalMembers(t *testing.T) {
	const at = "2000-01-01T00:00:00.000Z"
	for _, tc := range []struct {
		event AlertEvent
		want  string
	}{
		{AlertEvent{Rule: RuleExternalSignal, Episode: 1, Signal: &AlertSignal{Type: "power", Level: SignalClear, RaisedAt: at}},
			`{"rule":"external_signal","request":null,"episode":1,"signal":{"type":"power","level":"clear","raised_at":"` + at + `"}}`},
		{AlertEvent{Rule: RuleExternalSignal, Episode: 2, Signal: &AlertSignal{Type: "power", Level: SignalUrgent, RaisedAt: at, Deadline: at, ExpiresAt: at, AcknowledgeBy: at}},
			`{"rule":"external_signal","request":null,"episode":2,"signal":{"type":"power","level":"urgent","raised_at":"` + at + `","deadline":"` + at + `","expires_at":"` + at + `","acknowledge_by":"` + at + `"}}`},
		{AlertEvent{Rule: RuleLeadAbsent, Episode: 1, Project: "example"}, `{"rule":"lead_absent","request":null,"episode":1,"project":"example"}`},
	} {
		got, err := json.Marshal(tc.event)
		if err != nil || string(got) != tc.want {
			t.Errorf("event = %s, %v; want %s", got, err, tc.want)
		}
	}
}
