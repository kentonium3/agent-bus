package membership

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func checkDue(s *Service, tx *storage.Tx, upTo time.Time, want ...core.Due) error {
	got, err := s.Due(tx, upTo)
	if err == nil && !slices.Equal(got, want) {
		return fmt.Errorf("due entries = %v, want %v", got, want)
	}
	return err
}

func TestDueAndApply(t *testing.T) {
	s, store := sessionStore(t)
	at := exampleTime.Add(time.Minute)
	first := seedSession(t, s, store, 1, "idle", "worker", at)
	second := seedSession(t, s, store, 2, "working", "worker", at)
	later := seedSession(t, s, store, 3, "working", "worker", at.Add(time.Millisecond))
	gone := seedSession(t, s, store, 4, "gone", "worker", at.Add(-7*24*time.Hour))
	intent := exampleID('j', 1)
	lease := func(id string, when time.Time) core.Due {
		return core.Due{Rule: core.RuleSessionLease, Deadline: when, Subject: id, Owner: "membership"}
	}
	retirement := core.Due{Rule: core.RuleRetirement, Deadline: at, Subject: gone, Owner: "membership"}
	intentDue := core.Due{Rule: core.RuleIntentDeadline, Deadline: at, Subject: intent, Owner: "membership"}
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		if err := s.replaceDeadline(tx, core.RuleIntentDeadline, intent, nil, &at); err != nil {
			return err
		}
		return checkDue(s, tx, at, lease(first, at), lease(second, at), retirement, intentDue)
	})
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		view, err := s.Renew(tx, first, at)
		if err != nil {
			return err
		}
		if view.LeaseDeadline != contract.FormatTime(at.Add(90*time.Second)) {
			t.Fatalf("renewed lease = %s", view.LeaseDeadline)
		}
		// Reintroduce the old marker to model a stale entry.
		if err := s.replaceDeadline(tx, core.RuleSessionLease, first, nil, &at); err != nil {
			return err
		}
		for _, d := range []core.Due{lease(first, at), lease(second, at), retirement} {
			for range 2 {
				if err := s.Apply(tx, d); err != nil {
					return err
				}
			}
		}
		if r := readSession(t, s, tx, first); r.State != "idle" || r.Revision != 2 {
			t.Fatalf("stale expiry rewrote renewed session: %#v", r)
		}
		if r := readSession(t, s, tx, second); r.State != "away" || r.Revision != 2 {
			t.Fatalf("lease apply = %#v", r)
		}
		if r := readSession(t, s, tx, gone); r.State != "retired" || r.Revision != 2 {
			t.Fatalf("retirement apply = %#v", r)
		}
		if err := checkDue(s, tx, at.Add(time.Millisecond), intentDue, lease(later, at.Add(time.Millisecond))); err != nil {
			return err
		}
		hold := core.Due{Rule: core.RuleAwayHold, Deadline: at.Add(AwayHold), Subject: second, Owner: "membership"}
		return checkDue(s, tx, hold.Deadline, intentDue, lease(later, at.Add(time.Millisecond)), lease(first, at.Add(90*time.Second)), hold)
	})
}

type shapeDiagnostics struct {
	testing.TB
	errors []string
}

func (d *shapeDiagnostics) Errorf(format string, args ...any) {
	d.errors = append(d.errors, fmt.Sprintf(format, args...))
}

func TestMembershipStoreShapes(t *testing.T) {
	const prefix = "urn:agent-bus:contract:"
	families := Families()
	if len(families) != 9 {
		t.Fatalf("registered %d families, want 9", len(families))
	}
	samples := unvectoredStoreFixtures()
	for _, family := range families {
		name := strings.TrimPrefix(family.Name, "membership/")
		t.Run(name, func(t *testing.T) {
			id := prefix + "store.membership." + name + ":1"
			sample, needsFixture := samples[name]
			if !needsFixture {
				shapetest.AssertMatches(t, family.Shape, id)
				return
			}
			diag := &shapeDiagnostics{TB: t}
			shapetest.AssertMatches(diag, family.Shape, id)
			if slices.Equal(diag.errors, []string{"no vector instances use " + id}) {
				checkStoreFixture(t, name, id, family.Shape, sample)
			} else if len(diag.errors) != 0 {
				t.Fatal(diag.errors)
			}
		})
	}
}

