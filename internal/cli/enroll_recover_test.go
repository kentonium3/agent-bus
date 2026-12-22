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
	"github.com/kentonium3/agent-bus/internal/platform"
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
			t.Fatalf("acknowledgement was not left uncertain: exit %d, output %s", exit, raw)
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
		if _, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, "rerun"); handled || err != nil {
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
		if _, err := f.local.readAttempt(first.Ref); !os.IsNotExist(err) {
			t.Fatal("refused first-join acknowledgement was not settled")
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

// Risk (agent-bus#270): enrolment deletes the only record that recovers a
// committed session, after a refusal that says nothing about the original
// request or in a gap where another process replays the same record.
func TestEnrollRecoverSettlesOnlyConclusiveRefusals(t *testing.T) {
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
			t.Fatalf("acknowledgement was not left uncertain: exit %d, output %s", exit, raw)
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
			_, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, rerun)
			_, missing := f.local.readAttempt(a.Ref)
			if *acks != 2 {
				t.Fatalf("recovery sent %d acknowledgements, want the original and one replay", *acks)
			}
			bearerKept(t, f)
			if code == string(contract.CodeChoiceRequired) || code == string(contract.CodeStateConflict) {
				if handled || err != nil || !os.IsNotExist(missing) {
					t.Fatalf("conclusive refusal was not settled: handled=%t, record %v: %v", handled, missing, err)
				}
				return
			}
			if missing != nil {
				t.Fatalf("a %s replay deleted the recovery record: %v", code, missing)
			}
			want := contract.Code(code)
			if code == invented {
				// The client can't read a code it doesn't know.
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

	// Risk: the attempt lock is released before the delete, so another process
	// can replay the record between the refusal and the delete, and commit.
	t.Run("lock_held_at_delete", func(t *testing.T) {
		f, a, acks := start(t, func() (int, []byte) {
			return 409, wpRefused("governance.acknowledge", contract.CodeStateConflict)
		})
		recover := func() (bool, error) {
			_, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, rerun)
			return handled, err
		}
		lock, err := f.local.stateFile(platform.AttemptLocksDir, a.Ref, platform.AttemptLockSuffix, true)
		if err != nil {
			t.Fatal(err)
		}
		// settle publishes this step straight after it unlinks the record.
		deleted, probed := false, error(nil)
		t.Cleanup(func() { crashPoint = nil })
		crashPoint = func(step string) {
			if step != "settled" {
				return
			}
			crashPoint, deleted = nil, true
			var probe func() error
			if probe, probed = platform.LockWithin(lock, false, 0); probed == nil {
				_ = probe()
			}
		}
		if handled, err := recover(); handled || err != nil {
			t.Fatalf("refused replay was not settled: handled=%t: %v", handled, err)
		}
		if _, missing := f.local.readAttempt(a.Ref); !deleted || !os.IsNotExist(missing) {
			t.Fatalf("the run did not delete the record: %v", missing)
		}
		if probed == nil {
			t.Fatal("attempt lock was free at the delete: another process can replay the record after the refusal and before the delete")
		}
		if !errors.Is(probed, platform.ErrLockTimeout) {
			t.Fatalf("lock probe failed: %v", probed)
		}
		sent := *acks
		if handled, err := recover(); handled || err != nil || *acks != sent {
			t.Fatalf("a later caller found a record or sent a request: handled=%t, %d sent: %v", handled, *acks-sent, err)
		}
		bearerKept(t, f)
	})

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
		_, handled, err := c.enrollRecover(t.Context(), wpConversation, rerun)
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
		_, handled, err := NewClient(f.local, nil).enrollRecover(ctx, wpConversation, rerun)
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
		_, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, rerun)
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
		_, handled, err := NewClient(f.local, nil).enrollRecover(ctx, wpConversation, rerun)
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if _, missing := f.local.readAttempt(a.Ref); !os.IsNotExist(missing) || *acks != 1 {
			t.Fatalf("the record was not removed during the replay, or a request was sent (%d): %v", *acks, missing)
		}
		if !handled || !ok || refusal.Code != contract.CodeCredentialMissing {
			t.Fatalf("the replay's own error was not returned: handled=%t: %v", handled, err)
		}
	})

	// Risk: this caller's own delete fails after the unlink. The record is gone, and the error is
	// mistaken for another caller's settlement and dropped.
	t.Run("own_settle_error_is_returned", func(t *testing.T) {
		if failAttemptSync == nil {
			t.Skip("no directory flush to fail on this platform")
		}
		f, a, acks := start(t, func() (int, []byte) {
			return 409, wpRefused("governance.acknowledge", contract.CodeStateConflict)
		})
		failAttemptSync(t)
		_, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, rerun)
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
	for _, tc := range []struct {
		name  string
		reply func() (int, []byte)
	}{
		{"waiter_after_refused_holder", func() (int, []byte) {
			return 409, wpRefused("governance.acknowledge", contract.CodeStateConflict)
		}},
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
				_, handled, err := NewClient(f.local, nil).enrollRecover(t.Context(), wpConversation, rerun)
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
			if holder.handled {
				if data.Session == nil || *data.Session != wpSession || read != 0 {
					t.Fatalf("rerun did not use the saved session: %+v, %d join reads", data, read)
				}
				return
			}
			if data.Boundary != "approval" || data.Session != nil || read != 1 {
				t.Fatalf("rerun did not go on to its pinned read: %+v, %d join reads", data, read)
			}
			bearerKept(t, f)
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
