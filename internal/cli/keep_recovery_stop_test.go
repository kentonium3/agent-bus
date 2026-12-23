//go:build unix

package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type stopped struct{}

// stopCommand runs a command, and stops it before published step n (a store
// save, a folder flush or a named point such as "recorded"), or right after
// it. From then on every store save and flush fails, and the attempts folder
// is read-only, so no record is written or removed. Deferred unlocks still
// run. It reports whether the command got that far.
func stopCommand(t *testing.T, l *Local, n int, after bool, run func()) (reached bool) {
	t.Helper()
	attempts := filepath.Dir(l.attemptFile("a"))
	failure, seen, frozen := errors.New("the process has stopped"), 0, false
	stop := func() {
		frozen = true
		if err := os.Chmod(attempts, 0500); err != nil {
			t.Error(err)
		}
		panic(stopped{})
	}
	step := func(publish func() error) error {
		if frozen {
			return failure
		}
		if seen == n && !after {
			stop()
		}
		seen++
		err := publish()
		if seen == n+1 && after {
			stop()
		}
		return err
	}
	saveBearerStore = func(path string, data []byte, mode os.FileMode) error {
		return step(func() error { return platform.WriteAtomicStrict(path, data, mode) })
	}
	syncAttemptDirectory = func(path string) error { return step(func() error { return syncDirectory(path) }) }
	crashPoint = func(string) { _ = step(func() error { return nil }) }
	defer func() {
		saveBearerStore, syncAttemptDirectory, crashPoint = platform.WriteAtomicStrict, syncDirectory, nil
		if err := os.Chmod(attempts, 0700); err != nil {
			t.Error(err)
		}
		if failure := recover(); failure != nil {
			if _, ok := failure.(stopped); !ok {
				panic(failure)
			}
			reached = true
		}
	}()
	run()
	return false
}

// Risk (agent-bus#273, D117): a command stops between two steps, and the
// session's only record or its credential copy is gone before the session is
// saved; or a cancel removes them before the bus has the cancel. After the
// restart, the next command must find the record with its copy, or the saved
// session.
func TestKeepRecoveryAfterAStop(t *testing.T) {
	type reply = func(string, map[string]json.RawMessage) (int, []byte)
	joined := func(string, map[string]json.RawMessage) (int, []byte) {
		return 200, wpOK("governance.acknowledge", wpAckResult(wpSessionView(wpSession, "idle")))
	}
	for _, tc := range []struct {
		name string
		// records is the number of unfinished acknowledgements of the join.
		records int
		command func(a attemptRecord) []string
		reply   reply
		// saved: the command saves the session. Otherwise it ends the join.
		saved bool
	}{
		{"a recovery", 1, func(a attemptRecord) []string {
			return []string{"governance", "acknowledge", "--attempt", a.Ref}
		}, joined, true},
		{"a recovery, and the clean-up of the join's other record", 2, func(a attemptRecord) []string {
			return []string{"governance", "acknowledge", "--attempt", a.Ref}
		}, joined, true},
		{"an accepted cancel", 1, func(attemptRecord) []string {
			return []string{"session", "cancel", "--intent", wpIntent}
		}, func(string, map[string]json.RawMessage) (int, []byte) {
			return 200, wpOK("session.cancel", map[string]any{"intent": core.IntentView{ID: wpIntent, State: "cancelled", Scope: overScope}})
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stops, unsent := 0, 0
			for n, after := 0, false; ; n, after = n+btoi(after), !after {
				bus := overStart(t)
				a := bus.unfinished(t)
				others := make([]attemptRecord, tc.records-1)
				for i := range others {
					others[i] = bus.acknowledge(t, wpIntent)
				}
				sent := 0
				bus.reply = func(path string, body map[string]json.RawMessage) (int, []byte) {
					sent++
					return tc.reply(path, body)
				}
				if !stopCommand(t, bus.local, n, after, func() { wpMain(t, "", tc.command(a)...) }) {
					break
				}
				stops++
				state, err := bus.local.ReadConversation(wpConversation)
				if err != nil {
					t.Fatal(err)
				}
				record, copy := bus.kept(t, a.Ref)
				if sent == 0 {
					unsent++
				}
				for _, other := range others {
					if record, copy := bus.kept(t, other.Ref); record && !copy {
						t.Fatalf("a stop at step %d (after it: %t): the join's other record is kept without its copy", n, after)
					}
				}
				// Until the session is saved, or the bus has the cancel, the record and its copy stay.
				// A record never stays without its copy.
				if open := tc.saved || sent == 0; open && state.Session != wpSession && !(record && copy) || record && !copy {
					t.Fatalf("a stop at step %d (after it: %t): the record is kept %t, its copy %t, the session is saved %t, %d requests were sent",
						n, after, record, copy, state.Session == wpSession, sent)
				}
				if !record || !tc.saved {
					continue
				}
				// The next command after the restart finds the record, and saves the session.
				bus.run(t, 0, joined, "governance", "acknowledge", "--attempt", a.Ref)
				state, err = bus.local.ReadConversation(wpConversation)
				if record, copy := bus.kept(t, a.Ref); err != nil || state.Session != wpSession || record || copy {
					t.Fatalf("after a stop at step %d (after it: %t), the next command left: the record %t, its copy %t, the session saved %t: %v",
						n, after, record, copy, state.Session == wpSession, err)
				}
			}
			if stops < 4 || unsent == 0 {
				t.Fatalf("the command was stopped at %d steps only, %d of them before the request was sent", stops, unsent)
			}
		})
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
