package run

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/fakeprovider"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const wakeSchema = "urn:agent-bus:contract:local.wake-config:1"

var (
	providerLauncher    = os.Executable
	channelIntent       = regexp.MustCompile(`^j-[0-9a-z]{26}$`)
	channelDigest       = regexp.MustCompile(`^[0-9a-f]{64}$`)
	errHandshake        = errors.New("fake provider did not complete the MCP handshake")
	errDeliveryNotFound = errors.New("fake_provider_assert: notification_deliveries_include not found")
)

func init() {
	register(registration{"fake_provider", withProviderArgs(handleFakeProvider), managedOnly})
	register(registration{"fake_provider_assert", withProviderArgs(handleFakeProviderAssert), nil})
	register(registration{"attach_restart", withProviderArgs(handleAttachRestart), managedOnly})
	register(registration{programsKey, nil, nil})
	register(registration{"channel_candidate_assert", withProviderArgs(handleChannelCandidateAssert), nil})
}

func withProviderArgs[T any](handle func(context.Context, *executor, T) error) handlerFunc {
	return func(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
		var args T
		decoder := json.NewDecoder(strings.NewReader(string(step.Harness.Args)))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&args) != nil {
			return errors.New("invalid " + step.Harness.Action + " arguments")
		}
		return handle(ctx, x, args)
	}
}

type providerState struct {
	mu         sync.Mutex
	nextMode   string
	simulation fakeprovider.State
	latest     *providerInstance
	install    func() error
}

func (x *executor) provider() *providerState {
	return x.state("fake_provider", func() any {
		return &providerState{
			simulation: fakeprovider.State{Version: "1.0.0"},
			install: sync.OnceValue(func() error {
				path := x.providerPath()
				if err := installProvider(path); err != nil {
					return err
				}
				if runtime.GOOS == "windows" {
					return x.bind("provider.program", path)
				}
				return nil
			}),
		}
	}).(*providerState)
}

func (x *executor) providerPath() string {
	return filepath.Join(x.tmp, providerProgramName(runtime.GOOS))
}

func (x *executor) signedOutProvider() (string, error) {
	dir := filepath.Join(x.tmp, "signed-out-provider")
	path := filepath.Join(dir, providerProgramName(runtime.GOOS))
	install := x.state("signed-out-provider", func() any {
		return sync.OnceValue(func() error {
			if err := x.workspaceMkdir(dir, 0700); err != nil {
				return err
			}
			if err := installProvider(path); err != nil {
				return err
			}
			return x.writeProviderState(path, fakeprovider.State{Version: "1.0.0", LoggedOut: true})
		})
	}).(func() error)
	return path, install()
}

func providerProgramName(goos string) string {
	if goos == "windows" {
		return fakeprovider.ProgramName + ".exe"
	}
	return fakeprovider.ProgramName
}

func installProvider(path string) error {
	source, err := providerLauncher()
	if err != nil {
		return errors.New("cannot resolve provider launcher")
	}
	input, err := os.Open(source)
	if err != nil {
		return errors.New("cannot open provider launcher")
	}
	defer input.Close()
	output, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if err != nil {
		return errors.New("cannot install fake provider")
	}
	_, err = io.Copy(output, input)
	if closeErr := output.Close(); err != nil || closeErr != nil {
		_ = os.Remove(path)
		return errors.New("cannot copy provider launcher")
	}
	return nil
}

func (x *executor) configureProviderProgram(loggedOut bool) error {
	state := x.provider()
	state.mu.Lock()
	defer state.mu.Unlock()
	if err := state.install(); err != nil {
		return err
	}
	updated := state.simulation
	updated.LoggedOut = loggedOut
	if err := x.writeProviderState(x.providerPath(), updated); err != nil {
		return err
	}
	state.simulation = updated
	return nil
}

func (x *executor) writeProviderState(program string, state fakeprovider.State) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return errors.New("cannot encode fake provider state")
	}
	file, err := os.CreateTemp(x.tmp, "provider-state-")
	if err != nil {
		return errors.New("cannot create fake provider state")
	}
	defer os.Remove(file.Name())
	_, err = file.Write(raw)
	closeErr := file.Close()
	path := fakeprovider.StatePath(program)
	if err != nil || closeErr != nil || os.Rename(file.Name(), path) != nil {
		return errors.New("cannot write fake provider state")
	}
	return nil
}

