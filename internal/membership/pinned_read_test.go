package membership

import (
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func pinnedJoinRequest(id string) map[string]any {
	body := joinRequest("")
	body["from_intent"] = id
	return body
}

func assertOnlyPinnedIntent(t *testing.T, s *Service, store *storage.Store, base op.Principal, id, state string) {
	t.Helper()
	mustView(t, store, func(tx *storage.Tx) error {
		intents, err := s.conversationIntents(tx, base.AgentID, exampleConversation)
		if err == nil && (len(intents) != 1 || intents[0].ID != id || intents[0].State != state) {
			t.Fatalf("stored intents = %+v, want only %s in %s", intents, id, state)
		}
		return err
	})
}

func TestPinnedReadReturnsCurrentPolicy(t *testing.T) {
	for _, tc := range []struct {
		name, role, digest string
		needsApproval      bool
	}{
		{"after approval", "lead", exampleJoinHash, true},
		{"after requirement drops", "worker", exampleOtherHash, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, base := joinStore(t)
			setWorkerApprovalRequirement(s, true)
			initial, _ := mustJoin(t, s, store, base, 1, joinRequest(tc.role))
			id := initial.Intent.ID
			assertApprovalWait(t, s, store, id, initial.Choices)
			if tc.needsApproval {
				enableApproval(t, s, store, id)
				assertOnlyPinnedIntent(t, s, store, base, id, intentAck)
			} else {
				changeJoinDigest(s)
				setWorkerApprovalRequirement(s, false)
			}

			got, _ := mustJoin(t, s, store, base, 3, pinnedJoinRequest(id))
			if got.Intent.ID != id || got.Intent.State != intentAck || got.Policy == nil || got.Session != nil {
				t.Fatalf("pinned read = %+v", got)
			}
			policy := got.Policy.(map[string]any)
			role := policy["policy"].(map[string]any)["role"].(core.RoleEntry)
			if *policy["digest"].(*string) != tc.digest || role.Role != tc.role || role.NeedsApproval != tc.needsApproval {
				t.Fatalf("pinned policy = %+v", policy)
			}
			assertOnlyPinnedIntent(t, s, store, base, id, intentAck)
			mustView(t, store, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, id)
				if r.PresentedDigest == nil || *r.PresentedDigest != tc.digest || r.Session != nil {
					t.Fatalf("stored intent after pinned read = %+v", r)
				}
				return nil
			})
		})
	}
}

func TestPinnedReadAfterPersistedDemotion(t *testing.T) {
	for _, demotion := range []string{"scoped read", "acknowledgement"} {
		t.Run(demotion, func(t *testing.T) {
			s, store, base := joinStore(t)
			body := joinRequest("worker")
			initial, _ := mustJoin(t, s, store, base, 1, body)
			id := initial.Intent.ID
			if initial.Intent.State != intentAck || initial.Policy == nil {
				t.Fatalf("initial join = %+v", initial)
			}
			changeJoinDigest(s)
			setWorkerApprovalRequirement(s, true)

			var choices []intentChoice
			if demotion == "scoped read" {
				got, _ := mustJoin(t, s, store, base, 3, body)
				choices = got.Choices
			} else {
				got := refuseMembership(t, store, base, s.acknowledge, ackRequest(id), contract.CodeChoiceRequired, "", true)
				choices = got.Data.(map[string]any)["choices"].([]intentChoice)
			}
			// Observe the stored state and cleared digest before a pinned read can repair either.
			assertApprovalWait(t, s, store, id, choices)

			result, _ := mustJoin(t, s, store, base, 11, pinnedJoinRequest(id))
			if result.Intent.ID != id || result.Intent.State != intentApproval || result.Policy != nil || result.Session != nil {
				t.Fatalf("pinned read after demotion = %+v", result)
			}
			assertApprovalChoices(t, id, "worker", result.Choices)
			assertOnlyPinnedIntent(t, s, store, base, id, intentApproval)
		})
	}
}

