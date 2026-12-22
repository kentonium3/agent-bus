package membership

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// enrolledWorker mints a worker session through join and acknowledgement and
// returns it with its session principal.
func enrolledWorker(t *testing.T, s *Service, store *storage.Store, base op.Principal) (core.SessionView, op.Principal) {
	t.Helper()
	intent, _ := mustJoin(t, s, store, base, 1, joinRequest("worker"))
	enableMint(s)
	view := mustAcknowledge(t, s, store, base, intent.Intent.ID).Data.(map[string]any)["session"].(core.SessionView)
	return view, op.Principal{Kind: op.Session, AgentID: base.AgentID, SessionID: view.ID, CredentialID: exampleID('c', 10)}
}

// publish replaces the published policy seen by every later call.
func publish(s *Service, change func(*core.PolicyView)) {
	policies := s.deps.Policies.(*fakePolicies)
	original := policies.CurrentFunc
	policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
		policy, ok, err := original(tx, project)
		digests := map[string]string{}
		for role, digest := range policy.RoleDigests {
			digests[role] = digest
		}
		policy.RoleDigests = digests
		change(&policy)
		return policy, ok, err
	}
}

// lapse ends the session's current lease.
func lapse(t *testing.T, s *Service, store *storage.Store, id string) {
	t.Helper()
	var lease time.Time
	mustView(t, store, func(tx *storage.Tx) error {
		var err error
		lease, err = contract.ParseTime(readSession(t, s, tx, id).LeaseDeadline)
		return err
	})
	mustUpdate(t, store, lease, func(tx *storage.Tx) error {
		return s.Apply(tx, core.Due{Deadline: lease, Rule: core.RuleSessionLease, Subject: id})
	})
}

func rejoinBody() map[string]any {
	body := joinRequest("worker")
	body["bearer_sha256"] = exampleOtherHash
	return body
}

// rejoin rejoins a gone session with its own bearer.
func rejoin(t *testing.T, s *Service, store *storage.Store, session op.Principal) joinData {
	t.Helper()
	return rejoinAt(t, s, store, session, 90)
}

// rejoinAt is rejoin at the given second.
func rejoinAt(t *testing.T, s *Service, store *storage.Store, session op.Principal, second int) joinData {
	t.Helper()
	s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		return exampleID('c', 11), nil
	}
	got, _ := mustJoin(t, s, store, session, second, rejoinBody())
	return got
}