func (x *executor) readWakeConfig(path string) (fakeprovider.WakeConfig, error) {
	var config fakeprovider.WakeConfig
	raw, err := x.workspaceRead(path)
	if err != nil || x.schemas(wakeSchema, raw) != nil ||
		json.Unmarshal(raw, &config) != nil || !fakeprovider.ValidWakeArgs(config.Servers.Bus.Args) {
		return config, errors.New("invalid wake configuration")
	}
	return config, nil
}

func (x *executor) checkWakeCommand(config fakeprovider.WakeConfig) error {
	command := config.Servers.Bus.Command
	if filepath.IsAbs(command) {
		configured, err := os.Stat(command)
		cli, cliErr := os.Stat(x.cli)
		if err == nil && cliErr == nil && os.SameFile(configured, cli) {
			return nil
		}
	}
	return errors.New("wake configuration command is not the CLI under test")
}

type fakeProviderArgs struct {
	Channel, Version, Actor, Into string
	WakeConfig                    string `json:"wake_config"`
	Reconnect                     bool
	launch                        *fakeprovider.Launch
}

func handleFakeProvider(ctx context.Context, x *executor, args fakeProviderArgs) error {
	_, err := x.startFakeProvider(ctx, args, false)
	return err
}

func (x *executor) startFakeProvider(ctx context.Context, args fakeProviderArgs, temporary bool) (*providerInstance, error) {
	state := x.provider()
	state.mu.Lock()
	defer state.mu.Unlock()

	if err := state.install(); err != nil {
		return nil, err
	}
	if args.Version != "" {
		updated := state.simulation
		updated.Version = args.Version
		if err := x.writeProviderState(x.providerPath(), updated); err != nil {
			return nil, err
		}
		state.simulation = updated
	}
	switch args.Channel {
	case "", "consented", "declined", "consent_pending":
	default:
		return nil, errors.New("invalid fake provider channel mode")
	}
	if args.WakeConfig == "" {
		if args.Channel != "" {
			state.nextMode = args.Channel
		}
		return nil, nil
	}
	if args.Into == "" {
		return nil, errors.New("fake provider requires a binding name")
	}
	config, err := x.readWakeConfig(args.WakeConfig)
	if err != nil {
		return nil, err
	}
	if err := x.checkWakeCommand(config); err != nil {
		return nil, err
	}
	mode := args.Channel
	if mode == "" {
		mode = state.nextMode
	}
	if mode == "" {
		mode = "consented"
	}
	instance, err := x.launchProvider(args, mode, config.Servers.Bus.Args)
	if err != nil {
		return nil, err
	}
	if !temporary {
		state.latest, state.nextMode = instance, ""
	}
	return instance, instance.start(ctx, x, fakeprovider.Control{Op: "start", CLI: x.cli, Mode: mode, Args: config.Servers.Bus.Args})
}

type providerInstance struct {
	actor, path, into, mode string
	refreshMarker           string
	pid                     int
	wakeArgs                []string
	launch                  *fakeprovider.Launch
	control                 *json.Encoder
	done                    chan struct{}
	stop                    func() error

	mu                     sync.Mutex
	changed                chan struct{}
	events                 []fakeprovider.Event
	notificationPosition   int
	closed                 bool
	restartDeliveryPending bool
}

