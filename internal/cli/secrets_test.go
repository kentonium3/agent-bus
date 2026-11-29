package cli

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func wpSingleAttempt(t *testing.T, l *Local) attemptRecord {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(l.attemptFile("")))
	if err != nil || len(entries) != 1 {
		t.Fatal("expected exactly one attempt")
	}
	a, err := l.readAttempt(strings.TrimSuffix(entries[0].Name(), ".json"))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func wpBody(t *testing.T, r *http.Request) map[string]json.RawMessage {
	t.Helper()
	var body map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Error(err)
	}
	return body
}

func TestIssueCrashPublications(t *testing.T) {
	for _, stage := range []string{"pending_unrecorded", "pending", "recorded", "sent", "promoted", "settled"} {
		t.Run(stage, func(t *testing.T) {
			var requests int
			var secretHash, key string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				hash := fieldString(wpBody(t, r), "bearer_sha256")
				if requests == 1 {
					secretHash, key = hash, r.Header.Get("Idempotency-Key")
				} else if secretHash != hash || key != r.Header.Get("Idempotency-Key") {
					t.Error("issuance replay changed credential hash or key")
				}
				return 201, wpOK("identity.issue", map[string]any{"registration": map[string]any{
					"id": wpBase, "max_registrations": 1, "uses": 0, "expires_at": "example", "status": "active",
				}})
			})
			path := filepath.Join(t.TempDir(), "registration")
			crashWP12At(t, stage, func() {
				wpMain(t, "", "identity", "issue", "--max-registrations", "1", "--expires-in-seconds", "60", "--secret-out", path)
			})
			restart := NewLocal(f.local.configDir, f.local.stateDir)
			switch stage {
			case "pending_unrecorded":
				if _, err := restart.InstallOperator(ProvisioningTuple{f.config.Origin, f.config.Hat, sha256Hex(f.ca)}, "example-operator"); err != nil {
					t.Fatal(err)
				}
				st, err := restart.loadBearers()
				if err != nil || requests != 0 || len(st.Pending) != 0 {
					t.Fatal("interrupted preparation survived sweep")
				}
				return
			case "settled":
				if _, err := os.Stat(path); err != nil {
					t.Fatal("settled without publishing secret")
				}
			default:
				a := wpSingleAttempt(t, restart)
				reply, err := NewClient(restart, nil).ReplayAttempt(context.Background(), a.Ref)
				if err != nil || reply.Code != contract.CodeOK {
					t.Fatalf("replay failed after %s with code %s, error %v", stage, reply.Code, err)
				}
				wpAssertRedacted(t, reply.Raw, "", key, "example-operator", path)
			}
			data, err := readOwnerFile(path)
			if err != nil || sha256Hex([]byte(strings.TrimSuffix(string(data), "\n"))) != secretHash {
				t.Fatal("wrong or unsafe secret publication")
			}
			st, err := restart.loadBearers()
			entries, listErr := os.ReadDir(filepath.Dir(restart.attemptFile("")))
			if err != nil || listErr != nil || len(entries) != 0 || len(st.Pending) != 0 {
				t.Fatal("settlement left local recovery state")
			}
		})
	}
}

func TestRegisterLostReplyValidatesRetainedFile(t *testing.T) {
	secret := strings.Repeat("R", 43)
	var requests int
	var prospective, key string
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		body := wpBody(t, r)
		if r.Header.Get("Authorization") != "Bearer "+secret || fieldString(body, "machine") != "example" {
			t.Error("registration did not use retained input")
		}
		if requests == 1 {
			prospective, key = fieldString(body, "bearer_sha256"), r.Header.Get("Idempotency-Key")
			return 0, nil
		}
		if prospective != fieldString(body, "bearer_sha256") || key != r.Header.Get("Idempotency-Key") {
			t.Error("registration replay changed wire intent")
		}
		return 201, wpOK("identity.register", map[string]any{
			"agent": core.AgentView{ID: wpAgent, CapabilitiesDeclared: []string{}},
			"base":  map[string]any{"id": wpBase, "audience": map[string]string{"origin": "example", "hat": "example"}},
		})
	})
	path := filepath.Join(t.TempDir(), "registration")
	write := func(content string) {
		t.Helper()
		if err := platform.WriteAtomic(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(secret + "\n")
	exit, raw, stderr := wpMain(t, "", "identity", "register", "--registration-secret-file", path, "--provider", "example", "--model", "example")
	a := wpAttempt(t, f.local, raw)
	if exit != 3 || a.Local.RegistrationDigest == nil || *a.Local.RegistrationDigest != sha256Hex([]byte(secret+"\n")) {
		t.Fatal("first registration did not retain file digest")
	}
	wpAssertRedacted(t, raw, stderr, secret, key, path)
	write(secret)
	exit, raw, stderr = wpMain(t, "", "identity", "register", "--attempt", a.Ref)
	if exit != 2 || requests != 1 || !strings.Contains(string(raw), "credential_missing") {
		t.Fatal("changed file authenticated replay")
	}
	wpAssertRedacted(t, raw, stderr, secret, key, path)
	write(secret + "\n")
	exit, raw, stderr = wpMain(t, "", "identity", "register", "--attempt", a.Ref)
	st, err := f.local.loadBearers()
	if exit != 0 || requests != 2 || err != nil || st.Base == nil ||
		sha256Hex([]byte(st.Base.Bearer)) != prospective || len(st.Pending) != 0 {
		t.Fatal("registration did not promote retained secret")
	}
	wpAssertRedacted(t, raw, stderr, secret, key, st.Base.Bearer, path)
}

func wpAddPending(t *testing.T, l *Local, name string) {
	t.Helper()
	conversation := "conversation-" + name
	if err := l.mutateBearers(func(st *bearerStore) (bool, error) {
		st.Pending = append(st.Pending, pendingEntry{Attempt: name, Kind: "session", Intent: &wpIntent, ConversationRef: &conversation, Bearer: "example-pending"})
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestWP12ConcurrentConversations(t *testing.T) {
	if args := os.Args; len(args) >= 4 && args[len(args)-4] == "wp12-helper" {
		t.Setenv("HOME", t.TempDir())
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		wpAddPending(t, NewLocal(args[len(args)-3], args[len(args)-2]), args[len(args)-1])
		return
	}
	l := localFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := l.InstallOperator(ProvisioningTuple{"https://bus.example.test", "example", strings.Repeat("9", 64)}, "example-operator"); err != nil {
		t.Fatal(err)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := exec.Command(binary, "-test.run=^TestWP12ConcurrentConversations$", "--", "wp12-helper", l.configDir, l.stateDir, "childone")
	child.Stdout, child.Stderr = io.Discard, io.Discard
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for _, name := range []string{"parentone", "parenttwo"} {
		group.Go(func() { wpAddPending(t, NewLocal(l.configDir, l.stateDir), name) })
	}
	group.Wait()
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	st, err := l.loadBearers()
	if err != nil || len(st.Pending) != 3 {
		t.Fatal("a concurrent conversation update was lost")
	}
	for _, want := range []string{"childone", "parentone", "parenttwo"} {
		if !slices.ContainsFunc(st.Pending, func(p pendingEntry) bool { return p.Attempt == want }) {
			t.Error("expected concurrent entry missing")
		}
	}
}
