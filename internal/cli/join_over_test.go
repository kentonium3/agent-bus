package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var (
	overScope = &JoinScope{Project: "project", Role: "worker"}
	// wpIntent is the acknowledged join. These are a newer and an older one.
	overNewer, overOlder = "j-" + strings.Repeat("9", 26), "j-" + strings.Repeat("8", 26)
	// The join that a second command opens while the first one waits.
	overSecond = "j-" + strings.Repeat("7", 26)
)

// failRecordSync makes the flushes of the attempts folder fail once the named
// record is deleted, where the platform has such a flush.
var failRecordSync func(t *testing.T, record string)

// overBus is a test bus whose next replies the test chooses.
type overBus struct {
	tlsFixture
	reply func(path string, body map[string]json.RawMessage) (int, []byte)
	// The record's file is gone, but the flush that confirms it failed: its copy stays.
	unconfirmed bool
}

func overStart(t *testing.T) *overBus {
	t.Helper()
	bus := &overBus{}
	bus.tlsFixture = wpFake(t, func(r *http.Request) (int, []byte) { return bus.reply(r.URL.Path, wpBody(t, r)) })
	wpSetBase(t, bus.local, false)
	return bus
}

func overLost(string, map[string]json.RawMessage) (int, []byte) { return 0, nil }

// overJoin answers a join with the named intent. A saved reply carries the bus's replayed mark.
func overJoin(id, state string, saved bool) func(string, map[string]json.RawMessage) (int, []byte) {
	return func(string, map[string]json.RawMessage) (int, []byte) {
		result := wpJoinResult(state, overScope, nil, nil)
		result["intent"] = core.IntentView{ID: id, State: state, Scope: overScope}
		return 200, contract.Envelope("session.join", contract.Result{Code: contract.CodeOK, Data: result, Replayed: saved})
	}
}

// overRefusal refuses with the named intent in data.intent. Without an id the refusal is bare.
func overRefusal(op string, code contract.Code, id, state string) func(string, map[string]json.RawMessage) (int, []byte) {
	return func(string, map[string]json.RawMessage) (int, []byte) {
		refusal := contract.Refuse(code)
		if id != "" {
			refusal = refusal.WithData(map[string]any{"choices": []any{}, "intent": core.IntentView{ID: id, State: state, Scope: overScope}})
		}
		return contract.HTTPStatus(code, 0), contract.RefusalEnvelope(op, refusal)
	}
}

func (bus *overBus) run(t *testing.T, want int, reply func(string, map[string]json.RawMessage) (int, []byte), args ...string) []byte {
	t.Helper()
	bus.reply = reply
	exit, raw, _ := wpMain(t, "", args...)
	if exit != want {
		t.Fatalf("agent-bus %s returned exit %d, want %d", strings.Join(args[:2], " "), exit, want)
	}
	return raw
}

func (bus *overBus) join(t *testing.T, want int, reply func(string, map[string]json.RawMessage) (int, []byte), more ...string) []byte {
	t.Helper()
	return bus.run(t, want, reply, append([]string{"session", "join", "--conversation", wpConversation, "--project", "project", "--role", "worker"}, more...)...)
}

// acknowledge leaves an unfinished acknowledgement of the join: its reply is lost.
func (bus *overBus) acknowledge(t *testing.T, intent string) attemptRecord {
	t.Helper()
	raw := bus.run(t, 3, overLost, "governance", "acknowledge", "--conversation", wpConversation, "--intent", intent, "--digest", strings.Repeat("a", 64))
	return wpAttempt(t, bus.local, raw)
}

// unfinished joins and leaves one unfinished acknowledgement of that join.
func (bus *overBus) unfinished(t *testing.T) attemptRecord {
	t.Helper()
	bus.join(t, 0, overJoin(wpIntent, "awaiting_approval", false))
	return bus.acknowledge(t, wpIntent)
}

