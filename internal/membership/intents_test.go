package membership

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestLoadIntentPartialDecode(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('j', 1)
	seedPartialRecord(t, s, store, "join_intents", []any{id}, `{"state":"available","choices":true}`)
	mustView(t, store, func(tx *storage.Tx) error {
		// Catch decode errors that discard the partial intent, clear found, or hide the bad field.
		record, found, err := s.loadIntent(tx, id)
		if record.State != "available" || record.Choices != nil || !found {
			t.Fatalf("loadIntent = %+v, %t, %v; want a found partial intent", record, found, err)
		}
		requireDecodeTypeError(t, err, "choices")
		return nil
	})
}

func readIntent(t *testing.T, s *Service, tx *storage.Tx, id string) intentRecord {
	t.Helper()
	r, ok, err := s.loadIntent(tx, id)
	if err != nil || !ok {
		t.Fatalf("intent lookup = %t, %v", ok, err)
	}
	return r
}

func checkDeadline(t *testing.T, s *Service, tx *storage.Tx, rule, id, deadline string, want bool) error {
	t.Helper()
	at, err := contract.ParseTime(deadline)
	if err != nil {
		return err
	}
	raw, ok, err := s.owned.In(tx).Get("deadlines", deadlineKey(at, rule, id))
	if err == nil && (ok != want || ok && string(raw) != `{"schema_version":1}`) {
		t.Fatalf("%s deadline lookup = %t, %s, want found = %t", rule, ok, raw, want)
	}
	return err
}

func TestCreateAgent(t *testing.T) {
	s, store, p := joinStore(t)
	mustView(t, store, func(tx *storage.Tx) error {
		raw, ok, err := s.owned.In(tx).Get("agents", []any{p.AgentID})
		if err != nil || !ok {
			t.Fatalf("agent lookup = %t, %v", ok, err)
		}
		for _, family := range Families() {
			if family.Name == "membership/agents" {
				if _, refusal := contract.Decode(raw, family.Shape); refusal != nil {
					t.Fatalf("agent shape refusal: %#v", refusal)
				}
			}
		}
		var r agentRecord
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		if r.ID != p.AgentID || !contract.ValidAgentID(r.ID) || r.Base != p.CredentialID || r.Machine != "example" ||
			r.Provider != "codex" || r.Model != "example" || r.CapabilitiesDeclared == nil || r.Revision != 1 {
			t.Fatalf("agent record = %#v", r)
		}
		return nil
	})
}

func TestIntentDeadline(t *testing.T) {
	for _, name := range []string{"due", "joined", "moved", "missing"} {
		t.Run(name, func(t *testing.T) {
			s, store, p := joinStore(t)
			result, _ := mustJoin(t, s, store, p, 1, joinRequest("worker"))
			id := result.Intent.ID
			due := core.Due{Rule: core.RuleIntentDeadline, Subject: id, Deadline: exampleTime.Add(101 * time.Second)}
			if result.Intent.Deadline != contract.FormatTime(due.Deadline) {
				t.Fatalf("deadline = %s", result.Intent.Deadline)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				entries, err := s.Due(tx, due.Deadline)
				if err == nil && (len(entries) != 1 || entries[0].Subject != id || entries[0].Rule != due.Rule) {
					t.Fatalf("deadline entries: %v", entries)
				}
				return err
			})
			mustUpdate(t, store, due.Deadline, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, id)
				switch name {
				case "joined":
					r.State = intentJoined
					if err := s.saveIntent(tx, &r); err != nil {
						return err
					}
				case "moved":
					next := due.Deadline.Add(time.Minute)
					r.Deadline = contract.FormatTime(next)
					if err := s.saveIntent(tx, &r); err != nil {
						return err
					}
					if err := s.replaceDeadline(tx, due.Rule, id, nil, &next); err != nil {
						return err
					}
				case "missing":
					if err := s.owned.In(tx).Delete("join_intents", []any{id}); err != nil {
						return err
					}
				}
				return s.Apply(tx, due)
			})
			mustView(t, store, func(tx *storage.Tx) error {
				if err := checkDeadline(t, s, tx, due.Rule, id, result.Intent.Deadline, false); err != nil {
					return err
				}
				switch name {
				case "due":
					r := readIntent(t, s, tx, id)
					if r.State != "expired" || r.LastChange != (storage.Change{By: "rule", Name: due.Rule}) {
						t.Fatalf("expired record: %#v", r)
					}
				case "joined":
					if r := readIntent(t, s, tx, id); r.State != intentJoined || r.Revision != 2 {
						t.Fatalf("touched terminal intent: %#v", r)
					}
				case "moved":
					r := readIntent(t, s, tx, id)
					if r.State != intentAck || r.Revision != 2 {
						t.Fatalf("touched moved intent: %#v", r)
					}
					return checkDeadline(t, s, tx, due.Rule, id, r.Deadline, true)
				}
				return nil
			})
		})
	}
}

