package migrate

import (
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/manager"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/messaging"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestLiveRecordEnvelopes(t *testing.T) {
	const at = `"2000-01-01T00:00:00.000Z"`
	const keyFields = `"hash":"` + zeroEnvelopeDigest + `","status":"active","expires_at":` + at + `,"max_registrations":1,"uses":0`
	for _, tc := range []struct {
		families []storage.Family
		name     string
		fields   string
	}{
		{identity.Families(), "identity/registration_keys", keyFields + `,"epoch":1`},
		{governance.Families(), "governance/projects", `"enabled":true`},
		{membership.Families(), "membership/agents", `"machine":"example","provider":"codex","model":"example","capabilities_declared":[],"base":"c-00000000000000000000000001"`},
		{messaging.Families(), "messaging/cursors", `"sequence":0`},
		{manager.Families(), "manager/alerts", `"rule":"not_begun","subject":"d-00000000000000000000000001","episode":1,"raised_at":` + at + `,"message":null`},
		{status.Families(), "status/counters", `"value":0`},
		{status.Families(), "status/observations", `"source":"s-00000000000000000000000001","subject":"wake_readiness","observation_id":"o-00000000000000000000000001","observed_at":` + at + `,"received_at":` + at + `,"interval_seconds":1,"value":"ready","content_sha256":"` + zeroEnvelopeDigest + `"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertRecordEnvelope(t, liveEnvelopeShape(t, tc.families, tc.name), tc.fields)
		})
	}
}

const zeroEnvelopeDigest = "0000000000000000000000000000000000000000000000000000000000000000"

func TestGovernanceProgramEnvelopeID(t *testing.T) {
	families := governance.Families()
	program := liveEnvelopeShape(t, families, "governance/programs")
	project := liveEnvelopeShape(t, families, "governance/projects")
	programRow := string(exampleRecord(`"projects":["example"],"directives":[],"digest":"` + zeroEnvelopeDigest + `"`))
	projectRow := string(exampleRecord(`"enabled":true`))
	for _, tc := range []struct {
		name, id string
		code     contract.Code
	}{
		{"64 characters", strings.Repeat("a", 64), ""},
		{"65 characters", strings.Repeat("a", 65), contract.CodeRequestInvalid},
		{"uppercase", "Example", contract.CodeRequestInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := `"id":` + strconv.Quote(tc.id)
			pointer, reason := "/id", "format"
			if tc.code == "" {
				pointer, reason = "", ""
			}
			assertEnvelopeResult(t, program, strings.Replace(programRow, `"id":"example"`, id, 1), tc.code, pointer, reason)
			assertEnvelopeResult(t, project, strings.Replace(projectRow, `"id":"example"`, id, 1), "", "", "")
		})
	}
}

func TestFrozenFormat1RecordEnvelope(t *testing.T) {
	const fields = `"hash":"` + zeroEnvelopeDigest + `","status":"active","expires_at":"2000-01-01T00:00:00.000Z","max_registrations":1,"uses":0`
	const name = "identity/registration_keys"
	legacy := frozenShape(t, 1, name)
	live := liveEnvelopeShape(t, identity.Families(), name)
	assertRecordEnvelope(t, legacy, fields)
	assertEnvelopeResult(t, live, string(exampleRecord(fields)), contract.CodeRequestInvalid, "/epoch", "missing")
	assertEnvelopeResult(t, legacy, string(exampleRecord(fields+`,"epoch":1`)), contract.CodeRequestInvalid, "", "unknown_member")
}

func liveEnvelopeShape(t *testing.T, families []storage.Family, name string) *contract.Shape {
	t.Helper()
	for _, family := range families {
		if family.Name == name && family.Kind == storage.Record {
			return family.Shape
		}
	}
	t.Fatalf("missing live record family %s", name)
	return nil
}

func assertRecordEnvelope(t *testing.T, shape *contract.Shape, fields string) {
	t.Helper()
	base := string(exampleRecord(fields))
	assertEnvelopeResult(t, shape, base, "", "", "")
	for _, tc := range []struct {
		name, old, replacement, pointer, reason string
	}{
		{"missing version", `"schema_version":1,`, "", "/schema_version", "missing"},
		{"missing metadata", `,"id":"example","revision":1`, "", "/id", "missing"},
		{"missing actor", `,"actor":null`, "", "/last_change/actor", "missing"},
		{"empty id", `"id":"example"`, `"id":""`, "/id", "format"},
		{"maximum id", `"id":"example"`, `"id":"` + strings.Repeat("é", 300) + `"`, "", ""},
		{"long id", `"id":"example"`, `"id":"` + strings.Repeat("é", 301) + `"`, "/id", "format"},
		{"empty actor", `"actor":null`, `"actor":""`, "", ""},
		{"maximum actor", `"actor":null`, `"actor":"` + strings.Repeat("é", 64) + `"`, "", ""},
		{"long actor", `"actor":null`, `"actor":"` + strings.Repeat("é", 65) + `"`, "/last_change/actor", "format"},
		{"zero revision", `"revision":1`, `"revision":0`, "/revision", "format"},
		{"zero generation", `"generation":1`, `"generation":0`, "/generation", "format"},
		{"safe maximum revision and generation", `"revision":1,"generation":1`, `"revision":9007199254740991,"generation":9007199254740991`, "", ""},
		{"created timestamp", `"created_at":"2000-01-01T00:00:00.000Z"`, `"created_at":"2000-01-01T00:00:00Z"`, "/created_at", "format"},
		{"updated timestamp", `"updated_at":"2000-01-01T00:00:00.000Z"`, `"updated_at":"2000-01-01T00:00:00.000+00:00"`, "/updated_at", "format"},
		{"unknown member", `"id":"example"`, `"id":"example","extra":null`, "", "unknown_member"},
		{"unknown change member", `"actor":null`, `"actor":null,"extra":null`, "/last_change", "unknown_member"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var code contract.Code
			if tc.reason != "" {
				code = contract.CodeRequestInvalid
			}
			assertEnvelopeResult(t, shape, strings.Replace(base, tc.old, tc.replacement, 1), code, tc.pointer, tc.reason)
		})
	}
}

func assertEnvelopeResult(t *testing.T, shape *contract.Shape, raw string, code contract.Code, pointer, reason string) {
	t.Helper()
	_, refusal := contract.Decode([]byte(raw), shape)
	if code == "" {
		if refusal != nil {
			t.Fatalf("expected acceptance, got %s with data %v", refusal.Code, refusal.Data)
		}
		return
	}
	if refusal == nil {
		t.Fatalf("accepted record, want %s at %q (%s)", code, pointer, reason)
	}
	data, _ := refusal.Data.(map[string]any)
	if refusal.Code != code || data["pointer"] != pointer || data["reason"] != reason {
		t.Fatalf("got %s with data %v, want %s at %q (%s)", refusal.Code, data, code, pointer, reason)
	}
}
