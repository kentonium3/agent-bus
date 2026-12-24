package membership

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const restartSeatID = "desk"

var restartProof = strings.Repeat("A", 43)

// seatStartFixture is a vacant terminal seat "desk" that records
// exampleConversation, with the one session it launched: a worker of a
// claude_code agent on the seat's machine, in the given state dated at, and
// its joined launch intent.
type seatStartFixture struct {
	t       *testing.T
	s       *Service
	store   *storage.Store
	base    op.Principal
	session string
	// The agents a revoked-base fresh refusal must name, in order.
	replaced []string
}

func restartSeat(t *testing.T, state, cause string, at time.Time) *seatStartFixture {
	t.Helper()
	s, store, base := joinStore(t)
	s.deps.ClearReadiness = func(*storage.Tx, string) error { return nil }
	base = op.Principal{Kind: op.Base, CredentialID: exampleID('c', 5)}
	f := &seatStartFixture{t: t, s: s, store: store}
	base.AgentID = f.register(5, "example", "claude_code")
	f.base = base
	// A retired session is stored with a cause; forgetRetirement removes it.
	f.session = seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, state, cmp.Or(cause, "rule"), at)
	seat, conversation, workspace, launch := restartSeatID, exampleConversation, "/example/workspace", exampleID('l', 1)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, f.session)
		r.Seat = &seat
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		if err := s.saveSeat(tx, seatRecord{RecordMeta: storage.RecordMeta{ID: seat}, State: "vacant", ConversationRef: &conversation,
			seatConfiguration: seatConfiguration{Project: exampleProject, Role: "worker", Machine: "example", Backend: "terminal", Provider: "claude_code", Workspace: &workspace}}); err != nil {
			return err
		}
		return s.saveIntent(tx, &intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 7)}, State: intentJoined,
			Principal: intentPrincipal{Agent: base.AgentID, Base: base.CredentialID}, ConversationRef: conversation,
			Hat: s.deps.Hat, Origin: s.deps.Origin, Scope: &core.IntentScope{Project: exampleProject, Role: "worker"},
			Choices: []intentChoice{}, Deadline: contract.FormatTime(exampleTime), LaunchID: &launch, BearerSHA256: exampleJoinHash, Session: &f.session})
	})
	return f
}

func (f *seatStartFixture) start(mode string, at time.Time) (seatStartResult, error) {
	f.t.Helper()
	digest := sha256.Sum256([]byte(restartProof))
	result, err := callMembership(f.t, f.store, seatOperator, at, f.s.startSeat,
		map[string]any{"seat": restartSeatID, "mode": mode, "launch_proof_sha256": hex.EncodeToString(digest[:])})
	if err != nil {
		return seatStartResult{}, err
	}
	return result.Data.(seatStartResult), nil
}

func (f *seatStartFixture) seat() (r seatRecord) {
	f.t.Helper()
	mustView(f.t, f.store, func(tx *storage.Tx) (err error) {
		r, err = f.s.seat(tx, restartSeatID)
		return err
	})
	return r
}

// forgetRetirement leaves the session retired with no recorded retirement:
// its history is unknown. No write produces such a record today, so it is
// stored raw, as an older store could hold it.
func (f *seatStartFixture) forgetRetirement() {
	f.t.Helper()
	mustUpdate(f.t, f.store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(f.t, f.s, tx, f.session)
		r.Retirement = nil
		raw, err := json.Marshal(r)
		return cmp.Or(err, f.s.owned.In(tx).Put("sessions", []any{r.ID}, raw))
	})
}

func (f *seatStartFixture) revoke(agents ...string) {
	f.s.deps.Credentials.(*fakeCredentials).BaseRevokedFunc = func(_ *storage.Tx, agent string) (bool, error) {
		for _, revoked := range agents {
			if agent == revoked {
				return true, nil
			}
		}
		return false, nil
	}
}

// register adds another agent, as identity register does.
func (f *seatStartFixture) register(n int, machine, provider string) (id string) {
	f.t.Helper()
	mustUpdate(f.t, f.store, exampleTime, func(tx *storage.Tx) (err error) {
		id, err = f.s.CreateAgent(tx, core.AgentSpec{BaseID: exampleID('c', n), Machine: machine, Provider: provider, Model: "example"})
		return err
	})
	return id
}

// requireVacant fails if a refused start reserved a launch or touched the
// seat's conversation.
func (f *seatStartFixture) requireVacant() {
	f.t.Helper()
	if r := f.seat(); r.State != "vacant" || r.Reservation != nil || r.ConversationRef == nil || *r.ConversationRef != exampleConversation {
		f.t.Fatalf("a refused start changed the seat: %+v", r)
	}
}

const restartStartCommand = "agent-bus start --seat " + restartSeatID

