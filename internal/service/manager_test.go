package service

import (
	"context"
	"errors"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	testUnitName = "agent-bus-controller-0123456789ab"
	leakMarker   = "SECRET-MARKER-6b"
)

var managerOSes = []string{"linux", "darwin", "windows"}

type runnerStep struct {
	args []string
	out  string
	code int
}

func fakeManager(t *testing.T, goos string, steps ...runnerStep) Manager {
	t.Helper()
	next := 0
	t.Cleanup(func() {
		if next != len(steps) {
			t.Errorf("runner made %d calls, expected %d", next, len(steps))
		}
	})
	return testManager(t, goos, func(_ context.Context, program string, args, _ []string) ([]byte, int, error) {
		assertManagerProgram(t, goos, program)
		if next >= len(steps) {
			t.Fatal("unexpected manager call")
		}
		step := steps[next]
		next++
		if !slices.Equal(args, step.args) {
			t.Fatalf("unexpected arguments for manager call %d", next)
		}
		return []byte(step.out), step.code, nil
	})
}

func testManager(t *testing.T, goos string, runner Runner) Manager {
	t.Helper()
	if runner == nil {
		t.Fatal("tests require a fake runner")
	}
	m, err := ForOS(goos, runner)
	if err != nil {
		t.Fatal("could not construct fake manager")
	}
	if launch, ok := m.(*launchd); ok {
		launch.home, launch.domain = t.TempDir(), "gui/123"
	}
	return m
}

func assertManagerProgram(t *testing.T, goos, program string) {
	t.Helper()
	var valid bool
	switch goos {
	case "linux":
		valid = path.IsAbs(program) && (program == "/usr/bin/systemctl" || program == "/bin/systemctl")
	case "darwin":
		valid = path.IsAbs(program) && program == "/bin/launchctl"
	case "windows":
		valid = filepath.IsAbs(program) && filepath.Base(program) == "powershell.exe"
	}
	if !valid {
		t.Fatal("invalid manager executable path")
	}
}

func managerUnit(t *testing.T) Unit {
	t.Helper()
	root := t.TempDir()
	return Unit{
		Name: testUnitName, Exe: "/fixture/current/agent-bus",
		BusRoot:     filepath.Join(root, "bus with space"),
		InstallRoot: root, Log: filepath.Join(root, "logs", "controller.log"),
	}
}

func prepareUnitFileParent(t *testing.T, file string) {
	t.Helper()
	dir := filepath.Dir(file)
	if err := os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		t.Fatal(err)
	}
	if err := platform.CreateOwnerOnlyDir(dir); err != nil {
		t.Fatal(err)
	}
}

func taskXMLPath(u Unit) string {
	return filepath.Join(u.InstallRoot, "units", u.Name+".xml")
}

func assertReadback(t *testing.T, m Manager, u Unit) {
	t.Helper()
	exe, args, err := m.Registered(context.Background(), u.Name)
	if err != nil || !SameCommand(exe, args, u.Exe, u.BusRoot) {
		t.Fatal("registered command differs from rendered command")
	}
	if SameCommand(exe, args, u.Exe, u.BusRoot+"-other") {
		t.Fatal("registered command matched a different bus root")
	}
}

func assertManagerRefusal(t *testing.T, err error, code contract.Code, want map[string]string) {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code {
		t.Fatal("unexpected manager refusal")
	}
	if want == nil && refusal.Data == nil {
		return
	}
	if data, ok := refusal.Data.(map[string]string); !ok || !maps.Equal(data, want) {
		t.Fatal("unexpected manager refusal data")
	}
}

func TestManagerUnsupported(t *testing.T) {
	_, err := ForOS("plan9", func(context.Context, string, []string, []string) ([]byte, int, error) {
		t.Fatal("unexpected runner call")
		return nil, 0, nil
	})
	assertManagerRefusal(t, err, contract.CodeUnsupported, nil)
}

