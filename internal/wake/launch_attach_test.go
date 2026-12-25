package wake

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const testLaunch = "l-" + zeroID

// Risk: attach reads a malformed launcher argv as a plain attach, which joins,
// or refuses the launcher's own --wait-for-join form (agent-bus#428).
func TestLaunchAttachArgs(t *testing.T) {
	nonce := strings.Repeat("a", 43)
	const wait = "--wait-for-join"
	for _, test := range []struct {
		args          []string
		launch, nonce string
		wait, valid   bool
	}{
		{[]string{"attach", "--launch-id", testLaunch, "--conversation", conversation}, testLaunch, "", false, true},
		{[]string{"attach", "--conversation", conversation}, "", "", false, true},
		{[]string{"attach", "--conversation", conversation, "--channel-nonce", nonce}, "", nonce, false, true},
		{[]string{"attach", "--launch-id", "invalid", "--conversation", conversation}, "", "", false, false},
		{[]string{"attach", "--launch-id", testLaunch, "--conversation", conversation, "--channel-nonce", nonce}, "", "", false, false},
		{[]string{"attach", "--conversation", conversation, wait}, "", "", true, true},
		{[]string{"attach", wait, "--conversation", conversation}, "", "", false, false},
		{[]string{"attach", "--conversation", conversation, wait, wait}, "", "", false, false},
		{[]string{"attach", "--conversation", conversation, "--channel-nonce", nonce, wait}, "", "", false, false},
		{[]string{"attach", "--conversation", conversation, wait, "--channel-nonce", nonce}, "", "", false, false},
		{[]string{"attach", "--launch-id", testLaunch, "--conversation", conversation, wait}, "", "", false, false},
		{[]string{"attach", "--conversation", conversation, "--wait"}, "", "", false, false},
	} {
		got, launch, nonce, waits, valid := attachArgs(test.args)
		if valid != test.valid || waits != test.wait || valid && (got != conversation || launch != test.launch || nonce != test.nonce) {
			t.Errorf("unexpected attach argument result for %v", test.args)
		}
	}
}

