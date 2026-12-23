package wake

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// assertHeldRefusal checks the D92 refusal: nothing on stdout and exactly one
// stderr line naming the code, the conversation and the remedy.
func assertHeldRefusal(t *testing.T, p *testPeer) {
	t.Helper()
	if p.stdout.Len() != 0 {
		t.Fatalf("a refused attach wrote to stdout: %q", p.stdout.String())
	}
	want := "agent-bus: conversation_held: conversation " + conversation +
		" is already held by another live session on this machine; close the duplicate session, or restart the seat\n"
	if got := p.stderr.String(); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

// TestAttachDuplicateMakesNoRequest owns the zero-request half of D92: the
// lock is held by the test itself, so every request the fake bus records
// would have come from the duplicate.
func TestAttachDuplicateMakesNoRequest(t *testing.T) {
	f := startBus(t, true)
	release, err := f.local.HoldConversation(conversation, 0)
	must(t, err)
	defer func() { _ = release() }()
	before := len(f.snapshot())

	start := time.Now()
	duplicate := f.startPeer(t, 10*time.Millisecond) // waits 100ms
	// Offer a handshake: a refused attach must never answer it. The write
	// blocks because nothing reads stdin; cleanup closes the pipe.
	go func() { _, _ = fmt.Fprintln(duplicate.input, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`) }()
	duplicate.finish(2, f)
	assertHeldRefusal(t, duplicate)
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("refused after %v, before the hold wait elapsed", elapsed)
	}
	if after := len(f.snapshot()); after != before {
		t.Fatalf("the refused attach made %d bus requests", after-before)
	}

	// The one-shot channel confirmation does not take the lock.
	runCandidate(t, strings.Repeat("A", 43), notConsumed)
}

// TestAttachWaitsForExitingHolder covers a restart that overlaps the old
// listener: the new attach waits and takes over once the old one exits.
func TestAttachWaitsForExitingHolder(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	first := f.startPeer(t, 200*time.Millisecond)
	first.handshake()
	confirmation(t, first.next())

	waiting := make(chan struct{})
	var once sync.Once
	contended := make(chan error, 1)
	holdConversation = func(local *cli.Local, conv string, wait time.Duration) (func() error, error) {
		// Prove contention before signalling: first still holds, so a
		// zero-wait attempt must refuse.
		_, err := local.HoldConversation(conv, 0)
		contended <- err
		once.Do(func() { close(waiting) })
		return local.HoldConversation(conv, wait)
	}
	t.Cleanup(func() { holdConversation = (*cli.Local).HoldConversation })
	next := f.startPeer(t, 200*time.Millisecond) // waits up to 2s
	select {
	case <-waiting:
		if err := <-contended; codeOf(cli.Reply{}, err) != contract.CodeConversationHeld {
			t.Fatalf("successor's first attempt = %v, want conversation_held while first holds", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the successor never tried to take the hold")
	}
	first.input.Close()
	first.finish(0, f)

	next.handshake()
	confirmation(t, next.next())
	next.input.Close()
	next.finish(0, f)
}