func TestJoinIntentExpiryEligibility(t *testing.T) {
	failure := errors.New("policy read failed")
	for _, tc := range []struct {
		name, role    string
		seconds, want time.Duration
		err           error
	}{
		{"unscoped", "", 100, 1800, nil},
		{"scoped zero", "worker", 0, 1800, nil},
		{"scoped read error", "worker", 0, 0, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, p := joinStore(t)
			policies := s.deps.Policies.(*fakePolicies)
			current := policies.CurrentFunc
			policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
				view, found, _ := current(tx, project)
				view.Expiry.JoinIntentSeconds = int(tc.seconds)
				return view, found, tc.err
			}
			result, err := callMembership(t, store, p, exampleTime.Add(time.Second), s.join, joinRequest(tc.role))
			if !errors.Is(err, tc.err) || err == nil && (result.Code != contract.CodeOK ||
				result.Data.(joinData).Intent.Deadline != contract.FormatTime(exampleTime.Add((1+tc.want)*time.Second))) {
				t.Fatalf("join with %s expiry policy = %+v, %v", tc.name, result, err)
			}
		})
	}
}

func TestConversationOfIntent(t *testing.T) {
	s, store, p := joinStore(t)
	r, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	before := generation(t, store)
	mustView(t, store, func(tx *storage.Tx) error {
		agent, conversation, ok, err := s.ConversationOfIntent(tx, r.Intent.ID)
		if err != nil || !ok || agent != p.AgentID || conversation != exampleConversation {
			t.Fatalf("intent conversation = (%q, %q, %t, %v)", agent, conversation, ok, err)
		}
		agent, conversation, ok, err = s.ConversationOfIntent(tx, exampleID('j', 1))
		if err != nil || ok || agent != "" || conversation != "" {
			t.Fatalf("unknown intent conversation = (%q, %q, %t, %v)", agent, conversation, ok, err)
		}
		return nil
	})
	if generation(t, store) != before {
		t.Fatal("conversation lookup wrote to the store")
	}
}

func TestApproveIntentReplacesPointer(t *testing.T) {
	s, store, p := joinStore(t)
	r, _ := mustJoin(t, s, store, p, 1, joinRequest("lead"))
	var view core.IntentView
	mustUpdate(t, store, exampleTime.Add(2*time.Second), func(tx *storage.Tx) error {
		var err error
		view, err = s.ApproveIntent(tx, exampleProject, r.Intent.ID, exampleID('p', 1))
		return err
	})
	mustUpdate(t, store, exampleTime.Add(3*time.Second), func(tx *storage.Tx) error {
		again, err := s.ApproveIntent(tx, exampleProject, r.Intent.ID, exampleID('p', 2))
		stored := readIntent(t, s, tx, r.Intent.ID)
		if err != nil || !reflect.DeepEqual(again, view) || stored.State != intentAck ||
			stored.PresentedDigest == nil || *stored.PresentedDigest != exampleJoinHash ||
			stored.Approval == nil || *stored.Approval != exampleID('p', 2) {
			t.Fatalf("replacement intent: %#v, %#v, %v", stored, again, err)
		}
		read, ok, err := s.Intent(tx, exampleProject, stored.ID)
		if err != nil || !ok || read.ApprovalReference() != *stored.Approval || !reflect.DeepEqual(read.WithApprovalReference(""), view) {
			t.Fatalf("read intent: %#v, %t, %v", read, ok, err)
		}
		_, ok, err = s.Intent(tx, "other-project", stored.ID)
		if err != nil || ok {
			t.Fatalf("other project's intent: %t, %v", ok, err)
		}
		return nil
	})
}

