package cli

import (
	"bytes"
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func (l *Local) updateBearers(mutate func(*bearerStore) error) error {
	return l.withBearersLocked(func(st *bearerStore) (bool, error) { return true, mutate(st) })
}

func TestBearerStoreShape(t *testing.T) {
	conversation, session := "example-conversation", "s-"+strings.Repeat("0", 26)
	fixture := bearerStore{
		SchemaVersion: 1, Origin: "https://bus.example.test", Hat: "example", TrustRootSHA256: strings.Repeat("0", 64),
		Operator: &operatorEntry{Bearer: "example-operator"},
		Base:     &baseEntry{ID: "c-" + strings.Repeat("0", 26), Agent: "a-" + strings.Repeat("0", 26), Bearer: "example-base"},
		Sessions: []sessionEntry{{conversation, "s-" + strings.Repeat("0", 26), "project", "worker", "example-session", ""}},
		Pending: []pendingEntry{{Attempt: "example", Kind: "session", ConversationRef: &conversation, Scope: &JoinScope{Project: "project", Role: "worker"}, Bearer: "example-pending"},
			// Risk: a staged adoption candidate (D122) is refused by the store's own shape, so it is never durable.
			{Attempt: "example2", Kind: "adoption", ConversationRef: &conversation, Scope: &JoinScope{Project: "project", Role: "worker"}, Bearer: "example-adoption", ReplacesSession: &session}},
	}
	assertLocalShape(t, "bearer-store", bearerStoreShape, fixture, map[string][]any{
		"trust_root_sha256": {"abc"}, "origin": {"http://bus.example.test"}, "future": {true},
		"operator": {nil, map[string]any{"bearer": "example"}, map[string]any{"id": nil, "bearer": "example", "extra": true}},
		"pending":  {nil, []any{}, []any{map[string]any{"kind": "bogus"}}},
		"sessions": {nil, []any{}, []any{map[string]any{"conversation_ref": "example"}}},
	})
}

func TestLockFileOwnerOnly(t *testing.T) {
	l := localFixture(t)
	seed := func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
		return nil
	}
	if err := l.updateBearers(seed); err != nil {
		t.Fatal(err)
	}
	lock := l.bearerFile() + ".lock"
	if err := platform.CheckOwnerOnly(lock); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(lock)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("lock mode differs from 0600")
	}
	if err := os.Chmod(lock, 0644); err != nil {
		t.Fatal(err)
	}
	err = l.updateBearers(func(*bearerStore) error {
		t.Fatal("changed a store protected by an unsafe lock")
		return nil
	})
	wantRefusal(t, err, contract.CodeUnsafeLocation, "bearer_store")
	got, err := l.loadBearers()
	if err != nil || got.Hat != "example" {
		t.Fatalf("existing store failed to load: %v", err)
	}
}

func TestAbortedBearerUpdatePreservesFile(t *testing.T) {
	l := localFixture(t)
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	path := l.bearerFile()
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	aborted := errors.New("abort bearer update")
	err = l.updateBearers(func(st *bearerStore) error {
		st.Hat = "changed"
		return aborted
	})
	if !errors.Is(err, aborted) {
		t.Fatalf("bearer update = %v, want %v", err, aborted)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("aborted update changed the persisted bearer store")
	}
}

func TestConcurrentBearerUpdates(t *testing.T) {
	l := localFixture(t)
	errs := make(chan error, 2)
	for _, name := range []string{"first", "second"} {
		go func() {
			errs <- l.updateBearers(func(st *bearerStore) error {
				st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
				st.Sessions = append(st.Sessions, sessionEntry{name, "s-" + strings.Repeat("0", 26), "project", "worker", "example", ""})
				return nil
			})
		}()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	got, err := l.loadBearers()
	if err != nil || len(got.Sessions) != 2 {
		t.Fatalf("lost a bearer update: %v", err)
	}
	first, ok := got.sessionFor("first")
	if !ok {
		t.Fatal("first entry missing")
	}
	stale := first
	stale.Bearer = "stale"
	if got.replaceSessionIf(stale, first) || got.removeSessionIf(stale) {
		t.Fatal("matched a stale entry")
	}
	files, err := os.ReadDir(l.configDir)
	if err != nil || len(files) != 2 {
		t.Fatalf("unexpected files after publication: %v", err)
	}
}
