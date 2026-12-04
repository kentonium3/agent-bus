package platform

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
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