func TestLaunchReadinessKeepsChallengePrivate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		local, config, state := startLocal(t)
		proof, err := cli.GenerateSecret()
		must(t, err)
		root := filepath.Join(config, "launches", testLaunch)
		must(t, os.MkdirAll(root, 0700))
		must(t, platform.WriteAtomic(filepath.Join(root, "proof"), []byte(proof), 0600))
		expired, err := cli.GenerateSecret()
		must(t, err)
		must(t, local.WriteNonce(conversation, expired))

		observations := make(chan cli.Request, 1)
		firstChallenge, currentChallenge := strings.Repeat("X", 43), strings.Repeat("Y", 43)
		var retryKey string
		attempts := 0
		client := wakeTestClient{confirm: func(key string, fresh bool) (cli.Reply, error) {
			if !fresh {
				t.Error("existing attach did not request a fresh confirmation")
			}
			attempts++
			if attempts == 1 {
				retryKey = key
				return cli.Reply{Code: contract.CodeCouldNotCheck}, nil
			}
			if attempts <= 3 && key != retryKey {
				t.Error("retry changed the confirmation key")
			}
			if attempts == 2 {
				return cli.Reply{Code: contract.CodeBusy, RetryAfter: 1}, nil
			}
			challenge := currentChallenge
			if attempts == 3 {
				challenge = firstChallenge
			}
			return cli.Reply{Code: contract.CodeOK, Data: json.RawMessage(`{"readiness_challenge":"` + challenge + `"}`)}, nil
		}, call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
			switch req.Operation {
			case "message.read":
				<-ctx.Done()
			case "observation.report":
				select {
				case observations <- req:
				case <-ctx.Done():
				}
			}
			return cli.Reply{Code: contract.CodeOK}, nil
		}}
		testCtx, stop := context.WithTimeout(t.Context(), time.Minute)
		defer stop()
		ctx, cancel := context.WithCancel(testCtx)
		var diagnostics bytes.Buffer
		s := supervisor{local: local, client: client, conversation: conversation, second: 50 * time.Millisecond,
			peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: &diagnostics}}
		done := make(chan struct{})
		go func() {
			defer close(done)
			s.live(ctx, sessionView{ID: sessionID, launch: testLaunch}, intervals{100 * time.Millisecond, 200 * time.Millisecond, 1}, expired)
		}()
		defer func() {
			cancel()
			awaitEvent(t, testCtx, done, "attach shutdown")
			if strings.Contains(diagnostics.String(), firstChallenge) || strings.Contains(diagnostics.String(), currentChallenge) {
				t.Error("attach diagnostics disclosed the private challenge")
			}
		}()
		notice := func() (string, []string) {
			t.Helper()
			select {
			case req := <-observations:
				t.Fatalf("reported %s without the current handle", req.Operation)
			case line := <-s.peer.out:
				var output bytes.Buffer
				must(t, json.NewEncoder(&output).Encode(line.message))
				var msg peerMessage
				must(t, json.Unmarshal(output.Bytes(), &msg))
				close(line.written)
				handle := confirmation(t, msg)
				argv := strings.Fields(strings.TrimPrefix(msg.Params.Content, "Confirm this wake channel by running: agent-bus "))
				for _, challenge := range []string{firstChallenge, currentChallenge} {
					if strings.Contains(output.String(), challenge) || strings.Contains(strings.Join(argv, " "), challenge) {
						t.Fatal("MCP notification or command arguments disclosed the private challenge")
					}
				}
				return handle, argv
			case <-testCtx.Done():
				t.Fatal("missing fresh confirmation handle")
			}
			return "", nil
		}

		// The test runs in a synctest bubble, so time advances only when every
		// goroutine is blocked and each check below sees a settled listener.
		settle := func(d time.Duration) {
			time.Sleep(d)
			synctest.Wait()
		}
		consumed := func(what string) {
			t.Helper()
			if _, err := os.Stat(filepath.Join(state, "channel", conversation+".nonce")); !os.IsNotExist(err) {
				t.Fatalf("the listener did not consume %s", what)
			}
		}
		quiet := func(what string) {
			t.Helper()
			select {
			case req := <-observations:
				t.Fatalf("reported %s %s", req.Operation, what)
			case line := <-s.peer.out:
				close(line.written)
				t.Fatalf("issued a confirmation prompt %s", what)
			default:
			}
		}

		first, argv := notice()
		if first == retryKey || first == expired {
			t.Fatal("the handle reused the private retry key or an expired candidate")
		}
		// A wrong answer before expiry (the raw private challenge, which can never
		// be echoed as a handle) is discarded and leaves the handle outstanding.
		// Inspect one listener receipt before its writer consumes it.
		deadline := time.Now().Add(2 * s.second)
		id, err := local.SubmitNonce(conversation, firstChallenge, deadline)
		must(t, err)
		settle(s.second / 2)
		raw, err := platform.ReadOwnerFile(filepath.Join(state, "channel", conversation+"."+id+".receipt"))
		if err != nil || string(raw) != "stale\n" {
			t.Fatal("private challenge produced an incorrect receipt")
		}
		outcome, err := local.AnswerReceipt(conversation, id, deadline, false)
		if err != nil || outcome != "stale" {
			t.Fatal("could not consume stale receipt")
		}
		runCandidate(t, firstChallenge, stale)
		settle(s.second / 2)
		consumed("the wrong answer")
		quiet("after a wrong answer before expiry")

		echo := func(argv []string, want expectedAnswer) {
			t.Helper()
			var stdout, stderr bytes.Buffer
			if attachWithTiming(argv, nil, &stdout, &stderr, s.second, AttachTiming{}) != want.exit || stdout.Len() != 0 || stderr.String() != want.stderr {
				t.Fatal("the displayed confirmation command failed or wrote output")
			}
		}

		// The outstanding handle confirms and authenticates the binding's
		// challenge (launch deadlines are owned by
		// TestLaunchDeadlinesAndRejoinsKeepOnePrompt, D102).
		echo(argv, accepted)
		req := awaitEvent(t, ctx, observations, "confirmed channel readiness report")
		digest := sha256.Sum256([]byte(proof))
		expected, err := core.LaunchReadinessConfirmation(hex.EncodeToString(digest[:]), testLaunch, sessionID, firstChallenge, req.Body)
		must(t, err)
		if req.Query["launch_id"] != testLaunch || req.Query["launch_nonce"] != firstChallenge || req.Query["launch_confirmation"] != expected {
			t.Fatal("observation did not authenticate the current launch and nonce")
		}

		// Replaying the consumed handle neither re-prompts nor interrupts
		// readiness, which keeps reporting under the same challenge (D93).
		echo(argv, alreadyConfirmed)
		settle(s.second / 2)
		consumed("the replayed handle")
		quiet("right after a replayed handle")
		req = awaitEvent(t, ctx, observations, "readiness report after a replayed handle")
		if req.Query["launch_nonce"] != firstChallenge {
			t.Fatal("readiness after a replayed handle used a different challenge")
		}
		synctest.Wait()
		quiet("after a replayed handle")
	})
}