func (x *executor) launchProvider(args fakeProviderArgs, mode string, wakeArgs []string) (*providerInstance, error) {
	child, err := x.providerCommand(args)
	if err != nil {
		return nil, err
	}
	stdin, err := child.StdinPipe()
	if err != nil {
		return nil, errors.New("cannot open fake provider input")
	}
	stdout, err := child.StdoutPipe()
	if err != nil {
		stdin.Close()
		return nil, errors.New("cannot open fake provider output")
	}
	// Give the provider an EOF so it can reap attach even on vector cancellation.
	child.Cancel = stdin.Close
	child.WaitDelay = 5 * time.Second
	if child.Start() != nil {
		stdin.Close()
		stdout.Close()
		return nil, errors.New("cannot start fake provider")
	}
	p := &providerInstance{
		actor: args.Actor, path: args.WakeConfig, into: args.Into, mode: mode, pid: child.Process.Pid, wakeArgs: wakeArgs, launch: args.launch,
		control: json.NewEncoder(stdin), done: make(chan struct{}), changed: make(chan struct{}),
	}
	p.stop = sync.OnceValue(func() error {
		stdin.Close()
		timer := time.NewTimer(child.WaitDelay)
		defer timer.Stop()
		select {
		case <-p.done:
			return nil
		case <-timer.C:
			child.Process.Kill()
			stdout.Close()
			<-p.done
			return errors.New("fake provider did not exit")
		}
	})
	x.cleanup(p.stop)

	var capture *instructionCapture
	if mode == "consented" {
		capture = x.vars.captureInstructions(p.into, instructionScope{p.actor, wakeArgs[len(wakeArgs)-1]}, args.Reconnect)
	}
	go func() {
		defer close(p.done)
		p.readEvents(stdout, &x.vars, capture)
		_ = child.Wait()
	}()
	return p, nil
}

type instructionScope struct {
	actor, conversation string
}

func scopedJoinKey(cli *model.CLIStep) instructionScope {
	args := cli.Argv
	if len(args) < 3 || args[1] != "session" || args[2] != "join" {
		return instructionScope{}
	}
	for i, arg := range args[3:] {
		if arg == "--conversation" && i+4 < len(args) {
			return instructionScope{cli.Actor, args[i+4]}
		}
		if conversation, ok := strings.CutPrefix(arg, "--conversation="); ok {
			return instructionScope{cli.Actor, conversation}
		}
	}
	return instructionScope{}
}

type scopedJoin struct {
	id       string
	deadline time.Time
}

type instructionCapture struct {
	now       func() time.Time
	into      string
	reconnect bool
	scope     instructionScope
	join      scopedJoin // Guarded by variables.mu, independent of the intent binding.
	ready     chan struct{}

	// Written with variables.mu held, then published by closing ready.
	intent   string
	received time.Time
	values   map[string]match.Value
	err      error
}

// result reads the capture after ready has closed.
func (c *instructionCapture) result(name string, join scopedJoin) (match.Value, error) {
	if c.err != nil {
		return match.Value{}, c.err
	}
	if join.id != "" {
		if c.intent != join.id {
			return match.Value{}, bindingError("instructions notification intent differs from scoped join")
		}
		if !c.received.Before(join.deadline) {
			return match.Value{}, bindingError("instructions notification arrived after scoped join deadline")
		}
	}
	value, ok := c.values[name]
	if !ok {
		return match.Value{}, bindingError("variable not supplied by notification")
	}
	return value, nil
}

func (c *instructionCapture) lookup(name string, join scopedJoin, wait time.Duration, done <-chan struct{}) (match.Value, error) {
	// A timely event remains usable after the deadline has passed.
	select {
	case <-c.ready:
		return c.result(name, join)
	default:
	}
	if join.id != "" {
		wait = join.deadline.Sub(c.now())
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-c.ready:
		return c.result(name, join)
	case <-timer.C:
		// The event may have been recorded before expiry while this goroutine
		// was waiting to be scheduled.
		select {
		case <-c.ready:
			return c.result(name, join)
		default:
			return match.Value{}, bindingError("variable not bound in time")
		}
	case <-done:
		return match.Value{}, bindingError("execution canceled")
	}
}

// The caller holds variables.mu. Only the first terminal event counts.
func (c *instructionCapture) finish(values map[string]match.Value, intent, reason string) {
	select {
	case <-c.ready:
		return
	default:
	}
	if reason != "" {
		c.err = bindingError(reason)
	}
	c.values, c.intent, c.received = values, intent, c.now()
	close(c.ready)
}

func (c *instructionCapture) fail(vars *variables, reason string) {
	vars.mu.Lock()
	defer vars.mu.Unlock()
	c.finish(nil, "", reason)
}

