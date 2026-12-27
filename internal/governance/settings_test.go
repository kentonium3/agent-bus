package governance

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

const settingsProject = "example-project"

// changedSettings moves every value the fixture export states: the export has
// lead 1/0, reviewer 1/0, worker 3/2 and the timers 6, 2, 2, 4, 120, 4, 12, 8.
func changedSettings() adminsettings.File {
	return adminsettings.File{
		Defaults: adminsettings.Values{"session_lease_seconds": 200, "heartbeat_seconds": 20, "handover_lease_seconds": 40},
		Projects: map[string]adminsettings.Project{settingsProject: {
			Timers:       adminsettings.Values{"session_lease_seconds": 100, "stall_inactive_seconds": 70, "lead_absent_seconds": 50},
			RoleLimits:   map[string]int{"lead": 2, "worker": 7},
			RoleCapacity: map[string]int{"lead": 4, "worker": 5},
		}},
		ProgramFloors: map[string]adminsettings.Values{"estate": {"lead_absent_seconds": 900, "commitment_unresponsive_windows": 6}},
	}
}

// publishedWith publishes the fixture export on a service that holds settings.
func publishedWith(t *testing.T, store *storage.Store, settings *adminsettings.Settings) (*Service, Compiled) {
	t.Helper()
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}, Settings: settings})
	raw := fixtureExport(t)
	compiled := compile(t, raw)
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": settingsProject}, contract.CodeOK, true)
	invoke(t, store, "governance.publish", service.publish, map[string]any{"export": raw, "approved_digest": compiled.ProjectDigest, "expected_revision": 0}, contract.CodeOK, true)
	return service, compiled
}

func view(t *testing.T, store *storage.Store, read func(*storage.Tx) error) {
	t.Helper()
	if err := store.View(read); err != nil {
		t.Fatal(err)
	}
}

// Risk: Role keeps the export's limit and capacity, so eligibility and
// admission ignore the admin's values (FR-009).
func TestRoleServesAdminLimitAndCapacity(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service, _ := publishedWith(t, store, settingstest.Of(t, changedSettings()))
	view(t, store, func(tx *storage.Tx) error {
		for role, want := range map[string][2]int{"lead": {2, 4}, "worker": {7, 5}, "reviewer": {1, 0}} {
			got, found, err := service.Role(tx, settingsProject, role)
			if err != nil || !found || got.Limit != want[0] || got.Capacity != want[1] {
				t.Errorf("%s = limit %d capacity %d, %v, %v; want %v", role, got.Limit, got.Capacity, found, err, want)
			}
		}
		return nil
	})
}

// Risk: the join menu reads Roles, so it would offer slots by the export's limit.
func TestRolesServeAdminLimit(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service, _ := publishedWith(t, store, settingstest.Of(t, changedSettings()))
	view(t, store, func(tx *storage.Tx) error {
		got, err := service.Roles(tx)
		want := []core.ProjectRole{
			{Project: settingsProject, Role: "lead", Limit: 2, NeedsApproval: true},
			{Project: settingsProject, Role: "reviewer", Limit: 1},
			{Project: settingsProject, Role: "worker", Limit: 7},
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("roles = %+v, %v; want %+v", got, err, want)
		}
		return nil
	})
}

// Risk: the capacity read and the role-owner check read ProjectRoles.
func TestProjectRolesServeAdminLimitAndCapacity(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service, _ := publishedWith(t, store, settingstest.Of(t, changedSettings()))
	view(t, store, func(tx *storage.Tx) error {
		roles, err := service.ProjectRoles(tx, settingsProject)
		got := map[string][2]int{}
		for _, role := range roles {
			got[role.Role] = [2]int{role.Limit, role.Capacity}
		}
		if want := map[string][2]int{"lead": {2, 4}, "reviewer": {1, 0}, "worker": {7, 5}}; err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("project roles = %v, %v; want %v", got, err, want)
		}
		return nil
	})
}

// Risk: a limit or capacity applied before hashing makes every acknowledgement
// stale after an admin edit (AD-1). The digest must equal the published one
// whatever the file says, while the view carries the admin's values.
func TestAdminValuesStayOutOfTheAcknowledgementDigest(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service, compiled := publishedWith(t, store, settingstest.Of(t, changedSettings()))
	published := map[string]string{}
	for _, role := range compiled.RoleDigests {
		published[role.Role] = role.Digest
	}
	view(t, store, func(tx *storage.Tx) error {
		for _, role := range []string{"lead", "worker"} {
			got, found, err := service.EffectivePolicy(tx, settingsProject, role, "example-base", sampleTime)
			if err != nil || !found {
				t.Fatalf("%s: %v, %v", role, found, err)
			}
			if got.Digest != published[role] {
				t.Errorf("%s digest = %s, want the published %s", role, got.Digest, published[role])
			}
			if want, _, _ := service.Role(tx, settingsProject, role); got.Role.Limit != want.Limit || got.Role.Capacity != want.Capacity || got.Role.Limit == 1 {
				t.Errorf("%s view = limit %d capacity %d, want the admin's %d and %d", role, got.Role.Limit, got.Role.Capacity, want.Limit, want.Capacity)
			}
		}
		return nil
	})
}

