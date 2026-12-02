package wake

import (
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
	first := startPeer(t, 100*time.Millisecond)
	first.handshake()
	nonce := confirmation(t, first.next())
	checkHint(t, first.next(), deliveryID)
	first.input.Close()
	first.finish(0, f)

	next := startPeer(t, 100*time.Millisecond)
	next.handshake()
	if confirmation(t, next.next()) == nonce {
		t.Fatal("restart reused the earlier challenge")
	}
	checkHint(t, next.next(), deliveryID)
	refreshes := f.await("session.refresh", "", 2, time.Second)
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
	first := startPeer(t, 50*time.Millisecond)
	first.handshake()
	runCandidate(t, confirmation(t, first.next()))
	report := f.await("observation.report", "wake_readiness", 1, time.Second)[0]
	checkObservation(t, report, "wake_readiness", "ready", 2)
	if report.Bearer != sessionBearer {
		t.Fatal("readiness used the wrong session credential")
	}
	first.input.Close()
	first.finish(0, f)
	before := len(f.requestsFor("observation.report", "wake_readiness"))
	refreshes := len(f.requestsFor("session.refresh", ""))

	next := startPeer(t, 50*time.Millisecond)
	next.handshake()
	confirmation(t, next.next())
	f.await("session.refresh", "", refreshes+5, 2*time.Second)
	next.input.Close()
	next.finish(0, f)
	if len(f.requestsFor("observation.report", "wake_readiness")) != before {
		t.Fatal("the muted replacement renewed its predecessor's readiness")
	}
}

func TestPollNeverDelaysHeartbeat(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	p := startPeer(t, time.Second)
	p.handshake()
	confirmation(t, p.next())
	read := f.await("message.read", "", 1, time.Second)[0]
	if read.Query.Get("wait_seconds") != "30" {
		t.Fatal("poll did not request a 30-second hold")
	}
	p.send(`{"jsonrpc":"2.0","id":"while-polling","method":"ping"}`)
	if string(p.next().ID) != `"while-polling"` {
		t.Fatal("ping was delayed by the held poll")
	}
	refresh := f.await("session.refresh", "", 3, 5*time.Second)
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
	call    func(context.Context, cli.Request) (cli.Reply, error)
	join    func(string, *cli.JoinScope) (cli.Reply, error)
	confirm func(string, bool) (cli.Reply, error)
}

func (c wakeTestClient) Call(ctx context.Context, req cli.Request) (cli.Reply, error) {
	return c.call(ctx, req)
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
	local, _, state := startLocal(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	peer := mcpPeer{out: make(chan outputLine)}
	read := make(chan struct{})
	beats := make(chan struct{}, 100)
	observations := make(chan observation, 100)
	client := wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
		switch req.Operation {
		case "session.refresh":
			beats <- struct{}{}
		case "message.read":
			close(read)
			<-ctx.Done()
		case "observation.report":
			var report observation
			if json.Unmarshal(req.Body, &report) != nil {
				t.Error("invalid observation")
			}
			observations <- report
		}
		return cli.Reply{Code: contract.CodeOK}, nil
	}}
	s := supervisor{local: local, client: client, conversation: conversation, second: 20 * time.Millisecond, peer: peer, log: &diagnostic{out: io.Discard},
		hinted: make(map[string]bool)}
	done := make(chan struct{})
	go func() {
		s.live(ctx, sessionView{ID: sessionID}, intervals{35 * time.Millisecond, 90 * time.Millisecond, 4}, "")
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		awaitSignal(t, done)
	})
	challenge := func() string {
		t.Helper()
		select {
		case line := <-peer.out:
			nonce := line.message.Params.(map[string]any)["meta"].(map[string]any)["channel_nonce"].(string)
			close(line.written)
			return nonce
		case <-time.After(time.Second):
			t.Fatal("live session sent no confirmation")
		}
		return ""
	}
	nonce := challenge()
	awaitSignal(t, read)
	awaitSignal(t, beats)
	awaitSignal(t, beats)
	wrong, err := cli.GenerateSecret()
	must(t, err)
	runCandidate(t, wrong)
	replacement := challenge()
	if replacement == nonce || replacement == wrong || len(observations) != 0 {
		t.Fatal("a wrong nonce reported readiness or reused a challenge")
	}
	if _, err := os.Stat(filepath.Join(state, "channel", conversation+".nonce")); !os.IsNotExist(err) {
		t.Fatal("failed comparison did not consume the candidate")
	}
	runCandidate(t, replacement)
	for range 2 {
		select {
		case report := <-observations:
			if report.Subject != "wake_readiness" || report.Interval != 4 {
				t.Fatal("readiness used incorrect subject or expiry")
			}
		case <-time.After(time.Second):
			t.Fatal("long poll blocked a readiness report")
		}
	}
	if _, err := os.Stat(filepath.Join(state, "channel", conversation+".nonce")); !os.IsNotExist(err) {
		t.Fatal("successful comparison did not consume the candidate")
	}
	cancel()
	awaitSignal(t, done)
}

func awaitSignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(time.Second):
		t.Fatal("worker did not make progress")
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
			ctx, cancel := context.WithCancel(t.Context())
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
			go func() { done <- s.run(ctx) }()
			select {
			case line := <-s.peer.out:
				nonce := line.message.Params.(map[string]any)["meta"].(map[string]any)["channel_nonce"].(string)
				close(line.written)
				must(t, local.WriteNonce(conversation, nonce))
			case <-time.After(time.Second):
				t.Fatal("attach did not challenge")
			}
			awaitSignal(t, confirmed)
			nextID := "s-" + strings.Repeat("2", 26)
			if rotated {
				nextID = sessionID
			}
			publish(nextID, "example-replacement-bearer")
			close(replaced)
			select {
			case code := <-done:
				if code != contract.CodeNotMember {
					t.Errorf("attach returned %s after its binding changed", code)
				}
			case <-time.After(time.Second):
				t.Fatal("confirmed attach continued after its binding changed")
			}
		})
	}
}
