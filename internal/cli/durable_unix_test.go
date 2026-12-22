//go:build unix

package cli

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestAttemptDirectoriesSyncNewEntries(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(root, "parent", "state")
	local := NewLocal(root, state)
	var synced []string
	syncAttemptDirectory = func(path string) error {
		synced = append(synced, path)
		return syncDirectory(path)
	}
	t.Cleanup(func() { syncAttemptDirectory = syncDirectory })
	if _, err := local.newReference(); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Dir(state)
	want := []string{parent, root, state, parent, filepath.Join(state, "attempts"), state}
	if len(synced) < len(want) || !slices.Equal(synced[:len(want)], want) {
		t.Fatal("new directory entries were not synced from the ancestor down")
	}
}

func TestAttemptUnlinkSyncsBeforeDroppingSecret(t *testing.T) {
	f := wpFake(t, func(*http.Request) (int, []byte) { return 0, nil })
	wpSetBase(t, f.local, false)
	c := NewClient(f.local, nil)
	reply, err := c.Join(t.Context(), wpConversation, nil)
	if err != nil || reply.Code != contract.CodeOutcomeUnknown {
		t.Fatal("expected a retained attempt")
	}
	a := wpSingleAttempt(t, f.local)
	path := f.local.attemptFile(a.Ref)
	syncAttemptDirectory = func(dir string) error {
		if dir == filepath.Dir(path) {
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Error("directory sync preceded unlink")
			}
			return errors.New("simulated sync failure")
		}
		return syncDirectory(dir)
	}
	t.Cleanup(func() { syncAttemptDirectory = syncDirectory })
	if err := f.local.settle(a.Ref, true, true); err == nil {
		t.Error("settlement succeeded without a durable unlink")
	}
	if err := f.local.mutateBearers(func(*bearerStore) (bool, error) { return true, nil }); err != nil {
		t.Fatal(err)
	}
	st, err := f.local.loadBearers()
	if err != nil || st.pending(a.Ref) == nil {
		t.Fatal("secret was dropped before the unlink was durable")
	}
	syncAttemptDirectory = syncDirectory
	if err := f.local.settle(a.Ref, true, true); err != nil {
		t.Fatal(err)
	}
	st, err = f.local.loadBearers()
	if err != nil || st.pending(a.Ref) != nil {
		t.Fatal("durable unlink did not drop the secret")
	}
}

func init() {
	failAttemptSync = func(t *testing.T) {
		syncAttemptDirectory = func(string) error { return errors.New("injected directory flush failure") }
		t.Cleanup(func() { syncAttemptDirectory = syncDirectory })
	}
}
