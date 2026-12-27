package adminsettings

import (
	"maps"
	"slices"
)

// Facts is what a store knows about the names a settings file uses. The
// caller reads it; this package reads no store.
type Facts struct {
	Roles    map[string][]string            // every known project, with the roles of its policy
	Programs map[string][]string            // every program, with its projects
	Owned    map[string]map[string][]string // active commitments by project and owning role
}

// Unmatched is an entry that names a project, program or role the store does
// not have. The controller ignores it.
type Unmatched struct {
	Pointer string `json:"pointer"`
	Kind    string `json:"kind"`
}

// Constrained is a role whose limit is above one while it owns active
// commitments, which hold new admissions to it at one.
type Constrained struct {
	Project     string   `json:"project"`
	Role        string   `json:"role"`
	Commitments []string `json:"commitments"`
}

// ProjectRole names a role of a project.
type ProjectRole struct {
	Project string `json:"project"`
	Role    string `json:"role"`
}

// Findings is what comparing the file with the store shows. None refuses a start.
type Findings struct {
	Unmatched    []Unmatched
	Constrained  []Constrained
	DefaultLimit []ProjectRole // roles of a policy that run on the built-in limit
}

// Findings compares the file with facts, in project, then role order.
func (s *Settings) Findings(facts Facts) Findings {
	var out Findings
	file := s.data()
	for _, project := range slices.Sorted(maps.Keys(file.Projects)) {
		roles, known := facts.Roles[project]
		if !known {
			out.Unmatched = append(out.Unmatched, Unmatched{pointer(SourceProjects, project), "project"})
			continue
		}
		for _, group := range []struct {
			name string
			set  map[string]int
		}{{roleLimits, file.Projects[project].RoleLimits}, {roleCapacity, file.Projects[project].RoleCapacity}} {
			for _, role := range slices.Sorted(maps.Keys(group.set)) {
				if !slices.Contains(roles, role) {
					out.Unmatched = append(out.Unmatched, Unmatched{pointer(SourceProjects, project, group.name, role), "role"})
				}
			}
		}
	}
	for _, program := range slices.Sorted(maps.Keys(file.ProgramFloors)) {
		if _, known := facts.Programs[program]; !known {
			out.Unmatched = append(out.Unmatched, Unmatched{pointer(programFloors, program), "program"})
		}
	}
	for _, project := range slices.Sorted(maps.Keys(facts.Roles)) {
		for _, role := range slices.Sorted(slices.Values(facts.Roles[project])) {
			limit := s.RoleLimit(project, role)
			if owned := facts.Owned[project][role]; limit.Value > 1 && len(owned) != 0 {
				out.Constrained = append(out.Constrained, Constrained{project, role, owned})
			}
			if limit.Source == SourceBuiltIn {
				out.DefaultLimit = append(out.DefaultLimit, ProjectRole{project, role})
			}
		}
	}
	return out
}

// ProgramsOf lists the programs that contain project, in name order.
func (f Facts) ProgramsOf(project string) []string {
	var out []string
	for _, program := range slices.Sorted(maps.Keys(f.Programs)) {
		if slices.Contains(f.Programs[program], project) {
			out = append(out, program)
		}
	}
	return out
}

// CheckValue is one effective value of a project in a check. Role is set for
// a role limit or capacity.
type CheckValue struct {
	Name    string `json:"name"`
	Role    string `json:"role,omitempty"`
	Value   int    `json:"value"`
	Source  string `json:"source"`
	Pointer string `json:"pointer,omitempty"`
}

// CheckProject is the effective values of one project.
type CheckProject struct {
	Project string       `json:"project"`
	Values  []CheckValue `json:"values"`
}

// CheckWarning is one warning of a check, of any kind.
type CheckWarning struct {
	Kind        string   `json:"kind"`
	Project     string   `json:"project,omitempty"`
	Role        string   `json:"role,omitempty"`
	Reason      string   `json:"reason,omitempty"`
	Seconds     int      `json:"seconds,omitempty"`
	Pointers    []string `json:"pointers,omitempty"`
	Commitments []string `json:"commitments,omitempty"`
}

// Check is the answer of a check on a valid file. SignalDelivery is absent
// when no signal type is on.
type Check struct {
	Valid          bool           `json:"valid"`
	Failures       []Failure      `json:"failures"`
	Projects       []CheckProject `json:"projects"`
	Warnings       []CheckWarning `json:"warnings"`
	StoreChecks    string         `json:"store_checks"`
	SignalDelivery []SignalPolicy `json:"signal_delivery,omitempty"`
}

// Check reports every project's effective values with their sources, and the
// warnings. With nil facts the store was not read: only the file's own
// projects and roles are listed, no floor is applied and no finding that
// needs the store is reported, as passed or as failed.
func (s *Settings) Check(facts *Facts) Check {
	out := Check{Valid: true, Failures: []Failure{}, Projects: []CheckProject{}, Warnings: []CheckWarning{}, StoreChecks: "unchecked", SignalDelivery: s.SignalPolicies()}
	file, known := s.data(), Facts{}
	if facts != nil {
		out.StoreChecks, known = "checked", *facts
	}
	projects := append(slices.Collect(maps.Keys(file.Projects)), slices.Collect(maps.Keys(known.Roles))...)
	projects = slices.Compact(slices.Sorted(slices.Values(projects)))
	for _, project := range projects {
		entry := CheckProject{Project: project}
		for _, v := range s.Effective(project, known.ProgramsOf(project)).Values {
			entry.Values = append(entry.Values, CheckValue{v.Name, "", v.Value, v.Source, v.Pointer})
		}
		roles := append(slices.Collect(maps.Keys(file.Projects[project].RoleLimits)), slices.Collect(maps.Keys(file.Projects[project].RoleCapacity))...)
		for _, role := range slices.Compact(slices.Sorted(slices.Values(append(roles, known.Roles[project]...)))) {
			for _, v := range []Value{s.RoleLimit(project, role), s.RoleCapacity(project, role)} {
				entry.Values = append(entry.Values, CheckValue{v.Name, role, v.Value, v.Source, v.Pointer})
			}
		}
		if v, set := s.SeatMaximum(project); set { // unset is no limit, which has no number
			entry.Values = append(entry.Values, CheckValue{v.Name, "", v.Value, v.Source, v.Pointer})
		}
		out.Projects = append(out.Projects, entry)
	}
	for _, w := range s.Warnings(projects) {
		out.Warnings = append(out.Warnings, CheckWarning{Kind: w.Kind, Project: w.Project, Reason: w.Reason, Seconds: w.Seconds, Pointers: w.Pointers})
	}
	if facts != nil {
		findings := s.Findings(known)
		for _, u := range findings.Unmatched {
			out.Warnings = append(out.Warnings, CheckWarning{Kind: "admin_settings_unmatched", Pointers: []string{u.Pointer}})
		}
		for _, c := range findings.Constrained {
			out.Warnings = append(out.Warnings, CheckWarning{Kind: "admin_settings_constrained", Project: c.Project, Role: c.Role, Commitments: c.Commitments})
		}
	}
	return out
}
