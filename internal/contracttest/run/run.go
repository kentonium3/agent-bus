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
	"strings"
	"sync"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type Options struct {
	CLI, ListenHost, Server string
	Only                    []string
	Preset                  map[string]match.Value
}

func Run(ctx context.Context, pkg *model.Package, opts Options) Report {
	mode := NoTarget
	switch {
	case opts.CLI != "":
		mode = Managed
	case opts.Server != "":
		mode = External
	}
	var schemas schemaCheck
	if mode != NoTarget {
		schemas = newSchemaCheck(pkg)
	}
	suites := slices.Clone(pkg.Suites)
	slices.SortStableFunc(suites, func(a, b *model.Suite) int { return strings.Compare(a.File, b.File) })
	report := Report{Results: []VectorResult{}}
	for _, suite := range suites {
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			if len(opts.Only) != 0 && !slices.Contains(opts.Only, v.ID) {
				continue
			}
			outcome, reason := runVector(ctx, pkg, suite, v, i, opts, mode, schemas)
			switch outcome {
			case "pending":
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

func runVector(ctx context.Context, pkg *model.Package, suite *model.Suite, v *model.Vector, index int, opts Options, mode Mode, schemas schemaCheck) (outcome, reason string) {
	if mode == NoTarget {
		return "pending", "no-target"
	}
	setup := suite.Setup
	if v.Setup != nil {
		setup = *v.Setup
	}
	chain, ok := fixtureChain(pkg, setup)
	if !ok {
		return "failed", "fixture chain unresolved"
	}
	if reason, pending := Preflight(chain, v, mode, runtime.GOOS); pending {
		return "pending", reason
	}

	pointer := v.Pointer
	if pointer == "" {
		pointer = fmt.Sprintf("/vectors/%d", index)
	}
	if len(v.Steps) == 0 {
		return "failed", pointer + ": vector has no steps"
	}
	if ctx.Err() != nil {
		return "failed", "execution canceled"
	}
	tmp, err := os.MkdirTemp("", "contract-test-")
	if err != nil {
		return "failed", "cannot create vector workspace"
	}
	defer func() {
		if os.RemoveAll(tmp) != nil && outcome == "passed" {
			outcome, reason = "failed", "cannot remove vector workspace"
		}
	}()

	workspace, err := os.OpenRoot(tmp)
	if err != nil {
		return "failed", "cannot open vector workspace"
	}
	defer workspace.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	x := &executor{
		ctx: ctx, cancel: cancel, tmp: tmp, workspace: workspace, cli: opts.CLI, schemas: schemas,
		groups: make(map[string]*backgroundGroup), heartbeats: make(map[string]heartbeat),
	}
	if x.cli != "" {
		x.cli, err = filepath.Abs(x.cli)
		if err != nil {
			return "failed", "cannot resolve CLI path"
		}
	}
	relay, err := x.setupTarget(opts)
	if err != nil {
		return "failed", err.Error()
	}
	defer relay()
	defer x.closeHTTP()
	defer func() {
		if err := x.stopServer(); err != nil && outcome == "passed" {
			outcome, reason = "failed", x.vars.redact(err.Error())
		}
	}()

	for _, fixture := range chain {
		fixtureCtx := context.WithValue(ctx, labelScopeKey{}, fixture.Name)
		err = x.runSteps(fixtureCtx, fixture.Steps, nil, "fixture "+fixture.Name+" ")
		if err != nil {
			break
		}
	}
	if err == nil {
		err = x.runSteps(ctx, v.Steps, nil, pointer)
	}
	if err == nil {
		// Background steps are part of execution and may need live heartbeats.
		x.background.Wait()
	} else {
		cancel()
	}
	x.stopHeartbeats()
	x.background.Wait()
	if x.backgroundErr != nil {
		err = x.backgroundErr
	}
	if err == nil && ctx.Err() != nil {
		err = errors.New("execution canceled")
	}
	if err != nil {
		return "failed", x.vars.redact(err.Error())
	}
	return "passed", ""
}

type executor struct {
	ctx       context.Context
	cancel    context.CancelFunc
	tmp       string
	workspace *os.Root
	cli       string
	vars      variables
	clock     harnessClock
	labels    labels

	schemas    schemaCheck
	httpMu     sync.Mutex
	httpClient *http.Client

	serverMu sync.Mutex
	server   *serverProcess

	background    sync.WaitGroup
	backgroundMu  sync.Mutex
	backgroundErr error
	groups        map[string]*backgroundGroup

	heartbeatMu     sync.Mutex
	heartbeats      map[string]heartbeat
	heartbeatClosed bool
}

func (x *executor) runSteps(ctx context.Context, steps, originals []model.Step, base string) error {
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
		original := step.Raw
		if i < len(originals) {
			original = originals[i].Raw
		}
		if err := x.runStep(ctx, step, original, pointer); err != nil {
			return fmt.Errorf("%s: %w", pointer, err)
		}
	}
	return nil
}

func (x *executor) runStep(ctx context.Context, step model.Step, original []byte, pointer string) error {
	doc, err := match.Decode(step.Raw)
	if err != nil {
		return errors.New("invalid step JSON")
	}
	doc, err = match.Substitute(doc, step.Subst, &x.vars)
	if err != nil {
		return matcherError(err)
	}
	wire, err := json.Marshal(doc)
	if err != nil || json.Unmarshal(wire, &step) != nil {
		return errors.New("invalid substituted step")
	}
	var exp struct{ Expect match.Expectation }
	if json.Unmarshal(wire, &exp) != nil {
		return errors.New("invalid expectation")
	}
	opts := match.Options{ValidateSchema: x.schemas, NotMinted: notMinted}
	var result match.Result
	switch {
	case step.HTTP != nil:
		query, err := encodeQuery(original, step.HTTP.Query)
		if err != nil {
			return err
		}
		response, err := x.sendHTTP(ctx, step.HTTP, query, step.OmitContentType)
		if err != nil {
			return err
		}
		result, err = match.MatchHTTP(exp.Expect, response, &x.vars, opts)
		if err == nil {
			x.vars.commitSession(result.Bound, response.Body)
		}
		return matcherError(err)
	case step.CLI != nil:
		response, err := x.runCLI(ctx, step.CLI, step.Label)
		if err != nil {
			return err
		}
		result, err = match.MatchCLI(exp.Expect, response, &x.vars, opts)
		if err == nil {
			x.vars.commitSession(result.Bound, response.Stdout)
		}
		return matcherError(err)
	case step.Harness != nil:
		return x.runHarness(ctx, step.Harness, original, pointer)
	default:
		return errors.New("unsupported step")
	}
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

func notMinted(name string) bool { return name == "menu.choice" }
