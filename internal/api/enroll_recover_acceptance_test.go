package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// enrollRetained lists the acknowledgement attempts in the fixture's journal.
func enrollRetained(t *testing.T) []string {
	t.Helper()
	return enrollRecords(t, "governance.acknowledge")
}

// enrollRecords lists the attempts of one operation in the fixture's journal.
func enrollRecords(t *testing.T, operation string) []string {
	t.Helper()
	dir := filepath.Join(os.Getenv("XDG_STATE_HOME"), "agent-bus", "attempts")
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	var refs []string
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		attachMust(t, err)
		var a struct{ Operation string }
		attachMust(t, json.Unmarshal(raw, &a))
		if a.Operation == operation {
			refs = append(refs, strings.TrimSuffix(entry.Name(), ".json"))
		}
	}
	return refs
}

// Risk (agent-bus#270): a refused replay that says nothing about the original
// request deletes the only record that recovers a committed session.
func TestEnrollAdvanceKeepsRecoveryRecord(t *testing.T) {
	// The first bare call defaulted to worker in the only project; D107 names that
	// default on every command it hands back.
	rerun := "agent-bus enroll advance --conversation " + attachConversation + " --project example-project --role worker"
	refuse := func(w http.ResponseWriter, refusal *contract.Refusal) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(contract.HTTPStatus(refusal.Code, 0))
		_, _ = w.Write(contract.RefusalEnvelope("governance.acknowledge", refusal))
	}
	// The next acknowledgement reply is replaced once; later ones pass.
	once := func(f *attachAcceptance, replace func(http.ResponseWriter)) {
		done := false
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path != acknowledgePath || done {
				return false
			}
			done = true
			replace(w)
			return true
		}
	}
	setBase := func(t *testing.T, f *attachAcceptance, base map[string]string) {
		t.Helper()
		path := filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json")
		raw, err := platform.ReadFile(path)
		attachMust(t, err)
		var store map[string]json.RawMessage
		attachMust(t, json.Unmarshal(raw, &store))
		store["base"], err = json.Marshal(base)
		attachMust(t, err)
		raw, err = json.Marshal(store)
		attachMust(t, err)
		attachMust(t, platform.WriteAtomic(path, raw, 0600))
	}

	for _, tc := range []struct {
		name string
		code contract.Code
		// command is the exact next command; empty leaves it to the replay.
		command string
		disturb func(*testing.T, *attachAcceptance) (contract.Code, string)
		restore func(*testing.T, *attachAcceptance)
	}{
		{name: "busy", code: contract.CodeBusy, command: rerun, disturb: func(t *testing.T, f *attachAcceptance) (contract.Code, string) {
			// A busy reply without a retry delay is malformed and reads as outcome_unknown.
			once(f, func(w http.ResponseWriter) {
				w.Header().Set("Retry-After", "1")
				refuse(w, &contract.Refusal{Code: contract.CodeBusy, RetryAfter: 1})
			})
			got := runEnrollAdvance(t, f, attachConversation)
			if got.NextStep == nil {
				t.Fatalf("busy replay carried no next step: %s", got)
			}
			return got.Code, got.NextStep.Command
		}},
		{name: "interrupted_before_first_byte", code: contract.CodeInterrupted, command: rerun, disturb: func(t *testing.T, f *attachAcceptance) (contract.Code, string) {
			before := requestCount(f)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			_, err := cli.NewClient(f.local, f.clock).EnrollAdvance(ctx, map[string]string{"conversation": attachConversation}, nil)
			refusal, ok := errors.AsType[*contract.Refusal](err)
			if !ok || requestCount(f) != before {
				t.Fatalf("interrupted run sent %d requests: %v", requestCount(f)-before, err)
			}
			return refusal.Code, refusal.Command
		}},
		{name: "unauthenticated", code: contract.CodeUnauthenticated, disturb: func(t *testing.T, f *attachAcceptance) (contract.Code, string) {
			once(f, func(w http.ResponseWriter) { refuse(w, contract.Refuse(contract.CodeUnauthenticated)) })
			return runEnrollAdvance(t, f, attachConversation).Code, ""
		}},
		{name: "another_agents_credential", code: contract.CodeNotFound, disturb: func(t *testing.T, f *attachAcceptance) (contract.Code, string) {
			const registration, other = "example-other-registration", "example-other-base"
			f.ok(f.post("identity/issue", wiringOperator, "issue-other", map[string]any{
				"bearer_sha256": wiringHash(registration), "max_registrations": 1, "expires_in_seconds": 600,
			}), 201, nil)
			f.ok(f.post("identity/register", registration, "register-other", map[string]any{
				"bearer_sha256": wiringHash(other), "machine": "example-workstation",
				"provider": "claude_code", "model": "example-model", "capabilities_declared": []string{},
			}), 201, nil)
			var base op.Principal
			attachMust(t, f.store.View(func(tx *storage.Tx) error {
				var err error
				base, err = f.h.app.Authenticator.Lookup(tx, op.Base, other)
				return err
			}))
			setBase(t, f, map[string]string{"id": base.CredentialID, "agent": base.AgentID, "bearer": other})
			return runEnrollAdvance(t, f, attachConversation).Code, ""
		}, restore: func(t *testing.T, f *attachAcceptance) {
			setBase(t, f, f.storeSeed["base"].(map[string]string))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAttachAcceptance(t)
			f.publishRole(1, false)
			shown := runFirstEnroll(t, f)
			requireEnrollBoundary(t, shown, "acknowledgement")
			session := ""
			once(f, func(w http.ResponseWriter) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{"))
			})
			lost := runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest)
			for _, r := range requestWindow(f, 0) {
				if r.path == acknowledgePath && r.code == contract.CodeOK {
					session = r.data.Session.ID
				}
			}
			retained := enrollRetained(t)
			if lost.Code != contract.CodeOutcomeUnknown || session == "" || len(retained) != 1 {
				t.Fatalf("acknowledgement was not committed then lost with one record (%d): %s", len(retained), lost)
			}

			before := requestCount(f)
			code, command := tc.disturb(t, f)
			if got := enrollRetained(t); len(got) != 1 || got[0] != retained[0] {
				t.Fatalf("the %s replay deleted the only record that recovers the committed session (the run returned %s)", tc.code, code)
			}
			if code != tc.code {
				t.Fatalf("disturbed replay returned %s, want %s", code, tc.code)
			}
			if tc.command != "" && command != tc.command {
				t.Fatalf("next command %q, want %q", command, tc.command)
			}
			for _, r := range requestWindow(f, before) {
				if r.path == "/v1/session/join" {
					t.Fatalf("a join was sent after the %s replay", tc.code)
				}
			}
			state, err := f.local.ReadConversation(attachConversation)
			attachMust(t, err)
			if state.Session != "" || !state.Pending || state.Intent == "" {
				t.Fatalf("the %s replay did not keep the pending bearer", tc.code)
			}
			if tc.restore != nil {
				tc.restore(t, f)
			}

			before = requestCount(f)
			recovered := runEnrollAdvance(t, f, attachConversation)
			requireEnrollBoundary(t, recovered, "channel")
			if recovered.Data.Session == nil || *recovered.Data.Session != session {
				t.Fatal("the later run did not recover the committed session")
			}
			for _, r := range requestWindow(f, before) {
				if r.path == "/v1/session/join" {
					t.Fatal("recovery sent a join")
				}
			}
			enrollAssertOne(t, f)
			if enrollSessionHash(t, f, attachConversation) != enrollJoinHash(t, f) || len(enrollRetained(t)) != 0 {
				t.Fatal("recovered session has a different bearer, or its record was not settled")
			}
		})
	}

	// Guard: after a refusal that keeps the attempt, the run goes on to show the new instructions.
	t.Run("refused_replay_keeps_the_attempt_and_shows_new_instructions", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, false)
		shown := runFirstEnroll(t, f)
		requireEnrollBoundary(t, shown, "acknowledgement")
		// The policy changes after the read, so the acknowledgement mints no session; its refusal is lost.
		// That refusal presented the new digest, so the replay of the old one gets state_conflict.
		changed, lost, newDigest := false, false, ""
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path == "/v1/session/join" && record.data.Intent.State == "awaiting_acknowledgement" && !changed {
				changed = true
				newDigest = f.publishRole(2, false)
			}
			if record.path != acknowledgePath || lost {
				return false
			}
			lost = true
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{"))
			return true
		}
		unknown := runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest)
		if unknown.Code != contract.CodeOutcomeUnknown || !lost || len(enrollRetained(t)) != 1 {
			t.Fatalf("uncommitted acknowledgement was not left uncertain: %s", unknown)
		}
		before := requestCount(f)
		got := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, got, "acknowledgement")
		window := requestWindow(f, before)
		if len(window) != 2 || window[0].path != acknowledgePath || window[0].code != contract.CodeStateConflict || window[0].replay ||
			window[1].path != "/v1/session/join" || window[1].body.Pin == "" {
			t.Fatalf("run did not replay, then reread the pinned intent: %d requests", len(window))
		}
		if got.Data.Instructions == nil || got.Data.Instructions.Digest != newDigest || newDigest == shown.Data.Instructions.Digest {
			t.Fatalf("the same run did not show the new instructions: %s", got)
		}
		// No refusal settles the record: the bus can still run the original request (D117).
		if len(enrollRetained(t)) != 1 {
			t.Fatal("the refused replay did not keep the attempt")
		}
		requireEnrollBoundary(t, runEnrollAdvance(t, f, attachConversation, "--digest", newDigest), "channel")
		if len(enrollRetained(t)) != 0 {
			t.Fatal("the join's other record stayed after the session was saved")
		}
	})
}

