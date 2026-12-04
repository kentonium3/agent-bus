package status

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const testSession = "s-00000000000000000000000001"

var testTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestObservationShapes(t *testing.T) {
	shapetest.AssertMatches(t, requestShape, "urn:agent-bus:contract:op.observation.report.request:1")
	shapetest.AssertMatches(t, observationsShape, "urn:agent-bus:contract:store.status.observations:1")
}

func TestCountersShape(t *testing.T) {
	const schemaID = "urn:agent-bus:contract:store.status.counters:1"
	compiler := jsonschema.NewCompiler()
	for id, path := range map[string]string{
		schemaID:                          "store/status-counters.schema.json",
		"urn:agent-bus:contract:common:1": "common.schema.json",
	} {
		file, err := os.Open("../../docs/design/slice-1-contracts/schemas/" + path)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(id, doc); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(schemaID)
	if err != nil {
		t.Fatal(err)
	}
	const base = `{"schema_version":1,"id":"example","revision":1,"generation":1,"created_at":"2026-01-01T00:00:00.000Z","updated_at":"2026-01-01T00:00:00.000Z","last_change":{"by":"rule","name":"example","actor":null}`
	for _, tc := range []struct {
		field string
		valid bool
	}{{`,"value":0`, true}, {`,"value":-1`, false}, {`,"value":"0"`, false}, {"", false}} {
		raw := base + tc.field + "}"
		value, err := jsonschema.UnmarshalJSON(strings.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		_, refusal := contract.Decode([]byte(raw), countersShape)
		if err := schema.Validate(value); (err == nil) != tc.valid || (refusal == nil) != tc.valid {
			t.Errorf("field %q: JSON Schema error=%v, decoder error=%v", tc.field, err, refusal)
		}
	}
}

func observationBody(id int, subject, value string, observed time.Time) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(
		`{ "value":%q, "schema_version":1, "observation_id":"o-%026d", "subject":%q, "observed_at":%q, "interval_seconds":10 }`,
		value, id, subject, contract.FormatTime(observed)))
}

func report(t *testing.T, store *storage.Store, handler op.Op, body json.RawMessage, now time.Time) (map[string]any, bool) {
	t.Helper()
	if _, refusal := contract.Decode(body, handler.Shape); refusal != nil {
		t.Fatal(refusal)
	}
	var result contract.Result
	var wrote bool
	err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(now)
		before := tx.Generation()
		var err error
		result, err = handler.Handle(&op.Call{
			Body: body, Tx: tx, Now: now, Principal: op.Principal{Kind: op.Session, SessionID: testSession},
		})
		wrote = tx.Generation() != before
		return err
	})
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("report result=%+v error=%v", result, err)
	}
	return result.Data.(map[string]any), wrote
}

func TestObservationReportAppliesOnlyStrictlyNewerPerSubject(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("status"), nil, Deps{})
	handler := service.Ops()[0]
	if handler.Name != observationReport || handler.Method != "POST" ||
		handler.Bearers != op.Session || handler.Owner != "status" || handler.Grant != "observe" ||
		handler.OK != 200 || handler.Scope != nil || handler.Replay != nil || handler.Warnings != nil ||
		handler.Policy(nil, op.Principal{}) != (op.Policy{Header: op.HeaderForbidden, Key: op.KeyFromObservationID, Renew: op.RenewNever}) {
		t.Fatalf("unexpected operation descriptor: %+v", handler)
	}
	first := observationBody(1, wakeReadiness, "ready", testTime)
	for _, tc := range []struct {
		body    json.RawMessage
		applied bool
	}{
		{first, true},
		{observationBody(2, wakeReadiness, "not_ready", testTime.Add(-time.Second)), false},
		{observationBody(3, wakeReadiness, "not_ready", testTime), false},
		{observationBody(4, wakeNotification, "notified", testTime.Add(-time.Minute)), true},
	} {
		result, wrote := report(t, store, handler, tc.body, testTime.Add(time.Second))
		observation := result["observation"].(map[string]any)
		var request wakeObservation
		if err := json.Unmarshal(tc.body, &request); err != nil {
			t.Fatal(err)
		}
		view := result["readiness"].(*core.ReadinessView)
		if wrote != tc.applied || observation["applied"] != tc.applied || observation["id"] != request.ObservationID ||
			view == nil || view.Value == nil || *view.Value != "ready" || !view.Fresh {
			t.Errorf("report applied=%t, result=%+v, wrote=%t", tc.applied, result, wrote)
		}
	}
	// This reference has RFC 8785 member order and no extra whitespace.
	canonical := `{"interval_seconds":10,"observation_id":"o-00000000000000000000000001","observed_at":"2026-01-01T00:00:00.000Z","schema_version":1,"subject":"wake_readiness","value":"ready"}`
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(canonical)))
	err := store.View(func(tx *storage.Tx) error {
		raw, _, err := service.owned.In(tx).Get(observationsFamily, []any{testSession, wakeReadiness})
		if err != nil {
			return err
		}
		var record struct {
			storage.RecordMeta
			ContentSHA256 string `json:"content_sha256"`
		}
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		if record.ContentSHA256 != digest || record.Revision != 1 ||
			record.LastChange.Name != observationReport || record.LastChange.By != "command" ||
			record.LastChange.Actor == nil || *record.LastChange.Actor != testSession {
			t.Errorf("unexpected stored readiness record: %+v", record)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
