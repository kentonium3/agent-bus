package migrate

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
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
		// Capacity is additive on first write, not produced by the 2→3 migration.
		if want.Additive {
			if _, exists := byName[want.Name]; exists {
				t.Errorf("additive family %s appears in frozen format 3", want.Name)
			}
			continue
		}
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
	readOnly := storage.Options{ReadOnly: true}
	store, err := storage.Open(root, oldFamilies, readOnly)
	must(t, err)
	defer func() {
		if store != nil {
			must(t, store.Close())
		}
	}()
	pending := func(tx *storage.Tx) (delivery, obligation []byte) {
		bucket := store.Owner("messaging").In(tx)
		get := func(family string, key []any) []byte {
			raw, found, err := bucket.Get(family, key)
			must(t, err)
			if !found {
				t.Fatalf("missing %s row", family)
			}
			return bytes.Clone(raw)
		}
		return get("deliveries", []any{deliveryID}), get("obligations", []any{requestID, assignee})
	}
	var delivery, obligation []byte
	must(t, store.View(func(tx *storage.Tx) error {
		delivery, obligation = pending(tx)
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
		return nil
	}))
	must(t, store.Close())
	store = nil

	snapshotDir := filepath.Join(parent, "snapshots")
	must(t, platform.CreateOwnerOnlyDir(snapshotDir))
	manifest, err := Snapshot(root, snapshotDir)
	must(t, err)
	if manifest.FormatVersion != 3 {
		t.Fatalf("snapshot format = %d, want 3", manifest.FormatVersion)
	}
	snapshotName, _ := SnapshotFiles(manifest)

	store, err = storage.Open(root, Families(), storage.Options{})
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
	store = nil

	must(t, offline(root, false, func(m *storage.MigrationStore, format int) error {
		if format != 3 {
			t.Fatalf("store format = %d, want 3", format)
		}
		return m.StrictReopen(format, nil)
	}))
	store, err = storage.Open(root, Families(), readOnly)
	must(t, err)
	assertPending := func(phase string) {
		must(t, store.View(func(tx *storage.Tx) error {
			gotDelivery, gotObligation := pending(tx)
			if !bytes.Equal(gotDelivery, delivery) || !bytes.Equal(gotObligation, obligation) {
				t.Fatalf("the pending delivery or open obligation changed after %s", phase)
			}
			return nil
		}))
	}
	assertPending("strict reopen")
	must(t, store.Close())
	store = nil

	store, err = storage.Open(root, oldFamilies, readOnly)
	var refusal *contract.Refusal
	wantData := map[string]any{"bucket": "membership", "family": "sessions"}
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeRecordCorrupt || !reflect.DeepEqual(refusal.Data, wantData) {
		t.Fatalf("old reader after declaration: got %+v, want record_corrupt for membership/sessions", err)
	}

	copySnapshot(t, filepath.Join(snapshotDir, snapshotName), storePath)
	store, err = storage.Open(root, oldFamilies, readOnly)
	if err != nil {
		t.Fatalf("old reader after snapshot restore: %v", err)
	}
	assertPending("snapshot restore")
}
