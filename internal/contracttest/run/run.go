package run

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type Options struct {
	CLI, ListenHost, Server string
	SecondaryCLI            string
	SecondaryFormat4CLI     string // Pinned format-4 binary for the rollback rehearsal.
	Only                    []string
	Preset                  map[string]match.Value
	VectorTimeout           time.Duration
	LogicalTime             bool // Requires a managed candidate built with -tags contractclock.
	LegacyChannelMeta       bool // Base compatibility for pinned pre-D88 binaries only.
	// StepOutcome receives a step's source pointer and redacted failure reason.
	// Foreground and background steps can call it concurrently.
	StepOutcome func(id, pointer, outcome, reason string)
	// Recorder writes down what each vector shows. It changes no request or wait.
	Recorder *Recorder
	record   *vectorRecord
}

func Run(ctx context.Context, pkg *model.Package, opts Options) Report {
	return runWithRegistry(ctx, pkg, opts, defaultRegistry())
}

func runWithRegistry(ctx context.Context, pkg *model.Package, opts Options, reg *registry) Report {
	return runWithManager(ctx, pkg, opts, reg, runManager)
}

func runWithManager(ctx context.Context, pkg *model.Package, opts Options, reg *registry, manager managerRun) (report Report) {
	mode := NoTarget
	switch {
	case opts.CLI != "":
		mode = Managed
	case opts.Server != "":
		mode = External
	}
	if opts.LogicalTime && mode != Managed {
		return Report{SetupError: "logical time requires a managed target"}
	}
	var schemas schemaCheck
	var format json.Number
	secondary := map[string]string{}
	suites := slices.Clone(pkg.Suites)
	slices.SortStableFunc(suites, func(a, b *model.Suite) int { return strings.Compare(a.File, b.File) })
	report = Report{Results: []VectorResult{}}
	service := newServiceRun(ctx, runtime.GOOS, manager)
	defer func() {
		for _, finish := range service.finish {
			if err := finish(); err != nil && report.SetupError == "" {
				report.SetupError = "service run cleanup failed: " + err.Error()
			}
		}
	}()
	for _, suite := range suites {
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			if len(opts.Only) != 0 && !slices.Contains(opts.Only, v.ID) {
				continue
			}
			opts.record = opts.Recorder.vector(v.ID, suite.File)
			chain, outcome, reason := preflightVector(pkg, suite, v, i, mode, reg)
			var allocation *serviceAllocation
			if outcome == "" && RequiresService(chain, v) {
				switch {
				case mode != Managed:
					outcome, reason = "pending", "managed-only"
				default:
					allocation, outcome, reason = service.allocate()
				}
			}
			if outcome == "" {
				// Preflight-only selections need neither the anchor nor a CLI.
				if format == "" {
					var err error
					format, err = setupRun(ctx, pkg, &opts, mode)
					if err != nil {
						return Report{SetupError: err.Error(), Results: []VectorResult{}}
					}
					schemas = newSchemaCheck(pkg)
				}
				outcome, reason = withinVectorDeadline(ctx, opts.VectorTimeout, func(vectorCtx context.Context) (string, string) {
					// Probe each pinned binary at most once per run, on first use.
					historical := map[string]func() (string, error){}
					for selector, pinned := range map[string]struct {
						cli  string
						want int64
					}{format2Selector: {opts.SecondaryCLI, 2}, format4Selector: {opts.SecondaryFormat4CLI, 4}} {
						historical[selector] = sync.OnceValues(func() (string, error) {
							if path := secondary[selector]; path != "" {
								return path, nil
							}
							path, err := probeHistorical(vectorCtx, pinned.cli, selector, pinned.want)
							if err == nil {
								secondary[selector] = path
							}
							return path, err
						})
					}
					return runVector(vectorCtx, pkg, v, i, chain, opts, format, schemas, reg, historical, allocation)
				})
			}
			opts.record.finish(outcome, reason)
			switch outcome {
			case "pending", CapabilityAbsent:
				report.Pending++
			case "failed":
				report.Failed++
			case "passed":
				report.Passed++
			}
			report.Results = append(report.Results, VectorResult{ID: v.ID, File: suite.File, Outcome: outcome, Reason: reason})
		}
	}
	report.Total = len(report.Results)
	return report
}

var errVectorTimeout = errors.New("vector deadline exceeded")

