//go:build hostedintegration && (linux || darwin)

package cli_test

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
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestHostedLifecycle(t *testing.T) {
	// A stop without terminal evidence must preserve the binding. Closeout
	// must then release it so both resumes can keep the same thread and session.
	tagged := os.Getenv("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN")
	if tagged == "" {
		t.Skip("requires the tagged controller binary")
	}
	if !filepath.IsAbs(tagged) {
		t.Fatal("tagged controller binary path must be absolute")
	}
	for _, provider := range []struct{ driver, model string }{{"claude_code", "claude-model"}, {"codex", "codex-model"}} {
		t.Run(provider.driver, func(t *testing.T) {
			f, launch, conversation, handle := bootstrapHostedSeat(t, tagged, provider.driver, provider.model)
			thread := f.thread(launch)
			type binding struct {
				Session, Bearer string
			}
			readBinding := func() binding {
				var bearerStore struct{ Sessions []binding }
				shippedMust(t, json.Unmarshal(f.readLocal("bearers.json"), &bearerStore))
				if len(bearerStore.Sessions) != 1 {
					t.Fatal("expected one bound session in the fixture home")
				}
				return bearerStore.Sessions[0]
			}
			channels := map[string][]string{}
			scan := func(name, data string) {
				channels[name] = append(channels[name], data)
			}
			status := func(want, bound string) {
				t.Helper()
				raw := f.request(http.MethodGet, "seat/status?seat=fixture-seat", "", f.operator, nil, contract.CodeOK)
				scan("seat status", string(raw))
				var view struct {
					Seat struct {
						State       string
						Bound       string `json:"bound_session"`
						Reservation *struct {
							Launch string `json:"launch_id"`
						}
					}
				}
				shippedMust(t, json.Unmarshal(raw, &view))
				if view.Seat.State != want || view.Seat.Bound != bound ||
					(want == "vacant" && view.Seat.Reservation != nil) ||
					(want != "vacant" && (view.Seat.Reservation == nil || view.Seat.Reservation.Launch != launch)) {
					t.Fatalf("seat did not project the expected %s state and binding", want)
				}
			}
			bound := readBinding()
			status("ready", bound.Session)
			env, err := t3.Discover(f.ctx, f.base, "")
			shippedMust(t, err)
			credential, err := t3.NewCredential(env.ID(), f.double.Bearer(), [2]string{t3.ReadGrant, t3.OperateGrant}, time.Now().Add(time.Minute))
			shippedMust(t, err)
			projection, err := env.Lookup(f.ctx, credential, thread)
			shippedMust(t, err)
			if len(projection.Runs) != 1 {
				t.Fatal("initial attach has no exact run")
			}
			var createJournal struct {
				Hosted struct {
					Command string `json:"command_id"`
				} `json:"hosted_create"`
			}
			shippedMust(t, json.Unmarshal(f.readLocal("launches", launch+".journal"), &createJournal))
			claimInput := createJournal.Hosted.Command
			if claimInput == "" {
				t.Fatal("fixture is missing the raw create identity")
			}
			canaries := []string{f.double.Code(), f.double.Bearer(), f.operator, bound.Bearer, handle, string(f.readLocal("launches", launch, "proof"))}

			command := func(want contract.Code, args ...string) {
				t.Helper()
				raw, err := json.Marshal(append(args, "--root", f.root, "--json"))
				shippedMust(t, err)
				cmd := f.replayWorker("", provider.driver, provider.model)
				cmd.Env = append(cmd.Env, "AGENT_BUS_TEST_HOSTED_COMMAND="+string(raw))
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				out, err := cmd.Output()
				exit := 0
				if failed, ok := errors.AsType[*exec.ExitError](err); ok {
					exit = failed.ExitCode()
				} else {
					shippedMust(t, err)
				}
				var response struct{ Code contract.Code }
				if json.Unmarshal(out, &response) != nil || response.Code != want || exit != contract.ExitCode(want) {
					t.Fatalf("%s %s returned exit %d and code %s, want %s", args[0], args[1], exit, response.Code, want)
				}
				scan("CLI output", string(out))
				scan("CLI logs", stderr.String())
			}

			queued := f.double.SeedQueuedRun(thread, "fixture-queued-work", false)
			command(contract.CodeOK, "session", "stop", "--seat", "fixture-seat")
			status("uncertain", bound.Session)
			if f.double.Counts().Interrupt != 0 || f.double.Counts().ForceStop != 0 {
				t.Fatal("stop would have started the unrelated queued work")
			}
			command(contract.CodeCouldNotCheck, "seat", "status", "--seat", "fixture-seat")
			status("uncertain", bound.Session)
			if !f.double.SetRunState(queued, "cancelled") || !f.double.SetRunState(projection.Runs[0].ID, "completed") {
				t.Fatal("T3 fixture could not finish work for closeout")
			}
			command(contract.CodeOK, "seat", "status", "--seat", "fixture-seat")
			status("vacant", "")

			for i := range 2 {
				prior := launch
				key := fmt.Sprintf("fixture-resume-attempt-%d", i)
				shippedMust(t, os.WriteFile(f.keyFile, []byte(key+"\n"), 0600))
				worker := f.hostedCommandWorker(provider.driver, provider.model, "start", "--seat", "fixture-seat", "--resume", "--retry-key-file", f.keyFile)
				var workerOutput bytes.Buffer
				worker.Stdout, worker.Stderr = &workerOutput, &workerOutput
				shippedMust(t, worker.Start())
				done := make(chan error, 1)
				go func() { done <- worker.Wait() }()
				timer := time.NewTimer(6 * time.Second)
				tick := time.NewTicker(20 * time.Millisecond)
				defer timer.Stop()
				defer tick.Stop()
				var turn string
				for turn == "" {
					select {
					case err := <-done:
						t.Fatalf("resume worker exited before the attach turn: %v", err)
					case <-timer.C:
						t.Fatal("resume worker did not dispatch its attach turn")
					case <-tick.C:
						turns := f.double.TurnTexts()
						if len(turns) == i+2 {
							turn = turns[i+1]
						}
					}
				}
				timer.Stop()
				tick.Stop()
				var resumed struct {
					Seat struct {
						Reservation struct {
							Launch       string `json:"launch_id"`
							Conversation string `json:"conversation_ref"`
						}
					}
				}
				raw := f.request(http.MethodGet, "seat/status?seat=fixture-seat", "", f.operator, nil, contract.CodeOK)
				shippedMust(t, json.Unmarshal(raw, &resumed))
				launch = resumed.Seat.Reservation.Launch
				if launch == "" || launch == prior || resumed.Seat.Reservation.Conversation != conversation {
					t.Fatal("resume fixture did not preserve conversation under a new launch")
				}
				instructions, nextHandle, ok := strings.Cut(turn, "\n")
				if !ok || len(nextHandle) != 43 || handle == nextHandle ||
					instructions != "Run agent-bus hosted attach "+conversation+" "+launch+" with this handle on stdin:" {
					t.Fatal("resume turn did not carry only the new attach instruction and handle")
				}
				scan("resume turn outside its allowed handle", instructions)
				handle = nextHandle
				f.childEnv = append(f.childEnv, "T3CODE_THREAD_ID="+thread)
				out := f.call(tagged, strings.NewReader(handle+"\n"), contract.CodeOK, "hosted", "attach", conversation, launch)
				f.childEnv = f.childEnv[:len(f.childEnv)-1]
				shippedMust(t, <-done)
				scan("CLI output", string(out))
				scan("CLI logs", workerOutput.String())
				next := readBinding()
				if next.Session != bound.Session || next.Bearer == bound.Bearer || f.thread(launch) != thread {
					t.Fatal("resume forked the thread or failed to rotate the retained session bearer")
				}
				bound = next
				canaries = append(canaries, handle, bound.Bearer, string(f.readLocal("launches", launch, "proof")))
				status("ready", bound.Session)
				journal := f.readLocal("launches", launch+".journal")
				scan("resume journal", string(journal))
				if i == 0 {
					command(contract.CodeOK, "session", "stop", "--seat", "fixture-seat")
					status("vacant", "")
				}
			}
			if counts := f.double.Counts(); counts.Launch != 1 || counts.Threads != 1 || counts.Turns != 3 || counts.Interrupt != 1 || counts.ForceStop != 0 {
				t.Fatalf("lifecycle made unexpected T3 writes: %+v", counts)
			}
			scan("request counters", f.double.RequestLog())
			scan("interrupt body", strings.Join(f.double.InterruptPayloads(), "\n"))
			f.stop()
			f.withStore(false, func(st *storage.Store, tx *storage.Tx, _ *storage.Bucket, seat map[string]any) error {
				reservation, _ := seat["reservation"].(map[string]any)
				if reservation["hosted_create_claim"] != shippedHash(claimInput) {
					return errors.New("durable claim is missing its digest")
				}
				seatBytes, err := json.Marshal(seat)
				if err != nil {
					return err
				}
				scan("durable seat record", string(seatBytes))
				return st.Owner("storage").In(tx).Scan("retry_keys", nil, func(_ []any, raw []byte) error {
					var receipt struct{ Operation string }
					if err := json.Unmarshal(raw, &receipt); err != nil {
						return err
					}
					switch receipt.Operation {
					case "seat.report", "session.stop", "seat.start":
						scan("durable retry records", string(raw))
					}
					return nil
				})
			})
			if len(channels["durable retry records"]) == 0 {
				t.Fatal("no lifecycle retry records to scan")
			}
			for name, captures := range channels {
				values := canaries
				if name != "resume journal" {
					values = append(values, claimInput)
				}
				assertHostedLifecycleScan(t, name, strings.Join(captures, "\n"), values)
			}
		})
	}
}

