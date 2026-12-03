package run

import (
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type Mode uint8

const (
	NoTarget Mode = iota
	Managed
	External
)

// Preflight finds the first unsupported step in fixture and vector order.
func Preflight(chain []*model.Fixture, v *model.Vector, mode Mode, goos string) (string, bool) {
	return preflightWith(defaultRegistry(), chain, v, mode, goos)
}

func preflightWith(reg *registry, chain []*model.Fixture, v *model.Vector, mode Mode, goos string) (string, bool) {
	for reason := range reg.pendingReasons(chain, v, mode, goos) {
		return reason, true
	}
	return "", false
}

// PendingReasons visits unsupported steps in fixture and vector order.
func PendingReasons(chain []*model.Fixture, v *model.Vector, mode Mode, goos string) iter.Seq[string] {
	return defaultRegistry().pendingReasons(chain, v, mode, goos)
}

func (r *registry) pendingReasons(chain []*model.Fixture, v *model.Vector, mode Mode, goos string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if mode == NoTarget {
			yield("no-target")
			return
		}
		for _, fixture := range chain {
			if !r.visitPending(fixture.Steps, mode, goos, "", yield) {
				return
			}
		}
		r.visitPending(v.Steps, mode, goos, v.ID, yield)
	}
}

func (r *registry) visitPending(steps []model.Step, mode Mode, goos, vectorID string, yield func(string) bool) bool {
	for _, step := range steps {
		if reason := r.pendingStep(step, mode, goos, vectorID); reason != "" {
			if !yield(reason) {
				return false
			}
			continue
		}
		if step.Kind != "harness" || step.Harness == nil {
			continue
		}
		switch step.Harness.Action {
		case "background", "schedule", "on_launch":
			// A supported launch callback can execute its nested steps after consent.
			var args groupArgs
			_ = json.Unmarshal(step.Harness.Args, &args)
			if !r.visitPending(args.Steps, mode, goos, vectorID, yield) {
				return false
			}
		}
	}
	return true
}

func (r *registry) pendingStep(step model.Step, mode Mode, goos, vectorID string) string {
	if osName, ok := strings.CutPrefix(stepSupport(step), "os:"); ok && osName != goos {
		return "os:" + goos
	}
	switch step.Kind {
	case storeKey, storeWriteKey:
		if step.Store != nil || step.StoreWrite != nil {
			return r.reason(step.Kind, step, mode, goos)
		}
	case "cli":
		if step.CLI == nil {
			return ""
		}
		if mode == External {
			var doc struct{ CLI cliSelection }
			if json.Unmarshal(step.Raw, &doc) == nil && doc.CLI.Secondary != "" {
				return managedOnly(step, mode, goos)
			}
		}
		if len(step.CLI.Signal) == 0 || string(step.CLI.Signal) == "null" {
			return ""
		}
		var signal signalArgs
		_ = json.Unmarshal(step.CLI.Signal, &signal)
		if signal.On == "" {
			return nonWindows(step, mode, goos)
		}
		return r.reason("cli:"+signal.On, step, mode, goos)
	case "harness":
		if step.Harness != nil {
			action := step.Harness.Action
			reason := r.reason(action, step, mode, goos)
			// Slice 1 approved this loose-file control. Slice 4a uses the
			// identical fixture step and still pins its Windows exclusion.
			if vectorID == "cli-retry-key-file" && reason == "os:windows" && action == "write_file" {
				if bits, err := fileFixtureMode(step); err == nil && bits == 0640 {
					return ""
				}
			}
			return reason
		}
	}
	return ""
}

func fixtureChain(pkg *model.Package, name string) ([]*model.Fixture, bool) {
	chain, err := FixtureChain(pkg, name)
	return chain, err == nil
}

// FixtureChain returns fixtures in parent-first order. An empty name selects no fixture.
func FixtureChain(pkg *model.Package, name string) ([]*model.Fixture, error) {
	var chain []*model.Fixture
	seen := make(map[string]bool)
	for name != "" {
		f := pkg.Fixtures[name]
		if f == nil || seen[name] {
			return nil, fmt.Errorf("invalid fixture chain at %q", name)
		}
		seen[name] = true
		chain = append(chain, f)
		if f.Extends == nil {
			break
		}
		name = *f.Extends
		if name == "" {
			return nil, errors.New("empty parent fixture")
		}
	}
	slices.Reverse(chain)
	return chain, nil
}
