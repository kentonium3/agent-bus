package migrate

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
)

func TestFrozenFormat3MatchesLiveFamilies(t *testing.T) {
	live := Families()
	frozen, ok := live.MigrationFamilies(3)
	if !ok {
		t.Fatal("no frozen format-3 registry")
	}
	byName := make(map[string]storage.Family, len(frozen))
	for _, family := range frozen {
		if _, exists := byName[family.Name]; exists {
			t.Fatalf("duplicate frozen family %s", family.Name)
		}
		byName[family.Name] = family
	}
	for _, want := range live {
		got, ok := byName[want.Name]
		if !ok {
			t.Errorf("missing frozen family %s", want.Name)
			continue
		}
		delete(byName, want.Name)
		if got.Kind != want.Kind {
			t.Errorf("%s kind = %v, want %v", want.Name, got.Kind, want.Kind)
		}
		assertSameShape(t, want.Name, got.Shape, want.Shape)
		if want.Name == "governance/approvals" {
			assertSameShape(t, "format 2 "+want.Name, frozenShape(t, 2, want.Name), want.Shape)
		}
	}
	for name := range byName {
		t.Errorf("unexpected frozen family %s", name)
	}
}

func TestFrozenFormat2ObservationValidationMatchesLive(t *testing.T) {
	const familyName = "status/observations"
	frozen := frozenShape(t, 2, familyName)
	live := Families()
	index := slices.IndexFunc(live, func(family storage.Family) bool { return family.Name == familyName })
	if index < 0 {
		t.Fatalf("live families omit %s", familyName)
	}

	const timesAndHash = `"received_at":"2000-01-01T00:00:00.000Z","content_sha256":"0000000000000000000000000000000000000000000000000000000000000000",`
	const wake = timesAndHash + `"source":"s-00000000000000000000000001","observation_id":"o-00000000000000000000000001","observed_at":"2000-01-01T00:00:00.000Z","interval_seconds":10,`
	const seat = timesAndHash + `"source":"seat:example","subject":"seat_report","value":{"launch_id":"l-00000000000000000000000001","hold_epoch":0,"dispatch":"completed","process":null`
	for _, tc := range []struct {
		name, fields string
		accepted     bool
	}{
		{"wake readiness", wake + `"subject":"wake_readiness","value":"ready"`, true},
		{"wake readiness rejects notification value", wake + `"subject":"wake_readiness","value":"notified"`, false},
		{"wake notification", wake + `"subject":"wake_notification","value":"notified"`, true},
		{"wake notification rejects readiness value", wake + `"subject":"wake_notification","value":"ready"`, false},
		{"seat report", seat + `,"applied":false}`, true},
		{"seat report requires applied", seat + `}`, false},
		{"unknown subject", wake + `"subject":"example","value":"ready"`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := exampleRecord(tc.fields)
			_, frozenRefusal := contract.Decode(raw, frozen)
			_, liveRefusal := contract.Decode(raw, live[index].Shape)
			if (frozenRefusal == nil) != tc.accepted || (liveRefusal == nil) != tc.accepted {
				t.Errorf("want accepted=%t, frozen refusal=%v, live refusal=%v", tc.accepted, frozenRefusal, liveRefusal)
			}
		})
	}
}

