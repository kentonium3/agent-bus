package membership

import (
	"errors"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestLeadStanding(t *testing.T) {
	s, store := sessionStore(t)
	deadline := exampleTime.Add(time.Minute)
	live := seedSession(t, s, store, 1, "working", "lead", deadline)
	gone := seedSession(t, s, store, 2, "gone", "lead", deadline)
	worker := seedSession(t, s, store, 3, "idle", "worker", deadline)
	lookupErr := errors.New("example policy lookup failure")
	for _, tc := range []struct {
		name, id, project string
		at                time.Time
		published         bool
		policyErr         error
		want              LeadStatus
		wantLookups       int
	}{
		{"missing", exampleID('s', 4), exampleProject, exampleTime, true, nil, notLead, 0},
		{"gone", gone, exampleProject, exampleTime, true, nil, notLead, 0},
		{"worker", worker, exampleProject, exampleTime, true, nil, notLead, 0},
		{"other project", live, "other-project", exampleTime, true, nil, notLead, 0},
		{"lease boundary", live, exampleProject, deadline, true, nil, notLead, 0},
		{"unpublished", live, exampleProject, exampleTime, false, nil, leadUnpublished, 1},
		{"current", live, exampleProject, exampleTime, true, nil, currentLead, 1},
		{"lookup failure", live, exampleProject, exampleTime, false, lookupErr, notLead, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lookups := 0
			s.deps.Policies.(*fakePolicies).RoleFunc = func(_ *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
				if project != tc.project || role != "lead" {
					t.Fatalf("policy lookup = %q/%q", project, role)
				}
				lookups++
				return core.RoleEntry{}, tc.published, tc.policyErr
			}
			mustView(t, store, func(tx *storage.Tx) error {
				got, err := s.LeadStanding(tx, tc.id, tc.project, tc.at)
				if got != tc.want || !errors.Is(err, tc.policyErr) || lookups != tc.wantLookups {
					t.Fatalf("LeadStanding = %v, %v (%d lookups), want %v, %v (%d lookups)", got, err, lookups, tc.want, tc.policyErr, tc.wantLookups)
				}
				lookups = 0
				current, err := s.CurrentLead(tx, tc.id, tc.project, tc.at)
				if current != (tc.want == currentLead) || !errors.Is(err, tc.policyErr) || lookups != tc.wantLookups {
					t.Fatalf("CurrentLead = %t, %v (%d lookups)", current, err, lookups)
				}
				return nil
			})
		})
	}
}