// member returns one member of a result's wire form, or "" when it is omitted.
func member(t *testing.T, data any, name string) string {
	t.Helper()
	raw, err := json.Marshal(data)
	var members map[string]json.RawMessage
	if err == nil {
		err = json.Unmarshal(raw, &members)
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(members[name])
}

func wire(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func projectAcknowledgement(t *testing.T, s *Service, store *storage.Store, id string) acknowledgementRecord {
	t.Helper()
	var ack acknowledgementRecord
	mustView(t, store, func(tx *storage.Tx) error {
		var err error
		ack, _, err = s.loadAcknowledgement(tx, id, projectScope)
		return err
	})
	return ack
}

// Risk (K-11, AD-4): a continuity rejoin on a stale acknowledgement parks the
// seat in acknowledgement wait, or resumes it by writing the stale
// acknowledgement current, which silently blesses instructions nobody read.
func TestContinuityResumesOnStaleAcknowledgement(t *testing.T) {
	s, store, base := joinStore(t)
	view, session := enrolledWorker(t, s, store, base)
	publish(s, func(p *core.PolicyView) { p.RoleDigests["worker"] = exampleOtherHash })
	mustUpdate(t, store, exampleTime.Add(5*time.Second), func(tx *storage.Tx) error {
		_, err := s.MarkStale(tx, exampleProject, projectScope, digestsByRole(map[string]string{"worker": exampleOtherHash}), tx.Now())
		return err
	})
	lapse(t, s, store, view.ID)
	// Control: the base bearer does not prove continuity.
	refuseMembership(t, store, base, s.join, rejoinBody(), contract.CodeStateConflict, "", false)

	got := rejoin(t, s, store, session)
	if got.Intent.State != intentJoined || got.Session == nil || got.Session.ID != view.ID || got.Session.Incarnation != 2 ||
		got.Policy != nil || len(got.Choices) != 0 {
		t.Fatalf("stale continuity rejoin = %#v, want joined with the session", got)
	}
	if ack := projectAcknowledgement(t, s, store, view.ID); ack.State != "stale" || ack.Digest != exampleJoinHash {
		t.Fatalf("acknowledgement after stale rejoin = %+v, want stale with the old digest", ack)
	}
	// Control: initial enrolment still waits for an acknowledgement.
	enrol := joinRequest("reviewer")
	enrol["conversation_ref"] = "example-second-conversation"
	if fresh, _ := mustJoin(t, s, store, base, 95, enrol); fresh.Intent.State != intentAck || fresh.Session != nil {
		t.Fatalf("initial enrolment = %#v, want awaiting acknowledgement", fresh)
	}
}

// Risk (B2, AD-10, D103): once timers leave the acknowledgement digest, a
// timer-only publish never reaches a live seat (heartbeat) or a rejoined seat
// (continuity), so both keep their old timers indefinitely.
func TestTimerOnlyPublishReachesHeartbeatAndRejoin(t *testing.T) {
	s, store, base := joinStore(t)
	view, session := enrolledWorker(t, s, store, base)
	var timers core.Expiry
	publish(s, func(p *core.PolicyView) {
		p.Expiry.HeartbeatSeconds, p.Expiry.ObservationIntervalSeconds = 9, 11
		timers = p.Expiry
	})

	result, err := callMembership(t, store, session, exampleTime.Add(10*time.Second), s.refresh, map[string]any{"schema_version": 1})
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("refresh = %#v, %v", result, err)
	}
	if got, want := member(t, result.Data, "expiry"), wire(t, timers); got != want || timers.HeartbeatSeconds != 9 {
		t.Fatalf("heartbeat expiry = %s, want the published %s", got, want)
	}

	lapse(t, s, store, view.ID)
	got := rejoin(t, s, store, session)
	if expiry, want := member(t, got, "expiry"), wire(t, timers); got.Session == nil || expiry != want {
		t.Fatalf("rejoin expiry = %s, want the published %s", expiry, want)
	}
	if ack := projectAcknowledgement(t, s, store, view.ID); ack.State != "current" || ack.Digest != exampleJoinHash {
		t.Fatalf("acknowledgement after timer-only publish = %+v, want current", ack)
	}
}

// Risk (K-6, D99): session status hides a stale scope, lists one the session
// never acknowledged or is no longer admitted to, or sends an empty list for a
// current session (the schema requires at least one item).
func TestSessionStatusListsStaleScopes(t *testing.T) {
	s, store, base := joinStore(t)
	s.deps.Policies.(*fakePolicies).ProjectFunc = func(_ *storage.Tx, project string) (bool, error) { return project == exampleProject, nil }
	view, session := enrolledWorker(t, s, store, base)
	programs := fakePrograms{}
	for _, id := range []string{"beta", "alpha", "never", "gone"} {
		programs[id] = ProgramView{ID: id, Projects: []string{exampleProject}, Digest: exampleJoinHash}
	}
	s.SetPrograms(programs)
	mustUpdate(t, store, exampleTime.Add(5*time.Second), func(tx *storage.Tx) error {
		for _, id := range []string{"beta", "alpha", "gone"} {
			if _, err := s.putAcknowledgement(tx, view.ID, programScope(id), exampleJoinHash, tx.Now()); err != nil {
				return err
			}
		}
		return nil
	})
	status := func() string {
		t.Helper()
		var result contract.Result
		mustView(t, store, func(tx *storage.Tx) error {
			tx.SetNow(exampleTime.Add(6 * time.Second))
			var err error
			result, err = s.status(&op.Call{Tx: tx, Now: tx.Now(), Principal: session, Query: map[string]string{"project": exampleProject}})
			return err
		})
		return member(t, result.Data, "stale_acknowledgements")
	}
	inspect := "agent-bus governance inspect --conversation " + exampleConversation
	if got := status(); got != "" {
		t.Fatalf("current session status lists %s, want the member omitted", got)
	}
	programs["gone"] = ProgramView{ID: "gone", Projects: []string{"other-project"}, Digest: exampleOtherHash}
	programs["beta"] = ProgramView{ID: "beta", Projects: []string{exampleProject}, Digest: exampleOtherHash}
	programs["never"] = ProgramView{ID: "never", Projects: []string{exampleProject}, Digest: exampleOtherHash}
	type item struct {
		Scope    string `json:"scope"`
		NextStep string `json:"next_step"`
	}
	beta := item{"program:beta", inspect + " --scope program:beta"}
	if got, want := status(), wire(t, []item{beta}); got != want {
		t.Fatalf("program-only status = %s, want %s", got, want)
	}
	programs["alpha"] = ProgramView{ID: "alpha", Projects: []string{exampleProject}, Digest: exampleOtherHash}
	publish(s, func(p *core.PolicyView) { p.RoleDigests["worker"] = exampleOtherHash })
	want := wire(t, []item{{projectScope, inspect}, {"program:alpha", inspect + " --scope program:alpha"}, beta})
	if got := status(); got != want {
		t.Fatalf("project and program status = %s, want %s", got, want)
	}
}

// replayed answers a committed retry as the API pipeline does
// (internal/api/retry.go): the saved result, through the operation's hook, in
// the write transaction of the retry, 20 seconds in.
func replayed(t *testing.T, s *Service, store *storage.Store, p op.Principal, name string, body map[string]any, saved json.RawMessage) json.RawMessage {
	t.Helper()
	index := slices.IndexFunc(s.Ops(), func(o op.Op) bool { return o.Name == name })
	result := contract.Result{Code: contract.CodeOK, Data: saved}
	if hook := s.Ops()[index].Replay; hook != nil {
		mustUpdate(t, store, replayTime, func(tx *storage.Tx) error {
			var err error
			result, err = hook(&op.Call{Tx: tx, Now: tx.Now(), Principal: p, Body: json.RawMessage(wire(t, body))}, result)
			return err
		})
	}
	return result.Data.(json.RawMessage)
}

var replayTime = exampleTime.Add(20 * time.Second)

// Risk (B2 on retry, D103): a heartbeat or continuity join whose reply was
// lost replays the receipt's old timers, or, for a receipt saved before
// expiry existed, a body the upgraded CLI rejects as response_invalid.
func TestReplayCarriesCurrentExpiry(t *testing.T) {
	s, store, base := joinStore(t)
	view, session := enrolledWorker(t, s, store, base)
	timers := core.Expiry{JoinIntentSeconds: 100, SessionLeaseSeconds: 60, RetirementSeconds: 604800, HeartbeatSeconds: 9}
	publish(s, func(p *core.PolicyView) { p.Expiry = timers })
	old := core.Expiry{JoinIntentSeconds: 100, SessionLeaseSeconds: 60, RetirementSeconds: 604800, HeartbeatSeconds: 1}
	refresh := map[string]any{"schema_version": 1}
	for _, tc := range []struct {
		name, op string
		caller   op.Principal
		body     map[string]any
		saved    map[string]any
	}{
		{"refresh saved before expiry", "session.refresh", session, refresh, map[string]any{"session": view}},
		{"refresh with old timers", "session.refresh", session, refresh, map[string]any{"session": view, "expiry": old}},
		{"continuity join with old timers", "session.join", base, rejoinBody(), map[string]any{"intent": map[string]any{"id": "j-example"},
			"choices": []any{}, "policy": nil, "session": view, "expiry": old}},
	} {
		got := replayed(t, s, store, tc.caller, tc.op, tc.body, json.RawMessage(wire(t, tc.saved)))
		if expiry, want := member(t, got, "expiry"), wire(t, timers); expiry != want {
			t.Errorf("%s: replay expiry = %s, want the current %s", tc.name, expiry, want)
		}
	}
	pending := json.RawMessage(wire(t, map[string]any{"intent": map[string]any{"id": "j-example"}, "choices": []any{}, "policy": nil, "session": nil}))
	if got := replayed(t, s, store, base, "session.join", rejoinBody(), pending); string(got) != string(pending) {
		t.Errorf("replay of a join without a session = %s, want it unchanged", got)
	}
}

// Risk (AD-4, FR-012, B2): a replayed heartbeat or continuity join presents
// lengthened timers without renewing, so the client keeps a long heartbeat
// against a short deadline and lapses; or a replay renews a session that is
// no longer the caller's: a later incarnation, another session, or one that
// has lapsed. The second half is the security case.
func TestReplayRenewsOnlyTheCallersCurrentSession(t *testing.T) {
	refresh := map[string]any{"schema_version": 1}
	lease := 60 * time.Second // joinStore's session lease
	for _, tc := range []struct {
		name, op string
		// arrange changes the store after the receipt was saved and returns the caller.
		arrange func(t *testing.T, s *Service, store *storage.Store, base, session op.Principal, id string) op.Principal
		body    map[string]any
		renews  bool
	}{
		{"refresh by the session at the receipt's incarnation", "session.refresh",
			func(_ *testing.T, _ *Service, _ *storage.Store, _, session op.Principal, _ string) op.Principal {
				return session
			}, refresh, true},
		{"continuity join by the agent's base credential for the same conversation", "session.join",
			func(_ *testing.T, _ *Service, _ *storage.Store, base, _ op.Principal, _ string) op.Principal {
				return base
			}, rejoinBody(), true},
		{"refresh from an old incarnation", "session.refresh",
			func(t *testing.T, s *Service, store *storage.Store, _, session op.Principal, id string) op.Principal {
				lapse(t, s, store, id)
				rejoinAt(t, s, store, session, 15)
				return session
			}, refresh, false},
		{"continuity join from an old incarnation", "session.join",
			func(t *testing.T, s *Service, store *storage.Store, base, session op.Principal, id string) op.Principal {
				lapse(t, s, store, id)
				rejoinAt(t, s, store, session, 15)
				return base
			}, rejoinBody(), false},
		{"refresh by another session", "session.refresh",
			func(_ *testing.T, _ *Service, _ *storage.Store, _, session op.Principal, _ string) op.Principal {
				session.SessionID = exampleID('s', 99)
				return session
			}, refresh, false},
		{"continuity join for another conversation", "session.join",
			func(_ *testing.T, _ *Service, _ *storage.Store, base, _ op.Principal, _ string) op.Principal {
				return base
			},
			map[string]any{"schema_version": 1, "conversation_ref": "example-second-conversation", "bearer_sha256": exampleOtherHash}, false},
		{"continuity join by another agent", "session.join",
			func(_ *testing.T, _ *Service, _ *storage.Store, base, _ op.Principal, _ string) op.Principal {
				base.AgentID = exampleID('a', 99)
				return base
			}, rejoinBody(), false},
		// Review round 1: the first confirmation reads readiness without
		// renewing, so its exact retry must not extend the lease either.
		{"launch-channel confirmation by the session", "session.join",
			func(_ *testing.T, _ *Service, _ *storage.Store, _, session op.Principal, _ string) op.Principal {
				return session
			},
			map[string]any{"schema_version": 1, "channel_confirmation": "fresh"}, false},
		// Review round 1 (security): the join names a bearer that is no longer
		// the session's credential.
		{"continuity join naming a rotated credential", "session.join",
			func(_ *testing.T, _ *Service, _ *storage.Store, base, _ op.Principal, _ string) op.Principal {
				return base
			},
			map[string]any{"schema_version": 1, "conversation_ref": exampleConversation, "bearer_sha256": exampleJoinHash}, false},
		{"refresh of a lapsed session", "session.refresh",
			func(t *testing.T, s *Service, store *storage.Store, _, session op.Principal, id string) op.Principal {
				lapse(t, s, store, id)
				return session
			}, refresh, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, base := joinStore(t)
			view, session := enrolledWorker(t, s, store, base)
			saved := json.RawMessage(wire(t, map[string]any{"session": view}))
			caller := tc.arrange(t, s, store, base, session, view.ID)
			var before sessionRecord
			mustView(t, store, func(tx *storage.Tx) error {
				before = readSession(t, s, tx, view.ID)
				return nil
			})
			got := replayed(t, s, store, caller, tc.op, tc.body, saved)
			mustView(t, store, func(tx *storage.Tx) error {
				after := readSession(t, s, tx, view.ID)
				if !tc.renews {
					if after.LeaseDeadline != before.LeaseDeadline || after.Revision != before.Revision {
						t.Errorf("replay changed the session: deadline %s -> %s, revision %d -> %d",
							before.LeaseDeadline, after.LeaseDeadline, before.Revision, after.Revision)
					}
					if shown := member(t, got, "session"); shown != wire(t, view) {
						t.Errorf("replay session = %s, want the saved %s", shown, wire(t, view))
					}
					return nil
				}
				if want := contract.FormatTime(replayTime.Add(lease)); after.LeaseDeadline != want {
					t.Errorf("stored deadline after replay = %s, want the renewed %s", after.LeaseDeadline, want)
				}
				var shown core.SessionView
				if err := json.Unmarshal([]byte(member(t, got, "session")), &shown); err != nil {
					return err
				}
				if shown.ID != view.ID || shown.LeaseDeadline != after.LeaseDeadline {
					t.Errorf("replay shows session %s with deadline %s, want %s with the actual %s", shown.ID, shown.LeaseDeadline, view.ID, after.LeaseDeadline)
				}
				return nil
			})
		})
	}
}

