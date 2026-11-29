//go:build unix

package run

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

func TestManagedServerLifecycle(t *testing.T) {
	pkgDir := t.TempDir()
	if err := os.CopyFS(pkgDir, os.DirFS("testdata/pkg")); err != nil {
		t.Fatal(err)
	}
	vector, err := os.ReadFile("testdata/lifecycle.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "vectors", "managed.json"), vector, 0600); err != nil {
		t.Fatal(err)
	}
	pkg, findings := load.Load(pkgDir)
	if len(findings) != 0 {
		t.Fatalf("load lifecycle package: %+v", findings)
	}
	requireLoopback(t)
	adoptTestOrphans(t)

	buildRunner := func(t *testing.T, extra ...string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "contract-test")
		args := append([]string{"build", "-o", path}, extra...)
		cmd := exec.Command("go", append(args, "../../../cmd/contract-test")...)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build runner: %v\n%s", err, output)
		}
		return path
	}
	runner := buildRunner(t)

	runAndSignal := func(t *testing.T, binary string, sig syscall.Signal, disabled bool) {
		t.Helper()
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, "run", "--cli", fakeCLI, "--listen-host", "127.0.0.1", "--only", "hold-server", pkgDir)
		var output bytes.Buffer
		cmd.Stdout, cmd.Stderr = &output, &output
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		server := heldProcess(t, tmp, "holding.pid")
		if err := cmd.Process.Signal(sig); err != nil {
			t.Fatal(err)
		}
		err := <-done
		var exit *exec.ExitError
		if sig == syscall.SIGKILL {
			if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != sig {
				t.Fatalf("runner exit after SIGKILL: %v\n%s", err, &output)
			}
		} else {
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				t.Fatalf("runner exit after %s: %v\n%s", sig, err, &output)
			}
			assertNoVectorRoots(t, tmp)
		}
		server.assertStopped(t, disabled, sig == syscall.SIGKILL)
	}
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) { runAndSignal(t, runner, sig, false) })
	}

	for _, disabled := range []bool{false, true} {
		name := "context cancellation"
		if disabled {
			name += " without group shutdown"
		}
		t.Run(name, func(t *testing.T) {
			if disabled {
				disableManagedServerGroup = "1"
				t.Cleanup(func() { disableManagedServerGroup = "" })
			}
			tmp := t.TempDir()
			t.Setenv("TMPDIR", tmp)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan Report, 1)
			go func() {
				done <- Run(ctx, pkg, Options{CLI: fakeCLI, ListenHost: "127.0.0.1", Only: []string{"hold-server-group"}})
			}()
			server := heldProcess(t, tmp, "holding.pid")
			child := heldProcess(t, tmp, "held-child.pid")
			cancel()
			select {
			case report := <-done:
				if report.Failed != 1 {
					t.Fatalf("expected one canceled vector: %+v", report)
				}
			case <-time.After(8 * time.Second):
				t.Fatal("canceled run did not return")
			}
			server.assertStopped(t, false, false)
			child.assertStopped(t, disabled, true)
			assertNoVectorRoots(t, tmp)
		})
	}
	t.Run("runner killed", func(t *testing.T) {
		if runtime.GOOS != "linux" {
			t.Skip("Linux supplies the server parent-death signal")
		}
		runAndSignal(t, runner, syscall.SIGKILL, false)
	})
	t.Run("runner killed without parent-death signaling", func(t *testing.T) {
		if runtime.GOOS != "linux" {
			t.Skip("Linux supplies the server parent-death signal")
		}
		control := buildRunner(t, "-ldflags=-X github.com/kentonium3/agent-bus/internal/contracttest/run.disableManagedServerGroup=1")
		runAndSignal(t, control, syscall.SIGKILL, true)
	})
}

type heldTestProcess struct {
	process *os.Process
	stopped bool
}

func heldProcess(t *testing.T, tmp, marker string) *heldTestProcess {
	t.Helper()
	pattern := filepath.Join(tmp, "contract-test-*", "root", marker)
	for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		files, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 1 {
			data, err := os.ReadFile(files[0])
			pid, parseErr := strconv.Atoi(string(data))
			if err == nil && parseErr == nil && pid > 1 {
				proc, err := os.FindProcess(pid)
				if err != nil {
					t.Fatal(err)
				}
				held := &heldTestProcess{process: proc}
				t.Cleanup(func() { held.cleanup(t) })
				return held
			}
		}
	}
	t.Fatalf("timed out waiting for %s", marker)
	return nil
}

func (p *heldTestProcess) cleanup(t *testing.T) {
	t.Helper()
	defer p.process.Release()
	if p.stopped {
		return
	}
	_ = p.process.Kill()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if _, reaped := reapTestOrphan(t, p.process.Pid); reaped || syscall.Kill(p.process.Pid, 0) == syscall.ESRCH {
			return
		}
	}
	t.Errorf("cleanup could not reap test process %d", p.process.Pid)
}

func (p *heldTestProcess) assertStopped(t *testing.T, disabled, wantKilled bool) {
	t.Helper()
	pid := p.process.Pid
	wait := 3 * time.Second
	if disabled {
		wait = 250 * time.Millisecond
	}
	for deadline := time.Now().Add(wait); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if wantKilled && runtime.GOOS == "linux" {
			if status, reaped := reapTestOrphan(t, pid); reaped {
				p.stopped = true
				if status.Signal() != syscall.SIGKILL {
					t.Errorf("test process %d exited with %v, want SIGKILL", pid, status)
				}
			}
		} else {
			p.stopped = syscall.Kill(pid, 0) == syscall.ESRCH
		}
		if p.stopped {
			if disabled {
				t.Errorf("test control unexpectedly stopped process %d", pid)
			}
			return
		}
	}
	if !disabled {
		t.Errorf("managed process %d survived teardown", pid)
	}
}

func assertNoVectorRoots(t *testing.T, tmp string) {
	t.Helper()
	roots, err := filepath.Glob(filepath.Join(tmp, "contract-test-*"))
	if err != nil || len(roots) != 0 {
		t.Errorf("remaining vector roots: %v (glob error: %v)", roots, err)
	}
}
