package membership

import (
	"crypto/sha256"
	"fmt"
	"strings"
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
	// Parsed by cli TestReturnedCommandsParse (the session_retired row).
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
		{name: "conversation held away in another role", cause: "rule", at: inside, want: contract.CodeNotMember, fresh: true,
			other: func(t *testing.T, s *Service, store *storage.Store, agent string) {
				seedResumeSession(t, s, store, 2, agent, "reviewer", exampleConversation, "away", "", retired)
			}},
		// A gone session holds the conversation only against a fresh join into
		// its own scope, so it does not stop a resume (holder rule).
		{name: "gone session in another role", cause: "rule", at: inside, want: contract.CodeSessionExpired,
			other: func(t *testing.T, s *Service, store *storage.Store, agent string) {
				seedResumeSession(t, s, store, 2, agent, "reviewer", exampleConversation, "gone", "", retired)
			}},
		// Codex r1 finding 2: the last slot's holder is past its retirement
		// deadline and unswept. Judged at the admission time it holds no slot.
		{name: "slot holder due to retire, unswept", cause: "rule", at: inside, want: contract.CodeSessionExpired,
			other: func(t *testing.T, s *Service, store *storage.Store, _ string) {
				seedResumeSession(t, s, store, 2, exampleID('a', 77), "worker", "example-other-conversation", "gone", "", retired.Add(-8*24*time.Hour))
			}},
		// Codex r2 finding 1: a gone successor in the same scope blocks only a
		// fresh join, so with a free slot it does not stop the resume.
		{name: "gone successor in the same scope, slot free", cause: "rule", at: inside, want: contract.CodeSessionExpired,
			other: func(t *testing.T, s *Service, store *storage.Store, agent string) {
				seedResumeSession(t, s, store, 2, agent, "worker", exampleConversation, "gone", "", retired)
				policies := s.deps.Policies.(*fakePolicies)
				role := policies.RoleFunc
				policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
					entry, ok, err := role(tx, project, name)
					entry.Limit = 2
					return entry, ok, err
				}
			}},
		// renata r1 finding 1: a newer session in the same scope replaced the
		// conversation index entry and left. The resume re-takes the entry.
		{name: "index entry replaced by a session that left", cause: "rule", at: inside, want: contract.CodeSessionExpired,
			other: func(t *testing.T, s *Service, store *storage.Store, agent string) {
				seedResumeSession(t, s, store, 2, agent, "worker", exampleConversation, "left", "", retired)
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
			// The resumed session holds its conversation again: a fresh
			// base-bearer join there is refused with the leave command
			// (parsed by cli TestReturnedCommandsParse, the live-holder row).
			fresh := joinRequest("lead")
			fresh["bearer_sha256"] = exampleJoinHash
			_, err = callMembership(t, store, base, c.at, s.join, fresh)
			if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Command != "agent-bus session leave --conversation "+exampleConversation {
				t.Fatalf("fresh join beside the resumed session: command %q", r.Command)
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
		holder             string // another role's session on the conversation, in this state
	}{
		// Codex r1 finding 1: the acknowledgement must not accept a gone or
		// away session while another role holds its conversation.
		{name: "gone, conversation held away", state: "gone", at: inside, holder: "away"},
		{name: "away, conversation held live", state: "away", at: inside, holder: "idle"},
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
			var holder string
			if c.holder != "" {
				holder = seedResumeSession(t, s, store, 3, base.AgentID, "reviewer", exampleConversation, c.holder, "", inside.Add(-time.Minute))
				if c.holder == "idle" {
					holder = seedResumeSession(t, s, store, 3, base.AgentID, "reviewer", exampleConversation, c.holder, "", inside.Add(time.Hour))
				}
			}
			intent := intentRecord{ConversationRef: exampleConversation, Principal: intentPrincipal{Agent: base.AgentID, Base: base.CredentialID},
				Scope: &core.IntentScope{Project: exampleProject, Role: "worker"}, Session: &id}
			err := runUpdate(store, c.at, func(tx *storage.Tx) error {
				session := readSession(t, s, tx, id)
				_, err := s.acknowledgeContinuity(&op.Call{Tx: tx, Now: c.at, Principal: base}, intent, session, exampleJoinHash)
				return err
			})
			switch {
			case holder != "":
				requireRefusal(t, err, contract.CodeStateConflict, false)
			case c.refused:
				requireSessionRetired(t, err, "worker", false)
			case err != nil:
				t.Fatalf("acknowledgement continuity: %v", err)
			}
			refused := c.refused || holder != ""
			mustView(t, store, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, id)
				_, acknowledged, err := s.loadAcknowledgement(tx, id, projectScope)
				if err != nil || acknowledged == refused || r.State != c.state || r.Incarnation != 1 {
					t.Fatalf("after acknowledgement: acknowledged %t, session %#v, %v", acknowledged, r, err)
				}
				// refuseRotation fails the test if either credential changed.
				if holder != "" {
					if h := readSession(t, s, tx, holder); h.State != c.holder || h.Incarnation != 1 {
						t.Fatalf("the holder changed: %#v", h)
					}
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

// Risk (Codex r1 blocker): the seated launch join is dispatched before the
// join's own holder check, so an older gone seated session rotates while
// another role holds its conversation, and both keep authority. The shared
// resume decision refuses first for every entry point: the launch join gets
// the holder refusal before any launch state is read, and neither session's
// incarnation or credential changes.
func TestSeatedLaunchJoinRefusedWhileAnotherRoleHoldsConversation(t *testing.T) {
	for _, c := range []struct{ holder, command string }{
		{"away", ""},
		{"idle", "agent-bus session leave --conversation " + exampleConversation},
	} {
		t.Run(c.holder, func(t *testing.T) {
			s, store, base := joinStore(t)
			refuseRotation(t, s)
			lapsed := exampleTime.Add(time.Hour)
			at := lapsed.Add(AwayHold + time.Hour)
			older := seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, "gone", "", lapsed)
			deadline := at.Add(-time.Minute)
			if c.holder == "idle" {
				deadline = at.Add(time.Hour)
			}
			holder := seedResumeSession(t, s, store, 2, base.AgentID, "reviewer", exampleConversation, c.holder, "", deadline)
			// A valid resume launch for the older session's seat: without the
			// holder, this join reaches rejoin and rotates.
			seat, proof, conversation, workspace := "example-seat", strings.Repeat("A", 43), exampleConversation, "/example/workspace"
			launch := exampleID('l', 1)
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, older)
				r.Seat = &seat
				if err := s.saveSession(tx, &r); err != nil {
					return err
				}
				agent, _, err := loadMembershipRecord[agentRecord](s, tx, "agents", base.AgentID)
				if err != nil {
					return err
				}
				if err := s.saveSeat(tx, seatRecord{RecordMeta: storage.RecordMeta{ID: seat}, State: "starting", ConversationRef: &conversation,
					seatConfiguration: seatConfiguration{Project: exampleProject, Role: "worker", Machine: agent.Machine, Backend: "terminal", Provider: agent.Provider, Workspace: &workspace},
					Reservation: &seatLaunch{seatLaunchView: seatLaunchView{ID: launch, Conversation: conversation, Mode: "resume",
						ReservedAt: contract.FormatTime(exampleTime), Deadline: contract.FormatTime(at.Add(time.Hour)), Dispatch: "completed", Process: "alive"},
						Launcher: exampleID('c', 9), Proof: fmt.Sprintf("%x", sha256.Sum256([]byte(proof)))}}); err != nil {
					return err
				}
				return s.saveIntent(tx, &intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 7)}, State: intentJoined,
					Principal: intentPrincipal{Agent: base.AgentID, Base: base.CredentialID}, ConversationRef: conversation,
					Hat: s.deps.Hat, Origin: s.deps.Origin, Scope: &core.IntentScope{Project: exampleProject, Role: "worker"},
					Choices: []intentChoice{}, Deadline: contract.FormatTime(exampleTime), LaunchID: &launch, BearerSHA256: exampleJoinHash, Session: &older})
			})
			body := continuityJoin(conversation)
			body["launch_id"], body["launch_proof"] = launch, proof
			_, err := callMembership(t, store, continuityPrincipal(base, older), at, s.join, body)
			if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Command != c.command || r.Data != nil {
				t.Fatalf("launch join refusal = %#v", r)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				a, b := readSession(t, s, tx, older), readSession(t, s, tx, holder)
				if a.State != "gone" || a.Incarnation != 1 || b.State != c.holder || b.Incarnation != 1 {
					t.Fatalf("refused launch join changed a session: %#v, %#v", a, b)
				}
				return nil
			})
		})
	}
}