func TestPinnedReadWithoutRecordedWorkspace(t *testing.T) {
	s, store, base := joinStore(t)
	var id string
	mustUpdate(t, store, exampleTime.Add(time.Second), func(tx *storage.Tx) error {
		call := &op.Call{Tx: tx, Now: tx.Now(), Principal: base}
		r, err := s.newIntent(call, joinBody{ConversationRef: exampleConversation, BearerSHA256: exampleJoinHash})
		if err != nil {
			return err
		}
		r.Scope = &core.IntentScope{Project: exampleProject, Role: "lead"}
		r.waitForApproval()
		id = r.ID
		return s.createIntent(call, &r, core.PolicyView{})
	})

	read := pinnedJoinRequest(id)
	read["workspace_ref"] = "example-workspace"
	got, _ := mustJoin(t, s, store, base, 3, read)
	if got.Intent.ID != id || got.Intent.State != intentApproval || got.Policy != nil || got.Session != nil {
		t.Fatalf("pinned read without recorded workspace = %+v", got)
	}
	assertApprovalWait(t, s, store, id, got.Choices)
}

func TestPinnedReadKeepsOriginalMenuAfterSlotLoss(t *testing.T) {
	s, store, base := joinStore(t)
	initial, _ := mustJoin(t, s, store, base, 1, joinRequest("lead"))
	id := initial.Intent.ID
	enableApproval(t, s, store, id)
	seedSession(t, s, store, 1, "gone", "lead", exampleTime.Add(13*time.Second-7*24*time.Hour))

	refusal := refuseMembership(t, store, base, s.acknowledge, ackRequest(id), contract.CodeChoiceRequired, "", true)
	menu := refusal.Data.(map[string]any)
	got, _ := mustJoin(t, s, store, base, 11, pinnedJoinRequest(id))
	if got.Intent.ID != id || got.Intent.State != intentAvailable || got.Policy != nil || got.Session != nil ||
		!reflect.DeepEqual(got.Intent, menu["intent"]) || !reflect.DeepEqual(got.Choices, menu["choices"]) {
		t.Fatalf("pinned read after slot loss = %+v, want original menu %+v", got, menu)
	}
	assertOnlyPinnedIntent(t, s, store, base, id, intentAvailable)
}

func TestPinnedReadKeepsMenuAnswers(t *testing.T) {
	for _, name := range []string{
		"other base", "older id", "newer terminal intent", "different hash", "choice present",
		"available", "offered", "choosing workspace", "changed clone",
	} {
		t.Run(name, func(t *testing.T) {
			s, store, base := joinStore(t)
			body := joinRequest("worker")
			switch name {
			case "available", "offered", "older id":
				body = joinRequest("")
			case "choosing workspace":
				body["workspace_ref"] = "unmapped-clone"
			}
			initial, _ := mustJoin(t, s, store, base, 1, body)
			read := pinnedJoinRequest(initial.Intent.ID)
			want, code := initial.Intent, contract.CodeChoiceRequired
			wantChoices := initial.Choices
			switch name {
			case "other base":
				base.CredentialID = exampleID('c', 81)
				mustUpdate(t, store, exampleTime.Add(2*time.Second), func(tx *storage.Tx) error {
					var err error
					base.AgentID, err = s.CreateAgent(tx, core.AgentSpec{BaseID: base.CredentialID, Machine: "example", Provider: "codex", Model: "example"})
					return err
				})
				other := joinRequest("worker")
				other["bearer_sha256"] = exampleOtherHash
				mustJoin(t, s, store, base, 3, other)
				code = contract.CodeNotFound
			case "older id":
				newest, _ := mustJoin(t, s, store, base, 3, joinRequest("lead"))
				want, wantChoices = newest.Intent, newest.Choices
			case "newer terminal intent":
				mustUpdate(t, store, exampleTime.Add(3*time.Second), func(tx *storage.Tx) error {
					call := &op.Call{Tx: tx, Now: tx.Now(), Principal: base}
					newest, err := s.newIntent(call, joinBody{ConversationRef: exampleConversation, BearerSHA256: exampleOtherHash})
					if err != nil {
						return err
					}
					newest.State = "expired"
					newest.Choices = []intentChoice{}
					if err := s.createIntent(call, &newest, core.PolicyView{}); err != nil {
						return err
					}
					want, wantChoices = newest.view(), newest.Choices
					return nil
				})
			case "different hash":
				read["bearer_sha256"] = exampleOtherHash
			case "choice present":
				read["choice"] = "accept_offer"
			case "available":
				got, _ := mustJoin(t, s, store, base, 3, read)
				if got.Intent.State != intentAvailable || !reflect.DeepEqual(got, initial) {
					t.Fatalf("pinned menu = %+v, want %+v", got, initial)
				}
				assertOnlyPinnedIntent(t, s, store, base, want.ID, intentAvailable)
				return
			case "offered":
				operator := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 2)}
				offer := map[string]any{"selection": selectionHandle(exampleProject, want.ID), "project": exampleProject, "role": "worker"}
				got, err := callMembership(t, store, operator, exampleTime.Add(2*time.Second), s.offer, offer)
				if err != nil || got.Code != contract.CodeOK {
					t.Fatalf("offer = %+v, %v", got, err)
				}
				mustView(t, store, func(tx *storage.Tx) error {
					r := readIntent(t, s, tx, want.ID)
					want, wantChoices = r.view(), r.Choices
					return nil
				})
				if want.State != intentOffered {
					t.Fatalf("offered intent = %+v", want)
				}
			case "choosing workspace":
				if want.State != intentWorkspace {
					t.Fatalf("workspace intent = %+v", want)
				}
			case "changed clone":
				read["workspace_ref"], code = "different-clone", contract.CodeStateConflict
			}
			refusal := refuseMembership(t, store, base, s.join, read, code, "", false)
			if code == contract.CodeNotFound {
				if refusal.Data != nil {
					t.Fatalf("other base received data: %+v", refusal.Data)
				}
				return
			}
			if want.State == intentAck {
				wantChoices = pinnedReadAcknowledgementChoices(want.Scope.Role, wantChoices)
			}
			assertPinnedChoiceRefusal(t, refusal, want, wantChoices)
		})
	}
}

