package run

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/contracttest/fixture"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
)

type serverProcess struct {
	child          *exec.Cmd
	done           chan struct{}
	stopped        bool
	stopErr        error
	stdout, stderr lockedBuffer
	logAssertions  []serverLogAssertion
	record         *controllerRecord
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) snapshot() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return bytes.Clone(b.buf.Bytes())
}

func (x *executor) startServer(ctx context.Context) error {
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	return x.startServerLocked(ctx)
}

// startHistoricalServer runs a pinned secondary binary as the server. It has no
// contract clock, so the vector runs on wall time until that server stops.
func (x *executor) startHistoricalServer(ctx context.Context, selector string) error {
	binary, err := x.selectCLI(selector)
	if err != nil {
		return err
	}
	x.heartbeatMu.Lock()
	running := len(x.heartbeats)
	x.heartbeatMu.Unlock()
	if running != 0 {
		return errors.New("stop every heartbeat before starting a historical server")
	}
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if err := x.historicalRoot(); err != nil {
		return err
	}
	if err := x.startServerBinaryLocked(ctx, binary); err != nil {
		return err
	}
	x.historicalServer.Store(true)
	return nil
}

func (x *executor) startServerLocked(ctx context.Context) error {
	if err := x.prepareSettings(); err != nil {
		return err
	}
	return x.startServerBinaryLocked(ctx, x.cli)
}

func (x *executor) startServerBinaryLocked(ctx context.Context, binary string) error {
	if x.server != nil {
		select {
		case <-x.server.done:
			if err := x.stopServerLocked(); err != nil {
				return err
			}
		default:
			return errors.New("server is already running")
		}
	}
	if _, err := x.client(); err != nil {
		return err
	}
	child, err := x.commandWithBinary(context.WithoutCancel(x.ctx), binary, "operator", []string{"controller", "run", "--root", x.vars.storedString("root"), "--json"}, nil)
	if err != nil {
		return err
	}
	logical := x.clock.wire != "" && child.Path == x.cli
	if logical {
		if err := os.Remove(filepath.Join(string(x.clock.wire), clockwire.Controller)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	server := &serverProcess{child: child, done: make(chan struct{})}
	child.Stdout, child.Stderr = &server.stdout, &server.stderr
	if err := fixture.StartServer(child, server.done, disableManagedServerGroup != ""); err != nil {
		return err
	}
	x.server = server
	x.record.controllerStarted(ctx, x, server, binary == x.cli)
	if err := x.waitReady(ctx, server.done); err != nil {
		return err
	}
	if logical {
		check, cancel := context.WithTimeout(ctx, promiseWait)
		defer cancel()
		if _, err := x.clock.wire.Wait(check, clockwire.Controller, time.Time{}); err != nil {
			return errClockCandidate
		}
	}
	return nil
}

func (x *executor) waitReady(ctx context.Context, exited <-chan struct{}) error {
	client, err := x.client()
	if err != nil {
		return err
	}
	return fixture.WaitReady(ctx, client, origin, exited)
}

// Kept in the runner for its direct-child lifecycle fault control.
var disableManagedServerGroup string
var gracefulStop = fixture.GracefulStop

func (x *executor) stopServer() error {
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	return x.stopServerLocked()
}

func (x *executor) stopServerLocked() error {
	server := x.server
	if server == nil {
		return nil
	}
	if !server.stopped {
		itself := processEnded(server)
		server.stopErr = fixture.StopServer(server.child, server.done)
		server.stopped = true
		x.record.controllerStopped(x, server, itself)
	}
	if server.stopErr != nil {
		return server.stopErr
	}
	log := server.stderr.snapshot()
	for _, assertion := range server.logAssertions {
		if err := matcherError(match.StderrNotContains(log, assertion.needles)); err != nil {
			return fmt.Errorf("%s: %w", assertion.pointer, err)
		}
	}
	return nil
}

func (x *executor) restartServer(ctx context.Context) error {
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if err := x.stopServerLocked(); err != nil {
		return err
	}
	return x.startServerLocked(ctx)
}

type serverLogAssertion struct {
	pointer string
	needles []string
}

func (x *executor) assertServerLog(pointer string, literals, names []string) error {
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	server := x.server
	if server == nil {
		return errors.New("server_log_assert: server has not started")
	}
	needles, err := x.vars.texts(names)
	if err != nil {
		return err
	}
	needles = append(needles, literals...)
	server.logAssertions = append(server.logAssertions, serverLogAssertion{pointer, needles})
	return matcherError(match.StderrNotContains(server.stderr.snapshot(), needles))
}