// kept reports whether the record and its credential copy exist.
func (bus *overBus) kept(t *testing.T, ref string) (record, copy bool) {
	t.Helper()
	_, err := bus.local.readAttempt(ref)
	st, loadErr := bus.local.loadBearers()
	if err != nil && !os.IsNotExist(err) || loadErr != nil {
		t.Fatalf("the record or the store can't be read: %v, %v", err, loadErr)
	}
	return err == nil, st.pending(ref) != nil
}

// reuse stores or changes the entry of a second join, which holds the
// credential with the hash and names intent. hash "" takes the first entry's.
func (bus *overBus) reuse(t *testing.T, hash string, intent *string) {
	if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
		if p := st.pending("secondjoin"); p != nil {
			p.Intent = intent
			return true, nil
		}
		for _, p := range st.Pending {
			if hash == "" || sha256Hex([]byte(p.Bearer)) == hash {
				st.Pending = append(st.Pending, pendingEntry{Attempt: "secondjoin", Kind: "session", Intent: intent,
					ConversationRef: optionalString(wpConversation), Scope: overScope, Bearer: p.Bearer})
				return true, nil
			}
		}
		t.Error("no entry holds the credential that the second join reuses")
		return false, nil
	}); err != nil {
		t.Error(err)
	}
}

// second wraps reply so that a second join opens another join with the
// credential while the first command waits for its reply. hash "" takes the
// credential that the request sent.
func (bus *overBus) second(t *testing.T, hash string, reply func(string, map[string]json.RawMessage) (int, []byte)) func(string, map[string]json.RawMessage) (int, []byte) {
	return func(path string, body map[string]json.RawMessage) (int, []byte) {
		if hash == "" {
			hash = fieldString(body, "bearer_sha256")
		}
		bus.reuse(t, hash, &overSecond)
		return reply(path, body)
	}
}

func (bus *overBus) names(t *testing.T, intent string) bool {
	t.Helper()
	st, err := bus.local.loadBearers()
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(st.Pending, func(p pendingEntry) bool { return sameString(p.Intent, &intent) })
}

