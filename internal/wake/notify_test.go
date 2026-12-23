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
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestNotifyPreferences(t *testing.T) {
	for _, tc := range []struct {
		name, wake, kind string
		groupProgress    bool
		to               []string
		want             bool
	}{
		{"mute wins", "off", "question", true, []string{sessionID}, false},
		{"no cache", "", "question", true, []string{sessionID}, false},
		{"direct note", "on", "note", false, []string{sessionID}, true},
		{"mixed progress", "on", "progress", false, []string{"role:worker", sessionID}, true},
		{"group question", "on", "question", false, []string{"role:worker"}, true},
		{"group request", "on", "request", false, []string{"role:lead"}, true},
		{"group blocker", "on", "blocker", false, []string{"role:lead"}, true},
		{"group note", "on", "note", true, []string{"role:worker"}, false},
		{"lead-to-worker progress on", "on", "progress", true, []string{"role:worker"}, true},
		{"worker-to-lead progress on", "on", "progress", true, []string{"role:lead"}, true},
		{"lead-to-worker progress off", "on", "progress", false, []string{"role:worker"}, false},
		{"worker-to-lead progress off", "on", "progress", false, []string{"role:lead"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefs := notifyPreferences{Wake: tc.wake, GroupProgress: tc.groupProgress}
			if got := prefs.allows(sessionID, deliveryCandidate{kind: tc.kind, to: tc.to}); got != tc.want {
				t.Fatalf("allows = %v, want %v", got, tc.want)
			}
		})
	}
}

func wakeStatusFixture(conduct, wake string, progress bool, wakesFor object) object {
	return object{"sessions": []object{{
		"session": sessionID, "role": "worker", "state": "idle", "presence": "idle",
		"preferences": object{"conduct": conduct, "wake": wake, "wake_group_progress": progress},
		"wakes_for":   wakesFor, "readiness": nil, "last_notified_at": nil,
	}}}
}

