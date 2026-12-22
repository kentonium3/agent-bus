package wake

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestRestart(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	servePending(f)
	first := f.startPeer(t, 100*time.Millisecond)
	first.handshake()
	nonce := confirmation(t, first.next())
	checkHint(t, first.next(), deliveryID)
	first.input.Close()
	first.finish(0, f)

	next := f.startPeer(t, 100*time.Millisecond)
	next.handshake()
	if confirmation(t, next.next()) == nonce {
		t.Fatal("restart reused the earlier challenge")
	}
	checkHint(t, next.next(), deliveryID)
	refreshes := f.await("session.refresh", "", 2)
	for _, req := range refreshes {
		checkRefresh(t, req, sessionBearer)
	}
	state, err := f.local.ReadConversation(conversation)
	must(t, err)
	if state.Session != sessionID || len(f.requestsFor("session.join", "")) != 0 {
		t.Fatal("restart did not reconnect the same session")
	}
	next.input.Close()
	next.finish(0, f)
}

func TestMutedReplacement(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 2)
	first := f.startPeer(t, 50*time.Millisecond)
	first.handshake()
	runCandidate(t, confirmation(t, first.next()), accepted)
	report := f.await("observation.report", "wake_readiness", 1)[0]
	checkObservation(t, report, "wake_readiness", "ready", 2)
	if report.Bearer != sessionBearer {
		t.Fatal("readiness used the wrong session credential")
	}
	first.input.Close()
	first.finish(0, f)
	before := len(f.requestsFor("observation.report", "wake_readiness"))
	refreshes := len(f.requestsFor("session.refresh", ""))

	next := f.startPeer(t, 50*time.Millisecond)
	next.handshake()
	confirmation(t, next.next())
	f.await("session.refresh", "", refreshes+5)
	next.input.Close()
	next.finish(0, f)
	if len(f.requestsFor("observation.report", "wake_readiness")) != before {
		t.Fatal("the muted replacement renewed its predecessor's readiness")
	}
}

func TestPollNeverDelaysHeartbeat(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	p := f.startPeer(t, time.Second)
	p.handshake()
	confirmation(t, p.next())
	read := f.await("message.read", "", 1)[0]
	if read.Query.Get("wait_seconds") != "30" {
		t.Fatal("poll did not request a 30-second hold")
	}
	p.send(`{"jsonrpc":"2.0","id":"while-polling","method":"ping"}`)
	if string(p.next().ID) != `"while-polling"` {
		t.Fatal("ping was delayed by the held poll")
	}
	refresh := f.await("session.refresh", "", 3)
	for _, req := range refresh {
		checkRefresh(t, req, sessionBearer)
	}
	if len(f.requestsFor("message.read", "")) != 1 {
		t.Fatal("the fake poll did not remain held")
	}
	p.input.Close()
	log := p.finish(0, f)
	if strings.Contains(log, "default timers") {
		t.Fatal("the reconnect ignored cached intervals")
	}
}

func checkRefresh(t *testing.T, req busRequest, bearer string) {
	t.Helper()
	if req.Bearer != bearer || req.Key == "" || len(req.Body) != 1 || req.Body["schema_version"] != float64(1) {
		t.Fatal("refresh used incorrect credentials, key or body")
	}
}

// A deterministic client seam keeps the scheduler test runnable in sandboxes
// that deny loopback sockets. The TLS test above exercises the real CLI.
type wakeTestClient struct {
	*cli.Client
	call            func(context.Context, cli.Request) (cli.Reply, error)
	recoverConfirms func(context.Context) error
	join            func(string, *cli.JoinScope) (cli.Reply, error)
	confirm         func(string, bool) (cli.Reply, error)
}

func (c wakeTestClient) Call(ctx context.Context, req cli.Request) (cli.Reply, error) {
	return c.call(ctx, req)
}

func (c wakeTestClient) RecoverHandoverConfirms(ctx context.Context) error {
	if c.recoverConfirms != nil {
		return c.recoverConfirms(ctx)
	}
	return nil
}

func (c wakeTestClient) AttachJoin(_ context.Context, conversation string, scope *cli.JoinScope) (cli.Reply, error) {
	return c.join(conversation, scope)
}

func (c wakeTestClient) LaunchChannelConfirmation(_ context.Context, _, _, key string, fresh bool) (cli.Reply, error) {
	if c.confirm != nil {
		return c.confirm(key, fresh)
	}
	nonce, err := cli.GenerateSecret()
	if err != nil {
		return cli.Reply{}, err
	}
	return cli.Reply{Code: contract.CodeOK, Data: json.RawMessage(`{"readiness_challenge":"` + nonce + `"}`)}, nil
}