func withinVectorDeadline(ctx context.Context, timeout time.Duration, execute func(context.Context) (string, string)) (string, string) {
	if timeout <= 0 {
		return execute(ctx)
	}
	ctx, cancel := context.WithTimeoutCause(ctx, timeout, errVectorTimeout)
	defer cancel()
	outcome, reason := execute(ctx)
	if errors.Is(context.Cause(ctx), errVectorTimeout) {
		return "failed", fmt.Sprintf("timed out after %s", timeout)
	}
	return outcome, reason
}

func preflightVector(pkg *model.Package, suite *model.Suite, v *model.Vector, index int, mode Mode, reg *registry) ([]*model.Fixture, string, string) {
	if mode == NoTarget {
		return nil, "pending", "no-target"
	}
	setup := suite.Setup
	if v.Setup != nil {
		setup = *v.Setup
	}
	chain, ok := fixtureChain(pkg, setup)
	if !ok {
		return nil, "failed", "fixture chain unresolved"
	}
	if reason, pending := preflightWith(reg, chain, v, mode, runtime.GOOS); pending {
		return nil, "pending", reason
	}
	if len(v.Steps) == 0 {
		return nil, "failed", vectorPointer(v, index) + ": vector has no steps"
	}
	return chain, "", ""
}

func setupRun(ctx context.Context, pkg *model.Package, opts *Options, mode Mode) (json.Number, error) {
	anchor, err := load.CurrentFormat(pkg)
	if err != nil {
		return "", err
	}
	if _, exists := opts.Preset[match.CurrentFormat]; exists {
		return "", errReservedFormat
	}
	if mode == Managed {
		opts.CLI, err = filepath.Abs(opts.CLI)
		if err != nil {
			return "", errors.New("cannot resolve CLI path")
		}
		observed, err := probeCurrentFormat(ctx, opts.CLI, os.RemoveAll)
		if err != nil {
			return "", fmt.Errorf("current_format probe: %w", err)
		}
		if observed != anchor {
			return "", fmt.Errorf("current_format probe: storage/meta format_version differs from contract anchor %d", anchor)
		}
	}
	return json.Number(strconv.FormatInt(anchor, 10)), nil
}

func vectorPointer(v *model.Vector, index int) string {
	if v.Pointer != "" {
		return v.Pointer
	}
	return fmt.Sprintf("/vectors/%d", index)
}

func runVector(ctx context.Context, pkg *model.Package, v *model.Vector, index int, chain []*model.Fixture, opts Options, format json.Number, schemas schemaCheck, reg *registry, historical map[string]func() (string, error), service *serviceAllocation) (outcome, reason string) {
	if ctx.Err() != nil {
		return "failed", "execution canceled"
	}
	tmp, err := makeWorkspace()
	if err != nil {
		return "failed", "cannot create vector workspace"
	}
	if service == nil {
		defer func() {
			if os.RemoveAll(tmp) != nil && outcome == "passed" {
				outcome, reason = "failed", "cannot remove vector workspace"
			}
		}()
	} else {
		service.finish = append(service.finish, func() error {
			if err := service.cleanup(ctx); err != nil {
				return err
			}
			return removeServiceWorkspace(tmp, service.goos)
		})
	}

	workspace, err := os.OpenRoot(tmp)
	if err != nil {
		return "failed", "cannot open vector workspace"
	}
	defer workspace.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	x := &executor{
		ctx: ctx, cancel: cancel, tmp: tmp, workspace: workspace, cli: opts.CLI, schemas: schemas, reg: reg,
		pkgRoot: pkg.Root, catalogue: pkg.Catalogue, historical: historical, service: service,
		groups: make(map[string]*backgroundGroup), heartbeats: make(map[string]heartbeat),
		foregroundDone: make(chan struct{}),
		record:         opts.record,
		vectorID:       v.ID, stepOutcome: opts.StepOutcome, legacyChannelMeta: opts.LegacyChannelMeta,
	}
	if opts.LogicalTime {
		if err := x.clock.start(filepath.Join(tmp, "clock")); err != nil {
			return "failed", "cannot initialize vector clock"
		}
		if hostedReopenID(x.vectorID) {
			base := &x.hostedState().base
			x.clock.wallTime = func() bool { return base.Load() != nil }
		} else {
			// A pinned historical server has no contract clock: run on wall time while it serves.
			x.clock.wallTime = x.historicalServer.Load
		}
		x.vars.now = x.clock.now
	}
	x.record.begin(x)
	for _, fixture := range chain {
		x.adminSettings = append(x.adminSettings, fixture.AdminSettings)
	}
	x.fixtureSettings = slices.Clone(x.adminSettings)
	x.adminSettings, x.vectorSettings = append(x.adminSettings, v.AdminSettings), v.AdminSettings
	x.vars.done = ctx.Done()
	x.vars.currentFormat = format
	var relay func()
	// Finish background work and part teardown while the workspace is still open.
	defer func() {
		if outcome == "passed" {
			close(x.foregroundDone)
			// Background steps may still need live heartbeats.
			x.background.Wait()
		} else {
			cancel()
		}
		x.stopHeartbeats()
		x.background.Wait()
		if x.backgroundErr != nil {
			outcome, reason = "failed", x.backgroundErr.Error()
		} else if outcome == "passed" && ctx.Err() != nil {
			outcome, reason = "failed", "execution canceled"
		}
		cleanupFailed := false
		for _, cleanup := range slices.Backward(x.takeCleanups()) {
			if cleanup() != nil {
				cleanupFailed = true
			}
		}
		if relay != nil {
			if err := x.stopServer(); err != nil && outcome == "passed" {
				outcome, reason = "failed", err.Error()
			}
			x.closeHTTP()
			relay()
		}
		x.record.atEnd(x)
		if service != nil && service.cleanup(ctx) != nil && outcome == "passed" {
			outcome, reason = "failed", "service vector cleanup failed"
		}
		if cleanupFailed && outcome == "passed" {
			outcome, reason = "failed", "part cleanup failed"
		}
		reason = x.vars.redact(reason)
	}()

	relay, err = x.setupTarget(opts)
	if err != nil {
		return "failed", err.Error()
	}
	if service != nil {
		if err := x.bindSecret("service.runtime_dir", service.runtimeDir); err != nil {
			return "failed", err.Error()
		}
		if err := x.bind("unit.prefix", service.prefix); err != nil {
			return "failed", err.Error()
		}
	}
	for _, fixture := range chain {
		err = x.runFixture(ctx, fixture)
		if err != nil {
			break
		}
	}
	if err == nil {
		err = x.runSteps(ctx, v.Steps, nil, vectorPointer(v, index))
	}
	if err != nil {
		return "failed", err.Error()
	}
	return "passed", ""
}

