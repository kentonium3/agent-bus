package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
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
			data, err := platform.ReadOwnerFile(path)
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

// wpClientFiles lists every entry in the client's two folders and under the
// other roots, with its contents. It holds credentials, so compare it and
// never print it.
func wpClientFiles(t *testing.T, l *Local, roots ...string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, root := range append(roots, l.configDir, l.stateDir) {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.Type().IsRegular() {
				files[path] = ""
				return err
			}
			data, err := os.ReadFile(path)
			files[path] = string(data)
			return err
		})
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	}
	return files
}

type wpOutputRefusal struct {
	Code     string
	Attempt  string
	NextStep struct{ Command *string } `json:"next_step"`
	Data     struct {
		Role, Path, Reason string
		Choices            []struct {
			Label    string
			Command  *string
			Approver string
		}
	}
}

// wpIssueReply checks a reply against the frozen identity.issue schema and,
// for a refusal, against the --secret-out refusal that D115 describes.
func wpIssueReply(t *testing.T, raw []byte, path string, labels ...string) wpOutputRefusal {
	t.Helper()
	pkg, findings := load.Load(contractDir)
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli.identity.issue.response:1")
	if err != nil {
		t.Fatal(err)
	}
	var document any
	var reply wpOutputRefusal
	if err := errors.Join(json.Unmarshal(raw, &document), json.Unmarshal(raw, &reply)); err != nil {
		t.Fatal(err)
	}
	// A failure names the check only, never a value from the reply.
	if schema.Validate(document) != nil {
		t.Error("the reply breaks the identity.issue schema")
	}
	if len(labels) == 0 {
		return reply
	}
	data := reply.Data
	for _, check := range []struct {
		name string
		ok   bool
	}{
		{"code", reply.Code == "unsafe_location"}, {"data.role", data.Role == "output_file"},
		{"data.reason", data.Reason == "client_directory"}, {"data.path", data.Path == path},
		{"number of choices", len(data.Choices) == len(labels)},
	} {
		if !check.ok {
			t.Fatalf("the client-folder refusal has the wrong %s", check.name)
		}
	}
	for i, choice := range data.Choices {
		if choice.Label != labels[i] || choice.Command != nil || choice.Approver != "operator" {
			t.Errorf("choice %d has the wrong label, command or approver", i+1)
		}
	}
	return reply
}

var wpIssueArgs = []string{"identity", "issue", "--max-registrations", "1", "--expires-in-seconds", "60", "--secret-out"}

func wpIssued() []byte {
	return wpOK("identity.issue", map[string]any{"registration": map[string]any{
		"id": "r-" + strings.Repeat("3", 26), "max_registrations": 1, "uses": 0,
		"expires_at": "2026-12-31T00:00:00.000Z", "status": "active",
	}})
}

// wpHome sets an empty home folder on every platform and returns it.
func wpHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

// wpPlant writes an owner-only credential store at path.
func wpPlant(t *testing.T, path string) string {
	t.Helper()
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0700), os.WriteFile(path, []byte(`{"planted":true}`), 0600)); err != nil {
		t.Fatal(err)
	}
	return path
}

