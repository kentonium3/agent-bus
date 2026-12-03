package run

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/fakeprovider"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

func init() {
	register(registration{"fake_terminal", withProviderArgs(configureTerminal), launchHarnessSupport})
	register(registration{"fake_terminal_release", withProviderArgs(releaseTerminal), launchHarnessSupport})
	register(registration{"fake_terminal_assert", withProviderArgs(assertTerminal), launchHarnessSupport})
	register(registration{"launch_attach_assert", withProviderArgs(assertLaunchAttach), launchHarnessSupport})
	register(registration{"fake_terminal_wait", withProviderArgs(waitTerminal), launchHarnessSupport})
	register(registration{"on_launch", onTerminalLaunch, launchHarnessSupport})
	register(registration{"launch_receipt_assert", withProviderArgs(assertLaunchReceipt), launchHarnessSupport})
	register(registration{"confirm_launch_nonce", withProviderArgs(confirmLaunchNonce), launchHarnessSupport})
	register(registration{"launch_nonce_wait", withProviderArgs(waitResumeNonce), launchHarnessSupport})
	register(registration{"launch_nonce_confirm", withProviderArgs(confirmProviderNonce), launchHarnessSupport})
}

func launchHarnessSupport(step model.Step, mode Mode, goos string) string {
	if reason := managedOnly(step, mode, goos); reason != "" {
		return reason
	}
	return nonWindows(step, mode, goos)
}

func (x *executor) terminalDir() string { return filepath.Join(x.tmp, "fake-terminal") }

func (x *executor) writeTerminalControl(name string, value []byte) error {
	dir := x.terminalDir()
	if err := x.workspaceMkdir(dir, 0700); err != nil {
		return err
	}
	return x.workspaceWrite(filepath.Join(dir, name), value, 0600, true)
}

func quoteShell(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }

func (x *executor) terminalProgram(actor string) (string, error) {
	state := x.provider()
	if err := state.install(); err != nil {
		return "", err
	}
	dir := x.terminalDir()
	program := filepath.Join(dir, "tmux-"+actor)
	script := "#!/bin/sh\nexec " + quoteShell(x.providerPath()) + " --fake-terminal " +
		quoteShell(dir) + " " + quoteShell(actor) + " \"$@\"\n"
	if err := x.workspaceMkdir(dir, 0700); err != nil {
		return "", err
	}
	return program, x.workspaceWrite(program, []byte(script), 0700, true)
}

type terminalArgs struct {
	Mode  string
	Actor string `json:"as_actor"`
}

func configureTerminal(_ context.Context, x *executor, args terminalArgs) error {
	switch args.Mode {
	case "run", "hold", "hold_fail", "stop-hold", "probe_denied":
	default:
		return errors.New("invalid fake terminal mode")
	}
	raw, err := json.Marshal(fakeprovider.TerminalControl{Mode: args.Mode, Actor: args.Actor})
	if err != nil {
		return err
	}
	return x.writeTerminalControl("control.json", raw)
}

type terminalBarrier struct {
	Kind string
}

func barrierKind(args terminalBarrier) (string, error) {
	switch args.Kind {
	case "", "dispatch":
		return "dispatch", nil
	case "stop":
		return "stop", nil
	}
	return "", errors.New("invalid fake terminal barrier")
}

