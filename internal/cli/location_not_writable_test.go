package cli

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// refusalOf returns the code and data.role of a client refusal.
func refusalOf(t *testing.T, err error) (contract.Code, string) {
	t.Helper()
	refusal, ok := errors.AsType[*contract.Refusal](err)
	if !ok {
		t.Fatalf("not a refusal: %v", err)
	}
	data, _ := refusal.Data.(map[string]string)
	return refusal.Code, data["role"]
}

func skipWithoutUnixModes(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 || os.PathSeparator != '/' {
		t.Skip("needs Unix directory modes and a caller that is not root")
	}
}

func participantLocal(config, state string) *Local {
	l := NewLocal(config, state)
	l.markParticipant("message.send")
	return l
}

func TestLocationNotWritableClassifier(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the mapping is Unix only (D136)")
	}
	call := func(op string, err error) error { return &os.PathError{Op: op, Path: "example-path", Err: err} }
	marked, unmarked := participantLocal("example-config", "example-state"), NewLocal("example-config", "example-state")

	// Risk: a write that Codex's read-only sandbox refuses is still reported as
	// an unsafe location, whose next step is false for it (agent-bus#429).
	for name, err := range map[string]error{
		"open EROFS":   call("open", syscall.EROFS),
		"open EACCES":  call("open", syscall.EACCES),
		"write EPERM":  call("write", syscall.EPERM),
		"rename EROFS": &os.LinkError{Op: "rename", Old: "example-old", New: "example-new", Err: syscall.EROFS},
	} {
		if code, role := refusalOf(t, writeRefusal(marked, "bearer_store", err)); code != contract.CodeLocationNotWritable || role != "bearer_store" {
			t.Errorf("%s: %s role %q", name, code, role)
		}
	}
	if !marked.writeDenied(call("mkdir", syscall.EACCES), "mkdir") {
		t.Error("a denied mkdir is not classified")
	}

	// Risk: an unsafe location is reported as merely not writable (C-004):
	// a failed check, a link, a wrong type, a failed stat, fsync or unlink.
	for name, err := range map[string]error{
		"owner check":  call("check owner-only access", os.ErrPermission),
		"bare errno":   syscall.EACCES,
		"link":         call("open", syscall.ELOOP),
		"directory":    call("open", syscall.EISDIR),
		"stat":         call("stat", syscall.EACCES),
		"lstat":        call("lstat", syscall.EACCES),
		"fsync":        call("sync", syscall.EROFS),
		"unlink":       call("remove", syscall.EACCES),
		"flock":        call("lock", syscall.EACCES),
		"lock timeout": call("lock", platform.ErrLockTimeout),
	} {
		if code, role := refusalOf(t, writeRefusal(marked, "attempts", err)); code != contract.CodeUnsafeLocation || role != "attempts" {
			t.Errorf("%s: %s role %q", name, code, role)
		}
		if marked.writeDenied(err, "mkdir") {
			t.Errorf("%s: classified as a denied mkdir", name)
		}
	}
	// The directory variant sees a stat and the open before an fsync too.
	if marked.writeDenied(call("open", syscall.EACCES), "mkdir") {
		t.Error("an open is classified as a denied mkdir")
	}

	// Risk: a caller that is not a participant command (seat, launcher, status
	// line, hosted, install, an MCP server) starts to report the new code.
	for _, errno := range []syscall.Errno{syscall.EROFS, syscall.EACCES, syscall.EPERM} {
		if code, _ := refusalOf(t, writeRefusal(unmarked, "attempts", call("open", errno))); code != contract.CodeUnsafeLocation {
			t.Errorf("unmarked Local, %v: %s", errno, code)
		}
		if unmarked.writeDenied(call("mkdir", errno), "mkdir") {
			t.Errorf("unmarked Local, %v: a denied mkdir is classified", errno)
		}
	}
}

// Risk: an operation outside D136's twelve marks its Local, or one of the
// twelve does not, so the new code appears on a schema that does not list it.
func TestParticipantMark(t *testing.T) {
	want := strings.Fields("message.send message.reply message.ack message.reconcile work.assign work.begin " +
		"work.defer work.finish work.cancel governance.acknowledge session.join enroll.advance")
	var got []string
	for _, cmd := range commands {
		l := NewLocal("example-config", "example-state")
		if l.markParticipant(cmd.operation); l.participant {
			got = append(got, cmd.operation)
		}
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("marked operations %v, want %v", got, want)
	}
	if l, err := DefaultLocal(); err == nil && l.participant {
		t.Error("DefaultLocal is marked")
	}
}

