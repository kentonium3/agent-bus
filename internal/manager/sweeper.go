package manager

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (Ticker) Ticks(ctx context.Context) <-chan time.Time {
	return tickerTicks(ctx, platform.SystemClock{})
}

func tickerTicks(ctx context.Context, clock platform.Clock) <-chan time.Time {
	ticks := make(chan time.Time)
	go func() {
		defer close(ticks)
		ticker := time.NewTicker(SweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				now := clock.Now()
				select {
				case ticks <- now:
				default:
				}
			}
		}
	}()
	return ticks
}

func (s *Sweeper) Run(ctx context.Context) error {
	var ticks <-chan time.Time
	switch s.scheduler.(type) {
	case Ticker, *Ticker:
		ticks = tickerTicks(ctx, s.manager.clock)
	default:
		ticks = s.scheduler.Ticks(ctx)
	}
	var lastError error
	for {
		select {
		case <-ctx.Done():
			return lastError
		case at, ok := <-ticks:
			if !ok {
				return lastError
			}
			if err := s.Sweep(at); err != nil {
				lastError = err
			}
		}
	}
}

func (s *Sweeper) Sweep(upTo time.Time) (err error) {
	var rules []string
	if s.Observe != nil {
		defer func() {
			slices.Sort(rules)
			s.Observe(upTo, slices.Compact(rules), err)
		}()
	}
	for {
		// Applying a deadline can create another deadline within this sweep.
		// Re-read before choosing the next instant to keep them in order.
		var due []core.Due
		err := s.store.View(func(tx *storage.Tx) error {
			var err error
			due, err = s.collectDue(tx, upTo)
			return err
		})
		if err != nil || len(due) == 0 {
			return err
		}
		deadline := due[0].Deadline
		err = s.store.Update(func(tx *storage.Tx) error {
			if s.BeforeWrite != nil {
				if err := s.BeforeWrite(tx); err != nil {
					return err
				}
			}
			if s.Observe != nil {
				tx.OnCommitted(func() { rules = append(rules, tx.Rules()...) })
			}
			tx.SetNow(s.manager.clock.Now())
			defer beginExplicitPublication(tx)()
			return s.applyInstant(tx, deadline, false, due...)
		})
		if err != nil {
			return err
		}
		s.broadcaster.Broadcast()
	}
}

func (s *Sweeper) collectDue(tx *storage.Tx, upTo time.Time) ([]core.Due, error) {
	var due []core.Due
	for _, source := range []RuleSource{s.membership, s.messaging, s.manager} {
		entries, err := source.Due(tx, upTo)
		if err != nil {
			return nil, err
		}
		due = append(due, entries...)
	}
	slices.SortStableFunc(due, core.CompareDue)
	return due, nil
}

func (s *Sweeper) applyInstant(tx *storage.Tx, at time.Time, startup bool, sampled ...core.Due) error {
	due, err := s.collectDue(tx, at)
	if err != nil {
		return err
	}
	for _, entry := range due {
		if !entry.Deadline.Equal(at) || startup && entry.Rule == core.RuleSessionLease {
			continue
		}
		if !startup && entry.Rule == core.RuleHandoverUncertain && !slices.Contains(sampled, entry) {
			continue
		}
		source, err := s.ruleOwner(entry.Owner)
		if err != nil {
			return err
		}
		current, err := source.Due(tx, at)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(current, func(candidate core.Due) bool {
			return candidate.Owner == entry.Owner && candidate.Rule == entry.Rule &&
				candidate.Subject == entry.Subject && candidate.Deadline.Equal(at) && candidate.HandoverEpoch == entry.HandoverEpoch
		}) {
			if err := source.Apply(tx, entry); err != nil {
				return err
			}
		}
	}
	return s.manager.PublishPending(tx, at)
}

func (s *Sweeper) ruleOwner(owner string) (RuleSource, error) {
	switch owner {
	case "membership":
		return s.membership, nil
	case "messaging":
		return s.messaging, nil
	case "manager":
		return s.manager, nil
	default:
		return nil, errors.New("unknown deadline rule owner")
	}
}
