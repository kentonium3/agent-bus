package migrate

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

// Format-6 sequence (contract-tests.md D110, C-1). The entry-format-six vector
// runs TestFormat6MigrateReopenRestore and its three named cases.
const (
	boundSeat        = "desk"
	boundRef         = "conversation-1"
	seatLaunch       = "l-00000000000000000000000001"
	seatLauncher     = "c-00000000000000000000000001"
	approvalID       = "p-00000000000000000000000001"
	seatWorkspace    = "/srv/example"
	policyKeyProject = "example"
)

var format6SeatDefaults = map[string]any{"autostart": false, "role_approval": nil, "operator_profile": nil}

func format5SeatFixture(t *testing.T, extra func(*storage.Bucket) error) string {
	t.Helper()
	root := fixtureWithFamilies(t, frozenFamilies[5], func(s *storage.Store, tx *storage.Tx) error {
		at, err := contract.ParseTime(fixtureTime)
		if err != nil {
			return err
		}
		tx.SetNow(at)
		if err := seedPending(s, tx); err != nil {
			return err
		}
		b := s.Owner("membership").In(tx)
		if err := b.PutRecord("sessions", []any{assignee}, map[string]any{
			"id": assignee, "agent": agent, "conversation_ref": boundRef, "project": "example", "role": "worker",
			"state": "idle", "presence": "idle", "restriction": "none", "lease_deadline": leaseDeadline, "retire_deadline": nil,
			"incarnation": 1, "seat": boundSeat, "away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil,
		}); err != nil {
			return err
		}
		seat := func(id, backend, state string, workspace, reservation, session, conversation any) error {
			return b.PutRecord("seats", []any{id}, map[string]any{
				"id": id, "project": "example", "role": "worker", "machine": "workstation", "backend": backend, "provider": "claude_code",
				"workspace": workspace, "state": state, "hold": false, "hold_epoch": 2, "reservation": reservation,
				"bound_session": session, "conversation_ref": conversation,
			})
		}
		for _, err := range []error{
			// A configured terminal seat with a bound conversation.
			seat(boundSeat, "terminal", "ready", seatWorkspace, nil, assignee, boundRef),
			// A launch in flight: its reservation must survive untouched.
			seat("launching", "terminal", "starting", seatWorkspace, map[string]any{
				"launch_id": seatLaunch, "conversation_ref": "conversation-2", "launcher": seatLauncher,
				"launch_proof_sha256": strings.Repeat("0", 64), "mode": "new", "reserved_at": fixtureTime, "join_deadline": leaseDeadline,
				"dispatch": "outstanding", "process": "unknown",
			}, nil, nil),
			// A vacant seat that never bound: no conversation is guessed for it.
			seat("spare", "hosted", "vacant", nil, nil, nil, nil),
		} {
			if err != nil {
				return err
			}
		}
		g := s.Owner("governance").In(tx)
		role := map[string]any{"role": "worker", "limit": 1, "capacity": 1, "needs_approval": true, "instructions": "Example.", "grants": []string{"send"}}
		if err := g.PutRecord("policies", []any{policyKeyProject, uint64(1)}, map[string]any{
			"id": "example/1", "project": "example", "project_digest": strings.Repeat("0", 64),
			"roles": []any{map[string]any{"role": "worker", "digest": strings.Repeat("1", 64)}},
			"policy": map[string]any{"schema_version": 2, "source": map[string]any{"name": "example", "revision": "r1"}, "project": "example",
				"roles": []any{role}, "expiry": map[string]any{"session_lease_seconds": 60, "heartbeat_seconds": 10, "retirement_seconds": 60,
					"observation_interval_seconds": 10, "handover_lease_seconds": 60, "join_intent_seconds": 60, "launch_join_seconds": 60,
					"stall_not_begun_seconds": 60}},
		}); err != nil {
			return err
		}
		if err := g.PutIndex("policy_current", []any{policyKeyProject}, uint64(1)); err != nil {
			return err
		}
		if err := g.PutRecord("approvals", []any{approvalID}, map[string]any{
			"id": approvalID, "kind": "intent", "bound_to": "j-00000000000000000000000001", "approved_by": seatLauncher,
			"approved_at": fixtureTime, "state": "approved", "project": "example", "role": "worker",
		}); err != nil {
			return err
		}
		if extra != nil {
			return extra(b)
		}
		return nil
	})
	rewriteFormat(t, root, 5)
	return root
}