func TestLaunchChallengeRefusalStopsAttach(t *testing.T) {
	local, _, _ := startLocal(t)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		attempts := 0
		s := supervisor{local: local, conversation: conversation, second: time.Second, log: &diagnostic{out: io.Discard},
			client: wakeTestClient{confirm: func(string, bool) (cli.Reply, error) {
				attempts++
				return cli.Reply{Code: contract.CodeCouldNotCheck}, nil
			}, call: func(_ context.Context, _ cli.Request) (cli.Reply, error) {
				return cli.Reply{Code: contract.CodeOK}, nil
			}}}
		if code := s.live(ctx, sessionView{ID: sessionID, launch: testLaunch}, intervals{time.Second, time.Second, 1}, "").code; code != contract.CodeCouldNotCheck || attempts != 2 {
			t.Fatalf("attach returned %s after %d challenge attempts", code, attempts)
		}
	})
}

func TestLaunchResumeRecoveryUsesFreshProof(t *testing.T) {
	local, config, _ := startLocal(t)
	makeOwnerDirs(t, config)
	writeBusBearers(t, config, "https://bus.example.test", nil, true)
	proof, err := cli.GenerateSecret()
	must(t, err)
	root := filepath.Join(config, "launches", testLaunch)
	must(t, os.MkdirAll(root, 0700))
	must(t, platform.WriteAtomic(filepath.Join(root, "proof"), []byte(proof), 0600))
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		seat := "example-seat"
		deadline := time.Now().Add(16 * time.Second)
		waiting := continuityWaiting(t, deadline, digest)
		approval := joinFixture(scopedIntent, "awaiting_approval", scopeFixture, nil, nil, nil)
		intent := approval["intent"].(object)
		intent["deadline"], intent["launch_id"] = contract.FormatTime(deadline), testLaunch
		approval["choices"] = []object{{"approver": "operator", "command": "agent-bus project configure --approve-intent"}}
		approvalReply := continuityReply(t, contract.CodeOK, approval)
		session := sessionFixture()
		session["seat"] = seat
		joined := continuityReply(t, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, session))
		seatView, err := json.Marshal(object{"seat": object{"id": seat, "hold": false, "bound_session": sessionID,
			"reservation": object{"launch_id": testLaunch, "conversation_ref": conversation}}})
		must(t, err)
		refresh, err := json.Marshal(object{"session": session})
		must(t, err)
		c := cli.NewClient(local, nil)
		polls := 0
		client := continuityTestClient{
			bind: func(ctx context.Context, id string) (context.Context, error) {
				if id != sessionID {
					t.Error("revival lost the original session ID")
				}
				return ctx, nil
			},
			recover: func(context.Context) (cli.Reply, error) { return approvalReply, nil },
			rejoin: func(ctx context.Context) (cli.Reply, error) {
				polls++
				request, err := c.AttachLaunchPollRequest(ctx, conversation, scopedIntent)
				must(t, err)
				var body map[string]any
				must(t, json.Unmarshal(request.Body, &body))
				if body["launch_id"] != testLaunch || body["launch_proof"] != proof ||
					body["conversation_ref"] != conversation || body["workspace_ref"] != nil {
					t.Error("continuity recovery lost the fresh launch binding")
				}
				if polls == 1 {
					return waiting, nil
				}
				return joined, nil
			},
			wakeTestClient: wakeTestClient{confirm: func(_ string, fresh bool) (cli.Reply, error) {
				if fresh {
					t.Error("recovered revival requested a second challenge rotation")
				}
				return (wakeTestClient{}).LaunchChannelConfirmation(ctx, "", "", "", false)
			}, call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
				switch req.Operation {
				case "seat.status":
					return cli.Reply{Code: contract.CodeOK, Data: seatView}, nil
				case "session.refresh":
					return cli.Reply{Code: contract.CodeOK, Data: refresh}, nil
				case "message.read":
					<-ctx.Done()
				}
				return cli.Reply{}, ctx.Err()
			}},
		}
		s := supervisor{local: local, client: client, conversation: conversation, launch: testLaunch,
			second: time.Second, log: &diagnostic{out: io.Discard}, peer: mcpPeer{out: make(chan outputLine)}}
		done := make(chan contract.Code, 1)
		go func() { done <- s.run(ctx).code }()
		for i := 0; i < 3; i++ { // The first line is the approval menu (D126).
			select {
			case code := <-done:
				t.Fatalf("revived attach exited before confirming its channel: %s", code)
			case line := <-s.peer.out:
				close(line.written)
			}
		}
		cancel()
		if code := <-done; code != "" || polls != 2 {
			t.Fatalf("revived attach ended with %s after %d continuity polls", code, polls)
		}
	})
}