func TestLiveWorkersWhileReadIsHeld(t *testing.T) {
	timing := intervals{heartbeat: 35 * time.Millisecond, observation: 90 * time.Millisecond, observationSeconds: 4}
	// Leave room for scheduler delays and the local nonce handoff on CI.
	const schedulingAllowance = time.Second
	local, _, state := startLocal(t)
	ctx, cancel := testContext(t, t.Context())
	defer cancel()
	peer := mcpPeer{out: make(chan outputLine)}
	read := make(chan struct{})
	beats := make(chan struct{}, 100)
	observations := make(chan observation, 100)
	client := wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
		switch req.Operation {
		case "session.refresh":
			select {
			case beats <- struct{}{}:
			case <-ctx.Done():
				return cli.Reply{}, ctx.Err()
			}
		case "message.read":
			close(read)
			<-ctx.Done()
		case "observation.report":
			var report observation
			if json.Unmarshal(req.Body, &report) != nil {
				t.Error("invalid observation")
			}
			select {
			case observations <- report:
			case <-ctx.Done():
				return cli.Reply{}, ctx.Err()
			}
		}
		return cli.Reply{Code: contract.CodeOK}, nil
	}}
	s := supervisor{local: local, client: client, conversation: conversation, second: 20 * time.Millisecond, peer: peer, log: &diagnostic{out: io.Discard},
		hinted: make(map[string]bool)}
	done := make(chan struct{})
	go func() {
		s.live(ctx, sessionView{ID: sessionID}, timing, "")
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		shutdown, stop := testContext(t, context.WithoutCancel(t.Context()))
		defer stop()
		awaitEvent(t, shutdown, done, "live worker shutdown")
	})
	challenge := func() string {
		t.Helper()
		line := awaitEvent(t, ctx, peer.out, "live confirmation")
		nonce := line.message.Params.(map[string]any)["meta"].(map[string]string)["channel_nonce"]
		close(line.written)
		return nonce
	}
	nonce := challenge()
	awaitEvent(t, ctx, read, "held inbox read")
	for range 2 {
		heartbeat, stop := context.WithTimeout(ctx, timing.heartbeat+schedulingAllowance)
		defer stop()
		awaitEvent(t, heartbeat, beats, "session heartbeat")
	}
	// A wrong answer during a held read is discarded: no new prompt, no
	// readiness, and the outstanding handle still confirms (D93).
	wrong, err := cli.GenerateSecret()
	must(t, err)
	runCandidate(t, wrong, stale)
	window := s.second/2 + timing.heartbeat + schedulingAllowance
	awaitCandidateConsumed(t, state, window)
	select {
	case line := <-peer.out:
		close(line.written)
		t.Fatal("a wrong nonce issued a new confirmation prompt")
	case <-time.After(window):
	}
	if len(observations) != 0 {
		t.Fatal("a wrong nonce reported readiness")
	}
	runCandidate(t, nonce, accepted)
	for range 2 {
		readiness, stop := context.WithTimeout(ctx, timing.observation+schedulingAllowance)
		defer stop()
		report := awaitEvent(t, readiness, observations, "readiness report during held inbox read")
		if report.Subject != "wake_readiness" || report.Interval != timing.observationSeconds {
			t.Fatal("readiness used incorrect subject or expiry")
		}
	}
	if _, err := os.Stat(filepath.Join(state, "channel", conversation+".nonce")); !os.IsNotExist(err) {
		t.Fatal("successful comparison did not consume the candidate")
	}
}