// Risk (Codex r2 finding 1): the mint guard cannot see a gone holder in the
// intent's own scope, so a fresh intent is redeemed into a conversation that
// only that holder's bearer may bring back. The redemption passes its
// destination scope: a gone holder there refuses it, one in another scope
// does not.
func TestRedemptionRefusedByGoneHolderInItsOwnScope(t *testing.T) {
	for _, c := range []struct {
		holder  string
		refused bool
	}{{"worker", true}, {"reviewer", false}} {
		t.Run(c.holder, func(t *testing.T) {
			s, store, base := joinStore(t)
			enableMint(s)
			s.deps.LeadHook = &fakeLeadHook{LeadArrivedFunc: func(*storage.Tx, string, string, time.Time) error { return nil }}
			pending, _ := mustJoin(t, s, store, base, 1, joinRequest("worker"))
			holder := seedResumeSession(t, s, store, 2, base.AgentID, c.holder, exampleConversation, "gone", "", exampleTime)
			result, err := callMembership(t, store, base, exampleTime.Add(4*time.Second), s.acknowledge, ackRequest(pending.Intent.ID))
			if c.refused {
				if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Command != "" {
					t.Fatalf("command = %q", r.Command)
				}
			} else if err != nil || result.Code != contract.CodeOK {
				t.Fatalf("redemption beside a gone holder in another scope = %#v, %v", result, err)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				records, err := s.sessions(tx, func(sessionRecord) bool { return true })
				if h := readSession(t, s, tx, holder); err != nil || h.State != "gone" || h.Incarnation != 1 || (len(records) == 1) != c.refused {
					t.Fatalf("holder %#v, sessions %d, %v", h, len(records), err)
				}
				return nil
			})
		})
	}
}