func waitTerminal(ctx context.Context, x *executor, args terminalBarrier) error {
	kind, err := barrierKind(args)
	if err != nil {
		return err
	}
	for {
		if _, err := x.workspaceRead(filepath.Join(x.terminalDir(), kind+".waiting")); err == nil {
			return nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := pause(ctx, 10*time.Millisecond); err != nil {
			return err
		}
	}
}

func releaseTerminal(_ context.Context, x *executor, args terminalBarrier) error {
	kind, err := barrierKind(args)
	if err != nil {
		return err
	}
	return x.writeTerminalControl(kind+".release", nil)
}

func (x *executor) terminalLaunches() ([]fakeprovider.Launch, error) {
	paths, err := filepath.Glob(filepath.Join(x.terminalDir(), "ab-*.json"))
	if err != nil {
		return nil, err
	}
	var launches []fakeprovider.Launch
	for _, path := range paths {
		raw, err := x.workspaceRead(path)
		var launch fakeprovider.Launch
		if err != nil || json.Unmarshal(raw, &launch) != nil {
			return nil, errors.New("cannot read synthetic terminal launch")
		}
		launches = append(launches, launch)
	}
	return launches, nil
}

type assertTerminalArgs struct {
	Sessions      *int
	Dispatches    *int
	Resume        string
	Title         string
	Argv          []string
	Account       string
	Conversations []string
}

func assertTerminal(_ context.Context, x *executor, args assertTerminalArgs) error {
	if args.Dispatches != nil {
		attempts, err := filepath.Glob(filepath.Join(x.terminalDir(), "dispatch-attempt-*"))
		if err != nil {
			return err
		}
		if len(attempts) != *args.Dispatches {
			return fmt.Errorf("synthetic terminal received %d dispatches, want %d", len(attempts), *args.Dispatches)
		}
	}
	launches, err := x.terminalLaunches()
	if err != nil {
		return err
	}
	if args.Sessions != nil && *args.Sessions != len(launches) {
		return fmt.Errorf("synthetic terminal created %d sessions, want %d", len(launches), *args.Sessions)
	}
	var conversations []string
	matchedLaunch := len(args.Argv) == 0 && args.Resume == "" && args.Title == ""
	for _, launch := range launches {
		if args.Account != "" && launch.Actor != args.Account {
			return errors.New("synthetic terminal launch account differs")
		}
		if (len(args.Argv) == 0 || terminalArgvMatches(launch.Args, args.Argv)) &&
			(args.Title == "" || launch.Title == args.Title) &&
			(args.Resume == "" || fakeprovider.MatchesResume(launch.Command, args.Resume)) {
			matchedLaunch = true
		}
		conversations = append(conversations, launch.Conversation)
	}
	if !matchedLaunch {
		return errors.New("synthetic terminal invocation differs")
	}
	if args.Conversations != nil {
		slices.Sort(conversations)
		slices.Sort(args.Conversations)
		if !slices.Equal(conversations, args.Conversations) {
			return errors.New("synthetic terminal conversation IDs differ")
		}
	}
	return nil
}

type launchAttachAssertion struct {
	Command, Operator, Account, Seat, Launch string
}

func assertLaunchAttach(_ context.Context, x *executor, args launchAttachAssertion) error {
	switcher := filepath.Join(x.terminalDir(), "switch-"+args.Operator)
	want := launcher.ShellCommand(switcher, "-u", "example-account-"+args.Account, "--",
		x.cli, "launch-child", "--attach", args.Seat, args.Launch)
	endpoint, exact := strings.CutPrefix(args.Command, want+" ")
	if !exact || len(endpoint) != 64 {
		return errors.New("attach choice does not target the expected account, seat and launch")
	}
	if _, err := hex.DecodeString(endpoint); err != nil {
		return errors.New("attach choice lacks a valid endpoint fingerprint")
	}
	return nil
}

func terminalArgvMatches(got, want []string) bool {
	for i, arg := range want {
		if arg == "*" && i == len(want)-1 {
			return true
		}
		if i >= len(got) || (arg != "?" && got[i] != arg) {
			return false
		}
	}
	return len(got) == len(want)
}

type observedLaunches struct {
	sync.Mutex
	seen map[string]bool
}

type onLaunchArgs struct {
	Actor, Into   string
	TerminalActor string `json:"terminal_actor"`
	Nonce         string
	Reconnect     bool
	Steps         []model.Step
}

func onTerminalLaunch(ctx context.Context, x *executor, step model.Step, original []byte, pointer string) error {
	var args onLaunchArgs
	var before struct{ Harness struct{ Args onLaunchArgs } }
	if json.Unmarshal(step.Harness.Args, &args) != nil || json.Unmarshal(original, &before) != nil ||
		args.Actor == "" || args.Into == "" {
		return errors.New("invalid on_launch arguments")
	}
	if args.TerminalActor == "operator" && args.Actor != args.TerminalActor {
		if err := x.provisionSameAccountLaunch(args.TerminalActor, args.Actor); err != nil {
			return err
		}
	}
	if args.Reconnect {
		x.vars.promise(args.Into)
	}
	return x.startBackground(ctx, "", func(ctx context.Context) error {
		if args.Reconnect {
			defer x.vars.fail(args.Into, "resume provider did not start")
		}
		actor := args.TerminalActor
		if actor == "" {
			actor = args.Actor
		}
		launch, err := x.awaitLaunch(ctx, actor)
		if err != nil || launch.ID == "" {
			return err
		}
		if !args.Reconnect {
			if err := x.bind(args.Into, launch.ID); err != nil {
				return err
			}
		}
		if err := x.bind(args.Into+".conv", launch.Conversation); err != nil {
			return err
		}
		if err := x.bind(args.Into+".socket", launch.Socket); err != nil {
			return err
		}
		if err := x.bind(args.Into+".terminal", filepath.Join(x.terminalDir(), "tmux-"+launch.Actor)); err != nil {
			return err
		}
		instance, err := x.startFakeProvider(ctx, fakeProviderArgs{Actor: args.Actor, Into: args.Into,
			WakeConfig: launch.WakeConfig, Reconnect: args.Reconnect, launch: &launch}, false)
		if err != nil {
			return err
		}
		if args.Reconnect {
			// Publish the launch ID once the provider has installed its nonce capture.
			if err := x.bind(args.Into, launch.ID); err != nil {
				return err
			}
		}
		if instance == nil || instance.mode != "consented" {
			return nil
		}
		switch args.Nonce {
		case "withheld":
			return nil
		case "negative", "stale":
			if err := x.bind(args.Into+".invalid_nonce", "WP01-synthetic-unconfirmed-nonce-000000001"); err != nil {
				return err
			}
		case "", "fresh":
		default:
			return errors.New("invalid launch nonce mode")
		}
		ctx = context.WithValue(ctx, launchContextKey{}, launchContext{actor: args.Actor, launch: &launch})
		if err := x.runSteps(ctx, args.Steps, before.Harness.Args.Steps, pointer+"/harness/args"); err != nil {
			return err
		}
		if !args.Reconnect && (args.Nonce == "" || args.Nonce == "fresh") && slices.ContainsFunc(args.Steps, successfulEnrollment) {
			return x.echoLaunchChallenge(ctx, instance, launch.Conversation)
		}
		return nil
	})
}

func successfulEnrollment(step model.Step) bool {
	return step.CLI != nil && len(step.CLI.Argv) >= 3 &&
		slices.Equal(step.CLI.Argv[1:3], []string{"governance", "acknowledge"}) &&
		step.Expect != nil && step.Expect.Exit != nil && *step.Expect.Exit == 0
}

func (x *executor) echoLaunchChallenge(ctx context.Context, instance *providerInstance, conversation string) error {
	ctx, cancel := context.WithTimeout(ctx, promiseWait)
	defer cancel()
	cursor := 0
	for {
		event, err := instance.nextEvent(ctx, &cursor)
		if err != nil || event.Kind == "attach_exited" {
			return errors.New("seated enrollment did not present a readiness challenge")
		}
		n := notification(event)
		var nonce string
		if event.Kind != "notification" || n.instructions() || json.Unmarshal(n.Meta["channel_nonce"], &nonce) != nil {
			continue
		}
		if !validChannelNonce(nonce) || !strings.HasSuffix(n.Content, "agent-bus attach --conversation "+conversation+" --channel-nonce "+nonce) {
			return errors.New("seated enrollment readiness challenge malformed")
		}
		if err := x.bindSecret(instance.into+".readiness_nonce", nonce); err != nil {
			return err
		}
		return x.echoProviderNonce(ctx, instance.actor, conversation, nonce)
	}
}

type launchContextKey struct{}

type launchContext struct {
	actor  string
	launch *fakeprovider.Launch
}

func (x *executor) providerCommand(args fakeProviderArgs) (*exec.Cmd, error) {
	if args.launch == nil {
		return x.commandWithBinary(x.ctx, x.providerPath(), args.Actor, []string{"--mcp-config", args.WakeConfig}, nil)
	}
	launch := args.launch
	// Run only the configured, locally installed stub, using the launcher's argv.
	if len(launch.Command) == 0 || launch.Command[0] != x.providerPath() {
		return nil, errors.New("terminal provider command is not the configured stub")
	}
	workspace, err := filepath.EvalSymlinks(x.tmp)
	if err != nil {
		return nil, errors.New("cannot resolve vector workspace")
	}
	if err := x.validateTerminalContext(workspace, launch.Actor, launch.ServerEnv, ""); err != nil {
		return nil, err
	}
	if launch.Workspace == "" {
		return nil, errors.New("terminal child context requires a working directory")
	}
	if err := x.validateTerminalContext(workspace, launch.Actor, launch.Env, launch.Workspace); err != nil {
		return nil, err
	}
	child := exec.CommandContext(x.ctx, launch.Command[0], launch.Command[1:]...)
	child.WaitDelay = 2 * time.Second
	child.Dir, child.Env = launch.Workspace, launch.Env
	return child, nil
}

func (x *executor) validateTerminalContext(workspace, actor string, assignments []string, workDir string) error {
	env := make(map[string]string)
	for _, assignment := range assignments {
		name, value, _ := strings.Cut(assignment, "=")
		env[name] = value
	}
	home := env["HOME"]
	config, state := env["XDG_CONFIG_HOME"], env["XDG_STATE_HOME"]
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	if state == "" {
		state = filepath.Join(home, ".local", "state")
	}
	server := workDir == ""
	scope := "terminal server"
	paths := []string{home, config, state}
	authorityPaths := paths
	if !server {
		scope = "terminal child"
		authorityPaths = paths[1:]
		paths = append(paths, workDir)
	}
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			return fmt.Errorf("%s context requires absolute workspace paths", scope)
		}
		if _, err := x.workspacePath(path); err != nil {
			return fmt.Errorf("%s context leaves the vector workspace", scope)
		}
		existing := path
		// A clean server may start before its config and state directories exist.
		// Check the existing prefix, including a dangling symlink if present.
		for server && existing != home {
			if _, err := os.Lstat(existing); !errors.Is(err, os.ErrNotExist) {
				break
			}
			existing = filepath.Dir(existing)
		}
		relative, err := x.workspacePath(existing)
		if err != nil {
			return fmt.Errorf("%s context leaves the vector workspace", scope)
		}
		// Reject symlinks into operator state and aliases out of the workspace.
		resolved, err := filepath.EvalSymlinks(existing)
		if err != nil {
			return fmt.Errorf("cannot resolve %s context", scope)
		}
		if resolved != filepath.Join(workspace, relative) {
			return fmt.Errorf("%s context uses a redirected workspace path", scope)
		}
	}
	operator := filepath.Join(x.tmp, "actors", "operator")
	privateTerminal := launcher.PrivateTerminalDir(filepath.Join(operator, "home"))
	for _, path := range authorityPaths {
		if relative, err := filepath.Rel(operator, path); err == nil && filepath.IsLocal(relative) {
			// When the launch account is also the operator's account, the
			// terminal server and each profile still use isolated local state.
			if actor == "operator" && isolatedTerminalPath(privateTerminal, path, config, state, server) {
				continue
			}
			return fmt.Errorf("%s inherited operator authority", scope)
		}
	}
	return nil
}

