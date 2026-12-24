package migrate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

// testdata/format6/store.db was written by the product's own operations at
// commit ab9f50b0, the last build that read timers, limits and capacities from
// the store. That build also evaluated expected.json: every value in force for
// each project, and every session's standing and grants at three times. The
// store holds three projects with differing values, a restore between their
// publications, exceptions that have expired, expire later or apply to one
// base, and programs whose floors and role filter changed after a session had
// acknowledged them. Each session is named by its last digit.
const (
	preRestoreAck  = "s-00000000000000000000000001" // beta: acknowledged with the base exception the restore turned off
	floorlessAck   = "s-00000000000000000000000002" // beta: acknowledged example-floors before it had floors
	republishedAck = "s-00000000000000000000000004" // gamma: stale, and notified of the present digest
	roleRemovedAck = "s-00000000000000000000000005" // gamma: its role has left the policy
	nextStateAck   = "s-00000000000000000000000007" // alpha: acknowledged what is served once an exception expires
)

type format6Expectation struct {
	Projects map[string]struct {
		Timers map[string]int
		Roles  map[string]struct{ Limit, Capacity int }
	}
	Standings map[string]map[string]sessionStanding
}

type sessionStanding struct {
	Current bool
	Grants  []string
	Stale   []string
}

func format6Store(t *testing.T) (string, format6Expectation) {
	t.Helper()
	root := ownerOnlyRoot(t)
	must(t, platform.WriteAtomic(filepath.Join(root, "store.db"), read(t, "testdata/format6/store.db"), 0600))
	var expected format6Expectation
	must(t, json.Unmarshal(read(t, "testdata/format6/expected.json"), &expected))
	return root, expected
}

func migrateToCurrent(t *testing.T, root string) Result {
	t.Helper()
	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	must(t, err)
	return result
}

type memberPrograms struct{ *governance.Service }

func (p memberPrograms) Program(tx *storage.Tx, id string) (membership.ProgramView, bool, error) {
	v, ok, err := p.Service.Program(tx, id)
	return membership.ProgramView{ID: v.ID, Projects: v.Projects, Digest: v.Digest, RoleFilter: v.RoleFilter}, ok, err
}

// servedStore opens a migrated root with the services and the settings file a
// controller would serve it with.
func servedStore(t *testing.T, root string) (*storage.Store, *governance.Service, *membership.Service) {
	t.Helper()
	settings, err := adminsettings.Require(root, "example", root)
	must(t, err)
	store, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	t.Cleanup(func() { must(t, store.Close()) })
	policies := governance.New(store.Owner("governance"), nil, governance.Deps{Source: governance.SpecKittyExport{}, Settings: settings})
	members := membership.New(store.Owner("membership"), nil, membership.Deps{Effective: policies, Programs: memberPrograms{policies}})
	return store, policies, members
}

// Risk: the cutover changes a timer, floor, limit or capacity in force, makes a
// current acknowledgement stale, or makes a stale one current, now or when an
// exception expires later (NFR-001, SC-002).
func TestFormat7ChangesNoValueInForceAndNoStanding(t *testing.T) {
	root, expected := format6Store(t)
	result := migrateToCurrent(t, root)
	if result.FromVersion != 6 || result.ToVersion != storage.CurrentFormat || len(result.Steps) != storage.CurrentFormat-6 || result.Steps[0].Name != "format-7" {
		t.Fatalf("migration = %+v", result)
	}
	store, policies, members := servedStore(t, root)
	must(t, store.View(func(tx *storage.Tx) error {
		for project, want := range expected.Projects {
			expiry, err := policies.FlooredExpiry(tx, project)
			must(t, err)
			raw, err := json.Marshal(expiry)
			must(t, err)
			var timers map[string]int
			must(t, json.Unmarshal(raw, &timers))
			if !maps.Equal(timers, want.Timers) {
				t.Errorf("%s timers = %v, want %v", project, timers, want.Timers)
			}
			for role, limits := range want.Roles {
				view, found, err := policies.EffectivePolicy(tx, project, role, "", time.Now())
				if err != nil || !found || view.Role.Limit != limits.Limit || view.Role.Capacity != limits.Capacity {
					t.Errorf("%s/%s = %+v, %t, %v; want %+v", project, role, view.Role, found, err, limits)
				}
			}
		}
		return nil
	}))
	for at, sessions := range expected.Standings {
		now, err := contract.ParseTime(at)
		must(t, err)
		must(t, store.View(func(tx *storage.Tx) error {
			tx.SetNow(now)
			for id, want := range sessions {
				got := sessionStanding{Stale: []string{}}
				got.Current, got.Grants, err = members.EffectiveStanding(tx, id)
				must(t, err)
				stale, err := members.StaleAcknowledgements(tx, id)
				must(t, err)
				for _, scope := range stale {
					got.Stale = append(got.Stale, scope.Scope)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s at %s = %+v, want %+v", id, at, got, want)
				}
			}
			return nil
		}))
	}
}