func timers(t *testing.T, expiry core.Expiry) map[string]int {
	t.Helper()
	var out map[string]int
	if err := json.Unmarshal(marshal(t, expiry), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// Risk: a controller-side reader gets a timer from the export, or a project
// without an entry gets nothing (FR-009). Expiry resolves on each lookup:
// project entry, else defaults, else built-in. FlooredExpiry adds the floors.
func TestExpiryResolvesFromSettingsOnEachLookup(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service, _ := publishedWith(t, store, settingstest.Of(t, changedSettings()))
	read := func(project string) core.Expiry {
		var got core.Expiry
		view(t, store, func(tx *storage.Tx) error {
			expiry, found, err := service.Expiry(tx, project)
			if !found {
				t.Errorf("%s: expiry not found", project)
			}
			got = expiry
			return err
		})
		return got
	}
	want := (*adminsettings.Settings)(nil).Effective("", nil).Expiry
	want.SessionLeaseSeconds, want.HeartbeatSeconds, want.HandoverLeaseSeconds = 100, 20, 40
	want.StallInactiveSeconds, want.LeadAbsentSeconds = 70, 50
	if got := read(settingsProject); got != want {
		t.Errorf("project expiry = %+v, want %+v", got, want)
	}
	// A project the file does not name, created after the value was loaded.
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": "example-later"}, contract.CodeOK, true)
	later := want
	later.SessionLeaseSeconds, later.StallInactiveSeconds, later.LeadAbsentSeconds = 200, 3600, 600
	if got := read("example-later"); got != later {
		t.Errorf("later project expiry = %+v, want %+v", got, later)
	}
	// Joining a program applies its floors at the next threshold lookup, with
	// no restart. Only that lookup reads programs: the timer read that message
	// work makes stays unfloored, and works whatever the program records hold.
	invoke(t, store, "program.configure", service.configureProgram, map[string]any{"schema_version": 1, "program": "estate",
		"projects": []string{settingsProject}, "directives": []string{"Example directive."}}, contract.CodeOK, true)
	floored := func(project string) (got core.Expiry, err error) {
		t.Helper()
		if viewErr := store.View(func(tx *storage.Tx) error {
			got, err = service.FlooredExpiry(tx, project)
			return nil
		}); viewErr != nil {
			t.Fatal(viewErr)
		}
		return got, err
	}
	if got := read(settingsProject); got != want {
		t.Errorf("the timer read took a program floor: %+v, want %+v", got, want)
	}
	raised := want
	raised.LeadAbsentSeconds, raised.CommitmentUnresponsiveWindows = 900, 6
	if got, err := floored(settingsProject); err != nil || got != raised {
		t.Errorf("floored expiry = %+v, %v; want %+v", got, err, raised)
	}
	if got, err := floored("example-later"); err != nil || got != later {
		t.Errorf("a project outside the program took its floors: %+v, %v", got, err)
	}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		return service.owned.In(tx).Put("programs", []any{"unreadable"}, []byte(`{"projects":"not a list"}`))
	}); err != nil {
		t.Fatal(err)
	}
	if got := read(settingsProject); got != want {
		t.Errorf("the timer read depends on the program records: %+v", got)
	}
	if _, err := floored(settingsProject); err == nil {
		t.Error("the threshold read did not read the program records")
	}
}