func isolatedTerminalPath(dir, path, config, state string, server bool) bool {
	if server {
		return path == dir || path == filepath.Join(dir, "config") || path == filepath.Join(dir, "state")
	}
	return path == config && config == state && filepath.Dir(path) == dir && strings.HasPrefix(filepath.Base(path), "agent-")
}

func (x *executor) awaitLaunch(ctx context.Context, actor string) (fakeprovider.Launch, error) {
	observed := x.state("terminal-launches", func() any {
		return &observedLaunches{seen: map[string]bool{}}
	}).(*observedLaunches)
	for {
		finished := false
		select {
		case <-x.foregroundDone:
			finished = true
		default:
		}
		launches, err := x.terminalLaunches()
		if err != nil {
			return fakeprovider.Launch{}, err
		}
		observed.Lock()
		for _, launch := range launches {
			if launch.Actor == actor && !observed.seen[launch.ID] {
				observed.seen[launch.ID] = true
				observed.Unlock()
				return launch, nil
			}
		}
		observed.Unlock()
		// A vector may assert that a launch never occurred. Drain any recorded
		// launch before ending an unused watcher at the end of its steps.
		if finished {
			return fakeprovider.Launch{}, nil
		}
		if err := pause(ctx, 10*time.Millisecond); err != nil {
			return fakeprovider.Launch{}, err
		}
	}
}

