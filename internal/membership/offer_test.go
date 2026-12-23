package membership

import (
	"flag"
	"fmt"
	"maps"
	"reflect"
	"strings"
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
	decline["project"], decline["role"] = exampleProject, "worker"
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
	answer["project"], answer["role"] = exampleProject, "worker"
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

func joinBodyFromCommand(t *testing.T, command string) map[string]any {
	t.Helper()
	words := strings.Fields(command)
	if len(words) < 3 || strings.Join(words[:3], " ") != "agent-bus session join" {
		t.Fatalf("not a join command: %q", command)
	}
	flags := flag.NewFlagSet("session join", flag.ContinueOnError)
	values := map[string]*string{}
	for flagName, member := range map[string]string{"conversation": "conversation_ref", "project": "project", "role": "role", "from-intent": "from_intent", "choice": "choice"} {
		values[member] = flags.String(flagName, "", "")
	}
	if err := flags.Parse(words[3:]); err != nil || flags.NArg() != 0 {
		t.Fatalf("cannot parse %q: %v", command, err)
	}
	body := map[string]any{"schema_version": 1, "bearer_sha256": exampleJoinHash}
	for member, value := range values {
		if *value != "" {
			body[member] = *value
		}
	}
	return body
}

// Risk guarded: an accept command kept from an earlier offer accepts a later,
// different offer on the same intent (K-16, R2-3; NFR-002: a command grants
// nothing beyond what it names). Offer lead, decline, re-offer worker, then
// run the first accept command unchanged.
func TestOldAcceptCommandCannotAcceptADifferentOffer(t *testing.T) {
	s, store, p := joinStore(t)
	menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	offer := func(second int, role string) []intentChoice {
		t.Helper()
		result, err := callMembership(t, store, op.Principal{Kind: op.Operator}, exampleTime.Add(time.Duration(second)*time.Second), s.offer, map[string]any{
			"selection": selectionHandle(exampleProject, menu.Intent.ID), "project": exampleProject, "role": role,
		})
		if err != nil {
			t.Fatal(err)
		}
		return result.Data.(map[string]any)["choices"].([]intentChoice)
	}
	leadOffer := offer(2, "lead")
	answer := "agent-bus session join --conversation example-conversation --project example-project --role %s --from-intent " + menu.Intent.ID + " --choice %s"
	if *leadOffer[0].Command != fmt.Sprintf(answer, "lead", "accept_offer") || *leadOffer[1].Command != fmt.Sprintf(answer, "lead", "decline_offer") {
		t.Fatalf("offer commands do not name the offered project and role: %q, %q", *leadOffer[0].Command, *leadOffer[1].Command)
	}
	declined, warnings := mustJoin(t, s, store, p, 3, joinBodyFromCommand(t, *leadOffer[1].Command))
	if declined.Intent.ID != menu.Intent.ID || declined.Intent.State != intentAvailable || len(warnings) != 0 {
		t.Fatalf("decline = %+v, warnings %v", declined.Intent, warnings)
	}
	workerOffer := offer(4, "worker")

	refusal := refuseMembership(t, store, p, s.join, joinBodyFromCommand(t, *leadOffer[0].Command), contract.CodeStateConflict, "", false)
	data := refusal.Data.(map[string]any)
	if !reflect.DeepEqual(data["choices"], workerOffer) || data["full_roles"] != nil {
		t.Fatalf("refusal of the old accept command = %#v", data)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		r := readIntent(t, s, tx, menu.Intent.ID)
		if r.State != intentOffered || *r.Scope != (core.IntentScope{Project: exampleProject, Role: "worker"}) {
			t.Fatalf("the old accept command changed the offer: %+v", r)
		}
		return nil
	})
	for _, old := range leadOffer {
		refuseMembership(t, store, p, s.join, joinBodyFromCommand(t, *old.Command), contract.CodeStateConflict, "", false)
	}

	// An offer saved before K-16 shows answers that name no role. A read
	// shows the answers for the current offer and saves nothing, and an
	// answer that names no role is refused like any outdated answer.
	unscoped := "agent-bus session join --conversation example-conversation --from-intent " + menu.Intent.ID + " --choice "
	mustUpdate(t, store, exampleTime.Add(4*time.Second), func(tx *storage.Tx) error {
		r := readIntent(t, s, tx, menu.Intent.ID)
		accept, decline := unscoped+"accept_offer", unscoped+"decline_offer"
		r.Choices[0].Command, r.Choices[1].Command = &accept, &decline
		return s.saveIntent(tx, &r)
	})
	before := generation(t, store)
	read, _ := mustJoin(t, s, store, p, 5, joinRequest(""))
	if read.Intent.State != intentOffered || !reflect.DeepEqual(read.Choices, workerOffer) || generation(t, store) != before {
		t.Fatalf("read of an offer saved without a role = %+v, %v; saved=%t", read.Intent, *read.Choices[0].Command, generation(t, store) != before)
	}
	for _, choice := range []string{"accept_offer", "decline_offer"} {
		refusal := refuseMembership(t, store, p, s.join, joinBodyFromCommand(t, unscoped+choice), contract.CodeStateConflict, "", false)
		if data, _ := refusal.Data.(map[string]any); !reflect.DeepEqual(data["choices"], workerOffer) {
			t.Fatalf("refusal of %s without a role = %#v", choice, refusal.Data)
		}
	}
	mustView(t, store, func(tx *storage.Tx) error {
		if r := readIntent(t, s, tx, menu.Intent.ID); r.State != intentOffered || *r.Scope != (core.IntentScope{Project: exampleProject, Role: "worker"}) {
			t.Fatalf("an answer without a role changed the offer: %+v", r)
		}
		return nil
	})
	accepted, _ := mustJoin(t, s, store, p, 6, joinBodyFromCommand(t, *workerOffer[0].Command))
	if accepted.Intent.ID != menu.Intent.ID || accepted.Intent.Scope == nil || accepted.Intent.Scope.Role != "worker" {
		t.Fatalf("the current accept command = %+v", accepted.Intent)
	}
}
