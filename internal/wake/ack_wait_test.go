package wake

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Tests of the wait on an unfinished acknowledgement (D113, agent-bus#260).
//
// The tests of join run in a synctest bubble with a real one-second unit, so
// their times are exact: the old grace period ends 1 second after the
// conflict, and the wait looks every 250 ms. The deadline clock is separate
// and moved by hand. The tests of a whole attach run on real time with a
// scaled second.

const (
	ackA              = "ackrecorda"
	ackB              = "ackrecordb"
	otherConversation = "other-conversation"
	ackNoticeText     = "agent-bus: the acknowledgement for this conversation is not finished on this machine. Run: "
	conflictLine      = "agent-bus: state_conflict: The object's current state does not allow this change. Next: "
	ackTick           = 250 * time.Millisecond
)

func replayCommand(ref string) string { return "agent-bus governance acknowledge --attempt " + ref }

// fixtureDeadline is the deadline intentFixture gives every intent.
var fixtureDeadline = time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)

// ackBase is where the deadline clock of the join tests starts.
var ackBase = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

type ackClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *ackClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *ackClock) Set(at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = at
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// ackProfile is a configured client profile. Without a saved session it has
// a pending join for intentID, as attach finds it when the acknowledgement
// was sent and its session is not saved yet.
type ackProfile struct {
	t                     *testing.T
	bus                   *fakeBus
	local                 *cli.Local
	config, state, origin string
	// onCall runs before bus request n is answered.
	onCall func(n int)
}

func newAckProfile(t *testing.T, withSession bool) *ackProfile {
	t.Helper()
	f := startBus(t, withSession)
	cfg, err := f.local.ReadConfig()
	must(t, err)
	p := &ackProfile{t: t, bus: f, local: f.local, config: filepath.Dir(f.local.ConfigFile()), state: f.state, origin: cfg.Origin}
	if !withSession {
		p.pendingJoin(intentID, "pendinga01")
	}
	return p
}

func (p *ackProfile) bearers(edit func(store object)) {
	p.t.Helper()
	path := filepath.Join(p.config, "bearers.json")
	raw, err := os.ReadFile(path)
	must(p.t, err)
	var store object
	must(p.t, json.Unmarshal(raw, &store))
	edit(store)
	raw, err = json.Marshal(store)
	must(p.t, err)
	writeOwnerFile(p.t, path, raw)
}

// become makes the profile one of the bus at origin. The state directory, and
// with it the journal and the wait file, stays the same.
func (p *ackProfile) become(origin string) {
	p.t.Helper()
	cfg, err := p.local.ReadConfig()
	must(p.t, err)
	cfg.Origin = origin
	must(p.t, p.local.WriteConfig(cfg, nil))
	p.bearers(func(store object) { store["origin"] = origin })
	p.origin = origin
}

func (p *ackProfile) pendingJoin(intent, attempt string) {
	p.t.Helper()
	p.bearers(func(store object) {
		store["pending"] = append(store["pending"].([]any), object{"attempt": attempt, "kind": "session", "intent": intent,
			"conversation_ref": conversation, "scope": scopeFixture, "replaces_session": nil, "bearer": "example-candidate-" + attempt})
	})
}

// dropPending removes a pending join, as a join that ended does.
func (p *ackProfile) dropPending(attempt string) {
	p.t.Helper()
	p.bearers(func(store object) {
		var kept []any
		for _, entry := range store["pending"].([]any) {
			if entry.(object)["attempt"] != attempt {
				kept = append(kept, entry)
			}
		}
		store["pending"] = kept
	})
}

// endIntent clears the intent of a pending join, as a poll that is told the
// join expired does. The credential stays.
func (p *ackProfile) endIntent(attempt string) {
	p.t.Helper()
	p.bearers(func(store object) {
		for _, entry := range store["pending"].([]any) {
			if entry.(object)["attempt"] == attempt {
				entry.(object)["intent"] = nil
			}
		}
	})
}

// saveSession publishes the session as the acknowledging command does, before
// it removes its record.
func (p *ackProfile) saveSession() {
	p.t.Helper()
	p.bearers(func(store object) {
		store["sessions"] = append(store["sessions"].([]any), object{"conversation_ref": conversation, "session": sessionID,
			"project": "example", "role": "worker", "bearer": sessionBearer})
	})
}

func (p *ackProfile) recordFile(ref string) string {
	return filepath.Join(p.state, "attempts", ref+".json")
}

// record writes an unfinished acknowledgement of intent for conv, whose reply
// was lost: nobody holds its lock.
func (p *ackProfile) record(ref, conv, intent string, created time.Time) {
	p.t.Helper()
	body := []byte(`{"schema_version":1,"conversation_ref":"` + conv + `","intent":"` + intent + `","digest":"` + digest + `"}`)
	sum, err := contract.IntentSHA256("governance.acknowledge", body)
	must(p.t, err)
	at := contract.FormatTime(created)
	raw, err := json.Marshal(object{"schema_version": 1, "attempt": ref, "operation": "governance.acknowledge", "state": "unknown",
		"retry_key": "example-key-" + ref, "scope": object{"origin": p.origin, "conversation_ref": conv, "project": nil, "session": nil},
		"intent":        object{"method": "POST", "path": "/v1/governance/acknowledge", "body": json.RawMessage(body)},
		"intent_sha256": sum, "created_at": at, "updated_at": at,
		"local": object{"channel_nonce": nil, "secret_out": nil, "registration_secret_file": nil, "registration_secret_sha256": nil}})
	must(p.t, err)
	writeOwnerFile(p.t, p.recordFile(ref), raw)
	ack, found, err := p.local.UnfinishedAcknowledgementAttempt(ref, conv, p.origin)
	must(p.t, err)
	if !found || ack.Intent != intent || ack.Command != replayCommand(ref) {
		p.t.Fatal("the record fixture is not an unfinished acknowledgement")
	}
}

func (p *ackProfile) finish(ref string) {
	p.t.Helper()
	must(p.t, os.Remove(p.recordFile(ref)))
}

// work takes the record's lock, as a process that works on it does.
func (p *ackProfile) work(ref string) (stop func()) {
	p.t.Helper()
	path := filepath.Join(p.state, platform.AttemptLocksDir, ref+platform.AttemptLockSuffix)
	makeOwnerDirs(p.t, filepath.Dir(path))
	unlock, err := platform.Lock(path)
	must(p.t, err)
	stop = sync.OnceFunc(func() { _ = unlock() })
	p.t.Cleanup(stop)
	return stop
}

func (p *ackProfile) waitFile() (cli.AttachWait, bool) {
	p.t.Helper()
	wait, found, err := p.local.ReadAttachWait(conversation)
	must(p.t, err)
	return wait, found
}

func (p *ackProfile) wantFile(what string, want cli.AttachWait) {
	p.t.Helper()
	want.Conversation = conversation
	got, found := p.waitFile()
	if !found || got.Intent != want.Intent || got.Attempt != want.Attempt || !got.Deadline.Equal(want.Deadline) || got.Waiting != want.Waiting {
		p.t.Fatalf("%s: the wait file is %+v (found %v), want %+v", what, got, found, want)
	}
}

func (p *ackProfile) wantNoFile(what string) {
	p.t.Helper()
	if got, found := p.waitFile(); found {
		p.t.Fatalf("%s: the wait file remains: %+v", what, got)
	}
}

// seam replaces a package seam for one test.
func seam[T any](t *testing.T, target *T, replacement T) {
	t.Helper()
	original := *target
	*target = replacement
	t.Cleanup(func() { *target = original })
}

type ackReply struct {
	code contract.Code
	data object
}

var plainConflict = ackReply{contract.CodeStateConflict, nil}

// namesIntent is a conflict that names an intent in a state, with its deadline.
func namesIntent(code contract.Code, id, state string, deadline time.Time) ackReply {
	intent := intentFixture(id, state, scopeFixture)
	if !deadline.IsZero() {
		intent["deadline"] = contract.FormatTime(deadline)
	}
	return ackReply{code, object{"intent": intent, "choices": []object{}}}
}

type ackNote struct {
	content string
	meta    map[string]string
}

type ackEnd struct {
	session, nonce string
	code           contract.Code
}

// ackJoin is one attach process inside its join, in a synctest bubble.
type ackJoin struct {
	t      *testing.T
	s      *supervisor
	stderr *lockedBuffer
	began  time.Time
	cancel context.CancelFunc
	done   chan ackEnd
	final  *ackEnd
	mu     sync.Mutex
	pins   []string
	notes  []ackNote
}

// start runs what attach does from the conversation lock on: it resets the
// wait file, then joins. Every bus request takes the next reply; a request
// past the last reply fails the test, because the wait sends none (NFR-003).
// With drain false the test reads s.peer.out itself.
func (p *ackProfile) start(t *testing.T, state cli.Conversation, clock *ackClock, drain bool, replies ...ackReply) *ackJoin {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	j := &ackJoin{t: t, stderr: &lockedBuffer{}, began: time.Now(), cancel: cancel, done: make(chan ackEnd, 1)}
	j.s = &supervisor{local: p.local, conversation: conversation, second: time.Second, now: clock.Now,
		peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: j.stderr},
		client: wakeTestClient{
			join: func(string, *cli.JoinScope) (cli.Reply, error) {
				t.Error("attach sent an unpinned join")
				return cli.Reply{Code: contract.CodeResponseInvalid}, nil
			},
			call: func(_ context.Context, req cli.Request) (cli.Reply, error) {
				var body object
				if json.Unmarshal(req.Body, &body) != nil {
					t.Error("invalid request")
				}
				pin, _ := body["from_intent"].(string)
				j.mu.Lock()
				n := len(j.pins)
				j.pins = append(j.pins, pin)
				j.mu.Unlock()
				if n >= len(replies) {
					t.Errorf("attach sent bus request %d; the wait sends none", n+1)
					return cli.Reply{Code: contract.CodeResponseInvalid}, nil
				}
				if p.onCall != nil {
					p.onCall(n)
				}
				return fakeJoinReply(replies[n].code, replies[n].data)
			},
		}}
	j.s.settleAckWait(ctx)
	if drain {
		go func() {
			for {
				select {
				case line := <-j.s.peer.out:
					params := line.message.Params.(object)
					j.mu.Lock()
					j.notes = append(j.notes, ackNote{params["content"].(string), params["meta"].(map[string]string)})
					j.mu.Unlock()
					close(line.written)
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() {
		session, reply, _, nonce := j.s.join(ctx, state)
		j.done <- ackEnd{session.ID, nonce, reply.Code}
	}()
	synctest.Wait()
	return j
}

var pinned = cli.Conversation{Pending: true, Intent: intentID}

func (j *ackJoin) ended() (ackEnd, bool) {
	synctest.Wait()
	if j.final == nil {
		select {
		case end := <-j.done:
			j.final = &end
		default:
			return ackEnd{}, false
		}
	}
	return *j.final, true
}

func (j *ackJoin) mustWait(what string) {
	j.t.Helper()
	if end, ok := j.ended(); ok {
		j.t.Fatalf("%s: attach is not waiting; join ended with session %q and code %q after %v", what, end.session, end.code, time.Since(j.began))
	}
}

func (j *ackJoin) mustEnd(what string) ackEnd {
	j.t.Helper()
	end, ok := j.ended()
	if !ok {
		j.t.Fatalf("%s: attach is still waiting after %v", what, time.Since(j.began))
	}
	return end
}

func (j *ackJoin) mustAdopt(what string) {
	j.t.Helper()
	if end := j.mustEnd(what); end.session != sessionID || end.code != "" {
		j.t.Fatalf("%s: join ended with session %q and code %q, want the saved session", what, end.session, end.code)
	}
}

// stop ends the attach process, as a provider that closes it does.
func (j *ackJoin) stop() {
	j.cancel()
	if j.final == nil {
		end := <-j.done
		j.final = &end
	}
	synctest.Wait()
}

func (j *ackJoin) requests() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return len(j.pins)
}

func (j *ackJoin) notices() []ackNote {
	synctest.Wait()
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]ackNote(nil), j.notes...)
}

// at sleeps until d after the join began. Every look due by then has finished.
func (j *ackJoin) at(d time.Duration) {
	time.Sleep(time.Until(j.began.Add(d)))
	synctest.Wait()
}

func checkAckNote(t *testing.T, got ackNote, ref string, deadline time.Time) {
	t.Helper()
	want := ackNote{ackNoticeText + replayCommand(ref), map[string]string{"code": "acknowledgement_unsettled",
		"conversation": conversation, "deadline": contract.FormatTime(deadline), "command": replayCommand(ref)}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("notification %+v, want %+v", got, want)
	}
}

func ackNoticeLines(stderr, ref string) int {
	return strings.Count(stderr, ackNoticeText+replayCommand(ref)+"\n")
}

// Fails before D113: join ended 1 second after the conflict. Risk guarded
// (FR-001, FR-002, NFR-003): attach must keep waiting past the old grace
// period on its own unfinished acknowledgement, send nothing to the bus, and
// adopt the session saved later with the nonce it displayed.
func TestAckWaitOutlastsGraceAndAdopts(t *testing.T) {
	for _, test := range []struct {
		name  string
		reply ackReply
	}{
		{"state conflict", plainConflict},
		{"joined without a session", namesIntent(contract.CodeChoiceRequired, intentID, "joined", time.Time{})},
		{"base capability", ackReply{contract.CodeForbidden, object{"capability": "base"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.bus.policy(1, 2)
			synctest.Test(t, func(t *testing.T) {
				clock := &ackClock{at: ackBase}
				p.record(ackA, conversation, intentID, ackBase)
				stop := p.work(ackA)
				policy := object{"digest": digest, "policy": object{"project": "example", "expiry": policyFixture(1, 2),
					"role": object{"role": "worker", "instructions": instructionsText}}}
				shown := ackReply{contract.CodeOK, joinFixture(intentID, "awaiting_acknowledgement", scopeFixture,
					acknowledgementFixture(intentID), policy, nil)}
				j := p.start(t, pinned, clock, true, shown, test.reply)
				defer j.stop()
				// The instructions are shown, and the next poll, 1 second later, gets the conflict.
				j.at(time.Second)
				notes := j.notices()
				if j.requests() != 2 || len(notes) != 1 || notes[0].meta["channel_nonce"] == "" {
					t.Fatalf("attach made %d requests and showed %d notifications before the conflict", j.requests(), len(notes))
				}
				j.at(3 * time.Second) // the old grace period ended at 2 seconds
				j.mustWait("after the old grace period")
				p.saveSession()
				p.finish(ackA)
				stop()
				j.at(3*time.Second + ackTick)
				end := j.mustEnd("one look after the save")
				if end.session != sessionID || end.code != "" || end.nonce != notes[0].meta["channel_nonce"] {
					t.Fatalf("join ended with session %q and code %q; the displayed nonce was kept: %v",
						end.session, end.code, end.nonce == notes[0].meta["channel_nonce"])
				}
				if j.requests() != 2 || len(j.notices()) != 1 || strings.Contains(j.stderr.String(), end.nonce) {
					t.Fatal("the wait sent a bus request or a notification, or leaked the nonce")
				}
				p.wantNoFile("after the pick-up")
			})
		})
	}
}

// Guard (FR-003, NFR-002): with no record of its own, a conflict ends join
// with the reply's code exactly 1 second after it, as before D113, and the
// wait file is never written.
func TestAckWaitRealConflictEndsAfterGrace(t *testing.T) {
	for _, test := range []struct {
		name   string
		reply  ackReply
		record func(p *ackProfile)
	}{
		{"state conflict", plainConflict, nil},
		{"joined without a session", namesIntent(contract.CodeChoiceRequired, intentID, "joined", time.Time{}), nil},
		{"base capability", ackReply{contract.CodeForbidden, object{"capability": "base"}}, nil},
		{"record of another conversation", plainConflict, func(p *ackProfile) { p.record(ackA, otherConversation, intentID, ackBase) }},
		{"record of another intent", plainConflict, func(p *ackProfile) { p.record(ackA, conversation, scopedIntent, ackBase) }},
		{"finished record", plainConflict, func(p *ackProfile) {
			p.record(ackA, conversation, intentID, ackBase)
			raw, err := os.ReadFile(p.recordFile(ackA))
			must(p.t, err)
			writeOwnerFile(p.t, p.recordFile(ackA), bytes.Replace(raw, []byte(`"state":"unknown"`), []byte(`"state":"settled"`), 1))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			if test.record != nil {
				test.record(p)
			}
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, true, test.reply)
				defer j.stop()
				j.at(time.Second - time.Millisecond)
				j.mustWait("inside the grace period")
				j.at(time.Second)
				if end := j.mustEnd("at the end of the grace period"); end.session != "" || end.code != test.reply.code {
					t.Fatalf("join ended with session %q and code %q, want %q", end.session, end.code, test.reply.code)
				}
				if j.stderr.String() != "" || len(j.notices()) != 0 || j.requests() != 1 {
					t.Fatalf("a real conflict wrote %q, %d notifications and %d requests", j.stderr.String(), len(j.notices()), j.requests())
				}
				p.wantNoFile("after a real conflict")
			})
		})
	}
}