// enrollHold stands before the real server. It holds the next request to a
// path, which then never reaches the handler, or loses the next reply, which
// the server has then sent. The client gets a broken body for both.
type enrollHold struct {
	*attachAcceptance
	gate       sync.Mutex
	hold, lose string
	pass       int // requests to the lose path that pass first
	held       []*http.Request
	before     func(*http.Request) // runs before a request reaches the server
}

func newEnrollHold(t *testing.T) *enrollHold {
	t.Helper()
	x := &enrollHold{attachAcceptance: newAttachAcceptance(t)}
	enrollDispatchGate(t, x.attachAcceptance, func(w http.ResponseWriter, r *http.Request) {
		x.gate.Lock()
		hold, lose, before := x.hold == r.URL.Path, x.lose == r.URL.Path && x.pass == 0, x.before
		if x.lose == r.URL.Path && !lose {
			x.pass--
		}
		if hold {
			x.hold = ""
			raw, _ := io.ReadAll(r.Body)
			late := httptest.NewRequest(r.Method, r.URL.Path, bytes.NewReader(raw))
			late.Header = r.Header.Clone()
			x.held = append(x.held, late)
		} else if lose {
			x.lose = ""
		}
		x.gate.Unlock()
		switch {
		case hold:
		case lose:
			x.record(httptest.NewRecorder(), r)
		default:
			if before != nil {
				before(r)
			}
			x.record(w, r)
			return
		}
		_, _ = w.Write([]byte("{"))
	})
	return x
}

