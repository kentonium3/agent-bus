package run

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type harnessClock struct {
	mu       sync.Mutex
	last     time.Time
	logical  bool
	wallTime func() bool
	at       time.Time
	wire     clockwire.Wire
}

func (c *harnessClock) isLogical() bool {
	return c.logical && (c.wallTime == nil || !c.wallTime())
}

func (c *harnessClock) stamp(offset time.Duration) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.isLogical() {
		return c.at.Add(offset).Format("2006-01-02T15:04:05.000Z")
	}
	base := time.Now().UTC().Truncate(time.Millisecond)
	if !base.After(c.last) {
		base = c.last.Add(time.Millisecond)
	}
	stamp := base.Add(offset).Truncate(time.Millisecond)
	c.last = base
	if stamp.After(base) {
		c.last = stamp
	}
	return stamp.Format("2006-01-02T15:04:05.000Z")
}

func seconds(value float64) (time.Duration, error) {
	nanos := value * float64(time.Second)
	if math.IsNaN(nanos) || nanos >= float64(math.MaxInt64) || nanos < float64(math.MinInt64) {
		return 0, errors.New("invalid duration")
	}
	return time.Duration(nanos), nil
}

func (c *harnessClock) start(dir string) error {
	c.logical = true
	c.wire = clockwire.Wire(dir)
	c.at = time.Now().UTC().Truncate(time.Millisecond)
	if err := platform.CreateOwnerOnlyDir(dir); err != nil {
		return err
	}
	return c.wire.Mark(clockwire.Time, c.at)
}

func (c *harnessClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.isLogical() {
		return time.Now()
	}
	return c.at
}

func (c *harnessClock) move(at time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !at.After(c.at) {
		return nil
	}
	if c.wire != "" {
		if err := c.wire.Mark(clockwire.Time, at); err != nil {
			return fmt.Errorf("publish vector clock: %w", err)
		}
	}
	c.at = at
	return nil
}