type channelNotification struct {
	Content string
	Meta    map[string]json.RawMessage
}

func notification(event fakeprovider.Event) channelNotification {
	var n channelNotification
	_ = json.Unmarshal(event.Params, &n)
	return n
}

func (n channelNotification) menuChoice(command string) bool {
	var intent string
	if len(n.Meta) != 1 || json.Unmarshal(n.Meta["intent"], &intent) != nil || intent == "" ||
		!slices.Contains(strings.Split(n.Content, "\n"), command) {
		return false
	}
	args := strings.Fields(command)
	index := slices.Index(args, "--from-intent")
	return index >= 0 && index+1 < len(args) && args[index+1] == intent &&
		!slices.Contains(args[index+1:], "--from-intent")
}

func (n channelNotification) instructions() bool {
	// Recognize partial instructions without treating a menu or challenge as one.
	return n.Meta["digest"] != nil ||
		(n.Meta["intent"] != nil && n.Meta["channel_nonce"] != nil) ||
		strings.HasPrefix(n.Content, "agent-bus: your instructions as ") ||
		(strings.Contains(n.Content, "agent-bus governance acknowledge --conversation ") &&
			strings.Contains(n.Content, " --channel-nonce "))
}

func (c *instructionCapture) bind(vars *variables, n channelNotification) {
	var intent, digest, nonce string
	if c.reconnect {
		if json.Unmarshal(n.Meta["channel_nonce"], &nonce) != nil || !validChannelNonce(nonce) ||
			!strings.HasSuffix(n.Content, "agent-bus attach --conversation "+c.scope.conversation+" --channel-nonce "+nonce) {
			c.fail(vars, "reconnect notification malformed")
			return
		}
		vars.mu.Lock()
		defer vars.mu.Unlock()
		c.finish(map[string]match.Value{c.into + ".nonce": {V: nonce, Secret: true}}, "", "")
		return
	}
	if json.Unmarshal(n.Meta["intent"], &intent) != nil ||
		json.Unmarshal(n.Meta["digest"], &digest) != nil ||
		json.Unmarshal(n.Meta["channel_nonce"], &nonce) != nil ||
		!channelIntent.MatchString(intent) || !channelDigest.MatchString(digest) || !validChannelNonce(nonce) ||
		strings.Contains(intent, "example") || strings.Contains(nonce, "example") ||
		!strings.HasSuffix(n.Content, "agent-bus governance acknowledge --conversation "+c.scope.conversation+
			" --intent "+intent+" --digest "+digest+" --channel-nonce "+nonce) {
		c.fail(vars, "instructions notification malformed")
		return
	}
	vars.mu.Lock()
	defer vars.mu.Unlock()
	c.finish(map[string]match.Value{
		c.into + ".intent": {V: intent},
		c.into + ".digest": {V: digest},
		c.into + ".nonce":  {V: nonce, Secret: true},
	}, intent, "")
}