func TestPollPreferenceDecisions(t *testing.T) {
	const secondDirect = "d-00000000000000000000000003"
	group := itemFixture(anotherDelivery, "pending", 2)
	group["message"].(object)["kind"] = "progress"
	group["message"].(object)["to"] = []string{"role:worker"}
	direct := itemFixture(deliveryID, "pending", 1)
	newDirect := itemFixture(secondDirect, "pending", 3)

	type round struct {
		first, second []object
		code          contract.Code
		wake          string
		progress      bool
		want          []string
		logs          int
		noCandidates  bool
	}
	for _, tc := range []struct {
		name   string
		rounds []round
	}{
		{"cached on, mixed pages, and re-enable", []round{
			{first: []object{direct}, code: contract.CodeOK, wake: "on", want: []string{deliveryID}},
			{first: []object{group}, second: []object{newDirect}, code: contract.CodeInternalError, want: []string{secondDirect}, logs: 1},
			{first: []object{group}, code: contract.CodeBusUnreachable, logs: 1},
			{first: []object{group}, code: contract.CodeForbidden, logs: 1},
			{first: []object{group}, code: contract.CodeOK, wake: "on", progress: true, want: []string{anotherDelivery}, logs: 1},
			{first: []object{group}, logs: 1, noCandidates: true},
		}},
		{"cached off and re-enable", []round{
			{first: []object{direct}, code: contract.CodeOK, wake: "off"},
			{first: []object{direct}, code: contract.CodeInternalError, logs: 1},
			{first: []object{direct}, code: contract.CodeBusy, logs: 1},
			{first: []object{direct}, code: contract.CodeOK, wake: "on", want: []string{deliveryID}, logs: 1},
		}},
		{"cold failure, recovery, and a second episode", []round{
			{first: []object{direct}, code: contract.CodeInternalError, logs: 1},
			{first: []object{direct}, code: contract.CodeInternalError, logs: 1},
			{first: []object{direct}, code: contract.CodeOK, wake: "on", want: []string{deliveryID}, logs: 1},
			{first: []object{group}, code: contract.CodeInternalError, logs: 2},
		}},
		{"non-transient refusal closes despite cached on", []round{
			{first: []object{direct}, code: contract.CodeOK, wake: "on", want: []string{deliveryID}},
			{first: []object{newDirect}, code: contract.CodeForbidden, logs: 1},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const heartbeat = 20 * time.Millisecond
			completed := make(chan struct{})
			next := make(chan round)
			var current round
			var reads, statuses int
			var output, log bytes.Buffer
			client := wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
				reply := cli.Reply{Code: contract.CodeOK}
				switch req.Operation {
				case "message.read":
					if req.Query["limit"] == "1" { // The wait for something newer.
						reply.Data, _ = json.Marshal(object{"items": []object{}})
						break
					}
					if req.Query["after"] == "" {
						select {
						case completed <- struct{}{}:
						case <-ctx.Done():
							return cli.Reply{}, nil
						}
						select {
						case current = <-next:
							reads, statuses = 0, 0
						case <-ctx.Done():
							return cli.Reply{}, nil
						}
					}
					reads++
					if req.Query["after"] == "" {
						reply.Data, _ = json.Marshal(object{"items": current.first, "more": current.second != nil})
					} else {
						reply.Data, _ = json.Marshal(object{"items": current.second})
					}
				case "wake.status":
					if req.Conversation != conversation || len(req.Query) != 0 || len(req.Body) != 0 || req.RetryKey != "" {
						t.Error("wake.status was not an own-session read")
					}
					statuses++
					reply.Code = current.code
					reply.Data, _ = json.Marshal(wakeStatusFixture("silent", current.wake, current.progress, nil))
				case "observation.report":
				default:
					t.Errorf("unexpected call: %s", req.Operation)
				}
				return reply, nil
			}}
			peer := mcpPeer{out: make(chan outputLine)}
			s := supervisor{client: client, conversation: conversation, peer: peer,
				log: &diagnostic{out: &log}, hinted: make(map[string]bool)}
			writer := startWorker(t.Context(), func(ctx context.Context) { peer.write(ctx, &output, func(int) {}) })
			defer writer.stop()
			poller := startWorker(t.Context(), func(ctx context.Context) {
				s.poll(ctx, sessionView{ID: sessionID}, intervals{heartbeat: heartbeat}, nil, &preferenceCache{})
			})
			defer poller.stop()
			ctx, cancel := testContext(t, t.Context())
			defer cancel()
			checkpoint := func() {
				t.Helper()
				awaitEvent(t, ctx, completed, "poll cycle completion")
			}

			checkpoint()
			for i, step := range tc.rounds {
				start := time.Now()
				next <- step
				checkpoint()
				wantReads, wantStatuses := 1, 1
				if step.second != nil {
					wantReads++
				}
				if step.noCandidates {
					wantStatuses = 0
				}
				if reads != wantReads || statuses != wantStatuses {
					t.Fatalf("round %d: %d inbox and %d status calls, want %d and %d", i, reads, statuses, wantReads, wantStatuses)
				}
				if len(step.want) == 0 {
					if output.Len() != 0 {
						t.Fatalf("round %d: suppressed decision emitted a hint", i)
					}
					if time.Since(start) < heartbeat {
						t.Fatalf("round %d: suppressed decision skipped its heartbeat wait", i)
					}
				} else {
					var msg peerMessage
					must(t, json.Unmarshal(output.Bytes(), &msg))
					checkHint(t, msg, step.want...)
				}
				output.Reset()
				if got := strings.Count(log.String(), "could not read wake.status"); got != step.logs {
					t.Fatalf("round %d: got %d preference failure logs, want %d", i, got, step.logs)
				}
			}
		})
	}
}

func TestWakeStatusMembershipFailureEndsPoll(t *testing.T) {
	for _, code := range []contract.Code{contract.CodeSessionExpired, contract.CodeNotMember, contract.CodeUnauthenticated, contract.CodeCredentialMissing} {
		t.Run(string(code), func(t *testing.T) {
			inbox, err := json.Marshal(object{"items": []object{itemFixture(deliveryID, "pending", 1)}})
			must(t, err)
			client := wakeTestClient{call: func(_ context.Context, req cli.Request) (cli.Reply, error) {
				switch req.Operation {
				case "message.read":
					return cli.Reply{Code: contract.CodeOK, Data: inbox}, nil
				case "wake.status":
					return cli.Reply{Code: code}, nil
				default:
					t.Errorf("unexpected call: %s", req.Operation)
					return cli.Reply{}, nil
				}
			}}
			s := supervisor{client: client, peer: mcpPeer{out: make(chan outputLine)}}
			failures := make(chan terminal, 1)
			ctx, cancel := testContext(t, t.Context())
			defer cancel()
			s.poll(ctx, sessionView{ID: sessionID}, intervals{heartbeat: 20 * time.Millisecond}, failures, &preferenceCache{
				last: notifyPreferences{Wake: "on"},
			})
			select {
			case got := <-failures:
				if got.code != code {
					t.Fatalf("poll ended with %s, want %s", got.code, code)
				}
			default:
				t.Fatal("poll did not report the membership failure")
			}
		})
	}
}