func (x *executor) configureLaunchPrograms(args cliStateArgs, client map[string]any) error {
	if _, err := x.actor(args.Actor); err != nil {
		return err
	}
	program, err := x.terminalProgram(args.Actor)
	if err != nil {
		return err
	}
	switch args.Programs {
	case "missing_terminal":
		program += "-missing"
	case "probe_denied":
		if err := configureTerminal(x.ctx, x, terminalArgs{Mode: "probe_denied"}); err != nil {
			return err
		}
	}
	client["terminal_program"] = program
	if args.LaunchAccount == nil || *args.LaunchAccount == args.Actor {
		return nil
	}
	account := *args.LaunchAccount
	dirs, err := x.actor(account)
	if err != nil {
		return err
	}
	switcher := filepath.Join(x.terminalDir(), "switch-"+args.Actor)
	script := fmt.Sprintf(`#!/bin/sh
test "$#" -ge 5 && [ "$1" = -n ] && [ "$2" = -u ] &&
  [ "$3" = %s ] && [ "$4" = -- ] && [ "$5" = %s ] || exit 2
shift 4
export HOME=%s XDG_CONFIG_HOME=%s XDG_STATE_HOME=%s
exec "$@"
`, quoteShell("example-account-"+account), quoteShell(x.cli), quoteShell(dirs.home), quoteShell(dirs.config), quoteShell(dirs.state))
	if err := x.workspaceWrite(switcher, []byte(script), 0700, true); err != nil {
		return err
	}
	client["launch_account"] = "example-account-" + account
	client["account_switch_program"] = switcher
	return nil
}

