package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
)

// failAttemptSync makes the next attempt-directory flushes fail, where the platform has one.
var failAttemptSync func(*testing.T)

// Risk: enrolment replays an earlier session's uncertain acknowledgement and
// settles the refusal, which deletes the operator's only record of it (D111).
func TestEnrollRecoverKeepsEarlierSessionAttempt(t *testing.T) {
	digest := strings.Repeat("a", 64)
	bearer := strings.Repeat("C", 43)
	earlier := "s-" + strings.Repeat("0", 26)
	type fixture struct {
		tlsFixture
		lose  bool
		keys  []string
		joins int
	}
	start := func(t *testing.T) *fixture {
		f := &fixture{lose: true}
		f.tlsFixture = wpFake(t, func(r *http.Request) (int, []byte) {
			if r.URL.Path == "/v1/session/join" && f.joins < 2 {
				// The session's join is refused as stale; the base fallback's reply is lost.
				if f.joins++; f.joins == 1 {
					return 403, wpRefused("session.join", contract.CodeNotMember)
				}
				return 0, nil
			}
			if r.URL.Path != "/v1/governance/acknowledge" {
				t.Fatal("enrolment recovery sent another operation")
			}
			f.keys = append(f.keys, r.Header.Get("Idempotency-Key"))
			if f.lose {
				return 0, nil
			}
			return 409, wpRefused("governance.acknowledge", contract.CodeStateConflict)
		})
		wpSetBase(t, f.local, true)
		return f
	}
	sessions := func(t *testing.T, f *fixture, entries []sessionEntry) []sessionEntry {
		t.Helper()
		var before []sessionEntry
		if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
			before, st.Sessions = st.Sessions, entries
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
		return before
	}
	// A join candidate replaces the session that is stored when it is created.
	candidate := func(t *testing.T, f *fixture) {
		t.Helper()
		entry := pendingEntry{Attempt: "waiting123", Kind: "session", Intent: &wpIntent,
			ConversationRef: optionalString(wpConversation), Scope: &JoinScope{Project: "project", Role: "worker"}, Bearer: bearer}
		if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
			if current, found := st.sessionFor(wpConversation); found {
				entry.ReplacesSession = &current.Session
			}
			st.Pending = append(st.Pending, entry)
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	// Each acknowledgement is written by the real command and loses its reply.
	lost := func(t *testing.T, f *fixture, join bool) attemptRecord {
		t.Helper()
		args := []string{"governance", "acknowledge", "--conversation", wpConversation, "--digest", digest}
		if join {
			args = append(args, "--intent", wpIntent)
		}
		exit, raw, _ := wpMain(t, "", args...)
		if exit != 3 {
			t.Fatalf("acknowledgement was not left uncertain: exit %d", exit)
		}
		return wpAttempt(t, f.local, raw)
	}
	read := func(t *testing.T, path string) []byte {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	recover := func(t *testing.T, f *fixture) {
		t.Helper()
		f.lose = false
		if _, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, "rerun", JoinScope{}, new(Reply)); handled || err != nil {
			t.Fatalf("enrolment recovery handled=%t: %v", handled, err)
		}
	}

	for _, tc := range []struct {
		name       string
		join       bool
		unreadable bool
		cleared    bool // a stale join removed the session before the acknowledgement
	}{
		{"journal_session", false, false, false},
		{"continuity_predecessor", true, false, false},
		{"unreadable_predecessor", true, true, false},
		{"candidate_replaces_cleared_session", true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := start(t)
			if tc.join {
				candidate(t, f)
			}
			if tc.cleared {
				sessions(t, f, nil)
			}
			a := lost(t, f, tc.join)
			predecessor := f.local.predecessor(a.Ref)
			if tc.cleared {
				if _, err := os.Lstat(predecessor); a.Scope.Session != nil || !os.IsNotExist(err) {
					t.Fatal("acknowledgement after the session was cleared left a journal session or predecessor")
				}
			} else if tc.join {
				if proof := read(t, predecessor); a.Scope.Session != nil || string(proof) != earlier {
					t.Fatal("rejoin acknowledgement was not journaled as a continuity attempt")
				}
			} else if a.Scope.Session == nil || *a.Scope.Session != earlier {
				t.Fatal("session acknowledgement did not journal its session")
			}
			if tc.unreadable {
				if err := os.Remove(predecessor); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(predecessor, 0700); err != nil {
					t.Fatal(err)
				}
			}
			sessions(t, f, nil)
			before, sent := read(t, f.local.attemptFile(a.Ref)), len(f.keys)
			recover(t, f)
			if len(f.keys) != sent {
				t.Fatal("enrolment replayed an earlier session's acknowledgement")
			}
			if after, err := os.ReadFile(f.local.attemptFile(a.Ref)); err != nil || !bytes.Equal(after, before) {
				t.Fatalf("enrolment changed an earlier session's attempt: %v", err)
			}
			if _, err := os.Lstat(predecessor); tc.join && !tc.cleared && err != nil {
				t.Fatal("enrolment removed the continuity predecessor")
			}
		})
	}

	// Risk: an earlier session's newer attempt hides a first-join acknowledgement that only replay can recover.
	t.Run("first_join_behind_newer_earlier_session", func(t *testing.T) {
		f := start(t)
		joined := sessions(t, f, nil)
		candidate(t, f)
		first := lost(t, f, true)
		if _, err := os.Lstat(f.local.predecessor(first.Ref)); first.Scope.Session != nil || !os.IsNotExist(err) {
			t.Fatal("first-join acknowledgement was journaled as an earlier session's")
		}
		sessions(t, f, joined)
		time.Sleep(2 * time.Millisecond)
		newer := lost(t, f, false)
		if newer.Scope.Session == nil || newer.Created <= first.Created {
			t.Fatal("earlier session's acknowledgement is not the newer attempt")
		}
		sessions(t, f, nil)
		before, sent := read(t, f.local.attemptFile(newer.Ref)), len(f.keys)
		recover(t, f)
		if len(f.keys) != sent+1 || f.keys[sent] != first.Key {
			t.Fatal("enrolment did not replay the first-join acknowledgement")
		}
		// No refusal settles the record (D117).
		if _, err := f.local.readAttempt(first.Ref); err != nil {
			t.Fatalf("the refused first-join acknowledgement was not kept: %v", err)
		}
		if after, err := os.ReadFile(f.local.attemptFile(newer.Ref)); err != nil || !bytes.Equal(after, before) {
			t.Fatalf("enrolment changed an earlier session's attempt: %v", err)
		}
	})

	// Risk: a stale join's fallback keeps the old intent on a candidate that replaces nothing, so an
	// acknowledgement of the old intent is journaled without a mark and enrolment settles it.
	t.Run("stale_join_fallback_drops_old_intent", func(t *testing.T) {
		f := start(t)
		candidate(t, f)
		exit, raw, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation, "--project", "project", "--role", "worker")
		st, err := f.local.loadBearers()
		if exit != 3 || f.joins != 2 || err != nil || len(st.Sessions) != 0 || len(st.Pending) != 1 ||
			st.Pending[0].Attempt != wpAttempt(t, f.local, raw).Ref || st.Pending[0].ReplacesSession != nil {
			t.Fatalf("stale join did not clear the session and lose its fallback reply: exit %d, output %s", exit, raw)
		}
		// No candidate holds the old intent any more, so its acknowledgement is refused before it is journaled or sent.
		exit, raw, _ = wpMain(t, "", "governance", "acknowledge", "--conversation", wpConversation, "--digest", digest, "--intent", wpIntent)
		entries, err := os.ReadDir(filepath.Dir(f.local.attemptFile("candidate")))
		if exit != 2 || !bytes.Contains(raw, []byte(`"code":"credential_missing"`)) || len(f.keys) != 0 || err != nil || len(entries) != 1 {
			t.Fatalf("old intent's acknowledgement: exit %d, %d sent, %d journals, output %s", exit, len(f.keys), len(entries), raw)
		}
		// A client from before this change kept the old intent on that candidate. An acknowledgement
		// journaled then has no mark; only the fallback's retained join journal names the earlier session.
		join, err := f.local.readAttempt(st.Pending[0].Attempt)
		if err != nil || join.Operation != "session.join" || join.Scope.Session == nil || *join.Scope.Session != earlier {
			t.Fatalf("stale join's journal does not name the earlier session: %v", err)
		}
		if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
			st.Pending[0].Intent = &wpIntent
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
		a := lost(t, f, true)
		if _, err := os.Lstat(f.local.predecessor(a.Ref)); a.Scope.Session != nil || !os.IsNotExist(err) {
			t.Fatal("pre-upgrade acknowledgement carries a mark of its own")
		}
		before := read(t, f.local.attemptFile(a.Ref))
		recover(t, f)
		if len(f.keys) != 1 {
			t.Fatal("enrolment replayed an acknowledgement of the old intent")
		}
		if after, err := os.ReadFile(f.local.attemptFile(a.Ref)); err != nil || !bytes.Equal(after, before) {
			t.Fatalf("enrolment changed an earlier session's attempt: %v", err)
		}
	})

	hook := func(t *testing.T, step string, run func()) {
		t.Helper()
		t.Cleanup(func() { crashPoint = nil })
		crashPoint = func(published string) {
			if published == step {
				crashPoint = nil
				run()
			}
		}
	}
	// Risk: enrolment runs after a rejoin's acknowledgement is journaled and before its predecessor is written.
	t.Run("overlapping_rejoin_acknowledgement", func(t *testing.T) {
		f := start(t)
		candidate(t, f)
		hook(t, "recorded", func() { recover(t, f); f.lose = true })
		a := lost(t, f, true)
		if got, err := f.local.readAttempt(a.Ref); err != nil || got.State != "unknown" || len(f.keys) != 1 || f.keys[0] != a.Key {
			t.Fatalf("enrolment replayed or removed an acknowledgement that was still being written: %v", err)
		}
	})
	// Risk: a mark written after the scan is ignored, and a refused replay deletes the attempt.
	t.Run("mark_appears_during_replay", func(t *testing.T) {
		f := start(t)
		sessions(t, f, nil)
		candidate(t, f)
		a := lost(t, f, true)
		hook(t, "pending_reconciliation", func() {
			if err := os.WriteFile(f.local.predecessor(a.Ref), []byte(earlier), 0600); err != nil {
				t.Fatal(err)
			}
		})
		recover(t, f)
		if got, err := f.local.readAttempt(a.Ref); err != nil || got.State != "pending_reconciliation" || len(f.keys) != 2 {
			t.Fatalf("enrolment settled an attempt that gained an earlier session's mark: %v", err)
		}
	})
}