// release hands a held request to the server now, and returns its result.
func (x *enrollHold) release(i int) attachRequest {
	x.t.Helper()
	x.record(httptest.NewRecorder(), x.held[i])
	window := requestWindow(x.attachAcceptance, 0)
	return window[len(window)-1]
}

// publishText publishes the worker role with this exact text, so that a later
// revision can have an earlier revision's digest.
func (x *enrollHold) publishText(previous int, text string, approval bool) string {
	x.t.Helper()
	return x.publishRoles(previous, core.RoleEntry{Role: attachRole, Limit: 4, Capacity: 1, NeedsApproval: approval, Instructions: text, Grants: []string{"send", "observe"}})
}

// publishRoles publishes the next revision, and returns the first role's digest.
func (x *enrollHold) publishRoles(previous int, roles ...core.RoleEntry) string {
	x.t.Helper()
	export := x.settingsExport(previous, roles...)
	var plan struct {
		Digest string `json:"project_digest"`
		Roles  []struct{ Digest string }
	}
	x.ok(x.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	x.ok(x.post("governance/publish", wiringOperator, fmt.Sprintf("enroll-text-%d", previous),
		map[string]any{"export": export, "approved_digest": plan.Digest, "expected_revision": previous}), 200, nil)
	return plan.Roles[0].Digest
}

// command runs one command of the real client, and returns its result code.
func (x *enrollHold) command(args ...string) contract.Code {
	x.t.Helper()
	var stdout, stderr bytes.Buffer
	cli.MainWithHandlers(append(args, "--json"), nil, &stdout, &stderr, cli.LocalHandlers(nil, nil, nil, nil, nil, nil))
	assertEnrollSecrets(x.t, x.attachAcceptance, stdout.String()+stderr.String())
	var reply struct{ Code contract.Code }
	attachMust(x.t, json.Unmarshal(stdout.Bytes(), &reply))
	return reply.Code
}

// heldAcknowledgement shows the instructions and acknowledges them. The
// request never reaches the server, so the client keeps one record.
func (x *enrollHold) heldAcknowledgement(scope ...string) (intent, digest string) {
	x.t.Helper()
	if len(scope) == 0 {
		// D134: a first call that names nothing is asked for the project.
		scope = []string{"--project", wiringProject}
	}
	shown := runEnrollAdvance(x.t, x.attachAcceptance, attachConversation, scope...)
	requireEnrollBoundary(x.t, shown, "acknowledgement")
	x.hold = acknowledgePath
	lost := runEnrollAdvance(x.t, x.attachAcceptance, attachConversation, "--digest", shown.Data.Instructions.Digest)
	if lost.Code != contract.CodeOutcomeUnknown || len(x.held) == 0 || len(enrollRetained(x.t)) == 0 {
		x.t.Fatalf("the acknowledgement was not held with a record: %s", lost)
	}
	return shown.Data.Intent.ID, shown.Data.Instructions.Digest
}

// Risk (agent-bus#273, D117): the bus refuses a replay, the client deletes the
// record, and the bus then carries out the original request. The session
// exists, and nothing on this machine can recover it.
func TestEnrollAdvanceRecoversAfterARefusedReplay(t *testing.T) {
	advance := func(x *enrollHold, boundary string) {
		x.t.Helper()
		requireEnrollBoundary(x.t, runEnrollAdvance(x.t, x.attachAcceptance, attachConversation), boundary)
	}
	for _, tc := range []struct {
		name    string
		refused contract.Code
		refuse  func(x *enrollHold, intent, digest string)
		allow   func(x *enrollHold, intent string)
	}{
		{"refused for approval, with the same digest afterwards", contract.CodeChoiceRequired, func(x *enrollHold, _, _ string) {
			x.publishText(2, "Text one.", true)
			advance(x, "approval")
		}, func(x *enrollHold, intent string) {
			// The approval rule is part of the digest, so the rule goes again.
			x.publishText(3, "Text one.", false)
			x.approve(intent)
		}},
		{"refused for a conflict, with the instructions changed and changed back", contract.CodeStateConflict, func(x *enrollHold, intent, digest string) {
			x.publishText(2, "Text two.", false)
			// A second acknowledgement makes the bus present the new text. Its refusal is a first send's.
			x.command("governance", "acknowledge", "--conversation", attachConversation, "--intent", intent, "--digest", digest)
			advance(x, "acknowledgement")
		}, func(x *enrollHold, _ string) { x.publishText(3, "Text one.", false) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newEnrollHold(t)
			x.publishText(1, "Text one.", false)
			intent, digest := x.heldAcknowledgement()
			tc.refuse(x, intent, digest)
			window := requestWindow(x.attachAcceptance, 0)
			if last := slices.IndexFunc(window, func(r attachRequest) bool { return r.path == acknowledgePath }); last < 0 ||
				window[len(window)-2].path != acknowledgePath || window[len(window)-2].code != tc.refused {
				t.Fatalf("the replay was not refused with %s", tc.refused)
			}
			tc.allow(x, intent)
			// Another read of the join makes the bus present the first text again.
			x.post("session/join", wiringBase, "enroll-present-again", map[string]any{
				"conversation_ref": attachConversation, "from_intent": intent, "bearer_sha256": enrollJoinHash(t, x.attachAcceptance)})
			original := x.release(0)
			if original.code != contract.CodeOK || original.data.Session.ID == "" {
				t.Fatalf("the original request returned %s and created no session", original.code)
			}
			recovered := runEnrollAdvance(t, x.attachAcceptance, attachConversation)
			if recovered.Code != contract.CodeOK || recovered.Data.Session == nil || *recovered.Data.Session != original.data.Session.ID {
				t.Fatalf("one enroll advance did not save the session that the bus created: %s", recovered)
			}
			if left := enrollRetained(t); len(left) != 0 {
				t.Fatalf("%d acknowledgement records are left after the session was saved", len(left))
			}
		})
	}
}

// Risk (agent-bus#273, D117): an unfinished acknowledgement's copy holds a
// credential that a later, cancelled join reused. The bus refuses that
// credential in every join, and each new join sends it again, so the client
// never gets out.
func TestCancelledCredentialOfAnUnfinishedAcknowledgement(t *testing.T) {
	join := []string{"session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", attachRole}
	for _, tc := range []struct {
		name string
		out  func(*enrollHold) bool
	}{
		{"session join gets out", func(x *enrollHold) bool {
			x.command(join...)
			return x.command(join...) == contract.CodeOK
		}},
		{"enroll advance gets out", func(x *enrollHold) bool {
			runEnrollAdvance(x.t, x.attachAcceptance, attachConversation)
			runEnrollAdvance(x.t, x.attachAcceptance, attachConversation)
			// The cancel cleared the remembered role, so this run names it (D107).
			got := runEnrollAdvance(x.t, x.attachAcceptance, attachConversation, "--role", attachRole)
			return got.Code == contract.CodeOK && got.Data.Boundary == "acknowledgement"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newEnrollHold(t)
			x.publishText(1, "Text one.", false)
			x.heldAcknowledgement()
			// The acknowledged join expires. A new join reuses its credential, and the reply is lost.
			x.clock.step.Add(61)
			attachMust(t, x.h.app.Sweeper.Sweep(x.clock.Now()))
			before := requestCount(x.attachAcceptance)
			x.lose = "/v1/session/join"
			if code := x.command(join...); code != contract.CodeOutcomeUnknown {
				t.Fatalf("the join whose reply is lost returned %s", code)
			}
			reused := requestWindow(x.attachAcceptance, before)[0]
			if reused.code != contract.CodeOK || reused.body.Hash != enrollJoinHash(t, x.attachAcceptance) {
				t.Fatalf("the new join returned %s, or didn't reuse the credential", reused.code)
			}
			x.ok(x.post("session/cancel", wiringBase, "enroll-cancel-reused", map[string]any{"intent": reused.data.Intent.ID}), 200, nil)
			if !tc.out(x) {
				t.Fatal("every join is still refused for the cancelled credential")
			}
		})
	}
}

// sent reports whether a held request's retry key was sent again since start.
func (x *enrollHold) sent(i, start int) bool {
	return slices.ContainsFunc(requestWindow(x.attachAcceptance, start), func(r attachRequest) bool {
		return r.key == x.held[i].Header.Get("Idempotency-Key")
	})
}

// Risk (agent-bus#273, D117): enrolment replays only the newest record, so a
// session that an older record of the same join created is never saved. An
// older join's record must not be replayed while a newer join has one: it
// could save a session that the agent has moved on from.
func TestEnrollAdvanceReplaysEveryRecordOfOneJoin(t *testing.T) {
	t.Run("the older of two records created the session", func(t *testing.T) {
		x := newEnrollHold(t)
		x.publishText(1, "Text one.", false)
		intent, digest := x.heldAcknowledgement()
		time.Sleep(5 * time.Millisecond) // the second record is the newer one
		x.hold = acknowledgePath
		x.command("governance", "acknowledge", "--conversation", attachConversation, "--intent", intent, "--digest", digest)
		original := x.release(0)
		if original.code != contract.CodeOK || len(enrollRetained(t)) != 2 {
			t.Fatalf("the older request returned %s, with %d records", original.code, len(enrollRetained(t)))
		}
		before := requestCount(x.attachAcceptance)
		recovered := runEnrollAdvance(t, x.attachAcceptance, attachConversation)
		if recovered.Code != contract.CodeOK || recovered.Data.Session == nil || *recovered.Data.Session != original.data.Session.ID {
			t.Fatalf("one enroll advance did not save the session that the older record created: %s", recovered)
		}
		// NFR-004: one request more for the second record.
		if n := requestCount(x.attachAcceptance) - before; n != 3 || len(enrollRetained(t)) != 0 {
			t.Fatalf("the run sent %d requests, want 2 replays and the session read; %d records are left", n, len(enrollRetained(t)))
		}
	})
	t.Run("an older join's record is never replayed", func(t *testing.T) {
		x := newEnrollHold(t)
		lead := func(text string) []core.RoleEntry {
			return []core.RoleEntry{{Role: "lead", Limit: 1, Capacity: 1, Instructions: text, Grants: []string{"send", "observe"}},
				{Role: attachRole, Limit: 4, Capacity: 1, Instructions: "Text one.", Grants: []string{"send", "observe"}}}
		}
		x.publishRoles(1, lead("Lead one.")...)
		whileLeadHeld(t, x.attachAcceptance, func() { x.heldAcknowledgement() })
		// The agent moves on to a newer join. Its first reply is lost, and the
		// saved reply doesn't say which join is open, so the older record stays.
		x.clock.step.Add(1)
		x.lose = "/v1/session/join"
		join := []string{"session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", "lead"}
		if code := x.command(join...); code != contract.CodeOutcomeUnknown || len(enrollRecords(t, "session.join")) != 1 {
			t.Fatalf("the newer join whose reply is lost returned %s", code)
		}
		before := requestCount(x.attachAcceptance)
		if code := x.command("session", "join", "--attempt", enrollRecords(t, "session.join")[0]); code != contract.CodeOK {
			t.Fatalf("the newer join's replay returned %s", code)
		}
		newer := requestWindow(x.attachAcceptance, before)[0].data
		time.Sleep(5 * time.Millisecond)
		x.hold = acknowledgePath
		x.command("governance", "acknowledge", "--conversation", attachConversation, "--intent", newer.Intent.ID, "--digest", newer.Policy.Digest)
		if len(x.held) != 2 || len(enrollRetained(t)) != 2 {
			t.Fatalf("%d requests are held and %d records exist, want 2 and 2", len(x.held), len(enrollRetained(t)))
		}
		// The agent starts over with a plain join, whose reply is lost. The bus then
		// refuses the newer join's record with a bare state_conflict, which names no
		// join as over, so both records are still there when the list is read again.
		x.hold, x.lose = "", "/v1/session/join"
		if code := x.command("session", "join", "--conversation", attachConversation); code != contract.CodeOutcomeUnknown {
			t.Fatalf("the plain join whose reply is lost returned %s", code)
		}
		before = requestCount(x.attachAcceptance)
		got := runEnrollAdvance(t, x.attachAcceptance, attachConversation, "--role", "lead") // the newer join's role
		if !x.sent(1, before) || x.sent(0, before) {
			t.Fatalf("the newer join's record was replayed: %t; the older join's record was replayed: %t: %s", x.sent(1, before), x.sent(0, before), got)
		}
	})
}

// Risk (agent-bus#273, D107, D117): enrolment remembers worker, and the agent
// joined as lead with session join. The reply to its acknowledgement is lost.
// Enrolment doesn't replay it for the worker request, and the bus refuses the
// read without data, so nothing says how to reach the session.
func TestEnrollAdvanceNamesTheJoinItDoesNotReplay(t *testing.T) {
	x := newEnrollHold(t)
	publishKeptRoles(t, x.attachAcceptance, 1)
	whileLeadHeld(t, x.attachAcceptance, func() {
		requireEnrollBoundary(t, runFirstEnroll(t, x.attachAcceptance), "acknowledgement")
	})
	before := requestCount(x.attachAcceptance)
	if code := x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", "lead"); code != contract.CodeOK {
		t.Fatalf("the join as lead returned %s", code)
	}
	lead := requestWindow(x.attachAcceptance, before)[0].data
	x.lose = acknowledgePath
	if code := x.command("governance", "acknowledge", "--conversation", attachConversation, "--intent", lead.Intent.ID, "--digest", lead.Policy.Digest); code != contract.CodeOutcomeUnknown {
		t.Fatalf("the acknowledgement whose reply is lost returned %s", code)
	}
	got := runEnrollAdvance(t, x.attachAcceptance, attachConversation)
	if got.Code != contract.CodeStateConflict || len(got.Data.Choices) != 2 {
		t.Fatalf("the run did not name the join as lead: %s", got)
	}
	requireEnrollBoundary(t, runBusCommand(t, x.attachAcceptance, *got.Data.Choices[0].Command), "channel")
}