func TestConfirmedQuietAttachPrintsWakesForOnce(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 2)
	wakesFor := object{"wake": "off", "direct": []any{}, "group": []any{}, "source": "membership", "summary": "Example muted policy."}
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Operation == "wake.status" {
			f.reply(w, req, contract.CodeOK, wakeStatusFixture("commentary", "off", false, wakesFor))
		} else {
			f.normal(w, r, req)
		}
	})
	p := f.startPeer(t, 50*time.Millisecond)
	p.handshake()
	nonce := confirmation(t, p.next())
	f.await("message.read", "", 1)
	if len(f.requestsFor("wake.status", "")) != 0 {
		t.Fatal("quiet, unconfirmed attach queried wake.status")
	}
	runCandidate(t, nonce, accepted)
	f.await("observation.report", "wake_readiness", 3)
	p.input.Close()
	log := p.finish(0, f)
	const prefix = "agent-bus: wakes_for "
	var lines []string
	for line := range strings.SplitSeq(log, "\n") {
		if rest, ok := strings.CutPrefix(line, prefix); ok {
			lines = append(lines, rest)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("expected one readiness wakes_for line, got %d", len(lines))
	}
	var got object
	must(t, json.Unmarshal([]byte(lines[0]), &got))
	if !reflect.DeepEqual(got, wakesFor) {
		t.Fatal("readiness did not print the bus's wakes_for object")
	}
	statuses := f.requestsFor("wake.status", "")
	if len(statuses) != 1 || statuses[0].Method != http.MethodGet || len(statuses[0].Query) != 0 ||
		statuses[0].Key != "" || statuses[0].Bearer != sessionBearer {
		t.Fatal("expected exactly one unkeyed own-session wake.status read")
	}
}

func TestReadinessStatusSeedsOnlyItsBoundCache(t *testing.T) {
	var log bytes.Buffer
	var reads int
	client := wakeTestClient{call: func(context.Context, cli.Request) (cli.Reply, error) {
		reads++
		if reads > 1 {
			return cli.Reply{Code: contract.CodeInternalError}, nil
		}
		return cli.Reply{Code: contract.CodeOK, Data: json.RawMessage(`{
			"sessions": [{"session": "` + sessionID + `",
			"preferences": {"wake": "on", "wake_group_progress": false},
			"wakes_for": {
				"wake": "on",
				"direct": "every kind",
				"group": ["blocker","question","request"],
				"source": "membership",
				"summary": "Example policy."
			}}]
		}`)}, nil
	}}
	s := supervisor{client: client, log: &diagnostic{out: &log}}
	var bound, replacement preferenceCache
	s.printWakesFor(t.Context(), sessionID, &bound)
	s.printWakesFor(t.Context(), sessionID, &bound)
	const want = "agent-bus: wakes_for " +
		`{"wake":"on","direct":"every kind","group":["blocker","question","request"],"source":"membership","summary":"Example policy."}` + "\n"
	if got := log.String(); got != want || reads != 1 {
		t.Fatalf("expected one readiness read and one compact wakes_for line, got %d reads and %q", reads, got)
	}
	direct := deliveryCandidate{kind: "note", to: []string{sessionID}}
	status, _ := bound.read(t.Context(), &s, sessionID)
	if !status.Preferences.allows(sessionID, direct) {
		t.Fatal("transient failure lost the readiness read's preferences")
	}
	status, _ = replacement.read(t.Context(), &s, sessionID)
	if status.Preferences.allows(sessionID, direct) {
		t.Fatal("a different binding inherited the previous binding's preferences")
	}
}

