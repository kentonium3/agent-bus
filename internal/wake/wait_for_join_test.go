package wake

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/wake/instructions"
)

// editBearers rewrites the local bearer store the way another process on the
// machine does: the operator's /agent-bus run (`enroll advance`).
func editBearers(t *testing.T, f *fakeBus, edit func(store object)) {
	t.Helper()
	path := filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json")
	raw, err := os.ReadFile(path)
	must(t, err)
	var store object
	must(t, json.Unmarshal(raw, &store))
	edit(store)
	raw, err = json.Marshal(store)
	must(t, err)
	must(t, platform.WriteAtomic(path, raw, 0600))
}

// savePendingJoin saves the intent `enroll advance` holds while its menu is open.
func savePendingJoin(t *testing.T, f *fakeBus) {
	t.Helper()
	editBearers(t, f, func(store object) {
		store["pending"] = append(store["pending"].([]any), object{"attempt": "example456", "kind": "session",
			"intent": intentID, "conversation_ref": conversation, "scope": nil, "replaces_session": nil,
			"bearer": "example-pending-bearer-value"})
	})
}

// Risk: a session started by `agent-bus claude` that the operator never
// enrols creates a join intent on the bus, or is pushed a role menu, an offer
// or any other notification, with or without an intent saved by an unfinished
// /agent-bus run (agent-bus#428).
func TestWaitForJoinNeverEnrolledStaysSilent(t *testing.T) {
	f := startBus(t, false)
	const second = 40 * time.Millisecond
	p := f.startWaitingPeer(t, second)
	p.handshake()
	p.quiet(5 * second)
	savePendingJoin(t, f) // the /agent-bus run owns this intent; attach never polls it
	p.quiet(5 * second)
	if got := f.snapshot(); len(got) != 0 {
		t.Fatalf("an unjoined launcher session called the bus: %s", got[0].Operation)
	}
	p.input.Close()
	if stderr := p.finish(0, f); stderr != "" {
		t.Fatalf("an unjoined launcher session wrote a diagnostic: %q", stderr)
	}
}

// Risk: after the operator enrols through /agent-bus, the waiting attach never
// adopts the saved session, joins on its own, prompts more than once, or does
// not reach readiness and wake notifications, or a later policy change does
// not present the instructions once on the channel (agent-bus#428).
func TestWaitForJoinAdoptsOperatorEnrolment(t *testing.T) {
	f := startBus(t, false)
	f.policy(2, 4)
	// The project policy changes while the adopted session is live: the
	// heartbeat expires and the continuity rejoin waits for acknowledgement.
	var changed, acknowledged atomic.Bool
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		switch {
		case req.Operation == "message.read":
			f.page(w, req, false, itemFixture(deliveryID, "pending", 1))
		case req.Operation == "session.refresh" && changed.Load() && !acknowledged.Load():
			f.reply(w, req, contract.CodeSessionExpired, nil)
		case req.Operation == "session.join" && !changed.Load():
			f.t.Error("attach joined before the policy changed")
			w.WriteHeader(400)
		case req.Operation == "session.join" && !acknowledged.Load():
			f.reply(w, req, contract.CodeOK, policyWaitFixture(digest))
		case req.Operation == "session.join":
			f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, []object{}, nil, sessionFixture()))
		default:
			f.normal(w, r, req)
		}
	})
	const second = 40 * time.Millisecond
	p := f.startWaitingPeer(t, second)
	p.handshake()
	p.quiet(5 * second)
	if len(f.snapshot()) != 0 {
		t.Fatal("attach called the bus before the operator enrolled")
	}
	// `enroll advance` reaches joined and saves the session.
	editBearers(t, f, func(store object) {
		store["sessions"] = []object{{"conversation_ref": conversation, "session": sessionID, "project": "example", "role": "worker", "bearer": sessionBearer}}
	})
	nonce := confirmation(t, p.next()) // the process's one prompt
	checkHint(t, p.next(), deliveryID) // the normal wake path
	checkRefresh(t, f.await("session.refresh", "", 1)[0], sessionBearer)
	runCandidate(t, nonce, accepted)
	f.await("observation.report", "wake_readiness", 1)
	p.quiet(p.quietWindow())
	changed.Store(true)
	notice := p.next()
	if notice.Params.Content != instructions.Quote("worker", "example", instructionsText) ||
		!reflect.DeepEqual(notice.Params.Meta, object{"intent": scopedIntent, "digest": digest}) {
		t.Fatalf("the policy change did not present the instructions: %q %v", notice.Params.Content, notice.Params.Meta)
	}
	polls := len(f.await("session.join", "", 3)) // unchanged polls present nothing more
	acknowledged.Store(true)                     // the agent acknowledges through the CLI
	f.await("session.refresh", "", len(f.requestsFor("session.refresh", ""))+2)
	p.quiet(p.quietWindow())
	p.input.Close()
	p.finish(0, f)
	if strings.Count(p.stdout.String(), `"digest"`) != 1 || polls < 3 {
		t.Fatal("the instructions were not presented exactly once")
	}
	if strings.Count(p.stdout.String(), `"channel_nonce"`) != 1 {
		t.Fatal("the adopted session was not prompted exactly once")
	}
}

// Risk: a joined launcher session that the bus retires or expires is pushed
// the refusal's runnable enrol or join command through the channel, so the
// agent can rejoin without the operator's /agent-bus (agent-bus#428).
func TestWaitForJoinTerminalReportCarriesNoCommand(t *testing.T) {
	for name, refusal := range map[string]*contract.Refusal{
		"not_member": sessionRetired(),
		"session_expired": contract.Refuse(contract.CodeSessionExpired).
			WithCommand("agent-bus session join --conversation " + conversation),
	} {
		t.Run(name, func(t *testing.T) {
			f := startBus(t, true)
			f.policy(2, 4)
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				// The heartbeat, the recover and the continuity rejoin are all refused.
				if req.Operation == "session.refresh" || req.Operation == "session.join" {
					f.refuse(w, req, refusal)
					return
				}
				f.normal(w, r, req)
			})
			p := f.startWaitingPeer(t, 40*time.Millisecond)
			p.handshake()
			msg := p.next()
			stderr := p.finish(2, f)
			step, _ := msg.Params.Meta["next_step"].(string)
			for _, text := range []string{msg.Params.Content, step, stderr, p.stdout.String()} {
				if strings.Contains(text, "enroll advance") || strings.Contains(text, "session join") {
					t.Fatalf("the terminal report carries a runnable join command: %q", text)
				}
			}
			if msg.Params.Meta["code"] != name || !strings.Contains(step, "/agent-bus") ||
				!strings.Contains(msg.Params.Content, "/agent-bus") || !strings.Contains(stderr, "/agent-bus") {
				t.Fatalf("the terminal report does not send the agent to the operator: %q %v", msg.Params.Content, msg.Params.Meta)
			}
		})
	}
}