// Risk (agent-bus#273, D117): records that other first joins left stay after
// the session is live, and disturb a later join. A session that isn't live
// doesn't prove that those joins are over, so then nothing may go.
func TestEnrollAdvanceCleansUpWhenTheSessionIsLive(t *testing.T) {
	for _, live := range []bool{true, false} {
		t.Run(fmt.Sprintf("live=%t", live), func(t *testing.T) {
			x := newEnrollHold(t)
			x.publishRoles(1, core.RoleEntry{Role: "lead", Limit: 1, Capacity: 1, Instructions: "Lead text.", Grants: []string{"send", "observe"}},
				core.RoleEntry{Role: attachRole, Limit: 4, Capacity: 1, Instructions: "Text one.", Grants: []string{"send", "observe"}})
			// The acknowledgement of the worker join never arrives. The replies to two
			// lead joins are lost. A saved reply shows the lead join's instructions,
			// and doesn't say that the worker join is over.
			whileLeadHeld(t, x.attachAcceptance, func() { x.heldAcknowledgement() })
			x.clock.step.Add(1)
			join := []string{"session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", "lead"}
			for range 2 {
				x.lose = "/v1/session/join"
				if code := x.command(join...); code != contract.CodeOutcomeUnknown {
					t.Fatalf("the lead join whose reply is lost returned %s", code)
				}
			}
			before := requestCount(x.attachAcceptance)
			if code := x.command("session", "join", "--attempt", enrollRecords(t, "session.join")[0]); code != contract.CodeOK {
				t.Fatalf("the lead join's replay returned %s", code)
			}
			lead := requestWindow(x.attachAcceptance, before)[0].data
			if code := x.command("governance", "acknowledge", "--conversation", attachConversation, "--intent", lead.Intent.ID, "--digest", lead.Policy.Digest); code != contract.CodeOK {
				t.Fatalf("the lead join's acknowledgement returned %s", code)
			}
			// The worker join has an entry of its own beside the copy.
			left := func() [3]int {
				return [3]int{len(enrollRetained(t)), len(enrollRecords(t, "session.join")), enrollEntries(t, x.attachAcceptance)}
			}
			want := left()
			if want != [3]int{1, 1, 3} {
				t.Fatalf("acknowledgements, joins and entries before the run: %v, want 1, 1 and 3", want)
			}
			if live {
				want = [3]int{}
			} else {
				// D109: a lapsed session is away, and its own read returns it in
				// place. It is not live only once the away hold (72 hours) has ended.
				x.clock.step.Add(61 + 72*3600)
				attachMust(t, x.h.app.Sweeper.Sweep(x.clock.Now()))
			}
			before = requestCount(x.attachAcceptance)
			got := runEnrollAdvance(t, x.attachAcceptance, attachConversation)
			if (got.Code == contract.CodeOK) != live || requestCount(x.attachAcceptance)-before != 1 {
				t.Fatalf("the run sent %d requests, want only the session read: %s", requestCount(x.attachAcceptance)-before, got)
			}
			if after := left(); after != want {
				t.Fatalf("acknowledgements, joins and entries after the run: %v, want %v", after, want)
			}
		})
	}
}

