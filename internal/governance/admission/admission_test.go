package admission

import "testing"

func TestAdmissionDriftBetweenComponents(t *testing.T) {
	const project, other, role = "example", "other", "worker"
	listed := Entry{Project: project, Roles: []string{role}}
	unlisted := Entry{Project: project, Roles: []string{"reviewer"}}
	for _, test := range []struct {
		name    string
		project string
		filter  []Entry
		want    bool
	}{
		{"project outside program", other, []Entry{{Project: other, Roles: []string{role}}}, false},
		{"no filter", project, nil, true},
		{"filter for another project", project, []Entry{{Project: other, Roles: unlisted.Roles}}, true},
		{"role listed", project, []Entry{listed}, true},
		{"role unlisted", project, []Entry{unlisted}, false},
		{"empty roles", project, []Entry{{Project: project, Roles: []string{}}}, false},
		{"first entry decides", project, []Entry{unlisted, listed}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := Admits([]string{project}, test.filter, test.project, role)
			if got != test.want {
				t.Errorf("Admits() = %t, want %t", got, test.want)
			}
		})
	}
}
