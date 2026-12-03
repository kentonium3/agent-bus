package install

import (
	"context"
	"errors"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (u *applySession) machineUnit(s *machineSuite) suiteUpdate {
	bus, _ := platform.FromContractPath(s.BusRoot) // Validated by the plan and journal.
	return suiteUpdate{u, bus, s.BusRoot, &s.planController}
}

func (u *applySession) quiesceMachine(ctx context.Context) (func() error, error) {
	for i := range u.plan.Suites {
		if s := &u.plan.Suites[i]; s.State == "running" {
			if err := u.machineUnit(s).stopOurController(ctx); err != nil {
				return nil, err
			}
		}
	}
	var locks []*storage.LockedRoot
	unlock := func() error {
		var err error
		for _, lock := range locks {
			err = errors.Join(err, lock.Unlock())
		}
		return err
	}
	for _, s := range u.plan.Suites {
		bus, _ := platform.FromContractPath(s.BusRoot)
		lock, err := storage.LockRootForEvidence(bus)
		if err != nil {
			return nil, u.evidenceUnavailable(errors.Join(err, unlock()))
		}
		locks = append(locks, lock)
		seen, err := lock.Evidence()
		if err != nil {
			return nil, u.evidenceUnavailable(errors.Join(err, unlock()))
		}
		if (suiteStore{seen.Format, seen.Hat, seen.BusOrigin}) != s.Store {
			return nil, errors.Join(&terminalDecision{code: contract.CodeApprovalStale}, unlock())
		}
	}
	return unlock, nil
}