type receiptAssertion struct {
	Variables [][2]string
}

func assertLaunchReceipt(_ context.Context, x *executor, args receiptAssertion) error {
	for _, pair := range args.Variables {
		left, err := x.vars.Lookup(pair[0])
		if err != nil {
			return err
		}
		right, err := x.vars.Lookup(pair[1])
		if err != nil {
			return err
		}
		a, ok := left.V.(string)
		b, valid := right.V.(string)
		if !ok || !valid || a == "" || a != b {
			return errors.New("waiting CLI receipt identity differs")
		}
	}
	return nil
}

type launchConfirmation struct {
	Actor, Into, Launch, Conversation, Session string
	SessionBearer                              string `json:"session_bearer"`
}

type httpLaunchKey struct{ actor, id, conversation string }

type httpLaunchState struct {
	proof  string
	expiry json.RawMessage
}

type fixtureLaunches struct {
	sync.Mutex
	joins     map[httpLaunchKey]httpLaunchState
	confirmed map[string]confirmedLaunch
}

type confirmedLaunch struct{ id, session, challenge, digest string }

func (x *executor) fixtureLaunches() *fixtureLaunches {
	return x.state("fixture-launches", func() any {
		return &fixtureLaunches{joins: make(map[httpLaunchKey]httpLaunchState), confirmed: make(map[string]confirmedLaunch)}
	}).(*fixtureLaunches)
}

// HTTP fixtures bypass the launcher proof file and the CLI's join policy cache.
// Capture both from the matched join so attach uses the negotiated timers.
func (x *executor) rememberHTTPLaunch(step *model.HTTPStep, status int, response []byte) {
	if status != http.StatusOK || step.Method != http.MethodPost || step.Path != "/v1/session/join" {
		return
	}
	var body struct {
		Launch       string `json:"launch_id"`
		Conversation string `json:"conversation_ref"`
		Proof        string `json:"launch_proof"`
	}
	if json.Unmarshal(step.Body, &body) != nil || !contract.ValidLaunchID(body.Launch) || body.Proof == "" {
		return
	}
	var reply struct {
		Data struct {
			Policy struct {
				Policy struct{ Expiry *json.RawMessage }
			}
		}
	}
	if json.Unmarshal(response, &reply) != nil || reply.Data.Policy.Policy.Expiry == nil {
		return
	}
	fixture := x.fixtureLaunches()
	fixture.Lock()
	fixture.joins[httpLaunchKey{step.Actor, body.Launch, body.Conversation}] =
		httpLaunchState{proof: body.Proof, expiry: *reply.Data.Policy.Policy.Expiry}
	fixture.Unlock()
}

func (x *executor) provisionHTTPLaunch(args launchConfirmation) (string, error) {
	if !contract.ValidLaunchID(args.Launch) {
		return "", errors.New("invalid launch confirmation ID")
	}
	fixture := x.fixtureLaunches()
	fixture.Lock()
	join, ok := fixture.joins[httpLaunchKey{args.Actor, args.Launch, args.Conversation}]
	fixture.Unlock()
	if !ok {
		return "", errors.New("no matched join with role expiry for synthetic launch confirmation")
	}
	dirs, err := x.actor(args.Actor)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(dirs.config, "agent-bus", "launches", args.Launch)
	if err := x.workspaceMkdir(dir, 0700); err != nil {
		return "", err
	}
	if err := x.workspaceWrite(filepath.Join(dir, "proof"), []byte(join.proof), 0600, true); err != nil {
		return "", err
	}
	// Attach adopts the fixture session and skips CLI join. Readiness must
	// age out on the join policy even if the first harness heartbeat never runs.
	policy := filepath.Join(dirs.state, "agent-bus", "policy")
	if err := x.workspaceMkdir(policy, 0700); err != nil {
		return "", err
	}
	if err := x.workspaceWrite(filepath.Join(policy, args.Conversation+".json"), join.expiry, 0600, true); err != nil {
		return "", err
	}
	return join.proof, nil
}