// Risk: --secret-out names a path inside the client's config or state folder,
// the default profile's folders or the account's seat profiles (D132), and
// the new secret replaces the credentials or records that are kept there.
func TestIssueRefusesClientFolders(t *testing.T) {
	for _, tc := range []struct {
		name    string
		path    func(t *testing.T, l *Local, outside string) string
		allowed bool
	}{
		{name: "bearer store", path: func(_ *testing.T, l *Local, _ string) string { return l.bearerFile() }},
		{name: "attempt record", path: func(t *testing.T, l *Local, outside string) string {
			// The fake bus loses this reply, which leaves a real record.
			if exit, _, _ := wpMain(t, "", append(wpIssueArgs, filepath.Join(outside, "earlier"))...); exit != 3 {
				t.Fatalf("the earlier issuance returned exit %d", exit)
			}
			return l.attemptFile(wpSingleAttempt(t, l).Ref)
		}},
		{name: "new file in the config folder", path: func(_ *testing.T, l *Local, _ string) string {
			return filepath.Join(l.configDir, "registration")
		}},
		{name: "new file in the state folder", path: func(_ *testing.T, l *Local, _ string) string {
			return filepath.Join(l.stateDir, "registration")
		}},
		{name: "link to a subfolder with a missing part below it", path: func(t *testing.T, l *Local, outside string) string {
			if _, err := l.newReference(); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(outside, "link")
			if err := os.Symlink(filepath.Dir(l.attemptFile("")), link); err != nil {
				t.Skip("this account can't create a symbolic link")
			}
			return filepath.Join(link, "missing", "registration")
		}},
		{name: "link to a file in a client folder", path: func(t *testing.T, l *Local, outside string) string {
			link := filepath.Join(outside, "link")
			if err := os.Symlink(l.bearerFile(), link); err != nil {
				t.Skip("this account can't create a symbolic link")
			}
			return link
		}},
		{name: "another letter case", path: func(t *testing.T, l *Local, _ string) string {
			upper := filepath.Join(filepath.Dir(l.configDir), strings.ToUpper(filepath.Base(l.configDir)))
			if _, err := os.Stat(upper); err != nil {
				t.Skip("this file system is case-sensitive")
			}
			return filepath.Join(upper, "registration")
		}},
		// Risk: a client folder that doesn't exist yet has no identity to
		// compare, and its configured path reaches its parent through a link.
		{name: "state folder that doesn't exist yet, behind a link", path: func(t *testing.T, _ *Local, outside string) string {
			parent, link := filepath.Join(outside, "parent"), filepath.Join(outside, "link")
			if err := os.Mkdir(parent, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(parent, link); err != nil {
				t.Skip("this account can't create a symbolic link")
			}
			t.Setenv("XDG_STATE_HOME", link)
			return filepath.Join(parent, "agent-bus", "registration")
		}},
		// Risk (agent-bus#284): a seat's launch profile keeps its own bearer
		// store under the account's private terminal folder.
		{name: "seat profile bearer store", path: func(t *testing.T, _ *Local, _ string) string {
			return wpPlant(t, filepath.Join(wpHome(t), ".ab-tmux", "agent-x", "agent-bus", "bearers.json"))
		}},
		{name: "new file under a terminal folder that doesn't exist yet", path: func(t *testing.T, _ *Local, _ string) string {
			return filepath.Join(wpHome(t), ".ab-tmux", "agent-x", "agent-bus", "registration")
		}},
		// Risk: this profile's folders follow XDG_*, which the fixture points
		// elsewhere, and the default profile's folders go unprotected.
		{name: "default profile bearer store", path: func(t *testing.T, _ *Local, _ string) string {
			return wpPlant(t, filepath.Join(wpHome(t), ".config", "agent-bus", "bearers.json"))
		}},
		// Risk: the client takes its default folders from HOME, the operating
		// system reports another home folder, and only that one is protected.
		{name: "default profile under a HOME that isn't the reported home", path: func(t *testing.T, _ *Local, outside string) string {
			previous := userHomeDir
			userHomeDir = func() (string, error) { return filepath.Join(outside, "reported"), nil }
			t.Cleanup(func() { userHomeDir = previous })
			return wpPlant(t, filepath.Join(wpHome(t), ".config", "agent-bus", "bearers.json"))
		}},
		// Risk: HOME is redirected, every home lookup follows it, and the
		// account's real seat profiles and default profile go unprotected.
		{name: "seat profile under the account's home, with HOME elsewhere", path: func(t *testing.T, _ *Local, outside string) string {
			previous := accountHomeDir
			accountHomeDir = func() (string, error) { return filepath.Join(outside, "account"), nil }
			t.Cleanup(func() { accountHomeDir = previous })
			return wpPlant(t, filepath.Join(outside, "account", ".ab-tmux", "agent-x", "agent-bus", "bearers.json"))
		}},
		// Risk: the output names a protected folder itself, a file takes the
		// folder's name and the client can't create the folder later.
		{name: "terminal folder itself", path: func(t *testing.T, _ *Local, _ string) string {
			return filepath.Join(wpHome(t), ".ab-tmux")
		}},
		{name: "terminal folder itself, with a trailing separator", path: func(t *testing.T, _ *Local, _ string) string {
			return filepath.Join(wpHome(t), ".ab-tmux") + string(filepath.Separator)
		}},
		{name: "new file in the default state folder", path: func(t *testing.T, _ *Local, _ string) string {
			return filepath.Join(wpHome(t), ".local", "state", "agent-bus", "registration")
		}},
		// The folder above a client folder stays allowed, as the hosted layout uses it.
		{name: "outside path", allowed: true, path: func(_ *testing.T, l *Local, _ string) string {
			return filepath.Join(filepath.Dir(l.configDir), "registration")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests int
			var hash string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				hash = fieldString(wpBody(t, r), "bearer_sha256")
				if !tc.allowed {
					return 0, nil
				}
				return 201, wpIssued()
			})
			outside := t.TempDir()
			path := tc.path(t, f.local, outside)
			home := os.Getenv("HOME")
			planted, _ := os.ReadFile(path)
			sent, files := requests, wpClientFiles(t, f.local, outside, home)
			exit, raw, _ := wpRun(t, "", append(wpIssueArgs, path)...)
			if tc.allowed {
				data, err := platform.ReadOwnerFile(path)
				if exit != 0 || requests != sent+1 || err != nil || sha256Hex(bytes.TrimSuffix(data, []byte("\n"))) != hash {
					t.Fatalf("an allowed path returned exit %d after %d requests, read error %v", exit, requests-sent, err)
				}
				wpIssueReply(t, raw, path)
				return
			}
			if exit != 2 || requests != sent {
				t.Fatalf("a path in a client folder returned exit %d after %d requests", exit, requests-sent)
			}
			wpIssueReply(t, raw, filepath.Clean(path), "Use a file outside the client's config and state folders and its seat profiles, such as one in your home folder.")
			if !maps.Equal(files, wpClientFiles(t, f.local, outside, home)) {
				t.Error("the refusal created or changed a file")
			}
			if after, _ := os.ReadFile(path); sha256Hex(after) != sha256Hex(planted) {
				t.Error("the refusal changed the named file")
			}
		})
	}
}

// Risk: the home folder can't be found, the default profile and the seat
// profiles can't be located, and the output is accepted unchecked (D132).
func TestIssueRefusesUnknownHome(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" {
		t.Skip("the home folder comes from another variable here")
	}
	var requests int
	wpFake(t, func(*http.Request) (int, []byte) { requests++; return 0, nil })
	path := filepath.Join(t.TempDir(), "registration")
	t.Setenv("HOME", "")
	exit, raw, _ := wpRun(t, "", append(wpIssueArgs, path)...)
	reply := wpIssueReply(t, raw, path)
	if _, err := os.Lstat(path); exit != 2 || requests != 0 || reply.Code != "unsafe_location" ||
		reply.Data.Role != "output_file" || reply.Data.Reason != "" || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("an unknown home folder returned exit %d after %d requests", exit, requests)
	}
}