func TestOrdinaryAttachReadsHoldAfterAdoptingSeatedSession(t *testing.T) {
	local, config, _ := startLocal(t)
	makeOwnerDirs(t, config)
	writeBusBearers(t, config, "https://bus.example.test", nil, false)
	testCtx, stop := testContext(t, t.Context())
	defer stop()
	ctx, cancel := context.WithCancel(testCtx)
	defer cancel()
	seat := "example-seat"
	seatView, err := json.Marshal(object{"seat": object{"id": seat, "hold": true, "bound_session": sessionID,
		"reservation": object{"launch_id": testLaunch, "conversation_ref": conversation}}})
	must(t, err)
	session := sessionFixture()
	session["seat"] = seat
	refresh, err := json.Marshal(object{"session": session})
	must(t, err)
	inbox, err := json.Marshal(object{"items": []object{itemFixture(deliveryID, "pending", 1)}})
	must(t, err)
	holdChecks := make(chan struct{}, 2)
	waiting := continuityReply(t, contract.CodeOK, joinFixture(scopedIntent, "awaiting_approval", scopeFixture, nil, nil, nil))
	client := continuityTestClient{
		bind: func(ctx context.Context, got string) (context.Context, error) {
			if got != sessionID {
				t.Error("attach did not adopt the concurrent mint")
			}
			return ctx, nil
		},
		wakeTestClient: wakeTestClient{
			join: func(string, *cli.JoinScope) (cli.Reply, error) {
				writeBusBearers(t, config, "https://bus.example.test", nil, true)
				return waiting, nil
			},
			call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
				switch req.Operation {
				case "session.refresh":
					return cli.Reply{Code: contract.CodeOK, Data: refresh}, nil
				case "message.read":
					return cli.Reply{Code: contract.CodeOK, Data: inbox}, nil
				case "wake.status":
					return cli.Reply{Code: contract.CodeOK, Data: json.RawMessage(`{"sessions":[{"session":"` + sessionID + `","preferences":{"wake":"on"}}]}`)}, nil
				case "seat.status":
					if req.Query["seat"] != seat {
						t.Error("adopted session used the wrong seat")
					}
					select {
					case holdChecks <- struct{}{}:
					case <-ctx.Done():
					}
					return cli.Reply{Code: contract.CodeOK, Data: seatView}, nil
				}
				return cli.Reply{}, ctx.Err()
			},
		},
	}
	s := supervisor{local: local, client: client, conversation: conversation, second: time.Second,
		log: &diagnostic{out: io.Discard}, peer: mcpPeer{out: make(chan outputLine)}, hinted: make(map[string]bool)}
	done := make(chan contract.Code, 1)
	go func() { done <- s.run(ctx).code }()
	defer func() {
		cancel()
		select {
		case code := <-done:
			if code != "" {
				t.Errorf("attach exited with %s", code)
			}
		case <-testCtx.Done():
			t.Error("attach did not stop")
		}
	}()
	close(awaitEvent(t, ctx, s.peer.out, "approval state").written)
	line := awaitEvent(t, ctx, s.peer.out, "adopted attach channel challenge")
	close(line.written)
	awaitEvent(t, ctx, holdChecks, "initial seat binding read")
	select {
	case <-holdChecks: // The pending delivery performed its own hold read.
	case <-s.peer.out:
		t.Fatal("adopted attach bypassed the hold")
	case <-testCtx.Done():
		t.Fatal("adopted attach never read the current hold")
	}
}