// Fails before D113. Risk guarded (FR-004): a newer record of another intent
// must not hide this intent's record, and attach waits on its own.
func TestAckWaitFindsItsRecordBesideAnotherIntent(t *testing.T) {
	p := newAckProfile(t, false)
	p.record(ackA, conversation, intentID, ackBase)
	p.record(ackB, conversation, scopedIntent, ackBase.Add(time.Minute))
	synctest.Test(t, func(t *testing.T) {
		j := p.start(t, pinned, &ackClock{at: ackBase}, true, plainConflict)
		defer j.stop()
		j.at(2 * time.Second)
		j.mustWait("after the old grace period")
		p.wantFile("while waiting", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: ackBase.Add(1800 * time.Second), Waiting: true})
	})
}

// Fails without the second read of the conversation. Risk guarded (D113,
// "while it waits" step 2): the session is saved before the record is
// removed, so when the record is gone attach must read the conversation again
// before it gives up.
func TestAckWaitReadsConversationAfterRecord(t *testing.T) {
	for _, test := range []struct {
		name string
		look int32 // the lookup under which the save lands
		at   time.Duration
	}{
		// Without the second read this one ends with the original reply.
		{"record seen before", 2, ackTick},
		// Without it this one is picked up a look later.
		{"first look", 1, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.record(ackA, conversation, intentID, ackBase)
			var looks atomic.Int32
			real := findUnfinishedAck
			seam(t, &findUnfinishedAck, func(l *cli.Local, conv, origin, intent string) (cli.UnfinishedAck, bool, error) {
				// The conversation was read with no session. Now the command saves it and removes its record.
				if looks.Add(1) == test.look {
					p.saveSession()
					p.finish(ackA)
				}
				return real(l, conv, origin, intent)
			})
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, true, plainConflict)
				defer j.stop()
				j.at(test.at)
				j.mustAdopt("in the look that found the record gone")
				p.wantNoFile("after the pick-up")
			})
		})
	}
}

// Point 1 of the review brief (D113, "which intent"). A reply that names a
// different, already joined intent makes attach wait on it only when this
// machine holds both its pending join and its unfinished acknowledgement.
func TestAckWaitOnAnotherJoinedIntent(t *testing.T) {
	named := namesIntent(contract.CodeChoiceRequired, scopedIntent, "joined", time.Time{})
	for _, test := range []struct {
		name            string
		pending, record bool
		replaces        any // the session the pending join replaces
	}{
		{"pending join and record", true, true, nil}, // fails before D113
		{"pending join only", true, false, nil},      // guard
		{"record only", false, true, nil},            // fails if the pending join is not required
		{"neither", false, false, nil},               // guard
		// Round 2, finding 2: a join that replaces an earlier session is not a first join.
		{"pending rejoin and record", true, true, sessionID},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			// A record of the old pin must not make attach wait on the intent the reply names.
			p.record(ackA, conversation, intentID, ackBase)
			if test.pending {
				p.pendingJoin(scopedIntent, "pendingb01")
				p.bearers(func(store object) {
					pending := store["pending"].([]any)
					pending[len(pending)-1].(object)["replaces_session"] = test.replaces
				})
			}
			if test.record {
				p.record(ackB, conversation, scopedIntent, ackBase)
			}
			// Looking for the pending join must not take the store's lock, which also flushes its folder.
			lock := filepath.Join(p.config, "bearers.json.lock")
			if err := os.Remove(lock); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, true, named)
				defer j.stop()
				j.at(time.Second)
				if _, err := os.Lstat(lock); !os.IsNotExist(err) {
					t.Fatalf("attach took the store lock to look for the pending join: %v", err)
				}
				if !test.pending || !test.record || test.replaces != nil {
					if end := j.mustEnd("at the end of the grace period"); end.session != "" || end.code != contract.CodeChoiceRequired {
						t.Fatalf("join ended with session %q and code %q", end.session, end.code)
					}
					p.wantNoFile("with no wait")
					return
				}
				j.at(2 * time.Second)
				j.mustWait("after the old grace period")
				// The reply names the intent attach waits on, so its deadline is the first source.
				p.wantFile("while waiting", cli.AttachWait{Intent: scopedIntent, Attempt: ackB, Deadline: fixtureDeadline, Waiting: true})
				p.saveSession()
				j.at(2*time.Second + ackTick)
				j.mustAdopt("one look after the save")
				p.wantFile("after the pick-up", cli.AttachWait{Intent: scopedIntent, Attempt: ackB, Deadline: fixtureDeadline, Waiting: false})
			})
		})
	}
}