// Risk (agent-bus#270, agent-bus#273): enrolment deletes the only record that
// recovers a committed session after a refusal. No refusal code says that the
// original request created no session, so every refused replay keeps it (D117).
func TestEnrollRecoverKeepsTheRecordOnEveryRefusal(t *testing.T) {
	const rerun = "agent-bus enroll advance --conversation " + wpConversation
	// A test that expects the run to go on to its pinned join read counts those reads here.
	var joins *int
	// requests counts every request of the current fixture, of any operation.
	requests := 0
	// start loses one first-join acknowledgement; reply answers each replay.
	start := func(t *testing.T, reply func() (int, []byte)) (tlsFixture, attemptRecord, *int) {
		t.Helper()
		acks := 0
		joins, requests = nil, 0
		f := wpFake(t, func(r *http.Request) (int, []byte) {
			requests++
			if r.URL.Path == "/v1/wake/status" && r.Method == http.MethodGet {
				return 200, wpOK("wake.status", map[string]any{"sessions": []any{}})
			}
			if r.URL.Path == "/v1/session/join" && joins != nil {
				*joins++
				return 200, wpOK("session.join", wpJoinResult("awaiting_approval", &JoinScope{Project: "project", Role: "worker"}, nil, nil))
			}
			if r.URL.Path != "/v1/governance/acknowledge" {
				t.Error("enrolment recovery sent another operation")
				return 500, nil
			}
			if acks++; acks == 1 {
				return 0, nil
			}
			return reply()
		})
		// Reads use the fake too; nothing in this test may reach the network.
		previous := readDial
		readDial = writeDial
		t.Cleanup(func() { readDial = previous })
		wpSetBase(t, f.local, false)
		if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
			st.Pending = append(st.Pending, pendingEntry{Attempt: "waiting123", Kind: "session", Intent: &wpIntent,
				ConversationRef: optionalString(wpConversation), Scope: &JoinScope{Project: "project", Role: "worker"}, Bearer: strings.Repeat("C", 43)})
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
		exit, raw, _ := wpMain(t, "", "governance", "acknowledge", "--conversation", wpConversation, "--digest", strings.Repeat("a", 64), "--intent", wpIntent)
		if exit != 3 {
			t.Fatalf("acknowledgement was not left uncertain: exit %d", exit)
		}
		return f, wpAttempt(t, f.local, raw), &acks
	}
	bearerKept := func(t *testing.T, f tlsFixture) {
		t.Helper()
		// A later pinned read journals the candidate under its own attempt, so match the bearer.
		st, err := f.local.loadBearers()
		if err != nil || !slices.ContainsFunc(st.Pending, func(p pendingEntry) bool { return p.Bearer == strings.Repeat("C", 43) }) {
			t.Fatalf("enrolment recovery dropped the pending bearer: %v", err)
		}
	}

	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas", "cli", "governance.acknowledge.response.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		AllOf []struct {
			Properties struct{ Code struct{ Enum []string } }
		}
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, part := range schema.AllOf {
		codes = append(codes, part.Properties.Code.Enum...)
	}
	// Codes the schema may list later: one the catalogue has today, and one that no client knows. Only
	// the kept record is checked for them; the enroll.advance response schema lists neither.
	const later, invented = "approval_stale", "invented_later"
	if len(codes) < 20 || slices.Contains(codes, later) {
		t.Fatalf("acknowledge CLI schema codes were not read, or already list %s: %v", later, codes)
	}
	for _, code := range append(codes, later, invented) {
		if code == string(contract.CodeOK) {
			continue
		}
		t.Run(code, func(t *testing.T) {
			f, a, acks := start(t, func() (int, []byte) {
				if code == invented {
					return 409, bytes.Replace(wpRefused("governance.acknowledge", contract.CodeStateConflict), []byte(`"state_conflict"`), []byte(`"`+invented+`"`), 1)
				}
				return contract.HTTPStatus(contract.Code(code), 0), wpRefused("governance.acknowledge", contract.Code(code))
			})
			_, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, rerun, JoinScope{}, new(Reply))
			_, missing := f.local.readAttempt(a.Ref)
			if *acks != 2 {
				t.Fatalf("recovery sent %d acknowledgements, want the original and one replay", *acks)
			}
			bearerKept(t, f)
			if missing != nil {
				t.Fatalf("a %s replay deleted the recovery record: %v", code, missing)
			}
			if code == string(contract.CodeChoiceRequired) || code == string(contract.CodeStateConflict) {
				// The run goes on to its pending-join step.
				if handled || err != nil {
					t.Fatalf("a %s replay ended the run: handled=%t: %v", code, handled, err)
				}
				return
			}
			want := contract.Code(code)
			if code == invented || code == string(contract.CodeLocationNotWritable) {
				// The client can't read a code it doesn't know, and a code only the client
				// raises (location_not_writable, D136) is not a reply the bus can give.
				want = contract.CodeOutcomeUnknown
			}
			refusal, ok := errors.AsType[*contract.Refusal](err)
			if !handled || !ok || refusal.Code != want {
				t.Fatalf("a %s replay did not stop the run with its refusal: handled=%t: %v", code, handled, err)
			}
			switch want {
			case contract.CodeBusy, contract.CodeInterrupted, contract.CodeOutcomeUnknown:
				if refusal.Command != rerun {
					t.Fatalf("next command %q, want %q", refusal.Command, rerun)
				}
			default:
				if refusal.Command != "agent-bus governance acknowledge --attempt "+a.Ref {
					t.Fatalf("next command %q is not the replay's", refusal.Command)
				}
			}
		})
	}

	// Risk: while enrolment waits for the attempt lock, a discard marks the record and stops before
	// deleting it. Enrolment then sends the request that the discard gave up, or finishes the discard itself.
	t.Run("record_marked_before_the_lock", func(t *testing.T) {
		f, a, acks := start(t, func() (int, []byte) {
			return 200, wpOK("governance.acknowledge", wpAckResult(wpSessionView(wpSession, "idle")))
		})
		c := NewClient(f.local, nil)
		var marked []byte
		t.Cleanup(func() { crashPoint = nil })
		crashPoint = func(step string) {
			if step != "chosen" {
				return
			}
			crashPoint = nil
			err := c.writeRecord(&a, "discarded")
			if marked, _ = os.ReadFile(f.local.attemptFile(a.Ref)); err != nil || len(marked) == 0 {
				t.Errorf("the record was not marked: %v", err)
			}
		}
		_, handled, err := c.enrollRecover(t.Context(), wpConversation, rerun, JoinScope{}, new(Reply))
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if !handled || !ok || refusal.Code != contract.CodeBusy || refusal.Command != rerun || requests != 1 || *acks != 1 {
			t.Fatalf("enrolment did not stop with busy and the rerun command, or sent a request (%d requests): handled=%t: %v", requests, handled, err)
		}
		if kept, err := os.ReadFile(f.local.attemptFile(a.Ref)); err != nil || len(marked) == 0 || !bytes.Equal(kept, marked) {
			t.Fatalf("enrolment changed the marked record: %v", err)
		}
		bearerKept(t, f)
	})

	// Guard: a usage error from the replay while the record exists is not a record that another caller settled.
	t.Run("usage_error_keeps_the_record", func(t *testing.T) {
		f, a, acks := start(t, func() (int, []byte) { return 500, nil })
		ctx := context.WithValue(t.Context(), toolReplayBinding{}, toolReplayBinding{"message.send", wpConversation})
		_, handled, err := NewClient(f.local, nil).enrollRecover(ctx, wpConversation, rerun, JoinScope{}, new(Reply))
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if _, missing := f.local.readAttempt(a.Ref); !handled || !ok || refusal.Code != contract.CodeUsageInvalid || missing != nil || *acks != 1 {
			t.Fatalf("usage error was not returned with the record kept: handled=%t, %d sent, record %v: %v", handled, *acks, missing, err)
		}
	})

	// Guard: a local refusal before the send keeps the record and carries its own command, here none.
	t.Run("local_refusal_keeps_the_record", func(t *testing.T) {
		f, a, acks := start(t, func() (int, []byte) { return 500, nil })
		if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
			st.Base = nil
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
		_, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, rerun, JoinScope{}, new(Reply))
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if _, missing := f.local.readAttempt(a.Ref); !handled || !ok || refusal.Code != contract.CodeCredentialMissing || refusal.Command != "" || missing != nil || *acks != 1 {
			t.Fatalf("local refusal was not returned with the record kept: handled=%t, %d sent, record %v: %v", handled, *acks, missing, err)
		}
	})

	// Risk: a real error is reported as busy because the record is removed, for example by a queued
	// --discard, after the replay read it. The context removes it at the first lookup that follows that read.
	t.Run("error_is_not_busy_when_the_record_goes_later", func(t *testing.T) {
		f, a, acks := start(t, func() (int, []byte) { return 500, nil })
		if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
			st.Base = nil
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
		ctx := removeOnLookup{t.Context(), f.local.attemptFile(a.Ref)}
		_, handled, err := NewClient(f.local, nil).enrollRecover(ctx, wpConversation, rerun, JoinScope{}, new(Reply))
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if _, missing := f.local.readAttempt(a.Ref); !os.IsNotExist(missing) || *acks != 1 {
			t.Fatalf("the record was not removed during the replay, or a request was sent (%d): %v", *acks, missing)
		}
		if !handled || !ok || refusal.Code != contract.CodeCredentialMissing {
			t.Fatalf("the replay's own error was not returned: handled=%t: %v", handled, err)
		}
	})

	// Risk: the reply shows that the record's own join is over, and this caller's delete fails after
	// the unlink. The record is gone, and the error is mistaken for another caller's settlement and dropped.
	t.Run("own_settle_error_is_returned", func(t *testing.T) {
		if failAttemptSync == nil {
			t.Skip("no directory flush to fail on this platform")
		}
		f, a, acks := start(t, func() (int, []byte) {
			return 409, contract.RefusalEnvelope("governance.acknowledge", contract.Refuse(contract.CodeStateConflict).
				WithData(map[string]any{"intent": core.IntentView{ID: wpIntent, State: "cancelled"}}))
		})
		failAttemptSync(t)
		_, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, rerun, JoinScope{}, new(Reply))
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if _, missing := f.local.readAttempt(a.Ref); !os.IsNotExist(missing) || *acks != 2 {
			t.Fatalf("the failed delete did not unlink the record after one replay (%d acknowledgements): %v", *acks, missing)
		}
		if !handled || !ok || refusal.Code != contract.CodeUnsafeLocation {
			t.Fatalf("the caller's own settle error was not returned: handled=%t: %v", handled, err)
		}
	})

	pkg, findings := load.Load(filepath.Join("..", "..", "docs", "design", "slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	output, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli.enroll.advance.response:1")
	if err != nil {
		t.Fatal(err)
	}
	// Risk: two callers choose the same attempt. The first settles it and unlocks; the second
	// then gets the lock, finds no record and ends with usage_invalid and the help command.
	// A refused holder keeps the record, so only an ok holder leaves a waiter without one.
	for _, tc := range []struct {
		name  string
		reply func() (int, []byte)
	}{
		{"waiter_after_ok_holder", func() (int, []byte) {
			return 200, wpOK("governance.acknowledge", wpAckResult(wpSessionView(wpSession, "idle")))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type outcome struct {
				handled bool
				err     error
			}
			recover := func(f tlsFixture) outcome {
				_, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, rerun, JoinScope{}, new(Reply))
				return outcome{handled, err}
			}
			var f tlsFixture
			chosen, waiter, started := make(chan struct{}), make(chan outcome, 1), false
			t.Cleanup(func() { crashPoint = nil })
			f, a, acks := start(t, func() (int, []byte) {
				if started {
					return tc.reply()
				}
				// The holder's replay is at the server and its lock is held. The waiter
				// starts now, and the holder gets its reply once the waiter has chosen
				// the same attempt, so the waiter can take the lock only after the delete.
				started = true
				crashPoint = func(step string) {
					if step == "chosen" {
						crashPoint = nil
						close(chosen)
					}
				}
				go func() { waiter <- recover(f) }()
				select {
				case <-chosen:
				case <-time.After(10 * time.Second):
					t.Error("the waiter never chose the attempt")
				}
				return tc.reply()
			})
			holder := recover(f)
			var second outcome
			select {
			case second = <-waiter:
			case <-time.After(10 * time.Second):
				t.Fatalf("no waiter finished: the holder returned handled=%t (%v) after %d acknowledgements", holder.handled, holder.err, *acks)
			}
			if _, missing := f.local.readAttempt(a.Ref); holder.err != nil || !os.IsNotExist(missing) || *acks != 2 {
				t.Fatalf("holder did not settle the attempt, or the waiter sent a request (%d acknowledgements): %v: %v", *acks, missing, holder.err)
			}
			// The lost acknowledgement, the holder's replay and, after ok, the holder's wake.status read.
			if want := 2 + map[bool]int{true: 1}[holder.handled]; requests != want {
				t.Fatalf("%d requests were sent, want %d: the waiter sent one", requests, want)
			}
			refusal, ok := errors.AsType[*contract.Refusal](second.err)
			if !second.handled || !ok || refusal.Code != contract.CodeBusy || refusal.Command != rerun {
				t.Fatalf("waiter did not stop with busy and the rerun command: handled=%t: %v", second.handled, second.err)
			}
			var envelope any
			if err := json.Unmarshal(contract.RefusalEnvelope("enroll.advance", refusal), &envelope); err != nil {
				t.Fatal(err)
			}
			if err := output.Validate(envelope); err != nil {
				t.Fatalf("the waiter's busy refusal is not valid enroll advance output: %v", err)
			}

			// The rerun the waiter was told to make.
			read := 0
			joins = &read
			result, err := NewClient(f.local, nil).EnrollAdvance(t.Context(), map[string]string{"conversation": wpConversation}, nil)
			data, _ := result.Data.(enrollData)
			if err != nil || result.Code != contract.CodeOK || *acks != 2 {
				t.Fatalf("rerun did not continue (%d acknowledgements): %v", *acks, err)
			}
			if data.Session == nil || *data.Session != wpSession || read != 0 {
				t.Fatalf("rerun did not use the saved session: %+v, %d join reads", data, read)
			}
		})
	}
}

