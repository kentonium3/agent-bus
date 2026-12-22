//go:build windows

package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// durableSave is one real writer with a valid destination already on disk.
// save changes the contents from before to after. read is a fresh read.
type durableSave struct {
	path          string
	before, after string
	save          func() error
	read          func() (string, error)
}

var durableSaves = []struct {
	name    string
	fixture func(*testing.T) durableSave
}{
	{"attempt record", attemptRecordSave},
	{"credential store", credentialStoreSave},
}

func durableLocal(t *testing.T) *Local {
	t.Helper()
	root := t.TempDir()
	return NewLocal(filepath.Join(root, "config"), filepath.Join(root, "state"))
}

// attemptRecordSave saves through Client.writeRecord.
func attemptRecordSave(t *testing.T) durableSave {
	t.Helper()
	local := durableLocal(t)
	client := NewClient(local, nil)
	ref, err := local.newReference()
	if err != nil {
		t.Fatal(err)
	}
	cmd, _ := commandFor("message.send")
	run := writeRun{client: client, cmd: cmd, attempt: attemptRecord{
		Version: 1, Ref: ref, Operation: cmd.operation, Key: "example-retry-key-12345",
		Created: contract.FormatTime(time.Now()), Scope: attemptScope{Origin: "https://bus.example.test"},
	}}
	if err := run.recordIntent(map[string]json.RawMessage{"kind": jsonValue("note")}); err != nil {
		t.Fatal(err)
	}
	attempt := run.attempt
	return durableSave{
		path: local.attemptFile(ref), before: "recorded", after: "sent",
		save: func() error { return client.writeRecord(&attempt, "sent") },
		read: func() (string, error) {
			saved, err := local.readAttempt(ref)
			return saved.State, err
		},
	}
}

// credentialStoreSave saves through Local.withBearersLockedThen.
func credentialStoreSave(t *testing.T) durableSave {
	t.Helper()
	local := durableLocal(t)
	write := func(bearer string) error {
		return local.withBearersLocked(func(st *bearerStore) (bool, error) {
			st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
			st.Operator = &operatorEntry{Bearer: bearer}
			return true, nil
		})
	}
	if err := write("example-before"); err != nil {
		t.Fatal(err)
	}
	return durableSave{
		path: local.bearerFile(), before: "example-before", after: "example-after",
		save: func() error { return write("example-after") },
		read: func() (string, error) {
			st, err := local.loadBearers()
			if err != nil || st.Operator == nil {
				return "", err
			}
			return st.Operator.Bearer, nil
		},
	}
}

func (s durableSave) requireContents(t *testing.T, want string) {
	t.Helper()
	if got, err := s.read(); err != nil || got != want {
		t.Fatalf("fresh read = %q, %v; want %q", got, err, want)
	}
}

// A reader that allows delete sharing lets the non-durable fallback replace
// the file. A durable save must fail instead and leave the old contents.
func TestWindowsSaveRefusesOpenDestination(t *testing.T) {
	for _, tc := range durableSaves {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.fixture(t)
			s.requireContents(t, s.before)
			reader, err := platform.OpenOwnerOnly(s.path)
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			if err := s.save(); err == nil {
				t.Error("save succeeded while the destination was open, so it used the fallback")
			}
			s.requireContents(t, s.before)
		})
	}
}

// The save waits on the bubble's clock between tries, so synctest.Wait
// returns only after a try was refused or the save finished.
func TestWindowsSaveWaitsForReader(t *testing.T) {
	for _, tc := range durableSaves {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s := tc.fixture(t)
				s.requireContents(t, s.before)
				reader, err := platform.OpenOwnerOnly(s.path)
				if err != nil {
					t.Fatal(err)
				}
				defer reader.Close()
				result := make(chan error, 1)
				go func() { result <- s.save() }()
				synctest.Wait()
				select {
				case err := <-result:
					t.Fatalf("save finished while the destination was open: %v", err)
				default:
				}
				if err := reader.Close(); err != nil {
					t.Fatal(err)
				}
				if err := <-result; err != nil {
					t.Fatalf("save failed after the reader closed: %v", err)
				}
				s.requireContents(t, s.after)
			})
		})
	}
}