// Fails before D113. Risk guarded (FR-004, D113 "which intent"): a role
// choice moved the conversation to a newer pending intent while a poll for
// the old one was in flight. The reply names the old pin or no intent, and
// attach must follow the newer intent and wait on its acknowledgement.
func TestAckWaitFollowsNewerPendingIntent(t *testing.T) {
	policy := object{"digest": digest, "policy": object{"project": "example", "expiry": policyFixture(1, 2),
		"role": object{"role": "worker", "instructions": instructionsText}}}
	shown := ackReply{contract.CodeOK, joinFixture(intentID, "awaiting_acknowledgement", scopeFixture, acknowledgementFixture(intentID), policy, nil)}
	for _, test := range []struct {
		name    string
		replies []ackReply
	}{
		{"reply names no intent", []ackReply{plainConflict}},
		{"reply names the old pin", []ackReply{namesIntent(contract.CodeStateConflict, intentID, "superseded", time.Time{})}},
		// The first poll, for the old pin, gave join that pin's deadline. The conflict comes a second later.
		{"join tracks the old pin's deadline", []ackReply{shown, plainConflict}},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.bus.policy(1, 2)
			p.pendingJoin(scopedIntent, "pendingb01")
			p.record(ackB, conversation, scopedIntent, ackBase)
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, true, test.replies...)
				defer j.stop()
				j.at(3 * time.Second)
				j.mustWait("after the old grace period")
				// No deadline the old pin has counts for the intent attach waits on.
				p.wantFile("while waiting", cli.AttachWait{Intent: scopedIntent, Attempt: ackB, Deadline: ackBase.Add(1800 * time.Second), Waiting: true})
				p.saveSession()
				j.at(3*time.Second + ackTick)
				j.mustAdopt("one look after the save")
			})
		})
	}
}

// Guard (FR-003): a reply that names a different intent that is not joined
// gets no long wait, even while a record of the old pin exists. The 1-second
// allowance and the adoption of the named intent run as before D113.
func TestAckWaitNotForUnjoinedIntent(t *testing.T) {
	p := newAckProfile(t, false)
	p.pendingJoin(scopedIntent, "pendingb01")
	p.record(ackA, conversation, intentID, ackBase)
	p.record(ackB, conversation, scopedIntent, ackBase)
	synctest.Test(t, func(t *testing.T) {
		named := namesIntent(contract.CodeStateConflict, scopedIntent, "awaiting_acknowledgement", time.Time{})
		joined := ackReply{contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, sessionFixture())}
		j := p.start(t, pinned, &ackClock{at: ackBase}, true, named, joined)
		defer j.stop()
		// 1 second of allowance, then the default 30-second poll delay of an intent with no cached policy.
		j.at(31*time.Second - time.Millisecond)
		if j.requests() != 1 {
			t.Fatal("attach polled the named intent early")
		}
		j.at(31 * time.Second)
		end := j.mustEnd("after the poll of the named intent")
		if end.code != contract.CodeOK || j.requests() != 2 || j.pins[1] != scopedIntent {
			t.Fatalf("join ended with %q after %d requests", end.code, j.requests())
		}
		p.wantNoFile("with no wait")
	})
}

// Fails before D113. Risk guarded (FR-005): the wait ends at the first
// deadline available, and at that moment attach ends with state_conflict and
// the replay command as its terminal step.
func TestAckWaitDeadlineSources(t *testing.T) {
	created := ackBase.Add(-100 * time.Second)
	fallback := created.Add(1800 * time.Second)
	policy := object{"digest": digest, "policy": object{"project": "example", "expiry": policyFixture(1, 2),
		"role": object{"role": "worker", "instructions": instructionsText}}}
	tracked := joinFixture(intentID, "awaiting_acknowledgement", scopeFixture, acknowledgementFixture(intentID), policy, nil)
	tracked["intent"].(object)["deadline"] = contract.FormatTime(ackBase.Add(700 * time.Second))
	for _, test := range []struct {
		name    string
		replies []ackReply
		saved   *cli.AttachWait
		want    time.Time
		other   bool // the other intent has an unfinished acknowledgement too, so its file is kept at startup
	}{
		{"the conflict reply", []ackReply{{contract.CodeOK, tracked},
			namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", ackBase.Add(600*time.Second))}, nil, ackBase.Add(600 * time.Second), false},
		{"the deadline join tracks", []ackReply{{contract.CodeOK, tracked}, plainConflict}, nil, ackBase.Add(700 * time.Second), false},
		// The saved deadline is later than the fallback: the first source wins, not the earliest.
		{"the wait file", []ackReply{plainConflict}, &cli.AttachWait{Conversation: conversation, Intent: intentID, Attempt: "earlierrecord",
			Deadline: fallback.Add(time.Hour)}, fallback.Add(time.Hour), false},
		{"the wait file of another intent does not count", []ackReply{plainConflict}, &cli.AttachWait{Conversation: conversation,
			Intent: scopedIntent, Attempt: ackB, Deadline: ackBase.Add(time.Second)}, fallback, true},
		{"the record's creation", []ackReply{plainConflict}, nil, fallback, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.bus.policy(1, 2)
			p.record(ackA, conversation, intentID, created)
			if test.other {
				p.record(ackB, conversation, scopedIntent, created)
			}
			if test.saved != nil {
				must(t, p.local.WriteAttachWait(*test.saved))
			}
			synctest.Test(t, func(t *testing.T) {
				clock := &ackClock{at: ackBase}
				j := p.start(t, pinned, clock, true, test.replies...)
				defer j.stop()
				j.at(3 * time.Second)
				j.mustWait("after the old grace period")
				p.wantFile("while waiting", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: test.want, Waiting: true})
				clock.Set(test.want.Add(-time.Millisecond))
				j.at(4 * time.Second)
				j.mustWait("a millisecond before the deadline")
				clock.Set(test.want)
				j.at(4*time.Second + ackTick)
				end := j.mustEnd("at the deadline")
				if end.session != "" || end.code != contract.CodeStateConflict || j.s.terminalStep != replayCommand(ackA) {
					t.Fatalf("join ended with session %q, code %q and terminal step %q", end.session, end.code, j.s.terminalStep)
				}
				p.wantFile("after the expiry", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: test.want, Waiting: false})
				if strings.Contains(j.stderr.String(), "session join") {
					t.Fatal("the expiry advised a new join although the acknowledgement may be committed")
				}
			})
		})
	}
}

// Point 2 of the review brief. Fails without the file write at expiry. Risk
// guarded (FR-005): a deadline that has already passed at the first look must
// be saved, so that the next attach, which learns no deadline and whose
// fallback is still in the future, expires at once and never starts a second
// wait.
func TestAckWaitPassedDeadlineIsKept(t *testing.T) {
	p := newAckProfile(t, false)
	p.record(ackA, conversation, intentID, ackBase)
	synctest.Test(t, func(t *testing.T) {
		clock := &ackClock{at: ackBase}
		passed := ackBase.Add(-time.Second)
		first := p.start(t, pinned, clock, true, namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", passed))
		defer first.stop()
		if end := first.mustEnd("at the first look"); end.code != contract.CodeStateConflict || first.s.terminalStep != replayCommand(ackA) {
			t.Fatalf("the first attach ended with %q and step %q", end.code, first.s.terminalStep)
		}
		p.wantFile("after the first expiry", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: passed, Waiting: false})
		for _, restart := range []string{"second attach", "third attach"} {
			next := p.start(t, pinned, clock, true, plainConflict)
			defer next.stop()
			if end, ok := next.ended(); !ok || end.code != contract.CodeStateConflict || next.s.terminalStep != replayCommand(ackA) {
				t.Fatalf("%s: started a second wait (ended %v, code %q)", restart, ok, end.code)
			}
			p.wantFile(restart, cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: passed, Waiting: false})
		}
	})
}

// Point 2 of the review brief, the provider exit. Risk guarded (FR-005,
// FR-009): when the provider closes attach during the wait, the file keeps
// the deadline and says nobody waits; the next attach waits again to the same
// deadline.
func TestAckWaitRestartAfterProviderClosed(t *testing.T) {
	p := newAckProfile(t, false)
	p.record(ackA, conversation, intentID, ackBase)
	synctest.Test(t, func(t *testing.T) {
		clock := &ackClock{at: ackBase}
		deadline := ackBase.Add(600 * time.Second) // not the fallback, which is 1800 seconds
		first := p.start(t, pinned, clock, true, namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", deadline))
		first.at(2 * time.Second)
		first.mustWait("after the old grace period")
		p.wantFile("while waiting", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: deadline, Waiting: true})
		first.stop()
		p.wantFile("after the provider closed attach", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: deadline, Waiting: false})
		next := p.start(t, pinned, clock, true, plainConflict)
		defer next.stop()
		next.mustWait("after the restart")
		p.wantFile("after the restart", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: deadline, Waiting: true})
		clock.Set(deadline)
		next.at(ackTick)
		if end := next.mustEnd("at the saved deadline"); end.code != contract.CodeStateConflict {
			t.Fatalf("the restart ended with %q", end.code)
		}
	})
}