// Risk: a platform call drops the errno or the call name from its error, so
// the new code can never be returned at a leaf site.
func TestLocationNotWritableFromPlatformCalls(t *testing.T) {
	skipWithoutUnixModes(t)
	dir := filepath.Join(t.TempDir(), "example-refused")
	if err := os.Mkdir(dir, 0500); err != nil {
		t.Fatal(err)
	}
	marked, unmarked := participantLocal(dir, dir), NewLocal(dir, dir)
	_, lockErr := platform.Lock(filepath.Join(dir, "example.lock"))
	_, lockWithinErr := platform.LockWithin(filepath.Join(dir, "example.lock"), false, 0)
	for name, err := range map[string]error{
		"Lock":              lockErr,
		"LockWithin":        lockWithinErr,
		"WriteAtomicStrict": platform.WriteAtomicStrict(filepath.Join(dir, "example.json"), []byte("{}"), 0600),
	} {
		if err == nil {
			t.Fatalf("%s: the write was not refused", name)
		}
		if code, _ := refusalOf(t, writeRefusal(marked, "attempts", err)); code != contract.CodeLocationNotWritable {
			t.Errorf("%s: %s for %v", name, code, err)
		}
		if code, _ := refusalOf(t, writeRefusal(unmarked, "attempts", err)); code != contract.CodeUnsafeLocation {
			t.Errorf("%s, unmarked Local: %s", name, code)
		}
	}
	child := filepath.Join(dir, "example-missing", "example-child")
	if code, role := refusalOf(t, marked.ensureLeafDirectory(child, "attempt-locks", "attempts")); code != contract.CodeLocationNotWritable || role != "attempts" {
		t.Errorf("denied mkdir: %s role %q", code, role)
	}
	if code, role := refusalOf(t, unmarked.ensureLeafDirectory(child, "attempt-locks", "attempts")); code != contract.CodeUnsafeLocation || role != "attempt-locks" {
		t.Errorf("denied mkdir, unmarked Local: %s role %q", code, role)
	}
}

// Risk: the bearer store's refused write is still returned as a bare error
// (exit 1, no code), or a participant's other save errors change.
func TestLocationNotWritableBearerStoreSave(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the mapping is Unix only (D136)")
	}
	previous := saveBearerStore
	t.Cleanup(func() { saveBearerStore = previous })
	change := func(st *bearerStore) (bool, error) {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", sha256Hex([]byte("example-root"))
		return true, nil
	}
	denied := &os.PathError{Op: "open", Path: "example-path", Err: syscall.EROFS}
	other := &os.PathError{Op: "open", Path: "example-path", Err: syscall.ENOSPC}
	dir := t.TempDir()
	for _, tc := range []struct {
		name   string
		marked bool
		err    error
		code   contract.Code // empty: the save error is returned unchanged
	}{
		{"participant, denied", true, denied, contract.CodeLocationNotWritable},
		{"participant, other error", true, other, ""},
		{"not a participant, denied", false, denied, ""},
	} {
		l := NewLocal(filepath.Join(dir, "config"), filepath.Join(dir, "state"))
		l.participant = tc.marked
		saveBearerStore = func(string, []byte, os.FileMode) error { return tc.err }
		err := l.withBearersLocked(change)
		if tc.code == "" {
			if _, refused := errors.AsType[*contract.Refusal](err); refused || !errors.Is(err, tc.err) {
				t.Errorf("%s: %v, want the save error unchanged", tc.name, err)
			}
			continue
		}
		if code, role := refusalOf(t, err); code != tc.code || role != "bearer_store" {
			t.Errorf("%s: %s role %q", tc.name, code, role)
		}
	}
}

// Risk: on a real file system a failed check reaches the classifier, and a
// linked lock file or a client config directory of the wrong mode is
// reported as merely not writable (C-004). The mode-0500 directory cannot be
// written either, and must still be unsafe: its mode fails the owner check.
func TestUnsafeLocationKeptForParticipant(t *testing.T) {
	skipWithoutUnixModes(t)
	noChange := func(*bearerStore) (bool, error) { return false, nil }
	for _, tc := range []struct {
		name, role string
		spoil      func(t *testing.T, l *Local)
	}{
		{"linked lock file", "bearer_store", func(t *testing.T, l *Local) {
			target := filepath.Join(t.TempDir(), "example-target")
			if err := os.WriteFile(target, nil, 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, l.bearerFile()+".lock"); err != nil {
				t.Fatal(err)
			}
		}},
		{"config directory mode 0755", "config", func(t *testing.T, l *Local) {
			if err := os.Chmod(l.configDir, 0755); err != nil {
				t.Fatal(err)
			}
		}},
		{"config directory mode 0500", "config", func(t *testing.T, l *Local) {
			if err := os.Chmod(l.configDir, 0500); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			l := participantLocal(filepath.Join(dir, "config"), filepath.Join(dir, "state"))
			if err := os.Mkdir(l.configDir, 0700); err != nil {
				t.Fatal(err)
			}
			tc.spoil(t, l)
			if code, role := refusalOf(t, l.withBearersLocked(noChange)); code != contract.CodeUnsafeLocation || role != tc.role {
				t.Errorf("%s role %q, want unsafe_location role %q", code, role, tc.role)
			}
		})
	}
}

