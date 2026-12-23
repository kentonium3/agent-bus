package run

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/fakeprovider"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

func TestLaunchWatcherFinishesWithOrWithoutRecordedLaunch(t *testing.T) {
	x := workspaceExecutor(t, t.TempDir())
	x.foregroundDone = make(chan struct{})
	recorded := fakeprovider.Launch{ID: "recorded", Actor: "worker"}
	raw, err := json.Marshal(recorded)
	if err != nil {
		t.Fatal(err)
	}
	if err := x.writeTerminalControl("ab-recorded.json", raw); err != nil {
		t.Fatal(err)
	}
	close(x.foregroundDone)
	got, err := x.awaitLaunch(t.Context(), "worker")
	if err != nil || got.ID != recorded.ID {
		t.Fatalf("watcher did not drain the recorded launch: %v", err)
	}
	got, err = x.awaitLaunch(t.Context(), "worker")
	if err != nil || got.ID != "" {
		t.Fatalf("unused watcher did not finish after the foreground: %v", err)
	}
}

func TestSyntheticLaunchStateUsesTheMatchedJoin(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("launch confirmation harness uses a Unix account context")
	}
	x := workspaceExecutor(t, t.TempDir())
	proof := randomKey()
	args := launchConfirmation{Actor: "worker", Launch: "l-00000000000000000000000001", Conversation: "00000000-0000-4000-8000-000000000122"}
	body, err := json.Marshal(map[string]string{
		"launch_id": args.Launch, "conversation_ref": args.Conversation, "launch_proof": proof,
	})
	if err != nil {
		t.Fatal(err)
	}
	step := &model.HTTPStep{Actor: args.Actor, Method: http.MethodPost, Path: "/v1/session/join", Body: body}
	reply := []byte(`{"data":{"policy":{"policy":{"expiry":{"session_lease_seconds":6,"heartbeat_seconds":2,"retirement_seconds":12,"observation_interval_seconds":2,"handover_lease_seconds":4,"join_intent_seconds":120,"launch_join_seconds":4,"stall_not_begun_seconds":8}}}}}`)
	x.rememberHTTPLaunch(step, http.StatusConflict, reply)
	if _, err := x.provisionHTTPLaunch(args); err == nil {
		t.Fatal("a refused join supplied a proof")
	}
	x.rememberHTTPLaunch(step, http.StatusOK, reply)
	other := args
	other.Actor = "operator"
	if _, err := x.provisionHTTPLaunch(other); err == nil {
		t.Fatal("another actor could access the proof")
	}
	provisioned, err := x.provisionHTTPLaunch(args)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(x.tmp, "actors", args.Actor, "config", "agent-bus", "launches", args.Launch, "proof")
	data, err := os.ReadFile(file)
	if err != nil || string(data) != proof {
		t.Fatal("the fixture did not provision the reserved proof")
	}
	info, err := os.Stat(file)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("the fixture proof is not owner-only")
	}
	if provisioned != proof {
		t.Fatal("the fixture returned a different proof for readiness")
	}
	dirs, err := x.actor(args.Actor)
	if err != nil {
		t.Fatal(err)
	}
	local := cli.NewLocal(filepath.Join(dirs.config, "agent-bus"), filepath.Join(dirs.state, "agent-bus"))
	policy, err := local.ReadPolicy(args.Conversation)
	if err != nil || policy.SessionLeaseSeconds != 6 || policy.HeartbeatSeconds != 2 || policy.ObservationIntervalSeconds != 2 {
		t.Fatalf("synthetic attach did not get the join timers: %+v, %v", policy, err)
	}
}

