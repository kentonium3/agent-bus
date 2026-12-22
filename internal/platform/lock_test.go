package platform

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestLockContention(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.lock")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLockHelperProcess$", "--", path)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	t.Cleanup(func() {
		stdin.Close()
		if !waited {
			cmd.Wait()
		}
	})
	scan := bufio.NewScanner(stdout)
	if !scan.Scan() || scan.Text() != "locked" {
		t.Fatalf("child did not acquire lock: %q, %v", scan.Text(), scan.Err())
	}

	started := make(chan struct{})
	acquired := make(chan error, 1)
	go func() {
		close(started)
		unlock, err := Lock(path)
		if err == nil {
			err = unlock()
		}
		acquired <- err
	}()
	<-started
	select {
	case err := <-acquired:
		t.Fatalf("second acquisition returned while child held lock: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	if err := stdin.Close(); err != nil {
		t.Fatal(err)
	}
	err = cmd.Wait()
	waited = true
	if err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-acquired:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("second acquisition did not finish after the child released the lock")
	}
	if err := CheckOwnerOnly(path); err != nil {
		t.Fatal(err)
	}
}

func TestLockHelperProcess(t *testing.T) {
	i := slices.Index(os.Args, "--")
	if i < 0 {
		return
	}
	if i+2 != len(os.Args) {
		t.Fatal("expected the lock path after --")
	}
	unlock, err := Lock(os.Args[i+1])
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := unlock(); err != nil {
			t.Error(err)
		}
	}()
	fmt.Println("locked")
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
}

func TestExistingSharedLockOpensReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.lock")
	initial, err := CreateOwnerOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := initial.WriteString("keep"); err != nil {
		initial.Close()
		t.Fatal(err)
	}
	if err := initial.Close(); err != nil {
		t.Fatal(err)
	}
	shared, err := openLockFile(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer shared.Close()
	raw, err := io.ReadAll(shared)
	if err != nil || string(raw) != "keep" {
		t.Fatalf("existing lock contains %q, error %v", raw, err)
	}
	if _, err := shared.WriteAt([]byte("overwrite"), 0); err == nil {
		t.Fatal("existing shared lock handle permits writes")
	}
}

func TestLockWithinSharedPreservesExistingBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.lock")
	if err := WriteAtomic(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	first, err := LockWithin(path, true, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer first()
	second, err := LockWithin(path, true, 0)
	if err != nil {
		t.Fatalf("second shared acquire with first held: %v", err)
	}
	if err := second(); err != nil {
		t.Fatal(err)
	}
	if err := first(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != "keep" {
		t.Fatalf("existing lock contains %q, error %v", raw, err)
	}
}

// lockedChild starts a process that holds the exclusive lock on path until release is called.
func lockedChild(t *testing.T, path string) (release func()) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLockHelperProcess$", "--", path)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	release = func() {
		t.Helper()
		if waited {
			return
		}
		waited = true
		stdin.Close()
		if err := cmd.Wait(); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(release)
	scan := bufio.NewScanner(stdout)
	if !scan.Scan() || scan.Text() != "locked" {
		t.Fatalf("child did not acquire lock: %q, %v", scan.Text(), scan.Err())
	}
	return release
}

// Risk: a lock that a live process holds reads as free, so a save in progress is reported as needing action.
func TestLockHeldByAnotherProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.lock")
	release := lockedChild(t, path)
	if held, err := LockHeld(path); err != nil || !held {
		t.Fatalf("lock held by a child process: held=%t, %v", held, err)
	}
	release()
	// The child has exited, so the operating system has released its lock.
	if held, err := LockHeld(path); err != nil || held {
		t.Fatalf("lock after the child exited: held=%t, %v", held, err)
	}
}

func TestLockHeldThroughAnotherHandle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.lock")
	unlock, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if held, err := LockHeld(path); err != nil || !held {
		t.Fatalf("lock held through another handle: held=%t, %v", held, err)
	}
	if err := unlock(); err != nil {
		t.Fatal(err)
	}
	if held, err := LockHeld(path); err != nil || held {
		t.Fatalf("released lock: held=%t, %v", held, err)
	}
}

// Risk: the probe keeps its own lock, so the next worker on the attempt can't take it.
func TestLockHeldReleasesFreeLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.lock")
	if err := WriteAtomic(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if held, err := LockHeld(path); err != nil || held {
		t.Fatalf("free lock: held=%t, %v", held, err)
	}
	unlock, err := LockWithin(path, false, 0)
	if err != nil {
		t.Fatalf("exclusive lock straight after the probe: %v", err)
	}
	if err := unlock(); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != "keep" {
		t.Fatalf("probed lock contains %q, error %v", raw, err)
	}
}

// Risk: the probe creates the lock file of a finished attempt, or the directory that holds it.
func TestLockHeldNeverCreatesTheFile(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{filepath.Join(dir, "owner.lock"), filepath.Join(dir, "missing", "owner.lock")} {
		if held, err := LockHeld(path); err != nil || held {
			t.Fatalf("missing lock %s: held=%t, %v", path, held, err)
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("probe of a missing lock left %v, error %v", entries, err)
	}
}

// Risk: a lock file the probe can't trust reads as "not held", and the caller tells the agent to replay.
func TestLockHeldRefusesUnsafeFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := WriteAtomic(target, nil, 0600); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(string) error{
		"directory": func(path string) error { return os.Mkdir(path, 0700) },
		"link":      func(path string) error { return os.Symlink(target, path) },
	}
	if runtime.GOOS != "windows" {
		cases["open to others"] = func(path string) error {
			if err := os.WriteFile(path, nil, 0600); err != nil {
				return err
			}
			return os.Chmod(path, 0644)
		}
	}
	for name, plant := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, "lock-"+name[:4])
			if err := plant(path); err != nil {
				t.Skipf("can't plant the file: %v", err)
			}
			if held, err := LockHeld(path); err == nil {
				t.Fatalf("unsafe lock file gave no error: held=%t", held)
			}
		})
	}
}

// Risk: the lock file is removed while the probe runs, and the probe puts it back.
func TestLockHeldNeverRecreatesRemovedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.lock")
	if err := WriteAtomic(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	removed := 0
	probeOpening = func(opening string) {
		// No handle is open on the file here, so the removal needs no retry on any platform.
		if err := os.Remove(opening); err != nil || opening != path {
			t.Errorf("removing %s before the probe opens it: %v", opening, err)
		}
		removed++
	}
	t.Cleanup(func() { probeOpening = func(string) {} })
	if held, err := LockHeld(path); err != nil || held {
		t.Fatalf("lock removed just before the probe opened it: held=%t, %v", held, err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) || removed != 1 {
		t.Fatalf("the probe put the removed lock file back (removed %d times): %v", removed, err)
	}
}

// Risk: the probe takes the lock exclusively, so two observers each report a worker when there is none.
func TestLockHeldIgnoresSharedHolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.lock")
	unlock, err := LockWithin(path, true, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if held, err := LockHeld(path); err != nil || held {
		t.Fatalf("lock shared through another handle: held=%t, %v", held, err)
	}
}