// Risk (agent-bus#273, D117): a stale or saved reply deletes the record that
// recovers a newer join's session. Only a reply that the bus didn't mark as
// replayed says which join is open, and only for what was stored before the
// request was sent.
func TestOnlyFreshFactsRemoveAnOlderJoinsRecord(t *testing.T) {
	for _, tc := range []struct {
		name string
		step func(*testing.T, *overBus)
		gone bool
	}{
		{"a fresh ok for a new join", func(t *testing.T, bus *overBus) {
			lead := &JoinScope{Project: "project", Role: "lead"}
			bus.run(t, 0, func(string, map[string]json.RawMessage) (int, []byte) {
				result := wpJoinResult("awaiting_approval", lead, nil, nil)
				result["intent"] = core.IntentView{ID: overNewer, State: "awaiting_approval", Scope: lead}
				return 200, wpOK("session.join", result)
			}, "session", "join", "--conversation", wpConversation, "--project", "project", "--role", "lead")
		}, true},
		{"session join --attempt gets a saved reply", func(t *testing.T, bus *overBus) {
			lost := wpAttempt(t, bus.local, bus.join(t, 3, overLost))
			bus.run(t, 0, overJoin(overNewer, "awaiting_approval", true), "session", "join", "--attempt", lost.Ref)
		}, false},
		{"a first send with a reused retry key gets a saved reply", func(t *testing.T, bus *overBus) {
			key := filepath.Join(t.TempDir(), "key")
			if err := platform.WriteAtomic(key, []byte(strings.Repeat("k", 43)+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			bus.join(t, 0, overJoin(overNewer, "awaiting_approval", true), "--retry-key-file", key)
		}, false},
		{"an older cancelled join is named while this one is open", func(t *testing.T, bus *overBus) {
			bus.join(t, 2, overRefusal("session.join", contract.CodeStateConflict, overOlder, "cancelled"))
		}, false},
		{"a refusal names the join as joined", func(t *testing.T, bus *overBus) {
			bus.join(t, 2, overRefusal("session.join", contract.CodeStateConflict, wpIntent, "joined"))
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := overStart(t)
			a := bus.unfinished(t)
			tc.step(t, bus)
			record, copy := bus.kept(t, a.Ref)
			if record == tc.gone || copy == tc.gone || tc.gone && bus.names(t, wpIntent) {
				t.Fatalf("record kept %t, copy kept %t, want both gone %t; an entry still names the older join: %t",
					record, copy, tc.gone, bus.names(t, wpIntent))
			}
		})
	}

	// A read of the older join is sent while the newer join waits for its
	// reply. Its own reply names the older join as open and arrives after the
	// newer join was acknowledged. The newer join's entry got its intent after
	// the read was sent, and its record wasn't stored before.
	t.Run("a reply about an older join arrives after the newer record was made", func(t *testing.T) {
		bus := overStart(t)
		bus.join(t, 0, overJoin(overOlder, "awaiting_approval", false))
		type gate struct{ arrived, release chan struct{} }
		newer, read := gate{make(chan struct{}), make(chan struct{})}, gate{make(chan struct{}), make(chan struct{})}
		bus.reply = func(path string, body map[string]json.RawMessage) (int, []byte) {
			held, id := newer, wpIntent
			if body["from_intent"] != nil {
				held, id = read, overOlder
			}
			held.arrived <- struct{}{}
			<-held.release
			return overJoin(id, "awaiting_approval", false)(path, body)
		}
		send := func(held gate, call func(*Client) (Reply, error)) chan contract.Code {
			done := make(chan contract.Code, 1)
			go func() {
				reply, err := call(NewClient(NewLocal(bus.local.configDir, bus.local.stateDir), nil))
				if err != nil {
					reply.Code = refusalCode(err)
				}
				done <- reply.Code
			}()
			select {
			case <-held.arrived:
			case code := <-done:
				t.Fatalf("a request ended before the bus held it: %s", code)
			}
			return done
		}
		joined := send(newer, func(c *Client) (Reply, error) { return c.Join(context.Background(), wpConversation, overScope) })
		late := send(read, func(c *Client) (Reply, error) {
			request, err := AttachPollRequest(wpConversation, overOlder)
			if err != nil {
				return Reply{}, err
			}
			return c.Call(context.Background(), request)
		})
		close(newer.release)
		if code := <-joined; code != contract.CodeOK {
			t.Fatalf("the newer join returned %s", code)
		}
		a := bus.acknowledge(t, wpIntent)
		close(read.release)
		if code := <-late; code != contract.CodeOK {
			t.Fatalf("the late reply returned %s", code)
		}
		if record, copy := bus.kept(t, a.Ref); !record || !copy || !bus.names(t, wpIntent) {
			t.Fatalf("the late reply removed the newer join's record (kept %t), copy (kept %t) or entry (kept %t)", record, copy, bus.names(t, wpIntent))
		}
	})
}

// Risk (agent-bus#273, D117): a clean-up removes a record's credential copy and
// leaves the record, which then recovers nothing, or removes the record of a
// join that isn't over. After every path, a record has its copy or both are gone.
func TestRecordAndCopyGoTogether(t *testing.T) {
	cancelled := overRefusal("session.join", contract.CodeStateConflict, wpIntent, "cancelled")
	replay := func(reply func(string, map[string]json.RawMessage) (int, []byte), named bool) func(*testing.T, *overBus, attemptRecord) {
		return func(t *testing.T, bus *overBus, a attemptRecord) {
			raw := bus.run(t, 2, reply, "governance", "acknowledge", "--attempt", a.Ref)
			var envelope struct{ Attempt string }
			if err := json.Unmarshal(raw, &envelope); err != nil || (envelope.Attempt == a.Ref) != named {
				t.Fatalf("the refusal names the attempt: %t, want %t (%v)", envelope.Attempt != "", named, err)
			}
		}
	}
	for _, tc := range []struct {
		name string
		step func(*testing.T, *overBus, attemptRecord)
		busy bool // another command holds the record's lock
		gone bool
	}{
		{"session cancel", func(t *testing.T, bus *overBus, _ attemptRecord) {
			bus.run(t, 0, func(string, map[string]json.RawMessage) (int, []byte) {
				return 200, wpOK("session.cancel", map[string]any{"intent": core.IntentView{ID: wpIntent, State: "cancelled", Scope: overScope}})
			}, "session", "cancel", "--intent", wpIntent)
			if st, err := bus.local.loadBearers(); err != nil || len(st.Pending) != 0 {
				t.Fatalf("the cancelled join left %d pending entries: %v", len(st.Pending), err)
			}
		}, false, true},
		{"session cancel, and a second join reused the credential before the reply", func(t *testing.T, bus *overBus, _ attemptRecord) {
			st, err := bus.local.loadBearers()
			if err != nil || len(st.Pending) == 0 {
				t.Fatalf("the join has no entry: %v", err)
			}
			bus.run(t, 0, bus.second(t, sha256Hex([]byte(st.Pending[0].Bearer)), func(string, map[string]json.RawMessage) (int, []byte) {
				return 200, wpOK("session.cancel", map[string]any{"intent": core.IntentView{ID: wpIntent, State: "cancelled", Scope: overScope}})
			}), "session", "cancel", "--intent", wpIntent)
			if st, err := bus.local.loadBearers(); err != nil || len(st.Pending) != 1 || st.pending("secondjoin") == nil {
				t.Fatalf("%d entries are left, want only the second join's: %v", len(st.Pending), err)
			}
		}, false, true},
		// A launch join can open another join with a cancelled join's credential.
		{"an acknowledgement is told that its join was cancelled, and another join is open with the credential", func(t *testing.T, bus *overBus, a attemptRecord) {
			bus.reuse(t, "", &overSecond)
			replay(overRefusal("governance.acknowledge", contract.CodeStateConflict, wpIntent, "cancelled"), false)(t, bus, a)
			if _, kept := bus.kept(t, "secondjoin"); !kept {
				t.Fatal("the open join's entry went")
			}
		}, false, true},
		{"a saved session cancel reply, and another join holds the credential without an intent", func(t *testing.T, bus *overBus, _ attemptRecord) {
			// The other join's reply was lost. Its record keeps the entry from the sweep.
			other := wpAttempt(t, bus.local, bus.join(t, 3, overLost))
			if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
				st.pending(other.Ref).Intent = nil
				return true, nil
			}); err != nil {
				t.Fatal(err)
			}
			bus.run(t, 0, func(string, map[string]json.RawMessage) (int, []byte) {
				return 200, contract.Envelope("session.cancel", contract.Result{Code: contract.CodeOK, Replayed: true,
					Data: map[string]any{"intent": core.IntentView{ID: wpIntent, State: "cancelled", Scope: overScope}}})
			}, "session", "cancel", "--intent", wpIntent)
			if _, kept := bus.kept(t, other.Ref); !kept {
				t.Fatal("the other join's entry went")
			}
		}, false, true},
		{"a join is told that the join was cancelled, and another join's entry learned its intent meanwhile", func(t *testing.T, bus *overBus, _ attemptRecord) {
			bus.reuse(t, "", nil)
			bus.join(t, 2, bus.second(t, "", cancelled))
			if _, kept := bus.kept(t, "secondjoin"); !kept {
				t.Fatal("the other join's entry went")
			}
		}, false, true},
		// The bus names the newest join, with choices, to a join with from_intent.
		// That says nothing about the credential that was sent.
		{"a join with a new credential is told of another cancelled join, and a second join reused the credential", func(t *testing.T, bus *overBus, _ attemptRecord) {
			bus.join(t, 2, bus.second(t, "", overRefusal("session.join", contract.CodeChoiceRequired, overOlder, "cancelled")), "--from-intent", overNewer)
			if _, kept := bus.kept(t, "secondjoin"); !kept {
				t.Fatal("the second join's entry went")
			}
		}, false, false},
		{"a join is told that the join was cancelled", func(t *testing.T, bus *overBus, _ attemptRecord) {
			bus.join(t, 2, cancelled)
		}, false, true},
		{"a join is told that the join expired", func(t *testing.T, bus *overBus, _ attemptRecord) {
			bus.join(t, 2, overRefusal("session.join", contract.CodeChoiceRequired, wpIntent, "expired"))
		}, false, true},
		{"a replay is told that its own join was cancelled",
			replay(overRefusal("governance.acknowledge", contract.CodeStateConflict, wpIntent, "cancelled"), false), false, true},
		{"a replay gets a bare conflict",
			replay(overRefusal("governance.acknowledge", contract.CodeStateConflict, "", ""), true), false, false},
		{"attach adopts a newer join", func(t *testing.T, bus *overBus, _ attemptRecord) {
			// A saved reply gives the newer join an entry and says nothing about which join is open.
			bus.join(t, 0, overJoin(overNewer, "awaiting_approval", true))
			if adopted, err := bus.local.AdoptJoinCandidate(wpConversation, overNewer, "", wpIntent); err != nil || !adopted {
				t.Fatalf("the newer join was not adopted: %v", err)
			}
		}, false, false},
		{"the join was cancelled while the record's lock is busy", func(t *testing.T, bus *overBus, _ attemptRecord) {
			bus.join(t, 2, cancelled)
		}, true, false},
		{"the join was cancelled, and the record's deletion isn't confirmed", func(t *testing.T, bus *overBus, a attemptRecord) {
			if failRecordSync == nil {
				t.Skip("no directory flush to fail on this platform")
			}
			failRecordSync(t, bus.local.attemptFile(a.Ref))
			bus.unconfirmed = true
			bus.join(t, 2, cancelled)
		}, false, true},
		{"the join was cancelled, and the record has a mark of an earlier session", func(t *testing.T, bus *overBus, a attemptRecord) {
			// The record stays the operator's (D111).
			if err := bus.local.savePredecessor(a.Ref, wpSession); err != nil {
				t.Fatal(err)
			}
			bus.join(t, 2, cancelled)
		}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := overStart(t)
			a := bus.unfinished(t)
			if tc.busy {
				unlock, err := bus.local.lockAttempt(a.Ref, false)
				if err != nil {
					t.Fatal(err)
				}
				defer unlock()
			}
			tc.step(t, bus, a)
			if record, copy := bus.kept(t, a.Ref); record == tc.gone || copy == (tc.gone && !bus.unconfirmed) {
				t.Fatalf("record kept %t, copy kept %t, want both gone %t (copy kept after an unconfirmed deletion: %t)", record, copy, tc.gone, bus.unconfirmed)
			}
		})
	}
}

