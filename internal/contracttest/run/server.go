package run

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type serverProcess struct {
	child          *exec.Cmd
	done           chan struct{}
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
	server := &serverProcess{child: child, done: make(chan struct{})}
	child.Stdout, child.Stderr = &server.stdout, &server.stderr
	// Keep stdin open for the server's lifetime.
	stdin, err := child.StdinPipe()
	if err != nil {
		return errors.New("cannot open server stdin")
	}
	if err := child.Start(); err != nil {
		stdin.Close()
		return errors.New("cannot start server")
	}
	x.server = server
	go func() {
		_ = child.Wait()
		close(server.done)
	}()
	return x.waitReady(ctx, server.done)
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
	select {
	case <-server.done:
	default:
		if runtime.GOOS == "windows" {
			_ = server.child.Process.Kill()
		} else {
			_ = server.child.Process.Signal(syscall.SIGTERM)
		}
		timer := time.NewTimer(2 * time.Second)
		defer timer.Stop()
		select {
		case <-server.done:
		case <-timer.C:
			_ = server.child.Process.Kill()
			<-server.done
		}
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
