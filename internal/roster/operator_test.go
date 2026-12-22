package roster

import (
	"errors"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestOperatorRoster(t *testing.T) {
	store := storagetest.TempStore(t, nil, nil)
	schema := compileRosterResponse(t)
	entry := WaitingSelection{
		Agent: exampleAgent(exampleSession(1, "idle").Agent), WaitingSince: contract.FormatTime(rosterTime), Handle: "selection-A_",
	}
	for _, tc := range []struct {
		name    string
		waiting []WaitingSelection
		want    []waitingEntry
	}{
		{"waiting", []WaitingSelection{entry}, []waitingEntry{{Agent: entry.Agent, WaitingSince: entry.WaitingSince, Selection: entry.Handle}}},
		{"empty", nil, []waitingEntry{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := New(nil, nil, Deps{
				Roles: &fakeRoles{RoleFunc: func(_ *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
					return core.RoleEntry{}, project == "target" && role == "worker", nil
				}},
				Sessions: &fakeSessions{CandidatesFunc: func(*storage.Tx, string, string) ([]core.SessionView, error) { return nil, nil }},
				Selections: fakeSelections(func(_ *storage.Tx, project string) ([]WaitingSelection, error) {
					if project != "target" {
						t.Fatalf("waiting project = %q", project)
					}
					return tc.waiting, nil
				}),
			})
			descriptor := service.Ops()[0]
			if descriptor.Bearers != op.Session|op.Operator || descriptor.Grant != "roster" {
				t.Errorf("roster bearers = %v, grant = %q", descriptor.Bearers, descriptor.Grant)
			}
			if err := store.View(func(tx *storage.Tx) error {
				result, err := descriptor.Handle(&op.Call{
					Tx: tx, Now: rosterTime, Principal: op.Principal{Kind: op.Operator},
					Query: map[string]string{"project": "target", "role": "worker"},
				})
				if err != nil {
					return err
				}
				want := map[string]any{
					"observed_at": contract.FormatTime(rosterTime), "revision": tx.Generation(), "role": "worker", "available": tc.want,
				}
				if result.Code != contract.CodeOK || result.Scope == nil || result.Scope.Project != "target" ||
					len(result.Warnings) != 0 || !reflect.DeepEqual(result.Data, want) {
					t.Fatalf("operator roster = %+v, want data %+v in target scope with empty warnings and exclusions", result, want)
				}
				assertRosterResponse(t, schema, result)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRosterProjectRefusals(t *testing.T) {
	service := New(nil, nil, Deps{
		Roles: &fakeRoles{RoleFunc: func(*storage.Tx, string, string) (core.RoleEntry, bool, error) {
			return core.RoleEntry{}, false, nil
		}},
	})
	caller := exampleSession(1, "idle")
	for _, tc := range []struct {
		name string
		call op.Call
		want string
	}{
		{"operator without project", op.Call{
			Principal: op.Principal{Kind: op.Operator}, Query: map[string]string{"role": "worker"},
		}, "missing"},
		{"session with its own project", op.Call{
			Principal: op.Principal{Kind: op.Session, SessionID: caller.ID, Grants: []string{"roster"}},
			Renewed:   &caller, Query: map[string]string{"role": "worker", "project": caller.Project},
		}, "not_allowed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.roster(&tc.call)
			var refusal *contract.Refusal
			want := map[string]any{"pointer": "/project", "reason": tc.want}
			if !errors.As(err, &refusal) || refusal.Code != contract.CodeRequestInvalid || !reflect.DeepEqual(refusal.Data, want) {
				t.Fatalf("roster error = %#v, want request_invalid with %v", err, want)
			}
		})
	}
}