// Risk (agent-bus#291, D117): the entry of a join that a newer join replaced
// stays, and enrolment keeps asking about the old join. An entry that a record
// still needs must stay, and only a fresh ok may remove one.
func TestReplacedEntryGoesWhenItsRecordIsGone(t *testing.T) {
	menu := func(string, map[string]json.RawMessage) (int, []byte) {
		return 200, wpOK("session.join", wpJoinResult("available", nil, nil, nil))
	}
	for _, tc := range []struct {
		name   string
		needed bool // a record still needs the old entry
		marked bool // the old entry replaces a session: it is a mark of an earlier session (D111)
		reply  func(string, map[string]json.RawMessage) (int, []byte)
		exit   int
		kept   bool
	}{
		{"a fresh ok, and the entry's record is gone", false, false, overJoin(overNewer, "awaiting_approval", false), 0, false},
		{"a fresh ok, and the entry's record remains", true, false, overJoin(overNewer, "awaiting_approval", false), 0, true},
		{"a fresh ok, and the entry replaces a session", false, true, overJoin(overNewer, "awaiting_approval", false), 0, true},
		{"a saved ok", false, false, overJoin(overNewer, "awaiting_approval", true), 0, true},
		{"a refusal that names the open join", false, false, overRefusal("session.join", contract.CodeChoiceRequired, overNewer, "awaiting_approval"), 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := overStart(t)
			bus.run(t, 0, menu, "session", "join", "--conversation", wpConversation)
			if tc.needed {
				// A read of the menu loses its reply: its record keeps the menu's entry.
				bus.run(t, 3, overLost, "session", "join", "--conversation", wpConversation, "--from-intent", wpIntent)
			}
			if tc.marked {
				if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
					st.Pending[0].ReplacesSession = &wpSession
					return true, nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			bus.join(t, tc.exit, tc.reply, "--from-intent", wpIntent)
			if kept := bus.names(t, wpIntent); kept != tc.kept || tc.exit == 0 && !bus.names(t, overNewer) {
				t.Fatalf("the replaced join's entry is kept: %t, want %t; the newer join has an entry: %t", kept, tc.kept, bus.names(t, overNewer))
			}
		})
	}
}