// Risk: the timers a session is shown change value at the cutover. The old
// build replied with the stored timers, so it left out an optional one that ran
// on its built-in value. The new reply states it, with that same value.
func TestFormat7PresentsOptionalTimersAtTheValueInForce(t *testing.T) {
	root, expected := format6Store(t)
	var row struct{ Policy struct{ Expiry core.Expiry } }
	must(t, json.Unmarshal(stoppedRow(t, root, "governance", "policies", []any{"alpha", uint64(2)}), &row))
	presented := func(expiry core.Expiry) map[string]int {
		raw, err := json.Marshal(expiry)
		must(t, err)
		var timers map[string]int
		must(t, json.Unmarshal(raw, &timers))
		return timers
	}
	const optional = "stall_inactive_seconds"
	old := presented(row.Policy.Expiry)
	if seconds, shown := old[optional]; shown {
		t.Fatalf("the old reply shows %s = %d; the fixture must leave it out", optional, seconds)
	}
	migrateToCurrent(t, root)
	store, policies, _ := servedStore(t, root)
	must(t, store.View(func(tx *storage.Tx) error {
		view, _, err := policies.Current(tx, "alpha")
		must(t, err)
		reply := presented(view.Expiry)
		if want := expected.Projects["alpha"].Timers[optional]; reply[optional] != want || want == 0 {
			t.Errorf("%s = %d, was %d in force", optional, reply[optional], want)
		}
		for name, seconds := range old {
			if reply[name] != seconds {
				t.Errorf("%s = %d, the old reply had %d", name, reply[name], seconds)
			}
		}
		return nil
	}))
}

// Risk: a session already told of the present instructions is told again, or a
// notice still owed is dropped, because its notified digest was not carried.
func TestFormat7CarriesTheNotifiedDigest(t *testing.T) {
	root, _ := format6Store(t)
	notified := func(id string) string {
		var row struct {
			Notified string `json:"notified_digest"`
		}
		must(t, json.Unmarshal(stoppedRow(t, root, "membership", "acknowledgements", []any{id, "project"}), &row))
		return row.Notified
	}
	removed := notified(roleRemovedAck)
	migrateToCurrent(t, root)
	after := map[string]string{}
	for _, id := range []string{republishedAck, nextStateAck, roleRemovedAck} {
		after[id] = notified(id)
	}
	if removed == "" || after[roleRemovedAck] != removed {
		t.Errorf("the role-removed notice digest %q became %q", removed, after[roleRemovedAck])
	}
	store, policies, members := servedStore(t, root)
	must(t, store.View(func(tx *storage.Tx) error {
		for _, id := range []string{republishedAck, nextStateAck} {
			project, role, base, _, _, err := members.GovernanceScope(tx, id)
			must(t, err)
			view, _, err := policies.EffectivePolicy(tx, project, role, base, time.Now())
			must(t, err)
			if after[id] != view.Digest {
				t.Errorf("%s was notified of %s, served digest is %s", id, after[id], view.Digest)
			}
		}
		return nil
	}))
}