// strictFormat5Reader stands in for the format-5 binary: the frozen format-5
// registry is the shape set that binary read.
func strictFormat5Reader(root string) error {
	return storage.WithMigrationStore(root, Families(), false, func(m *storage.MigrationStore, _ int) error {
		return m.StrictReopen(5, nil)
	})
}

func seatRowKey(t *testing.T, id string) string {
	t.Helper()
	key, err := stoppedstore.EncodeKey("membership", "seats", []any{id})
	must(t, err)
	return "membership/seats/" + string(key)
}

// Risk: the cutover guesses a conversation or an approval, drops a binding or
// a reservation, rewrites a seat's revision or timestamps, or touches a policy,
// a grant or outstanding work (AD-5, Directive 6).
func TestFormat6DefaultsAndPreservation(t *testing.T) {
	root := format5SeatFixture(t, nil)
	before := storeRows(t, root)
	_, err := Migrate(root, 6, filepath.Join(root, "snapshots"))
	must(t, err)
	after := storeRows(t, root)
	seats := 0
	for name, raw := range before {
		if !strings.HasPrefix(name, "membership/seats/") {
			if !bytes.Equal(after[name], raw) {
				t.Errorf("%s changed: %s", name, after[name])
			}
			continue
		}
		seats++
		var want, got map[string]any
		must(t, json.Unmarshal(raw, &want))
		must(t, json.Unmarshal(after[name], &got))
		for member, value := range format6SeatDefaults {
			if _, old := want[member]; old {
				t.Fatalf("the format-5 fixture already has %s", member)
			}
			want[member] = value
		}
		// Everything else, including revision, generation, timestamps,
		// last_change, the reservation and the binding, is the format-5 value.
		if !reflect.DeepEqual(got, want) {
			t.Errorf("seat %s = %s", name, after[name])
		}
	}
	if seats != 3 || len(after) != len(before) {
		t.Fatalf("migrated %d seats; %d rows before, %d after", seats, len(before), len(after))
	}
	for _, name := range []string{"governance/policies/", "governance/approvals/", "messaging/deliveries/"} {
		if !slicesContainsPrefix(before, name) {
			t.Fatalf("the fixture has no %s row", name)
		}
	}
	var unbound struct {
		ConversationRef *string `json:"conversation_ref"`
	}
	must(t, json.Unmarshal(after[seatRowKey(t, "spare")], &unbound))
	if unbound.ConversationRef != nil {
		t.Fatalf("the vacant seat gained conversation %q", *unbound.ConversationRef)
	}
}

