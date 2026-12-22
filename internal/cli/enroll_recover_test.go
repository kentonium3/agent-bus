package cli

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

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