func validChannelNonce(nonce string) bool {
	const size = 32
	if len(nonce) != base64.RawURLEncoding.EncodedLen(size) {
		return false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(nonce)
	return err == nil && len(decoded) == size
}

func (p *providerInstance) readEvents(stdout io.Reader, vars *variables, capture *instructionCapture) {
	input := json.NewDecoder(stdout)
	for {
		var event fakeprovider.Event
		if input.Decode(&event) != nil {
			break
		}
		p.mu.Lock()
		p.events = append(p.events, event)
		close(p.changed)
		p.changed = make(chan struct{})
		p.mu.Unlock()
		if capture != nil {
			switch event.Kind {
			case "notification":
				n := notification(event)
				if n.instructions() || (capture.reconnect && n.Meta["channel_nonce"] != nil) {
					capture.bind(vars, n)
					capture = nil
				}
			case "attach_exited":
				capture.fail(vars, "no instructions notification")
				capture = nil
			}
		}
	}
	if capture != nil {
		capture.fail(vars, "no instructions notification")
	}
	p.mu.Lock()
	p.closed = true
	close(p.changed)
	p.mu.Unlock()
}

func (p *providerInstance) nextEvent(ctx context.Context, cursor *int) (fakeprovider.Event, error) {
	for {
		p.mu.Lock()
		if *cursor < len(p.events) {
			event := p.events[*cursor]
			*cursor = *cursor + 1
			p.mu.Unlock()
			return event, nil
		}
		changed, closed := p.changed, p.closed
		p.mu.Unlock()
		if closed {
			return fakeprovider.Event{}, errHandshake
		}
		select {
		case <-ctx.Done():
			return fakeprovider.Event{}, errHandshake
		case <-changed:
		}
	}
}

func (p *providerInstance) start(ctx context.Context, x *executor, control fakeprovider.Control) error {
	control.LegacyChannelMeta = x.legacyChannelMeta
	if x.clock.wire != "" {
		id := x.attachID.Add(1)
		control.Clock = x.clock.wire
		control.Refresh = fmt.Sprintf("refresh-%d", id)
		p.refreshMarker = control.Refresh
		if control.Op == "restart" {
			control.Resume = fmt.Sprintf("resume-%d", id)
		}
	}
	cursor := 0
	if control.Op == "restart" {
		p.mu.Lock()
		cursor = len(p.events)
		p.restartDeliveryPending = false
		p.mu.Unlock()
	}
	ctx, cancel := context.WithTimeout(ctx, promiseWait+time.Duration(control.DownMS)*time.Millisecond)
	defer cancel()
	if p.control.Encode(control) != nil {
		return errHandshake
	}
	configured := false
	exited := control.Op == "start" || p.mode == "consent_pending"
	if !exited {
		p.mu.Lock()
		// A process that exited before the restart has already met this condition.
		for i := cursor - 1; i >= 0; i-- {
			if p.events[i].Kind == "attach_exited" {
				exited = true
				break
			}
			if p.events[i].Kind == "config_read" {
				break
			}
		}
		p.mu.Unlock()
	}
	for {
		event, err := p.nextEvent(ctx, &cursor)
		if err != nil {
			return err
		}
		switch event.Kind {
		case "attach_stopped":
			if control.Resume == "" {
				return errHandshake
			}
			delay := time.Duration(control.DownMS) * time.Millisecond
			if err := pause(ctx, delay); err != nil {
				return err
			}
			if err := x.advance(ctx, delay); err != nil {
				return err
			}
			if err := x.clock.wire.Mark(control.Resume, x.clock.now()); err != nil {
				return err
			}
		case "attach_exited":
			if configured {
				return errHandshake
			}
			exited = true
		case "config_read":
			if !exited || !fakeprovider.ValidWakeArgs(event.Args) {
				return errHandshake
			}
			configured = true
			if control.Op == "start" {
				x.vars.bindProviderDefault(p.into+".conv", match.Value{V: event.Args[len(event.Args)-1]})
			}
			if control.Mode == "consent_pending" {
				return nil
			}
		case "handshake_done":
			if configured {
				if control.Op == "restart" {
					p.mu.Lock()
					p.restartDeliveryPending = true
					p.mu.Unlock()
				}
				return nil
			}
			return errHandshake
		case "handshake_failed":
			return errHandshake
		}
	}
}

type providerAssertArgs struct {
	Initialized        *bool                  `json:"mcp_initialized"`
	WakeArgs           []string               `json:"wake_config_args"`
	MenuChoice         *string                `json:"notification_menu_choice"`
	Include            *string                `json:"notification_deliveries_include"`
	Exclude            *string                `json:"notification_deliveries_exclude"`
	NotificationsMark  bool                   `json:"notifications_mark"`
	NotificationsExact []expectedNotification `json:"notifications_exact"`
}

type expectedNotification struct {
	Line    string                     `json:"line"`
	Message json.RawMessage            `json:"message"`
	Meta    map[string]json.RawMessage `json:"meta"`
}

func handleFakeProviderAssert(ctx context.Context, x *executor, args providerAssertArgs) error {
	state := x.provider()
	state.mu.Lock()
	p := state.latest
	state.mu.Unlock()
	if p == nil {
		return errors.New("no fake provider started")
	}

	p.mu.Lock()
	// The replacement attach may still be recovering its session after the MCP
	// handshake. Only its first delivery-inclusion assertion may wait for a hint.
	waitForDelivery := args.Include != nil && p.restartDeliveryPending
	if waitForDelivery {
		p.restartDeliveryPending = false
	}
	if waitForDelivery || args.NotificationsExact != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, promiseWait)
		defer cancel()
	}
	for {
		err := x.assertProviderEvents(p, args)
		waiting := waitForDelivery && err == errDeliveryNotFound
		if err == nil {
			switch {
			case args.NotificationsMark:
				p.notificationPosition = len(p.events)
			case args.NotificationsExact != nil:
				waiting, err = p.assertNotificationSequence(args.NotificationsExact)
			}
		}
		changed := p.changed
		stopped := p.closed || (len(p.events) > 0 && p.events[len(p.events)-1].Kind == "attach_exited")
		p.mu.Unlock()
		if !waiting || stopped {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-changed:
		}
		p.mu.Lock()
	}
}