// Risk (agent-bus#273, D117): after one record recovers the session, another
// record of the same join stays with its credential copy. A later join of
// the conversation then reuses the saved session's credential, and the bus
// refuses it.
func TestSavedSessionRemovesTheJoinsOtherRecords(t *testing.T) {
	bus := overStart(t)
	var hashes []string
	capture := func(path string, body map[string]json.RawMessage) (int, []byte) {
		hashes = append(hashes, sha256Hex(body["bearer_sha256"]))
		return overJoin(wpIntent, "awaiting_approval", len(hashes) == 1)(path, body)
	}
	// Another join of the conversation has an unfinished acknowledgement too.
	// The saved reply of this join doesn't say that the other one is over.
	lead := &JoinScope{Project: "project", Role: "lead"}
	bus.run(t, 0, func(string, map[string]json.RawMessage) (int, []byte) {
		result := wpJoinResult("awaiting_approval", lead, nil, nil)
		result["intent"] = core.IntentView{ID: overNewer, State: "awaiting_approval", Scope: lead}
		return 200, wpOK("session.join", result)
	}, "session", "join", "--conversation", wpConversation, "--project", "project", "--role", "lead")
	other := bus.acknowledge(t, overNewer)
	bus.join(t, 0, capture)
	first, second := bus.acknowledge(t, wpIntent), bus.acknowledge(t, wpIntent)
	bus.run(t, 0, func(string, map[string]json.RawMessage) (int, []byte) {
		return 200, wpOK("governance.acknowledge", wpAckResult(wpSessionView(wpSession, "idle")))
	}, "governance", "acknowledge", "--attempt", first.Ref)
	state, err := bus.local.ReadConversation(wpConversation)
	if record, copy := bus.kept(t, second.Ref); err != nil || state.Session != wpSession || record || copy {
		t.Fatalf("session saved %t; the join's other record is kept %t, its copy %t: %v", state.Session != "", record, copy, err)
	}
	// A saved session isn't shown live: only the same join's records go.
	if record, copy := bus.kept(t, other.Ref); !record || !copy {
		t.Fatalf("another join's record is kept %t, its copy %t, want both", record, copy)
	}
	// The agent leaves and joins again.
	if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
		st.Sessions = nil
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	bus.join(t, 0, capture)
	if len(hashes) != 2 || hashes[0] == hashes[1] {
		t.Fatalf("the later join reused the saved session's credential (%d joins)", len(hashes))
	}
}