func TestIntentPendingTransitions(t *testing.T) {
	t.Run("scoped_intent_wins_same_timestamp_over_superseded_menu", func(t *testing.T) {
		// Risk: the terminal menu's larger ID hides the scoped intent, even after expiry.
		for _, state := range []string{intentAck, "expired"} {
			scoped := intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 1), CreatedAt: contract.FormatTime(exampleTime)}, State: state}
			terminal := intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 2), CreatedAt: scoped.CreatedAt}, State: "superseded"}
			for _, intents := range [][]intentRecord{{scoped, terminal}, {terminal, scoped}} {
				if got := newestIntent(intents); got.ID != scoped.ID {
					t.Fatalf("newest intent = %s (%s), want scoped %s (%s)", got.ID, got.State, scoped.ID, state)
				}
			}
		}
	})
	for _, state := range []string{intentAvailable, intentOffered, intentWorkspace, intentApproval, intentAck, intentJoined, "cancelled", "expired", "superseded"} {
		t.Run(state, func(t *testing.T) {
			for _, transition := range []string{"expired", "superseded"} {
				t.Run(transition, func(t *testing.T) {
					s, store, p := joinStore(t)
					intent, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
					due, err := contract.ParseTime(intent.Intent.Deadline)
					if err != nil {
						t.Fatal(err)
					}
					want := state
					switch state {
					case intentAvailable, intentOffered, intentWorkspace, intentApproval, intentAck:
						want = transition
					}
					mustUpdate(t, store, due, func(tx *storage.Tx) error {
						r := readIntent(t, s, tx, intent.Intent.ID)
						r.State = state
						if err := s.saveIntent(tx, &r); err != nil {
							return err
						}
						if transition == "expired" {
							return s.applyIntentDeadline(tx, core.Due{Deadline: due, Subject: r.ID})
						}
						return s.supersedeIntents(tx, []intentRecord{r})
					})
					mustView(t, store, func(tx *storage.Tx) error {
						r := readIntent(t, s, tx, intent.Intent.ID)
						if r.State != want {
							t.Fatalf("%s produced %s, want %s", transition, r.State, want)
						}
						return checkDeadline(t, s, tx, core.RuleIntentDeadline, r.ID, r.Deadline, transition == "superseded" && want == state)
					})
				})
			}
		})
	}
}

// Risk (FR-012, WP04 hand-over): a join intent takes 1800 seconds from a
// default at the point of use, so the admin's join_intent_seconds never
// reaches it: the defaults for a join with no scope, the project's for one
// with a scope.
func TestJoinIntentDeadlineComesFromTheSettings(t *testing.T) {
	for _, tc := range []struct {
		name, role string
		want       time.Duration
	}{{"unscoped", "", 700}, {"scoped", "worker", 300}} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, p := joinStore(t)
			s.deps.Policies.(*fakePolicies).ExpiryFunc = func(_ *storage.Tx, project string) (core.Expiry, bool, error) {
				return core.Expiry{JoinIntentSeconds: map[string]int{"": 700, exampleProject: 300}[project]}, true, nil
			}
			got, _ := mustJoin(t, s, store, p, 1, joinRequest(tc.role))
			if want := contract.FormatTime(exampleTime.Add((1 + tc.want) * time.Second)); got.Intent.Deadline != want {
				t.Fatalf("intent deadline = %s, want %s", got.Intent.Deadline, want)
			}
		})
	}
}

// Risk (FR-020): an agent acknowledges a pending join with the digest it was
// shown before the instructions changed and gets a refusal with no command,
// so it can't find the read that shows the replacement. This is the order
// "read again, then the old digest"; the other order, the old digest first,
// is owned by TestAcknowledgeChangedDigestRequiresRead.
func TestStaleDigestOnAPendingJoinNamesTheJoinRead(t *testing.T) {
	s, store, p := joinStore(t)
	enableMint(s)
	body := joinRequest("worker")
	intent, _ := mustJoin(t, s, store, p, 1, body)
	changeJoinDigest(s)
	mustJoin(t, s, store, p, 5, body)
	read := "agent-bus session join --conversation " + exampleConversation + " --project " + exampleProject + " --role worker"
	refuseMembership(t, store, p, s.acknowledge, ackRequest(intent.Intent.ID), contract.CodeStateConflict, read, false)
}