// Risk: the step restamps a record or touches a family it does not own. A new
// policy generation would turn on grants that a restore turned off.
func TestFormat7KeepsEveryStampAndEveryOtherFamily(t *testing.T) {
	root, _ := format6Store(t)
	before := storeRows(t, root)
	migrateToCurrent(t, root)
	after := storeRows(t, root)
	converted := []string{"governance/policies", "governance/roles", "governance/programs", "membership/acknowledgements"}
	stamps := func(raw []byte) []byte {
		var row map[string]json.RawMessage
		must(t, json.Unmarshal(raw, &row))
		kept := map[string]json.RawMessage{}
		for _, name := range []string{"schema_version", "id", "revision", "generation", "created_at", "updated_at", "last_change", "acknowledged_at", "state"} {
			kept[name] = row[name]
		}
		out, err := json.Marshal(kept)
		must(t, err)
		return out
	}
	if len(before) != len(after) {
		t.Errorf("the store has %d rows, had %d", len(after), len(before))
	}
	for key, raw := range before {
		got := after[key]
		if slices.ContainsFunc(converted, func(family string) bool { return strings.HasPrefix(key, family+"/") }) {
			raw, got = stamps(raw), stamps(got)
		}
		if !bytes.Equal(got, raw) {
			t.Errorf("%q changed:\n%s\n%s", key, raw, got)
		}
	}
}

// Risk: the step's frozen digest rule differs from the served one, so the
// first republication of an unchanged policy or program makes it stale.
func TestFormat7DigestsEqualTheServedOnes(t *testing.T) {
	root, _ := format6Store(t)
	migrateToCurrent(t, root)
	policies := 0
	for key, raw := range storeRows(t, root) {
		if !strings.HasPrefix(key, "governance/policies/") {
			continue
		}
		var row struct {
			ProjectDigest string `json:"project_digest"`
			Roles         []governance.RoleDigest
			Policy        json.RawMessage
		}
		must(t, json.Unmarshal(raw, &row))
		compiled, err := governance.SpecKittyExport{}.Compile(row.Policy)
		must(t, err)
		if compiled.ProjectDigest != row.ProjectDigest || !slices.Equal(compiled.RoleDigests, row.Roles) || string(compiled.Policy) != string(row.Policy) {
			t.Errorf("stored %s %v, served %s %v", row.ProjectDigest, row.Roles, compiled.ProjectDigest, compiled.RoleDigests)
		}
		policies++
	}
	if policies != 5 {
		t.Fatalf("converted %d policy revisions, want every retained one (5)", policies)
	}
	store, service, _ := servedStore(t, root)
	i := slices.IndexFunc(service.Ops(), func(o op.Op) bool { return o.Name == "program.configure" })
	must(t, store.Update(func(tx *storage.Tx) error {
		tx.SetNow(time.Now())
		tx.Change(storage.Change{By: "command", Name: "program.configure"})
		for _, body := range []string{
			`{"program":"example-floors","projects":["alpha","beta"],"directives":["Example directive."]}`,
			`{"program":"example-plain","projects":["alpha","gamma"],"directives":["Example directive."],"role_filter":[{"project":"gamma","roles":["reviewer","worker"]}]}`,
		} {
			got, err := service.Ops()[i].Handle(&op.Call{Tx: tx, Now: time.Now(), Body: json.RawMessage(body)})
			if err != nil || got.Code != contract.CodeUnchanged {
				t.Errorf("configure the same program: %s, %v", got.Code, err)
			}
		}
		return nil
	}))
}