// Point 3 of the review brief. Risk guarded (FR-005): a saved deadline only
// moves earlier. A restart that learns a later real deadline must not extend
// a wait that began on the fallback, and one that learns an earlier real
// deadline must use it.
func TestAckWaitSavedDeadlineOnlyMovesEarlier(t *testing.T) {
	fallback := ackBase.Add(1800 * time.Second)
	for _, test := range []struct {
		name    string
		learned time.Time // the real deadline the restart learns
		restart time.Time // the deadline clock at the restart
		want    time.Time
	}{
		{"a later real deadline", fallback.Add(time.Hour), ackBase, fallback},
		{"a later real deadline after the saved one passed", fallback.Add(time.Hour), fallback.Add(time.Second), fallback},
		{"an earlier real deadline", fallback.Add(-10 * time.Minute), ackBase, fallback.Add(-10 * time.Minute)},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.record(ackA, conversation, intentID, ackBase)
			synctest.Test(t, func(t *testing.T) {
				clock := &ackClock{at: ackBase}
				first := p.start(t, pinned, clock, true, plainConflict)
				first.at(2 * time.Second)
				first.mustWait("on the fallback deadline")
				first.stop()
				p.wantFile("saved by the first attach", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: fallback, Waiting: false})

				clock.Set(test.restart)
				next := p.start(t, pinned, clock, true, namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", test.learned))
				defer next.stop()
				if !test.restart.Before(test.want) {
					if end := next.mustEnd("after the saved deadline"); end.code != contract.CodeStateConflict {
						t.Fatalf("the restart ended with %q", end.code)
					}
					p.wantFile("after the expiry", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: test.want, Waiting: false})
					return
				}
				next.at(2 * time.Second)
				next.mustWait("after the restart")
				p.wantFile("after the restart", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: test.want, Waiting: true})
				clock.Set(test.want.Add(-time.Millisecond))
				next.at(3 * time.Second)
				next.mustWait("a millisecond before the deadline")
				clock.Set(test.want)
				next.at(3*time.Second + ackTick)
				if end := next.mustEnd("at the deadline"); end.code != contract.CodeStateConflict {
					t.Fatalf("the restart ended with %q", end.code)
				}
			})
		})
	}
}

// Point 4 of the review brief. Risk guarded (FR-005): the wait belongs to the
// join intent, not to one record. An attach that knows the deadline only from
// the wait file sees record B replace A, and is closed. B then finishes
// without a session. The next attach, on a plain conflict, must wait on A
// until the saved deadline, which is earlier than either record's fallback.
func TestAckWaitBelongsToTheIntent(t *testing.T) {
	p := newAckProfile(t, false)
	p.record(ackA, conversation, intentID, ackBase)
	synctest.Test(t, func(t *testing.T) {
		clock := &ackClock{at: ackBase}
		saved := ackBase.Add(600 * time.Second) // the fallbacks are 1800 and 1860 seconds
		first := p.start(t, pinned, clock, true, namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", saved))
		first.at(2 * time.Second)
		p.wantFile("waiting on A", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: saved, Waiting: true})
		first.stop()

		second := p.start(t, pinned, clock, true, plainConflict)
		second.at(2 * time.Second)
		second.mustWait("on A, with the deadline from the file")
		p.record(ackB, conversation, intentID, ackBase.Add(time.Minute))
		second.at(2*time.Second + ackTick)
		second.mustWait("B replaced A")
		if file, _ := p.waitFile(); file.Attempt != ackB {
			t.Fatalf("B replaced A: the wait file names %q", file.Attempt)
		}
		second.stop()
		p.finish(ackB) // without a session

		third := p.start(t, pinned, clock, true, plainConflict)
		defer third.stop()
		third.at(2 * time.Second)
		third.mustWait("after the restart")
		p.wantFile("after the restart", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: saved, Waiting: true})
		clock.Set(saved.Add(-time.Millisecond))
		third.at(3 * time.Second)
		third.mustWait("a millisecond before the saved deadline")
		clock.Set(saved)
		third.at(3*time.Second + ackTick)
		if end := third.mustEnd("at the saved deadline"); end.code != contract.CodeStateConflict || third.s.terminalStep != replayCommand(ackA) {
			t.Fatalf("the wait on A ended with %q and step %q", end.code, third.s.terminalStep)
		}
	})
}

// Point 2 of the review brief, across two buses (review round 1, finding 1).
// Risk guarded (FR-005): profiles of different buses can share a state
// directory, and the wait file is kept per conversation. An attach of the
// other bus's profile finds no record of its own; neither its start nor the
// end of its wait may remove the first profile's expired deadline, or the
// first profile would start a second wait.
func TestAckWaitOtherProfileKeepsDeadline(t *testing.T) {
	p := newAckProfile(t, false)
	first, other := p.origin, "https://other.example.test"
	p.record(ackA, conversation, intentID, ackBase)
	synctest.Test(t, func(t *testing.T) {
		clock := &ackClock{at: ackBase}
		passed := ackBase.Add(-time.Second)
		kept := cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: passed, Waiting: false}
		x := p.start(t, pinned, clock, true, namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", passed))
		defer x.stop()
		x.mustEnd("the first profile, at its first look")
		p.wantFile("after the first profile's expiry", kept)

		p.become(other)
		y := p.start(t, pinned, clock, true, plainConflict)
		defer y.stop()
		p.wantFile("after the other profile started", kept)
		y.at(time.Second)
		if end := y.mustEnd("the other profile, with no record of its own"); end.code != contract.CodeStateConflict || y.s.terminalStep != "" {
			t.Fatalf("the other profile ended with %q and step %q", end.code, y.s.terminalStep)
		}
		p.wantFile("after the other profile's conflict ended", kept)

		p.become(first)
		again := p.start(t, pinned, clock, true, plainConflict)
		defer again.stop()
		if end, ok := again.ended(); !ok || end.code != contract.CodeStateConflict || again.s.terminalStep != replayCommand(ackA) {
			t.Fatalf("the first profile started a second wait (ended %v, code %q)", ok, end.code)
		}
		p.wantFile("after the first profile's restart", kept)
	})
}

// Review round 1, finding 1 (T015). Risk guarded: at start-up the file names a
// record that has finished while another record of the same intent remains.
// The file moves to that record and keeps its deadline.
func TestAckWaitStartupMovesFileToRemainingRecord(t *testing.T) {
	p := newAckProfile(t, false)
	p.record(ackA, conversation, intentID, ackBase)
	deadline := ackBase.Add(600 * time.Second)
	for _, waiting := range []bool{true, false} {
		must(t, p.local.WriteAttachWait(cli.AttachWait{Conversation: conversation, Intent: intentID, Attempt: ackB, Deadline: deadline, Waiting: waiting}))
		(&supervisor{local: p.local, conversation: conversation}).settleAckWait(t.Context())
		p.wantFile("after start-up", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: deadline, Waiting: false})
	}
}

// Review round 1, finding 2. Risk guarded (FR-001): the session is saved after
// the loop read the conversation and found the record, in the look that finds
// the deadline passed. A saved session wins over expiry.
func TestAckWaitSessionSavedDuringExpiryLook(t *testing.T) {
	p := newAckProfile(t, false)
	p.record(ackA, conversation, intentID, ackBase)
	real := findUnfinishedAck
	var looks atomic.Int32
	seam(t, &findUnfinishedAck, func(l *cli.Local, conv, origin, intent string) (cli.UnfinishedAck, bool, error) {
		ack, found, err := real(l, conv, origin, intent)
		if looks.Add(1) == 1 && found {
			p.saveSession()
		}
		return ack, found, err
	})
	synctest.Test(t, func(t *testing.T) {
		passed := ackBase.Add(-time.Second)
		j := p.start(t, pinned, &ackClock{at: ackBase}, true, namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", passed))
		defer j.stop()
		j.mustAdopt("in the look that finds the deadline passed")
		if j.s.terminalStep != "" || len(j.notices()) != 0 || j.stderr.String() != "" {
			t.Fatalf("attach reported expiry beside the saved session: step %q, stderr %q", j.s.terminalStep, j.stderr.String())
		}
	})
}

// Review round 1, finding 3. Risk guarded (FR-009): an atomic write can
// publish the file and still return an error. The end of the wait must act on
// the file on disk, not on the copy from before the write, or the file keeps
// saying that an attach waits.
func TestAckWaitCleanupReadsFileFromDisk(t *testing.T) {
	fallback := ackBase.Add(1800 * time.Second)
	named := ackBase.Add(600 * time.Second)
	for _, test := range []struct {
		name    string
		earlier *cli.AttachWait // the file an earlier attach left
		reply   ackReply
		want    time.Time
	}{
		{"the first write", nil, plainConflict, fallback},
		{"a write over an earlier file", &cli.AttachWait{Conversation: conversation, Intent: intentID, Attempt: ackA, Deadline: fallback},
			namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", named), named},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.record(ackA, conversation, intentID, ackBase)
			if test.earlier != nil {
				must(t, p.local.WriteAttachWait(*test.earlier))
			}
			real := writeAttachWait
			var writes atomic.Int32
			seam(t, &writeAttachWait, func(l *cli.Local, wait cli.AttachWait) error {
				err := real(l, wait)
				if writes.Add(1) == 1 && err == nil {
					return contract.Refuse(contract.CodeUnsafeLocation) // published, then the directory sync failed
				}
				return err
			})
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, true, test.reply)
				defer j.stop()
				if end := j.mustEnd("at the write that failed"); end.session != "" || end.code != contract.CodeUnsafeLocation {
					t.Fatalf("join ended with session %q and code %q", end.session, end.code)
				}
				p.wantFile("after the wait ended", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: test.want, Waiting: false})
			})
		})
	}
}