func confirmLaunchNonce(ctx context.Context, x *executor, args launchConfirmation) (err error) {
	if args.Actor == "" || args.Into == "" || args.Launch == "" || args.Conversation == "" {
		return errors.New("invalid launch confirmation arguments")
	}
	args.setDefaultSessionBindings()
	profile := cliStateArgs{Actor: args.Actor, Conversation: &args.Conversation,
		Session: args.Session, SessionBearer: args.SessionBearer}
	configArgs, err := json.Marshal(profile)
	if err != nil {
		return errors.New("cannot encode launch CLI state")
	}
	if err := x.writeCLIState(configArgs); err != nil {
		return err
	}
	proof, err := x.provisionHTTPLaunch(args)
	if err != nil {
		return err
	}
	path := filepath.Join(x.tmp, "wake-"+args.Into+".json")
	raw, err := json.Marshal(map[string]any{"mcpServers": map[string]any{"agent-bus": map[string]any{
		"command": x.cli,
		"args":    []string{"attach", "--launch-id", args.Launch, "--conversation", args.Conversation},
		"env":     map[string]string{},
	}}})
	if err != nil {
		return errors.New("cannot encode launch wake config")
	}
	if err := x.workspaceWrite(path, raw, 0600, true); err != nil {
		return err
	}
	instance, err := x.startFakeProvider(ctx, fakeProviderArgs{Actor: args.Actor, Into: args.Into,
		Channel: "consented", WakeConfig: path, Reconnect: true}, true)
	if instance != nil {
		defer func() { err = errors.Join(err, instance.stop()) }()
	}
	if err != nil {
		return err
	}
	confirmation := providerNonce{Into: args.Into, Actor: args.Actor, Conversation: args.Conversation}
	nonceCtx, cancel := context.WithTimeout(ctx, promiseWait)
	defer cancel()
	if err := x.waitLaunchNonce(nonceCtx, args.Into); err != nil {
		return err
	}
	challenge, err := x.readFixtureLaunchChallenge(ctx, args, proof)
	if err != nil {
		return err
	}
	instance.mu.Lock()
	exposed := slices.ContainsFunc(instance.events, func(event fakeprovider.Event) bool {
		return bytes.Contains(event.Params, []byte(challenge)) || slices.ContainsFunc(event.Args, func(arg string) bool {
			return strings.Contains(arg, challenge)
		})
	})
	instance.mu.Unlock()
	if exposed {
		return errors.New("provider saw the private readiness challenge")
	}
	if err := confirmProviderNonce(ctx, x, confirmation); err != nil {
		return err
	}
	if err := x.waitForSyntheticLaunchReady(ctx, args); err != nil {
		return err
	}
	if err := x.provisionFixtureContinuityProfile(profile, x.vars.session(x.vars.storedString(args.Session))); err != nil {
		return err
	}
	// A fixture observation can be replaced or aged explicitly. Stop its
	// provider so only the vector's requested heartbeats remain active.
	fixture := x.fixtureLaunches()
	fixture.Lock()
	fixture.confirmed[args.SessionBearer] = confirmedLaunch{
		id: args.Launch, session: x.vars.storedString(args.Session), challenge: challenge, digest: fmt.Sprintf("%x", sha256.Sum256([]byte(proof))),
	}
	fixture.Unlock()
	return nil
}