// removeOnLookup removes a file when the replay looks up its tool binding, which it does straight after reading the attempt.
type removeOnLookup struct {
	context.Context
	path string
}

func (c removeOnLookup) Value(key any) any {
	if _, ok := key.(toolReplayBinding); ok {
		_ = os.Remove(c.path)
	}
	return c.Context.Value(key)
}

// Risk (agent-bus#298, D117): this client holds an entry for the join that is
// current on the bus, with its own credential, and enrolment asks with the
// credential of the older entry. The bus then refuses the client's own join.
func TestEnrollFollowsWithTheEntryOfTheCurrentJoin(t *testing.T) {
	bus := overStart(t)
	entry := func(ref, intent, bearer string) pendingEntry {
		return pendingEntry{Attempt: ref, Kind: "session", Intent: &intent, ConversationRef: optionalString(wpConversation), Scope: overScope, Bearer: strings.Repeat(bearer, 43)}
	}
	if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
		st.Pending = append(st.Pending, entry("currentjoin", overNewer, "N"), entry("olderjoin", wpIntent, "O"))
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	var pins []string
	bus.reply = func(path string, body map[string]json.RawMessage) (int, []byte) {
		pins = append(pins, fieldString(body, "from_intent"))
		if fieldString(body, "from_intent") == overNewer && fieldString(body, "bearer_sha256") == sha256Hex([]byte(strings.Repeat("N", 43))) {
			return overJoin(overNewer, "awaiting_approval", false)(path, body)
		}
		return overRefusal("session.join", contract.CodeChoiceRequired, overNewer, "awaiting_approval")(path, body)
	}
	result, err := NewClient(bus.local, nil).EnrollAdvance(t.Context(), map[string]string{"conversation": wpConversation}, nil)
	st, loadErr := bus.local.loadBearers()
	if err != nil || loadErr != nil || result.Code != contract.CodeOK || !slices.Equal(pins, []string{wpIntent, overNewer}) || len(st.Pending) != 1 || !sameString(st.Pending[0].Intent, &overNewer) {
		t.Fatalf("enrolment sent %d reads and left %d entries, want 2 and the current join's only: %v, %v", len(pins), len(st.Pending), err, loadErr)
	}
}

