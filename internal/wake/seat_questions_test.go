package wake

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

const operatorRunsLine = "The operator runs this with `!`."

// Risk (FR-009, D134, agent-bus#430 items 1 and 2): in the wake channel a
// status line is numbered as a choice, the numbers skip one for it, a line
// carries an internal tag, or an operator's command loses who runs it.
func TestChoiceLinesNumberOnlyCommands(t *testing.T) {
	join, approve := "agent-bus session join --conversation example-c", "agent-bus project configure --project example-p"
	number := 0
	var got []string
	for _, c := range []struct {
		label, approver string
		command         *string
	}{{"Wait for a slot", "agent", nil}, {"Join example-p as worker", "agent", &join}, {"Wait to be assigned", "agent", nil},
		{"Operator approves this join", "operator", &approve}} {
		got = append(got, choiceLines(&number, c.label, c.approver, c.command)...)
	}
	want := []string{"Wait for a slot", "1. Join example-p as worker", join, "Wait to be assigned",
		"2. Operator approves this join", approve, operatorRunsLine}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("choice lines:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestWakeSeatQuestionsBeforeAndAfterEnroll owns the slice-4a vector
// entry-wake-questions (D110, D126). Risk guarded: a seat's agent cannot tell
// the operator what to run, because a waiting state reaches it without its
// numbers, approvers or commands, without saying who runs an operator choice,
// or not at all once the seat is enrolled; or the relay reads with a
// credential other than the binding's own, repeats itself, or outlives it.
func TestWakeSeatQuestionsBeforeAndAfterEnroll(t *testing.T) {
	t.Run("before", func(t *testing.T) {
		approve := "agent-bus project configure --project example --approve-workspace " + intentID
		cancel := "agent-bus session cancel --intent " + intentID
		local, _, _ := startLocal(t)
		ctx, stop := testContext(t, t.Context())
		defer stop()
		// A pinned poll of a workspace choice is refused with choice_required.
		sent := runMenuPolls(t, ctx, local, 5*time.Millisecond, contract.CodeChoiceRequired,
			object{"intent": intentFixture(intentID, "choosing_workspace", scopeFixture), "choices": []object{
				{"number": 1, "label": "Map this clone", "approver": "operator", "command": approve},
				{"number": 2, "label": "Use the approved clone", "command": scopedJoinCommand, "approver": "agent"},
				{"number": 3, "label": "Cancel", "command": cancel, "approver": "agent"},
			}}).sent
		// Risk (FR-009, D134): a line carries an internal approver tag, or the
		// tag goes and takes the operator instruction with it.
		want := strings.Join([]string{"agent-bus: choose a workspace.", "1. Map this clone", approve, operatorRunsLine,
			"2. Use the approved clone", scopedJoinCommand, "3. Cancel", cancel}, "\n")
		if len(sent) != 1 || sent[0] != want {
			t.Errorf("the join menu sent %q, want one notification:\n%s", sent, want)
		}

		// A launch-bound continuity resume that waits for approval.
		synctest.Test(t, func(t *testing.T) {
			approval := joinFixture(scopedIntent, "awaiting_approval", scopeFixture, approvalFixture(scopedIntent), nil, nil)
			intent := approval["intent"].(object)
			intent["deadline"], intent["launch_id"] = contract.FormatTime(time.Now().Add(16*time.Second)), testLaunch
			waiting := continuityReply(t, contract.CodeOK, approval)
			joined := continuityReply(t, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, sessionFixture()))
			polls := 0
			var stderr bytes.Buffer
			s := supervisor{local: local, conversation: conversation, launch: testLaunch, second: time.Second,
				log: &diagnostic{out: &stderr}, peer: mcpPeer{out: make(chan outputLine)},
				client: continuityTestClient{rejoin: func(context.Context) (cli.Reply, error) {
					if polls++; polls < 3 {
						return waiting, nil // The unchanged state is shown once.
					}
					return joined, nil
				}}}
			var sent []string
			done := make(chan struct{})
			go func() {
				for {
					select {
					case line := <-s.peer.out:
						params := line.message.Params.(object)
						if meta := params["meta"].(map[string]string); len(meta) != 1 || meta["intent"] != scopedIntent {
							t.Errorf("approval meta is %v, want only the intent", meta)
						}
						sent = append(sent, params["content"].(string))
						close(line.written)
					case <-done:
						return
					}
				}
			}()
			_, end := s.resumeContinuity(t.Context(), t.Context(), sessionID, waiting)
			close(done)
			command := "agent-bus project configure --project example --approve-intent " + scopedIntent + " --role worker"
			// Risk (FR-009, D134): the wait is numbered as if it could be chosen.
			want := strings.Join([]string{"agent-bus: this join is waiting for operator approval.",
				"1. Operator approves this join", command, operatorRunsLine, "Wait for approval"}, "\n")
			if end.code != "" || polls != 3 || len(sent) != 1 || sent[0] != want {
				t.Fatalf("the continuity approval ended with %q after %d polls and sent %q, want one notification:\n%s", end.code, polls, sent, want)
			}
			if strings.Contains(stderr.String(), command) {
				t.Fatal("the continuity approval still logs the bare command")
			}
		})
	})

	t.Run("after", func(t *testing.T) {
		const seat, second = "example-seat", 25 * time.Millisecond
		restart := "agent-bus start --seat " + seat + " --launch " + testLaunch + " --epoch 2"
		question := func(id, kind string, choices ...object) object {
			return object{"id": id, "seat": seat, "kind": kind, "prompt": "Example prompt for " + kind + ".", "choices": choices, "since": wireTime}
		}
		// The session's own seat.questions read: one seat condition and one
		// join decision, with an operator and a seat choice.
		questions := []object{
			question(seat+":"+testLaunch, "session_lost",
				object{"number": 1, "label": "Restart the session", "command": restart, "runs_on": "example", "approver": "operator"},
				object{"number": 2, "label": "Stop the session", "command": "agent-bus session stop --seat " + seat, "runs_on": "example", "approver": "operator"}),
			question(intentID, "join",
				object{"number": 3, "label": "Cancel", "command": "agent-bus session cancel --intent " + intentID, "runs_on": "example", "approver": "seat"}),
		}
		want := strings.Join([]string{
			seat + ":" + testLaunch + " (session_lost): Example prompt for session_lost.",
			"1. Restart the session", restart, operatorRunsLine,
			"2. Stop the session", "agent-bus session stop --seat " + seat, operatorRunsLine,
			intentID + " (join): Example prompt for join.",
			"3. Cancel", "agent-bus session cancel --intent " + intentID}, "\n") // Risk (FR-009, D134): no approver tag after enrolment either.

		f := startBus(t, true)
		f.second, f.heartbeat, f.observation = second, 1, 1
		var answered atomic.Bool
		f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
			if req.Operation != "seat.questions" {
				f.normal(w, r, req)
			} else if answered.Load() {
				f.reply(w, req, contract.CodeOK, object{"questions": []object{}})
			} else {
				f.reply(w, req, contract.CodeOK, object{"questions": questions})
			}
		})
		testCtx, stop := context.WithTimeout(t.Context(), 30*time.Second) // Bounds every wait below.
		defer stop()
		ctx, cancel := context.WithCancel(testCtx)
		defer cancel()
		client := cli.NewClient(f.local, nil)
		ctx, err := client.BindSession(ctx, conversation, sessionID)
		must(t, err)
		s := supervisor{local: f.local, client: client, conversation: conversation, second: second,
			log: &diagnostic{out: new(bytes.Buffer)}, peer: mcpPeer{out: make(chan outputLine)}}
		relayed := make(chan string, 16)
		ended := make(chan struct{})
		name := seat
		go func() {
			defer close(ended)
			s.live(ctx, sessionView{ID: sessionID, Seat: &name}, intervals{second, second, 1}, "")
		}()
		go func() {
			for {
				select {
				case line := <-s.peer.out:
					params := line.message.Params.(object)
					// The channel is never confirmed here: its prompt is the only other line.
					if meta := params["meta"].(map[string]string); meta["channel_nonce"] == "" {
						if len(meta) != 1 || meta["seat"] != seat {
							t.Errorf("relay meta is %v, want only the seat", meta)
						}
						relayed <- params["content"].(string)
					}
					close(line.written)
				case <-ended:
					return
				}
			}
		}()

		if got := awaitEvent(t, testCtx, relayed, "the seat questions relay"); got != want {
			t.Fatalf("the relay sent:\n%s\nwant the session's own read:\n%s", got, want)
		}
		// The relay ran with the channel unconfirmed, so outside the readiness gate.
		if len(f.requestsFor("wake.status", "")) != 0 {
			t.Fatal("the relay waited for channel confirmation")
		}
		reads := f.await("seat.questions", "", 3) // Two unchanged reads were handled after the first.
		if len(relayed) != 0 {
			t.Fatalf("an unchanged question was relayed again: %q", <-relayed)
		}
		answered.Store(true) // The operator answers through the CLI.
		reads = f.await("seat.questions", "", len(f.requestsFor("seat.questions", ""))+3)
		if len(relayed) != 0 {
			t.Fatalf("an answered question was relayed: %q", <-relayed)
		}
		for _, req := range reads {
			if req.Method != http.MethodGet || req.Bearer != sessionBearer || req.Query.Get("seat") != seat {
				t.Fatal("a questions read did not carry the binding's conversation, session credential and seat")
			}
		}

		cancel() // The binding ends: the reader stops with it.
		awaitEvent(t, testCtx, ended, "the binding to end")
		stopped := len(f.requestsFor("seat.questions", ""))
		time.Sleep(4 * second)
		if got := len(f.requestsFor("seat.questions", "")); got != stopped {
			t.Fatalf("the reader outlived its binding: %d reads after it ended", got-stopped)
		}
		for _, tool := range advertisedTools {
			if strings.Contains(tool.Name+tool.Operation, "question") {
				t.Fatalf("tool %s answers or reads a seat question", tool.Name)
			}
		}
	})
}