// Risk (D117, AD-10): the clean-up for a live session removes what a newer
// command stored, or runs for another session than the one that is saved.
func TestLiveSessionRemovesWhatFirstJoinsLeft(t *testing.T) {
	for _, tc := range []struct {
		name    string
		session string
		gone    bool
	}{
		{"the saved session is live", wpSession, true},
		{"another session is saved by now", "s-" + strings.Repeat("7", 26), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := overStart(t)
			a := bus.unfinished(t)
			unanswered := wpAttempt(t, bus.local, bus.join(t, 3, overLost))
			later := "laterjoin"
			store := func(change func(*bearerStore)) bearerStore {
				t.Helper()
				var st bearerStore
				if err := bus.local.mutateBearers(func(current *bearerStore) (bool, error) {
					change(current)
					st = *current
					return true, nil
				}); err != nil {
					t.Fatal(err)
				}
				return st
			}
			// An unanswered join that learns its intent after the read and is then settled.
			learns := "learnsjoin"
			before := store(func(st *bearerStore) {
				st.Sessions = []sessionEntry{{ConversationRef: wpConversation, Session: wpSession, Project: "project", Role: "worker", Bearer: "example-session"}}
				st.Pending = append(st.Pending, pendingEntry{Attempt: learns, Kind: "session", Intent: &overOlder,
					ConversationRef: optionalString(wpConversation), Scope: overScope, Bearer: "example-learns"})
			})
			store(func(st *bearerStore) {
				st.pending(learns).Intent = &overNewer
				st.Pending = append(st.Pending, pendingEntry{Attempt: later, Kind: "session", Intent: &overNewer,
					ConversationRef: optionalString(wpConversation), Scope: overScope, Bearer: "example-later"})
			})
			if err := NewClient(bus.local, nil).dropFirstJoins(&before, wpConversation, tc.session, "", ""); err != nil {
				t.Fatal(err)
			}
			record, copy := bus.kept(t, a.Ref)
			join, entry := bus.kept(t, unanswered.Ref)
			_, stored := bus.kept(t, later)
			if _, learned := bus.kept(t, learns); record == tc.gone || copy == tc.gone || join == tc.gone || entry == tc.gone || !stored || !learned {
				t.Fatalf("kept: record %t, copy %t, unanswered join %t, its entry %t, want all gone %t; kept: the entry stored later %t, the entry with a new intent %t",
					record, copy, join, entry, tc.gone, stored, learned)
			}
		})
	}
}

