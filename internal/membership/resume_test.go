package membership

import (
	"fmt"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// seedResumeSession stores one session of the join fixture's agent in the
// given state, dated at, with its conversation index and pending deadline.
func seedResumeSession(t *testing.T, s *Service, store *storage.Store, n int, agent, role, conversation, state, cause string, at time.Time) string {
	t.Helper()
	id, stamp := exampleID('s', n), contract.FormatTime(at)
	r := sessionRecord{RecordMeta: storage.RecordMeta{ID: id}, Agent: agent, ConversationRef: conversation,
		Project: exampleProject, Role: role, State: state, Presence: "idle", Restriction: "none", LeaseDeadline: stamp, Incarnation: 1}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		var rule string
		deadline := at
		switch state {
		case "idle":
			rule = core.RuleSessionLease
		case "away":
			r.AwaySince, r.AwayEpisode, rule, deadline = &stamp, 1, core.RuleAwayHold, at.Add(AwayHold)
		case "gone":
			rule, deadline = core.RuleRetirement, at.Add(7*24*time.Hour)
			retire := contract.FormatTime(deadline)
			r.RetireDeadline = &retire
		case "retired":
			r.Retirement = &core.SessionRetirement{Cause: cause, At: stamp}
		}
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		if rule != "" {
			if err := s.replaceDeadline(tx, rule, id, nil, &deadline); err != nil {
				return err
			}
		}
		return s.putSessionByConversation(tx, agent, conversation, id)
	})
	return id
}

func continuityPrincipal(base op.Principal, session string) op.Principal {
	return op.Principal{Kind: op.Session, AgentID: base.AgentID, SessionID: session, CredentialID: exampleID('c', 10)}
}

func continuityJoin(conversation string) map[string]any {
	return map[string]any{"schema_version": 1, "conversation_ref": conversation, "bearer_sha256": exampleOtherHash}
}

// refuseRotation fails the test if any credential is rotated.
func refuseRotation(t *testing.T, s *Service) {
	t.Helper()
	s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		t.Error("a refused continuity rotated a credential")
		return "", nil
	}
}