func TestLaunchRestartRetriesOrdinaryContinuityAfterExpiredLease(t *testing.T) {
	for _, retained := range []bool{false, true} {
		t.Run(map[bool]string{false: "expired", true: "retained"}[retained], func(t *testing.T) {
			testLaunchRestartRetriesOrdinaryContinuity(t, retained)
		})
	}
}

func testLaunchRestartRetriesOrdinaryContinuity(t *testing.T, retained bool) {
	local, config, _ := startLocal(t)
	makeOwnerDirs(t, config)
	writeBusBearers(t, config, "https://bus.example.test", nil, true)
	proof, err := cli.GenerateSecret()
	must(t, err)
	root := filepath.Join(config, "launches", testLaunch)
	must(t, os.MkdirAll(root, 0700))
	must(t, platform.WriteAtomic(filepath.Join(root, "proof"), []byte(proof), 0600))
	testCtx, stop := testContext(t, t.Context())
	defer stop()
	ctx, cancel := context.WithCancel(testCtx)
	defer cancel()
	conversation, launch, _, _, valid := attachArgs([]string{"attach", "--launch-id", testLaunch, "--conversation", conversation})
	if !valid {
		t.Fatal("generated launch arguments were refused")
	}
	seat := "example-seat"
	reservation := object{"launch_id": launch, "conversation_ref": conversation}
	hint, err := json.Marshal(object{"launch": reservation})
	must(t, err)
	seatView, err := json.Marshal(object{"seat": object{"id": seat, "hold": false, "bound_session": sessionID, "reservation": reservation}})
	must(t, err)
	session := sessionFixture()
	session["seat"] = seat
	joined := continuityReply(t, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, session))
	c := cli.NewClient(local, nil)
	calls := 0
	waiting := continuityWaiting(t, time.Now().Add(time.Second), digest)
	refresh, err := json.Marshal(object{"session": session})
	must(t, err)
	client := continuityTestClient{
		bind: func(ctx context.Context, _ string) (context.Context, error) { return ctx, nil },
		recover: func(context.Context) (cli.Reply, error) {
			if retained {
				return waiting, nil
			}
			return cli.Reply{}, nil
		},
		rejoin: func(ctx context.Context) (cli.Reply, error) {
			calls++
			req, err := c.AttachLaunchPollRequest(ctx, conversation, scopedIntent)
			if err != nil {
				return cli.Reply{}, err
			}
			var body map[string]any
			_ = json.Unmarshal(req.Body, &body)
			if calls == 1 && !retained {
				if body["launch_id"] != launch || body["launch_proof"] != proof {
					t.Error("initial rejoin lost the launch binding")
				}
				return cli.Reply{Code: contract.CodeStateConflict, Data: hint}, nil
			}
			if body["launch_id"] != nil || body["launch_proof"] != nil || body["workspace_ref"] == nil {
				t.Error("ordinary continuity did not drop the old proof")
			}
			return joined, nil
		},
		wakeTestClient: wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
			switch req.Operation {
			case "seat.status":
				return cli.Reply{Code: contract.CodeOK, Data: seatView}, nil
			case "session.refresh":
				if retained {
					return cli.Reply{Code: contract.CodeOK, Data: refresh}, nil
				}
				return cli.Reply{Code: contract.CodeSessionExpired}, nil
			case "message.read":
				<-ctx.Done()
			}
			return cli.Reply{}, ctx.Err()
		}},
	}
	s := supervisor{local: local, client: client, conversation: conversation, launch: launch,
		second: time.Second, log: &diagnostic{out: io.Discard}, peer: mcpPeer{out: make(chan outputLine)}}
	done := make(chan contract.Code, 1)
	go func() { done <- s.run(ctx).code }()
	for {
		select {
		case code := <-done:
			t.Fatalf("reattach exited instead of reopening the channel: %s", code)
		case line := <-s.peer.out:
			meta := line.message.Params.(map[string]any)["meta"].(map[string]string)
			close(line.written)
			if meta["channel_nonce"] == "" {
				continue
			}
		case <-testCtx.Done():
			t.Fatal("reattach never challenged its channel")
		}
		break
	}
	cancel()
	wantCalls := 2
	if retained {
		wantCalls = 1
	}
	if code := awaitEvent(t, testCtx, done, "reattach shutdown"); code != "" || calls != wantCalls {
		t.Fatalf("reattach ended with %s after %d rejoin requests", code, calls)
	}
}
