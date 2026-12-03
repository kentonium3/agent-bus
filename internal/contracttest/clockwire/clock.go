// Package clockwire shares logical time and timing barriers between the
// contract runner and a candidate built with the contractclock tag.
package clockwire

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	Env        = "AGENT_BUS_CONTRACT_CLOCK"
	RefreshEnv = "AGENT_BUS_CONTRACT_REFRESH"
	ElapsedEnv = "AGENT_BUS_CONTRACT_ELAPSED"
	PollHeader = "X-Agent-Bus-Contract-Poll"
	Time       = "time"
	Sweep      = "sweep"
	Swept      = "swept"
	Controller = "controller"
)

// Wire is the owner-only timing directory of a single managed vector.
type Wire string

func (w Wire) Mark(name string, at time.Time) error {
	return platform.WriteAtomic(filepath.Join(string(w), name), strconv.AppendInt(nil, at.UnixNano(), 10), 0600)
}

func (w Wire) Read(name string) (time.Time, error) {
	f, err := platform.OpenOwnerOnly(filepath.Join(string(w), name))
	if err != nil {
		return time.Time{}, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 24))
	if err != nil {
		return time.Time{}, err
	}
	nanos, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return time.Time{}, errors.New("invalid contract clock marker")
	}
	return time.Unix(0, nanos).UTC(), nil
}

func (w Wire) Now() time.Time {
	at, err := w.Read(Time)
	if err != nil {
		panic("cannot read contract clock")
	}
	return at
}

func (w Wire) Wait(ctx context.Context, name string, at time.Time) (time.Time, error) {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		got, err := w.Read(name)
		if err == nil && !got.Before(at) {
			return got, nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return time.Time{}, err
		}
		select {
		case <-ctx.Done():
			return time.Time{}, ctx.Err()
		case <-ticker.C:
		}
	}
}
