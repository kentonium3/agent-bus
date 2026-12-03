package run

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type serverProcess struct {
	child          *exec.Cmd
	done           chan struct{}
	stopped        bool
	stopErr        error
	stdout, stderr lockedBuffer
	logAssertions  []serverLogAssertion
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

func (x *executor) startServerLocked(ctx context.Context) error {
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
	child, err := x.command(context.WithoutCancel(x.ctx), "operator", []string{"controller", "run", "--root", x.vars.storedString("root"), "--json"}, nil)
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
	// Keep stdin open for the server's lifetime.
	stdin, err := child.StdinPipe()
	if err != nil {
		return errors.New("cannot open server stdin")
	}
	if err := startManagedServer(server); err != nil {
		stdin.Close()
		return errors.New("cannot start server")
	}
	x.server = server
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

func (s *serverProcess) wait() {
	_ = s.child.Wait()
	close(s.done)
}

func (s *serverProcess) start() error {
	if err := s.child.Start(); err != nil {
		return err
	}
	go s.wait()
	return nil
}

func gracefulStop(send func() error, kill func(), done <-chan struct{}, grace time.Duration) error {
	select {
	case <-done:
		return nil
	default:
	}
	if send() == nil {
		timer := time.NewTimer(grace)
		defer timer.Stop()
		select {
		case <-done:
			return nil
		case <-timer.C:
		}
	}
	kill()
	return errors.New("server_stop: graceful stop failed; fell back to kill")
}

func (s *serverProcess) killChild() {
	select {
	case <-s.done:
	default:
		_ = s.child.Process.Kill()
		<-s.done
	}
}

func (x *executor) waitReady(ctx context.Context, exited <-chan struct{}) error {
	if _, err := x.client(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		resp, err := x.sendHTTP(ctx, &model.HTTPStep{Method: http.MethodGet, Path: "/v1/health/ready"}, "", false)
		if err == nil && resp.Status == http.StatusOK {
			var envelope struct{ Code string }
			if json.Unmarshal(resp.Body, &envelope) == nil && envelope.Code == "ok" {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return errors.New("server readiness timeout")
		case <-exited:
			return errors.New("server exited before readiness")
		case <-ticker.C:
		}
	}
}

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
		server.stopErr = stopManagedServer(server)
		server.stopped = true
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