// Risk (agent-bus#273): a join's reply is lost, so its entry
// names no intent, and the join is cancelled. A join that names no intent is
// refused only for the credential that it sent, and each new join sends that
// credential again. The entry goes with the refusal, so the next join sends a
// new credential.
func TestCancelledCredentialGoesWithoutAnIntent(t *testing.T) {
	bus := overStart(t)
	// Two unfinished acknowledgements of a join that the refusal doesn't name:
	// one copy holds the credential that the join sends, and the other one
	// holds another credential.
	same, other := bus.unfinished(t), bus.acknowledge(t, wpIntent)
	if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
		st.pending(other.Ref).Bearer = strings.Repeat("O", 43)
		st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool { return p.Intent != nil })
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	a := wpAttempt(t, bus.local, bus.join(t, 3, overLost))
	// The bus's refusal of a cancelled credential has no choices.
	bus.join(t, 2, func(string, map[string]json.RawMessage) (int, []byte) {
		return 409, contract.RefusalEnvelope("session.join", contract.Refuse(contract.CodeStateConflict).
			WithData(map[string]any{"intent": core.IntentView{ID: overOlder, State: "cancelled", Scope: overScope}}))
	})
	// The dead credential's acknowledgement goes with its copy (D117): it can
	// recover nothing, and its copy would be sent in every later join.
	st, err := bus.local.loadBearers()
	if err != nil || len(st.Pending) != 1 || st.pending(other.Ref) == nil {
		t.Fatalf("%d entries are left, want only the copy with another credential (load error %v)", len(st.Pending), err)
	}
	if record, _ := bus.kept(t, same.Ref); record {
		t.Fatal("the acknowledgement whose copy holds the cancelled credential stayed")
	}
	if record, _ := bus.kept(t, other.Ref); !record {
		t.Fatal("an acknowledgement with another credential went")
	}
	if record, _ := bus.kept(t, a.Ref); !record {
		t.Fatal("the unanswered join's record went; it is the operator's to discard")
	}
}
