// Package admission decides program role admission for every server component.
package admission

import "slices"

// Entry limits the roles admitted from one project of a program.
type Entry struct {
	Project string   `json:"project"`
	Roles   []string `json:"roles"`
}

// Admits reports whether the program includes the project and its first
// matching filter entry, if any, includes the role.
func Admits(projects []string, filter []Entry, project, role string) bool {
	if !slices.Contains(projects, project) {
		return false
	}
	for _, entry := range filter {
		if entry.Project == project {
			return slices.Contains(entry.Roles, role)
		}
	}
	return true
}