func (x *executor) readFixtureLaunchChallenge(ctx context.Context, args launchConfirmation, proof string) (string, error) {
	// The provider offers a local handle. Fixture observations use the private
	// challenge from the bound session, without rotating or clearing readiness.
	key := randomKey()
	auth, _ := json.Marshal(map[string]string{"bearer": args.SessionBearer})
	body, _ := json.Marshal(map[string]any{"schema_version": 1, "conversation_ref": args.Conversation,
		"launch_id": args.Launch, "launch_proof": proof, "channel_confirmation": "current"})
	step := model.HTTPStep{Actor: args.Actor, Method: http.MethodPost, Path: "/v1/session/join", Auth: auth, Body: body, IdempotencyKey: &key}
	response, err := x.sendHTTP(ctx, &step, "", false)
	var reply struct {
		Data struct {
			Challenge string `json:"readiness_challenge"`
		}
	}
	if err != nil || response.Status != http.StatusOK || json.Unmarshal(response.Body, &reply) != nil || !validChannelNonce(reply.Data.Challenge) {
		return "", errors.New("bound session did not return a valid readiness challenge")
	}
	return reply.Data.Challenge, nil
}

func (x *executor) provisionFixtureContinuityProfile(args cliStateArgs, scope sessionScope) error {
	client, store, err := x.buildCLIState(args)
	if err != nil {
		return err
	}
	dirs, err := x.actor(args.Actor)
	if err != nil {
		return err
	}
	// The synthetic join has no real terminal child. Keep the same isolated
	// profile that the launcher's later --resume preflight will check.
	machine, _ := client["machine"].(string)
	origin, _ := client["origin"].(string)
	hat, _ := client["hat"].(string)
	if machine == "" || origin == "" || hat == "" {
		return errors.New("missing synthetic launch profile identity")
	}
	title := launcher.SeatTitle(scope.Project, scope.Role, machine, scope.Seat)
	dir := launcher.TerminalProfileDir(launcher.PrivateTerminalDir(dirs.home), origin, hat, title)
	if err := x.workspaceMkdir(dir, 0700); err != nil {
		return err
	}
	raw, err := json.Marshal(store)
	if err != nil {
		return errors.New("cannot encode synthetic launch profile")
	}
	return x.workspaceWrite(filepath.Join(dir, "bearers.json"), raw, 0600, true)
}

func (args *launchConfirmation) setDefaultSessionBindings() {
	if args.Session == "" {
		args.Session = args.Actor + ".session"
	}
	if args.SessionBearer == "" {
		args.SessionBearer = args.Actor + ".session_bearer"
	}
}

func (x *executor) waitForSyntheticLaunchReady(ctx context.Context, args launchConfirmation) error {
	session := x.vars.storedString(args.Session)
	seat := x.vars.session(session).Seat
	if seat == "" {
		return errors.New("missing scope for synthetic launch confirmation")
	}
	ctx, cancel := context.WithTimeout(ctx, promiseWait)
	defer cancel()
	auth, err := json.Marshal(map[string]string{"bearer": args.SessionBearer})
	if err != nil {
		return err
	}
	step := model.HTTPStep{Actor: args.Actor, Method: http.MethodGet, Path: "/v1/seat/status", Auth: auth}
	query := url.Values{"seat": {seat}}.Encode()
	type reply struct {
		Data struct {
			Seat struct {
				State       string
				Session     string `json:"bound_session"`
				Reservation struct {
					ID string `json:"launch_id"`
				}
			}
		}
	}
	for {
		response, err := x.sendHTTP(ctx, &step, query, false)
		var envelope reply
		if err == nil && response.Status == http.StatusOK && json.Unmarshal(response.Body, &envelope) == nil {
			current := envelope.Data.Seat
			if current.State == "ready" && current.Session == session && current.Reservation.ID == args.Launch {
				return nil
			}
		}
		if err := pause(ctx, 25*time.Millisecond); err != nil {
			return errors.New("synthetic launch did not report readiness after nonce confirmation")
		}
	}
}

func (x *executor) fixtureLaunchReadinessQuery(bearer, value string, body json.RawMessage) (string, error) {
	fixture := x.fixtureLaunches()
	fixture.Lock()
	launch, ok := fixture.confirmed[bearer]
	fixture.Unlock()
	if !ok {
		return "", nil
	}
	query := url.Values{"launch_id": {launch.id}}
	if value == "ready" {
		confirmation, err := core.LaunchReadinessConfirmation(launch.digest, launch.id, launch.session, launch.challenge, body)
		if err != nil {
			return "", err
		}
		query.Set("launch_nonce", launch.challenge)
		query.Set("launch_confirmation", confirmation)
	}
	return query.Encode(), nil
}

type providerNonce struct {
	Into, Actor, Conversation string
}

type resumeNonceArgs struct {
	Into, Seat, Bearer string
}

