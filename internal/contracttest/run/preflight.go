package run

import (
	"encoding/json"
	"slices"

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
	if mode == NoTarget {
		return "no-target", true
	}
	for _, fixture := range chain {
		if reason := reg.pendingSteps(fixture.Steps, mode, goos); reason != "" {
			return reason, true
		}
	}
	reason := reg.pendingSteps(v.Steps, mode, goos)
	return reason, reason != ""
}

func (r *registry) pendingSteps(steps []model.Step, mode Mode, goos string) string {
	for _, step := range steps {
		if reason := r.pendingStep(step, mode, goos); reason != "" {
			return reason
		}
	}
	return ""
}

func (r *registry) pendingStep(step model.Step, mode Mode, goos string) string {
	switch step.Kind {
	case storeKey, storeWriteKey:
		if step.Store != nil || step.StoreWrite != nil {
			return r.reason(step.Kind, step, mode, goos)
		}
	case "cli":
		if step.CLI == nil || len(step.CLI.Signal) == 0 || string(step.CLI.Signal) == "null" {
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
			return r.reason(step.Harness.Action, step, mode, goos)
		}
	}
	return ""
}

func fixtureChain(pkg *model.Package, name string) ([]*model.Fixture, bool) {
	var chain []*model.Fixture
	seen := make(map[string]bool)
	for name != "" {
		f := pkg.Fixtures[name]
		if f == nil || seen[name] {
			return nil, false
		}
		seen[name] = true
		chain = append(chain, f)
		if f.Extends == nil {
			break
		}
		name = *f.Extends
		if name == "" {
			return nil, false
		}
	}
	slices.Reverse(chain)
	return chain, true
}