func unvectoredStoreFixtures() map[string]any {
	stamp := contract.FormatTime(exampleTime)
	meta := storage.RecordMeta{SchemaVersion: 1, Revision: 1, Generation: 1, CreatedAt: stamp, UpdatedAt: stamp,
		LastChange: storage.Change{By: "rule", Name: core.RuleSessionLease}}
	agentID, sessionID, bearerID := exampleID('a', 1), exampleID('s', 1), exampleID('c', 1)
	sha := strings.Repeat("0", 64)
	agentMeta, intentMeta, ackMeta, seatMeta := meta, meta, meta, meta
	agentMeta.ID, intentMeta.ID, ackMeta.ID, seatMeta.ID = agentID, exampleID('j', 1), "example-ack", "example-seat"
	return map[string]any{
		"agents": agentRecord{RecordMeta: agentMeta, Machine: "example-machine", Provider: "codex", Model: "example-model",
			CapabilitiesDeclared: []string{"example-capability"}, Base: bearerID},
		"join_intents": intentRecord{RecordMeta: intentMeta, State: "awaiting_acknowledgement", Principal: intentPrincipal{Agent: agentID, Base: bearerID},
			ConversationRef: "example-conversation", Hat: "example", Origin: "https://bus.example.test",
			Scope: &core.IntentScope{Project: exampleProject, Role: "worker"}, PresentedDigest: &sha, Deadline: stamp,
			Choices: []intentChoice{{Number: 1, Label: "Example", Approver: "agent"}}, BearerSHA256: sha},
		"acknowledgements": acknowledgementRecord{RecordMeta: ackMeta, Session: sessionID, Scope: "program:project",
			Digest: sha, State: "stale", AcknowledgedAt: stamp},
		"seats": seatRecord{RecordMeta: seatMeta, State: "vacant", seatConfiguration: seatConfiguration{
			Project: exampleProject, Role: "worker", Machine: "example-machine", Provider: "codex", Backend: "terminal"}},
		"session_by_conversation": sessionByConversationRecord{SchemaVersion: 1, Target: sessionID},
		// Store format 9 (D135). No frozen vector reads these two families.
		"seat_numbers": map[string]any{"schema_version": 1, "id": exampleProject + "/worker", "revision": 1, "generation": 1,
			"created_at": stamp, "updated_at": stamp, "last_change": meta.LastChange, "project": exampleProject, "role": "worker", "highest": 1},
		"join_seats": map[string]any{"schema_version": 1},
	}
}

func checkStoreFixture(t *testing.T, name, id string, shape *contract.Shape, sample any) {
	t.Helper()
	root := "../../docs/design/slice-1-contracts/schemas"
	compiler := jsonschema.NewCompiler()
	for _, path := range []string{filepath.Join(root, "common.schema.json"), filepath.Join(root, "store", "membership-"+name+".schema.json")} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		document, err := jsonschema.UnmarshalJSON(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(document.(map[string]any)["$id"].(string), document); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(id)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(sample)
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	check := func(label string, valid bool) {
		t.Helper()
		raw, err := json.Marshal(obj)
		if err != nil {
			t.Fatal(err)
		}
		schemaErr := schema.Validate(obj)
		_, refusal := contract.Decode(raw, shape)
		if (schemaErr == nil) != valid || (refusal == nil) != valid {
			t.Errorf("%s: schema = %v, decoder = %v, valid = %t", label, schemaErr, refusal, valid)
		}
	}
	check("complete record", true)
	for key, value := range obj {
		delete(obj, key)
		check("missing "+key, false)
		obj[key] = value
	}
	obj["unexpected"] = true
	check("unknown field", false)
	delete(obj, "unexpected")
	if name == "join_intents" {
		obj["state"] = "offered"
		obj["offer"] = map[string]any{"by": "operator", "project": exampleProject, "role": "worker"}
		check("offered intent", true)
		obj["state"] = "choosing_workspace"
		obj["workspace"] = map[string]any{"reference": "example-workspace", "mapping_id": nil}
		check("workspace choice", true)
		obj["workspace"] = map[string]any{"reference": "example-workspace"}
		check("workspace with missing mapping_id", false)
	}
}