// The accepted limit (spec, Limits). There is one wait file per conversation:
// a wait for intent Y replaces X's file. When attach goes back to X, the wait
// ends at X's real expiry when it is known, and otherwise 1800 seconds after
// X's record was created. A further restart can't move it later.
func TestAckWaitOtherIntentReplacesFile(t *testing.T) {
	created := ackBase.Add(-100 * time.Second)
	fallback := created.Add(1800 * time.Second)
	for _, test := range []struct {
		name string
		back ackReply // the conflict when attach goes back to X
		want time.Time
	}{
		{"real expiry known, later than the fallback", namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement",
			fallback.Add(time.Hour)), fallback.Add(time.Hour)},
		{"real expiry not known", plainConflict, fallback},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.record(ackA, conversation, intentID, created)
			synctest.Test(t, func(t *testing.T) {
				clock := &ackClock{at: ackBase}
				saved := ackBase.Add(600 * time.Second)
				x := p.start(t, pinned, clock, true, namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", saved))
				x.at(2 * time.Second)
				p.wantFile("waiting on X", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: saved, Waiting: true})
				x.stop()

				p.pendingJoin(scopedIntent, "pendingb01")
				p.record(ackB, conversation, scopedIntent, ackBase)
				y := p.start(t, cli.Conversation{Pending: true, Intent: scopedIntent}, clock, true, plainConflict)
				y.at(2 * time.Second)
				p.wantFile("Y replaced the file", cli.AttachWait{Intent: scopedIntent, Attempt: ackB, Deadline: ackBase.Add(1800 * time.Second), Waiting: true})
				p.finish(ackB)
				y.at(2*time.Second + ackTick)
				if end := y.mustEnd("Y's record finished without a session"); end.session != "" || end.code != contract.CodeStateConflict {
					t.Fatalf("the wait on Y ended with session %q and code %q", end.session, end.code)
				}
				p.wantNoFile("no unfinished acknowledgement remains for Y")
				p.dropPending("pendingb01")

				back := p.start(t, pinned, clock, true, test.back)
				back.at(2 * time.Second)
				back.mustWait("back on X")
				p.wantFile("back on X", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: test.want, Waiting: true})
				back.stop()

				// Restarting again, even with a later real expiry, doesn't move it later.
				again := p.start(t, pinned, clock, true, namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", test.want.Add(time.Hour)))
				defer again.stop()
				again.at(2 * time.Second)
				p.wantFile("after another restart", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: test.want, Waiting: true})
				clock.Set(test.want)
				again.at(2*time.Second + ackTick)
				if end := again.mustEnd("at X's deadline"); end.code != contract.CodeStateConflict {
					t.Fatalf("the wait on X ended with %q", end.code)
				}
			})
		})
	}
}

// Fails before D113: attach was gone after 1 second. Risk guarded (FR-003):
// when the record finishes with no session after the grace period, and no
// other remains for the intent, the wait ends with the original reply and the
// wait file is removed.
func TestAckWaitRecordFinishesWithoutSession(t *testing.T) {
	p := newAckProfile(t, false)
	p.record(ackA, conversation, intentID, ackBase)
	stop := p.work(ackA) // the command is still working on it
	synctest.Test(t, func(t *testing.T) {
		j := p.start(t, pinned, &ackClock{at: ackBase}, true, ackReply{contract.CodeForbidden, object{"capability": "base"}})
		defer j.stop()
		j.at(3 * time.Second)
		j.mustWait("after the old grace period")
		p.finish(ackA) // refused: the record is removed and no session is saved
		stop()
		j.at(3*time.Second + ackTick)
		if end := j.mustEnd("one look after the record finished"); end.session != "" || end.code != contract.CodeForbidden {
			t.Fatalf("join ended with session %q and code %q, want the original reply", end.session, end.code)
		}
		p.wantNoFile("no unfinished acknowledgement remains")
		if j.s.terminalStep != "" || j.stderr.String() != "" {
			t.Fatal("the original reply did not keep its report")
		}
	})
}

// Whole-diff review, finding 3. Risk guarded (rule 2): a discard or a delete
// that is visible but not confirmed on disk can come back after a power loss.
// When the journal's "none remains" can't be confirmed, the wait file stays,
// with its deadline, and says nobody waits.
func TestAckWaitKeepsFileUntilJournalIsConfirmed(t *testing.T) {
	p := newAckProfile(t, false)
	p.record(ackA, conversation, intentID, ackBase)
	stop := p.work(ackA)
	seam(t, &deleteAttachWait, func(*cli.Local, string) error { return contract.Refuse(contract.CodeUnsafeLocation) })
	synctest.Test(t, func(t *testing.T) {
		j := p.start(t, pinned, &ackClock{at: ackBase}, true, plainConflict)
		defer j.stop()
		j.at(2 * time.Second)
		j.mustWait("after the old grace period")
		p.finish(ackA)
		stop()
		j.at(2*time.Second + ackTick)
		if end := j.mustEnd("one look after the record finished"); end.session != "" || end.code != contract.CodeStateConflict {
			t.Fatalf("join ended with session %q and code %q, want the original reply", end.session, end.code)
		}
		p.wantFile("with the journal not confirmed", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: ackBase.Add(1800 * time.Second), Waiting: false})
	})
}

// Whole-diff review, finding 4. Risk guarded: the session is saved after the
// last read of the conversation, and a late expired reply or the end of the
// poll then ends attach. A saved session wins over both.
func TestJoinSavedSessionWinsOverLateEnd(t *testing.T) {
	t.Run("expired reply", func(t *testing.T) {
		p := newAckProfile(t, false)
		p.onCall = func(int) { p.saveSession() } // the save lands before the reply is delivered
		synctest.Test(t, func(t *testing.T) {
			j := p.start(t, pinned, &ackClock{at: ackBase}, true, namesIntent(contract.CodeChoiceRequired, intentID, "expired", time.Time{}))
			defer j.stop()
			j.mustAdopt("at the expired reply")
		})
	})
	t.Run("poll timeout", func(t *testing.T) {
		p := newAckProfile(t, false)
		synctest.Test(t, func(t *testing.T) {
			// The poll ends 1.9 seconds after the first reply. The second wait reads at 1.7 seconds and not again.
			approval := namesIntent(contract.CodeOK, intentID, "awaiting_approval", ackBase.Add(1900*time.Millisecond))
			j := p.start(t, pinned, &ackClock{at: ackBase}, true, approval, approval)
			defer j.stop()
			j.at(1800 * time.Millisecond)
			j.mustWait("before the poll ends")
			p.saveSession()
			j.at(1900 * time.Millisecond)
			j.mustAdopt("at the end of the poll")
			if j.stderr.String() != "" {
				t.Fatalf("attach reported an expired join beside the saved session: %q", j.stderr.String())
			}
		})
	})
}

// Whole-diff review, finding 5. Risk guarded (rule 1): attach waits only while
// this profile holds the pending join of the intent. Once a poll was told the
// join expired, its intent is cleared and only the record remains. The
// conflict then ends as before D113, and the saved deadline is kept.
func TestAckWaitNeedsThePendingJoin(t *testing.T) {
	t.Run("gone before the conflict", func(t *testing.T) {
		p := newAckProfile(t, false)
		p.record(ackA, conversation, intentID, ackBase)
		p.endIntent("pendinga01")
		synctest.Test(t, func(t *testing.T) {
			j := p.start(t, pinned, &ackClock{at: ackBase}, true, plainConflict)
			defer j.stop()
			j.at(time.Second)
			if end := j.mustEnd("at the end of the grace period"); end.session != "" || end.code != contract.CodeStateConflict || j.s.terminalStep != "" {
				t.Fatalf("join ended with session %q, code %q and step %q", end.session, end.code, j.s.terminalStep)
			}
			p.wantNoFile("with no wait")
		})
	})
	t.Run("gone during the wait", func(t *testing.T) {
		p := newAckProfile(t, false)
		p.record(ackA, conversation, intentID, ackBase)
		synctest.Test(t, func(t *testing.T) {
			j := p.start(t, pinned, &ackClock{at: ackBase}, true, plainConflict)
			defer j.stop()
			j.at(2 * time.Second)
			j.mustWait("after the old grace period")
			kept := cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: ackBase.Add(1800 * time.Second), Waiting: true}
			p.wantFile("while waiting", kept)
			p.endIntent("pendinga01")
			j.at(2*time.Second + ackTick)
			if end := j.mustEnd("one look after the pending join went"); end.session != "" || end.code != contract.CodeStateConflict || j.s.terminalStep != "" {
				t.Fatalf("join ended with session %q, code %q and step %q", end.session, end.code, j.s.terminalStep)
			}
			kept.Waiting = false
			p.wantFile("while the record remains", kept)
		})
	})
}

// Whole-diff review, round 2, finding 3. Risk guarded (rule 1): the pending
// join goes while the journal is read, on the tick that would report expiry or
// send the notification. The read just before either sees it gone, and the
// wait ends the ordinary way: no replay command and no notification.
func TestAckWaitPendingJoinGoesDuringLookup(t *testing.T) {
	for _, test := range []struct {
		name  string
		look  int32 // the lookup under which the pending join goes
		at    time.Duration
		reply ackReply
	}{
		{"expiry tick", 1, 0, namesIntent(contract.CodeStateConflict, intentID, "awaiting_acknowledgement", ackBase.Add(-time.Second))},
		{"needs_action tick", 5, time.Second, plainConflict},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.record(ackA, conversation, intentID, ackBase)
			var looks atomic.Int32
			real := findUnfinishedAck
			seam(t, &findUnfinishedAck, func(l *cli.Local, conv, origin, intent string) (cli.UnfinishedAck, bool, error) {
				ack, found, err := real(l, conv, origin, intent)
				if origin != "" && looks.Add(1) == test.look {
					p.endIntent("pendinga01")
				}
				return ack, found, err
			})
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, true, test.reply)
				defer j.stop()
				j.at(test.at)
				end := j.mustEnd("in the look that finds the pending join gone")
				if end.session != "" || end.code != contract.CodeStateConflict || j.s.terminalStep != "" || len(j.notices()) != 0 || j.stderr.String() != "" {
					t.Fatalf("join ended with session %q, code %q, step %q, %d notifications and stderr %q",
						end.session, end.code, j.s.terminalStep, len(j.notices()), j.stderr.String())
				}
			})
		})
	}
}