// Risk: a stored repos list is lost, or enters an acknowledgement digest, so
// a change of repos makes every acknowledgement stale.
func TestFormat7CarriesReposInTheApprovalDigestOnly(t *testing.T) {
	const repos = `"repos":[{"agents_md":"AGENTS.md","repo":"example/one"}]`
	convert := func(extra string) (string, string, string) {
		t.Helper()
		row := `{"id":"example/1","project":"example","project_digest":"` + strings.Repeat("0", 64) + `","roles":[],"policy":{"schema_version":2,` +
			`"source":{"name":"example","revision":"r1"},"project":"example",` + extra +
			`"roles":[{"role":"worker","limit":2,"capacity":1,"needs_approval":false,"instructions":"Work.","grants":["work"]}],` +
			`"expiry":{"session_lease_seconds":90,"heartbeat_seconds":30,"retirement_seconds":1,"observation_interval_seconds":30,"handover_lease_seconds":1,"join_intent_seconds":1,"launch_join_seconds":1,"stall_not_begun_seconds":1}},` +
			`"schema_version":1,"revision":1,"generation":1,"created_at":"2000-01-01T00:00:00.000Z","updated_at":"2000-01-01T00:00:00.000Z","last_change":{"by":"command","name":"example","actor":null}}`
		value, refusal := contract.Decode([]byte(row), familyShape(format6, "governance/policies"))
		if refusal != nil {
			t.Fatal(refusal, refusal.Data)
		}
		must(t, convertPolicy(value.(*contract.Object)))
		out, err := contract.Canonical(value)
		must(t, err)
		if _, refusal := contract.Decode(out, familyShape(format7, "governance/policies")); refusal != nil {
			t.Fatal(refusal, refusal.Data)
		}
		var got struct {
			ProjectDigest string `json:"project_digest"`
			Roles         []struct{ Digest string }
		}
		must(t, json.Unmarshal(out, &got))
		return string(out), got.ProjectDigest, got.Roles[0].Digest
	}
	_, plainProject, plainRole := convert("")
	out, project, role := convert(repos + ",")
	if !strings.Contains(out, repos) {
		t.Errorf("repos are lost: %s", out)
	}
	if role != plainRole || project == plainProject {
		t.Errorf("repos changed the role digest %t and the approval digest %t; want false and true", role != plainRole, project != plainProject)
	}
	// The input mission C's publication hashes.
	want := sum([]byte(`{"project":"example",` + repos + `,"roles":[{"grants":["work"],"instructions":"Work.","needs_approval":false,"role":"worker"}],"schema_version":1}`))
	if project != want {
		t.Errorf("approval digest = %s, want %s", project, want)
	}
}

// Risk: a catalogued refusal reaches the admin as a bare state_conflict, or a
// store the step cannot convert is found only after the admin's own file was
// moved aside. The extraction reads neither an old revision nor a session.
func TestFormat7RefusesACorruptRowBeforePublishing(t *testing.T) {
	own := []byte("{\"schema_version\": 1, \"hat\": \"example\"}\n")
	for _, tc := range []struct {
		bucket, family string
		key            []any
	}{
		{"governance", "policies", []any{"alpha", uint64(2)}},
		{"governance", "policies", []any{"alpha", uint64(1)}},
		{"membership", "sessions", []any{preRestoreAck}},
	} {
		t.Run(fmt.Sprint(tc.family, tc.key), func(t *testing.T) {
			root, _ := format6Store(t)
			must(t, platform.WriteAtomic(adminsettings.Path(root), own, 0600))
			stoppedRow(t, root, tc.bucket, tc.family, tc.key) // It exists.
			db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
			must(t, err)
			must(t, db.Put(tc.bucket, tc.family, tc.key, []byte(`{"policy":1}`)))
			must(t, db.Close())
			_, err = Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
			refusal(t, err, contract.CodeRecordCorrupt)
			assertFormat(t, root, 6)
			if got := read(t, adminsettings.Path(root)); !bytes.Equal(got, own) {
				t.Errorf("the admin's file now holds %s", got)
			}
			moved, err := SupersededSettings(root)
			if err != nil || len(moved) != 0 {
				t.Errorf("superseded = %v, %v; want none", moved, err)
			}
		})
	}
}