// The caller holds p.mu. The position indexes events, including non-notifications.
func (p *providerInstance) assertNotificationSequence(want []expectedNotification) (waiting bool, err error) {
	var frames []fakeprovider.Event
	for _, event := range p.events[p.notificationPosition:] {
		if event.Kind == "notification" {
			frames = append(frames, event)
		}
	}
	if len(frames) != len(want) {
		return len(frames) < len(want), fmt.Errorf("frame %d: /notifications differs", min(len(frames), len(want))+1)
	}
	for i, frame := range frames {
		if pointer := want[i].difference(frame); pointer != "" {
			return false, fmt.Errorf("frame %d: %s differs", i+1, pointer)
		}
	}
	p.notificationPosition = len(p.events)
	return false, nil
}

func (want expectedNotification) difference(frame fakeprovider.Event) string {
	decoded, err := match.Decode(frame.Params)
	params, ok := decoded.(map[string]any)
	if err != nil || !ok || len(params) != 2 {
		return "/params"
	}
	content, ok := params["content"].(string)
	if !ok {
		return "/line"
	}
	line, message, found := strings.Cut(content, "\n")
	if line != want.Line {
		return "/line"
	}
	expectedMessage, err := match.Decode(want.Message)
	if err != nil || found != (expectedMessage != nil) {
		return "/message"
	}
	if found {
		actualMessage, err := match.Decode([]byte(message))
		if err != nil {
			return "/message"
		}
		if pointer := notificationDifference("/message", expectedMessage, actualMessage); pointer != "" {
			return pointer
		}
	}
	meta, _ := json.Marshal(want.Meta)
	expectedMeta, _ := match.Decode(meta)
	return notificationDifference("/meta", expectedMeta, params["meta"])
}

func notificationDifference(member string, want, got any) string {
	if equal, diff := match.Equal(want, got); !equal {
		pointer := diff.Pointer
		if diff.Reason == "extra member" {
			// An unexpected member name could itself contain sensitive data.
			pointer = pointer[:strings.LastIndexByte(pointer, '/')]
		}
		return member + pointer
	}
	return ""
}

// The caller holds p.mu while checking the recorded events.
func (x *executor) assertProviderEvents(p *providerInstance, args providerAssertArgs) error {
	var initialized, menu, included, excluded bool
	var configured []string
	for _, event := range p.events {
		switch event.Kind {
		case "config_read":
			configured, initialized = event.Args, false
		case "handshake_done":
			initialized = true
		case "notification":
			n := notification(event)
			menu = menu || (args.MenuChoice != nil && n.menuChoice(*args.MenuChoice))
			var joined string
			var deliveries []string
			if json.Unmarshal(n.Meta["deliveries"], &joined) == nil {
				deliveries = strings.Split(joined, ",")
			} else if x.legacyChannelMeta {
				_ = json.Unmarshal(n.Meta["deliveries"], &deliveries)
			}
			included = included || (args.Include != nil && slices.Contains(deliveries, *args.Include))
			excluded = excluded || (args.Exclude != nil && slices.Contains(deliveries, *args.Exclude))
		}
	}
	if args.Initialized != nil && *args.Initialized != initialized {
		return errors.New("fake_provider_assert: mcp_initialized differs")
	}
	if args.WakeArgs != nil {
		current, err := x.readWakeConfig(p.path)
		if err != nil || !slices.Equal(configured, args.WakeArgs) || !slices.Equal(current.Servers.Bus.Args, args.WakeArgs) {
			return errors.New("fake_provider_assert: wake_config_args differs or configuration is invalid")
		}
	}
	if args.MenuChoice != nil && !menu {
		return errors.New("fake_provider_assert: notification_menu_choice not found")
	}
	if args.Include != nil && !included {
		return errDeliveryNotFound
	}
	if args.Exclude != nil && excluded {
		return errors.New("fake_provider_assert: notification_deliveries_exclude found")
	}
	return nil
}

