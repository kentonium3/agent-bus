package migrate

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/kentonium3/agent-bus/internal/storage"
)

// Step applies a pure store transform inside one write transaction.
type Step struct {
	From, To int
	Name     string
	Apply    func(*storage.Tx) error
}

type RegistryError struct{ Detail string }

func (e *RegistryError) Error() string { return "invalid migration registry: " + e.Detail }

type registry struct {
	steps []Step
	err   *RegistryError
}

var production struct {
	sync.RWMutex
	registry
}

// Register adds an adjacent step, normally from a per-format init function.
// Invalid registrations also poison validation if the caller ignores the error.
func Register(step Step) error {
	production.Lock()
	defer production.Unlock()
	return production.add(step)
}

func (r *registry) add(step Step) error {
	switch {
	case step.From < 1 || step.To <= step.From || step.To-step.From != 1:
		r.err = &RegistryError{fmt.Sprintf("step %d to %d is not adjacent", step.From, step.To)}
	case strings.TrimSpace(step.Name) == "" || step.Apply == nil:
		r.err = &RegistryError{fmt.Sprintf("step %d to %d needs a name and transform", step.From, step.To)}
	case slices.ContainsFunc(r.steps, func(s Step) bool { return s.From == step.From }):
		r.err = &RegistryError{fmt.Sprintf("duplicate step from %d", step.From)}
	default:
		r.steps = append(r.steps, step)
		slices.SortFunc(r.steps, func(a, b Step) int { return a.From - b.From })
		return nil
	}
	return r.err
}

// Steps returns the registered steps in format order.
func Steps() []Step { return registered().steps }

func registered() registry {
	production.RLock()
	defer production.RUnlock()
	return registry{append([]Step{}, production.steps...), production.err}
}

// Validate checks the full upgrade chain before controller startup.
func Validate() error { return registered().validate(storage.CurrentFormat) }

func (r registry) validate(current int) error {
	if r.err != nil {
		return r.err
	}
	for i, step := range r.steps {
		if step.From != i+1 {
			return &RegistryError{fmt.Sprintf("missing step from %d", i+1)}
		}
	}
	if len(r.steps) != current-1 {
		return &RegistryError{fmt.Sprintf("chain ends at %d, binary format is %d", len(r.steps)+1, current)}
	}
	return nil
}
