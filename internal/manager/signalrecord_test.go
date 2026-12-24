package manager

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Risk: the store holds a signal record its schema refuses, or refuses one the
// schema allows, so signal.status and a strict reopen disagree about a record.
func TestSignalRecordShape(t *testing.T) {
	const schemaID = "urn:agent-bus:contract:store.manager.signals:1"
	compiler := jsonschema.NewCompiler()
	loadManagerSchema(t, compiler, schemaID, "store/manager-signals.schema.json")
	loadManagerSchema(t, compiler, "urn:agent-bus:contract:common:1", "common.schema.json")
	schema, err := compiler.Compile(schemaID)
	if err != nil {
		t.Fatal(err)
	}
	const at, later = "2026-01-01T00:00:00.000Z", "2026-01-01T00:10:00.000Z"
	ptr := func(at string) *string { return &at }
	told := signalTold{Session: "s-00000000000000000000000001", Delivery: delivery}
	urgent := signalRecord{
		RecordMeta: storage.RecordMeta{SchemaVersion: 1, ID: signalPower, Revision: 1, Generation: 1, CreatedAt: at, UpdatedAt: at,
			LastChange: storage.Change{By: "command", Name: "signal.emit"}},
		Type: signalPower, Episode: 1, Level: core.SignalUrgent, Reported: core.SignalNotice, ObservedAt: at, RaisedAt: at,
		Deadline: ptr(later), SentDeadline: ptr(later), ShortWarning: true, ExpiresAt: ptr(later),
		Settling: &signalSettling{Level: core.SignalNotice, DueAt: later},
		Projects: []signalProject{{Project: "example", Stage: stageLeadTold, LeadStepEnds: ptr(later), Lead: &told, Told: []signalTold{told}}},
	}
	clear := urgent
	clear.Level, clear.Reported, clear.ShortWarning, clear.Projects = core.SignalClear, core.SignalClear, false, []signalProject{}
	clear.Deadline, clear.SentDeadline, clear.ExpiresAt, clear.Settling = nil, nil, nil, nil
	encode := func(record signalRecord) string {
		raw, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	base, ended := encode(urgent), encode(clear)
	for i, tc := range []struct {
		name, raw string
		valid     bool
	}{
		{"urgent with a lead step", base, true},
		{"clear", ended, true},
		{"unknown", strings.Replace(ended, `"level":"clear"`, `"level":"unknown"`, 1), true},
		{"waiting for a lead", strings.NewReplacer(`"stage":"lead_told"`, `"stage":"waiting_lead"`, `"lead":{"session":"`+told.Session+`","delivery":"`+delivery+`"}`, `"lead":null`).Replace(base), true},
		{"lead directing", strings.Replace(base, `"stage":"lead_told"`, `"stage":"lead_directing"`, 1), true},
		{"seats told", strings.Replace(base, `"stage":"lead_told"`, `"stage":"seats_told"`, 1), true},
		{"another type", strings.Replace(base, `"type":"power"`, `"type":"network"`, 1), false},
		{"another id", strings.Replace(base, `"id":"power"`, `"id":"network"`, 1), false},
		{"episode zero", strings.Replace(base, `"episode":1`, `"episode":0`, 1), false},
		{"unknown reported", strings.Replace(ended, `"reported":"clear"`, `"reported":"unknown"`, 1), false},
		{"settling at urgent", strings.Replace(base, `"settling":{"level":"notice"`, `"settling":{"level":"urgent"`, 1), false},
		{"settling without a due time", strings.Replace(base, `,"due_at":"`+later+`"`, "", 1), false},
		{"no deadline member", strings.Replace(ended, `"deadline":null,`, "", 1), false},
		{"unknown stage", strings.Replace(base, `"stage":"lead_told"`, `"stage":"told"`, 1), false},
		{"told without a delivery", strings.Replace(base, `"told":[{"session":"`+told.Session+`","delivery":"`+delivery+`"}]`, `"told":[{"session":"`+told.Session+`"}]`, 1), false},
		{"null told", strings.Replace(base, `"told":[{"session":"`+told.Session+`","delivery":"`+delivery+`"}]`, `"told":null`, 1), false},
		{"producer text", strings.Replace(ended, `"projects":[]`, `"projects":[],"text":"Example"`, 1), false},
	} {
		if i > 1 && (tc.raw == base || tc.raw == ended) {
			t.Fatalf("%s: the case does not change its record", tc.name)
		}
		value, err := jsonschema.UnmarshalJSON(strings.NewReader(tc.raw))
		if err != nil {
			t.Fatal(err)
		}
		_, refusal := contract.Decode([]byte(tc.raw), signalShape)
		if err := schema.Validate(value); (err == nil) != tc.valid || (refusal == nil) != tc.valid {
			t.Errorf("%s: valid=%v, JSON Schema error=%v, decoder error=%v", tc.name, tc.valid, err, refusal)
		}
	}
}

// Risk: the family is registered as required, so a store that has never had a
// signal fails its strict reopen after the format step.
func TestSignalFamilyIsAdditive(t *testing.T) {
	for _, family := range Families() {
		if family.Name == "manager/"+signalsFamily {
			if !family.Additive || family.Kind != storage.Record {
				t.Fatalf("family = %+v", family)
			}
			return
		}
	}
	t.Fatal("manager registers no signals family")
}