func TestReleaseUncertainWithDelayedReadinessHeartbeat(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("launch confirmation harness uses a Unix account context")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("loopback unavailable: %v", err)
	}
	listener.Close()
	root := filepath.Join("..", "..", "..")
	pkg := loadIntegrationPackage(t, filepath.Join(root, "docs", "design", "slice-4-contracts"))
	binary := filepath.Join(t.TempDir(), "agent-bus")
	// The vector crosses the 72 h away hold (D109), so it needs the contract clock.
	build := exec.CommandContext(t.Context(), "go", "build", "-tags", "contractclock", "-o", binary, "./cmd/agent-bus")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build native CLI: %v\n%s", err, output)
	}

	reg := defaultRegistry()
	action := reg.byName["heartbeat"]
	delayed := false
	original := action.handler
	action.handler = func(ctx context.Context, x *executor, step model.Step, raw []byte, pointer string) error {
		var args heartbeatArgs
		if json.Unmarshal(step.Harness.Args, &args) != nil || args.Actor != "worker2" || args.Readiness == nil {
			return original(ctx, x, step, raw, pointer)
		}
		// Force the first readiness pulse to be scheduled after heartbeat_stop.
		// The status assertion now depends solely on the attach observation.
		delayed = true
		x.heartbeatMu.Lock()
		defer x.heartbeatMu.Unlock()
		x.stopHeartbeatLocked(args.Actor)
		h := heartbeat{stop: make(chan struct{}), done: make(chan struct{})}
		x.heartbeats[args.Actor] = h
		go func() {
			defer close(h.done)
			<-h.stop
			_ = x.heartbeatRound(x.ctx, h.stop, args)
		}()
		return nil
	}
	reg.byName["heartbeat"] = action
	report := runWithRegistry(t.Context(), pkg, Options{
		CLI: binary, ListenHost: "127.0.0.1", Only: []string{"sr-release-uncertain"}, VectorTimeout: time.Minute, LogicalTime: true,
	}, reg)
	// Expected red until WP04: the vector's first away assertion is step 7, and
	// today's binary fails exactly there. Every earlier step, with the delayed
	// heartbeat, must pass. WP04 deletes this allowance and requires a pass.
	awayPending := report.Failed == 1 && strings.HasPrefix(report.Results[0].Reason, "/vectors/5/steps/7: ")
	if !delayed || (report.Passed != 1 && !awayPending) {
		t.Fatalf("release after delayed readiness heartbeat (injected=%t): %+v", delayed, report)
	}
}

func TestFixtureHeartbeatUsesLaunchAttestation(t *testing.T) {
	x := workspaceExecutor(t, t.TempDir())
	b := json.RawMessage(`{"schema_version":1}`)
	launch := confirmedLaunch{id: "l-00000000000000000000000001", session: "s-00000000000000000000000002",
		challenge: randomKey(), digest: fmt.Sprintf("%x", sha256.Sum256([]byte(randomKey())))}
	x.fixtureLaunches().confirmed["worker.session_bearer"] = launch
	signed, err := x.fixtureLaunchReadinessQuery("worker.session_bearer", "ready", b)
	if err != nil {
		t.Fatal(err)
	}
	query, err := url.ParseQuery(signed)
	want, signErr := core.LaunchReadinessConfirmation(launch.digest, launch.id, launch.session, launch.challenge, b)
	if err != nil || signErr != nil || query.Get("launch_id") != launch.id || query.Get("launch_nonce") != launch.challenge ||
		query.Get("launch_confirmation") != want {
		t.Fatal("positive readiness did not authenticate the confirmed launch")
	}
	negative, err := x.fixtureLaunchReadinessQuery("worker.session_bearer", "not_ready", b)
	if err != nil || negative != "launch_id="+launch.id {
		t.Fatal("negative readiness was not scoped to the launch ID alone")
	}
	ordinary, err := x.fixtureLaunchReadinessQuery("other.session_bearer", "ready", b)
	if err != nil || ordinary != "" {
		t.Fatal("ordinary heartbeat inherited launch proof from another session")
	}
}

func TestFixtureReadinessChallengeUsesPrivateCurrentBinding(t *testing.T) {
	x := workspaceExecutor(t, t.TempDir())
	args := launchConfirmation{Actor: "worker", Launch: "l-00000000000000000000000001", Conversation: "00000000-0000-4000-8000-000000000122"}
	args.setDefaultSessionBindings()
	proof, bearer, challenge := randomKey(), randomKey(), randomKey()
	x.vars.seed(map[string]match.Value{args.SessionBearer: {V: bearer, Secret: true}})
	x.httpClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/session/join" || r.URL.RawQuery != "" ||
			r.Header.Get("Authorization") != "Bearer "+bearer || !validChannelNonce(r.Header.Get("Idempotency-Key")) {
			t.Error("challenge read did not use the keyed session join")
		}
		var body map[string]json.RawMessage
		if json.NewDecoder(r.Body).Decode(&body) != nil || len(body) != 5 || string(body["schema_version"]) != "1" ||
			string(body["launch_id"]) != fmt.Sprintf("%q", args.Launch) || string(body["conversation_ref"]) != fmt.Sprintf("%q", args.Conversation) ||
			string(body["launch_proof"]) != fmt.Sprintf("%q", proof) || string(body["channel_confirmation"]) != `"current"` {
			t.Error("challenge read did not preserve the current launch binding")
		}
		response := fmt.Sprintf(`{"data":{"readiness_challenge":%q}}`, challenge)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(response))}, nil
	})}
	if got, err := x.readFixtureLaunchChallenge(t.Context(), args, proof); err != nil || got != challenge {
		t.Fatal("fixture did not receive the private readiness challenge")
	}
}