// Risk guarded (FR-002, FR-003, C-001, D121): the client has to recompute the
// resume window because the server does not say how a seat comes back; a
// refusal of the resume decision inside the window is turned into fresh and a
// resumable conversation is discarded; a revoked identity is resumed, or left
// at a dead end with no recovery step; or a seat's first start changes its
// reply. Each subtest is named after its entry-restart case, where it has one.
func TestSeatStartDisposition(t *testing.T) {
	retired := exampleTime.Add(time.Hour)
	enrol := core.EnrolCommand(exampleConversation, exampleProject, "worker")
	for _, c := range []struct {
		name, state, cause string
		at                 time.Duration // the start, after the session's date
		setup              func(f *seatStartFixture)
		code               contract.Code // empty: the start is ok with disposition resume
		data               map[string]any
		command            string
	}{
		{name: "away", state: "idle", at: time.Hour},
		{name: "gone", state: "gone", at: time.Hour},
		{name: "within-window", state: "retired", cause: "rule", at: 6 * 24 * time.Hour},
		{name: "past-window", state: "retired", cause: "rule", at: 8 * 24 * time.Hour, code: contract.CodeNotMember,
			data: map[string]any{"reason": "session_retired", "disposition": "fresh"}, command: restartStartCommand},
		{name: "removed", state: "retired", cause: "deliberate", at: time.Hour, code: contract.CodeNotMember,
			data: map[string]any{"reason": "session_retired", "disposition": "fresh"}, command: restartStartCommand},
		// Fresh needs positive evidence. A retired session with no recorded
		// retirement keeps the resume decision's refusal, with no disposition,
		// so its conversation is never replaced on a guess.
		{name: "removed-unknown-history", state: "retired", at: 8 * 24 * time.Hour, code: contract.CodeNotMember,
			setup: (*seatStartFixture).forgetRetirement,
			data:  map[string]any{"reason": "session_retired"}, command: enrol},
		{name: "revoked", state: "retired", cause: "rule", at: time.Hour, code: contract.CodeUnauthenticated,
			setup: func(f *seatStartFixture) {
				// An agent on another machine or provider replaces nothing, and
				// neither does one that is itself revoked.
				// (The join fixture's codex agent is on this machine too.)
				f.register(2, "other-machine", "claude_code")
				f.revoke(f.base.AgentID, f.register(4, "example", "claude_code"))
			},
			data: map[string]any{"disposition": "recover"}, command: identityIssueCommand},
		{name: "revoked, session gone", state: "gone", at: time.Hour, code: contract.CodeUnauthenticated,
			setup: func(f *seatStartFixture) { f.revoke(f.base.AgentID) },
			data:  map[string]any{"disposition": "recover"}, command: identityIssueCommand},
		// T014: identity register made a new agent for the seat's machine and
		// provider, after the revocation as a recovery does, so the next start
		// is fresh, not a refusal to recover. The reply names that agent: the
		// client starts fresh only if it is the launch account's own
		// (post-merge review, finding 1).
		{name: "revoked, registered again", state: "retired", cause: "rule", at: time.Hour, code: contract.CodeNotMember,
			setup: func(f *seatStartFixture) {
				f.revoke(f.base.AgentID)
				f.replaced = []string{f.register(2, "example", "claude_code")}
			},
			data: map[string]any{"reason": "session_retired", "disposition": "fresh"}, command: restartStartCommand},
		// Every unrevoked agent of the seat's machine and provider is named,
		// in id order, and never one that is revoked or elsewhere. The server
		// cannot tell which of them the launch account holds.
		{name: "revoked, every candidate replacement is named", state: "retired", cause: "rule", at: time.Hour, code: contract.CodeNotMember,
			setup: func(f *seatStartFixture) {
				f.replaced = []string{f.register(2, "example", "claude_code"), f.register(3, "example", "claude_code")}
				slices.Sort(f.replaced)
				f.register(6, "other-machine", "claude_code")
				f.revoke(f.base.AgentID, f.register(4, "example", "claude_code"))
			},
			data: map[string]any{"reason": "session_retired", "disposition": "fresh"}, command: restartStartCommand},
		// The resume decision's refusals inside the window keep their own code,
		// data and next step, and carry no disposition.
		{name: "competing holder in the window", state: "retired", cause: "rule", at: time.Hour, code: contract.CodeNotMember,
			setup: func(f *seatStartFixture) {
				seedResumeSession(f.t, f.s, f.store, 2, f.base.AgentID, "reviewer", exampleConversation, "away", "", retired)
			},
			data: map[string]any{"reason": "session_retired", "fresh_conversation": true}, command: enrol},
		{name: "retired-resume-slot-taken", state: "retired", cause: "rule", at: time.Hour, code: contract.CodeNotMember,
			setup: func(f *seatStartFixture) {
				seedResumeSession(f.t, f.s, f.store, 2, exampleID('a', 77), "worker", "example-other-conversation", "idle", "", retired.Add(30*24*time.Hour))
			},
			data: map[string]any{"reason": "session_retired"}, command: enrol},
		{name: "role at capacity in the window", state: "retired", cause: "rule", at: time.Hour, code: contract.CodeNotMember,
			setup: func(f *seatStartFixture) {
				policies := f.s.deps.Policies.(*fakePolicies)
				role := policies.RoleFunc
				policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
					entry, ok, err := role(tx, project, name)
					entry.Limit = 2
					return entry, ok, err
				}
				for n, state := range []string{"idle", "gone"} {
					seedResumeSession(f.t, f.s, f.store, 2+n, exampleID('a', 77+n), "worker", "example-other-conversation", state, "", retired.Add(30*24*time.Hour))
				}
			},
			data: map[string]any{"reason": "session_retired"}, command: enrol},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := restartSeat(t, c.state, c.cause, retired)
			if c.setup != nil {
				c.setup(f)
			}
			result, err := f.start("resume", retired.Add(c.at))
			if c.code == "" {
				if err != nil || result.Disposition != "resume" || result.Launch == nil || result.Launch.Mode != "resume" || result.Launch.Conversation != exampleConversation {
					t.Fatalf("start resume = %+v, %v; want ok with disposition resume on the recorded conversation", result, err)
				}
				mustView(t, f.store, func(tx *storage.Tx) error {
					// Due transitions are applied before the decision: the lapsed lease is away.
					if got := readSession(t, f.s, tx, f.session); got.Incarnation != 1 || c.name == "away" && got.State != "away" {
						t.Fatalf("the start changed the session: %+v", got)
					}
					return nil
				})
				return
			}
			r := requireRefusal(t, err, c.code, true)
			want := maps.Clone(c.data)
			if f.replaced != nil {
				want["replacement_agents"] = f.replaced
			}
			if !reflect.DeepEqual(r.Data, want) || r.Command != c.command {
				t.Fatalf("refusal data = %#v, command = %q; want %#v and %q", r.Data, r.Command, want, c.command)
			}
			if c.code == contract.CodeUnauthenticated && r.Header.Get("WWW-Authenticate") != "Bearer" {
				t.Fatalf("the recovery refusal lacks its challenge: %#v", r.Header)
			}
			f.requireVacant()
			mustView(t, f.store, func(tx *storage.Tx) error {
				if got := readSession(t, f.s, tx, f.session); got.State != c.state || got.Incarnation != 1 || c.cause != "" && got.Retirement.Cause != c.cause {
					t.Fatalf("a refused start changed the session: %+v", got)
				}
				return nil
			})
		})
	}
}