func assertHostedLifecycleScan(t *testing.T, name, capture string, canaries []string) {
	t.Helper()
	if !t3double.CleanText(capture, canaries...) {
		t.Errorf("%s exposed a lifecycle secret", name)
	}
	for _, secret := range canaries {
		if secret == "" || t3double.CleanText(capture+"\n"+secret, canaries...) {
			t.Errorf("%s did not detect a planted lifecycle secret", name)
		}
	}
}

// A committed stop RPC with no reply must return within its caller's bound,
// and authentication material must stay outside the outbound body.
func TestHostedStopReplyBounds(t *testing.T) {
	captured := make(chan []byte, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/.well-known/t3/environment":
			_, _ = io.WriteString(w, `{"environmentId":"fixture-environment"}`)
		case "/ws":
			socket, err := websocket.Accept(w, req, nil)
			if err != nil {
				t.Error("stop fixture could not accept RPC")
				return
			}
			defer socket.CloseNow()
			_, raw, err := socket.Read(req.Context())
			if err != nil {
				t.Error("stop fixture did not receive the request")
				return
			}
			captured <- raw
			// Keep the socket open until the caller gives up on the reply.
			_, _, _ = socket.Read(req.Context())
		}
	}))
	defer server.Close()
	dir := filepath.Join(t.TempDir(), "userdata")
	shippedMust(t, os.Mkdir(dir, 0700))
	shippedMust(t, os.WriteFile(filepath.Join(dir, "server-runtime.json"),
		fmt.Appendf(nil, `{"version":1,"pid":%d,"origin":%q}`, os.Getpid(), server.URL), 0600))
	env, err := t3.Discover(t.Context(), filepath.Dir(dir), "")
	shippedMust(t, err)
	canaries := []string{"fixture-pairing-code", "fixture-pairing-bearer", "fixture-operator-bearer",
		"fixture-session-bearer", "fixture-attach-handle", "fixture-launch-proof"}
	credential, err := t3.NewCredential(env.ID(), canaries[1], [2]string{t3.ReadGrant, t3.OperateGrant}, time.Now().Add(time.Minute))
	shippedMust(t, err)
	for _, tc := range []struct {
		method string
		send   func(context.Context) error
	}{
		{"orchestration.dispatchCommand", func(ctx context.Context) error {
			_, err := env.Interrupt(ctx, credential, "fixture-thread", "fixture-run")
			return err
		}},
		{"orchestration.forceStopThread", func(ctx context.Context) error {
			_, err := env.ForceStop(ctx, credential, "fixture-thread", "fixture-run")
			return err
		}},
	} {
		t.Run(tc.method, func(t *testing.T) {
			const bound = 2 * time.Second
			ctx, cancel := context.WithTimeout(t.Context(), bound)
			defer cancel()
			started := time.Now()
			if err := tc.send(ctx); err != (t3.RPCError{Kind: t3.TimedOut, MayHaveWritten: true}) || time.Since(started) > bound+2*time.Second {
				t.Fatalf("blocked stop reply failed to return within its bound: %v", err)
			}
			select {
			case raw := <-captured:
				var frame struct {
					Tag     string
					Payload json.RawMessage
				}
				var payload map[string]string
				if json.Unmarshal(raw, &frame) != nil || frame.Tag != tc.method ||
					json.Unmarshal(frame.Payload, &payload) != nil || payload["threadId"] != "fixture-thread" || payload["runId"] != "fixture-run" {
					t.Fatal("stop RPC did not target the exact run")
				}
				assertHostedLifecycleScan(t, tc.method+" body", string(frame.Payload), canaries)
			default:
				t.Fatal("stop fixture did not block the reply")
			}
		})
	}
}