// laterAcknowledgement stores another command's unfinished acknowledgement of
// a newer join, with its credential copy, as a copy of the record like.
func laterAcknowledgement(t *testing.T, c *Client, like attemptRecord) string {
	t.Helper()
	like.Ref, like.Created = "newerjoin1", contract.FormatTime(time.Now().Add(time.Second))
	like.Intent.Body = jsonValue(map[string]any{"schema_version": 1, "intent": overNewer, "digest": strings.Repeat("a", 64)})
	like.Digest, _ = contract.IntentSHA256(like.Operation, like.Intent.Body)
	if err := errors.Join(c.writeRecord(&like, "unknown"), c.local.mutateBearers(func(st *bearerStore) (bool, error) {
		st.Pending = append(st.Pending, pendingEntry{Attempt: like.Ref, Kind: "session", ConversationRef: optionalString(wpConversation), Scope: overScope, Bearer: strings.Repeat("N", 43)})
		return true, nil
	})); err != nil {
		t.Error(err)
	}
	return like.Ref
}

// Risk (agent-bus#273, D117): between two replays of one join's records,
// another command acknowledges a newer join. The run goes on with the older
// join's next record, and saves a session that the agent has moved on from.
func TestEnrollRecoverStopsWhenANewerJoinAppears(t *testing.T) {
	bus := overStart(t)
	bus.unfinished(t)
	time.Sleep(2 * time.Millisecond)
	second := bus.acknowledge(t, wpIntent)
	c, sent := NewClient(bus.local, nil), 0
	bus.reply = func(string, map[string]json.RawMessage) (int, []byte) {
		if sent++; sent == 1 {
			laterAcknowledgement(t, c, second)
		}
		return 409, wpRefused("governance.acknowledge", contract.CodeStateConflict)
	}
	_, handled, err := c.enrollRecover(t.Context(), wpConversation, "rerun", JoinScope{}, new(Reply))
	refusal, ok := errors.AsType[*contract.Refusal](err)
	if !handled || !ok || refusal.Code != contract.CodeBusy || refusal.Command != "rerun" || sent != 1 {
		t.Fatalf("the run did not stop with busy after one replay (%d sent): handled=%t: %v", sent, handled, err)
	}
}

