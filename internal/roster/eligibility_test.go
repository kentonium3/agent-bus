package roster

import (
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestEligibilityReasonOrder(t *testing.T) {
	ready, notReady := "ready", "not_ready"
	tests := []struct {
		name               string
		state              string
		value              *string
		fresh              bool
		open               int
		grant              bool
		flipPublishedGrant bool
		stale              bool
		unwired            bool
		opts               core.EligibilityOptions
		want               []string
	}{
		{name: "stale standing despite ready override", value: &ready, fresh: true, grant: true, stale: true, opts: core.EligibilityOptions{AllowNotWakeReady: true}, want: []string{"acknowledgement_not_current"}},
		{name: "stale standing despite unready override", value: &notReady, fresh: true, grant: true, stale: true, opts: core.EligibilityOptions{AllowNotWakeReady: true}, want: []string{"acknowledgement_not_current"}},
		{name: "expired and stale", state: "gone", stale: true, open: 2, want: []string{"lease_expired", "wake_unknown", "no_capacity", "requirement_unmet", "acknowledgement_not_current"}},
		{name: "nil standing", unwired: true},
		{name: "base allow grants work", value: &ready, fresh: true, grant: true, flipPublishedGrant: true},
		{name: "base deny removes work", value: &ready, fresh: true, flipPublishedGrant: true, want: []string{"requirement_unmet"}},
		{name: "eligible", value: &ready, fresh: true, grant: true},
		{name: "expired", state: "gone", value: &ready, fresh: true, grant: true, want: []string{"lease_expired"}},
		{name: "unready", value: &notReady, fresh: true, grant: true, want: []string{"wake_not_ready"}},
		{name: "stale unready", value: &notReady, grant: true, want: []string{"wake_stale"}},
		{name: "stale ready", value: &ready, grant: true, want: []string{"wake_stale"}},
		{name: "unknown", grant: true, want: []string{"wake_unknown"}},
		{name: "no capacity", value: &ready, fresh: true, grant: true, open: 2, want: []string{"no_capacity"}},
		{name: "missing grant", value: &ready, fresh: true, want: []string{"requirement_unmet"}},
		{name: "combined", state: "gone", open: 2, want: []string{"lease_expired", "wake_unknown", "no_capacity", "requirement_unmet"}},
		{name: "waive unknown", state: "gone", open: 3, opts: core.EligibilityOptions{AllowNotWakeReady: true}, want: []string{"lease_expired", "no_capacity", "requirement_unmet"}},
		{name: "waive unready", value: &notReady, fresh: true, grant: true, opts: core.EligibilityOptions{AllowNotWakeReady: true}},
		{name: "waive stale", value: &notReady, grant: true, opts: core.EligibilityOptions{AllowNotWakeReady: true}},
		{name: "machine", value: &ready, fresh: true, grant: true, opts: core.EligibilityOptions{Machine: "other"}, want: []string{"requirement_unmet"}},
		{name: "provider", value: &ready, fresh: true, grant: true, opts: core.EligibilityOptions{Provider: "claude_code"}, want: []string{"requirement_unmet"}},
		{name: "capability", value: &ready, fresh: true, grant: true, opts: core.EligibilityOptions{Capability: "other"}, want: []string{"requirement_unmet"}},
		{name: "multiple requirement failures", value: &ready, fresh: true, opts: core.EligibilityOptions{Machine: "other", Capability: "other"}, want: []string{"requirement_unmet"}},
		{name: "matching filters", value: &ready, fresh: true, grant: true, opts: core.EligibilityOptions{Machine: "example", Provider: "codex", Capability: "example"}},
	}
	store := storagetest.TempStore(t, nil, nil)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := exampleSession(1, tt.state)
			if view.State == "" {
				view.State = "idle"
			}
			opts := tt.opts
			opts.Session = view
			role := core.RoleEntry{Capacity: 2}
			if tt.grant != tt.flipPublishedGrant {
				role.Grants = []string{"work"}
			}
			service := New(nil, nil, Deps{
				Roles: &fakeRoles{RoleFunc: func(_ *storage.Tx, project, roleName string) (core.RoleEntry, bool, error) {
					if project != view.Project || roleName != view.Role {
						t.Fatalf("role lookup: %q, %q", project, roleName)
					}
					return role, true, nil
				}},
				Load: &fakeLoad{OpenObligationsFunc: func(_ *storage.Tx, sessionID string) (int, error) {
					if sessionID != view.ID {
						t.Fatal("obligation lookup for wrong session")
					}
					return tt.open, nil
				}},
				Sessions: &fakeSessions{AgentFunc: func(_ *storage.Tx, id string) (core.AgentView, error) {
					return exampleAgent(id), nil
				}},
				Readiness: &fakeReadiness{ReadinessFunc: func(_ *storage.Tx, sessionID string, now time.Time) (core.ReadinessView, error) {
					if sessionID != view.ID || !now.Equal(rosterTime) {
						t.Fatalf("readiness lookup used wrong session or time")
					}
					stamp := contract.FormatTime(rosterTime)
					return core.ReadinessView{Value: tt.value, Fresh: tt.fresh, ObservedAt: &stamp, ReceivedAt: &stamp}, nil
				}},
			})
			if !tt.unwired {
				service.deps.Standing = effectiveStandingFake(func(_ *storage.Tx, id string) (bool, []string, error) {
					if id != view.ID {
						t.Fatalf("standing lookup for %q, want %q", id, view.ID)
					}
					var grants []string
					if tt.grant {
						grants = []string{"work"}
					}
					return !tt.stale, grants, nil
				})
			}
			if err := store.View(func(tx *storage.Tx) error {
				tx.SetNow(rosterTime)
				got, err := service.Check(tx, view.Project, view.ID, opts)
				if tt.unwired {
					if err == nil || err.Error() != "standing not wired" {
						t.Fatalf("unwired standing error = %v", err)
					}
					return nil
				}
				if err == nil && !slices.Equal(got, tt.want) {
					t.Errorf("reasons = %v, want %v", got, tt.want)
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
