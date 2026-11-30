package status

import (
	"context"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) Maintain(ctx context.Context, store *storage.Store) error {
	return s.maintain(ctx, store, func(interval time.Duration) (<-chan time.Time, func()) {
		ticker := time.NewTicker(interval)
		return ticker.C, ticker.Stop
	})
}

func (s *Service) maintain(ctx context.Context, store *storage.Store, tick func(time.Duration) (<-chan time.Time, func())) error {
	if ctx.Err() != nil {
		return nil
	}
	beatTicks, stopBeat := tick(s.intervals.Beat)
	defer stopBeat()
	retentionTicks, stopRetention := tick(s.intervals.RetentionFirst)
	defer func() { stopRetention() }()
	first := true

	s.beatOutcome(ComponentAPI, s.deps.Ready())
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case <-beatTicks:
			s.beatReadiness()
		case <-retentionTicks:
			if first {
				first = false
				stopRetention()
				retentionTicks, stopRetention = tick(s.intervals.Retention)
			}
			s.beatOutcome(ComponentMaintenance, s.runRetention(store))
		}
	}
	return nil
}

func (s *Service) beatReadiness() {
	err := s.deps.Ready()
	s.beatOutcome(ComponentAPI, err)
	s.beatOutcome(ComponentMaintenance, err)
}

func (s *Service) beatOutcome(component string, err error) {
	b := Beat{Component: component, At: s.clock.Now(), Interval: s.intervals.Beat, OK: err == nil}
	if err != nil {
		b.Code = string(contract.CodeInternalError)
	}
	s.Beat(b)
}

func (s *Service) runRetention(store *storage.Store) error {
	now := s.clock.Now()
	var passErr error
	for _, rule := range RetentionRules {
		err := store.Update(func(tx *storage.Tx) error {
			tx.SkipEmptyCommit()
			return s.runRetentionRule(tx, rule.Name, now)
		})
		if err != nil {
			passErr = err
		}
	}
	return passErr
}

func (s *Service) runRetentionRule(tx *storage.Tx, rule string, now time.Time) error {
	if err := s.FlushCounters(tx); err != nil {
		return err
	}
	tx.SetNow(now)
	count, err := s.RetainRule(tx, rule, now)
	if err != nil || count == 0 {
		return err
	}
	fields := platform.Fields{Rule: rule, Count: int64(count), Generation: int64(tx.Generation())}
	tx.OnCommitted(func() {
		s.deps.Logger.Log("info", ComponentMaintenance, "retention_run", fields)
		s.deps.Logger.Log("info", ComponentMaintenance, "rule_applied", platform.Fields{Rule: rule})
	})
	return nil
}