func slicesContainsPrefix(rows map[string][]byte, prefix string) bool {
	for name := range rows {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// liveSeat reads one seat through production storage and the live reader, the
// record that seat status serves.
func liveSeat(t *testing.T, root, id string) map[string]any {
	t.Helper()
	store, err := storage.Open(root, Families(), storage.Options{ReadOnly: true})
	must(t, err)
	defer func() { must(t, store.Close()) }()
	var seat map[string]any
	must(t, store.View(func(tx *storage.Tx) error {
		raw, found, err := store.Owner("membership").In(tx).Get("seats", []any{id})
		if err != nil || !found {
			t.Fatalf("seat %s: found = %t, err = %v", id, found, err)
		}
		for _, family := range Families() {
			if family.Name == "membership/seats" {
				if _, refused := contract.Decode(raw, family.Shape); refused != nil {
					t.Fatalf("the live reader refuses seat %s: %v", id, refused)
				}
			}
		}
		return json.Unmarshal(raw, &seat)
	}))
	return seat
}

// seatStatus runs the production seat.status handler as the operator on a
// strictly reopened store and returns the served seat.
func seatStatus(t *testing.T, root, id string) map[string]any {
	t.Helper()
	store, err := storage.Open(root, Families(), storage.Options{ReadOnly: true})
	must(t, err)
	defer func() { must(t, store.Close()) }()
	ops := membership.New(store.Owner("membership"), nil, membership.Deps{}).Ops()
	i := slices.IndexFunc(ops, func(o op.Op) bool { return o.Name == "seat.status" })
	if i < 0 {
		t.Fatal("membership registers no seat.status operation")
	}
	var served struct {
		Seat map[string]any `json:"seat"`
	}
	must(t, store.View(func(tx *storage.Tx) error {
		result, err := ops[i].Handle(&op.Call{Tx: tx, Now: tx.Now(), Principal: op.Principal{Kind: op.Operator}, Query: map[string]string{"seat": id}})
		if err != nil {
			return err
		}
		if result.Code != contract.CodeOK || result.Scope == nil || result.Scope.Seat != id {
			t.Fatalf("seat.status result = %+v", result)
		}
		raw, err := json.Marshal(result.Data)
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, &served)
	}))
	return served.Seat
}

// Risk: a migrated store does not reopen strictly, loses a seat's binding, or
// cannot be put back to format 5 before the first format-6 write (P15; quickstart 18).
func TestFormat6MigrateReopenRestore(t *testing.T) {
	root := format5SeatFixture(t, nil)
	storePath := filepath.Join(root, "store.db")
	before := storeRows(t, root)
	sourceGeneration := migrationMeta(t, root).Generation
	var result Result

	t.Run("migrate", func(t *testing.T) {
		var err error
		result, err = Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
		must(t, err)
		if result.FromVersion != 5 || result.ToVersion != storage.CurrentFormat || len(result.Steps) != storage.CurrentFormat-5 || result.Steps[0].Name != "format-6" {
			t.Fatalf("migration = %+v", result)
		}
		if manifest := assertMigrationSnapshot(t, result, 5); manifest.Generation != sourceGeneration {
			t.Fatalf("rollback snapshot generation = %d, want source %d", manifest.Generation, sourceGeneration)
		}
		assertFormat(t, root, storage.CurrentFormat)
		// Two strict reopens through the live reader, then the seat as status reads it.
		for range 2 {
			seat := liveSeat(t, root, boundSeat)
			want := map[string]any{"conversation_ref": boundRef, "bound_session": assignee, "state": "ready", "backend": "terminal", "workspace": seatWorkspace}
			for member, value := range format6SeatDefaults {
				want[member] = value
			}
			for member, value := range want {
				if got, present := seat[member]; !present || !reflect.DeepEqual(got, value) {
					t.Errorf("seat %s = %v (present: %t), want %v", member, got, present, value)
				}
			}
		}
		// The public seat.status operation still serves the binding, and reports
		// the three format-6 members at their migrated defaults.
		status := seatStatus(t, root, boundSeat)
		if status["bound_session"] != assignee || status["state"] != "ready" || status["workspace"] != seatWorkspace || status["backend"] != "terminal" {
			t.Errorf("seat.status = %v", status)
		}
		for member, value := range format6SeatDefaults {
			if got, present := status[member]; !present || !reflect.DeepEqual(got, value) {
				t.Errorf("seat.status %s = %v (present: %t), want %v", member, got, present, value)
			}
		}
		// Rerunning is a no-op, and the format-5 reader no longer opens the store.
		upgraded := read(t, storePath)
		rerun, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
		must(t, err)
		if rerun.FromVersion != storage.CurrentFormat || len(rerun.Steps) != 0 || rerun.Snapshot != nil || !bytes.Equal(read(t, storePath), upgraded) {
			t.Fatalf("rerun = %+v", rerun)
		}
		refusal(t, strictFormat5Reader(root), contract.CodeMigrationRequired)
	})

	t.Run("restore", func(t *testing.T) {
		if result.Snapshot == nil {
			t.Fatal("no pre-migration snapshot to restore")
		}
		// Before any format-6 write, the snapshot gives the format-5 reader its
		// store back: the original seats, policy, grant, conversation and work.
		copySnapshot(t, *result.Snapshot, storePath)
		assertFormat(t, root, 5)
		must(t, strictFormat5Reader(root))
		journal(t, root, 0)
		restored := storeRows(t, root)
		if !reflect.DeepEqual(restored, before) {
			t.Fatal("format-5 restore changed seats, policy or outstanding work")
		}
		var seat map[string]any
		must(t, json.Unmarshal(restored[seatRowKey(t, boundSeat)], &seat))
		if _, added := seat["autostart"]; added || seat["conversation_ref"] != boundRef {
			t.Fatalf("restored seat = %v", seat)
		}
	})

	t.Run("corrupt", format6CorruptSeat)
}

// Risk: a seat the format-5 reader cannot decode is repaired, skipped or
// half-migrated, leaving a partially upgraded store (Directive 6).
func TestFormat6CorruptSeat(t *testing.T) { format6CorruptSeat(t) }

func format6CorruptSeat(t *testing.T) {
	root := format5SeatFixture(t, func(b *storage.Bucket) error {
		// A complete seat with an invalid backend. It sorts after the valid
		// seats, so a rewrite precedes it.
		return b.Put("seats", []any{"zz-corrupt"}, exampleRecord(`"project":"example","role":"worker","machine":"workstation","backend":"remote",`+
			`"provider":"claude_code","workspace":null,"state":"vacant","hold":false,"hold_epoch":0,"reservation":null,"bound_session":null,"conversation_ref":null`))
	})
	storePath := filepath.Join(root, "store.db")
	source := read(t, storePath)

	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	got := refusal(t, err, contract.CodeRecordCorrupt)
	if want := map[string]any{"bucket": "membership", "family": "seats"}; !reflect.DeepEqual(got.Data, want) {
		t.Fatalf("refusal data = %v, want %v", got.Data, want)
	}
	// The snapshot shows the 5 -> 6 step ran and refused, not an earlier check.
	if result.Snapshot == nil || result.ToVersion != 5 || len(result.Steps) != 0 || !bytes.Equal(read(t, storePath), source) {
		t.Fatalf("corrupt seat changed the store: %+v", result)
	}
	assertFormat(t, root, 5)
	journal(t, root, 0)
}

// Risk: the live reader and the frozen format-6 registry disagree on a rule
// the member list cannot show (the schema's conditional branches), or format 5
// already admits a format-6 member, so the predecessor boundary is not frozen.
func TestFormat6ShapeAgreement(t *testing.T) {
	const seat = `"project":"example","role":"worker","machine":"workstation","provider":"claude_code","state":"vacant","hold":false,` +
		`"hold_epoch":0,"reservation":null,"bound_session":null,"conversation_ref":"prebound",`
	const defaults = `"autostart":false,"role_approval":null,"operator_profile":null`
	const profile = `{"config_home":"/home/example/.config","state_home":"C:\\Users\\example\\state"}`
	const grant = `"kind":"intent","bound_to":"j-00000000000000000000000001","approved_at":"` + fixtureTime + `","state":"approved",`
	const basis = `"basis":{"seat":"desk","launch_id":"` + seatLaunch + `","approved_at":"` + fixtureTime + `"}`
	export := func(version, extra string) string {
		return `"project":"example","project_digest":"` + strings.Repeat("0", 64) + `","roles":[],"policy":{"schema_version":` + version +
			`,"source":{"name":"example","revision":"r1"},"project":"example","roles":[{"role":"worker","limit":1,"capacity":1,"needs_approval":false,` +
			`"instructions":"Example.","grants":[]}],"expiry":{"session_lease_seconds":60,"heartbeat_seconds":10,"retirement_seconds":60,` +
			`"observation_interval_seconds":10,"handover_lease_seconds":60,"join_intent_seconds":60,"launch_join_seconds":60,"stall_not_begun_seconds":60}` + extra + `}`
	}
	const repos = `,"repos":[{"repo":"example/alpha","agents_md":"AGENTS.md"},{"repo":"example/beta","agents_md":"docs/AGENTS.md","charter":".kittify/charter.md"}]`
	for _, tc := range []struct {
		name, family, fields string
		format5, format6     bool
	}{
		{name: "format-5 seat", family: "membership/seats", fields: seat + `"backend":"terminal","workspace":"/srv/example"`, format5: true},
		{name: "defaults", family: "membership/seats", fields: seat + `"backend":"terminal","workspace":"/srv/example",` + defaults, format5: false, format6: true},
		{name: "attended", family: "membership/seats", fields: seat + `"backend":"attended","workspace":"C:\\work\\example",` + defaults, format5: false, format6: true},
		{name: "terminal with a Windows workspace", family: "membership/seats", fields: seat + `"backend":"terminal","workspace":"C:\\work\\example",` + defaults, format5: false, format6: false},
		{name: "autostart terminal", family: "membership/seats", fields: seat + `"backend":"terminal","workspace":null,"autostart":true,"role_approval":null,"operator_profile":null`, format5: false, format6: true},
		{name: "autostart attended", family: "membership/seats", fields: seat + `"backend":"attended","workspace":null,"autostart":true,"role_approval":null,"operator_profile":null`, format5: false, format6: false},
		{name: "approval and profile", family: "membership/seats", fields: seat + `"backend":"hosted","workspace":null,"autostart":false,"role_approval":{"by":"` + seatLauncher +
			`","at":"` + fixtureTime + `"},"operator_profile":` + profile, format5: false, format6: true},
		{name: "approval without a time", family: "membership/seats", fields: seat + `"backend":"hosted","workspace":null,"autostart":false,"role_approval":{"by":"` + seatLauncher +
			`"},"operator_profile":null`, format5: false, format6: false},
		{name: "null autostart", family: "membership/seats", fields: seat + `"backend":"terminal","workspace":null,"autostart":null,"role_approval":null,"operator_profile":null`, format5: false, format6: false},
		{name: "no operator_profile", family: "membership/seats", fields: seat + `"backend":"terminal","workspace":null,"autostart":false,"role_approval":null`},

		{name: "scoped grant", family: "governance/approvals", fields: grant + `"approved_by":"` + seatLauncher + `","project":"example","role":"worker"`, format5: true, format6: true},
		{name: "seat grant", family: "governance/approvals", fields: grant + `"approved_by":"` + seatLauncher + `","project":"example","role":"worker",` + basis, format5: false, format6: true},
		{name: "seat grant by first use", family: "governance/approvals", fields: grant + `"approved_by":"first_use","project":"example","role":"worker",` + basis, format5: false, format6: false},
		{name: "seat grant without a scope", family: "governance/approvals", fields: grant + `"approved_by":"` + seatLauncher + `",` + basis, format5: false, format6: false},
		{name: "workspace mapping with a basis", family: "governance/approvals", fields: `"kind":"workspace_mapping","bound_to":"j-00000000000000000000000001","approved_at":"` + fixtureTime +
			`","state":"approved","approved_by":"` + seatLauncher + `","base":"` + seatLauncher + `","project":"example","workspace_ref":"example",` + basis, format5: false, format6: false},

		{name: "policy", family: "governance/policies", fields: export("2", ""), format5: true, format6: true},
		{name: "policy with repos", family: "governance/policies", fields: export("2", repos), format5: false, format6: true},
		{name: "version-1 policy with repos", family: "governance/policies", fields: export("1", repos), format5: false, format6: false},
		{name: "repo with a parent segment", family: "governance/policies", fields: export("2", `,"repos":[{"repo":"example/alpha","agents_md":"../AGENTS.md"}]`), format5: false, format6: false},
	} {
		raw := exampleRecord(tc.fields)
		shapes := map[string]*contract.Shape{"frozen": frozenShape(t, 6, tc.family)}
		for _, family := range Families() {
			// Format 7 changed the policy shape; TestFormat7ShapeAgreement owns the live one.
			if family.Name == tc.family && tc.family != "governance/policies" {
				shapes["live"] = family.Shape
			}
		}
		if len(shapes) != 2 && tc.family != "governance/policies" {
			t.Fatalf("no live %s family", tc.family)
		}
		for name, shape := range shapes {
			// The live shape has no exception: it requires what format 6 requires.
			if _, refused := contract.Decode(raw, shape); (refused == nil) != tc.format6 {
				t.Errorf("%s, %s format-6 shape: refusal = %v, want valid = %t", tc.name, name, refused, tc.format6)
			}
		}
		if _, refused := contract.Decode(raw, frozenShape(t, 5, tc.family)); (refused == nil) != tc.format5 {
			t.Errorf("%s, frozen format-5 shape: refusal = %v, want valid = %t", tc.name, refused, tc.format5)
		}
	}
}

// Risk: with format 6 registered, the 4 -> 5 step is no longer the final step,
// so a row no format-5 reader accepts would be stamped format 5 and the store
// left between formats.
func TestFormat5StepValidatesItsTargetBeforeFormat6(t *testing.T) {
	root := format4SessionFixture(t, nil)
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("governance", "projects", []any{"example"}, []byte("{}")))
	must(t, db.Close())

	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	got := refusal(t, err, contract.CodeRecordCorrupt)
	if data, _ := got.Data.(map[string]any); data["bucket"] != "governance" || data["family"] != "projects" {
		t.Fatalf("refusal data = %v, want governance/projects", got.Data)
	}
	if result.FromVersion != 4 || result.ToVersion != 4 || len(result.Steps) != 0 {
		t.Fatalf("a corrupt format-5 target left an applied step: %+v", result)
	}
	assertFormat(t, root, 4)
	journal(t, root, 0)
}

