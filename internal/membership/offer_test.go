package membership

import (
	"fmt"
	"maps"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestOfferRoundTrip(t *testing.T) {
	s, store, p := joinStore(t)
	menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	var handle string
	mustView(t, store, func(tx *storage.Tx) error {
		entries, err := s.Waiting(tx, exampleProject)
		if err == nil {
			if len(entries) != 1 || entries[0].Agent.ID != p.AgentID || entries[0].Handle == menu.Intent.ID {
				t.Fatalf("waiting entries = %#v", entries)
			}
			handle = entries[0].Handle
		}
		return err
	})
	body := map[string]any{"schema_version": 1, "selection": handle, "project": exampleProject, "role": "worker"}
	operator := op.Principal{Kind: op.Operator}
	refusal := refuseMembership(t, store, op.Principal{Kind: op.Session, SessionID: seedSession(t, s, store, 1, "idle", "reviewer", exampleTime.AddDate(0, 0, 1)), Grants: []string{"lead"}}, s.offer, body, contract.CodeForbidden, "", false)
	if refusal.Data != nil {
		t.Fatalf("non-lead offer refusal data = %#v, want nil", refusal.Data)
	}
	lead := seedSession(t, s, store, 2, "idle", "lead", exampleTime.AddDate(0, 0, 1))
	result, err := callMembership(t, store, op.Principal{Kind: op.Session, SessionID: lead}, exampleTime, s.offer, body)
	if err != nil || result.Data.(map[string]any)["intent"].(core.IntentView).ID != menu.Intent.ID {
		t.Fatalf("offer = %#v, %v", result, err)
	}
	refuseMembership(t, store, operator, s.offer, body, contract.CodeStateConflict, "", false)
	decline := joinRequest("")
	decline["from_intent"], decline["choice"] = menu.Intent.ID, "decline_offer"
	got, _ := mustJoin(t, s, store, p, 2, decline)
	if got.Intent.State != intentAvailable || got.Intent.Scope != nil || got.Intent.ID != menu.Intent.ID {
		t.Fatalf("decline = %#v", got)
	}
}

func TestOfferAuthorityAndAcceptance(t *testing.T) {
	for _, mapped := range []bool{false, true} {
		t.Run(fmt.Sprintf("mapped=%t", mapped), func(t *testing.T) {
			s, store, p := joinStore(t)
			menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
			gone := seedSession(t, s, store, 1, "gone", "lead", exampleTime)
			other := seedSession(t, s, store, 2, "idle", "lead", exampleTime.Add(time.Minute))
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
				record := readSession(t, s, tx, other)
				record.Project = "other-project"
				return s.saveSession(tx, &record)
			})
			handle := selectionHandle(exampleProject, menu.Intent.ID)
			body := map[string]any{"schema_version": 1, "selection": handle, "project": exampleProject, "role": "worker"}
			for _, id := range []string{gone, other} {
				refuseMembership(t, store, op.Principal{Kind: op.Session, SessionID: id}, s.offer, body, contract.CodeForbidden, "", false)
			}
			operator := op.Principal{Kind: op.Operator}
			body["selection"] = selectionHandle("other-project", menu.Intent.ID)
			refuseMembership(t, store, operator, s.offer, body, contract.CodeNotFound, "", false)
			mustView(t, store, func(tx *storage.Tx) error {
				record := readIntent(t, s, tx, menu.Intent.ID)
				if record.State != intentAvailable || record.Offer != nil {
					t.Fatalf("refusal changed intent %#v", record)
				}
				return nil
			})
			body["selection"] = handle
			if _, err := callMembership(t, store, operator, exampleTime.Add(2*time.Second), s.offer, body); err != nil {
				t.Fatal(err)
			}
			polled, _ := mustJoin(t, s, store, p, 3, joinRequest(""))
			if polled.Intent.ID != menu.Intent.ID || polled.Intent.State != intentOffered {
				t.Fatalf("waiting agent could not read offer: %#v", polled)
			}
			accept := joinRequest("worker")
			accept["from_intent"], accept["choice"] = menu.Intent.ID, "accept_offer"
			if !mapped {
				accept["workspace_ref"] = "example-unmapped"
			}
			got, _ := mustJoin(t, s, store, p, 3, accept)
			want := intentWorkspace
			if mapped {
				want = intentAck
			}
			if got.Intent.ID != menu.Intent.ID || got.Intent.State != want {
				t.Fatalf("accept = %#v, want %s", got, want)
			}
		})
	}
}

