package status

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestBeatState(t *testing.T) {
	for _, component := range []struct {
		name     string
		interval time.Duration
	}{
		{ComponentAPI, APIInterval},
		{ComponentSweeper, SweeperInterval},
		{ComponentMaintenance, MaintenanceInterval},
	} {
		interval := component.interval
		for _, tc := range []struct {
			name string
			beat *Beat
			want string
		}{
			{"unknown", nil, "unknown"},
			{"fresh", &Beat{At: testTime.Add(-interval), OK: true}, "fresh"},
			{"boundary", &Beat{At: testTime.Add(-3 * interval), OK: true}, "fresh"},
			{"stale", &Beat{At: testTime.Add(-3*interval - time.Millisecond), OK: true}, "stale"},
			{"failing", &Beat{At: testTime}, "failing"},
			{"stale_failure", &Beat{At: testTime.Add(-3*interval - time.Millisecond)}, "stale"},
		} {
			t.Run(component.name+"/"+tc.name, func(t *testing.T) {
				if got := BeatState(tc.beat, interval, testTime); got != tc.want {
					t.Fatalf("BeatState = %q, want %q", got, tc.want)
				}
			})
		}
	}
}

func TestRetentionRules(t *testing.T) {
	want := []RetentionRule{
		{"superseded_observation", 168 * time.Hour},
		{"replay_receipt", 24 * time.Hour},
		{"settled_reservation", 168 * time.Hour},
	}
	if !reflect.DeepEqual(RetentionRules, want) {
		t.Errorf("RetentionRules = %v, want %v", RetentionRules, want)
	}
	if PendingStall != 300*time.Second {
		t.Errorf("PendingStall = %v, want 300s", PendingStall)
	}
}

func TestStatusDataContract(t *testing.T) {
	compiler := jsonschema.NewCompiler()
	const dir = "../../docs/design"
	const responseID = "urn:agent-bus:contract:op.controller.status.response:1"
	for _, resource := range []struct{ path, id string }{
		{"slice-1-contracts/schemas/common.schema.json", "urn:agent-bus:contract:common:1"},
		{"slice-1-contracts/schemas/envelope.schema.json", "urn:agent-bus:contract:envelope:1"},
		{"slice-5-contracts/schemas/http/controller.status.response.schema.json", responseID},
	} {
		raw, err := os.ReadFile(filepath.Join(dir, resource.path))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(resource.id, doc); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(responseID)
	if err != nil {
		t.Fatal(err)
	}
	at, code, next := contract.FormatTime(testTime), "ok", "other-record"
	data := StatusData{
		Server: StatusServer{Version: "1.0.0", StartedAt: at, Ready: true},
		Store:  StatusStore{Format: 1, BinaryFormat: 1, Generation: 2, FileBytes: 1024, LastReopenMS: 5},
		Migrations: []storage.MigrationView{{
			Sequence: 1, ToVersion: 1, GenerationBefore: 1, GenerationAfter: 2,
			StartedAt: at, FinishedAt: &at, Result: "applied",
		}},
		Sessions: SessionCounts{Idle: 1, Working: 2, Gone: 3, Left: 4, Retired: 5},
		Components: []StatusComponent{
			{ComponentAPI, &at, APIInterval.Milliseconds(), BeatFresh, &code},
			{ComponentSweeper, &at, SweeperInterval.Milliseconds(), BeatFresh, &code},
			{ComponentMaintenance, nil, MaintenanceInterval.Milliseconds(), BeatUnknown, nil},
		},
		Counters: map[string]StatusCounter{"server.starts": 1},
		Families: statusContractFamilies(),
		StalledPending: []StatusStalled{{
			Session: testSession, Project: "example", Role: "worker", Count: 1, Oldest: at,
		}},
		Records: &StatusRecords{Next: &next, Items: []StatusRecord{{
			ID: "example", Revision: 1, Generation: 2, CreatedAt: at, UpdatedAt: at,
			LastChange: storage.Change{By: "rule", Name: "retirement"},
		}}},
	}
	for _, rule := range RetentionRules {
		data.Retention = append(data.Retention, StatusRetention{rule.Name, int64(rule.Age / time.Second), &at, 1})
	}
	body := contract.Envelope("controller.status", contract.Result{Code: contract.CodeOK, Data: data, Scope: &contract.Scope{Origin: "https://bus.example.test:8443"}})
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(value); err != nil {
		t.Fatal(err)
	}
}

func statusContractFamilies() []StatusFamily {
	// The response schema requires every registered family in name order.
	const names = `
governance/approvals governance/policies governance/policy_current governance/programs governance/projects governance/roles
identity/credential_by_hash identity/credentials identity/lockouts identity/registration_keys manager/alerts
manager/commitments manager/lead_absence manager/operator_steps manager/signals manager/waits
membership/acknowledgements membership/agents membership/deadlines membership/join_intents
membership/join_seats membership/seat_numbers membership/seats membership/session_by_conversation membership/sessions
messaging/capacity messaging/cursors messaging/deadlines messaging/deliveries messaging/inbox messaging/message_ids
messaging/messages messaging/obligations status/counters status/observations
storage/meta storage/migrations storage/retry_keys`
	var families []StatusFamily
	for _, name := range strings.Fields(names) {
		owner, _, _ := strings.Cut(name, "/")
		family := StatusFamily{Name: name, Owner: owner, Kind: "record", Records: 1, Read: "controller.status"}
		switch name {
		case "governance/policy_current", "identity/credential_by_hash", "identity/lockouts",
			"membership/deadlines", "membership/join_seats", "membership/session_by_conversation", "messaging/deadlines",
			"messaging/inbox", "messaging/message_ids":
			family.Kind = "index"
		case "membership/sessions":
			family.Read = "session.status"
		case "manager/commitments":
			family.Read = "commitment.read"
		case "manager/signals":
			family.Read = "signal.status"
		case "manager/waits":
			family.Read = "wait.list"
		case "messaging/capacity":
			family.Read = "capacity.read"
		case "messaging/deliveries":
			family.Read = "message.delivery"
		case "messaging/messages":
			family.Read = "message.read"
		case "messaging/obligations":
			family.Read = "work.read"
		}
		families = append(families, family)
	}
	return families
}

func TestStatusDataEmptyCollections(t *testing.T) {
	for _, tc := range []struct {
		name string
		data StatusData
		want string
	}{
		{"no_page", StatusData{}, ""},
		{"empty_page", StatusData{Records: &StatusRecords{}}, `{"items":[],"next":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.data)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(raw, &fields); err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"components", "families", "retention", "migrations", "stalled_pending"} {
				if got := string(fields[key]); got != "[]" {
					t.Errorf("%s = %q, want []", key, got)
				}
			}
			if got := string(fields["counters"]); got != "{}" {
				t.Errorf("counters = %q, want {}", got)
			}
			if got := string(fields["records"]); got != tc.want {
				t.Errorf("records = %q, want %q", got, tc.want)
			}
		})
	}
}