// Risk: one reader keeps a built-in for a timer the others take from the file
// (FR-009). Every one of the 14 timers gets its own non-default value here, so
// a read that returns a built-in or a neighbour's value fails.
func TestEveryTimerIsServedFromTheFile(t *testing.T) {
	want := core.Expiry{SessionLeaseSeconds: 101, HeartbeatSeconds: 102, ObservationIntervalSeconds: 103, HandoverLeaseSeconds: 104,
		JoinIntentSeconds: 105, LaunchJoinSeconds: 106, RetirementSeconds: 107, StallNotBegunSeconds: 108, StallInactiveSeconds: 109,
		CommitmentWindowSeconds: 110, CommitmentUnresponsiveWindows: 11, CommitmentAbandonedSeconds: 112,
		CommitmentAwayLimitSeconds: 113, LeadAbsentSeconds: 114}
	values := adminsettings.Values{}
	for _, value := range (*adminsettings.Settings)(nil).Effective("", nil).Values {
		values[value.Name] = 0
	}
	if err := json.Unmarshal(marshal(t, want), &values); err != nil || len(values) != 14 {
		t.Fatalf("fixture names %d timers, %v", len(values), err)
	}
	for name, value := range values {
		if value == 0 {
			t.Fatalf("the fixture leaves %s unset", name)
		}
	}
	// Half through the project entry and half through the defaults.
	defaults, entry := adminsettings.Values{}, adminsettings.Values{}
	for i, value := range (*adminsettings.Settings)(nil).Effective("", nil).Values {
		if value.Value == values[value.Name] {
			t.Fatalf("%s keeps its built-in value", value.Name)
		}
		if i%2 == 0 {
			defaults[value.Name] = values[value.Name]
		} else {
			entry[value.Name] = values[value.Name]
		}
	}
	store := storagetest.TempStore(t, Families(), nil)
	service, _ := publishedWith(t, store, settingstest.Of(t, adminsettings.File{Defaults: defaults,
		Projects: map[string]adminsettings.Project{settingsProject: {Timers: entry}}}))
	view(t, store, func(tx *storage.Tx) error {
		if got, found, err := service.Expiry(tx, settingsProject); err != nil || !found || got != want {
			t.Errorf("Expiry = %+v, %v, %v; want %+v", got, found, err, want)
		}
		if got, err := service.FlooredExpiry(tx, settingsProject); err != nil || got != want {
			t.Errorf("FlooredExpiry = %+v, %v; want %+v", got, err, want)
		}
		current, _, err := service.Current(tx, settingsProject)
		if err != nil || current.Expiry != want {
			t.Errorf("Current presents %+v, %v; want %+v", current.Expiry, err, want)
		}
		effective, _, err := service.EffectivePolicy(tx, settingsProject, "worker", "example-base", sampleTime)
		if err != nil || effective.Expiry != want {
			t.Errorf("EffectivePolicy presents %+v, %v; want %+v", effective.Expiry, err, want)
		}
		return nil
	})
}

// Risk: presented timers change shape and break client caches (FR-010), or
// keep the export's values (FR-009). The eight required members are always
// presented; an optional one only when the file sets it; a floor never.
func TestPresentedTimersKeepTheirShape(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings *adminsettings.Settings
		want     map[string]int
	}{
		{"no settings value presents the built-ins", nil, map[string]int{"session_lease_seconds": 90, "heartbeat_seconds": 30,
			"observation_interval_seconds": 30, "handover_lease_seconds": 300, "join_intent_seconds": 1800, "launch_join_seconds": 120,
			"retirement_seconds": 604800, "stall_not_begun_seconds": 900}},
		{"the file's values, and the optional members it sets", settingstest.Of(t, changedSettings()), map[string]int{"session_lease_seconds": 100,
			"heartbeat_seconds": 20, "observation_interval_seconds": 30, "handover_lease_seconds": 40, "join_intent_seconds": 1800,
			"launch_join_seconds": 120, "retirement_seconds": 604800, "stall_not_begun_seconds": 900,
			"stall_inactive_seconds": 70, "lead_absent_seconds": 50}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := storagetest.TempStore(t, Families(), nil)
			service, _ := publishedWith(t, store, tc.settings)
			invoke(t, store, "program.configure", service.configureProgram, map[string]any{"schema_version": 1, "program": "estate",
				"projects": []string{settingsProject}, "directives": []string{"Example directive."}}, contract.CodeOK, true)
			view(t, store, func(tx *storage.Tx) error {
				current, found, err := service.Current(tx, settingsProject)
				if err != nil || !found {
					t.Fatalf("current: %v, %v", found, err)
				}
				effective, found, err := service.EffectivePolicy(tx, settingsProject, "worker", "example-base", sampleTime)
				if err != nil || !found {
					t.Fatalf("effective: %v, %v", found, err)
				}
				for name, expiry := range map[string]core.Expiry{"Current": current.Expiry, "EffectivePolicy": effective.Expiry} {
					if got := timers(t, expiry); !reflect.DeepEqual(got, tc.want) {
						t.Errorf("%s presents %v, want %v", name, got, tc.want)
					}
				}
				return nil
			})
		})
	}
}