// Risk (agent-bus#273, D117): the replay of a kept acknowledgement shows that
// its join is over, and the same run then starts a join without naming one.
// The bus replaces the join that another client opened in the meantime.
func TestEnrollAdvanceRecoveryNeverReplacesAnotherClientsJoin(t *testing.T) {
	for name, left := range map[string]int{"no entry is left": 0, "the entry of an earlier lost join is left": 1} {
		t.Run(name, func(t *testing.T) {
			x := newEnrollHold(t)
			x.publishRoles(1, core.RoleEntry{Role: attachRole, Limit: 4, Capacity: 1, Instructions: "Text one.", Grants: []string{"send", "observe"}},
				core.RoleEntry{Role: "lead", Limit: 2, Capacity: 1, Instructions: "Lead text.", Grants: []string{"send", "observe"}})
			if left != 0 {
				x.lose = "/v1/session/join"
				x.command("session", "join", "--conversation", attachConversation)
				x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", attachRole)
			}
			intent, _ := x.heldAcknowledgement("--role", attachRole)
			// Another client of the agent cancels our join and opens its own, with its own credential.
			x.ok(x.post("session/cancel", wiringBase, "enroll-other-cancel", map[string]any{"intent": intent}), 200, nil)
			other := x.postJoin("enroll-other-join", "lead", "example-other-join")
			before := requestCount(x.attachAcceptance)
			got := runEnrollAdvance(t, x.attachAcceptance, attachConversation)
			for _, r := range requestWindow(x.attachAcceptance, before) {
				if r.path == "/v1/session/join" && r.body.Pin == "" {
					t.Errorf("the run sent a join that names no join, which the bus answered with %s", r.code)
				}
			}
			var state string
			attachMust(t, x.store.View(func(tx *storage.Tx) error {
				view, _, err := x.h.app.Membership.Intent(tx, wiringProject, other.ID)
				state = view.State
				return err
			}))
			if state != "awaiting_acknowledgement" {
				t.Errorf("the other client's join is %s on the bus, want it open", state)
			}
			// The same end as the pinned read of a cancelled join.
			next := "agent-bus enroll advance --conversation " + attachConversation + " --project " + wiringProject + " --role " + attachRole
			if got.Code != contract.CodeOK || got.Data.Boundary != "restart" || got.Data.Intent == nil || got.Data.Intent.ID != intent ||
				got.Data.Intent.State != "cancelled" || got.Data.Next == nil || *got.Data.Next != next {
				t.Errorf("the run ended at %s/%s, want ok/restart for our cancelled join and the scoped command", got.Code, got.Data.Boundary)
			}
			if len(enrollRetained(t)) != 0 || enrollEntries(t, x.attachAcceptance) != left {
				t.Error("the record or an entry of the cancelled join stayed, or an entry of another join went")
			}
		})
	}
}