// Risk: a caller whose environment gives the client a home but leaves the
// operating system none to report (Windows with HOME and no USERPROFILE, as
// the vector fixtures run) is refused although the client's folders are known.
func TestIssueWithoutReportedHome(t *testing.T) {
	var requests int
	wpFake(t, func(*http.Request) (int, []byte) { requests++; return 201, wpIssued() })
	previousHome, previousAccount := userHomeDir, accountHomeDir
	account := t.TempDir()
	userHomeDir = func() (string, error) { return "", errors.New("no reported home") }
	accountHomeDir = func() (string, error) { return account, nil }
	t.Cleanup(func() { userHomeDir, accountHomeDir = previousHome, previousAccount })
	path := filepath.Join(t.TempDir(), "registration")
	exit, raw, _ := wpRun(t, "", append(wpIssueArgs, path)...)
	if _, err := platform.ReadOwnerFile(path); exit != 0 || requests != 1 || err != nil {
		t.Fatalf("a missing reported home returned exit %d after %d requests, read error %v", exit, requests, err)
	}
	wpIssueReply(t, raw, path)
	// The client's and the account's folders are still refused.
	for _, home := range []string{os.Getenv("HOME"), account} {
		exit, _, _ = wpRun(t, "", append(wpIssueArgs, filepath.Join(home, ".ab-tmux", "bearers.json"))...)
		if exit != 2 || requests != 1 {
			t.Fatalf("a terminal folder returned exit %d after %d requests", exit, requests)
		}
	}
	// With the account's home unknown too, nothing stands in for the
	// reported one, so the output is refused before any send.
	accountHomeDir = func() (string, error) { return "", errors.New("no account entry") }
	path = filepath.Join(t.TempDir(), "registration")
	exit, raw, _ = wpRun(t, "", append(wpIssueArgs, path)...)
	reply := wpIssueReply(t, raw, path)
	if _, err := os.Lstat(path); exit != 2 || requests != 1 || reply.Code != "unsafe_location" ||
		reply.Data.Role != "output_file" || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("no reported or account home returned exit %d after %d requests", exit, requests)
	}
}

// Risk: the folder of --secret-out becomes a link into a client folder after
// the attempt is recorded, and the save or the recovery follows the link.
func TestIssueRecoveryRefusesClientFolder(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target func(t *testing.T, l *Local, home string) string
	}{
		{"client config folder", func(_ *testing.T, l *Local, _ string) string { return l.configDir }},
		{"terminal folder", func(t *testing.T, _ *Local, home string) string {
			return filepath.Dir(wpPlant(t, filepath.Join(home, ".ab-tmux", "bearers.json")))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) { wpIssueRecoveryRefused(t, tc.target) })
	}
}

func wpIssueRecoveryRefused(t *testing.T, linkTarget func(t *testing.T, l *Local, home string) string) {
	dir := filepath.Join(t.TempDir(), "out")
	var requests int
	var target string
	f := wpFake(t, func(*http.Request) (int, []byte) {
		requests++
		if err := errors.Join(os.Remove(dir), os.Symlink(target, dir)); err != nil {
			t.Error(err)
		}
		return 201, wpIssued()
	})
	local := f.local
	target = linkTarget(t, local, wpHome(t))
	if err := os.Symlink(target, filepath.Join(t.TempDir(), "probe")); err != nil {
		t.Skip("this account can't create a symbolic link")
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "registration")
	// The bus accepts the issuance, and the check before the save refuses.
	exit, raw, _ := wpRun(t, "", append(wpIssueArgs, path)...)
	if exit != 3 || !bytes.Contains(raw, []byte(`"code":"outcome_unknown"`)) {
		t.Fatalf("the first run returned exit %d, want outcome_unknown with the attempt kept", exit)
	}
	a := wpAttempt(t, local, raw)
	st, err := local.loadBearers()
	if err != nil || st.pending(a.Ref) == nil {
		t.Fatal("the first run lost its pending secret")
	}
	secret := st.pending(a.Ref).Bearer
	record, err := os.ReadFile(local.attemptFile(a.Ref))
	if err != nil {
		t.Fatal(err)
	}

	exit, raw, stderr := wpRun(t, "", "identity", "issue", "--attempt", a.Ref)
	if exit != 2 || requests != 1 {
		t.Fatalf("the recovery returned exit %d after %d requests", exit, requests-1)
	}
	reply := wpIssueReply(t, raw, path, "Repair the folder link, then run this attempt again.",
		"Discard this attempt, then issue a new secret to a file outside the client's config and state folders and its seat profiles.")
	if command := "agent-bus identity issue --attempt " + a.Ref; reply.Attempt != a.Ref ||
		reply.NextStep.Command == nil || *reply.NextStep.Command != command {
		t.Error("the refusal doesn't carry the attempt and its command")
	}
	wpAssertRedacted(t, raw, stderr, secret, sha256Hex([]byte(secret)))
	kept, err := os.ReadFile(local.attemptFile(a.Ref))
	if _, statErr := os.Lstat(filepath.Join(target, "registration")); err != nil || !bytes.Equal(record, kept) ||
		!errors.Is(statErr, os.ErrNotExist) {
		t.Fatal("the refusal changed the attempt or wrote into the protected folder")
	}

	exit, _, _ = wpRun(t, "", "identity", "issue", "--attempt", a.Ref, "--discard")
	if _, err := os.Lstat(local.attemptFile(a.Ref)); exit != 0 || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the discard returned exit %d", exit)
	}
}