func pinnedReadAcknowledgementChoices(role string, choices []intentChoice) []intentChoice {
	command := "agent-bus session join --conversation example-conversation --project example-project --role " + role
	result := append([]intentChoice{{Number: 1, Label: "Read the presented instructions", Command: &command, Approver: "agent"}}, choices...)
	result[1].Number = 2
	return result
}

func assertPinnedChoiceRefusal(t *testing.T, refusal *contract.Refusal, want core.IntentView, choices []intentChoice) {
	t.Helper()
	data := refusal.Data.(map[string]any)
	if len(data) != 2 || !reflect.DeepEqual(data["intent"], want) || !reflect.DeepEqual(data["choices"], choices) {
		t.Fatalf("pinned refusal = %+v, want intent %+v and choices %+v", data, want, choices)
	}
}

func TestPinnedReadKeepsContinuityBoundaries(t *testing.T) {
	for _, name := range []string{"base on continuity intent", "gone session on fresh intent"} {
		t.Run(name, func(t *testing.T) {
			s, store, base := joinStore(t)
			initial, _ := mustJoin(t, s, store, base, 1, joinRequest("worker"))
			enableMint(s)
			session := mustAcknowledge(t, s, store, base, initial.Intent.ID).Data.(map[string]any)["session"].(core.SessionView)
			lease, err := contract.ParseTime(session.LeaseDeadline)
			if err != nil {
				t.Fatal(err)
			}
			mustUpdate(t, store, lease, func(tx *storage.Tx) error {
				return s.Apply(tx, core.Due{Deadline: lease, Rule: core.RuleSessionLease, Subject: session.ID})
			})
			changeJoinDigest(s)
			gone := op.Principal{Kind: op.Session, AgentID: base.AgentID, SessionID: session.ID, CredentialID: exampleID('c', 10)}
			body := joinRequest("worker")
			body["bearer_sha256"] = exampleOtherHash
			caller := base
			var pending joinData
			if name == "base on continuity intent" {
				// A stale rejoin resumes since D97, so seed the waiting continuity
				// intent an upgraded store can still hold from before it.
				pending = seedWaitingContinuity(t, s, store, gone, session.ID)
				delete(body, "project")
				delete(body, "role")
				delete(body, "workspace_ref")
			} else {
				fresh := joinRequest("reviewer")
				fresh["bearer_sha256"] = exampleOtherHash
				pending, _ = mustJoin(t, s, store, base, 70, fresh)
				caller = gone // Keep the gone session's scope so boundJoinBody accepts the request.
			}
			if pending.Intent.State != intentAck || pending.Policy == nil {
				t.Fatalf("pending join = %+v", pending)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, pending.Intent.ID)
				if (r.Session != nil) != (name == "base on continuity intent") {
					t.Fatalf("fixture intent = %+v", r)
				}
				return nil
			})
			body["from_intent"] = pending.Intent.ID
			_, err = callMembership(t, store, caller, exampleTime.Add(71*time.Second), s.join, body)
			refusal := requireRefusal(t, err, contract.CodeChoiceRequired, false)
			choices := pinnedReadAcknowledgementChoices(pending.Intent.Scope.Role, pending.Choices)
			assertPinnedChoiceRefusal(t, refusal, pending.Intent, choices)
		})
	}
}