func assertSameShape(t *testing.T, path string, got, want *contract.Shape) {
	t.Helper()
	if got == nil || want == nil {
		if got != want {
			t.Errorf("%s shape presence = %t, want %t", path, got != nil, want != nil)
		}
		return
	}
	if (got.Check != nil) != (want.Check != nil) {
		t.Errorf("%s Check presence = %t, want %t", path, got.Check != nil, want.Check != nil)
	}
	if (got.Pattern == nil) != (want.Pattern == nil) || got.Pattern != nil && got.Pattern.String() != want.Pattern.String() {
		t.Errorf("%s pattern = %v, want %v", path, got.Pattern, want.Pattern)
	}
	plain := func(shape *contract.Shape) contract.Shape {
		copy := *shape
		copy.Check, copy.Pattern, copy.Items, copy.Members = nil, nil, nil, nil
		copy.Enum = slices.Sorted(slices.Values(shape.Enum))
		return copy
	}
	if a, b := plain(got), plain(want); !reflect.DeepEqual(a, b) {
		t.Errorf("%s shape = %+v, want %+v", path, a, b)
	}
	assertSameShape(t, path+"[]", got.Items, want.Items)
	if len(got.Members) != len(want.Members) {
		t.Errorf("%s has %d members, want %d", path, len(got.Members), len(want.Members))
	}
	for i := range min(len(got.Members), len(want.Members)) {
		a, b := got.Members[i], want.Members[i]
		if a.Name != b.Name || a.Required != b.Required {
			t.Errorf("%s member %d = %s (required: %t), want %s (required: %t)", path, i, a.Name, a.Required, b.Name, b.Required)
			continue
		}
		assertSameShape(t, path+"."+b.Name, a.Shape, b.Shape)
	}
}

func TestFrozenFamilyNamesKindsAndKeyLayouts(t *testing.T) {
	type definition struct {
		name, key string
		kind      storage.FamilyKind
	}
	const record, index = storage.Record, storage.Index
	v1 := []definition{
		{"identity/credentials", "s", record},
		{"identity/credential_by_hash", "s", index},
		{"identity/registration_keys", "s", record},
		{"governance/projects", "s", record},
		{"governance/roles", "ss", record},
		{"governance/policies", "su", record},
		{"governance/policy_current", "s", index},
		{"governance/approvals", "s", record},
		{"membership/agents", "s", record},
		{"membership/join_intents", "s", record},
		{"membership/acknowledgements", "ss", record},
		{"membership/seats", "s", record},
		{"membership/sessions", "s", record},
		{"membership/session_by_conversation", "ssss", index},
		{"membership/deadlines", "uss", index},
		{"messaging/messages", "u", record},
		{"messaging/message_ids", "s", index},
		{"messaging/deliveries", "s", record},
		{"messaging/inbox", "sus", index},
		{"messaging/cursors", "s", record},
		{"messaging/obligations", "ss", record},
		{"messaging/deadlines", "uss", index},
		{"manager/alerts", "ssu", record},
		{"status/observations", "ss", record},
		{"status/counters", "s", record},
	}
	v2 := slices.Concat(v1, []definition{{"identity/lockouts", "s", index}, {"governance/programs", "s", record}})
	for format, want := range map[int][]definition{1: v1, 2: v2, 3: v2} {
		got := frozenFamilies[format]
		if len(got) != len(want) {
			t.Fatalf("format %d has %d families, want %d", format, len(got), len(want))
		}
		for i, family := range got {
			expected := want[i]
			if family.Name != expected.name || family.Kind != expected.kind || family.Shape == nil {
				t.Fatalf("format %d family %d = %+v, want %+v", format, i, family, expected)
			}
			assertFrozenKeyLayout(t, family.Name, expected.key)
		}
	}
	assertFrozenKeyLayout(t, "storage/meta", "s")
	assertFrozenKeyLayout(t, "storage/migrations", "u")
	assertFrozenKeyLayout(t, "storage/retry_keys", "s")
}

func assertFrozenKeyLayout(t *testing.T, name, expected string) {
	t.Helper()
	owner, family, _ := strings.Cut(name, "/")
	parts, err := keylayout.Layout(owner, family)
	must(t, err)
	var layout strings.Builder
	for _, part := range parts {
		switch part {
		case keylayout.PartString:
			layout.WriteByte('s')
		case keylayout.PartUint64:
			layout.WriteByte('u')
		default:
			t.Fatalf("%s has an unknown key part %d", name, part)
		}
	}
	if layout.String() != expected {
		t.Fatalf("%s key = %s, want %s", name, &layout, expected)
	}
}
