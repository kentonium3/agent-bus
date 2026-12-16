package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const (
	holdConv  = "00000000-0000-4000-8000-000000000001"
	otherConv = "00000000-0000-4000-8000-000000000002"
)

func holdLocal(t *testing.T) *Local {
	t.Helper()
	root := t.TempDir()
	return &Local{configDir: filepath.Join(root, "config"), stateDir: filepath.Join(root, "state")}
}

func refusalCode(err error) contract.Code {
	var refusal *contract.Refusal
	if errors.As(err, &refusal) {
		return refusal.Code
	}
	return ""
}

func mustHold(t *testing.T, local *Local, conversation string) func() error {
	t.Helper()
	release, err := local.HoldConversation(conversation, 0)
	if err != nil {
		t.Fatalf("hold %s: %v", conversation, err)
	}
	t.Cleanup(func() { _ = release() })
	return release
}

func TestHoldConversation(t *testing.T) {
	t.Run("free conversation is acquired and the state directory created", func(t *testing.T) {
		local := holdLocal(t)
		mustHold(t, local, holdConv)
		if _, err := os.Stat(filepath.Join(local.stateDir, "attach", holdConv+".lock")); err != nil {
			t.Fatalf("lock file: %v", err)
		}
	})

	t.Run("held conversation refuses conversation_held after the wait", func(t *testing.T) {
		local := holdLocal(t)
		mustHold(t, local, holdConv)
		start := time.Now()
		_, err := local.HoldConversation(holdConv, 100*time.Millisecond)
		if code := refusalCode(err); code != contract.CodeConversationHeld {
			t.Fatalf("code = %q (err %v), want conversation_held", code, err)
		}
		if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
			t.Fatalf("refused after %v, before the wait elapsed", elapsed)
		}
	})

	t.Run("a holder that releases during the wait hands the conversation over", func(t *testing.T) {
		local := holdLocal(t)
		release, err := local.HoldConversation(holdConv, 0)
		if err != nil {
			t.Fatal(err)
		}
		time.AfterFunc(100*time.Millisecond, func() { _ = release() })
		start := time.Now()
		second, err := local.HoldConversation(holdConv, 5*time.Second)
		if err != nil {
			t.Fatalf("waiting hold: %v", err)
		}
		_ = second()
		if elapsed := time.Since(start); elapsed >= 5*time.Second {
			t.Fatalf("acquired only after %v", elapsed)
		}
	})

	t.Run("another conversation is independent", func(t *testing.T) {
		local := holdLocal(t)
		mustHold(t, local, holdConv)
		mustHold(t, local, otherConv)
	})

	t.Run("the hold survives garbage collection while release is kept", func(t *testing.T) {
		local := holdLocal(t)
		release := mustHold(t, local, holdConv)
		runtime.GC()
		runtime.GC()
		if _, err := local.HoldConversation(holdConv, 50*time.Millisecond); refusalCode(err) != contract.CodeConversationHeld {
			t.Fatalf("after GC: %v, want conversation_held", err)
		}
		runtime.KeepAlive(release)
	})

	t.Run("an invalid conversation reference is refused without creating a file", func(t *testing.T) {
		local := holdLocal(t)
		if _, err := local.HoldConversation("../escape", 0); refusalCode(err) != contract.CodeUnsafeLocation {
			t.Fatalf("err = %v, want unsafe_location", err)
		}
		if _, err := os.Stat(filepath.Join(local.stateDir, "attach")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("attach directory created for an invalid reference: %v", err)
		}
	})

	t.Run("a lock path that is not a regular file is refused", func(t *testing.T) {
		local := holdLocal(t)
		mustHold(t, local, otherConv) // creates the attach directory safely
		if err := os.Mkdir(filepath.Join(local.stateDir, "attach", holdConv+".lock"), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := local.HoldConversation(holdConv, 0); refusalCode(err) != contract.CodeUnsafeLocation {
			t.Fatalf("err = %v, want unsafe_location", err)
		}
	})

	t.Run("a group-writable attach directory is refused", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("mode bits do not express Windows ownership")
		}
		local := holdLocal(t)
		mustHold(t, local, otherConv)
		if err := os.Chmod(filepath.Join(local.stateDir, "attach"), 0o770); err != nil {
			t.Fatal(err)
		}
		if _, err := local.HoldConversation(holdConv, 0); refusalCode(err) != contract.CodeUnsafeLocation {
			t.Fatalf("err = %v, want unsafe_location", err)
		}
	})
}

// TestHoldReleasedWhenHolderDies kills a holding process outright, as a crash
// or reboot would, and checks that the conversation is free again (FR-003).
func TestHoldReleasedWhenHolderDies(t *testing.T) {
	local := holdLocal(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestHoldHelperProcess$", "--", local.stateDir)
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
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	scan := bufio.NewScanner(stdout)
	if !scan.Scan() || scan.Text() != "held" {
		t.Fatalf("child did not take the hold: %q, %v", scan.Text(), scan.Err())
	}
	if _, err := local.HoldConversation(holdConv, 100*time.Millisecond); refusalCode(err) != contract.CodeConversationHeld {
		t.Fatalf("while the child holds: %v, want conversation_held", err)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	waited = true
	release, err := local.HoldConversation(holdConv, 5*time.Second)
	if err != nil {
		t.Fatalf("after the holder died: %v", err)
	}
	_ = release()
}

// TestHoldHelperProcess holds the conversation until it is killed.
func TestHoldHelperProcess(t *testing.T) {
	args := os.Args
	if len(args) < 2 || args[len(args)-2] != "--" {
		t.Skip("helper process for TestHoldReleasedWhenHolderDies")
	}
	local := &Local{stateDir: args[len(args)-1]}
	release, err := local.HoldConversation(holdConv, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}
	fmt.Println("held")
	time.Sleep(time.Minute)
	_ = release()
	os.Exit(4) // reached only if the parent never killed this process
}