// displacedSuccessor builds the state the conversation index cannot describe
// (Codex r3 part B): with two worker slots, a rule-retired session resumes
// beside its gone successor in the same scope and takes over the one index
// entry the two share. It returns both ids and the resumed session's lease end.
func displacedSuccessor(t *testing.T, s *Service, store *storage.Store, base op.Principal) (resumed, successor string, lease time.Time) {
	t.Helper()
	retired := exampleTime.Add(time.Hour)
	policies := s.deps.Policies.(*fakePolicies)
	role := policies.RoleFunc
	policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
		entry, ok, err := role(tx, project, name)
		entry.Limit = 2
		return entry, ok, err
	}
	n := 10
	s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		n++
		return exampleID('c', n), nil
	}
	resumed = seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, "retired", "rule", retired)
	successor = seedResumeSession(t, s, store, 2, base.AgentID, "worker", exampleConversation, "gone", "", retired)
	result, err := callMembership(t, store, continuityPrincipal(base, resumed), retired.Add(time.Hour), s.join, continuityJoin(exampleConversation))
	if err != nil {
		t.Fatalf("resume beside the gone successor: %v", err)
	}
	lease, err = contract.ParseTime(result.Data.(joinData).Session.LeaseDeadline)
	if err != nil {
		t.Fatal(err)
	}
	return resumed, successor, lease
}

func liveSessions(t *testing.T, s *Service, store *storage.Store) (n int) {
	t.Helper()
	mustView(t, store, func(tx *storage.Tx) error {
		records, err := s.sessions(tx, func(r sessionRecord) bool { return r.live() })
		n = len(records)
		return err
	})
	return n
}

