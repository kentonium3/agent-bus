package run

import (
	"errors"
	"math"
	"sync"
	"time"
)

type harnessClock struct {
	mu   sync.Mutex
	last time.Time
}

func (c *harnessClock) stamp(offset time.Duration) string {
	c.mu.Lock()
	defer c.mu.Unlock()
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