// Risk (AD-4): a verified replay shows the deadline a renewal would have set
// rather than the later one the session actually holds.
func TestReplayShowsTheActualDeadline(t *testing.T) {
	s, store, base := joinStore(t)
	view, session := enrolledWorker(t, s, store, base)
	held := replayTime.Add(10 * time.Minute)
	mustUpdate(t, store, exampleTime.Add(5*time.Second), func(tx *storage.Tx) error {
		r := readSession(t, s, tx, view.ID)
		old, err := contract.ParseTime(r.LeaseDeadline)
		if err != nil {
			return err
		}
		return s.writeLease(tx, &r, old, held)
	})
	got := replayed(t, s, store, session, "session.refresh", map[string]any{"schema_version": 1}, json.RawMessage(wire(t, map[string]any{"session": view})))
	var shown core.SessionView
	if err := json.Unmarshal([]byte(member(t, got, "session")), &shown); err != nil || shown.LeaseDeadline != contract.FormatTime(held) {
		t.Fatalf("replay shows deadline %s (%v), want the held %s", shown.LeaseDeadline, err, contract.FormatTime(held))
	}
}

// SessionBearer makes rejoinBody's bearer the one active session credential.
func (f *fakeCredentials) SessionBearer(_ *storage.Tx, hash, _, _ string) (bool, error) {
	return hash == exampleOtherHash, nil
}