func (x *executor) runFixture(ctx context.Context, fixture *model.Fixture) error {
	ctx = context.WithValue(ctx, labelScopeKey{}, fixture.Name)
	steps := fixture.Steps
	if x.cli != "" {
		steps = fixtureHeartbeatSteps(steps)
	}
	steps, err := setupForEffectiveSettings(steps, x.fixtureSettings, x.vectorSettings)
	if err != nil {
		return err
	}
	return x.runSteps(ctx, steps, nil, "fixture "+fixture.Name+" ")
}

func makeWorkspace() (string, error) {
	tmp, err := os.MkdirTemp("", "contract-test-")
	if err != nil {
		return "", err
	}
	physical, err := filepath.EvalSymlinks(tmp)
	if err != nil {
		_ = os.RemoveAll(tmp)
	}
	return physical, err
}

func removeServiceWorkspace(path, goos string) error {
	// Windows may retain executable and database handles briefly after a task stops.
	deadline := time.Now().Add(2 * time.Second)
	for {
		err := os.RemoveAll(path)
		if err == nil {
			return nil
		}
		if goos != "windows" || !time.Now().Before(deadline) {
			return fmt.Errorf("cannot remove service vector workspace: %w", fixtureFileCause(err))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

type executor struct {
	service       *serviceAllocation
	record        *vectorRecord // Nil unless the run is recorded.
	vectorID      string
	stepOutcome   func(id, pointer, outcome, reason string)
	ctx           context.Context
	cancel        context.CancelFunc
	tmp           string
	pkgRoot       string
	workspace     *os.Root
	cli           string
	historical    map[string]func() (string, error) // secondary selector to its probed binary
	vars          variables
	pathVars      map[string]bool
	clock         harnessClock
	advanceMu     sync.Mutex
	pollID        atomic.Uint64
	attachID      atomic.Uint64
	scheduledPoll *scheduledPollAction
	// historicalServer is set while a pinned secondary binary runs as the server.
	historicalServer atomic.Bool
	labels           labels

	legacyChannelMeta bool

	reg       *registry
	partsMu   sync.Mutex
	partState map[string]func() any

	cleanupMu sync.Mutex
	cleanups  []func() error

	schemas    schemaCheck
	catalogue  *model.Catalogue
	httpMu     sync.Mutex
	httpClient *http.Client

	serverMu sync.Mutex
	server   *serverProcess
	// Settings fixture layers, root fixture first and the vector's last, and
	// the state of each bus
	// root: written or historical. serverMu guards the map.
	adminSettings []json.RawMessage
	// The fixtures' layers and the vector's own, for setup's expectations.
	fixtureSettings []json.RawMessage
	vectorSettings  json.RawMessage
	settingsRoots   map[string]string

	background     sync.WaitGroup
	foregroundDone chan struct{}
	backgroundMu   sync.Mutex
	backgroundErr  error
	groups         map[string]*backgroundGroup

	heartbeatMu     sync.Mutex
	heartbeats      map[string]heartbeat
	heartbeatClosed bool
}

func (x *executor) actionRegistry() *registry {
	if x.reg == nil {
		return defaultRegistry()
	}
	return x.reg
}

func (x *executor) state(key string, init func() any) any {
	x.partsMu.Lock()
	if x.partState == nil {
		x.partState = make(map[string]func() any)
	}
	value := x.partState[key]
	if value == nil {
		value = sync.OnceValue(init)
		x.partState[key] = value
	}
	x.partsMu.Unlock()
	return value()
}

func (x *executor) cleanup(fn func() error) {
	x.cleanupMu.Lock()
	defer x.cleanupMu.Unlock()
	x.cleanups = append(x.cleanups, fn)
}

func (x *executor) takeCleanups() []func() error {
	x.cleanupMu.Lock()
	defer x.cleanupMu.Unlock()
	cleanups := x.cleanups
	x.cleanups = nil
	return cleanups
}

func (x *executor) bindSecret(name string, value any) error {
	return x.vars.bindSecret(name, value)
}

// stepDelayKey is only set by the opt-in stress test. The normal runner has
// no option or environment variable that enables artificial delay.
type stepDelayKey struct{}

type cliStepFailure struct {
	error
	elapsed time.Duration
	exit    int
}

func (e cliStepFailure) Unwrap() error { return e.error }

func (x *executor) runSteps(ctx context.Context, steps, originals []model.Step, base string) error {
	delay, _ := ctx.Value(stepDelayKey{}).(func(model.Step, time.Duration, model.Step) time.Duration)
	var previousWork time.Duration
	var previousStep model.Step
	for i, step := range steps {
		if ctx.Err() != nil {
			return errors.New("execution canceled")
		}
		pointer := base + fmt.Sprintf("/steps/%d", i)
		if step.Pointer != "" {
			pointer = step.Pointer
			if strings.HasPrefix(base, "fixture ") {
				pointer = base + pointer
			}
		}
		if delay != nil {
			if err := pause(ctx, delay(previousStep, previousWork, step)); err != nil {
				return fmt.Errorf("%s: %w", pointer, err)
			}
		}
		original := step.Raw
		if i < len(originals) {
			original = originals[i].Raw
		}
		var started time.Time
		if delay != nil {
			started = time.Now()
		}
		var err error
		if x.clock.isLogical() {
			x.advanceMu.Lock()
			err = x.clock.move(x.clock.now().Add(time.Millisecond))
			x.advanceMu.Unlock()
		}
		if err == nil {
			err = x.runStep(ctx, step, original, pointer)
		}
		if x.stepOutcome != nil {
			switch {
			case err != nil:
				reason := err.Error()
				if failure, ok := err.(cliStepFailure); ok {
					reason += fmt.Sprintf(" (elapsed %s, exit %d)", failure.elapsed.Round(time.Millisecond), failure.exit)
				}
				x.stepOutcome(x.vectorID, pointer, "failed", x.vars.redact(reason))
			case ctx.Err() != nil:
				x.stepOutcome(x.vectorID, pointer, "failed", "execution canceled")
			default:
				x.stepOutcome(x.vectorID, pointer, "passed", "")
			}
		}
		if delay != nil {
			previousWork, previousStep = time.Since(started), step
		}
		if ctx.Err() != nil {
			return errors.New("execution canceled")
		}
		if err != nil {
			return fmt.Errorf("%s: %w", pointer, err)
		}
	}
	return nil
}

func (x *executor) runStep(ctx context.Context, step model.Step, original []byte, pointer string) (stepErr error) {
	recorded := x.record.step(ctx, x, step, original, pointer)
	if recorded != nil {
		ctx = recorded.context(ctx)
		defer func() { recorded.end(x, stepErr) }()
	}
	doc, err := match.Decode(step.Raw)
	if err != nil {
		return errors.New("invalid step JSON")
	}
	bindings := &stepBindings{vars: &x.vars}
	subst := step.Subst
	if step.StoreWrite != nil {
		subst, err = x.storeWriteSubst(subst)
		if err != nil {
			return err
		}
	}
	doc, err = match.Substitute(doc, subst, bindings)
	if err != nil {
		return bindings.matcherError(err)
	}
	wire, err := json.Marshal(doc)
	if err != nil || json.Unmarshal(wire, &step) != nil {
		return errors.New("invalid substituted step")
	}
	var exp struct {
		Expect match.Expectation
		CLI    cliSelection
	}
	if json.Unmarshal(wire, &exp) != nil {
		return errors.New("invalid expectation")
	}
	recorded.request(step, exp.Expect.ElapsedMinSeconds)
	if err := checkFormatBind(exp.Expect.Bind); err != nil {
		return err
	}
	if step.Store != nil {
		for _, record := range step.Store.Records {
			if err := checkFormatBind(record.Bind); err != nil {
				return err
			}
		}
	}
	opts := x.matchOptions(platform.ToContractPath)
	var result match.Result
	switch {
	case step.HTTP != nil:
		query, err := encodeQuery(original, step.HTTP.Query)
		if err != nil {
			return err
		}
		response, err := x.sendVectorHTTP(ctx, step, query)
		recorded.answerHTTP(x, query, response, err)
		if err != nil {
			return err
		}
		result, err = match.MatchHTTP(exp.Expect, response, bindings, opts)
		if err == nil {
			x.rememberHTTPLaunch(step.HTTP, response.Status, response.Body)
			return x.vars.commitSession(result.Bound, response.Body)
		}
		return bindings.matcherError(err)
	case step.CLI != nil:
		started := time.Now()
		response := match.CLIResult{Exit: -1}
		defer func() {
			if stepErr != nil {
				stepErr = cliStepFailure{stepErr, time.Since(started), response.Exit}
			}
		}()
		binary, err := x.selectCLI(exp.CLI.Secondary)
		if err != nil {
			return err
		}
		response, err = x.runCLIWithBinary(ctx, binary, step.CLI, step.Label)
		recorded.answerCLI(response)
		if err != nil {
			return err
		}
		result, err = match.MatchCLI(exp.Expect, response, bindings, opts)
		if err == nil {
			return x.vars.commitResponse(result.Bound, response.Stdout, scopedJoinKey(step.CLI))
		}
		return bindings.matcherError(err)
	case step.Harness != nil:
		return x.runHarness(ctx, step, original, pointer)
	case step.Store != nil || step.StoreWrite != nil:
		if entry, ok := x.actionRegistry().lookup(step.Kind); ok && entry.handler != nil {
			return entry.handler(ctx, x, step, original, pointer)
		}
	}
	return errors.New("unsupported step")
}

func checkFormatBind(bindings map[string]string) error {
	for _, name := range bindings {
		if name == match.CurrentFormat {
			return errReservedFormat
		}
	}
	return nil
}

func (x *executor) matchOptions(toContractPath func(string) string) match.Options {
	return match.Options{
		Catalogue:      x.catalogue,
		ValidateSchema: x.schemas,
		NotMinted:      notMinted,
		VarPath: func(name, native string) string {
			if x.pathVars[name] {
				return toContractPath(native)
			}
			return native
		},
	}
}

// The matcher masks lookup errors from arbitrary environments. Keep only
// the runner's value-free promise diagnostics for the current step.
type stepBindings struct {
	vars    *variables
	failure bindingError
}

func (b *stepBindings) Lookup(name string) (match.Value, error) {
	value, err := b.vars.Lookup(name)
	if failure, ok := err.(bindingError); ok {
		b.failure = failure
	}
	return value, err
}

func (b *stepBindings) matcherError(err error) error {
	if err != nil && b.failure != "" {
		return b.failure
	}
	return matcherError(err)
}

// The matcher can put a member name supplied by the target in its pointer.
// Report the trusted step location and the matcher's value-free reason.
func matcherError(err error) error {
	if err == nil {
		return nil
	}
	var mismatch match.Mismatch
	if errors.As(err, &mismatch) {
		// An undefined variable comes from a selector written in the vector.
		if mismatch.Reason == "undefined variable" && mismatch.Pointer != "" {
			return fmt.Errorf("%s: %s", mismatch.Pointer, mismatch.Reason)
		}
		return errors.New(mismatch.Reason)
	}
	return errors.New("matching failed")
}

func notMinted(name string) bool {
	// An attach command embeds the caller-supplied seat and configured account.
	return name == "menu.choice" || strings.HasPrefix(name, "launch.") && strings.HasSuffix(name, ".attach_command")
}