// Risk (D117): the live session's clean-up removes a record that another
// command stored while the bus answered. The session read says nothing about
// a join that started after it, so the store is read before the request.
func TestEnrollSessionKeepsWhatCameAfterTheRead(t *testing.T) {
	var a attemptRecord
	var c *Client
	later, bus := "", &overBus{}
	bus.tlsFixture = wpFake(t, func(r *http.Request) (int, []byte) {
		if r.Method == http.MethodGet {
			later = laterAcknowledgement(t, c, a)
			return 200, wpOK("wake.status", json.RawMessage(`{"sessions":[{"session":"`+wpSession+`","preferences":{"conduct":"headlines","wake":"off","wake_group_progress":true},`+
				`"wakes_for":{"wake":"off","direct":[],"group":[],"source":"membership","summary":"Wake is off."},"role":"worker","state":"idle","presence":"idle","readiness":null,"last_notified_at":null}]}`))
		}
		return bus.reply(r.URL.Path, wpBody(t, r))
	})
	previous := readDial
	readDial = writeDial
	t.Cleanup(func() { readDial = previous })
	wpSetBase(t, bus.local, false)
	a, c = bus.unfinished(t), NewClient(bus.local, nil)
	if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
		st.Sessions = []sessionEntry{{ConversationRef: wpConversation, Session: wpSession, Project: "project", Role: "worker", Bearer: strings.Repeat("S", 43)}}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.EnrollAdvance(t.Context(), map[string]string{"conversation": wpConversation}, nil); err != nil {
		t.Fatal(err)
	}
	if record, _ := bus.kept(t, a.Ref); record {
		t.Fatal("the record from before the session read stayed")
	}
	if record, copy := bus.kept(t, later); !record || !copy {
		t.Fatalf("the record that came during the session read: kept %t, its copy %t, want both", record, copy)
	}
}

