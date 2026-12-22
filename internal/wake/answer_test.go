package wake

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestAnswerLockDeadline(t *testing.T) {
	local, _, state := startLocal(t)
	handle, err := cli.GenerateSecret()
	must(t, err)
	old, err := cli.GenerateSecret()
	must(t, err)
	must(t, local.WriteNonce(conversation, old))
	unlock, err := platform.Lock(filepath.Join(state, "channel", conversation+".nonce.lock"))
	must(t, err)
	done := make(chan struct{})
	timer := time.AfterFunc(time.Second, func() { _ = unlock(); close(done) })
	defer func() {
		if timer.Stop() {
			_ = unlock()
		} else {
			<-done
		}
	}()
	start := time.Now()
	var stdout, stderr bytes.Buffer
	exit := attachWithTiming([]string{"attach", "--conversation", conversation, "--channel-nonce", handle}, nil, &stdout, &stderr, 200*time.Millisecond, AttachTiming{})
	if exit != notSaved.exit || stdout.Len() != 0 || stderr.String() != notSaved.stderr {
		t.Fatal("incorrect submission result with channel lock held")
	}
	raw, err := platform.ReadOwnerFile(filepath.Join(state, "channel", conversation+".nonce"))
	if err != nil || string(raw) != old+"\n" {
		t.Fatal("an unsaved answer changed the candidate")
	}
	if time.Since(start) > 600*time.Millisecond {
		t.Fatal("channel lock exceeded three scaled seconds")
	}
}

func TestAnswerReceipts(t *testing.T) {
	for _, scenario := range []string{"identical", "governance", "late rejoin", "planted", "publication fails", "replacement"} {
		t.Run(scenario, func(t *testing.T) {
			local, _, state := startLocal(t)
			handle, err := cli.GenerateSecret()
			must(t, err)
			c := channelConfirmation{handle: handle}
			deadline := time.Now().Add(time.Second)
			submit := func() string {
				t.Helper()
				id, err := local.SubmitNonce(conversation, handle, deadline)
				must(t, err)
				if id == "" || id == handle {
					t.Fatal("missing independent submission id")
				}
				return id
			}
			receipt := func(id string, withdraw bool, want string) {
				t.Helper()
				got, err := local.AnswerReceipt(conversation, id, deadline, withdraw)
				must(t, err)
				if got != want {
					t.Fatal("submission received the wrong result")
				}
			}
			compare := func() { t.Helper(); must(t, local.CompareNonce(conversation, c.answer)) }
			base := filepath.Join(state, "channel", conversation)
			id := submit()
			raw, err := platform.ReadOwnerFile(base + ".submission")
			if err != nil || string(raw) != id+"\n" {
				t.Fatal("invalid owner-only submission")
			}
			switch scenario {
			case "identical":
				compare()
				if _, err := os.Stat(base + ".submission"); !os.IsNotExist(err) {
					t.Fatal("listener left the submission behind")
				}
				second := submit()
				if second == id {
					t.Fatal("identical answers shared an id")
				}
				compare()
				raw, err := platform.ReadOwnerFile(base + "." + id + ".receipt")
				if err != nil || string(raw) != "accepted\n" {
					t.Fatal("invalid owner-only receipt")
				}
				receipt(second, false, "already_confirmed")
				receipt(id, true, "accepted")
				receipt(id, false, "")
			case "replacement":
				second := submit()
				receipt(id, true, "")
				compare()
				receipt(second, false, "accepted")
			case "governance":
				must(t, local.WriteNonce(conversation, handle))
				compare()
				receipt(id, true, "")
			case "late rejoin":
				receipt(id, true, "")
				compare()
				receipt(id, false, "")
			case "planted":
				// A stale receipt for a different submission is never a listener input.
				receipt(id, true, "")
				must(t, os.Remove(base+".nonce"))
				must(t, platform.WriteAtomic(base+"."+id+".receipt", []byte("accepted\n"), 0600))
				compare()
				if c.confirmed || c.handle != handle {
					t.Fatal("planted receipt confirmed the channel")
				}
				receipt(id, false, "accepted")
				return
			case "publication fails":
				must(t, os.Mkdir(base+"."+id+".receipt", 0700))
				if err := local.CompareNonce(conversation, c.answer); err == nil {
					t.Fatal("receipt publication failure hidden")
				}
			}
			if !c.confirmed {
				t.Fatal("listener lost the comparison")
			}
		})
	}
}

// The seat must learn a verdict that was read, even if its file stays behind.
func TestAnswerReceiptKeepsOutcomeWhenRemovalFails(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs directory permissions that block removal")
	}
	local, _, state := startLocal(t)
	handle, err := cli.GenerateSecret()
	must(t, err)
	deadline := time.Now().Add(time.Second)
	id, err := local.SubmitNonce(conversation, handle, deadline)
	must(t, err)
	must(t, local.CompareNonce(conversation, func(string) string { return "accepted" }))
	dir := filepath.Join(state, "channel")
	must(t, os.Chmod(dir, 0500))
	defer os.Chmod(dir, 0700)
	if got, err := local.AnswerReceipt(conversation, id, deadline, false); err != nil || got != "accepted" {
		t.Fatalf("outcome = %q, error %v; want accepted", got, err)
	}
}

func TestAnswerFinalLockDeadline(t *testing.T) {
	_, _, state := startLocal(t)
	handle, err := cli.GenerateSecret()
	must(t, err)
	synctest.Test(t, func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		done := make(chan int, 1)
		started := time.Now()
		go func() {
			done <- attachWithTiming([]string{"attach", "--conversation", conversation, "--channel-nonce", handle}, nil, &stdout, &stderr, time.Second, AttachTiming{})
		}()
		synctest.Wait() // writer submitted and is sleeping until its first poll
		base := filepath.Join(state, "channel", conversation)
		if _, err := platform.ReadOwnerFile(base + ".submission"); err != nil {
			t.Fatal("writer did not submit")
		}
		unlock, err := platform.Lock(base + ".nonce.lock")
		must(t, err)
		select {
		case exit := <-done:
			must(t, unlock())
			if exit != notConsumed.exit || stderr.String() != notConsumed.stderr || stdout.Len() != 0 || time.Since(started) < 2*time.Second {
				t.Fatal("incorrect result with final lock held")
			}
		case <-time.After(3 * time.Second):
			must(t, unlock())
			<-done
			t.Fatal("withdrawal waited past the deadline")
		}
	})
}

// A poll can wake after the exact deadline due to scheduling. A negative
// LockWithin timeout would block until another process releases the lock.
func TestAnswerOverdueWithdrawal(t *testing.T) {
	local, _, state := startLocal(t)
	handle, err := cli.GenerateSecret()
	must(t, err)
	id, err := local.SubmitNonce(conversation, handle, time.Now().Add(time.Second))
	must(t, err)
	unlock, err := platform.Lock(filepath.Join(state, "channel", conversation+".nonce.lock"))
	must(t, err)
	done := make(chan bool, 1)
	go func() {
		got, err := local.AnswerReceipt(conversation, id, time.Now().Add(-time.Second), true)
		done <- got == "" && err == nil
	}()
	select {
	case ok := <-done:
		must(t, unlock())
		if !ok {
			t.Fatal("overdue withdrawal returned an incorrect result")
		}
	case <-time.After(500 * time.Millisecond):
		must(t, unlock())
		<-done
		t.Fatal("overdue withdrawal blocked on the channel lock")
	}
}