func waitResumeNonce(ctx context.Context, x *executor, args resumeNonceArgs) error {
	if args.Into == "" || args.Seat == "" || args.Bearer == "" {
		return errors.New("invalid resume nonce wait arguments")
	}
	value, err := x.vars.Lookup(args.Into)
	launch, ok := value.V.(string)
	if err != nil || !ok || !contract.ValidLaunchID(launch) {
		return errors.New("resume did not publish a launch ID")
	}
	auth, err := json.Marshal(map[string]string{"bearer": args.Bearer})
	if err != nil {
		return errors.New("cannot encode resume status authorization")
	}
	step := model.HTTPStep{Method: http.MethodGet, Path: "/v1/seat/status", Auth: auth}
	query := url.Values{"seat": {args.Seat}}.Encode()
	type reservation struct {
		ID       string `json:"launch_id"`
		Deadline string `json:"join_deadline"`
		Dispatch string
	}
	status := func(ctx context.Context) (reservation, error) {
		response, err := x.sendHTTP(ctx, &step, query, false)
		var envelope struct {
			Data struct {
				Seat struct{ Reservation reservation }
			}
		}
		if err != nil || response.Status != http.StatusOK || json.Unmarshal(response.Body, &envelope) != nil {
			return reservation{}, errors.New("cannot read resume reservation")
		}
		current := envelope.Data.Seat.Reservation
		if current.ID != launch {
			return reservation{}, errors.New("resume reservation changed before nonce confirmation")
		}
		return current, nil
	}
	current, err := status(ctx)
	if err != nil {
		return err
	}
	deadline, err := contract.ParseTime(current.Deadline)
	if err != nil {
		return errors.New("resume reservation has an invalid join deadline")
	}
	// The reservation timestamp is on the controller's clock. Give the
	// dispatch and nonce events the remaining interval on a wall timer.
	ctx, cancel := context.WithTimeout(ctx, deadline.Sub(x.clock.now()))
	defer cancel()

	// The fake terminal publishes its child before the CLI probes and commits
	// seat.report. A reconnect notification can reach us while dispatch is outstanding.
	for current.Dispatch == "outstanding" {
		if pause(ctx, 25*time.Millisecond) != nil {
			return errors.New("resume dispatch report did not complete before its join deadline")
		}
		current, err = status(ctx)
		if err != nil {
			return err
		}
	}
	if current.Dispatch != "completed" {
		return errors.New("resume launch dispatch did not complete")
	}
	if err := x.waitLaunchNonce(ctx, args.Into); err != nil {
		return fmt.Errorf("resume launch nonce: %w", err)
	}
	return nil
}

func (x *executor) waitLaunchNonce(ctx context.Context, into string) error {
	name := into + ".nonce"
	x.vars.mu.Lock()
	capture := x.vars.instructions[name]
	x.vars.mu.Unlock()
	if capture == nil {
		return errors.New("current launch did not register a nonce capture")
	}
	select {
	case <-capture.ready:
		if err := ctx.Err(); err != nil {
			return err
		}
		value, err := capture.result(name, scopedJoin{})
		if err != nil {
			return err
		}
		if nonce, ok := value.V.(string); !ok || !validChannelNonce(nonce) {
			return errors.New("current launch did not publish a valid nonce")
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func confirmProviderNonce(ctx context.Context, x *executor, args providerNonce) error {
	value, err := x.vars.Lookup(args.Into + ".nonce")
	nonce, ok := value.V.(string)
	if err != nil || !ok || !validChannelNonce(nonce) {
		return errors.New("current launch did not offer a confirmation nonce")
	}
	state := x.provider()
	state.mu.Lock()
	latest := state.latest
	state.mu.Unlock()
	if latest != nil && latest.into == args.Into && latest.launch != nil {
		ctx = context.WithValue(ctx, launchContextKey{}, launchContext{actor: args.Actor, launch: latest.launch})
	}
	return x.echoProviderNonce(ctx, args.Actor, args.Conversation, nonce)
}

func (x *executor) echoProviderNonce(ctx context.Context, actor, conversation, nonce string) error {
	child, err := x.command(ctx, actor, []string{"attach", "--conversation", conversation, "--channel-nonce", nonce}, nil)
	if err != nil {
		return err
	}
	if err := child.Run(); err != nil {
		return errors.New("current launch nonce confirmation failed")
	}
	return nil
}