func TestSyntheticLaunchConfirmationWaitsForExactReadyLaunch(t *testing.T) {
	const launch = "l-00000000000000000000000001"
	const session = "s-00000000000000000000000002"
	x := workspaceExecutor(t, t.TempDir())
	x.vars.seed(nil)
	bound := map[string]match.Value{"worker.session": {V: session}}
	if err := x.vars.commitSession(bound, []byte(`{"data":{"session":{"id":"`+session+`","project":"project","role":"worker","seat":"worker-seat"}}}`)); err != nil {
		t.Fatal(err)
	}
	var calls int
	x.httpClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/v1/seat/status" || r.URL.Query().Get("seat") != "worker-seat" || r.Header.Get("Authorization") == "" {
			t.Fatal("readiness check did not use the synthetic seat and session")
		}
		calls++
		id, state := launch, "ready"
		switch calls {
		case 1:
			id = "l-00000000000000000000000003"
		case 2:
			state = "starting"
		}
		body := `{"data":{"seat":{"state":"` + state + `","bound_session":"` + session + `","reservation":{"launch_id":"` + id + `"}}}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	args := launchConfirmation{Actor: "worker", Launch: launch}
	args.setDefaultSessionBindings()
	if err := x.waitForSyntheticLaunchReady(t.Context(), args); err != nil || calls != 3 {
		t.Fatalf("confirmation did not wait for the matching ready launch after %d calls: %v", calls, err)
	}
}

func TestSyntheticLaunchProvisionsPrivateResumeProfile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("launch profile uses a Unix account context")
	}
	x := workspaceExecutor(t, t.TempDir())
	trust := filepath.Join(x.tmp, "ca.pem")
	if err := os.WriteFile(trust, []byte("synthetic trust bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	const conversation = "00000000-0000-4000-8000-000000000122"
	const session = "s-00000000000000000000000002"
	x.vars.seed(map[string]match.Value{
		"trust_root_file": {V: trust},
		"worker.base":     {V: "c-00000000000000000000000001"},
		"worker.agent":    {V: "a-00000000000000000000000001"},
		"worker.session":  {V: session},
	})
	if err := x.vars.commitSession(nil, []byte(`{"data":{"session":{"id":"`+session+`","project":"project","role":"worker","seat":"worker-seat"}}}`)); err != nil {
		t.Fatal(err)
	}
	if err := x.provisionFixtureContinuityProfile(cliStateArgs{Actor: "worker", Conversation: new(string(conversation))}, x.vars.session(session)); err != nil {
		t.Fatal(err)
	}
	key := sha256.Sum256([]byte(origin + "\x00example-hat\x00project worker @example-machine-worker · worker-seat"))
	path := filepath.Join(x.tmp, "actors", "worker", "home", ".ab-tmux", fmt.Sprintf("agent-%x", key[:8]), "agent-bus", "bearers.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("the launched conversation has no private resume profile")
	}
	var store struct {
		Base, Operator *struct{}
		Sessions       []struct {
			Session      string
			Conversation string `json:"conversation_ref"`
		}
	}
	if json.Unmarshal(data, &store) != nil || store.Base == nil || store.Operator != nil || len(store.Sessions) != 1 ||
		store.Sessions[0].Session != session || store.Sessions[0].Conversation != conversation {
		t.Fatal("resume profile did not retain only the launch account's conversation authority")
	}
}

func TestOperatorTerminalLaunchUsesIsolatedState(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("terminal launch harness uses a Unix account context")
	}
	x := workspaceExecutor(t, t.TempDir())
	x.ctx = t.Context()
	operator, err := x.actor("operator")
	if err != nil {
		t.Fatal(err)
	}
	privateTerminal := filepath.Join(operator.home, ".ab-tmux")
	profile := filepath.Join(privateTerminal, "agent-0123456789abcdef")
	if err := x.workspaceMkdir(profile, 0700); err != nil {
		t.Fatal(err)
	}
	launch := fakeprovider.Launch{
		Actor: "operator", Command: []string{x.providerPath()}, Workspace: operator.home,
		ServerEnv: []string{"HOME=" + privateTerminal, "XDG_CONFIG_HOME=" + filepath.Join(privateTerminal, "config"), "XDG_STATE_HOME=" + filepath.Join(privateTerminal, "state")},
		Env:       []string{"HOME=" + operator.home, "XDG_CONFIG_HOME=" + profile, "XDG_STATE_HOME=" + profile},
	}
	if _, err := x.providerCommand(fakeProviderArgs{launch: &launch}); err != nil {
		t.Fatalf("same-account launch rejected its isolated profile: %v", err)
	}
	launch.Env = append(launch.Env, "XDG_STATE_HOME="+operator.state)
	if _, err := x.providerCommand(fakeProviderArgs{launch: &launch}); err == nil || err.Error() != "terminal child inherited operator authority" {
		t.Fatal("same-account launch accepted operator state")
	}
}

func TestResumeNonceWaitsForDelayedDispatchReport(t *testing.T) {
	t.Run("wall", func(t *testing.T) { checkResumeDispatchReport(t, 0) })
	t.Run("logical-behind-wall", func(t *testing.T) { checkResumeDispatchReport(t, -time.Minute) })
}

func checkResumeDispatchReport(t *testing.T, clockOffset time.Duration) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		const launch = "l-00000000000000000000000001"
		const reportDelay = 5 * time.Second
		start := time.Now()
		controllerNow := start.Add(clockOffset)
		deadline := controllerNow.Add(8 * time.Second)
		x := &executor{clock: harnessClock{logical: clockOffset != 0, at: controllerNow}}
		x.httpClient = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/v1/seat/status" || req.URL.Query().Get("seat") != "example-seat" {
				t.Error("resume wait did not read the requested seat")
			}
			dispatch := "outstanding"
			if time.Since(start) >= reportDelay {
				dispatch = "completed"
			}
			body := fmt.Sprintf(`{"data":{"seat":{"reservation":{"launch_id":%q,"join_deadline":%q,"dispatch":%q}}}}`,
				launch, contract.FormatTime(deadline), dispatch)
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		x.vars.seed(nil)
		x.vars.promise("resume")
		result := make(chan error, 1)
		go func() {
			result <- waitResumeNonce(t.Context(), x, resumeNonceArgs{Into: "resume", Seat: "example-seat", Bearer: "operator.bearer"})
		}()
		synctest.Wait()
		capture := x.vars.captureInstructions("resume", instructionScope{"worker", providerConversation}, true)
		if err := x.bind("resume", launch); err != nil {
			t.Fatal(err)
		}
		capture.bind(&x.vars, channelNotification{
			Content: "Confirm this wake channel by running: agent-bus attach --conversation " + providerConversation +
				" --channel-nonce " + providerSentinel,
			Meta: map[string]json.RawMessage{"channel_nonce": providerJSON(t, providerSentinel)},
		})
		// The nonce is already visible, but a one-shot status assertion would
		// still see outstanding dispatch. The barrier must wait for the report.
		synctest.Wait()
		select {
		case err := <-result:
			t.Fatalf("resume wait returned before the dispatch report: %v", err)
		default:
		}
		if err := <-result; err != nil {
			t.Fatal(err)
		}
		if elapsed := time.Since(start); elapsed != reportDelay {
			t.Fatalf("wait returned at %s, expected the dispatch report at %s", elapsed, reportDelay)
		}
	})
}

func TestTerminalProviderUsesObservedCommandAndContext(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("terminal launch harness uses a Unix shell")
	}
	// Exercise the alias a runner can use for its temp directory (for example /var on macOS).
	alias := filepath.Join(t.TempDir(), "workspace")
	if err := os.Symlink(t.TempDir(), alias); err != nil {
		t.Fatal(err)
	}
	x := workspaceExecutor(t, alias)
	x.ctx = t.Context()
	worker, err := x.actor("worker")
	if err != nil {
		t.Fatal(err)
	}
	operator, err := x.actor("operator")
	if err != nil {
		t.Fatal(err)
	}
	launch := fakeprovider.Launch{
		Command:   []string{x.providerPath(), "--resume", "saved"},
		Workspace: worker.home,
		ServerEnv: []string{"HOME=" + worker.home},
		Env:       []string{"HOME=" + operator.home, "XDG_CONFIG_HOME=" + worker.config, "XDG_STATE_HOME=" + worker.state},
	}
	// The fixture actor differs from the observed launch context.
	args := fakeProviderArgs{Actor: "operator", launch: &launch}
	physicalHome, err := filepath.EvalSymlinks(worker.home)
	if err != nil {
		t.Fatal(err)
	}
	program := "#!/bin/sh\n" +
		"[ \"$1\" = --resume ] && [ \"$2\" = saved ] && [ \"$(pwd -P)\" = " + quoteShell(physicalHome) + " ] && " +
		"[ \"$XDG_CONFIG_HOME\" = " + quoteShell(worker.config) + " ] && " +
		"[ \"$XDG_STATE_HOME\" = " + quoteShell(worker.state) + " ]\n"
	if err := os.WriteFile(x.providerPath(), []byte(program), 0700); err != nil {
		t.Fatal(err)
	}
	child, err := x.providerCommand(args)
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Run(); err != nil {
		t.Fatalf("provider did not receive the observed arguments or context: %v", err)
	}
	launch.Env = append(launch.Env, "XDG_CONFIG_HOME="+operator.config)
	if _, err := x.providerCommand(args); err == nil {
		t.Fatal("provider accepted leaked operator authority")
	}
	launch.Env = launch.Env[:len(launch.Env)-1]
	launch.Command[0] = filepath.Join(x.tmp, "missing-provider")
	if _, err := x.providerCommand(args); err == nil {
		t.Fatal("provider accepted a broken executable")
	}
}

func TestTerminalRejectsServerAuthorityMaskedByPane(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("terminal launch harness uses a Unix shell")
	}
	x := workspaceExecutor(t, t.TempDir())
	x.ctx = t.Context()
	worker, err := x.actor("worker")
	if err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(x.tmp, "actors", "operator", "server-sentinel")
	if err := x.workspaceMkdir(sentinel, 0700); err != nil {
		t.Fatal(err)
	}
	program, err := x.terminalProgram("worker")
	if err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(x.terminalDir(), "socket")
	for _, tc := range []struct {
		id, serverConfig, serverState, wantError string
	}{
		{"clean", worker.config, worker.state, ""},
		{"operator-config", sentinel, worker.state, "terminal server inherited operator authority"},
		{"operator-state", worker.config, sentinel, "terminal server inherited operator authority"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			child := exec.CommandContext(t.Context(), program, "-S", socket, "-f", "/dev/null",
				"new-session", "-d", "-s", "ab-"+tc.id, "-c", worker.home,
				"-e", "XDG_CONFIG_HOME="+worker.config, "-e", "XDG_STATE_HOME="+worker.state,
				"--", x.providerPath(), "--mcp-config", "wake.json", "--resume", "saved", "--channels", "server:agent-bus")
			child.Env = []string{"HOME=" + worker.home, "XDG_CONFIG_HOME=" + tc.serverConfig, "XDG_STATE_HOME=" + tc.serverState}
			if err := child.Run(); err != nil {
				t.Fatal(err)
			}
			launches, err := x.terminalLaunches()
			if err != nil {
				t.Fatal(err)
			}
			for _, launch := range launches {
				if launch.ID != tc.id {
					continue
				}
				_, err := x.providerCommand(fakeProviderArgs{Actor: "worker", launch: &launch})
				if tc.wantError == "" && err != nil {
					t.Fatal(err)
				}
				if tc.wantError != "" && (err == nil || err.Error() != tc.wantError) {
					t.Fatalf("wanted rejection of server authority, got %v", err)
				}
				return
			}
			t.Fatal("synthetic terminal did not record the launch")
		})
	}
}

func TestAssertLaunchAttach(t *testing.T) {
	x := &executor{tmp: t.TempDir(), cli: "/path with spaces/agent-bus"}
	args := launchAttachAssertion{
		Operator: "operator", Account: "worker3", Seat: "example-seat",
		Launch: "l-0123456789abcdefghijklmnop",
	}
	args.Command = launcher.ShellCommand(filepath.Join(x.terminalDir(), "switch-operator"),
		"-u", "example-account-worker3", "--", x.cli, "launch-child", "--attach", args.Seat, args.Launch, strings.Repeat("a", 64))
	if err := assertLaunchAttach(t.Context(), x, args); err != nil {
		t.Fatal(err)
	}
	for _, wrong := range []string{"--attach", args.Seat, args.Launch} {
		mutation := args
		mutation.Command = strings.Replace(args.Command, wrong, "wrong", 1)
		if err := assertLaunchAttach(t.Context(), x, mutation); err == nil {
			t.Errorf("assertion accepted wrong %s", wrong)
		}
	}
}
