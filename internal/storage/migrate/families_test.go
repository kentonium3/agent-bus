package migrate

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
)

// Risk: strict migration reopen and the live reader disagree on a stored shape,
// for example a format-4 digest form the live reader rejects (B1).
func TestFrozenCurrentFormatMatchesLiveFamilies(t *testing.T) {
	live := Families()
	frozen, ok := live.MigrationFamilies(storage.CurrentFormat)
	if !ok {
		t.Fatal("no frozen current-format registry")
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
		// Capacity is additive on first write, so its absence stays valid.
		if got.Additive != want.Additive {
			t.Errorf("%s additive = %v, want %v", want.Name, got.Additive, want.Additive)
		}
		delete(byName, want.Name)
		if got.Kind != want.Kind {
			t.Errorf("%s kind = %v, want %v", want.Name, got.Kind, want.Kind)
		}
		// No exception for membership/seats (D110, Mission C WP05): the live seat
		// shape requires the three format-6 members, as format 6 does. A live
		// shape that reads a seat without them fails here.
		assertSameShape(t, want.Name, got.Shape, want.Shape)
		if want.Name == "governance/approvals" {
			// Scoped intent approvals kept one shape from format 2 until the format-6 seat grant basis.
			assertSameShape(t, "format 2 "+want.Name, frozenShape(t, 2, want.Name), frozenShape(t, 5, want.Name))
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
	v4 := slices.Concat(v2, []definition{{"messaging/capacity", "sss", record},
		{"manager/commitments", "ss", record}, {"manager/operator_steps", "ss", record}, {"manager/lead_absence", "s", record},
		{"manager/waits", "ss", record}})
	// Formats 5 to 7 change shapes only: no family, kind or key layout. The
	// signals format adds one family, which no earlier frozen list may gain.
	signals := slices.Concat(v4, []definition{{"manager/signals", "s", record}})
	// The names format (D135) adds the seat numbers and the join seat index.
	names := slices.Concat(signals, []definition{{"membership/seat_numbers", "ss", record}, {"membership/join_seats", "s", index}})
	if len(frozenFamilies) != 10 {
		t.Fatalf("%d frozen formats, but the matrix below names 1 to 9", len(frozenFamilies)-1)
	}
	for format, want := range map[int][]definition{1: v1, 2: v2, 3: v2, 4: v4, 5: v4, 6: v4, 7: v4, 8: signals, 9: names} {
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

func TestPre4aFormat3StoreReopensAndRollsBack(t *testing.T) {
	// Produced at 09628dd using the format-3 registry, with two sessions and seedPending.
	fixture := read(t, filepath.Join("testdata", "pre4a", "store.db"))
	const digest = "e04a08fa5b4e01bd4235799d4e18c82e83486085088575cf606ba5bf7a80b13c"
	if got := fmt.Sprintf("%x", sha256.Sum256(fixture)); got != digest {
		t.Fatalf("pre-4a store SHA-256 = %s, want %s", got, digest)
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	root := filepath.Join(parent, "controller")
	must(t, platform.CreateOwnerOnlyDir(root))
	storePath := filepath.Join(root, "store.db")
	must(t, platform.WriteAtomic(storePath, fixture, 0600))

	// The frozen format-3 registry at 09628dd inherited the session shape unchanged.
	oldFamilies := widen(frozenFamilies[3], map[string]*contract.Shape{"membership/sessions": session1})
	// The old binary strictly reopens only format 3 with its own shapes.
	oldReader := func() error {
		return storage.WithMigrationStore(root, oldFamilies, false, func(m *storage.MigrationStore, _ int) error {
			return m.StrictReopen(3, nil)
		})
	}
	pending := func() (delivery, obligation []byte) {
		return stoppedRow(t, root, "messaging", "deliveries", []any{deliveryID}),
			stoppedRow(t, root, "messaging", "obligations", []any{requestID, assignee})
	}
	delivery, obligation := pending()
	for _, check := range []struct {
		raw          []byte
		field, value string
	}{
		{delivery, "consumption", "pending"}, {obligation, "state", "open"},
	} {
		var row map[string]any
		must(t, json.Unmarshal(check.raw, &row))
		if row[check.field] != check.value {
			t.Fatalf("pre-4a fixture %s = %v, want %s", check.field, row[check.field], check.value)
		}
	}
	assertPending := func(phase string) {
		if gotDelivery, gotObligation := pending(); !bytes.Equal(gotDelivery, delivery) || !bytes.Equal(gotObligation, obligation) {
			t.Fatalf("the pending delivery or open obligation changed after %s", phase)
		}
	}
	must(t, oldReader())

	// Upgrading takes the format-3 rollback snapshot before any write.
	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(parent, "snapshots"))
	must(t, err)
	assertMigrationSnapshot(t, result, 3)

	store, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	must(t, store.Update(func(tx *storage.Tx) error {
		bucket := store.Owner("membership").In(tx)
		raw, found, err := bucket.Get("sessions", []any{assignee})
		must(t, err)
		if !found {
			t.Fatal("pre-4a fixture lacks the assignee session")
		}
		var session map[string]json.RawMessage
		must(t, json.Unmarshal(raw, &session))
		if _, found := session["wake"]; found {
			t.Fatal("pre-4a fixture has a wake declaration")
		}
		session["wake"] = json.RawMessage(`{"conduct":"silent","wake":"on","wake_group_progress":false}`)
		at, err := contract.ParseTime(fixtureTime)
		must(t, err)
		tx.SetNow(at)
		tx.Change(storage.Change{By: "command", Name: "wake.configure"})
		return bucket.PutRecord("sessions", []any{assignee}, session)
	}))
	must(t, store.Close())

	must(t, offline(root, false, func(m *storage.MigrationStore, format int) error {
		if format != storage.CurrentFormat {
			t.Fatalf("store format = %d, want %d", format, storage.CurrentFormat)
		}
		return m.StrictReopen(format, nil)
	}))
	assertPending("strict reopen")
	refusal(t, oldReader(), contract.CodeMigrationRequired)

	copySnapshot(t, *result.Snapshot, storePath)
	if err := oldReader(); err != nil {
		t.Fatalf("old reader after snapshot restore: %v", err)
	}
	assertPending("snapshot restore")
}
