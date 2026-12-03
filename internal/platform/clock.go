package platform

import (
	"context"
	"time"
)

func (SystemClock) Now() time.Time { return time.Now() }

// PollClock supplies a timer and scan markers for a managed request.
type PollClock interface {
	Clock
	AfterScan(context.Context) error
	WaitUntil(context.Context, time.Time) <-chan error
	Finished(time.Time) error
}

// PollTiming uses wall time when a request has no managed clock.
type PollTiming struct{ PollClock }

func (p PollTiming) Now() time.Time {
	if p.PollClock != nil {
		return p.PollClock.Now()
	}
	return time.Now()
}

func (p PollTiming) Finished(at time.Time) error {
	if p.PollClock != nil {
		return p.PollClock.Finished(at)
	}
	return nil
}

// PollWait blocks until the timer, a notification, or cancellation.
type PollWait func(changed <-chan struct{}) (expired bool, err error)

func (p PollTiming) Start(ctx context.Context, deadline time.Time) (PollWait, func(), error) {
	var wall <-chan time.Time
	var logical <-chan error
	var stop func()
	if p.PollClock == nil {
		timer := time.NewTimer(time.Until(deadline))
		wall, stop = timer.C, func() { timer.Stop() }
	} else {
		if err := p.AfterScan(ctx); err != nil {
			return nil, nil, err
		}
		timerCtx, cancel := context.WithCancel(ctx)
		logical, stop = p.WaitUntil(timerCtx, deadline), cancel
	}
	return func(changed <-chan struct{}) (bool, error) {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-wall:
			return true, nil
		case err := <-logical:
			return true, err
		case <-changed:
			return false, nil
		}
	}, stop, nil
}