// Fails before D113. Risk guarded (FR-006, FR-007): attach reports "needs
// action" only after the record's lock was free on two checks at least 1
// second apart with nothing else between them, reads the record again before
// it notifies, and notifies once per record.
func TestAckWaitNeedsAction(t *testing.T) {
	deadline := ackBase.Add(1800 * time.Second)
	type run struct {
		t *testing.T
		p *ackProfile
		j *ackJoin
	}
	// none fails when a notification or stderr line exists at d.
	none := func(r run, d time.Duration, why string) {
		r.t.Helper()
		r.j.at(d)
		if notes := r.j.notices(); len(notes) != 0 || r.j.stderr.String() != "" {
			r.t.Fatalf("%s: attach notified at %v (%d notifications, stderr %q)", why, d, len(notes), r.j.stderr.String())
		}
	}
	// first fails unless the one notification for ref appears exactly at d.
	first := func(r run, d time.Duration, ref string) {
		r.t.Helper()
		none(r, d-time.Millisecond, "before two free checks a second apart")
		r.j.at(d)
		notes := r.j.notices()
		if len(notes) != 1 {
			r.t.Fatalf("attach sent %d notifications at %v, want 1", len(notes), d)
		}
		checkAckNote(r.t, notes[0], ref, deadline)
		r.j.at(d + 20*time.Second)
		if notes := r.j.notices(); len(notes) != 1 || r.j.stderr.String() != ackNoticeText+replayCommand(ref)+"\n" {
			r.t.Fatalf("the notification was repeated: %d notifications, stderr %q", len(notes), r.j.stderr.String())
		}
		r.j.mustWait("after the notification")
	}
	for _, test := range []struct {
		name string
		run  func(r run)
		// lookup, when set, wraps the lookup; n counts the calls. A nil run takes
		// the record's lock before attach starts.
		lookup func(p *ackProfile, n int32, real func() (cli.UnfinishedAck, bool, error)) (cli.UnfinishedAck, bool, error)
	}{
		{"lock held", nil, nil},
		// The checks are at 0 and every 250 ms. The one at 750 ms is free for the first time less than a second ago.
		{"free once, then twice", func(r run) { first(r, time.Second, ackA) }, nil},
		{"free, held, then free", func(r run) {
			r.j.at(300 * time.Millisecond)
			stop := r.p.work(ackA) // seen held at 500 ms
			r.j.at(600 * time.Millisecond)
			stop() // free again from the check at 750 ms
			first(r, 1750*time.Millisecond, ackA)
		}, nil},
		{"another record between two free checks", func(r run) {
			r.j.at(300 * time.Millisecond)
			r.p.record(ackB, conversation, intentID, ackBase.Add(time.Minute)) // B is seen at 500 ms
			r.j.at(600 * time.Millisecond)
			r.p.finish(ackB) // A is seen again from 750 ms; B was free only once
			first(r, 1750*time.Millisecond, ackA)
		}, nil},
		{"a busy lookup between two free checks", func(r run) { first(r, 1750*time.Millisecond, ackA) },
			func(_ *ackProfile, n int32, real func() (cli.UnfinishedAck, bool, error)) (cli.UnfinishedAck, bool, error) {
				if n == 2 || n == 3 { // the checks at 250 and 500 ms
					return cli.UnfinishedAck{}, false, contract.Refuse(contract.CodeBusy)
				}
				return real()
			}},
		{"the lock is taken just before the notification", func(r run) {
			// The check at 1 second is free; the record is read again and is held.
			none(r, 2*time.Second, "after the record was read again and found held")
			// Held until just after the check at 2 seconds: free again from 2250 ms.
			first(r, 3250*time.Millisecond, ackA)
		}, func(p *ackProfile, n int32, real func() (cli.UnfinishedAck, bool, error)) (cli.UnfinishedAck, bool, error) {
			ack, found, err := real()
			if n == 5 { // the check at 1 second: a replay takes the lock right after it
				stop := p.work(ackA)
				time.AfterFunc(1100*time.Millisecond, stop)
			}
			return ack, found, err
		}},
		// Each lookup takes 400 ms: they run over 0 to 400, 650 to 1050, 1300 to 1700 and 1950 to 2350 ms.
		// The first counts from its end and the newest from its start, so only the fourth spans a second.
		{"a slow lookup does not stretch the gap", func(r run) { first(r, 2350*time.Millisecond, ackA) },
			func(_ *ackProfile, _ int32, real func() (cli.UnfinishedAck, bool, error)) (cli.UnfinishedAck, bool, error) {
				ack, found, err := real()
				time.Sleep(400 * time.Millisecond)
				return ack, found, err
			}},
		{"the record names another intent when it is read again", func(r run) {
			r.j.at(time.Second + ackTick) // the next look finds no record of this intent
			if end := r.j.mustEnd("after the record changed"); end.session != "" || end.code != contract.CodeStateConflict {
				r.t.Fatalf("join ended with session %q and code %q", end.session, end.code)
			}
			if notes := r.j.notices(); len(notes) != 0 || r.j.stderr.String() != "" {
				r.t.Fatalf("attach notified for a record of another intent (%d notifications, stderr %q)", len(notes), r.j.stderr.String())
			}
		}, func(p *ackProfile, n int32, real func() (cli.UnfinishedAck, bool, error)) (cli.UnfinishedAck, bool, error) {
			ack, found, err := real()
			if n == 5 { // the check at 1 second saw this intent's record; then the file names another intent
				p.record(ackA, conversation, scopedIntent, ackBase)
			}
			return ack, found, err
		}},
		// Guard for the last conversation read before the notification: the session is
		// saved in the look that reaches needs action, while the record is still unfinished.
		{"the session is saved just before the notification", func(r run) {
			none(r, time.Second, "with a session saved")
			r.j.mustAdopt("in the look that would have notified")
		}, func(p *ackProfile, n int32, real func() (cli.UnfinishedAck, bool, error)) (cli.UnfinishedAck, bool, error) {
			ack, found, err := real()
			if n == 5 { // the look at 1 second
				p.saveSession()
			}
			return ack, found, err
		}},
		{"a new record after a notification", func(r run) {
			r.j.at(time.Second)
			if notes := r.j.notices(); len(notes) != 1 {
				r.t.Fatalf("attach sent %d notifications for A", len(notes))
			}
			r.j.at(1100 * time.Millisecond)
			r.p.record(ackB, conversation, intentID, ackBase.Add(time.Minute)) // seen from 1250 ms
			r.j.at(2250*time.Millisecond - time.Millisecond)
			if notes := r.j.notices(); len(notes) != 1 {
				r.t.Fatalf("attach notified for B after one free check (%d notifications)", len(notes))
			}
			r.j.at(2250 * time.Millisecond)
			notes := r.j.notices()
			if len(notes) != 2 {
				r.t.Fatalf("attach sent %d notifications, want one for each record", len(notes))
			}
			checkAckNote(r.t, notes[0], ackA, deadline)
			checkAckNote(r.t, notes[1], ackB, deadline)
			r.p.wantFile("on B", cli.AttachWait{Intent: intentID, Attempt: ackB, Deadline: deadline, Waiting: true})
			// B's replay ends with an unknown outcome and A is the newest again: neither is repeated.
			r.p.finish(ackB)
			r.j.at(30 * time.Second)
			stderr := r.j.stderr.String()
			if len(r.j.notices()) != 2 || ackNoticeLines(stderr, ackA) != 1 || ackNoticeLines(stderr, ackB) != 1 || strings.Count(stderr, "\n") != 2 {
				r.t.Fatalf("a notification was repeated: %d notifications, stderr %q", len(r.j.notices()), stderr)
			}
		}, nil},
		{"an uncertain replay returns to needs action", func(r run) {
			r.j.at(time.Second)
			stop := r.p.work(ackA) // the replay the notification asked for
			r.j.at(5 * time.Second)
			stop() // it ended with an unknown outcome; the record is unfinished and free again
			r.j.at(30 * time.Second)
			if notes := r.j.notices(); len(notes) != 1 || ackNoticeLines(r.j.stderr.String(), ackA) != 1 {
				r.t.Fatalf("the notification was repeated for the same record: %d notifications", len(notes))
			}
			r.j.mustWait("after the uncertain replay")
		}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.record(ackA, conversation, intentID, ackBase)
			if test.lookup != nil {
				var looks atomic.Int32
				real := findUnfinishedAck
				seam(t, &findUnfinishedAck, func(l *cli.Local, conv, origin, intent string) (cli.UnfinishedAck, bool, error) {
					return test.lookup(p, looks.Add(1), func() (cli.UnfinishedAck, bool, error) { return real(l, conv, origin, intent) })
				})
			}
			if test.run == nil {
				p.work(ackA)
			}
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, true, plainConflict)
				defer j.stop()
				if test.run == nil {
					none(run{t, p, j}, 30*time.Second, "while a process works on the record")
					j.mustWait("while a process works on the record")
					return
				}
				test.run(run{t, p, j})
			})
		})
	}
}