func managerOperations(m Manager, u Unit) map[string]func(context.Context) error {
	return map[string]func(context.Context) error{
		"available": m.Available,
		"register": func(ctx context.Context) error {
			_, err := m.Register(ctx, u, []byte("fixture"))
			return err
		},
		"start": func(ctx context.Context) error { return m.Start(ctx, u.Name) },
		"stop":  func(ctx context.Context) error { return m.Stop(ctx, u.Name) },
		"active": func(ctx context.Context) error {
			_, err := m.Active(ctx, u.Name)
			return err
		},
		"registered": func(ctx context.Context) error {
			_, _, err := m.Registered(ctx, u.Name)
			return err
		},
		"remove": func(ctx context.Context) error { return m.Remove(ctx, u.Name, taskXMLPath(u)) },
	}
}

func TestManagerExpiredDeadline(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	for _, goos := range managerOSes {
		t.Run(goos, func(t *testing.T) {
			m := fakeManager(t, goos)
			operations := managerOperations(m, managerUnit(t))
			for _, name := range slices.Sorted(maps.Keys(operations)) {
				if err := operations[name](ctx); !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("%s did not return the expired deadline", name)
				}
			}
		})
	}
}

func TestManagerStalledRunner(t *testing.T) {
	for _, goos := range managerOSes {
		t.Run(goos, func(t *testing.T) {
			var called bool
			m := testManager(t, goos, func(ctx context.Context, program string, _, _ []string) ([]byte, int, error) {
				assertManagerProgram(t, goos, program)
				called = true
				<-ctx.Done()
				return nil, -1, ctx.Err()
			})
			deadline := time.Now().Add(25 * time.Millisecond)
			ctx, cancel := context.WithDeadline(context.Background(), deadline)
			defer cancel()
			err := m.Available(ctx)
			if !called || !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("stalled probe did not receive the invocation deadline")
			}
			if time.Now().After(deadline.Add(100 * time.Millisecond)) {
				t.Fatal("stalled probe exceeded the deadline margin")
			}
		})
	}
}

func TestManagerCallDeadlineCap(t *testing.T) {
	m := testManager(t, "linux", func(ctx context.Context, _ string, _, _ []string) ([]byte, int, error) {
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > 20*time.Second {
			t.Fatal("runner context is missing the 20-second cap")
		}
		return nil, 0, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := m.Available(ctx); err != nil {
		t.Fatal("fake manager probe failed")
	}
}

func TestManagerRedaction(t *testing.T) {
	for _, goos := range managerOSes {
		t.Run(goos, func(t *testing.T) {
			for _, runnerErr := range []error{nil, errors.New(leakMarker)} {
				m := testManager(t, goos, func(_ context.Context, _ string, args, _ []string) ([]byte, int, error) {
					if runnerErr == nil && goos == "darwin" && slices.Equal(args, []string{"print", launchTarget}) {
						// Report a loaded job whose command cannot be verified.
						return []byte("\tstate = not running\n" + leakMarker), 0, nil
					}
					return []byte(leakMarker), 42, runnerErr
				})
				operations := managerOperations(m, managerUnit(t))
				for _, name := range slices.Sorted(maps.Keys(operations)) {
					err := operations[name](context.Background())
					if name == "active" && goos == "darwin" && runnerErr == nil {
						if err != nil {
							t.Fatal("launchd did not report the loaded job")
						}
						continue
					}
					if err == nil || strings.Contains(err.Error(), leakMarker) {
						t.Errorf("%s did not return a redacted error", name)
					}
					var refusal *contract.Refusal
					if errors.As(err, &refusal) {
						data, _ := refusal.Data.(map[string]string)
						for key, value := range data {
							if strings.Contains(key, leakMarker) || strings.Contains(value, leakMarker) {
								t.Errorf("%s exposed the marker in refusal data", name)
							}
						}
						if strings.Contains(string(contract.RefusalEnvelope("controller.start", refusal)), leakMarker) {
							t.Errorf("%s exposed the marker in a refusal envelope", name)
						}
					}
				}
			}
		})
	}
}