// Risk (review round 1): a replay returns the session as it stands now, so a
// retry of a heartbeat saved while idle shows later activity (presence,
// last_notified_at) that the original reply never carried. Only the deadline
// and the timers may differ from the saved reply.
func TestReplayPatchesOnlyTheDeadline(t *testing.T) {
	s, store, base := joinStore(t)
	view, session := enrolledWorker(t, s, store, base)
	working := "working"
	mustUpdate(t, store, exampleTime.Add(5*time.Second), func(tx *storage.Tx) error {
		_, err := s.Activity(tx, view.ID, &working, tx.Now())
		return err
	})
	notified := exampleTime.Add(6 * time.Second)
	s.deps.Notifications.(*fakeNotifications).LastNotifiedFunc = func(*storage.Tx, string) (*time.Time, error) { return &notified, nil }
	got := replayed(t, s, store, session, "session.refresh", map[string]any{"schema_version": 1}, json.RawMessage(wire(t, map[string]any{"session": view})))
	want := view
	want.LeaseDeadline = contract.FormatTime(replayTime.Add(60 * time.Second))
	var shown core.SessionView
	if err := json.Unmarshal([]byte(member(t, got, "session")), &shown); err != nil || wire(t, shown) != wire(t, want) {
		t.Fatalf("replay session = %s (%v), want the saved reply with only the deadline renewed: %s", wire(t, shown), err, wire(t, want))
	}
}