// Fails before D113. Risk guarded (FR-007): the needs-action notification is
// delivered once whatever the provider does with it, and a provider that
// stopped reading can't delay the pick-up of the session.
func TestAckWaitNotificationDelivery(t *testing.T) {
	deadline := ackBase.Add(1800 * time.Second)
	read := func(t *testing.T, j *ackJoin) outputLine {
		t.Helper()
		select {
		case line := <-j.s.peer.out:
			return line
		case <-time.After(time.Millisecond):
			t.Fatalf("attach offers no notification at %v", time.Since(j.began))
			return outputLine{}
		}
	}
	quiet := func(t *testing.T, j *ackJoin, d time.Duration, why string) {
		t.Helper()
		select {
		case <-j.s.peer.out:
			t.Fatalf("%s: attach sent the notification again", why)
		case <-time.After(d):
		}
	}
	note := func(line outputLine) ackNote {
		params := line.message.Params.(object)
		return ackNote{params["content"].(string), params["meta"].(map[string]string)}
	}
	oneLine := func(t *testing.T, j *ackJoin) {
		t.Helper()
		if stderr := j.stderr.String(); stderr != ackNoticeText+replayCommand(ackA)+"\n" {
			t.Fatalf("stderr is %q, want the notification text once", stderr)
		}
	}
	for _, test := range []struct {
		name string
		run  func(t *testing.T, p *ackProfile, j *ackJoin)
	}{
		{"a line the writer did not accept is sent again", func(t *testing.T, p *ackProfile, j *ackJoin) {
			// Nobody reads. The first send, offered at 1 second, gives up at 11. The
			// looks then fall at 10.85 and 11.1 seconds, so at 11.05 nothing is on offer.
			j.at(11*time.Second + 50*time.Millisecond)
			select {
			case <-j.s.peer.out:
				t.Fatal("the first offer was still pending 10 seconds after it was made")
			default:
			}
			j.at(12 * time.Second)
			oneLine(t, j)
			line := read(t, j)
			close(line.written)
			checkAckNote(t, note(line), ackA, deadline)
			quiet(t, j, 60*time.Second, "after the writer accepted it")
			oneLine(t, j)
		}},
		{"a line accepted but written late is delivered once", func(t *testing.T, p *ackProfile, j *ackJoin) {
			j.at(time.Second)
			line := read(t, j) // accepted at once, not written yet
			checkAckNote(t, note(line), ackA, deadline)
			quiet(t, j, 30*time.Second, "while the accepted line is unwritten")
			close(line.written) // written 30 seconds late
			quiet(t, j, 30*time.Second, "after the late write")
			oneLine(t, j)
		}},
		{"a provider that stopped reading does not delay the pick-up", func(t *testing.T, p *ackProfile, j *ackJoin) {
			j.at(3 * time.Second) // the notification has been on offer for 2 seconds
			oneLine(t, j)
			p.saveSession()
			j.at(3*time.Second + ackTick)
			j.mustAdopt("one look after the save, with the notification unread")
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			p.record(ackA, conversation, intentID, ackBase)
			// The lookup at 5 seconds takes 100 ms, which moves every later look off the
			// instant at which the first send gives up.
			real := findUnfinishedAck
			var looks atomic.Int32
			seam(t, &findUnfinishedAck, func(l *cli.Local, conv, origin, intent string) (cli.UnfinishedAck, bool, error) {
				if looks.Add(1) == 21 {
					time.Sleep(100 * time.Millisecond)
				}
				return real(l, conv, origin, intent)
			})
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, false, plainConflict)
				defer j.stop()
				test.run(t, p, j)
			})
		})
	}
}

// Risk guarded (D113, lookups): the newest-match lookup's busy refusal means
// "look again". It never ends the wait and never counts as "no record", even
// after the grace period.
func TestAckWaitBusyLookupLooksAgain(t *testing.T) {
	for _, test := range []struct {
		name     string
		reply    ackReply
		want     string
		deadline time.Time
	}{
		{"waiting on the pin", plainConflict, intentID, ackBase.Add(1800 * time.Second)},
		{"choosing the joined intent the reply names", namesIntent(contract.CodeChoiceRequired, scopedIntent, "joined", time.Time{}), scopedIntent, fixtureDeadline},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			if test.want == scopedIntent {
				p.pendingJoin(scopedIntent, "pendingb01")
			}
			p.record(ackA, conversation, test.want, ackBase)
			var looks atomic.Int32
			real := findUnfinishedAck
			seam(t, &findUnfinishedAck, func(l *cli.Local, conv, origin, intent string) (cli.UnfinishedAck, bool, error) {
				if looks.Add(1) <= 10 { // busy until 2 seconds after the conflict
					return cli.UnfinishedAck{}, false, contract.Refuse(contract.CodeBusy)
				}
				return real(l, conv, origin, intent)
			})
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, true, test.reply)
				defer j.stop()
				j.at(2 * time.Second)
				j.mustWait("while the lookup is busy, past the grace period")
				p.wantNoFile("before a record was seen")
				j.at(3 * time.Second)
				j.mustWait("after the lookup found the record")
				p.wantFile("after the lookup found the record", cli.AttachWait{Intent: test.want, Attempt: ackA, Deadline: test.deadline, Waiting: true})
			})
		})
	}
}

// Risk guarded (D113, "the wait file"): a record or wait file that can't be
// read ends attach with its own refusal. It is never "no record", and an
// unreadable wait file matters only when the wait needs it.
func TestAckWaitUnreadableState(t *testing.T) {
	corruptWait := func(p *ackProfile) {
		writeOwnerFile(p.t, filepath.Join(p.state, "attach", conversation+".wait"), []byte(`{"schema_version":1}`))
	}
	for _, test := range []struct {
		name  string
		setup func(p *ackProfile)
		want  contract.Code
		at    time.Duration
	}{
		{"malformed record", func(p *ackProfile) { writeOwnerFile(p.t, p.recordFile(ackA), []byte(`{"schema_version":1}`)) }, contract.CodeRecordCorrupt, 0},
		{"malformed wait file", func(p *ackProfile) {
			p.record(ackA, conversation, intentID, ackBase)
			corruptWait(p)
		}, contract.CodeRecordCorrupt, 0},
		{"unsafe wait file", func(p *ackProfile) {
			if runtime.GOOS == "windows" {
				p.t.Skip("file modes do not exist")
			}
			p.record(ackA, conversation, intentID, ackBase)
			must(p.t, p.local.WriteAttachWait(cli.AttachWait{Conversation: conversation, Intent: intentID, Attempt: ackA, Deadline: ackBase}))
			must(p.t, os.Chmod(filepath.Join(p.state, "attach", conversation+".wait"), 0644))
		}, contract.CodeUnsafeLocation, 0},
		// Guard: with no record the wait never needs the file, and the conflict ends as before.
		{"malformed wait file and no record", corruptWait, contract.CodeStateConflict, time.Second},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			test.setup(p)
			synctest.Test(t, func(t *testing.T) {
				j := p.start(t, pinned, &ackClock{at: ackBase}, true, plainConflict)
				defer j.stop()
				j.at(test.at)
				if end := j.mustEnd("at the look that needs the state"); end.session != "" || end.code != test.want {
					t.Fatalf("join ended with session %q and code %q, want %q", end.session, end.code, test.want)
				}
			})
		})
	}
}

// ackAttach is a whole attach process on real time, with a scaled second,
// whose first join read gets a conflict.
type ackAttach struct {
	*ackProfile
	peer       *testPeer
	conflicted chan time.Time
}

func (p *ackProfile) attach(t *testing.T, second time.Duration, conflict ackReply) *ackAttach {
	t.Helper()
	a := &ackAttach{ackProfile: p, conflicted: make(chan time.Time, 16)}
	p.bus.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Operation != "session.join" {
			p.bus.normal(w, r, req)
			return
		}
		p.bus.reply(w, req, conflict.code, conflict.data)
		a.conflicted <- time.Now()
	})
	a.peer = p.bus.startPeer(t, second)
	return a
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	for !ok() {
		if !wait(ctx, 2*time.Millisecond) {
			t.Fatalf("waiting for %s", what)
		}
	}
}

// Fails before D113: attach exited with state_conflict one attach second
// after the conflict. Risk guarded (FR-001, FR-002, FR-007, NFR-003): the
// same attach process waits, tells the agent what to run, sends nothing to
// the bus, and goes live on the session saved later.
func TestAckWaitAttachGoesLiveOnLateSession(t *testing.T) {
	const second = 100 * time.Millisecond
	p := newAckProfile(t, false)
	p.bus.policy(1, 2)
	created := time.Now().Truncate(time.Millisecond)
	p.record(ackA, conversation, intentID, created)
	a := p.attach(t, second, plainConflict)
	a.peer.handshake()
	conflict := <-a.conflicted
	requests := len(p.bus.snapshot())

	// Nobody works on the record, so the one notification names the replay.
	msg := a.peer.next()
	want := object{"code": "acknowledgement_unsettled", "conversation": conversation,
		"deadline": contract.FormatTime(created.Add(1800 * time.Second)), "command": replayCommand(ackA)}
	if msg.Method != "notifications/claude/channel" || msg.Params.Content != ackNoticeText+replayCommand(ackA) || !reflect.DeepEqual(msg.Params.Meta, want) {
		t.Fatalf("notification %q %v", msg.Params.Content, msg.Params.Meta)
	}
	time.Sleep(time.Until(conflict.Add(3 * second))) // the old grace period was one attach second
	select {
	case code := <-a.peer.result:
		t.Fatalf("attach exited with %d after the old grace period, before the session was saved", code)
	default:
	}
	p.wantFile("while waiting", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: created.Add(1800 * time.Second), Waiting: true})
	if got := len(p.bus.snapshot()); got != requests {
		t.Fatalf("attach sent %d bus requests while it waited", got-requests)
	}

	p.saveSession()
	p.finish(ackA)
	confirmation(t, a.peer.next()) // this process showed no nonce, so it asks for confirmation as a live session does
	p.bus.await("session.refresh", "", 1)
	must(t, a.peer.input.Close())
	stderr := a.peer.finish(0, p.bus)
	if stderr != ackNoticeText+replayCommand(ackA)+"\n" {
		t.Fatalf("stderr %q, want the notification text once", stderr)
	}
	if joins := len(p.bus.requestsFor("session.join", "")); joins != 1 {
		t.Fatalf("attach sent %d join reads", joins)
	}
}

// Guard (FR-003, NFR-002, SC-004): with no record, each of the three
// conflict replies ends attach with the same code, channel report and stderr
// as before D113, about one attach second after the conflict.
func TestAckWaitAttachRealConflictUnchanged(t *testing.T) {
	const second = 200 * time.Millisecond
	for _, test := range []struct {
		name          string
		reply         ackReply
		message, next string
	}{
		{"state conflict", plainConflict, "The object's current state does not allow this change.", "Read the current state, decide, and send a new request."},
		{"joined without a session", namesIntent(contract.CodeChoiceRequired, intentID, "joined", time.Time{}),
			"A decision is needed before this can go ahead; no session or launch was created.", "Re-run with one of the commands in data.choices."},
		{"base capability", ackReply{contract.CodeForbidden, object{"capability": "base"}},
			"The credential does not allow this action on this resource.", "Ask the operator or lead for the capability in data.capability."},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, false)
			// Neither belongs to this conversation and intent.
			p.record(ackA, otherConversation, intentID, time.Now())
			p.record(ackB, conversation, scopedIntent, time.Now())
			a := p.attach(t, second, test.reply)
			a.peer.handshake()
			conflict := <-a.conflicted
			msg := a.peer.next()
			elapsed := time.Since(conflict)
			line := "agent-bus: " + string(test.reply.code) + ": " + test.message + " Next: " + test.next
			meta := object{"code": string(test.reply.code), "message": test.message, "next_step": test.next}
			if msg.Params.Content != line || !reflect.DeepEqual(msg.Params.Meta, meta) {
				t.Fatalf("terminal report %q %v", msg.Params.Content, msg.Params.Meta)
			}
			if elapsed < second-20*time.Millisecond || elapsed > second+time.Second {
				t.Fatalf("attach reported the conflict %v after it, want about %v", elapsed, second)
			}
			if stderr := a.peer.finish(2, p.bus); stderr != line+"\n" {
				t.Fatalf("stderr %q", stderr)
			}
			p.wantNoFile("after a real conflict")
			if joins := len(p.bus.requestsFor("session.join", "")); joins != 1 {
				t.Fatalf("attach sent %d join reads", joins)
			}
		})
	}
}