// Risk (Codex r3 part B, wrong holder): the holder rule reads the conversation
// index, which keeps one session per scope, so a session whose entry another
// displaced is invisible. After the displaced successor rejoins with its own
// bearer, a fresh join into another role and its redemption mint a second live
// session on the conversation.
// The rule judges every session of the agent on the conversation, so the join
// and the mint guard both see the live successor.
func TestHolderRuleSeesSessionDisplacedFromTheIndex(t *testing.T) {
	leave := fmt.Sprintf(leaveCommand, exampleConversation)
	for _, c := range []struct {
		name   string
		redeem bool // the fresh intent exists before the successor rejoins
	}{{"fresh join", false}, {"mint guard", true}} {
		t.Run(c.name, func(t *testing.T) {
			s, store, base := joinStore(t)
			enableMint(s)
			s.deps.LeadHook = &fakeLeadHook{LeadArrivedFunc: func(*storage.Tx, string, string, time.Time) error { return nil }}
			resumed, successor, lease := displacedSuccessor(t, s, store, base)
			at := lease.Add(AwayHold + time.Second)
			mustUpdate(t, store, at, func(tx *storage.Tx) error { return lapseToGone(tx, s, resumed, lease) })
			fresh := joinRequest("reviewer")
			fresh["bearer_sha256"] = exampleOtherHash
			var pending joinData
			if c.redeem {
				// Both sessions are gone in another scope: the intent opens.
				result, err := callMembership(t, store, base, at, s.join, fresh)
				if err != nil {
					t.Fatalf("fresh join beside gone sessions in another scope: %v", err)
				}
				pending = result.Data.(joinData)
			}
			result, err := callMembership(t, store, continuityPrincipal(base, successor), at.Add(time.Second), s.join, continuityJoin(exampleConversation))
			if err != nil || result.Data.(joinData).Session.ID != successor {
				t.Fatalf("the successor's own rejoin = %#v, %v", result.Data, err)
			}
			if c.redeem {
				// The rejoin superseded the open intent, so acknowledge cannot
				// reach the mint guard for it; the guard is asked directly.
				mustView(t, store, func(tx *storage.Tx) error {
					if r, _, err := s.loadIntent(tx, pending.Intent.ID); err != nil || r.State != "superseded" {
						t.Fatalf("open intent after the rejoin = %q, %v", r.State, err)
					}
					err = s.conversationFree(tx, base.AgentID, exampleConversation, &core.IntentScope{Project: exampleProject, Role: "reviewer"}, at.Add(2*time.Second))
					return nil
				})
			} else {
				_, err = callMembership(t, store, base, at.Add(2*time.Second), s.join, fresh)
			}
			if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Command != leave {
				t.Fatalf("command = %q", r.Command)
			}
			if n := liveSessions(t, s, store); n != 1 {
				t.Fatalf("live sessions on the conversation = %d", n)
			}
		})
	}
}

// Risk (Codex r3 part B): a gone session whose index entry a resume displaced
// stops blocking a fresh join into its own scope once the session that
// displaced it is retired, so the conversation it may still bring back is
// taken. The gone clause judges the session itself.
func TestGoneClauseSeesSessionDisplacedFromTheIndex(t *testing.T) {
	s, store, base := joinStore(t)
	resumed, successor, lease := displacedSuccessor(t, s, store, base)
	at := lease.Add(-time.Second)
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, resumed)
		_, err := s.depart(tx, &r, "retired", at)
		return err
	})
	fresh := joinRequest("worker")
	fresh["bearer_sha256"] = exampleOtherHash
	_, err := callMembership(t, store, base, at.Add(time.Second), s.join, fresh)
	if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Command != "" {
		t.Fatalf("command = %q", r.Command)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		if r := readSession(t, s, tx, successor); r.State != "gone" || r.Incarnation != 1 {
			t.Fatalf("successor = %#v", r)
		}
		return nil
	})
}

// Risk (WP09 review, agent-bus#258): a conversation reference that looks like
// an option ("--help" fits the pattern) makes the returned join command show
// help or fail to parse. Such a reference is attached with "=" (parsed by cli
// TestReturnedCommandsParse, the option-like session_expired row).
func TestExpiredCommandOptionLikeConversation(t *testing.T) {
	s, store, base := joinStore(t)
	s.deps.Credentials.(*fakeCredentials).BaseRevokedFunc = func(*storage.Tx, string) (bool, error) { return false, nil }
	retired := exampleTime.Add(time.Hour)
	id := seedResumeSession(t, s, store, 1, base.AgentID, "worker", "--help", "retired", "rule", retired)
	mustView(t, store, func(tx *storage.Tx) error {
		_, _, err := s.Authorize(tx, id, retired.Add(time.Hour), FirstAdmission)
		if r := requireRefusal(t, err, contract.CodeSessionExpired, true); r.Command != "agent-bus session join --conversation=--help" {
			t.Fatalf("command = %q", r.Command)
		}
		return nil
	})
}