// Risk (D117): the entry that enrolment chose for the check goes before the
// request, and the writer sends the new credential that it made instead.
func TestEnrollPinnedSendsNothingWhenItsSourceIsGone(t *testing.T) {
	bus := overStart(t)
	bus.reply = func(string, map[string]json.RawMessage) (int, []byte) {
		t.Error("a request was sent")
		return 500, nil
	}
	if _, err := NewClient(bus.local, nil).enrollPinned(t.Context(), wpConversation, overNewer, false, "goneentry1"); !errors.Is(err, errAttemptGone) {
		t.Fatalf("the check returned %v", err)
	}
}

// Risk (D8, post-merge review round 2, F1): enrolment returns a session that
// the acknowledgement did not produce. After the acknowledgement saved its
// session, a second actor leaves it and joins another project or role in the
// same conversation; the run then reads the saved entry again and hands out
// the replacement, which Codex binds. Both return paths refuse instead, and a
// replay whose saved session is the acknowledged one still succeeds.
func TestEnrollReturnsOnlyTheAcknowledgedSession(t *testing.T) {
	const replacement = "s-00000000000000000000000009"
	digest := strings.Repeat("a", 64)
	policy := map[string]any{"digest": digest, "policy": map[string]any{"schema_version": 1, "project": "project",
		"expiry": core.Expiry{SessionLeaseSeconds: 90, HeartbeatSeconds: 2, RetirementSeconds: 300, ObservationIntervalSeconds: 4,
			HandoverLeaseSeconds: 30, JoinIntentSeconds: 90, LaunchJoinSeconds: 90, StallNotBegunSeconds: 180},
		"role": core.RoleEntry{Role: "worker", Limit: 2, Capacity: 1, Instructions: "Read the example policy.", Grants: []string{"observe"}}}}
	for _, tc := range []struct {
		name          string
		replay        bool
		project, role string // Where the second actor joined; empty when there is none.
	}{
		{"the joined path, replaced by a session in another project", false, "other", "worker"},
		{"the replay path, replaced by a session in another role", true, "project", "lead"},
		{"an honest replay", true, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := &overBus{}
			bus.tlsFixture = wpFake(t, func(r *http.Request) (int, []byte) {
				if r.Method == http.MethodGet {
					return 200, wpOK("wake.status", map[string]any{"sessions": []any{}})
				}
				return bus.reply(r.URL.Path, wpBody(t, r))
			})
			previous := readDial
			readDial = writeDial
			t.Cleanup(func() { readDial, crashPoint = previous, nil })
			wpSetBase(t, bus.local, false)
			if tc.replay {
				bus.unfinished(t)
			}
			bus.reply = func(path string, _ map[string]json.RawMessage) (int, []byte) {
				if path == "/v1/session/join" {
					return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", &JoinScope{Project: "project", Role: "worker"}, nil, policy))
				}
				return 200, wpOK("governance.acknowledge", wpAckResult(wpSessionView(wpSession, "idle")))
			}
			if tc.project != "" {
				crashPoint = func(step string) {
					if step != "session_entry" {
						return
					}
					// The acknowledged session is saved. The second actor's leave and join:
					if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
						st.Sessions = []sessionEntry{{ConversationRef: wpConversation, Session: replacement, Project: tc.project, Role: tc.role, Bearer: strings.Repeat("R", 43)}}
						return true, nil
					}); err != nil {
						t.Error(err)
					}
				}
			}
			c := NewClient(bus.local, nil)
			var result contract.Result
			var err error
			if tc.replay {
				result, _, err = c.enrollRecover(t.Context(), wpConversation, "rerun", JoinScope{}, new(Reply))
			} else {
				result, err = c.EnrollAdvance(t.Context(), map[string]string{"conversation": wpConversation, "project": "project", "role": "worker", "digest": digest}, nil)
			}
			data, _ := result.Data.(enrollData)
			if tc.project == "" {
				if err != nil || data.Session == nil || *data.Session != wpSession {
					t.Fatalf("the honest replay did not return the acknowledged session: %+v, %v", data, err)
				}
				return
			}
			if data.Session != nil {
				t.Errorf("the run returned session %s in %s/%s, which the acknowledgement of project/worker did not produce", *data.Session, tc.project, tc.role)
			}
			if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeStateConflict {
				t.Fatalf("the run ended with %v, want state_conflict", err)
			}
		})
	}
}