// refusedStateHome points the client state directory at a missing child of a
// directory that refuses writes, as a read-only sandbox does.
func refusedStateHome(t *testing.T) {
	t.Helper()
	parent := filepath.Join(t.TempDir(), "example-refused")
	if err := os.Mkdir(parent, 0500); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", filepath.Join(parent, "state"))
}

type refusedEnvelope struct {
	Code     contract.Code
	Data     map[string]string
	NextStep struct{ Text string } `json:"next_step"`
}

// The SC-003 check of record: a participant command, with a client config and
// a session, whose state directory cannot be created. No request is sent.
// A directory mode cannot stand in for a read-only sandbox at the bearer
// store: a config directory that is not mode 0700 fails the owner check
// first (TestUnsafeLocationKeptForParticipant). That site is covered by
// TestLocationNotWritableFromPlatformCalls and TestLocationNotWritableBearerStoreSave.
func TestLocationNotWritableCommand(t *testing.T) {
	skipWithoutUnixModes(t)
	fixture := wpFake(t, func(*http.Request) (int, []byte) {
		t.Error("a request was sent")
		return 0, nil
	})
	wpSetBase(t, fixture.local, true)
	refusedStateHome(t)
	run := func(args ...string) refusedEnvelope {
		t.Helper()
		exit, raw, _ := wpRun(t, "example message", args...)
		var env refusedEnvelope
		if err := json.Unmarshal(raw, &env); err != nil || exit != 2 {
			t.Fatalf("exit %d, output %s", exit, raw)
		}
		return env
	}

	// Risk: SC-003: a keyed write inside a read-only sandbox reports
	// unsafe_location, or a next step that is not the catalogue's.
	env := run("message", "send", "--conversation", wpConversation, "--kind", "question", "--to", wpSession, "--body-file", "-")
	if env.Code != contract.CodeLocationNotWritable || len(env.Data) != 1 || env.Data["role"] != "attempts" ||
		env.NextStep.Text != contract.NextStepText(contract.CodeLocationNotWritable) {
		t.Errorf("message send: %+v", env)
	}

	// Risk: a replay prepares the lock directory by another path than a first write, so its
	// denied mkdir reports unsafe_location, role attempt-locks, which the schema excludes
	// (post-merge r1, 5). The handle has the form of an attempt reference, which has no hyphen.
	env = run("message", "send", "--attempt", "example001")
	if env.Code != contract.CodeLocationNotWritable || len(env.Data) != 1 || env.Data["role"] != "attempts" {
		t.Errorf("message send --attempt: %+v", env)
	}

	// Risk: enroll advance is not marked, so the join it makes reports unsafe_location.
	_, err := enrollAdvance(t.Context(), map[string]string{"conversation": "example-other-conversation"}, nil)
	if code, role := refusalOf(t, err); code != contract.CodeLocationNotWritable || role != "attempts" {
		t.Errorf("enroll advance: %s role %q", code, role)
	}

	// Risk: a command outside the twelve changes: the same directory through
	// an unmarked Local must stay unsafe_location.
	env = run("session", "refresh", "--conversation", wpConversation)
	if env.Code != contract.CodeUnsafeLocation || env.Data["role"] != "attempts" {
		t.Errorf("session refresh: %+v", env)
	}
}

// Risk: the new refusal publishes where credentials are kept (NFR-003): a
// store file name, a lock or attempt file name, or a path.
func TestLocationNotWritableTextNamesNoFile(t *testing.T) {
	l := NewLocal("example-config", "example-state")
	names := []string{filepath.Base(l.bearerFile()), "bearers", platform.AttemptLocksDir, platform.AttemptLockSuffix,
		".json", "attempts", "/", `\`, "~"}
	for _, text := range []string{contract.Message(contract.CodeLocationNotWritable), contract.NextStepText(contract.CodeLocationNotWritable)} {
		for _, name := range names {
			if strings.Contains(text, name) {
				t.Errorf("%q names %q", text, name)
			}
		}
	}
}

// Risk: a faulty server echoes the client's own location_not_writable after it
// took a keyed write. The client believes it, settles the attempt, and the
// operator can no longer replay the key to learn the outcome (post-merge r1, 4).
func TestServerLocationNotWritableKeepsTheAttempt(t *testing.T) {
	fixture := wpFake(t, func(*http.Request) (int, []byte) {
		return contract.HTTPStatus(contract.CodeLocationNotWritable, 0), wpRefused("message.send", contract.CodeLocationNotWritable)
	})
	wpSetBase(t, fixture.local, true)
	exit, raw, _ := wpRun(t, "example message", "message", "send", "--conversation", wpConversation, "--kind", "question", "--to", wpSession, "--body-file", "-")
	var env refusedEnvelope
	if err := json.Unmarshal(raw, &env); err != nil || exit != 3 || env.Code != contract.CodeOutcomeUnknown {
		t.Fatalf("exit %d, output %s, want outcome_unknown", exit, raw)
	}
	if a := wpAttempt(t, fixture.local, raw); a.State != "unknown" {
		t.Errorf("the attempt is %q, want it kept as unknown", a.State)
	}
}