// Risk: a date no calendar has passes the row's pattern, so the conversion
// finds it only after the admin's own file was moved aside.
func TestFormat7RefusesAnImpossibleDateBeforePublishing(t *testing.T) {
	root, _ := format6Store(t)
	own := []byte("{\"schema_version\": 1, \"hat\": \"example\"}\n")
	must(t, platform.WriteAtomic(adminsettings.Path(root), own, 0600))
	// The current policy of alpha, in the exception for the worker role.
	key := []any{"alpha", uint64(2)}
	policy := stoppedRow(t, root, "governance", "policies", key)
	damaged := bytes.Replace(policy, []byte(`"valid_until":"2099-01-01T`), []byte(`"valid_until":"2099-02-30T`), 1)
	if bytes.Equal(damaged, policy) {
		t.Fatal("the fixture has no such exception")
	}
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("governance", "policies", key, damaged))
	must(t, db.Close())
	before := storeRows(t, root)

	_, err = Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	if data := refusal(t, err, contract.CodeRecordCorrupt).Data; !reflect.DeepEqual(data, map[string]any{"bucket": "governance", "family": "policies"}) {
		t.Errorf("data = %v", data)
	}
	assertFormat(t, root, 6)
	if after := storeRows(t, root); !maps.EqualFunc(after, before, bytes.Equal) {
		t.Error("the refused migration changed the store")
	}
	if got := read(t, adminsettings.Path(root)); !bytes.Equal(got, own) {
		t.Errorf("the admin's file now holds %.60s", got)
	}
	if moved, err := SupersededSettings(root); err != nil || len(moved) != 0 {
		t.Errorf("superseded = %v, %v; want none", moved, err)
	}
}

// Risk: the live reader and the strict reopen disagree on a rule the member
// list cannot show, or either still accepts a value that left the store.
func TestFormat7ShapeAgreement(t *testing.T) {
	export := func(version, role, extra string) string {
		return `"project":"example","project_digest":"` + strings.Repeat("0", 64) + `","roles":[],"policy":{"schema_version":` + version +
			`,"source":{"name":"example","revision":"r1"},"project":"example","roles":[{"role":"worker",` + role +
			`"needs_approval":false,"instructions":"Example.","grants":[]}]` + extra + `}`
	}
	for _, tc := range []struct {
		name, fields string
		valid        bool
	}{
		{"version 3", export("3", "", ""), true},
		{"version 3 with repos", export("3", "", `,"repos":[{"repo":"example/alpha","agents_md":"AGENTS.md"}]`), true},
		{"version 2", export("2", "", ""), false},
		{"a role limit", export("3", `"limit":1,`, ""), false},
		{"timers", export("3", "", `,"expiry":{}`), false},
	} {
		for name, families := range map[string][]storage.Family{"live": Families(), "frozen": format7} {
			if _, refused := contract.Decode(exampleRecord(tc.fields), familyShape(families, "governance/policies")); (refused == nil) != tc.valid {
				t.Errorf("%s, %s shape: refusal = %v, want valid = %t", tc.name, name, refused, tc.valid)
			}
		}
	}
}

// seatPolicies answers the one question the seat writer asks of governance.
type seatPolicies struct{ membership.Policies }

func (seatPolicies) Role(_ *storage.Tx, _, role string) (core.RoleEntry, bool, error) {
	return core.RoleEntry{Role: role, NeedsApproval: true}, true, nil
}