// Risk guarded (lead ruling m-0ct43ayhorcqolm68cb4yyb640, D121): a seat's
// first start gains a disposition and every pinned ok reply changes; or the
// new launch that follows a fresh decision does not say fresh.
func TestSeatStartNewDisposition(t *testing.T) {
	retired := exampleTime.Add(time.Hour)
	f := restartSeat(t, "retired", "rule", retired)
	workspace := "/example/workspace"
	mustUpdate(t, f.store, exampleTime, func(tx *storage.Tx) error {
		return f.s.saveSeat(tx, seatRecord{RecordMeta: storage.RecordMeta{ID: "first"}, State: "vacant",
			seatConfiguration: seatConfiguration{Project: exampleProject, Role: "reviewer", Machine: "example", Backend: "terminal", Provider: "claude_code", Workspace: &workspace}})
	})
	digest := sha256.Sum256([]byte(restartProof))
	at := retired.Add(8 * 24 * time.Hour)
	first, err := callMembership(t, f.store, seatOperator, at, f.s.startSeat,
		map[string]any{"seat": "first", "mode": "new", "launch_proof_sha256": hex.EncodeToString(digest[:])})
	if err != nil || first.Data.(seatStartResult).Disposition != "" {
		t.Fatalf("first start = %+v, %v; want ok with no disposition", first.Data, err)
	}
	// The fresh decision: the resume is refused fresh, the fenced configure
	// records a new conversation and the new start says fresh.
	if _, err := f.start("resume", at); err == nil {
		t.Fatal("a session past its window resumed")
	}
	body := seatBody(restartSeatID, map[string]any{"role": "worker", "conversation_ref": "example-fresh-conversation", "expected_conversation": exampleConversation})
	if _, err := callMembership(t, f.store, seatOperator, at, f.s.configureSeat, body); err != nil {
		t.Fatalf("fenced configure: %v", err)
	}
	result, err := f.start("new", at)
	if err != nil || result.Disposition != "fresh" || result.Launch.Conversation != "example-fresh-conversation" || result.Launch.Mode != "new" {
		t.Fatalf("new start after the fresh decision = %+v, %v", result, err)
	}
	mustView(t, f.store, func(tx *storage.Tx) error {
		if old := readSession(t, f.s, tx, f.session); old.State != "retired" || old.Incarnation != 1 {
			t.Fatalf("the old identity changed: %+v", old)
		}
		return nil
	})
}