// Risk guarded (WP09 review, Codex 3): the seat read the poll worker makes
// before a wake is refused because the session ended, and the worker treats it
// as a held seat and polls on, so attach never stops and never shows the bus's
// command. The read ends the binding with the reply's command, like the inbox
// read. Since D107 the reminder comes from the inbox read's warnings, so the
// poll makes no session.status read.
func TestPollSideReadSessionFailureEndsPoll(t *testing.T) {
	for _, operation := range []string{"seat.status"} {
		t.Run(operation, func(t *testing.T) {
			local, _, _ := startLocal(t)
			inbox, err := json.Marshal(object{"items": []object{itemFixture(deliveryID, "pending", 1)}})
			must(t, err)
			status, err := json.Marshal(wakeStatusFixture("headlines", "on", true, nil))
			must(t, err)
			seat := "seat-example"
			session := sessionView{ID: sessionID}
			if operation == "seat.status" {
				session.Seat = &seat
			}
			client := wakeTestClient{call: func(_ context.Context, req cli.Request) (cli.Reply, error) {
				switch req.Operation {
				case "message.read":
					return cli.Reply{Code: contract.CodeOK, Data: inbox, Warnings: []cli.Warning{{Code: contract.WarnAcknowledgementStale}}}, nil
				case "wake.status":
					return cli.Reply{Code: contract.CodeOK, Data: status}, nil
				case operation:
					return cli.Reply{Code: contract.CodeNotMember, Command: retiredCommand}, nil
				default:
					t.Errorf("unexpected call: %s", req.Operation)
					return cli.Reply{}, nil
				}
			}}
			s := supervisor{local: local, client: client, conversation: conversation, log: &diagnostic{out: io.Discard},
				peer: mcpPeer{out: make(chan outputLine)}, hinted: make(map[string]bool)}
			failures := make(chan terminal, 1)
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			go func() { // a wake that goes out anyway must not block the worker
				for {
					select {
					case line := <-s.peer.out:
						close(line.written)
					case <-ctx.Done():
						return
					}
				}
			}()
			s.poll(ctx, session, intervals{heartbeat: 20 * time.Millisecond}, failures, &preferenceCache{})
			select {
			case got := <-failures:
				if want := (terminal{contract.CodeNotMember, retiredCommand}); got != want {
					t.Fatalf("poll ended with %+v, want %+v", got, want)
				}
			default:
				t.Fatal("poll did not report the refused " + operation)
			}
		})
	}
}

// Risk guarded (WP09 review, deviation 1): the filter that keeps the CLI's own
// attempt replay command out of the terminal report also drops a genuine bus
// command that merely contains " --attempt " (a conversation may be named so).
// Only the replay command of the reply's own attempt is left out.
func TestStoppedDropsOnlyTheAttemptCommand(t *testing.T) {
	bus := "agent-bus enroll advance --conversation --attempt --project example --role worker"
	for _, tc := range []struct{ name, attempt, command, want string }{
		{"bus command", "", bus, bus},
		{"bus command kept on a refused replay", `"abcdefghij"`, bus, bus},
		{"replay command", `"abcdefghij"`, "agent-bus session join --attempt abcdefghij", ""},
		{"discard command", `"abcdefghij"`, "agent-bus session join --attempt abcdefghij --discard", ""},
	} {
		reply := cli.Reply{Code: contract.CodeNotMember, Command: tc.command, Attempt: json.RawMessage(tc.attempt)}
		if got := stopped(reply, nil); got.code != contract.CodeNotMember || got.command != tc.want {
			t.Errorf("%s: %+v, want command %q", tc.name, got, tc.want)
		}
	}
}

// D113: the local wait answer belongs to the wake status command. The
// supervisor's own read keeps credential_missing when no session is saved,
// also beside a wait file that can't be read.
func TestReadWakeStatusKeepsCredentialMissingBesideWaitFile(t *testing.T) {
	bus := startBus(t, false)
	dir := filepath.Join(bus.state, "attach")
	must(t, os.MkdirAll(dir, 0700))
	must(t, os.WriteFile(filepath.Join(dir, conversation+".wait"), []byte(`{"schema_version":1`), 0600))
	s := supervisor{client: cli.NewClient(bus.local, nil), conversation: conversation, log: &diagnostic{out: io.Discard}}
	if _, end := s.readWakeStatus(t.Context(), sessionID); end.code != contract.CodeCredentialMissing {
		t.Fatalf("readWakeStatus gave %s, want credential_missing", end.code)
	}
}