// Fails before D113. Risk guarded (FR-005, D100): at the deadline the
// terminal channel report and the stderr line name the exact replay command
// in place of the catalogue next step, and a restart expires at once with the
// same report.
func TestAckWaitAttachExpiryReport(t *testing.T) {
	p := newAckProfile(t, false)
	created := time.Now().Add(-1801 * time.Second).Truncate(time.Millisecond) // the fallback deadline passed a second ago
	p.record(ackA, conversation, intentID, created)
	line := conflictLine + replayCommand(ackA)
	meta := object{"code": "state_conflict", "message": "The object's current state does not allow this change.", "next_step": replayCommand(ackA)}
	for _, run := range []string{"first attach", "restart"} {
		a := p.attach(t, 50*time.Millisecond, plainConflict)
		a.peer.handshake()
		msg := a.peer.next()
		if msg.Method != "notifications/claude/channel" || msg.Params.Content != line || !reflect.DeepEqual(msg.Params.Meta, meta) {
			t.Fatalf("%s: terminal report %q %v", run, msg.Params.Content, msg.Params.Meta)
		}
		if stderr := a.peer.finish(2, p.bus); stderr != line+"\n" {
			t.Fatalf("%s: stderr %q", run, stderr)
		}
		p.wantFile(run, cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: created.Add(1800 * time.Second), Waiting: false})
	}
}

// Risk guarded (D113, "the wait file"; FR-009): right after attach takes the
// conversation lock, before the handshake, it marks the wait file as not
// waiting, and removes it when no unfinished acknowledgement remains for its
// intent. An unreadable file does not stop an attach that has a saved
// session.
func TestAckWaitStartupResetsFile(t *testing.T) {
	deadline := time.Now().Add(time.Hour).Truncate(time.Millisecond)
	stale := cli.AttachWait{Conversation: conversation, Intent: intentID, Attempt: ackA, Deadline: deadline, Waiting: true}
	path := func(p *ackProfile) string { return filepath.Join(p.state, "attach", conversation+".wait") }
	// check runs while attach replaces or removes the file. On Windows a read can
	// fail at that moment, so a failed read isn't the result yet: look again.
	for _, test := range []struct {
		name        string
		withSession bool
		setup       func(p *ackProfile)
		check       func(p *ackProfile) bool
	}{
		{"no record, no session", false, func(p *ackProfile) { must(p.t, p.local.WriteAttachWait(stale)) },
			func(p *ackProfile) bool {
				_, found, err := p.local.ReadAttachWait(conversation)
				return err == nil && !found
			}},
		{"no record, saved session", true, func(p *ackProfile) { must(p.t, p.local.WriteAttachWait(stale)) },
			func(p *ackProfile) bool {
				_, found, err := p.local.ReadAttachWait(conversation)
				return err == nil && !found
			}},
		{"record remains, saved session", true, func(p *ackProfile) {
			must(p.t, p.local.WriteAttachWait(stale))
			p.record(ackA, conversation, intentID, time.Now())
		}, func(p *ackProfile) bool {
			got, found, err := p.local.ReadAttachWait(conversation)
			return err == nil && found && !got.Waiting && got.Deadline.Equal(deadline) && got.Attempt == ackA && got.Intent == intentID
		}},
		{"unreadable file, saved session", true, func(p *ackProfile) { writeOwnerFile(p.t, path(p), []byte(`{"schema_version":1}`)) },
			func(p *ackProfile) bool {
				raw, err := os.ReadFile(path(p))
				return err == nil && string(raw) == `{"schema_version":1}`
			}},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newAckProfile(t, test.withSession)
			p.bus.policy(30, 30)
			test.setup(p)
			a := p.attach(t, 50*time.Millisecond, plainConflict)
			// Before the handshake: the reset does not wait for the provider.
			eventually(t, "the wait file reset", func() bool { return test.check(p) })
			a.peer.handshake()
			if !test.withSession {
				a.peer.next() // the terminal report of the real conflict
				a.peer.finish(2, p.bus)
				p.wantNoFile("after the real conflict")
				return
			}
			confirmation(t, a.peer.next()) // attach is live on the saved session
			must(t, a.peer.input.Close())
			a.peer.finish(0, p.bus)
			if !test.check(p) {
				t.Fatal("the wait file changed after the reset")
			}
		})
	}
}

// Risk guarded (D113, "the wait file"): the join starts only after the reset
// at startup has finished. Otherwise a slow reset could mark a wait that has
// already begun as not waiting, or remove its file.
func TestAckWaitStartupResetComesBeforeJoin(t *testing.T) {
	const second = 50 * time.Millisecond
	p := newAckProfile(t, false)
	deadline := time.Now().Add(time.Hour).Truncate(time.Millisecond)
	p.record(ackA, conversation, intentID, time.Now())
	p.work(ackA)
	must(t, p.local.WriteAttachWait(cli.AttachWait{Conversation: conversation, Intent: intentID, Attempt: ackA, Deadline: deadline, Waiting: true}))
	reading, held := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(held) })
	var reads atomic.Int32
	real := readAttachWait
	seam(t, &readAttachWait, func(l *cli.Local, conv string) (cli.AttachWait, bool, error) {
		if reads.Add(1) == 1 { // the read at startup
			close(reading)
			<-held
		}
		return real(l, conv)
	})
	// Reading the file only after the write has finished also keeps the test
	// from reading while Windows replaces it.
	waiting := make(chan struct{}, 1)
	write := writeAttachWait
	seam(t, &writeAttachWait, func(l *cli.Local, wait cli.AttachWait) error {
		err := write(l, wait)
		if err == nil && wait.Waiting {
			select {
			case waiting <- struct{}{}:
			default:
			}
		}
		return err
	})
	a := p.attach(t, second, plainConflict)
	t.Cleanup(release)
	a.peer.handshake()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	awaitEvent(t, ctx, reading, "the startup read of the wait file")
	time.Sleep(4 * second)
	if got := len(p.bus.snapshot()); got != 0 {
		t.Fatalf("attach sent %d bus requests before the wait file reset finished", got)
	}
	release()
	awaitEvent(t, ctx, a.conflicted, "the conflict")
	awaitEvent(t, ctx, waiting, "the wait to begin")
	p.wantFile("while waiting, after the reset", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: deadline, Waiting: true})
	must(t, a.peer.input.Close())
	a.peer.finish(0, p.bus)
	p.wantFile("after the provider closed attach", cli.AttachWait{Intent: intentID, Attempt: ackA, Deadline: deadline, Waiting: false})
}

// Risk guarded (C-005, D106): the wait file work at startup must not extend
// the handshake bound. It is held past the bound here: attach must still time
// out, counted from when it took the conversation lock. A fast file read
// would pass even if the timer started late or nothing could act on it.
func TestAckWaitStartupKeepsHandshakeBound(t *testing.T) {
	startLocal(t)
	held := make(chan time.Time, 1)
	original := holdConversation
	seam(t, &holdConversation, func(local *cli.Local, conv string, wait time.Duration) (func() error, error) {
		release, err := original(local, conv, wait)
		if err == nil {
			held <- time.Now()
		}
		return release, err
	})
	reading, unheld, returned := make(chan struct{}), make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(unheld) })
	seam(t, &readAttachWait, func(*cli.Local, string) (cli.AttachWait, bool, error) {
		defer close(returned)
		close(reading)
		<-unheld
		return cli.AttachWait{}, false, nil
	})
	p := startPeer(t, boundSecond)
	t.Cleanup(release) // runs before the peer's cleanup, so a failure here can't leave attach held
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	start := awaitEvent(t, ctx, held, "conversation lock")
	awaitEvent(t, ctx, reading, "the startup read of the wait file")
	select {
	case <-p.scanned:
	case <-time.After(time.Until(start.Add(providerBound + 2*time.Second))):
		t.Fatal("attach still running after the handshake deadline while the wait file read is held")
	}
	if end := time.Now(); end.Before(start.Add(providerBound)) || end.After(start.Add(providerBound+2*time.Second)) {
		t.Fatal("attach exited outside the expected handshake window")
	}
	if p.finish(2) != timeoutLine {
		t.Fatal("stderr did not contain exactly the catalogue timeout line")
	}
	release()
	<-returned
}

// Risk guarded (T017): MainWithTiming runs attach on the caller's unit, so an
// acceptance test can shorten the grace period and the wait's looks. Zero
// keeps one second.
func TestAttachTimingUnit(t *testing.T) {
	const second = 50 * time.Millisecond
	p := newAckProfile(t, false)
	conflicted := make(chan time.Time, 1)
	p.bus.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		p.bus.reply(w, req, contract.CodeStateConflict, nil)
		conflicted <- time.Now()
	})
	in, input := io.Pipe()
	defer input.Close()
	var stdout, stderr lockedBuffer
	done := make(chan int, 1)
	go func() {
		done <- MainWithTiming([]string{"attach", "--conversation", conversation}, in, &stdout, &stderr, AttachTiming{Unit: second})
	}()
	_, err := input.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"))
	must(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	conflict := awaitEvent(t, ctx, conflicted, "the conflict")
	if code := awaitEvent(t, ctx, done, "attach exit"); code != 2 {
		t.Fatalf("attach exited %d", code)
	}
	// One unit of grace and one of writer grace at most; a real second each would take 2 seconds.
	if elapsed := time.Since(conflict); elapsed < second-10*time.Millisecond || elapsed > 900*time.Millisecond {
		t.Fatalf("attach ended %v after the conflict, want about %v", elapsed, second)
	}
}