// Risk: a restart applies nothing, applies it to a running controller, or
// stales acknowledgements (FR-011, C-003). A restart is a new service on the
// same store with the newly loaded value; the value a service holds never
// changes, whatever happens to the file content it was built from.
func TestRestartAppliesNewSettingsAndKeepsDigests(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	file := changedSettings()
	before, compiled := publishedWith(t, store, settingstest.Of(t, file))
	file.Projects[settingsProject].RoleLimits["worker"] = 9
	file.Projects[settingsProject].Timers["session_lease_seconds"] = 300
	file.Defaults["heartbeat_seconds"] = 25
	after := &Service{owned: before.owned, deps: Deps{Source: SpecKittyExport{}, Settings: settingstest.Of(t, file)}}
	view(t, store, func(tx *storage.Tx) error {
		for _, tc := range []struct {
			service                 *Service
			limit, lease, heartbeat int
		}{{before, 7, 100, 20}, {after, 9, 300, 25}} {
			policy, _, err := tc.service.EffectivePolicy(tx, settingsProject, "worker", "example-base", sampleTime)
			if err != nil {
				return err
			}
			if policy.Role.Limit != tc.limit || policy.Expiry.SessionLeaseSeconds != tc.lease || policy.Expiry.HeartbeatSeconds != tc.heartbeat {
				t.Errorf("limit %d lease %d heartbeat %d, want %d %d %d", policy.Role.Limit, policy.Expiry.SessionLeaseSeconds,
					policy.Expiry.HeartbeatSeconds, tc.limit, tc.lease, tc.heartbeat)
			}
			current, _, err := tc.service.Current(tx, settingsProject)
			if err != nil {
				return err
			}
			if policy.Digest != compiled.RoleDigests[2].Digest || current.Digest != compiled.ProjectDigest {
				t.Errorf("digests moved with the settings: role %s project %s", policy.Digest, current.Digest)
			}
		}
		return nil
	})
}

// Risk: manager cannot learn the admin's delivery policy without importing
// the settings package, or it gets a policy for a type nobody turned on, a
// lead step beside a policy that has none, or a default that differs from the
// settings package's.
func TestSignalPolicyServesTheAdminsChoice(t *testing.T) {
	policy := func(file adminsettings.File, level string) (core.SignalPolicy, bool) {
		return (&Service{deps: Deps{Settings: settingstest.Of(t, file)}}).SignalPolicy("power", level)
	}
	on := func(levels map[string]adminsettings.SignalLevel) adminsettings.File {
		return adminsettings.File{SignalDelivery: map[string]map[string]adminsettings.SignalLevel{"power": levels}}
	}
	for _, tc := range []struct {
		name   string
		file   adminsettings.File
		level  string
		want   core.SignalPolicy
		wantOn bool
	}{
		{"off", adminsettings.File{}, "urgent", core.SignalPolicy{}, false},
		{"default notice", on(nil), "notice", core.SignalPolicy{Deliver: core.DeliverLeads}, true},
		{"default urgent", on(nil), "urgent", core.SignalPolicy{Deliver: adminsettings.DefaultUrgentDeliver, LeadStepSeconds: adminsettings.DefaultUrgentLeadStepSeconds}, true},
		{"everyone at once", on(map[string]adminsettings.SignalLevel{"urgent": {Deliver: core.DeliverAll}}), "urgent", core.SignalPolicy{Deliver: core.DeliverAll}, true},
		{"a set lead step", on(map[string]adminsettings.SignalLevel{"urgent": {Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 45}}), "urgent",
			core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 45}, true},
		{"clear has no policy", on(nil), "clear", core.SignalPolicy{}, true},
	} {
		if got, isOn := policy(tc.file, tc.level); got != tc.want || isOn != tc.wantOn {
			t.Errorf("%s: %+v, on %t", tc.name, got, isOn)
		}
	}
	if got, isOn := (&Service{}).SignalPolicy("power", "urgent"); isOn || got != (core.SignalPolicy{}) {
		t.Errorf("no settings: %+v, on %t", got, isOn)
	}
}

// Risk: membership counts a project's seats against the wrong maximum, or
// treats a project with no setting as full at zero (FR-005).
func TestSeatMaximumComesFromTheSettings(t *testing.T) {
	limit := 3
	service := New(storagetest.TempStore(t, Families(), nil).Owner("governance"), nil, Deps{Settings: settingstest.Of(t,
		adminsettings.File{Projects: map[string]adminsettings.Project{settingsProject: {SeatMaximum: &limit}}})})
	if got, set, err := service.SeatMaximum(nil, settingsProject); got != 3 || !set || err != nil {
		t.Errorf("set = %d, %t, %v", got, set, err)
	}
	if got, set, err := service.SeatMaximum(nil, "example-open"); got != 0 || set || err != nil {
		t.Errorf("unset = %d, %t, %v", got, set, err)
	}
}