// Risk, on Windows only: the attempts folder is missing, its flush does
// nothing there, and a sweep drops the only copy of a pending secret.
func TestSweepKeepsEntryWhileAttemptsFolderIsMissing(t *testing.T) {
	l := localFixture(t)
	tuple := ProvisioningTuple{"https://bus.example.test", "example", strings.Repeat("9", 64)}
	if err := l.withBearersLocked(func(st *bearerStore) (bool, error) {
		st.Origin, st.Hat, st.TrustRootSHA256 = tuple.Origin, tuple.Hat, tuple.TrustRootSHA256
		st.Pending = []pendingEntry{{Attempt: "exampleref", Kind: "base", Bearer: "example-pending"}}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.InstallOperator(tuple, "example-operator"); err != nil {
		t.Fatal(err)
	}
	if st, err := l.loadBearers(); err != nil || st.pending("exampleref") == nil {
		t.Fatalf("the sweep dropped an entry whose attempts folder is missing (load error %v)", err)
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

func TestAdoptJoinCandidateMatchesExactBinding(t *testing.T) {
	dir := t.TempDir()
	l := NewLocal(filepath.Join(dir, "config"), filepath.Join(dir, "state"))
	conversation, other := "conversation", "other"
	a, b := "j-00000000000000000000000001", "j-00000000000000000000000002"
	predecessor := "s-00000000000000000000000001"
	entry := func(attempt string, ref, id, previous *string) pendingEntry {
		return pendingEntry{Attempt: attempt, Kind: "session", ConversationRef: ref,
			Intent: id, ReplacesSession: previous, Bearer: "example-candidate"}
	}
	pending := []pendingEntry{
		entry("other1", &other, &b, nil),
		entry("rejoin1", &conversation, &b, &predecessor),
		entry("older11", &conversation, &a, nil),
		entry("older22", &conversation, &a, nil),
	}
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
		st.Pending = pending
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.newReference(); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(l.attemptFile("older22"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if found, err := l.AdoptJoinCandidate(conversation, b, "", a); found || err != nil {
		t.Fatalf("different conversation or predecessor matched: %t, %v", found, err)
	}
	if found, err := l.AdoptJoinCandidate(conversation, b, predecessor, a); !found || err != nil {
		t.Fatalf("exact continuity candidate missing: %t, %v", found, err)
	}
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Pending = append(st.Pending, entry("newest1", &conversation, &b, nil))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if found, err := l.AdoptJoinCandidate(conversation, b, "", a); !found || err != nil {
		t.Fatalf("exact initial-join candidate missing: %t, %v", found, err)
	}
	st, err := l.loadBearers()
	if err != nil {
		t.Fatal(err)
	}
	if st.pending("older11") != nil || st.pending("older22") == nil || st.pending("newest1") == nil ||
		st.pending("other1") == nil || st.pending("rejoin1") == nil {
		t.Fatal("retirement did not preserve candidates with a different binding or an unresolved attempt")
	}
}

func TestPrepareMenuPollPreservesScopedCandidateOrder(t *testing.T) {
	for _, variant := range []string{"settled", "unresolved"} {
		t.Run(variant, func(t *testing.T) {
			l := localFixture(t)
			t.Setenv("HOME", t.TempDir())
			cfg := configFixture()
			conversation := "example-conversation"
			menu, scoped := "j-"+strings.Repeat("1", 26), "j-"+strings.Repeat("2", 26)
			old := pendingEntry{Attempt: "exampleold", Kind: "session", ConversationRef: &conversation,
				Intent: &menu, Bearer: "example-menu"}
			newer := pendingEntry{Attempt: "examplenewer", Kind: "session", ConversationRef: &conversation,
				Intent: &scoped, Scope: &JoinScope{Project: "example", Role: "worker"}, Bearer: "example-scoped"}
			if err := l.updateBearers(func(st *bearerStore) error {
				st.Origin, st.Hat, st.TrustRootSHA256 = cfg.Origin, cfg.Hat, strings.Repeat("0", 64)
				st.Pending = []pendingEntry{old, newer}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			st, err := l.loadBearers()
			if err != nil {
				t.Fatal(err)
			}
			cmd, _ := commandFor("session.join")
			run := writeRun{client: NewClient(l, nil), cmd: cmd, store: st, attempt: attemptRecord{
				Version: 1, Operation: cmd.operation, Key: "examplepoll12345",
				Created: contract.FormatTime(time.Now()), Scope: attemptScope{Origin: cfg.Origin, Conversation: &conversation},
			}}
			run.attempt.Ref, err = l.newReference()
			if err != nil {
				t.Fatal(err)
			}
			if variant == "unresolved" {
				if err := platform.WriteAtomic(l.attemptFile(old.Attempt), []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			req, err := AttachPollRequest(conversation, menu)
			if err != nil {
				t.Fatal(err)
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(req.Body, &body); err != nil {
				t.Fatal(err)
			}
			if ok, err := run.prepareSecret(writeCommand{Request: req}, cfg, body); err != nil || !ok {
				t.Fatalf("prepare menu poll returned %v, %v", ok, err)
			}
			st, err = l.loadBearers()
			if err != nil {
				t.Fatal(err)
			}
			want := []string{run.attempt.Ref, newer.Attempt}
			if variant == "unresolved" {
				want = append([]string{old.Attempt}, want...)
			}
			var got []string
			for _, p := range st.Pending {
				got = append(got, p.Attempt)
			}
			if !slices.Equal(got, want) {
				t.Fatal("poll preparation moved A behind B or lost an unresolved entry")
			}
			state, err := l.ReadConversation(conversation)
			if err != nil || state.Intent != scoped {
				t.Fatalf("restart selected %q, want B, error %v", state.Intent, err)
			}
		})
	}
}

func TestAttachContinuityVerifiesBeforePromotion(t *testing.T) {
	for _, scenario := range []struct {
		name           string
		replay         bool
		restart        bool
		fallback       bool
		replaceID      bool
		replaceSession bool
	}{
		{name: "joined"},
		{name: "lost_joined_base_recovery", replay: true, fallback: true},
		{name: "fresh_replacement_intent", replaceID: true},
		{name: "retained_replacement_intent", replay: true, replaceID: true},
		{name: "startup_retained_replacement_intent", replay: true, restart: true, replaceID: true},
		{name: "replacement_membership", replaceSession: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			scope := &JoinScope{Project: "project", Role: "worker"}
			policy := map[string]any{"digest": strings.Repeat("a", 64), "policy": map[string]any{
				"schema_version": 1, "project": scope.Project,
				"expiry": core.Expiry{SessionLeaseSeconds: 90, HeartbeatSeconds: 2, RetirementSeconds: 300,
					ObservationIntervalSeconds: 4, HandoverLeaseSeconds: 30, JoinIntentSeconds: 90,
					LaunchJoinSeconds: 90, StallNotBegunSeconds: 180},
				"role": core.RoleEntry{Role: scope.Role, Limit: 2, Capacity: 1, Instructions: "Read the example policy.",
					Grants: []string{"observe"}},
			}}
			const oldBearer = "example-session"
			var keys []string
			var candidate string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				body := wpBody(t, r)
				hash := fieldString(body, "bearer_sha256")
				if len(keys) == 0 {
					candidate = hash
				}
				wantBearer := oldBearer
				if scenario.fallback && len(keys) == 6 {
					wantBearer = "example-base"
				}
				if r.Header.Get("Authorization") != "Bearer "+wantBearer || r.URL.Path != "/v1/session/join" ||
					fieldString(body, "project") != scope.Project || fieldString(body, "role") != scope.Role ||
					!hexDigest.Pattern.MatchString(hash) || hash != candidate {
					t.Error("attach changed the original bearer, scope, or candidate hash")
				}
				keys = append(keys, r.Header.Get("Idempotency-Key"))
				switch len(keys) {
				case 1, 4:
					return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", scope, nil, policy))
				case 2:
					return 0, nil
				case 3:
					return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", scope, nil, policy))
				case 5:
					if scenario.replay {
						return 0, nil
					}
				case 6:
					if scenario.fallback {
						return 401, wpRefused("session.join", contract.CodeUnauthenticated)
					}
				}
				session := wpSessionView(wpSession, "idle")
				if scenario.replaceSession {
					session.ID = "s-" + strings.Repeat("5", 26)
				}
				result := wpJoinResult("joined", scope, &session, nil)
				if scenario.replaceID {
					intent := result["intent"].(core.IntentView)
					intent.ID = "j-" + strings.Repeat("6", 26)
					result["intent"] = intent
				}
				return 200, wpOK("session.join", result)
			})
			wpSetBase(t, f.local, true)
			if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
				st.Sessions[0].Session = wpSession
				return true, nil
			}); err != nil {
				t.Fatal(err)
			}
			c := NewClient(f.local, nil)
			bound, err := c.BindSession(t.Context(), wpConversation, wpSession)
			if err != nil {
				t.Fatal(err)
			}
			if reply, err := c.AttachRejoin(bound, wpConversation); err != nil || reply.Code != contract.CodeOK {
				t.Fatalf("initial waiting attempt returned %s, %v", reply.Code, err)
			}
			pinned := WithAttachIntent(bound, wpIntent)
			replay := func(ctx context.Context, reply Reply, err error) (Reply, error) {
				t.Helper()
				var ref string
				if err != nil || reply.Code != contract.CodeOutcomeUnknown || json.Unmarshal(reply.Attempt, &ref) != nil || ref == "" {
					t.Fatalf("expected a retained attempt, got %s, %v", reply.Code, err)
				}
				return c.ReplayAttempt(ctx, ref)
			}
			reply, err := c.AttachRejoin(pinned, wpConversation)
			if reply, err = replay(pinned, reply, err); err != nil || reply.Code != contract.CodeOK {
				t.Fatalf("waiting replay returned %s, %v", reply.Code, err)
			}
			if reply, err := c.AttachRejoin(pinned, wpConversation); err != nil || reply.Code != contract.CodeOK {
				t.Fatalf("fresh waiting poll returned %s, %v", reply.Code, err)
			}
			reply, err = c.AttachRejoin(pinned, wpConversation)
			if scenario.restart {
				if err != nil || reply.Code != contract.CodeOutcomeUnknown {
					t.Fatalf("lost attempt returned %s, %v", reply.Code, err)
				}
				reply, err = c.AttachRecover(bound, wpConversation)
			} else if scenario.replay {
				reply, err = replay(pinned, reply, err)
			}
			want := contract.CodeOK
			if scenario.replaceID || scenario.replaceSession {
				want = contract.CodeNotMember
			}
			if err != nil || reply.Code != want {
				t.Errorf("final poll returned %s, %v, want %s", reply.Code, err, want)
			}
			wantKeys := 5
			if scenario.replay {
				wantKeys++
			}
			if scenario.fallback {
				wantKeys++
			}
			if len(keys) != wantKeys || slices.Contains(keys, "") || keys[0] == keys[1] ||
				keys[1] != keys[2] || keys[2] == keys[3] || keys[3] == keys[4] ||
				scenario.replay && keys[4] != keys[5] || scenario.fallback && keys[5] != keys[6] {
				t.Fatalf("unexpected key sequence across %d requests", len(keys))
			}
			st, err := f.local.loadBearers()
			got, found := st.sessionFor(wpConversation)
			if err != nil || !found || got.Session != wpSession ||
				want == contract.CodeOK && sha256Hex([]byte(got.Bearer)) != candidate ||
				want != contract.CodeOK && got.Bearer != oldBearer {
				t.Fatal("local promotion did not match the verified result")
			}
		})
	}
}

func TestCancelClearsOnlyTheCancelledCandidate(t *testing.T) {
	// Risk (R2-4): a cancelled join's entries stay and block the next
	// enrolment, or the cancel removes another candidate's entry, another
	// conversation's, or an acknowledgement that has not finished. Risk
	// (review 5): a delayed cancel erases a request made since for another
	// role, or leaves the cancelled join's own request behind.
	l := localFixture(t)
	t.Setenv("HOME", t.TempDir())
	conversation, other := wpConversation, "example-other"
	menu, cancelled, newer := "j-"+strings.Repeat("0", 26), wpIntent, "j-"+strings.Repeat("9", 26)
	entry := func(attempt, bearer string, ref, intent *string) pendingEntry {
		return pendingEntry{Attempt: attempt, Kind: "session", ConversationRef: ref, Intent: intent, Bearer: bearer}
	}
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
		st.Pending = []pendingEntry{
			entry("menu000", "example-first", &conversation, &menu),
			entry("chosen0", "example-first", &conversation, &cancelled),
			{Attempt: "ackkept", Kind: "session", ConversationRef: &conversation, Bearer: "example-first", Scope: &JoinScope{Project: "example-project", Role: "worker"}},
			entry("newer00", "example-second", &conversation, &newer),
			entry("other00", "example-third", &other, &newer),
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// The kept acknowledgement's attempt is unresolved, so no sweep removes it.
	// Made owner-only as the client makes it: on Windows an os.MkdirAll
	// directory inherits its parent's access list and is refused as unsafe.
	if err := createDirectories(filepath.Dir(l.attemptFile("ackkept"))); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(l.attemptFile("ackkept"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, ref := range []string{conversation, other} {
		if err := l.writeEnrollRequest(ref, JoinScope{Role: "lead"}); err != nil {
			t.Fatal(err)
		}
	}
	reply := func(id, state string) Reply {
		return Reply{Data: jsonValue(map[string]any{"intent": map[string]any{"id": id, "state": state, "scope": JoinScope{Project: "example-project", Role: "worker"}}})}
	}
	remaining := func() []string {
		st, err := l.loadBearers()
		if err != nil {
			t.Fatal(err)
		}
		var attempts []string
		for _, p := range st.Pending {
			attempts = append(attempts, p.Attempt)
		}
		return attempts
	}
	cancel := func(r Reply) error {
		st, err := l.loadBearers()
		if err != nil {
			return err
		}
		run := writeRun{client: NewClient(l, nil), attempt: attemptRecord{Ref: "cancel0", Operation: "session.cancel"}, store: st}
		run.attempt.Intent.Body = jsonValue(map[string]string{"intent": cancelled})
		over, _ := joinFacts(r)
		_, err = run.dropCancelledJoin(r, over, "")
		return err
	}
	// Not verified: a result that is not cancelled, or that names another intent.
	for _, r := range []Reply{reply(cancelled, "available"), reply(newer, "cancelled")} {
		if err := cancel(r); err != nil || len(remaining()) != 5 {
			t.Fatal("an unverified cancel result changed the local store")
		}
	}
	// An enrolment asked for lead after the worker join whose cancel is now verified.
	if err := cancel(reply(cancelled, "cancelled")); err != nil {
		t.Fatal(err)
	}
	if got := remaining(); !slices.Equal(got, []string{"menu000", "ackkept", "newer00", "other00"}) {
		t.Fatalf("cancel must drop the cancelled intent's entry only, left %v", got)
	}
	for _, ref := range []string{conversation, other} {
		if got, err := l.readEnrollRequest(ref); err != nil || got != (JoinScope{Role: "lead"}) {
			t.Fatalf("a cancel of a worker join removed the lead request remembered for %s", ref)
		}
	}
	// The request is still the cancelled join's own: the verified cancel removes it.
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Pending = append(st.Pending, entry("chosen0", "example-first", &conversation, &cancelled))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := l.writeEnrollRequest(conversation, JoinScope{Role: "worker"}); err != nil {
		t.Fatal(err)
	}
	if err := cancel(reply(cancelled, "cancelled")); err != nil {
		t.Fatal(err)
	}
	// Its place is taken by a marker with no scope, so a later call that names no role asks.
	if got, marked, err := l.loadEnrollRequest(conversation); err != nil || got != (JoinScope{}) || !marked {
		t.Fatal("a verified cancel must replace its own remembered request with the marker")
	}
	if got, err := l.readEnrollRequest(other); err != nil || got != (JoinScope{Role: "lead"}) {
		t.Fatal("cancel removed another conversation's remembered request")
	}
}

func TestRememberedRequestWaitsForTheBearerStoreLock(t *testing.T) {
	// Risk (review 5b): cancel cleanup has read the remembered request and
	// is about to remove it when an enrolment replaces it; the newer request
	// is deleted. Both must take the bearer-store lock.
	l := localFixture(t)
	t.Setenv("HOME", t.TempDir())
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	held, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 2)
	go func() {
		done <- l.withBearersLocked(func(*bearerStore) (bool, error) {
			close(held)
			<-release
			return false, nil
		})
	}()
	<-held
	saved := make(chan error, 1)
	go func() {
		_, err := l.saveEnrollRequest(wpConversation, JoinScope{}, JoinScope{Role: "lead"}, JoinScope{Role: "lead"})
		saved <- err
	}()
	select {
	case <-saved:
		t.Fatal("the remembered request was replaced while the bearer store was locked")
	case <-time.After(200 * time.Millisecond):
	}
	close(release)
	if err := errors.Join(<-done, <-saved); err != nil {
		t.Fatal(err)
	}
	if got, _, err := l.selectEnrollRequest(wpConversation); err != nil || got != (JoinScope{Role: "lead"}) {
		t.Fatalf("the request was not saved once the lock was free: %v, %v", got, err)
	}
}

// Risk (agent-bus#285): a late reply about an expired join deletes the
// credential that a newer join of the same conversation uses, so the newer
// join can't be acknowledged from this client.
func TestLateExpiredReplyKeepsNewerJoinCredential(t *testing.T) {
	scope := &JoinScope{Project: "project", Role: "worker"}
	newer := "j-" + strings.Repeat("9", 26)
	for _, tc := range []struct {
		name string
		// The newer join's request that has no reply yet when the late reply arrives.
		inFlight string
	}{
		{"after the newer join's reply", ""},
		{"newer join in flight", "join"},
		{"acknowledgement in flight", "acknowledge"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A held request reports its arrival and then waits for its reply.
			type gate struct{ arrived, release chan struct{} }
			gates := map[string]gate{"poll": {make(chan struct{}), make(chan struct{})}}
			if tc.inFlight != "" {
				gates[tc.inFlight] = gate{make(chan struct{}), make(chan struct{})}
			}
			var release sync.Map
			reply := func(name string) {
				release.LoadOrStore(name, true)
				close(gates[name].release)
			}
			defer func() {
				for name, g := range gates {
					if _, done := release.LoadOrStore(name, true); !done {
						close(g.release)
					}
				}
			}()
			hold := func(name string) {
				if g, held := gates[name]; held {
					g.arrived <- struct{}{}
					<-g.release
				}
			}
			joins, hash := 0, ""
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				body := wpBody(t, r)
				if r.URL.Path == "/v1/governance/acknowledge" {
					hold("acknowledge")
					result := wpAckResult(wpSessionView(wpSession, "idle"))
					result["intent"] = core.IntentView{ID: newer, State: "joined"}
					return 200, wpOK("governance.acknowledge", result)
				}
				if body["from_intent"] != nil {
					// The bus read the pinned intent after it expired. This reply is the late one.
					hold("poll")
					return 409, contract.RefusalEnvelope("session.join", contract.Refuse(contract.CodeChoiceRequired).WithData(map[string]any{
						"choices": []any{}, "intent": core.IntentView{ID: wpIntent, State: "expired", Scope: scope}}))
				}
				result := wpJoinResult("awaiting_acknowledgement", scope, nil, nil)
				if joins++; joins == 1 {
					hash = fieldString(body, "bearer_sha256")
					return 200, wpOK("session.join", result)
				}
				if fieldString(body, "bearer_sha256") != hash {
					t.Error("the newer join did not reuse the expired join's credential")
				}
				hold("join")
				result["intent"] = core.IntentView{ID: newer, State: "awaiting_acknowledgement", Scope: scope}
				return 200, wpOK("session.join", result)
			})
			wpSetBase(t, f.local, false)
			// Each request runs as its own client, as separate commands do.
			send := func(name string) chan contract.Code {
				done := make(chan contract.Code, 1)
				go func() {
					c := NewClient(NewLocal(f.local.configDir, f.local.stateDir), nil)
					var reply Reply
					var err error
					switch name {
					case "poll":
						var request Request
						if request, err = AttachPollRequest(wpConversation, wpIntent); err == nil {
							reply, err = c.Call(context.Background(), request)
						}
					case "join":
						reply, err = c.Join(context.Background(), wpConversation, scope)
					case "acknowledge":
						reply, err = c.Acknowledge(context.Background(), wpConversation, newer, "example", nil)
					}
					if err != nil {
						// A local refusal: the request was not sent.
						reply.Code = refusalCode(err)
					}
					done <- reply.Code
				}()
				return done
			}
			codes := map[string]contract.Code{}
			// sendHeld returns when the bus has the request, or with its code if it ended first.
			sendHeld := func(name string) chan contract.Code {
				done := send(name)
				select {
				case <-gates[name].arrived:
				case codes[name] = <-done:
					t.Fatalf("the %s ended before the bus held it: %s", name, codes[name])
				}
				return done
			}

			if code := <-send("join"); code != contract.CodeOK {
				t.Fatalf("the first join returned %s", code)
			}
			poll := sendHeld("poll")
			var waiting chan contract.Code
			if tc.inFlight == "join" {
				waiting = sendHeld("join")
			} else {
				codes["join"] = <-send("join")
			}
			if tc.inFlight == "acknowledge" {
				waiting = sendHeld("acknowledge")
			}
			reply("poll")
			codes["poll"] = <-poll
			if waiting != nil {
				reply(tc.inFlight)
				codes[tc.inFlight] = <-waiting
			}
			if tc.inFlight != "acknowledge" {
				codes["acknowledge"] = <-send("acknowledge")
			}

			st, err := f.local.loadBearers()
			saved, found := st.sessionFor(wpConversation)
			if codes["poll"] != contract.CodeChoiceRequired || codes["join"] != contract.CodeOK || codes["acknowledge"] != contract.CodeOK ||
				err != nil || !found || saved.Session != wpSession || sha256Hex([]byte(saved.Bearer)) != hash {
				t.Fatalf("the newer join was not acknowledged with its credential: poll %s, join %s, acknowledgement %s, session saved %t, load error %v",
					codes["poll"], codes["join"], codes["acknowledge"], found, err)
			}
		})
	}
}

// Risk (agent-bus#285, F4): enrolment can't restart after an expiry. A role
// choice lost its reply, so its entries name only the menu's intent. When the
// chosen intent expires, every run polls the menu's intent again.
func TestEnrollAdvanceRestartsAfterLostChoiceExpires(t *testing.T) {
	scope := &JoinScope{Project: "project", Role: "worker"}
	chosen, restarted := "j-"+strings.Repeat("9", 26), "j-"+strings.Repeat("8", 26)
	requests, polls, hash, reused := 0, 0, "", false
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		body := wpBody(t, r)
		switch requests++; {
		case requests == 1:
			hash = fieldString(body, "bearer_sha256")
			return 200, wpOK("session.join", wpJoinResult("available", nil, nil, nil))
		case requests == 2:
			// The bus creates the chosen intent, and the reply is lost.
			return 0, nil
		case body["from_intent"] != nil:
			polls++
			return 409, contract.RefusalEnvelope("session.join", contract.Refuse(contract.CodeChoiceRequired).WithData(map[string]any{
				"choices": []any{}, "intent": core.IntentView{ID: chosen, State: "expired", Scope: scope}}))
		}
		reused = fieldString(body, "bearer_sha256") == hash
		result := wpJoinResult("awaiting_approval", scope, nil, nil)
		result["intent"] = core.IntentView{ID: restarted, State: "awaiting_approval", Scope: scope}
		return 200, wpOK("session.join", result)
	})
	wpSetBase(t, f.local, false)
	if exit, _, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation); exit != 0 {
		t.Fatalf("menu join returned exit %d", exit)
	}
	if exit, _, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation, "--project", "project", "--role", "worker", "--from-intent", wpIntent); exit != 3 {
		t.Fatalf("the choice was not left uncertain: exit %d", exit)
	}
	advance := func(opts map[string]string) enrollData {
		t.Helper()
		opts["conversation"] = wpConversation
		result, err := NewClient(f.local, nil).EnrollAdvance(t.Context(), opts, nil)
		data, _ := result.Data.(enrollData)
		if err != nil || result.Code != contract.CodeOK {
			t.Fatalf("enroll advance: %s, %v", result.Code, err)
		}
		return data
	}
	const rerun = "agent-bus enroll advance --conversation " + wpConversation + " --project project --role worker"
	if data := advance(map[string]string{}); data.Boundary != "restart" || data.Next == nil || *data.Next != rerun || polls != 1 {
		t.Fatalf("the expired choice did not ask for a restart: boundary %s after %d polls", data.Boundary, polls)
	}
	// The command that the restart returned.
	data := advance(map[string]string{"project": "project", "role": "worker"})
	if data.Boundary != "approval" || data.Intent == nil || data.Intent.ID != restarted || polls != 1 || !reused {
		t.Fatalf("the restart did not start a new join with the kept credential: boundary %s after %d polls, credential reused %t", data.Boundary, polls, reused)
	}
}

// Risk (agent-bus#273, D117): once the join's own pending entry is gone,
// enrolment no longer recognizes the only record that recovers a first join's
// session. A record with a mark of an earlier session stays the operator's (D111).
func TestFirstJoinRecordIsRecognizedWithoutItsJoinEntry(t *testing.T) {
	scope := &JoinScope{Project: "project", Role: "worker"}
	for _, tc := range []struct {
		name   string
		change func(*Local, attemptRecord) error
		replay bool
	}{
		{"the join's entry is gone", func(l *Local, _ attemptRecord) error {
			return l.mutateBearers(func(st *bearerStore) (bool, error) {
				st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool { return p.Intent != nil })
				return true, nil
			})
		}, true},
		{"proof file of an earlier session", func(l *Local, a attemptRecord) error {
			return l.savePredecessor(a.Ref, wpSession)
		}, false},
		{"entry that replaces a session", func(l *Local, _ attemptRecord) error {
			return l.mutateBearers(func(st *bearerStore) (bool, error) {
				for i := range st.Pending {
					if st.Pending[i].Intent != nil {
						st.Pending[i].ReplacesSession = &wpSession
					}
				}
				return true, nil
			})
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			acks := 0
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				switch r.URL.Path {
				case "/v1/wake/status":
					return 200, wpOK("wake.status", map[string]any{"sessions": []any{}})
				case "/v1/governance/acknowledge":
					if acks++; acks == 1 {
						return 0, nil
					}
					return 200, wpOK("governance.acknowledge", wpAckResult(wpSessionView(wpSession, "idle")))
				}
				return 200, wpOK("session.join", wpJoinResult("awaiting_approval", scope, nil, nil))
			})
			previous := readDial
			readDial = writeDial
			t.Cleanup(func() { readDial = previous })
			wpSetBase(t, f.local, false)
			if exit, _, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation, "--project", "project", "--role", "worker"); exit != 0 {
				t.Fatalf("join returned exit %d", exit)
			}
			exit, raw, _ := wpMain(t, "", "governance", "acknowledge", "--conversation", wpConversation, "--intent", wpIntent, "--digest", strings.Repeat("a", 64))
			if exit != 3 {
				t.Fatalf("the acknowledgement was not left uncertain: exit %d", exit)
			}
			if err := tc.change(f.local, wpAttempt(t, f.local, raw)); err != nil {
				t.Fatal(err)
			}
			_, err := NewClient(f.local, nil).EnrollAdvance(t.Context(), map[string]string{"conversation": wpConversation}, nil)
			state, readErr := f.local.ReadConversation(wpConversation)
			if replayed := acks == 2; err != nil || readErr != nil || replayed != tc.replay || (state.Session == wpSession) != tc.replay {
				t.Fatalf("enrolment replayed the record: %t, want %t; session saved: %t; errors %v, %v",
					replayed, tc.replay, state.Session != "", err, readErr)
			}
		})
	}
}