func TestOfferRequiresPublishedLead(t *testing.T) {
	s, store, base := joinStore(t)
	menu, _ := mustJoin(t, s, store, base, 1, joinRequest(""))
	lead := seedSession(t, s, store, 1, "idle", "lead", exampleTime.Add(time.Minute))
	principal := op.Principal{Kind: op.Session, SessionID: lead}
	body := map[string]any{"schema_version": 1, "selection": selectionHandle(exampleProject, menu.Intent.ID), "project": exampleProject, "role": "worker"}
	policies := s.deps.Policies.(*fakePolicies)
	role := policies.RoleFunc
	leadPublished := false
	policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
		if name == "lead" && !leadPublished {
			return core.RoleEntry{}, false, nil
		}
		return role(tx, project, name)
	}
	wantData := map[string]string{"capability": "lead"}
	fresh := refuseMembership(t, store, principal, s.offer, body, contract.CodeForbidden, "", false)
	if data, _ := fresh.Data.(map[string]string); !maps.Equal(data, wantData) {
		t.Fatalf("fresh offer refusal data = %#v, want %#v", fresh.Data, wantData)
	}

	leadPublished = true
	if _, err := callMembership(t, store, principal, exampleTime.Add(2*time.Second), s.offer, body); err != nil {
		t.Fatal(err)
	}
	leadPublished = false
	retryScope := func(c *op.Call) (contract.Result, error) {
		_, err := s.offerRetryScope(c)
		return contract.Result{}, err
	}
	replay := refuseMembership(t, store, principal, retryScope, body, contract.CodeForbidden, "", false)
	if data, _ := replay.Data.(map[string]string); !maps.Equal(data, wantData) {
		t.Fatalf("offer retry refusal data = %#v, want %#v", replay.Data, wantData)
	}

	accept := joinRequest("worker")
	accept["from_intent"], accept["choice"] = menu.Intent.ID, "accept_offer"
	accepted, _ := mustJoin(t, s, store, base, 11, accept)
	if accepted.Intent.ID != menu.Intent.ID || accepted.Intent.State != intentAck || accepted.Policy == nil || accepted.Session != nil {
		t.Fatalf("accept after issuer role removal = %#v", accepted)
	}
}

func TestOfferAcceptUsesWaitingWorkspace(t *testing.T) {
	for _, tc := range []struct{ name, role, reference, want string }{
		{"mapped", "worker", "", intentAck},
		{"mapped with role approval", "lead", "", intentApproval},
		{"explicit reference takes precedence", "worker", "example-unmapped", intentWorkspace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, p := joinStore(t)
			wait := joinRequest("")
			wait["workspace_ref"] = "example-workspace"
			menu, _ := mustJoin(t, s, store, p, 1, wait)
			if _, err := callMembership(t, store, op.Principal{Kind: op.Operator}, exampleTime.Add(2*time.Second), s.offer, map[string]any{
				"selection": selectionHandle(exampleProject, menu.Intent.ID), "project": exampleProject, "role": tc.role,
			}); err != nil {
				t.Fatal(err)
			}
			accept := joinRequest(tc.role)
			accept["from_intent"], accept["choice"] = menu.Intent.ID, "accept_offer"
			delete(accept, "workspace_ref")
			if tc.reference != "" {
				accept["workspace_ref"] = tc.reference
			}
			got, _ := mustJoin(t, s, store, p, 3, accept)
			if got.Intent.ID != menu.Intent.ID || got.Intent.State != tc.want {
				t.Fatalf("accept = %+v, want %s", got.Intent, tc.want)
			}
		})
	}
}

func TestOfferDeclinePreservesWaitingWorkspace(t *testing.T) {
	s, store, p := joinStore(t)
	wait := joinRequest("")
	wait["workspace_ref"] = "example-workspace"
	menu, _ := mustJoin(t, s, store, p, 1, wait)
	offer := func(second int) {
		t.Helper()
		if _, err := callMembership(t, store, op.Principal{Kind: op.Operator}, exampleTime.Add(time.Duration(second)*time.Second), s.offer, map[string]any{
			"selection": selectionHandle(exampleProject, menu.Intent.ID), "project": exampleProject, "role": "worker",
		}); err != nil {
			t.Fatal(err)
		}
	}
	offer(2)
	answer := joinRequest("")
	delete(answer, "workspace_ref")
	answer["from_intent"], answer["choice"] = menu.Intent.ID, "decline_offer"
	mustJoin(t, s, store, p, 3, answer)
	offer(4)
	answer["choice"] = "accept_offer"
	got, _ := mustJoin(t, s, store, p, 5, answer)
	if got.Intent.ID != menu.Intent.ID || got.Intent.State != intentAck {
		t.Fatalf("accept after decline = %+v, want %s", got.Intent, intentAck)
	}
}

func TestOfferRefusesUnavailableRole(t *testing.T) {
	for _, tc := range []struct {
		role string
		code contract.Code
	}{
		{"missing", contract.CodeNotFound},
		{"worker", contract.CodeStateConflict},
	} {
		t.Run(tc.role, func(t *testing.T) {
			s, store, p := joinStore(t)
			menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
			seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Minute))
			refuseMembership(t, store, op.Principal{Kind: op.Operator}, s.offer, map[string]any{
				"selection": selectionHandle(exampleProject, menu.Intent.ID), "project": exampleProject, "role": tc.role,
			}, tc.code, "", false)
			mustView(t, store, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, menu.Intent.ID)
				if r.State != intentAvailable || r.Scope != nil || r.Offer != nil {
					t.Fatalf("refusal changed waiting intent: %+v", r)
				}
				return nil
			})
		})
	}
}