// Risk: a format-5 store already holds a policy with repos or a grant with a
// basis, which only format 6 admits. The step would succeed and leave a
// rollback snapshot the format-5 reader refuses (P15).
func TestFormat6RefusesFormat6MembersInTheFormat5Source(t *testing.T) {
	for _, tc := range []struct {
		family string
		key    []any
		member string
	}{
		{"policies", []any{policyKeyProject, uint64(1)}, `"repos":[{"repo":"example/alpha","agents_md":"AGENTS.md"}]`},
		{"approvals", []any{approvalID}, `"basis":{"seat":"desk","launch_id":"` + seatLaunch + `","approved_at":"` + fixtureTime + `"}`},
	} {
		t.Run(tc.family, func(t *testing.T) {
			root := format5SeatFixture(t, nil)
			raw := stoppedRow(t, root, "governance", tc.family, tc.key)
			if tc.family == "policies" {
				// repos belongs inside the stored export.
				raw = bytes.Replace(raw, []byte(`"policy":{`), []byte(`"policy":{`+tc.member+`,`), 1)
			} else {
				raw = append(bytes.Clone(raw[:len(raw)-1]), `,`+tc.member+`}`...)
			}
			if _, refused := contract.Decode(raw, frozenShape(t, 6, "governance/"+tc.family)); refused != nil {
				t.Fatalf("the fixture row is not a valid format-6 row: %v", refused)
			}
			db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
			must(t, err)
			must(t, db.Put("governance", tc.family, tc.key, raw))
			must(t, db.Close())
			storePath := filepath.Join(root, "store.db")
			source := read(t, storePath)

			result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
			got := refusal(t, err, contract.CodeRecordCorrupt)
			if want := map[string]any{"bucket": "governance", "family": tc.family}; !reflect.DeepEqual(got.Data, want) {
				t.Fatalf("refusal data = %v, want %v", got.Data, want)
			}
			if result.ToVersion != 5 || len(result.Steps) != 0 || !bytes.Equal(read(t, storePath), source) {
				t.Fatalf("a format-6 member in the source changed the store: %+v", result)
			}
			assertFormat(t, root, 5)
			journal(t, root, 0)
		})
	}
}
