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

func makePointerReleases(t *testing.T) (root, oldTarget, newTarget string) {
	t.Helper()
	root = t.TempDir()
	oldTarget = filepath.Join("releases", "old")
	newTarget = filepath.Join("releases", "new")
	for _, target := range []string{oldTarget, newTarget} {
		if err := os.MkdirAll(filepath.Join(root, target), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return root, oldTarget, newTarget
}

func assertPointer(t *testing.T, root, name, target string) {
	t.Helper()
	want := target
	if runtime.GOOS == "windows" {
		want = filepath.Join(root, target)
	}
	got, err := ReadPointer(filepath.Join(root, name))
	if err != nil || got != want {
		t.Fatalf("ReadPointer(%q) = %q, %v, want %q", name, got, err, want)
	}
	info, err := os.Stat(filepath.Join(root, target))
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := os.Stat(filepath.Join(root, name))
	if err != nil || !os.SameFile(info, resolved) {
		t.Fatalf("pointer resolves to %v, %v, want %v", resolved, err, info)
	}
}

func TestSwapPointerWhileOldExecutableRuns(t *testing.T) {
	root, oldTarget, newTarget := makePointerReleases(t)
	name := "platform-test"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, oldTarget, name), binary, 0700); err != nil {
		t.Fatal(err)
	}
	if err := SwapPointer(root, "current", oldTarget); err != nil {
		t.Fatal(err)
	}
	assertPointer(t, root, "current", oldTarget)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, filepath.Join(root, "current", name), "-test.run=^TestPointerHelperProcess$", "--", "pointer-helper")
	input, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = child.Process.Kill()
		_ = child.Wait()
	}()
	line, err := bufio.NewReader(output).ReadString('\n')
	if err != nil || line != "ready\n" {
		t.Fatalf("child readiness = %q, %v", line, err)
	}
	if err := SwapPointer(root, "current", newTarget); err != nil {
		t.Fatal(err)
	}
	assertPointer(t, root, "current", newTarget)
}

func TestPointerHelperProcess(t *testing.T) {
	if !slices.Contains(os.Args, "pointer-helper") {
		return
	}
	fmt.Fprintln(os.Stdout, "ready")
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveStalePointerTemps(t *testing.T) {
	root, oldTarget, _ := makePointerReleases(t)
	for _, name := range []string{"current", "current.new-stale", "other.new-stale"} {
		if err := SwapPointer(root, name, oldTarget); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "current.new-empty"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := RemoveStalePointerTemps(root, "current"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"current.new-empty", "current.new-stale"} {
		assertPathAbsent(t, filepath.Join(root, name))
	}
	assertPointer(t, root, "current", oldTarget)
	assertPointer(t, root, "other.new-stale", oldTarget)
}

func assertPathAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Lstat(%q) = %v, want not exist", path, err)
	}
}

func TestSwapPointerRejectsPlainDirectory(t *testing.T) {
	root, oldTarget, _ := makePointerReleases(t)
	path := filepath.Join(root, "current")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	var unconfirmed *PublishedUnconfirmed
	if err := SwapPointer(root, "current", oldTarget); err == nil || errors.As(err, &unconfirmed) {
		t.Fatalf("swap over a directory = %v, want a pre-publication error", err)
	}
	if info, err := os.Lstat(path); err != nil || !info.IsDir() {
		t.Fatalf("current = %v, %v, want a plain directory", info, err)
	}
}

func TestPublishDir(t *testing.T) {
	for _, unconfirmed := range []bool{false, true} {
		name := "success"
		if unconfirmed {
			name = "unconfirmed"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			staging, final := filepath.Join(root, "staging"), filepath.Join(root, "release")
			var cause error
			if unconfirmed {
				cause = refuseParentSync(t, root)
			}
			if err := os.MkdirAll(filepath.Join(staging, "nested"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(staging, "nested", "artifact"), []byte("release"), 0600); err != nil {
				t.Fatal(err)
			}
			err := PublishDir(staging, final)
			if cause != nil {
				assertUnconfirmed(t, err, cause)
			} else if err != nil {
				t.Fatal(err)
			}
			assertPathAbsent(t, staging)
			if data, err := os.ReadFile(filepath.Join(final, "nested", "artifact")); err != nil || string(data) != "release" {
				t.Fatalf("published file = %q, %v", data, err)
			}
		})
	}
}

func TestSwapPointerPublishedUnconfirmed(t *testing.T) {
	root, oldTarget, newTarget := makePointerReleases(t)
	if err := SwapPointer(root, "current", oldTarget); err != nil {
		t.Fatal(err)
	}
	cause := refuseParentSync(t, root)
	assertUnconfirmed(t, SwapPointer(root, "current", newTarget), cause)
	assertPointer(t, root, "current", newTarget)
}

func refuseParentSync(t *testing.T, root string) error {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX parent directory sync")
	}
	cause := errors.New("parent sync refused")
	saved := syncPublishedParent
	t.Cleanup(func() { syncPublishedParent = saved })
	syncPublishedParent = func(path string) error {
		if path != root {
			t.Fatalf("synced parent %q, want %q", path, root)
		}
		return cause
	}
	return cause
}

func assertUnconfirmed(t *testing.T, err, cause error) {
	t.Helper()
	var unconfirmed *PublishedUnconfirmed
	if !errors.As(err, &unconfirmed) || !errors.Is(err, cause) {
		t.Fatalf("publish error = %v, want PublishedUnconfirmed wrapping %v", err, cause)
	}
}