func requireSessionRetired(t *testing.T, err error, role string, fresh bool) {
	t.Helper()
	r := requireRefusal(t, err, contract.CodeNotMember, true)
	data, _ := r.Data.(map[string]any)
	want := "agent-bus enroll advance --conversation " + exampleConversation + " --project " + exampleProject + " --role " + role
	if _, hinted := data["fresh_conversation"]; data["reason"] != "session_retired" || hinted != fresh || len(data) != 1+btoi(fresh) || r.Command != want {
		t.Fatalf("refusal data = %#v, command = %q; want session_retired (fresh %t) and %q", r.Data, r.Command, fresh, want)
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Risk: a retired session's old bearer regains authority, or a call and the
// join answer one state differently (R-17 fix 4). The decision order is:
// revoked base (credential recovery) before the cause, a deliberate retirement
// never resumes, the window is inclusive, then the slot and the conversation.
func TestResumeDecisionOrder(t *testing.T) {
	retired := exampleTime.Add(time.Hour)
	inside, last := retired.Add(time.Hour), retired.Add(ResumeWindow)
	for _, c := range []struct {
		name    string
		cause   string
		at      time.Time
		revoked bool
		other   func(t *testing.T, s *Service, store *storage.Store, agent string) // another session that takes a place
		noRole  bool
		want    contract.Code
		fresh   bool
	}{
		{name: "rule, inside the window", cause: "rule", at: inside, want: contract.CodeSessionExpired},
		{name: "rule, at the window's last instant", cause: "rule", at: last, want: contract.CodeSessionExpired},
		{name: "rule, past the window", cause: "rule", at: last.Add(time.Millisecond), want: contract.CodeNotMember},
		{name: "deliberate, inside the window", cause: "deliberate", at: inside, want: contract.CodeNotMember},
		{name: "revoked base, rule", cause: "rule", at: inside, revoked: true, want: contract.CodeUnauthenticated},
		{name: "revoked base, deliberate", cause: "deliberate", at: inside, revoked: true, want: contract.CodeUnauthenticated},
		{name: "slot taken", cause: "rule", at: inside, want: contract.CodeNotMember,
			other: func(t *testing.T, s *Service, store *storage.Store, _ string) {
				seedResumeSession(t, s, store, 2, exampleID('a', 77), "worker", "example-other-conversation", "idle", "", last.Add(time.Hour))
			}},
		{name: "conversation held in another role", cause: "rule", at: inside, want: contract.CodeNotMember, fresh: true,
			other: func(t *testing.T, s *Service, store *storage.Store, agent string) {
				seedResumeSession(t, s, store, 2, agent, "reviewer", exampleConversation, "gone", "", retired)
			}},
		{name: "past the window and conversation held", cause: "rule", at: last.Add(time.Hour), want: contract.CodeNotMember, fresh: true,
			other: func(t *testing.T, s *Service, store *storage.Store, agent string) {
				seedResumeSession(t, s, store, 2, agent, "reviewer", exampleConversation, "idle", "", last.Add(2*time.Hour))
			}},
		{name: "role removed from the policy", cause: "rule", at: inside, noRole: true, want: contract.CodeNotMember},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, store, base := joinStore(t)
			id := seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, "retired", c.cause, retired)
			if c.other != nil {
				c.other(t, s, store, base.AgentID)
			}
			credentials := s.deps.Credentials.(*fakeCredentials)
			credentials.BaseRevokedFunc = func(_ *storage.Tx, agent string) (bool, error) {
				return c.revoked && agent == base.AgentID, nil
			}
			if c.noRole {
				policies := s.deps.Policies.(*fakePolicies)
				role := policies.RoleFunc
				policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
					entry, ok, err := role(tx, project, name)
					return entry, ok && name != "worker", err
				}
			}
			check := func(surface string, err error) {
				t.Helper()
				switch c.want {
				case contract.CodeNotMember:
					requireSessionRetired(t, err, "worker", c.fresh)
				case contract.CodeUnauthenticated:
					if r := requireRefusal(t, err, c.want, true); r.Header.Get("WWW-Authenticate") != "Bearer" || r.Data != nil || r.Command != "" {
						t.Fatalf("%s: recovery refusal = %#v", surface, r)
					}
				default:
					requireRefusal(t, err, c.want, true)
				}
			}
			// Any session-authenticated call, read-only: nothing is written.
			mustView(t, store, func(tx *storage.Tx) error {
				_, wrote, err := s.Authorize(tx, id, c.at, FirstAdmission)
				if wrote {
					t.Error("judging a retired session wrote")
				}
				check("call", err)
				return nil
			})
			// The join redeems under the same decision, in its own transaction.
			swaps := 0
			credentials.ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
				swaps++
				return exampleID('c', 11), nil
			}
			result, err := callMembership(t, store, continuityPrincipal(base, id), c.at, s.join, continuityJoin(exampleConversation))
			if c.want != contract.CodeSessionExpired {
				check("join", err)
				mustView(t, store, func(tx *storage.Tx) error {
					if r := readSession(t, s, tx, id); swaps != 0 || r.State != "retired" || r.Incarnation != 1 || r.Retirement == nil || r.Retirement.Cause != c.cause {
						t.Fatalf("refused join changed the session: %#v, swaps %d", r, swaps)
					}
					return nil
				})
				return
			}
			if err != nil {
				t.Fatalf("resume join: %v", err)
			}
			view := result.Data.(joinData).Session
			if view == nil || view.ID != id || view.State != "idle" || view.Incarnation != 2 || view.Retirement != nil || view.RetireDeadline != nil ||
				view.Project != exampleProject || view.Role != "worker" || swaps != 1 || result.Data.(joinData).Expiry == nil {
				t.Fatalf("resumed session = %#v, swaps %d", view, swaps)
			}
		})
	}
}

// Risk: acknowledgement continuity admits what the join refuses (analyze F7,
// quickstart row 11b). A deliberately retired session, a rule-retired one past
// the window and one whose slot is taken get the join's refusal through the
// shared decision, and nothing is rotated or acknowledged.
func TestAcknowledgeContinuityFollowsResumeDecision(t *testing.T) {
	retired := exampleTime.Add(time.Hour)
	inside := retired.Add(time.Hour)
	for _, c := range []struct {
		name, state, cause string
		at                 time.Time
		slotTaken          bool
		refused            bool
	}{
		{name: "deliberately retired", state: "retired", cause: "deliberate", at: inside, refused: true},
		{name: "rule-retired past the window", state: "retired", cause: "rule", at: retired.Add(ResumeWindow + time.Second), refused: true},
		{name: "rule-retired, slot taken", state: "retired", cause: "rule", at: inside, slotTaken: true, refused: true},
		{name: "rule-retired inside the window", state: "retired", cause: "rule", at: inside},
		{name: "away", state: "away", at: inside},
		{name: "gone", state: "gone", at: inside},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, store, base := joinStore(t)
			refuseRotation(t, s)
			id := seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, c.state, c.cause, retired)
			if c.slotTaken {
				seedResumeSession(t, s, store, 2, exampleID('a', 77), "worker", "example-other-conversation", "idle", "", inside.Add(24*time.Hour))
			}
			intent := intentRecord{ConversationRef: exampleConversation, Principal: intentPrincipal{Agent: base.AgentID, Base: base.CredentialID},
				Scope: &core.IntentScope{Project: exampleProject, Role: "worker"}, Session: &id}
			err := runUpdate(store, c.at, func(tx *storage.Tx) error {
				session := readSession(t, s, tx, id)
				_, err := s.acknowledgeContinuity(&op.Call{Tx: tx, Now: c.at, Principal: base}, intent, session, exampleJoinHash)
				return err
			})
			if c.refused {
				requireSessionRetired(t, err, "worker", false)
			} else if err != nil {
				t.Fatalf("acknowledgement continuity: %v", err)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, id)
				_, acknowledged, err := s.loadAcknowledgement(tx, id, projectScope)
				if err != nil || acknowledged == c.refused || r.State != c.state || r.Incarnation != 1 {
					t.Fatalf("after acknowledgement: acknowledged %t, session %#v, %v", acknowledged, r, err)
				}
				return nil
			})
		})
	}
}