type attachRestartArgs struct {
	Actor       string
	DownSeconds float64 `json:"down_seconds"`
}

func handleAttachRestart(ctx context.Context, x *executor, args attachRestartArgs) error {
	delay, err := seconds(args.DownSeconds)
	if err != nil || delay < 0 || delay > time.Duration(1<<63-1)-promiseWait {
		return errors.New("invalid attach restart delay")
	}
	state := x.provider()
	state.mu.Lock()
	defer state.mu.Unlock()
	p := state.latest
	if p == nil {
		return errors.New("no fake provider started")
	}
	if args.Actor != p.actor {
		return errors.New("attach restart actor differs")
	}
	config, err := x.readWakeConfig(p.path)
	if err != nil {
		return err
	}
	if err := x.checkWakeCommand(config); err != nil {
		return err
	}
	if !slices.Equal(config.Servers.Bus.Args, p.wakeArgs) {
		return errors.New("attach restart wake configuration arguments differ")
	}
	mode := state.nextMode
	if mode == "" {
		mode = p.mode
	}
	if err := p.start(ctx, x, fakeprovider.Control{Op: "restart", CLI: x.cli, Mode: mode, Args: config.Servers.Bus.Args, DownMS: delay.Milliseconds()}); err != nil {
		return err
	}
	p.mode, state.nextMode = mode, ""
	return nil
}

type candidateArgs struct {
	Actor, Conversation string
	Nonce               *string
	Absent              *bool
}

func handleChannelCandidateAssert(_ context.Context, x *executor, args candidateArgs) error {
	if (args.Absent != nil) == (args.Nonce != nil) || (args.Absent != nil && !*args.Absent) {
		return errors.New("channel_candidate_assert requires exactly one of nonce or absent")
	}
	conversation := args.Conversation
	if conversation == "." || !filepath.IsLocal(conversation) || strings.ContainsAny(conversation, "/\\") {
		return errors.New("invalid channel candidate conversation")
	}
	dirs, err := x.actor(args.Actor)
	if err != nil {
		return err
	}
	path, err := x.workspacePath(filepath.Join(dirs.state, "agent-bus", "channel", conversation+".nonce"))
	if err != nil {
		return err
	}
	info, err := x.workspace.Lstat(path)
	if args.Absent != nil && err == nil {
		return errors.New("candidate file present")
	}
	if os.IsNotExist(err) {
		if args.Absent != nil {
			return nil
		}
		return errors.New("channel candidate file missing")
	}
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("cannot inspect channel candidate file")
	}
	file, err := x.workspace.Open(path)
	if err != nil {
		return errors.New("cannot inspect channel candidate file")
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return errors.New("cannot inspect channel candidate file")
	}
	if err := platform.CheckOwnerOnlyFile(file); err != nil {
		return errors.New("channel candidate file is not owner-only")
	}
	raw, err := io.ReadAll(file)
	if err != nil {
		return errors.New("cannot read channel candidate file")
	}
	value, err := x.vars.Lookup(*args.Nonce)
	nonce, ok := value.V.(string)
	if err != nil || !ok || strings.TrimSuffix(string(raw), "\n") != nonce {
		return errors.New("channel candidate nonce differs")
	}
	return nil
}
