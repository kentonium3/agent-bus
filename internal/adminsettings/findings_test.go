package adminsettings

import (
	"reflect"
	"testing"
)

// Risk: an entry that names nothing is applied silently, a raised limit is
// shown as in force while commitments hold the role at one, or a role on the
// built-in limit looks configured (FR-008). Each is listed, from the facts
// the caller read; a known project with no entry in the file is still covered.
func TestFindingsCompareTheFileWithTheStore(t *testing.T) {
	settings, failures := Parse(Encode(File{Hat: "example", Projects: map[string]Project{
		"alpha": {RoleLimits: map[string]int{"worker": 4, "lead": 1, "ghost": 2}, RoleCapacity: map[string]int{"phantom": 1}},
		"gone":  {RoleLimits: map[string]int{"worker": 2}},
	}, ProgramFloors: map[string]Values{"p-live": {"lead_absent_seconds": 900}, "p-gone": {"lead_absent_seconds": 900}}}), "example")
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	got := settings.Findings(Facts{
		Roles:    map[string][]string{"alpha": {"worker", "lead", "reviewer"}, "beta": {"worker"}, "empty": nil},
		Programs: map[string][]string{"p-live": {"alpha"}},
		Owned:    map[string]map[string][]string{"alpha": {"worker": {"cm-1", "cm-2"}, "lead": {"cm-3"}}, "beta": {"worker": {"cm-4"}}},
	})
	want := Findings{
		Unmatched: []Unmatched{
			{"/projects/alpha/role_limits/ghost", "role"}, {"/projects/alpha/role_capacity/phantom", "role"},
			{"/projects/gone", "project"}, {"/program_floors/p-gone", "program"},
		},
		Constrained:  []Constrained{{"alpha", "worker", []string{"cm-1", "cm-2"}}},
		DefaultLimit: []ProjectRole{{"alpha", "reviewer"}, {"beta", "worker"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("findings = %+v\nwant       %+v", got, want)
	}
	if got := (*Settings)(nil).Findings(Facts{}); len(got.Unmatched)+len(got.Constrained)+len(got.DefaultLimit) != 0 {
		t.Errorf("no file and no store: %+v", got)
	}
}

// Risk: a check run while the controller holds the store reports a store
// finding as passed, or shows a floor it could not have read (FR-004). Without
// facts only the file speaks; with them every known project is listed, also
// one the file does not name, and a role value carries its role.
func TestCheckReportsValuesSourcesAndWarnings(t *testing.T) {
	settings, failures := Parse(Encode(File{Hat: "example", Defaults: Values{"session_lease_seconds": 60},
		Projects:      map[string]Project{"alpha": {Timers: Values{"heartbeat_seconds": 30}, RoleLimits: map[string]int{"worker": 3}}, "gone": {}},
		ProgramFloors: map[string]Values{"p-live": {"lead_absent_seconds": 9000}}}), "example")
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	find := func(check Check, project, name, role string) CheckValue {
		t.Helper()
		for _, p := range check.Projects {
			for _, v := range p.Values {
				if p.Project == project && v.Name == name && v.Role == role {
					return v
				}
			}
		}
		t.Fatalf("no value %s %s %q in %+v", project, name, role, check.Projects)
		return CheckValue{}
	}
	kinds := func(check Check) (out []string) {
		for _, w := range check.Warnings {
			out = append(out, w.Kind+":"+w.Project)
		}
		return out
	}

	offline := settings.Check(nil)
	if offline.StoreChecks != "unchecked" || !offline.Valid || len(offline.Failures) != 0 || len(offline.Projects) != 2 {
		t.Fatalf("unchecked = %+v", offline)
	}
	if v := find(offline, "alpha", "lead_absent_seconds", ""); v.Source != SourceBuiltIn {
		t.Errorf("unchecked floor = %+v", v)
	}
	if got, want := kinds(offline), []string{"short_lease:", "short_lease:alpha", "short_lease:gone"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unchecked warnings = %v, want %v", got, want)
	}

	checked := settings.Check(&Facts{
		Roles:    map[string][]string{"alpha": {"worker", "lead"}, "beta": {"worker"}},
		Programs: map[string][]string{"p-live": {"alpha"}},
		Owned:    map[string]map[string][]string{"alpha": {"worker": {"cm-1"}}},
	})
	if checked.StoreChecks != "checked" || len(checked.Projects) != 3 || len(checked.Projects[1].Values) != 16 {
		t.Fatalf("checked = %+v", checked)
	}
	for _, tc := range []struct {
		project, name, role string
		want                CheckValue
	}{
		{"alpha", "lead_absent_seconds", "", CheckValue{"lead_absent_seconds", "", 9000, SourceProgramFloors, "/program_floors/p-live/lead_absent_seconds"}},
		{"alpha", "heartbeat_seconds", "", CheckValue{"heartbeat_seconds", "", 30, SourceProjects, "/projects/alpha/heartbeat_seconds"}},
		{"beta", "session_lease_seconds", "", CheckValue{"session_lease_seconds", "", 60, SourceDefaults, "/defaults/session_lease_seconds"}},
		{"alpha", "role_limits", "worker", CheckValue{"role_limits", "worker", 3, SourceProjects, "/projects/alpha/role_limits/worker"}},
		{"alpha", "role_capacity", "lead", CheckValue{"role_capacity", "lead", 0, SourceBuiltIn, ""}},
	} {
		if got := find(checked, tc.project, tc.name, tc.role); got != tc.want {
			t.Errorf("%s %s %q = %+v, want %+v", tc.project, tc.name, tc.role, got, tc.want)
		}
	}
	want := []string{"short_lease:", "short_lease:alpha", "short_lease:beta", "short_lease:gone", "admin_settings_unmatched:", "admin_settings_constrained:alpha"}
	if got := kinds(checked); !reflect.DeepEqual(got, want) {
		t.Errorf("checked warnings = %v, want %v", got, want)
	}
}

// Risk: the check hides a project's seat maximum, shows a number for a
// project that has no limit, or warns about a maximum below the seats in use,
// which is allowed (FR-005).
func TestCheckReportsTheSeatMaximum(t *testing.T) {
	limit := 2
	file := File{Hat: "example", Projects: map[string]Project{"example-capped": {SeatMaximum: &limit}, "example-open": {}}}
	facts := &Facts{Roles: map[string][]string{"example-capped": {"worker"}, "example-open": {"worker"}}}
	rows := func(file File) (out map[string][]CheckValue, warnings []CheckWarning) {
		settings, failures := Parse(Encode(file), "example")
		if len(failures) != 0 {
			t.Fatal(failures)
		}
		check := settings.Check(facts)
		out = map[string][]CheckValue{}
		for _, p := range check.Projects {
			for _, v := range p.Values {
				if v.Name == "seat_maximum" {
					out[p.Project] = append(out[p.Project], v)
				}
			}
		}
		return out, check.Warnings
	}
	got, warnings := rows(file)
	want := map[string][]CheckValue{"example-capped": {{"seat_maximum", "", 2, SourceProjects, "/projects/example-capped/seat_maximum"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %+v, want %+v", got, want)
	}
	file.Projects["example-capped"] = Project{}
	if _, plain := rows(file); !reflect.DeepEqual(warnings, plain) {
		t.Errorf("the seat maximum added a warning: %+v, without it %+v", warnings, plain)
	}
}
