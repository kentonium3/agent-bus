//go:build windows

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// durableSave is one real writer with a valid destination already on disk.
// save changes the contents from before to after. read is a fresh read.
// recover, if set, is the operator's recovery of a save that was refused.
type durableSave struct {
	path          string
	before, after string
	save          func() error
	read          func() (string, error)
	recover       func(*testing.T)
}

var durableSaves = []struct {
	name    string
	fixture func(*testing.T) durableSave
}{
	{"attempt record", attemptRecordSave},
	{"credential store", credentialStoreSave},
	{"issued secret file", issuedSecretSave},
	{"acknowledgement proof", acknowledgementProofSave},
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

// issuedSecretSave saves through a real identity issue. After a save, the
// read reports "before" only if the bus received the request and the pending
// entry still holds the secret that was sent.
func issuedSecretSave(t *testing.T) durableSave {
	t.Helper()
	var hash string
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		// A replay must not replace the hash that the first request sent.
		if sent := fieldString(wpBody(t, r), "bearer_sha256"); hash == "" {
			hash = sent
		}
		return 201, wpOK("identity.issue", map[string]any{"registration": map[string]any{
			"id": wpBase, "max_registrations": 1, "uses": 0, "expires_at": "example", "status": "active",
		}})
	})
	path := filepath.Join(t.TempDir(), "registration")
	const old = "example-registration"
	saving := false
	var refused Reply
	if err := platform.WriteAtomic(path, []byte(old+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return durableSave{
		path: path, before: "before", after: "after",
		save: func() error {
			// Main would register a signal watcher inside a synctest bubble.
			saving = true
			inv, refusal := parseArgs([]string{"identity", "issue", "--max-registrations", "1", "--expires-in-seconds", "60", "--secret-out", path})
			if refusal != nil {
				return refusal
			}
			var stderr bytes.Buffer
			reply, err := inv.call(context.Background(), strings.NewReader(""), &stderr, nil)
			if err == nil && reply.Code != contract.CodeOK {
				refused, err = reply, fmt.Errorf("identity issue returned %s", reply.Code)
			}
			return err
		},
		recover: func(t *testing.T) {
			t.Helper()
			a := wpAttempt(t, f.local, refused.Raw)
			exit, _, _ := wpMain(t, "", "identity", "issue", "--attempt", a.Ref)
			if _, err := os.Lstat(f.local.attemptFile(a.Ref)); refused.Code != contract.CodeOutcomeUnknown || exit != 0 || !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the refused issuance returned %s, and its recovery exit %d, record error %v", refused.Code, exit, err)
			}
		},
		read: func() (string, error) {
			raw, err := platform.ReadOwnerFile(path)
			st, loadErr := f.local.loadBearers()
			if err != nil || loadErr != nil {
				return "", errors.Join(err, loadErr)
			}
			secret := strings.TrimSuffix(string(raw), "\n")
			pending := slices.ContainsFunc(st.Pending, func(p pendingEntry) bool { return sha256Hex([]byte(p.Bearer)) == hash })
			switch {
			case hash != "" && sha256Hex([]byte(secret)) == hash:
				return "after", nil
			case secret == old && (!saving || hash != "" && pending):
				return "before", nil
			}
			return "the issued secret is in neither the file nor the store", nil
		},
	}
}

// acknowledgementProofSave saves through writeRun.retainAcknowledgement, as a
// retried recovery does when its proof is already on disk.
func acknowledgementProofSave(t *testing.T) durableSave {
	t.Helper()
	local := durableLocal(t)
	conversation, stale := wpConversation, "s-"+strings.Repeat("0", 26)
	candidate := pendingEntry{Attempt: "examplejoin", Kind: "session", Intent: &wpIntent, ConversationRef: &conversation,
		Scope: &JoinScope{Project: "project", Role: "worker"}, Bearer: "example-candidate", ReplacesSession: &wpSession}
	if err := local.withBearersLocked(func(st *bearerStore) (bool, error) {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
		st.Sessions = []sessionEntry{{conversation, wpSession, "project", "worker", "example-session", ""}}
		st.Pending = []pendingEntry{candidate}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	ref, err := local.newReference()
	if err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(local.predecessor(ref), []byte(stale), 0600); err != nil {
		t.Fatal(err)
	}
	run := writeRun{client: NewClient(local, nil), bearer: "example-session", attempt: attemptRecord{
		Ref: ref, Scope: attemptScope{Conversation: &conversation},
		Intent: attemptIntent{Body: jsonValue(map[string]string{"intent": wpIntent})},
	}}
	return durableSave{
		path: local.predecessor(ref), before: "before", after: "after",
		save: run.retainAcknowledgement,
		// A failure prints this result, so it never carries the file's contents.
		read: func() (string, error) {
			raw, err := platform.ReadOwnerFile(local.predecessor(ref))
			st, loadErr := local.loadBearers()
			switch {
			case err != nil || loadErr != nil:
				return "", errors.Join(err, loadErr)
			case st.pending(candidate.Attempt) == nil:
				return "the join candidate left the store", nil
			case string(raw) == stale:
				return "before", nil
			case string(raw) == wpSession:
				return "after", nil
			}
			return "the proof holds something else", nil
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
// Risk: the operator can't finish a refused issuance once the reader is gone,
// and the secret that the bus accepted is lost.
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
			start := time.Now()
			if err := s.save(); err == nil {
				t.Error("save succeeded while the destination was open, so it used the fallback")
			}
			if waited := time.Since(start); waited > 3*time.Second {
				t.Errorf("save gave up after %s, want at most 3s", waited)
			}
			s.requireContents(t, s.before)
			if s.recover == nil {
				return
			}
			if err := reader.Close(); err != nil {
				t.Fatal(err)
			}
			s.recover(t)
			s.requireContents(t, s.after)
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
