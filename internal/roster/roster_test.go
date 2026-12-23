package roster

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const rosterSchemaBase = "urn:agent-bus:contract:"

var rosterTime = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func exampleSession(number int, state string) core.SessionView {
	return core.SessionView{
		ID: fmt.Sprintf("s-%026d", number), Agent: fmt.Sprintf("a-%026d", number),
		Project: "example", Role: "worker", State: state, LeaseDeadline: contract.FormatTime(rosterTime.Add(time.Minute)),
	}
}

func exampleAgent(id string) core.AgentView {
	return core.AgentView{
		ID: id, Machine: "example", Provider: "codex", Model: "example",
		CapabilitiesDeclared: []string{"example"}, RegisteredAt: contract.FormatTime(rosterTime),
	}
}

func TestRosterRequestShape(t *testing.T) {
	shapetest.AssertMatches(t, rosterShape, rosterSchemaBase+"op.project.roster.request:1")
}

func TestRosterSnapshot(t *testing.T) {
	store := storagetest.TempStore(t, nil, nil)
	caller := exampleSession(9, "idle")
	caller.Role = "lead"
	oldIdle, newIdle := exampleSession(2, "idle"), exampleSession(1, "idle")
	working, loaded := exampleSession(3, "working"), exampleSession(4, "idle")
	gone, unknown := exampleSession(6, "gone"), exampleSession(5, "idle")
	stale := exampleSession(7, "idle")
	waiting := []WaitingSelection{
		{Agent: exampleAgent(gone.Agent), WaitingSince: contract.FormatTime(rosterTime.Add(-time.Hour)), Handle: "_selection-Z"},
		{Agent: exampleAgent(unknown.Agent), WaitingSince: contract.FormatTime(rosterTime), Handle: "selection-A_"},
	}
	service := New(nil, nil, Deps{
		Roles: &fakeRoles{RoleFunc: func(_ *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
			if project != caller.Project {
				t.Fatalf("role project = %q", project)
			}
			return core.RoleEntry{Capacity: 2, Grants: []string{"work"}}, role == "worker", nil
		}},
		Sessions: &fakeSessions{
			CandidatesFunc: func(_ *storage.Tx, project, role string) ([]core.SessionView, error) {
				if project != caller.Project || role != "worker" {
					t.Fatalf("candidate scope = %q, %q", project, role)
				}
				return []core.SessionView{stale, gone, loaded, working, unknown, newIdle, oldIdle}, nil
			},
			AgentFunc: func(_ *storage.Tx, id string) (core.AgentView, error) { return exampleAgent(id), nil },
			IdleSinceFunc: func(_ *storage.Tx, id string) (*time.Time, error) {
				idle := rosterTime
				switch id {
				case oldIdle.ID, loaded.ID:
					idle = idle.Add(-time.Minute)
				case newIdle.ID, stale.ID:
				default:
					t.Fatal("idle lookup for non-eligible or working session")
				}
				return &idle, nil
			},
		},
		Standing: fakeStanding(func(_ *storage.Tx, id string) (bool, error) {
			return id != stale.ID, nil
		}),
		Selections: fakeSelections(func(_ *storage.Tx, project string) ([]WaitingSelection, error) {
			if project != caller.Project {
				t.Fatalf("available project = %q", project)
			}
			return waiting, nil
		}),
		Load: &fakeLoad{OpenObligationsFunc: func(_ *storage.Tx, id string) (int, error) {
			if id == loaded.ID {
				return 1, nil
			}
			return 0, nil
		}},
		Readiness: &fakeReadiness{ReadinessFunc: func(_ *storage.Tx, id string, _ time.Time) (core.ReadinessView, error) {
			if id == unknown.ID {
				return core.ReadinessView{}, nil
			}
			ready, stamp := "ready", contract.FormatTime(rosterTime)
			return core.ReadinessView{Value: &ready, ObservedAt: &stamp, ReceivedAt: &stamp, Fresh: true}, nil
		}},
	})
	schema := compileRosterResponse(t)
	descriptor := service.Ops()[0]
	for _, tt := range []struct {
		name  string
		query map[string]string
		test  func(contract.Result, error)
	}{
		{
			name: "eligible and ordered with available agents", query: map[string]string{"role": "worker"},
			test: func(result contract.Result, err error) {
				if err != nil {
					t.Fatal(err)
				}
				payload := result.Data.(map[string]any)
				eligible := payload["eligible"].([]candidate)
				var ids []string
				for _, entry := range eligible {
					ids = append(ids, entry.Session)
				}
				if want := []string{oldIdle.ID, newIdle.ID, stale.ID, working.ID, loaded.ID}; !slices.Equal(ids, want) {
					t.Fatalf("eligible order = %v, want %v", ids, want)
				}
				if eligible[3].IdleSince != nil || eligible[4].CapacityAvailable != 1 || eligible[0].Readiness == nil {
					t.Fatalf("wrong candidate facts: %+v", eligible)
				}
				// Risk: a stale project acknowledgement hides an assignable worker from the lead (AD-4, K-4).
				for _, entry := range eligible {
					if want := entry.Session == stale.ID; want != slices.Equal(entry.Notes, []string{"acknowledgement_not_current"}) || !want && entry.Notes != nil {
						t.Fatalf("wrong notes on %s: %v", entry.Session, entry.Notes)
					}
				}
				excluded := payload["excluded"].([]exclusion)
				if len(excluded) != 2 || excluded[0].Session != unknown.ID || excluded[1].Session != gone.ID ||
					!slices.Equal(excluded[0].Reasons, []string{"wake_unknown"}) ||
					!slices.Equal(excluded[1].Reasons, []string{"lease_expired"}) {
					t.Fatalf("wrong exclusions: %+v", excluded)
				}
				available := payload["available"].([]waitingEntry)
				if len(available) != 2 || available[0].Agent.ID != waiting[0].Agent.ID || available[1].WaitingSince != waiting[1].WaitingSince {
					t.Fatalf("wrong available waiting order: %+v", available)
				}
				if len(result.Warnings) != 0 || result.Scope.Project != caller.Project {
					t.Fatalf("wrong warnings or scope: %+v", result)
				}
				assertRosterResponse(t, schema, result)
				assertSelectionOnlyInAvailable(t, result)
			},
		},
		{
			name: "requirement", query: map[string]string{"role": "worker", "machine": "other"},
			test: func(result contract.Result, err error) {
				if err != nil {
					t.Fatal(err)
				}
				payload := result.Data.(map[string]any)
				excluded := payload["excluded"].([]exclusion)
				if len(payload["eligible"].([]candidate)) != 0 || len(excluded) != 7 ||
					!slices.Equal(excluded[0].Reasons, []string{"requirement_unmet"}) ||
					!slices.Equal(result.Warnings, []contract.Warning{{Code: contract.WarnNoEligibleCandidate}}) {
					t.Fatalf("wrong filtered roster or warning: %+v", result)
				}
				assertRosterResponse(t, schema, result)
			},
		},
		{
			name: "unknown role", query: map[string]string{"role": "other"},
			test: func(_ contract.Result, err error) {
				var refusal *contract.Refusal
				if !errors.As(err, &refusal) || refusal.Code != contract.CodeNotFound || refusal.Commit || refusal.Data != nil {
					t.Fatalf("unknown role = %v", err)
				}
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := store.View(func(tx *storage.Tx) error {
				call := &op.Call{Tx: tx, Now: rosterTime, Query: tt.query, Renewed: &caller,
					Principal: op.Principal{Kind: op.Session, SessionID: caller.ID, Grants: []string{"roster"}}}
				result, err := descriptor.Handle(call)
				if err == nil && result.Data.(map[string]any)["revision"] != tx.Generation() {
					t.Error("roster revision does not match transaction generation")
				}
				tt.test(result, err)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRosterRequiresCallerProjection(t *testing.T) {
	service := New(nil, nil, Deps{})
	other := exampleSession(2, "idle")
	for _, projection := range []*core.SessionView{nil, &other} {
		_, err := service.roster(&op.Call{Principal: op.Principal{Kind: op.Session, SessionID: exampleSession(1, "idle").ID}, Renewed: projection})
		if err == nil {
			t.Fatal("roster accepted an absent or mismatched caller")
		}
	}
}

func compileRosterResponse(t *testing.T) *jsonschema.Schema {
	t.Helper()
	dir := filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas")
	compiler := jsonschema.NewCompiler()
	response := rosterSchemaBase + "op.project.roster.response:1"
	for id, name := range map[string]string{
		rosterSchemaBase + "common:1":   "common.schema.json",
		rosterSchemaBase + "envelope:1": "envelope.schema.json",
		response:                        filepath.Join("http", "project.roster.response.schema.json"),
	} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(id, doc); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(response)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func assertRosterResponse(t *testing.T, schema *jsonschema.Schema, result contract.Result) {
	t.Helper()
	result.Scope.Origin = "https://bus.example.test"
	body, err := jsonschema.UnmarshalJSON(bytes.NewReader(contract.Envelope("project.roster", result)))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(body); err != nil {
		t.Fatal(err)
	}
}

// Risk: the roster offers an away session, runs a live-only seat check on it,
// or hides it from the operator (D109, FR-009). An overdue candidate that is
// still stored live is judged away: excluded first as lease_expired with its
// away detail, with no seat-hold read, and it is the operator's away projection.
func TestRosterAwayCandidate(t *testing.T) {
	store := storagetest.TempStore(t, nil, nil)
	caller := exampleSession(9, "idle")
	caller.Role = "lead"
	seat := "example-seat"
	away, live := exampleSession(2, "idle"), exampleSession(1, "idle")
	away.Seat = &seat
	detail := core.AwayView{Since: contract.FormatTime(rosterTime.Add(-time.Minute)), HeldUntil: contract.FormatTime(rosterTime.Add(72 * time.Hour))}
	service := New(nil, nil, Deps{
		Roles: &fakeRoles{RoleFunc: func(*storage.Tx, string, string) (core.RoleEntry, bool, error) {
			return core.RoleEntry{Capacity: 1}, true, nil
		}},
		Sessions: &fakeSessions{
			CandidatesFunc: func(*storage.Tx, string, string) ([]core.SessionView, error) {
				return []core.SessionView{away, live}, nil
			},
			EffectiveFunc: func(_ *storage.Tx, id string, now time.Time) (core.SessionView, bool, error) {
				if id != away.ID || !now.Equal(rosterTime) {
					return live, id == live.ID, nil
				}
				view := away
				view.State, view.Away = "away", &detail
				return view, true, nil
			},
			AgentFunc:     func(_ *storage.Tx, id string) (core.AgentView, error) { return exampleAgent(id), nil },
			IdleSinceFunc: func(*storage.Tx, string) (*time.Time, error) { return nil, nil },
		},
		Standing:   fakeStanding(func(*storage.Tx, string) (bool, error) { return true, nil }),
		Selections: fakeSelections(func(*storage.Tx, string) ([]WaitingSelection, error) { return nil, nil }),
		Load:       &fakeLoad{OpenObligationsFunc: func(*storage.Tx, string) (int, error) { return 0, nil }},
		Readiness: &fakeReadiness{ReadinessFunc: func(*storage.Tx, string, time.Time) (core.ReadinessView, error) {
			ready, stamp := "not_ready", contract.FormatTime(rosterTime)
			return core.ReadinessView{Value: &ready, ObservedAt: &stamp, ReceivedAt: &stamp, Fresh: true}, nil
		}},
		Holds: seatHoldRead(func(*storage.Tx, string) (string, bool, error) {
			t.Fatal("a live-only seat check ran on an away candidate")
			return "", false, nil
		}),
	})
	schema := compileRosterResponse(t)
	roster := func(c op.Call) map[string]any {
		t.Helper()
		var payload map[string]any
		if err := store.View(func(tx *storage.Tx) error {
			c.Tx, c.Now, c.Query["role"] = tx, rosterTime, "worker"
			result, err := service.roster(&c)
			if err != nil {
				return err
			}
			assertRosterResponse(t, schema, result)
			payload = result.Data.(map[string]any)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return payload
	}
	lead := roster(op.Call{Principal: op.Principal{Kind: op.Session, SessionID: caller.ID}, Renewed: &caller, Query: map[string]string{}})
	want := []exclusion{
		{Session: live.ID, Reasons: []string{"wake_not_ready"}},
		{Session: away.ID, Reasons: []string{"lease_expired", "wake_not_ready"}, Away: &detail},
	}
	if excluded := lead["excluded"].([]exclusion); !reflect.DeepEqual(excluded, want) || len(lead["eligible"].([]candidate)) != 0 {
		t.Fatalf("lead roster = %+v, want excluded %+v", lead, want)
	}
	operator := roster(op.Call{Principal: op.Principal{Kind: op.Operator}, Query: map[string]string{"project": caller.Project}})
	if got, want := operator["away"], []awayEntry{{Session: away.ID, Since: detail.Since, HeldUntil: detail.HeldUntil}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("operator away projection = %+v, want %+v", got, want)
	}
}