type clockAt time.Time

func (c clockAt) Now() time.Time { return time.Time(c) }

// Risk (review round 1): a join replayed with the base credential has no
// write-time clock check from the pipeline, so a replay that starts before
// the lease ends and writes after it revives a lapsed session; or it renews
// from the stale request time rather than the time of the write.
func TestBaseReplayRenewsAtTheTimeOfTheWrite(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset time.Duration // the service clock at the write, after the session's deadline
		renews bool
	}{{"before the deadline", -10 * time.Second, true}, {"at the deadline", 0, false}, {"after the deadline", time.Second, false}} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, base := joinStore(t)
			view, _ := enrolledWorker(t, s, store, base)
			deadline, err := contract.ParseTime(view.LeaseDeadline)
			if err != nil || !deadline.After(replayTime) {
				t.Fatalf("fixture deadline %s must follow the replay's request time (%v)", view.LeaseDeadline, err)
			}
			write := deadline.Add(tc.offset)
			s.clock = clockAt(write)
			got := replayed(t, s, store, base, "session.join", rejoinBody(), json.RawMessage(wire(t, map[string]any{"session": view})))
			want := view.LeaseDeadline
			if tc.renews {
				want = contract.FormatTime(write.Add(60 * time.Second))
			}
			var shown core.SessionView
			if err := json.Unmarshal([]byte(member(t, got, "session")), &shown); err != nil || shown.LeaseDeadline != want {
				t.Errorf("replay shows deadline %s (%v), want %s", shown.LeaseDeadline, err, want)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				if stored := readSession(t, s, tx, view.ID).LeaseDeadline; stored != want {
					t.Errorf("stored deadline = %s, want %s", stored, want)
				}
				return nil
			})
		})
	}
}