// seedWaitingContinuity stores a continuity intent awaiting acknowledgement,
// as a stale rejoin created it before D97.
func seedWaitingContinuity(t *testing.T, s *Service, store *storage.Store, gone op.Principal, sessionID string) joinData {
	t.Helper()
	var pending joinData
	mustUpdate(t, store, exampleTime.Add(70*time.Second), func(tx *storage.Tx) error {
		call := &op.Call{Tx: tx, Now: tx.Now(), Principal: gone}
		r, err := s.newIntent(call, joinBody{ConversationRef: exampleConversation, BearerSHA256: exampleOtherHash})
		if err != nil {
			return err
		}
		r.Scope, r.Session = &core.IntentScope{Project: exampleProject, Role: "worker"}, &sessionID
		policy, err := s.intentPolicy(tx, r)
		if err == nil {
			err = r.present(policy)
		}
		if err == nil {
			err = s.createIntent(call, &r, policy)
		}
		pending = joinData{Intent: r.view(), Choices: r.Choices, Policy: presentedPolicy(r, policy)}
		return err
	})
	return pending
}

// Risk guarded: a waiting agent is shown the menu saved when its intent was
// created, so a freed slot stays unusable until it starts a new conversation
// (FR-008, AD-7). Capacity changes between reads of one intent; each read is
// current, and no read saves what it computed.
func TestMenuIsComputedOnEveryReadOfOneIntent(t *testing.T) {
	s, store, base := joinStore(t)
	holder := seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Hour))
	first, _ := mustJoin(t, s, store, base, 1, joinRequest("worker"))
	id := first.Intent.ID
	open := []string{"Join example-project as lead", "Join example-project as reviewer", "Wait to be assigned"}
	if first.Intent.State != intentAvailable || !reflect.DeepEqual(choiceLabels(first.Choices), open) ||
		!reflect.DeepEqual(first.FullRoles, []fullRole{wantFullRole("worker", 1, 1)}) {
		t.Fatalf("menu while worker is held = %v, %#v", choiceLabels(first.Choices), first.FullRoles)
	}
	var saved []intentChoice
	mustView(t, store, func(tx *storage.Tx) error { saved = readIntent(t, s, tx, id).Choices; return nil })

	mustUpdate(t, store, exampleTime.Add(2*time.Second), func(tx *storage.Tx) error {
		_, err := s.leave(&op.Call{Tx: tx, Now: tx.Now(), Principal: op.Principal{Kind: op.Session, SessionID: holder}})
		return err
	})
	before := generation(t, store)
	for n, read := range []map[string]any{joinRequest(""), pinnedJoinRequest(id)} {
		got, _ := mustJoin(t, s, store, base, 3+n, read)
		if got.Intent.ID != id || got.FullRoles == nil || len(got.FullRoles) != 0 ||
			!reflect.DeepEqual(choiceLabels(got.Choices), append([]string{open[0], open[1], "Join example-project as worker"}, open[2])) {
			t.Fatalf("read %d after the slot opened = %+v, %v, %#v", n, got.Intent, choiceLabels(got.Choices), got.FullRoles)
		}
	}
	seedSession(t, s, store, 2, "idle", "lead", exampleTime.Add(time.Hour))
	before++ // the seeded session
	got, _ := mustJoin(t, s, store, base, 6, pinnedJoinRequest(id))
	if !reflect.DeepEqual(choiceLabels(got.Choices), []string{open[1], "Join example-project as worker", open[2]}) ||
		!reflect.DeepEqual(got.FullRoles, []fullRole{wantFullRole("lead", 1, 1)}) {
		t.Fatalf("read after lead filled = %v, %#v", choiceLabels(got.Choices), got.FullRoles)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		if stored := readIntent(t, s, tx, id); !reflect.DeepEqual(stored.Choices, saved) || generation(t, store) != before {
			t.Fatalf("a read saved its computed menu: %v", choiceLabels(stored.Choices))
		}
		return nil
	})
}