func TestConfirmedAttachRejectsChangedBinding(t *testing.T) {
	for _, rotated := range []bool{false, true} {
		t.Run(map[bool]string{false: "replacement", true: "rotation"}[rotated], func(t *testing.T) {
			local, configDir, _ := startLocal(t)
			cfg := cli.Config{SchemaVersion: 1, Origin: "https://bus.example.test", Hat: "example", Machine: "example",
				TrustRootFile: filepath.Join(t.TempDir(), "unused-ca"), ProviderProgram: "example"}
			must(t, local.WriteConfig(cfg, nil))
			publish := func(id, bearer string) {
				t.Helper()
				data, err := json.Marshal(object{"schema_version": 1, "origin": cfg.Origin, "hat": cfg.Hat,
					"trust_root_sha256": digest, "operator": nil, "base": nil, "pending": []object{},
					"sessions": []object{{"conversation_ref": conversation, "session": id, "project": "example", "role": "worker", "bearer": bearer}}})
				must(t, err)
				must(t, platform.WriteAtomic(filepath.Join(configDir, "bearers.json"), data, 0600))
			}
			publish(sessionID, sessionBearer)
			ctx, cancel := testContext(t, t.Context())
			defer cancel()
			confirmed, replaced := make(chan struct{}), make(chan struct{})
			probe := cli.NewClient(local, nil)
			client := wakeTestClient{Client: probe, call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
				switch req.Operation {
				case "session.refresh":
					return cli.Reply{Code: contract.CodeOK, Data: json.RawMessage(`{"session":{"id":"` + sessionID + `"}}`)}, nil
				case "message.read":
					select {
					case <-ctx.Done():
					case <-replaced:
						return probe.Call(ctx, req)
					}
				case "observation.report":
					select {
					case <-confirmed:
					default:
						close(confirmed)
					}
				}
				return cli.Reply{Code: contract.CodeOK}, nil
			}}
			s := supervisor{local: local, client: client, conversation: conversation, second: 100 * time.Millisecond,
				peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: io.Discard}}
			done := make(chan contract.Code, 1)
			go func() { done <- s.run(ctx).code }()
			line := awaitEvent(t, ctx, s.peer.out, "attach confirmation")
			nonce := line.message.Params.(map[string]any)["meta"].(map[string]string)["channel_nonce"]
			close(line.written)
			must(t, local.WriteNonce(conversation, nonce))
			awaitEvent(t, ctx, confirmed, "confirmation readiness report")
			nextID := "s-" + strings.Repeat("2", 26)
			if rotated {
				nextID = sessionID
			}
			publish(nextID, "example-replacement-bearer")
			close(replaced)
			if code := awaitEvent(t, ctx, done, "attach exit after binding changed"); code != contract.CodeNotMember {
				t.Errorf("attach returned %s after its binding changed", code)
			}
		})
	}
}

const handoverRecoveryDiagnostic = "could not recover handover confirmations."

func checkLiveConfirmationRecovery(t *testing.T, refusal contract.Code, recoveryErr error) {
	t.Helper()
	type binding struct{}
	local, _, _ := startLocal(t)
	wait, stop := testContext(t, t.Context())
	defer stop()
	ctx, cancel := context.WithCancel(context.WithValue(wait, binding{}, sessionID))
	defer cancel()
	var log bytes.Buffer
	noticeWritten := make(chan struct{})
	checked, recovered, polled := 0, 0, 0
	client := wakeTestClient{
		confirm: func(key string, fresh bool) (cli.Reply, error) {
			checked++
			if refusal != "" {
				return cli.Reply{Code: refusal}, nil
			}
			return (wakeTestClient{}).LaunchChannelConfirmation(ctx, "", "", key, fresh)
		},
		recoverConfirms: func(ctx context.Context) error {
			select {
			case <-noticeWritten:
			default:
				t.Error("recovery ran before the startup notice was acknowledged")
			}
			if checked != 1 || ctx.Value(binding{}) != sessionID {
				t.Error("recovery ran before the check or lost its bound context")
			}
			recovered++
			return recoveryErr
		},
		call: func(_ context.Context, req cli.Request) (cli.Reply, error) {
			if req.Operation == "message.read" {
				if recovered != 1 {
					t.Errorf("poll started after %d recoveries", recovered)
				}
				polled++
				cancel()
			}
			return cli.Reply{Code: contract.CodeOK}, nil
		},
	}
	s := supervisor{local: local, client: client, conversation: conversation, second: time.Second,
		peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: &log}}
	done := make(chan contract.Code, 1)
	go func() {
		done <- s.live(ctx, sessionView{ID: sessionID, launch: "example"}, intervals{heartbeat: time.Hour}, "").code
	}()
	wantCalls := 0
	if refusal == "" {
		notice := awaitEvent(t, wait, s.peer.out, "confirmation notice")
		close(noticeWritten)
		close(notice.written)
		wantCalls = 1
	}
	if got := awaitEvent(t, wait, done, "live exit"); got != refusal || checked != 1 ||
		recovered != wantCalls || polled != wantCalls || strings.Contains(log.String(), handoverRecoveryDiagnostic) != (recoveryErr != nil) {
		t.Fatalf("exit=%s check/recovery/poll=%d/%d/%d log=%q", got, checked, recovered, polled, log.String())
	}
}