// Risk: two sessions come to share one conversation (WP04 review, round 2).
// While another role holds the conversation away, an older gone session's own
// bearer does not rejoin it and a base bearer opens no join there; neither
// session rotates. Once the holder is gone too, the older session rejoins.
func TestContinuityRefusedWhileAnotherRoleHoldsConversationAway(t *testing.T) {
	s, store, base := joinStore(t)
	refuseRotation(t, s)
	lapsed := exampleTime.Add(time.Hour)
	older := seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, "gone", "", lapsed)
	holder := seedResumeSession(t, s, store, 2, base.AgentID, "reviewer", exampleConversation, "away", "", lapsed)
	at := lapsed.Add(time.Hour)
	unchanged := func() {
		t.Helper()
		mustView(t, store, func(tx *storage.Tx) error {
			a, b := readSession(t, s, tx, older), readSession(t, s, tx, holder)
			intents, err := s.conversationIntents(tx, base.AgentID, exampleConversation)
			if err != nil || len(intents) != 0 || a.State != "gone" || a.Incarnation != 1 || b.State != "away" || b.Incarnation != 1 {
				t.Fatalf("refused join changed state: %#v, %#v, intents %d, %v", a, b, len(intents), err)
			}
			return nil
		})
	}
	_, err := callMembership(t, store, continuityPrincipal(base, older), at, s.join, continuityJoin(exampleConversation))
	if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Command != "" {
		t.Fatalf("command = %q", r.Command)
	}
	unchanged()
	fresh := joinRequest("lead")
	fresh["bearer_sha256"] = exampleOtherHash
	_, err = callMembership(t, store, base, at, s.join, fresh)
	if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Command != "" {
		t.Fatalf("command = %q", r.Command)
	}
	unchanged()

	// Past the holder's held_until it is effectively gone and no longer blocks.
	s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		return exampleID('c', 11), nil
	}
	result, err := callMembership(t, store, continuityPrincipal(base, older), lapsed.Add(AwayHold+time.Second), s.join, continuityJoin(exampleConversation))
	if err != nil {
		t.Fatalf("rejoin beside a gone holder: %v", err)
	}
	if view := result.Data.(joinData).Session; view == nil || view.ID != older || view.Incarnation != 2 {
		t.Fatalf("rejoined session = %s", fmt.Sprint(view))
	}
}

// Risk (WP05 seam): a session resumed from away through session join skips the
// ordinary return, so its leased work's inactivity clock stays stopped and its
// holds unreleased. The join runs the same return (comeBack): HoldReturn and
// SessionBack once each, returned_at set, on top of the rotation and the bump.
func TestJoinFromAwayRunsTheOrdinaryReturn(t *testing.T) {
	s, store, base := joinStore(t)
	rec := &awayRecorder{fakeHolds: s.deps.Holds.(*fakeHolds)}
	s.deps.Holds, s.deps.LeadHook = rec, awayLeadHook{rec}
	s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		return exampleID('c', 11), nil
	}
	lapsed := exampleTime.Add(time.Hour)
	id := seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, "away", "", lapsed)
	at := lapsed.Add(time.Hour)
	if _, err := callMembership(t, store, continuityPrincipal(base, id), at, s.join, continuityJoin(exampleConversation)); err != nil {
		t.Fatal(err)
	}
	stamp := contract.FormatTime(at)
	wantCalls(t, rec, "hold_return "+id+" @"+stamp, "session_back(idle) "+id+" @"+stamp)
	mustView(t, store, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		if r.State != "idle" || r.Incarnation != 2 || r.AwaySince != nil || r.ReturnedAt == nil || *r.ReturnedAt != stamp {
			t.Fatalf("resumed session = %#v, returned_at %v", r, r.ReturnedAt)
		}
		return nil
	})
}