// Risk: the seat entry mission's own writer stores a seat, with its entry
// members set or at their defaults, in a form the 6 to 7 step rewrites or the
// format-7 reader refuses, or the step drops the policy's repo list beside it.
func TestFormat7KeepsSeatsTheSeatWriterWrote(t *testing.T) {
	profile := map[string]any{"config_home": "/srv/example/config", "state_home": "/srv/example/state"}
	repos := []any{map[string]any{"repo": "example-org/one", "agents_md": "AGENTS.md"}}
	root := fixtureWithFamilies(t, frozenFamilies[6], func(s *storage.Store, tx *storage.Tx) error {
		at, err := contract.ParseTime(fixtureTime)
		if err != nil {
			return err
		}
		tx.SetNow(at)
		g := s.Owner("governance").In(tx)
		role := map[string]any{"role": "worker", "limit": 1, "capacity": 1, "needs_approval": true, "instructions": "Example.", "grants": []string{"send"}}
		if err := g.PutRecord("policies", []any{policyKeyProject, uint64(1)}, map[string]any{
			"id": "example/1", "project": "example", "project_digest": strings.Repeat("0", 64),
			"roles": []any{map[string]any{"role": "worker", "digest": strings.Repeat("1", 64)}},
			"policy": map[string]any{"schema_version": 2, "source": map[string]any{"name": "example", "revision": "r1"}, "project": "example",
				"repos": repos, "roles": []any{role}, "expiry": map[string]any{"session_lease_seconds": 60, "heartbeat_seconds": 10, "retirement_seconds": 60,
					"observation_interval_seconds": 10, "handover_lease_seconds": 60, "join_intent_seconds": 60, "launch_join_seconds": 60,
					"stall_not_begun_seconds": 60}},
		}); err != nil {
			return err
		}
		if err := g.PutIndex("policy_current", []any{policyKeyProject}, uint64(1)); err != nil {
			return err
		}
		ops := membership.New(s.Owner("membership"), nil, membership.Deps{Policies: seatPolicies{}}).Ops()
		i := slices.IndexFunc(ops, func(o op.Op) bool { return o.Name == "seat.configure" })
		if i < 0 {
			return fmt.Errorf("membership registers no seat.configure operation")
		}
		for seat, entry := range map[string]map[string]any{
			boundSeat: {"autostart": true, "role_approval": true, "operator_profile": profile, "conversation_ref": boundRef},
			"spare":   {},
		} {
			body := map[string]any{"schema_version": 1, "seat": seat, "project": "example", "role": "worker", "machine": "workstation",
				"backend": "terminal", "provider": "claude_code", "workspace": seatWorkspace}
			maps.Copy(body, entry)
			raw, err := json.Marshal(body)
			if err != nil {
				return err
			}
			result, err := ops[i].Handle(&op.Call{Tx: tx, Now: at, Principal: op.Principal{Kind: op.Operator, CredentialID: seatLauncher}, Body: raw})
			if err != nil || result.Code != contract.CodeOK {
				return fmt.Errorf("seat.configure %s = %s, %v", seat, result.Code, err)
			}
		}
		return nil
	})
	rewriteFormat(t, root, 6)
	before := storeRows(t, root)
	migrateToCurrent(t, root)
	after := storeRows(t, root)
	for _, seat := range []string{boundSeat, "spare"} {
		key := seatRowKey(t, seat)
		if len(before[key]) == 0 || !bytes.Equal(before[key], after[key]) {
			t.Errorf("seat %s row changed:\nbefore %s\nafter  %s", seat, before[key], after[key])
		}
	}
	entered := liveSeat(t, root, boundSeat)
	approval, _ := entered["role_approval"].(map[string]any)
	if entered["autostart"] != true || approval["by"] != seatLauncher || approval["at"] != fixtureTime ||
		!reflect.DeepEqual(entered["operator_profile"], profile) || entered["conversation_ref"] != boundRef {
		t.Errorf("the seat with entry members = %v", entered)
	}
	spare := liveSeat(t, root, "spare")
	for member, value := range format6SeatDefaults {
		if got, present := spare[member]; !present || !reflect.DeepEqual(got, value) {
			t.Errorf("default seat %s = %v (present: %t), want %v", member, got, present, value)
		}
	}
	policies := 0
	for name, raw := range after {
		if !strings.HasPrefix(name, "governance/policies/") {
			continue
		}
		policies++
		var row struct {
			Policy struct{ Repos []any }
		}
		must(t, json.Unmarshal(raw, &row))
		if !reflect.DeepEqual(row.Policy.Repos, repos) {
			t.Errorf("stored repos = %v, want %v", row.Policy.Repos, repos)
		}
	}
	if policies != 1 {
		t.Errorf("policy rows = %d, want 1", policies)
	}
}
