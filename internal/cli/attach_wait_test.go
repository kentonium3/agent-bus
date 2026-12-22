package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	waitRef   = "wait000001"
	waitOther = "wait000002"

	waitFileSchema   = "urn:agent-bus:contract:local.attach-wait:1"
	waitStatusSchema = "urn:agent-bus:contract:cli.wake.status.response:1"

	// Planted secrets (NFR-004). None may reach the wait file or any output.
	waitBearer = "example-planted-bearer-d113"
	waitNonce  = "example-planted-nonce-d113"
	waitProof  = "example-planted-proof-d113"
	waitRetry  = "example-planted-retry-d113"
)

var (
	waitNow      = time.Date(2026, 12, 21, 10, 10, 0, 0, time.UTC)
	waitDeadline = waitNow.Add(20 * time.Minute)
	waitSecrets  = []string{waitBearer, waitNonce, waitProof, waitRetry}
	// waitSecretKinds names each secret in a failure, which never prints the value.
	waitSecretKinds = []string{"bearer", "nonce", "proof", "retry key"}
	waitArgs        = []string{"wake", "status", "--conversation", wpConversation, "--json"}
)

type waitClock struct{ now time.Time }

func (c *waitClock) Now() time.Time { return c.now }

func waitFile() AttachWait {
	return AttachWait{Conversation: wpConversation, Intent: wpIntent, Attempt: waitRef, Deadline: waitDeadline, Waiting: true}
}

func waitPath(l *Local) string {
	return filepath.Join(l.stateDir, "attach", wpConversation+".wait")
}

// waitSchema compiles one published schema from the slice 1 and slice 4a contract packages.
func waitSchema(t *testing.T, id string) *jsonschema.Schema {
	t.Helper()
	if schema := waitSchemas[id]; schema != nil {
		return schema
	}
	compiler := jsonschema.NewCompiler()
	for _, pkg := range []string{"slice-1-contracts", "slice-4a-contracts"} {
		root := filepath.Join("..", "..", "docs", "design", pkg, "schemas")
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".schema.json") {
				return err
			}
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()
			doc, err := jsonschema.UnmarshalJSON(f)
			if err != nil {
				return err
			}
			address, _ := doc.(map[string]any)["$id"].(string)
			return compiler.AddResource(address, doc)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(id)
	if err != nil {
		t.Fatal(err)
	}
	waitSchemas[id] = schema
	return schema
}

var waitSchemas = map[string]*jsonschema.Schema{}

func waitValid(t *testing.T, schema *jsonschema.Schema, raw []byte) {
	t.Helper()
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("not JSON: %v", err)
	}
	if err := schema.Validate(doc); err != nil {
		t.Fatalf("does not match the published schema: %v", err)
	}
}

// P2: the bytes the writer puts on disk match WP01's published schema.
func TestAttachWaitFileMatchesPublishedSchema(t *testing.T) {
	schema := waitSchema(t, waitFileSchema)
	for _, waiting := range []bool{true, false} {
		l := localFixture(t)
		wait := waitFile()
		wait.Waiting = waiting
		// The file holds milliseconds; a finer deadline must still give a valid file.
		wait.Deadline = waitDeadline.Add(1234567 * time.Nanosecond)
		if err := l.WriteAttachWait(wait); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(waitPath(l))
		if err != nil {
			t.Fatalf("the writer put no file at attach/<C>.wait: %v", err)
		}
		waitValid(t, schema, raw)
		var got map[string]any
		want := map[string]any{"schema_version": 1.0, "conversation_ref": wpConversation, "intent": wpIntent,
			"attempt": waitRef, "deadline": "2026-12-21T10:30:00.001Z", "waiting": waiting}
		if err := json.Unmarshal(raw, &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("wait file holds %v, want %v (%v)", got, want, err)
		}
	}
}

func TestAttachWaitFileRoundTrip(t *testing.T) {
	l := localFixture(t)
	// Reading and deleting before anything exists finds nothing and creates nothing.
	if got, found, err := l.ReadAttachWait(wpConversation); err != nil || found || got != (AttachWait{}) {
		t.Fatalf("read with no state directory: found=%t %+v, %v", found, got, err)
	}
	if err := l.DeleteAttachWait(wpConversation); err != nil {
		t.Fatalf("delete with no state directory: %v", err)
	}
	if _, err := os.Lstat(l.stateDir); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a read or a delete made the state directory: %v", err)
	}
	want := waitFile()
	if err := l.WriteAttachWait(want); err != nil {
		t.Fatal(err)
	}
	if got, found, err := l.ReadAttachWait(wpConversation); err != nil || !found || got != want {
		t.Fatalf("read back: found=%t %+v, %v, want %+v", found, got, err, want)
	}
	// A second write replaces the file and leaves no temporary file beside it.
	want.Attempt, want.Waiting, want.Deadline = waitOther, false, waitDeadline.Add(-time.Minute)
	if err := l.WriteAttachWait(want); err != nil {
		t.Fatal(err)
	}
	if got, found, err := l.ReadAttachWait(wpConversation); err != nil || !found || got != want {
		t.Fatalf("read back after a replacement: found=%t %+v, %v, want %+v", found, got, err, want)
	}
	entries, err := os.ReadDir(filepath.Dir(waitPath(l)))
	if err != nil || len(entries) != 1 || entries[0].Name() != wpConversation+".wait" {
		t.Fatalf("the attach directory holds %v, want only the wait file (%v)", entries, err)
	}
	// Another conversation has its own file.
	if _, found, err := l.ReadAttachWait("other-conversation"); err != nil || found {
		t.Fatalf("another conversation read this wait: found=%t, %v", found, err)
	}
	if err := l.DeleteAttachWait(wpConversation); err != nil {
		t.Fatal(err)
	}
	if _, found, err := l.ReadAttachWait(wpConversation); err != nil || found {
		t.Fatalf("read after delete: found=%t, %v", found, err)
	}
	if err := l.DeleteAttachWait(wpConversation); err != nil {
		t.Fatalf("deleting a missing file: %v", err)
	}
}

// C-004: the file and its directory are owner-only.
func TestAttachWaitFileOwnerOnly(t *testing.T) {
	l := localFixture(t)
	for range 2 { // a first write and a replacement
		if err := l.WriteAttachWait(waitFile()); err != nil {
			t.Fatal(err)
		}
		if err := ownerOnlyMode(waitPath(l), 0600); err != nil {
			t.Fatalf("wait file is not owner-only: %v", err)
		}
		if err := ownerOnlyMode(filepath.Dir(waitPath(l)), 0700); err != nil {
			t.Fatalf("attach directory is not owner-only: %v", err)
		}
	}
}

func waitPlant(t *testing.T, l *Local, content string) {
	t.Helper()
	if _, err := l.stateFile("attach", wpConversation, ".wait", true); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(waitPath(l), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

// Risk: a malformed wait file is read as "no wait", or as a wait with a missing field's zero value.
func TestAttachWaitFileCorrupt(t *testing.T) {
	valid := map[string]any{"schema_version": 1, "conversation_ref": wpConversation, "intent": wpIntent,
		"attempt": waitRef, "deadline": contract.FormatTime(waitDeadline), "waiting": true}
	with := func(key string, value any) string {
		doc := map[string]any{}
		for k, v := range valid {
			doc[k] = v
		}
		if value == nil {
			delete(doc, key)
		} else {
			doc[key] = value
		}
		return string(jsonValue(doc))
	}
	cases := map[string]string{
		"cut short": `{"schema_version":1`, "empty": "", "null": "null", "array": "[]", "empty object": "{}",
		"another conversation": with("conversation_ref", "other-conversation"),
		"later version":        with("schema_version", 2),
		"unknown field":        with("state", "saving"),
		"waiting as text":      with("waiting", "true"),
		"deadline in seconds":  with("deadline", "2026-12-21T10:30:00Z"),
		"no such date":         with("deadline", "2026-13-41T10:30:00.000Z"),
		"intent format":        with("intent", "example"),
		"attempt format":       with("attempt", "NOT-A-REF"),
	}
	for key := range valid {
		cases["no "+key] = with(key, nil)
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			l := localFixture(t)
			waitPlant(t, l, content)
			got, found, err := l.ReadAttachWait(wpConversation)
			if wantRefusal(t, err, contract.CodeRecordCorrupt, "attach"); found || got != (AttachWait{}) {
				t.Fatalf("a corrupt wait file was read: found=%t %+v", found, got)
			}
		})
	}
	// The fixture itself reads, so each case fails for its one change.
	l := localFixture(t)
	waitPlant(t, l, with("waiting", true))
	if got, found, err := l.ReadAttachWait(wpConversation); err != nil || !found || got != waitFile() {
		t.Fatalf("the unchanged fixture: found=%t %+v, %v", found, got, err)
	}
}

func TestAttachWaitFileUnsafe(t *testing.T) {
	if os.Geteuid() == 0 || os.PathSeparator != '/' {
		t.Skip("needs Unix permission bits")
	}
	plant := map[string]func(t *testing.T, l *Local){
		"file mode": func(t *testing.T, l *Local) {
			if err := os.Chmod(waitPath(l), 0644); err != nil {
				t.Fatal(err)
			}
		},
		"directory mode": func(t *testing.T, l *Local) {
			if err := os.Chmod(filepath.Dir(waitPath(l)), 0755); err != nil {
				t.Fatal(err)
			}
		},
		"symbolic link": func(t *testing.T, l *Local) {
			target := filepath.Join(t.TempDir(), "elsewhere.wait")
			if err := errors.Join(os.Rename(waitPath(l), target), os.Symlink(target, waitPath(l))); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, plant := range plant {
		t.Run(name, func(t *testing.T) {
			l := localFixture(t)
			if err := l.WriteAttachWait(waitFile()); err != nil {
				t.Fatal(err)
			}
			plant(t, l)
			_, found, err := l.ReadAttachWait(wpConversation)
			if wantRefusal(t, err, contract.CodeUnsafeLocation, "attach"); found {
				t.Fatal("an unsafe wait file was read")
			}
			wantRefusal(t, l.WriteAttachWait(waitFile()), contract.CodeUnsafeLocation, "attach")
			wantRefusal(t, l.DeleteAttachWait(wpConversation), contract.CodeUnsafeLocation, "attach")
			if _, err := os.Lstat(waitPath(l)); err != nil {
				t.Fatalf("a refused delete removed the file: %v", err)
			}
		})
	}
	t.Run("conversation name", func(t *testing.T) {
		l := localFixture(t)
		wait := waitFile()
		wait.Conversation = "../" + wpConversation
		wantRefusal(t, l.WriteAttachWait(wait), contract.CodeUnsafeLocation, "attach")
		_, _, err := l.ReadAttachWait(wait.Conversation)
		wantRefusal(t, err, contract.CodeUnsafeLocation, "attach")
		wantRefusal(t, l.DeleteAttachWait(wait.Conversation), contract.CodeUnsafeLocation, "attach")
	})
}

// Risk: the writer publishes a file its own reader refuses.
func TestAttachWaitFileRefusesInvalidWrite(t *testing.T) {
	for name, change := range map[string]func(*AttachWait){
		"intent":  func(w *AttachWait) { w.Intent = "" },
		"attempt": func(w *AttachWait) { w.Attempt = "NOT-A-REF" },
	} {
		l := localFixture(t)
		wait := waitFile()
		change(&wait)
		if err := l.WriteAttachWait(wait); err == nil {
			t.Fatalf("a wait with an invalid %s was written", name)
		}
		if _, err := os.Lstat(waitPath(l)); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("an invalid %s left a file: %v", name, err)
		}
	}
}

// P4: the one decision between saving and needs_action, shared with attach.
func TestAttachWaitState(t *testing.T) {
	base := time.Now()
	at := func(ms int) time.Time { return base.Add(time.Duration(ms) * time.Millisecond) }
	free := func(ref string, ms int) AckObservation { return AckObservation{Attempt: ref, At: at(ms)} }
	held := func(ref string, ms int) AckObservation {
		return AckObservation{Attempt: ref, LockHeld: true, At: at(ms)}
	}
	cases := []struct {
		name string
		seen []AckObservation
		want string
	}{
		{"nothing seen", nil, AckSaving},
		{"held", []AckObservation{held("a", 0)}, AckSaving},
		{"free once", []AckObservation{free("a", 0)}, AckSaving},
		{"free twice, a full gap apart", []AckObservation{free("a", 0), free("a", 1000)}, AckNeedsAction},
		{"free twice, just under the gap", []AckObservation{free("a", 0), free("a", 999)}, AckSaving},
		{"free three times across the gap", []AckObservation{free("a", 0), free("a", 500), free("a", 1000)}, AckNeedsAction},
		{"free then held", []AckObservation{free("a", 0), held("a", 1000)}, AckSaving},
		{"held then free twice", []AckObservation{held("a", 0), free("a", 1000), free("a", 2000)}, AckNeedsAction},
		{"held between two free checks", []AckObservation{free("a", 0), held("a", 500), free("a", 1200)}, AckSaving},
		{"a held lock restarts the count", []AckObservation{free("a", 0), held("a", 500), free("a", 1200), free("a", 2199)}, AckSaving},
		{"the count restarted and completed", []AckObservation{free("a", 0), held("a", 500), free("a", 1200), free("a", 2200)}, AckNeedsAction},
		{"another record", []AckObservation{free("a", 0), free("b", 1000)}, AckSaving},
		{"another record between two free checks", []AckObservation{free("a", 0), free("b", 500), free("a", 1200)}, AckSaving},
		{"another record held between", []AckObservation{free("a", 0), held("b", 500), free("a", 1200)}, AckSaving},
		{"another record restarts the count", []AckObservation{free("a", 0), free("b", 500), free("b", 1499)}, AckSaving},
		{"the new record seen free twice", []AckObservation{free("a", 0), free("b", 500), free("b", 1500)}, AckNeedsAction},
		{"needs action ends when the lock is taken", []AckObservation{free("a", 0), free("a", 1000), held("a", 1100)}, AckSaving},
	}
	for _, tc := range cases {
		if got := AckWaitState(tc.seen...); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
	if AckFreeGap != time.Second {
		t.Errorf("the gap between two free checks is %s, want 1s", AckFreeGap)
	}
}

// waitLive is a wait that wake status reports: attach holds the conversation
// lock, the wait file says waiting, the record it names is unfinished and this
// profile holds the pending join. No session is saved.
type waitLive struct {
	t        *testing.T
	local    *Local
	clock    *waitClock
	requests int
	unhold   func()
	// gaps lists the pauses taken between two lock checks. between runs in each one.
	gaps    []time.Duration
	between func()
	// elapsed is the real time a pause takes; zero means the time asked for.
	elapsed time.Duration
	// real is the stepped real time behind the pause.
	real time.Time
}

func waitRecord(ref string) attemptRecord {
	a := ackRecord(ref)
	nonce := waitNonce
	a.Key, a.Local.Nonce = waitRetry, &nonce
	return a
}

func waitPending(conversation, intent string) pendingEntry {
	return pendingEntry{Attempt: "pending001", Kind: "session", Intent: &intent, ConversationRef: &conversation,
		Scope: &JoinScope{Project: "project", Role: "worker"}, Bearer: waitBearer}
}

func newWaitLive(t *testing.T) *waitLive {
	t.Helper()
	f := &waitLive{t: t, clock: &waitClock{waitNow}}
	fixture := wpFake(t, func(*http.Request) (int, []byte) {
		f.requests++
		return 200, contract.Envelope("wake.status", contract.Result{Code: contract.CodeOK,
			Data: map[string]any{"sessions": []any{}}, Scope: &contract.Scope{Origin: ackOrigin, Project: "project"}})
	})
	f.local = fixture.local
	// Reads dial apart from writes; both count as requests to the bus here.
	previousDial := readDial
	readDial = writeDial
	t.Cleanup(func() { readDial = previousDial })
	f.bearers(func(st *bearerStore) {
		st.Sessions = nil
		st.Base = &baseEntry{wpBase, wpAgent, waitBearer + "-base"}
		st.Pending = []pendingEntry{waitPending(wpConversation, wpIntent)}
	})
	// A proof lives in a join's journal record.
	proof := ackRecord("proof00001")
	proof.Operation, proof.Intent.Body = "session.join", jsonValue(map[string]string{"launch_proof": waitProof})
	ackPut(t, f.local, waitRecord(waitRef), proof)
	release := mustHold(t, f.local, wpConversation)
	f.unhold = func() {
		if release != nil {
			if err := release(); err != nil {
				t.Error(err)
			}
			release = nil
		}
	}
	t.Cleanup(f.unhold)
	f.write(waitFile())

	// The pause between the two lock checks runs on real time, which a test steps by hand.
	previous := ackGap
	f.real = time.Now()
	ackGap.now = func() time.Time { return f.real }
	ackGap.after = func(d time.Duration) <-chan time.Time {
		f.gaps = append(f.gaps, d)
		if f.between != nil {
			f.between()
		}
		if f.elapsed != 0 {
			d = f.elapsed
		}
		f.real = f.real.Add(d)
		fired := make(chan time.Time, 1)
		fired <- f.real
		return fired
	}
	t.Cleanup(func() { ackGap = previous })
	return f
}

func (f *waitLive) bearers(change func(*bearerStore)) {
	f.t.Helper()
	if err := f.local.updateBearers(func(st *bearerStore) error { change(st); return nil }); err != nil {
		f.t.Fatal(err)
	}
}

func (f *waitLive) write(wait AttachWait) {
	f.t.Helper()
	if err := f.local.WriteAttachWait(wait); err != nil {
		f.t.Fatal(err)
	}
}

// lock takes the attempt lock, as a process working on the record does.
func (f *waitLive) lock(ref string) func() {
	f.t.Helper()
	unlock, err := f.local.lockAttempt(ref, false)
	if err != nil {
		f.t.Fatal(err)
	}
	return unlock
}

type waitAnswer struct {
	exit   int
	stdout []byte
	Code   contract.Code
	Data   json.RawMessage
	Next   *struct {
		Text    string
		Command *string
	} `json:"next_step"`
}

// status runs the command as the CLI does and checks that no planted secret is printed.
func (f *waitLive) status(args ...string) waitAnswer {
	f.t.Helper()
	if len(args) == 0 {
		args = waitArgs
	}
	var stdout, stderr bytes.Buffer
	got := waitAnswer{exit: MainWithClock(args, strings.NewReader(""), &stdout, &stderr, nil, f.clock), stdout: stdout.Bytes()}
	for i, secret := range waitSecrets {
		if bytes.Contains(got.stdout, []byte(secret)) || strings.Contains(stderr.String(), secret) {
			f.t.Fatalf("the command printed the planted %s", waitSecretKinds[i])
		}
	}
	if stderr.Len() != 0 {
		f.t.Fatalf("the command wrote to stderr: %s", stderr.String())
	}
	if slices.Contains(args, "--json") {
		if err := json.Unmarshal(got.stdout, &got); err != nil {
			f.t.Fatalf("the output is not one envelope: %v", err)
		}
		waitValid(f.t, waitSchema(f.t, waitStatusSchema), got.stdout)
	}
	return got
}

// wantWait checks the local answer for a wait in the state given, exactly as the contract has it.
func (f *waitLive) wantWait(got waitAnswer, state, ref string) {
	f.t.Helper()
	command := waitAgain // A saving answer says to ask again; it is never null.
	if state == AckNeedsAction {
		command = `"agent-bus governance acknowledge --attempt ` + ref + `"`
	}
	want := `{"schema_version":1,"operation":"wake.status","status":"refused","code":"acknowledgement_unsettled",` +
		`"message":"The acknowledgement for this conversation is not finished on this machine.",` +
		`"data":{"conversation_ref":"` + wpConversation + `","state":"` + state + `","deadline":"2026-12-21T10:30:00.000Z"},` +
		`"next_step":{"text":"Run the command if one is given. Otherwise wait. attach continues by itself.","command":` + command + `},` +
		`"warnings":[],"exclusions":[]}` + "\n"
	if got.exit != 2 || string(got.stdout) != want {
		f.t.Fatalf("exit %d\n got %s want %s", got.exit, got.stdout, want)
	}
	if f.requests != 0 {
		f.t.Fatalf("a local answer sent %d requests to the bus", f.requests)
	}
}

const waitAgain = `"agent-bus wake status --conversation ` + wpConversation + `"`

// wantRefused checks a refusal made on this machine: today's credential_missing, or a read error.
func (f *waitLive) wantRefused(got waitAnswer, code contract.Code, data string) {
	f.t.Helper()
	if got.exit != contract.ExitCode(code) || got.Code != code || string(got.Data) != data || got.Next == nil || got.Next.Command != nil {
		f.t.Fatalf("exit %d: %s\nwant %s with data %s and no command", got.exit, got.stdout, code, data)
	}
	if f.requests != 0 {
		f.t.Fatalf("a local answer sent %d requests to the bus", f.requests)
	}
}

func (f *waitLive) wantNoWait(got waitAnswer) {
	f.t.Helper()
	f.wantRefused(got, contract.CodeCredentialMissing, "null")
}

func TestWakeStatusReportsWait(t *testing.T) {
	t.Run("lock held", func(t *testing.T) {
		f := newWaitLive(t)
		defer f.lock(waitRef)()
		f.wantWait(f.status(), AckSaving, waitRef)
		if len(f.gaps) != 0 {
			t.Fatalf("a held lock is answered at once, but the command paused: %v", f.gaps)
		}
	})
	t.Run("free twice", func(t *testing.T) {
		f := newWaitLive(t)
		f.wantWait(f.status(), AckNeedsAction, waitRef)
		if !slices.Equal(f.gaps, []time.Duration{time.Second}) {
			t.Fatalf("pauses between the two checks: %v, want one of 1s", f.gaps)
		}
	})
	// The second comes from real time: a pause that ran short is not a second check.
	t.Run("free twice, under a second apart", func(t *testing.T) {
		f := newWaitLive(t)
		f.elapsed = 999 * time.Millisecond
		f.wantWait(f.status(), AckSaving, waitRef)
	})
	t.Run("free then held", func(t *testing.T) {
		f := newWaitLive(t)
		f.between = func() { t.Cleanup(f.lock(waitRef)) }
		f.wantWait(f.status(), AckSaving, waitRef)
	})
	t.Run("lock file present and free", func(t *testing.T) {
		f := newWaitLive(t)
		f.lock(waitRef)()
		f.wantWait(f.status(), AckNeedsAction, waitRef)
	})
	// The deadline is a time attach has not reached yet.
	t.Run("one millisecond before the deadline", func(t *testing.T) {
		f := newWaitLive(t)
		f.clock.now = waitDeadline.Add(-time.Millisecond)
		f.wantWait(f.status(), AckNeedsAction, waitRef)
	})
	// ReadConversation returns one intent only; every pending entry counts.
	for name, order := range map[string][]string{"newer join for another intent": {wpIntent, ackOtherIntent}, "older join for another intent": {ackOtherIntent, wpIntent}} {
		t.Run(name, func(t *testing.T) {
			f := newWaitLive(t)
			f.bearers(func(st *bearerStore) {
				st.Pending = []pendingEntry{waitPending(wpConversation, order[0]), waitPending(wpConversation, order[1])}
			})
			f.wantWait(f.status(), AckNeedsAction, waitRef)
		})
	}
}

// waitEnded lists single changes to a live wait. After each there is no wait to report.
var waitEnded = map[string]func(f *waitLive){
	"no attach lock": func(f *waitLive) { f.unhold() },
	"waiting false": func(f *waitLive) {
		wait := waitFile()
		wait.Waiting = false
		f.write(wait)
	},
	"wait file removed": func(f *waitLive) {
		if err := f.local.DeleteAttachWait(wpConversation); err != nil {
			f.t.Fatal(err)
		}
	},
	"deadline reached": func(f *waitLive) { f.clock.now = waitDeadline },
	"deadline passed":  func(f *waitLive) { f.clock.now = waitDeadline.Add(time.Hour) },
	"record gone": func(f *waitLive) {
		if err := os.Remove(f.local.attemptFile(waitRef)); err != nil {
			f.t.Fatal(err)
		}
	},
	"record settled": func(f *waitLive) {
		a := waitRecord(waitRef)
		a.State = "settled"
		ackPut(f.t, f.local, a)
	},
	"record discarded": func(f *waitLive) {
		a := waitRecord(waitRef)
		a.State = "discarded"
		ackPut(f.t, f.local, a)
	},
	"record of another origin": func(f *waitLive) {
		a := waitRecord(waitRef)
		a.Scope.Origin = "https://other.example.test"
		ackPut(f.t, f.local, a)
	},
	"record of another conversation": func(f *waitLive) {
		a := waitRecord(waitRef)
		a.Scope.Conversation = optionalString("other-conversation")
		ackPut(f.t, f.local, a)
	},
	// This profile holds a pending join for the record's intent too, so only the file's intent differs.
	"record of another intent": func(f *waitLive) {
		ackPut(f.t, f.local, withAckIntent(waitRecord(waitRef), ackOtherIntent))
		f.bearers(func(st *bearerStore) { st.Pending = append(st.Pending, waitPending(wpConversation, ackOtherIntent)) })
	},
	"file names another intent": func(f *waitLive) {
		wait := waitFile()
		wait.Intent = ackOtherIntent
		f.write(wait)
	},
	"no pending join": func(f *waitLive) { f.bearers(func(st *bearerStore) { st.Pending = nil }) },
	"pending join for another intent": func(f *waitLive) {
		f.bearers(func(st *bearerStore) { st.Pending = []pendingEntry{waitPending(wpConversation, ackOtherIntent)} })
	},
	"pending join for another conversation": func(f *waitLive) {
		f.bearers(func(st *bearerStore) { st.Pending = []pendingEntry{waitPending("other-conversation", wpIntent)} })
	},
	"pending entry of another kind": func(f *waitLive) {
		f.bearers(func(st *bearerStore) { st.Pending[0].Kind = "base" })
	},
}

// FR-009: a wait that has ended, expired or belongs to another profile is never
// reported. Each change is paired with the live answer on the same fixture.
func TestWakeStatusEndedWaitIsNotReported(t *testing.T) {
	for name, change := range waitEnded {
		// The attempt lock is held, so the first check alone gives the answer.
		t.Run(name+"/before a held lock", func(t *testing.T) {
			f := newWaitLive(t)
			defer f.lock(waitRef)()
			f.wantWait(f.status(), AckSaving, waitRef)
			change(f)
			f.wantNoWait(f.status())
			if len(f.gaps) != 0 {
				t.Fatalf("no wait is answered at once, but the command paused: %v", f.gaps)
			}
		})
		t.Run(name+"/before a free lock", func(t *testing.T) {
			f := newWaitLive(t)
			f.wantWait(f.status(), AckNeedsAction, waitRef)
			change(f)
			f.wantNoWait(f.status())
			if len(f.gaps) != 1 {
				t.Fatalf("no wait is answered at once, but the command paused again: %v", f.gaps)
			}
		})
		// The first check passes; the second must repeat every condition, not only the lock.
		t.Run(name+"/between the checks", func(t *testing.T) {
			f := newWaitLive(t)
			f.wantWait(f.status(), AckNeedsAction, waitRef)
			f.between = func() { change(f) }
			f.wantNoWait(f.status())
			if len(f.gaps) != 2 {
				t.Fatalf("the change was not made between the two checks: pauses %v", f.gaps)
			}
		})
	}
}

func TestWakeStatusWaitSessionSavedBetweenChecks(t *testing.T) {
	save := func(st *bearerStore) {
		st.Sessions = []sessionEntry{{wpConversation, wpSession, "project", "worker", waitBearer + "-session", ""}}
	}
	cases := map[string]func(f *waitLive){
		// The client saves the session, then removes the record.
		"saved and settled": func(f *waitLive) {
			f.bearers(func(st *bearerStore) { save(st); st.Pending = nil })
			if err := os.Remove(f.local.attemptFile(waitRef)); err != nil {
				f.t.Fatal(err)
			}
		},
		// A saved session wins over a record that is still there.
		"saved, record not yet removed": func(f *waitLive) { f.bearers(save) },
	}
	for name, saved := range cases {
		t.Run(name, func(t *testing.T) {
			f := newWaitLive(t)
			f.between = func() { saved(f) }
			got := f.status()
			if got.exit != 0 || got.Code != contract.CodeOK || f.requests != 1 || len(f.gaps) != 1 {
				t.Fatalf("exit %d, %d requests, pauses %v: %s\nwant the normal request and its answer", got.exit, f.requests, f.gaps, got.stdout)
			}
		})
	}
}

// Risk: a command is given for a record that was seen free only once.
func TestWakeStatusWaitRecordReplacedBetweenChecks(t *testing.T) {
	for name, removeOld := range map[string]bool{"old record finished": true, "old record remains": false} {
		t.Run(name, func(t *testing.T) {
			f := newWaitLive(t)
			f.between = func() {
				next := waitRecord(waitOther)
				next.Created = ackLater
				ackPut(t, f.local, next)
				wait := waitFile()
				wait.Attempt = waitOther
				f.write(wait)
				if removeOld {
					if err := os.Remove(f.local.attemptFile(waitRef)); err != nil {
						t.Fatal(err)
					}
				}
			}
			f.wantWait(f.status(), AckSaving, waitOther)
		})
	}
}

// onCheck runs step each time the client checks the path of a state file, before it opens the file.
func (f *waitLive) onCheck(path string, step func(n int)) {
	f.t.Helper()
	n := 0
	ownerCheck = func(checked string) error {
		if checked == path {
			n++
			step(n)
		}
		return platform.CheckOwnerOnly(checked)
	}
	f.t.Cleanup(func() { ownerCheck = platform.CheckOwnerOnly })
}

// onProbe runs step each time the lock of the record is about to be probed. The lock file must exist.
func (f *waitLive) onProbe(ref string, step func(n int)) {
	f.t.Helper()
	f.lock(ref)()
	f.onCheck(ackLockFile(f.local, ref), step)
}

// waitSwitch makes attach's move to another record for the same intent, with a nearer deadline.
func (f *waitLive) waitSwitch() {
	f.t.Helper()
	next := waitRecord(waitOther)
	next.Created = ackLater
	ackPut(f.t, f.local, next)
	wait := waitFile()
	wait.Attempt, wait.Deadline = waitOther, waitDeadline.Add(-5*time.Minute)
	f.write(wait)
}

// Risk: one observation mixes two moments. The file is read, attach moves to
// record B, and the lock of record A is then seen free: A's command is given
// although B is the wait.
func TestWakeStatusWaitObservationIsOneMoment(t *testing.T) {
	const moved = `"data":{"conversation_ref":"` + wpConversation + `","state":"saving","deadline":"2026-12-21T10:25:00.000Z"},` +
		`"next_step":{"text":"Run the command if one is given. Otherwise wait. attach continues by itself.","command":` + waitAgain + `}`
	wantMoved := func(t *testing.T, f *waitLive, got waitAnswer) {
		t.Helper()
		if got.exit != 2 || got.Code != contract.CodeAcknowledgementUnsettled || !bytes.Contains(got.stdout, []byte(moved)) || f.requests != 0 {
			t.Fatalf("exit %d, %d requests: %s\nwant saving, the new record's deadline and the status command", got.exit, f.requests, got.stdout)
		}
	}
	for name, pass := range map[string]int{"first check": 1, "second check": 2} {
		t.Run("record switched during the "+name, func(t *testing.T) {
			f := newWaitLive(t)
			f.onProbe(waitRef, func(n int) {
				if n == pass {
					f.waitSwitch()
				}
			})
			got := f.status()
			if pass == 1 {
				// The first check looked again and saw the new record free; the second saw it free a second later.
				want := strings.Replace(strings.Replace(moved, "saving", AckNeedsAction, 1),
					waitAgain, `"agent-bus governance acknowledge --attempt `+waitOther+`"`, 1)
				if got.exit != 2 || !bytes.Contains(got.stdout, []byte(want)) || f.requests != 0 {
					t.Fatalf("exit %d, %d requests: %s\nwant needs_action for the new record", got.exit, f.requests, got.stdout)
				}
			} else {
				wantMoved(t, f, got)
			}
			if len(f.gaps) != 1 {
				t.Fatalf("pauses %v, want one", f.gaps)
			}
		})
		t.Run("attach gone during the "+name, func(t *testing.T) {
			f := newWaitLive(t)
			f.onProbe(waitRef, func(n int) {
				if n == pass {
					f.unhold()
				}
			})
			f.wantNoWait(f.status())
			if len(f.gaps) != pass-1 {
				t.Fatalf("pauses %v, want %d", f.gaps, pass-1)
			}
		})
		t.Run("deadline reached during the "+name, func(t *testing.T) {
			f := newWaitLive(t)
			f.onProbe(waitRef, func(n int) {
				if n == pass {
					f.clock.now = waitDeadline
				}
			})
			f.wantNoWait(f.status())
			if len(f.gaps) != pass-1 {
				t.Fatalf("pauses %v, want %d", f.gaps, pass-1)
			}
		})
		t.Run("wait file removed during the "+name, func(t *testing.T) {
			f := newWaitLive(t)
			f.onProbe(waitRef, func(n int) {
				if n == pass {
					if err := f.local.DeleteAttachWait(wpConversation); err != nil {
						t.Fatal(err)
					}
				}
			})
			f.wantNoWait(f.status())
			if len(f.gaps) != pass-1 {
				t.Fatalf("pauses %v, want %d", f.gaps, pass-1)
			}
		})
		t.Run("waiting ended during the "+name, func(t *testing.T) {
			f := newWaitLive(t)
			f.onProbe(waitRef, func(n int) {
				if n == pass {
					wait := waitFile()
					wait.Waiting = false
					f.write(wait)
				}
			})
			f.wantNoWait(f.status())
			if len(f.gaps) != pass-1 {
				t.Fatalf("pauses %v, want %d", f.gaps, pass-1)
			}
		})
	}
	// attach moved on because the record it waited on finished. That is not the end of the wait.
	t.Run("record finished and replaced during the second check", func(t *testing.T) {
		f := newWaitLive(t)
		f.onProbe(waitRef, func(n int) {
			if n == 2 {
				f.waitSwitch()
				if err := os.Remove(f.local.attemptFile(waitRef)); err != nil {
					t.Fatal(err)
				}
			}
		})
		wantMoved(t, f, f.status())
	})
	// Every look counts, also one that is repeated because the file changed: what
	// it saw restarts the count. Each sequence ends on the first record seen free
	// again, which is one free check since the reset.
	const reset = `"data":{"conversation_ref":"` + wpConversation + `","state":"saving","deadline":"2026-12-21T10:28:00.000Z"},` +
		`"next_step":{"text":"Run the command if one is given. Otherwise wait. attach continues by itself.","command":` + waitAgain + `}`
	back := func(f *waitLive) {
		wait := waitFile()
		wait.Deadline = waitDeadline.Add(-2 * time.Minute)
		f.write(wait)
	}
	wantReset := func(t *testing.T, f *waitLive, got waitAnswer, looks int) {
		t.Helper()
		if got.exit != 2 || !bytes.Contains(got.stdout, []byte(reset)) || f.requests != 0 || len(f.gaps) != 1 || looks != 3 {
			t.Fatalf("exit %d after %d looks, %d requests, pauses %v: %s\nwant saving, the current deadline and the status command after 3 looks",
				got.exit, looks, f.requests, f.gaps, got.stdout)
		}
	}
	for name, finished := range map[string]bool{"another record seen unfinished": false, "another record seen finished": true} {
		t.Run("free, "+name+", free again", func(t *testing.T) {
			f := newWaitLive(t)
			f.lock(waitRef)()
			f.lock(waitOther)()
			looks := 0
			f.onCheck(ackLockFile(f.local, waitRef), func(int) { looks++ })
			f.between = func() {
				f.waitSwitch()
				// While the other record is looked at, attach goes back to the first one.
				f.onCheck(ackLockFile(f.local, waitOther), func(int) {
					looks++
					back(f)
					if finished {
						if err := os.Remove(f.local.attemptFile(waitOther)); err != nil {
							t.Fatal(err)
						}
					}
					f.onCheck(ackLockFile(f.local, waitRef), func(int) { looks++ })
				})
			}
			wantReset(t, f, f.status(), looks)
		})
	}
	t.Run("free, held with another deadline, free again", func(t *testing.T) {
		f := newWaitLive(t)
		f.lock(waitRef)()
		looks, stage := 0, 0
		var unlock func()
		f.onCheck(ackLockFile(f.local, waitRef), func(int) {
			switch stage {
			case 0: // the first look
				looks++
			case 1: // the second look probes a held lock; the file changes under it
				looks++
				back(f)
				stage = 2
			case 2: // the repeated look probes a free lock
				looks++
				unlock()
				stage = 3
			}
		})
		f.between = func() {
			stage = -1 // taking the lock checks its path too
			unlock = f.lock(waitRef)
			stage = 1
		}
		wantReset(t, f, f.status(), looks)
	})
	// The second pass must be clean. Here its probe sees the first record free,
	// the reread sees another record, and the file is back before the look is
	// repeated: the other record is never looked up, but it was the wait.
	t.Run("free, another record seen only by the reread, free again", func(t *testing.T) {
		f := newWaitLive(t)
		reads, writing := 0, false
		f.onCheck(waitPath(f.local), func(int) {
			if writing { // a write checks the path too
				return
			}
			reads++
			writing = true
			switch reads {
			case 4: // the reread of the second pass
				f.waitSwitch()
			case 5: // the read of the repeated look
				back(f)
			}
			writing = false
		})
		got := f.status()
		if reads != 6 {
			t.Fatalf("the wait file was read %d times, want 6: two looks of two reads, and one repeated", reads)
		}
		if got.exit != 2 || !bytes.Contains(got.stdout, []byte(reset)) || f.requests != 0 || len(f.gaps) != 1 {
			t.Fatalf("exit %d, %d requests, pauses %v: %s\nwant saving, the current deadline and the status command", got.exit, f.requests, f.gaps, got.stdout)
		}
	})
	// A lookup that finds no unfinished record is not a look at a free lock. Here
	// the record appears five seconds after that lookup and is then seen free
	// twice, under a second apart.
	t.Run("record not found, then seen free twice under a second apart", func(t *testing.T) {
		f := newWaitLive(t)
		f.elapsed = 999 * time.Millisecond
		wait := waitFile()
		wait.Attempt = waitOther
		f.write(wait)
		reads := 0
		f.onCheck(waitPath(f.local), func(int) {
			if reads++; reads == 2 { // the reread of the first look, whose lookup found no record
				f.waitSwitch()
				f.real = f.real.Add(5 * time.Second)
			}
		})
		got := f.status()
		if got.exit != 2 || !bytes.Contains(got.stdout, []byte(moved)) || f.requests != 0 || len(f.gaps) != 1 {
			t.Fatalf("exit %d, %d requests, pauses %v: %s\nwant saving and the status command", got.exit, f.requests, f.gaps, got.stdout)
		}
	})
	// A slow look must not make two probes seem further apart than they were.
	for name, slow := range map[string]int{"slow first look": 1, "slow second look": 2} {
		t.Run(name, func(t *testing.T) {
			f := newWaitLive(t)
			f.elapsed = 999 * time.Millisecond
			f.onProbe(waitRef, func(n int) {
				if n == slow {
					f.real = f.real.Add(5 * time.Second)
				}
			})
			f.wantWait(f.status(), AckSaving, waitRef)
		})
	}
	// With the attempt lock held the first check alone answers.
	t.Run("attach gone during the probe of a held lock", func(t *testing.T) {
		f := newWaitLive(t)
		defer f.lock(waitRef)()
		probes := 0
		f.onCheck(ackLockFile(f.local, waitRef), func(int) { probes++; f.unhold() })
		f.wantNoWait(f.status())
		if probes != 1 {
			t.Fatalf("the lock was probed %d times, want once", probes)
		}
	})
	// The file changes under every look: the answer is "look again", never a wait and never "no wait".
	t.Run("file changed under every look", func(t *testing.T) {
		f := newWaitLive(t)
		looks := 0
		step := func(int) {
			looks++
			wait := waitFile()
			wait.Deadline = waitDeadline.Add(-time.Duration(looks) * time.Second)
			f.write(wait)
		}
		f.onProbe(waitRef, step)
		got := f.status()
		var retry struct {
			RetryAfter int `json:"retry_after_seconds"`
		}
		if err := json.Unmarshal(got.stdout, &retry); err != nil || got.Code != contract.CodeBusy || retry.RetryAfter != 1 ||
			got.exit != contract.ExitCode(contract.CodeBusy) || looks != 4 || f.requests != 0 || len(f.gaps) != 0 {
			t.Fatalf("exit %d after %d looks, %d requests, pauses %v: %s (%v)\nwant busy after 4 looks", got.exit, looks, f.requests, f.gaps, got.stdout, err)
		}
	})
}

// Risk: a session is saved while the first check runs. The check finds the
// pending join or the record gone and answers credential_missing, or it answers
// saving, although the normal request could be sent.
func TestWakeStatusWaitSessionSavedDuringFirstCheck(t *testing.T) {
	save := func(st *bearerStore) {
		st.Sessions = []sessionEntry{{wpConversation, wpSession, "project", "worker", waitBearer + "-session", ""}}
	}
	cases := map[string]struct {
		held  bool
		saved func(f *waitLive)
	}{
		"promoted, record not yet removed": {false, func(f *waitLive) { f.bearers(func(st *bearerStore) { save(st); st.Pending = nil }) }},
		"promoted and record removed": {false, func(f *waitLive) {
			f.bearers(func(st *bearerStore) { save(st); st.Pending = nil })
			if err := os.Remove(f.local.attemptFile(waitRef)); err != nil {
				f.t.Fatal(err)
			}
		}},
		"saved while the lock is held": {true, func(f *waitLive) { f.bearers(save) }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newWaitLive(t)
			if tc.held {
				defer f.lock(waitRef)()
			}
			f.onCheck(waitPath(f.local), func(n int) {
				if n == 1 {
					tc.saved(f)
				}
			})
			got := f.status()
			if got.exit != 0 || got.Code != contract.CodeOK || f.requests != 1 || len(f.gaps) != 0 {
				t.Fatalf("exit %d, %d requests, pauses %v: %s\nwant the normal request, once", got.exit, f.requests, f.gaps, got.stdout)
			}
		})
	}
}

// Risk: the profile is pointed at another bus during the pause, and the old bus's record gives a command.
func TestWakeStatusWaitOriginChangedBetweenChecks(t *testing.T) {
	reconfigure := func(f *waitLive) {
		raw, err := os.ReadFile(f.local.ConfigFile())
		moved := bytes.Replace(raw, []byte(ackOrigin), []byte("https://other.example.test"), 1)
		if err != nil || bytes.Equal(raw, moved) {
			f.t.Fatalf("the configuration does not hold the origin: %v", err)
		}
		if err := platform.WriteAtomic(f.local.ConfigFile(), moved, 0600); err != nil {
			f.t.Fatal(err)
		}
	}
	t.Run("between the checks", func(t *testing.T) {
		f := newWaitLive(t)
		f.between = func() { reconfigure(f) }
		f.wantNoWait(f.status())
		if len(f.gaps) != 1 {
			t.Fatalf("pauses %v, want one", f.gaps)
		}
	})
	t.Run("during the first check, lock held", func(t *testing.T) {
		f := newWaitLive(t)
		defer f.lock(waitRef)()
		f.onCheck(waitPath(f.local), func(n int) {
			if n == 1 {
				reconfigure(f)
			}
		})
		f.wantNoWait(f.status())
	})
	// An error that belongs to the old bus's record is not this profile's.
	t.Run("with the old record's lock unsafe", func(t *testing.T) {
		if os.Geteuid() == 0 || os.PathSeparator != '/' {
			t.Skip("needs Unix permission bits")
		}
		f := newWaitLive(t)
		f.between = func() {
			reconfigure(f)
			f.lock(waitRef)()
			if err := os.Chmod(ackLockFile(f.local, waitRef), 0644); err != nil {
				t.Fatal(err)
			}
		}
		f.wantNoWait(f.status())
	})
	// An error that applies under the new origin too is still reported.
	t.Run("with a corrupt wait file", func(t *testing.T) {
		f := newWaitLive(t)
		f.between = func() {
			reconfigure(f)
			waitPlant(t, f.local, `{"schema_version":1`)
		}
		f.wantRefused(f.status(), contract.CodeRecordCorrupt, `{"role":"attach"}`)
	})
	t.Run("with a wait file corrupted after the old origin's look", func(t *testing.T) {
		f := newWaitLive(t)
		f.between = func() {
			reconfigure(f)
			// The second look under the old origin reads a valid file, twice.
			f.onCheck(waitPath(f.local), func(n int) {
				if n == 3 {
					waitPlant(t, f.local, `{"schema_version":1`)
				}
			})
		}
		f.wantRefused(f.status(), contract.CodeRecordCorrupt, `{"role":"attach"}`)
	})
}

// Risk: the newest match stands in for the record the file names.
func TestWakeStatusWaitReadsTheNamedRecord(t *testing.T) {
	newer := waitRecord(waitOther)
	newer.Created = ackLater
	t.Run("named record held, newer record free", func(t *testing.T) {
		f := newWaitLive(t)
		ackPut(t, f.local, newer)
		defer f.lock(waitRef)()
		f.wantWait(f.status(), AckSaving, waitRef)
	})
	t.Run("named record free, newer record held", func(t *testing.T) {
		f := newWaitLive(t)
		ackPut(t, f.local, newer)
		defer f.lock(waitOther)()
		f.wantWait(f.status(), AckNeedsAction, waitRef)
	})
	// A file that names another conversation's record reports no wait, although this conversation has a match.
	t.Run("file names another conversation's record", func(t *testing.T) {
		f := newWaitLive(t)
		other := waitRecord(waitOther)
		other.Scope.Conversation = optionalString("other-conversation")
		ackPut(t, f.local, other)
		f.wantWait(f.status(), AckNeedsAction, waitRef)
		wait := waitFile()
		wait.Attempt = waitOther
		f.write(wait)
		f.wantNoWait(f.status())
	})
}

// Risk: a file or record that can't be read counts as "no wait".
func TestWakeStatusWaitReadErrors(t *testing.T) {
	unix := os.Geteuid() != 0 && os.PathSeparator == '/'
	chmod := func(path string, mode os.FileMode) func(f *waitLive) {
		return func(f *waitLive) {
			if err := os.Chmod(filepath.Join(f.local.stateDir, path), mode); err != nil {
				f.t.Fatal(err)
			}
		}
	}
	cases := map[string]struct {
		unix   bool
		change func(f *waitLive)
		code   contract.Code
		data   string
	}{
		"corrupt wait file": {false, func(f *waitLive) { waitPlant(f.t, f.local, `{"schema_version":1`) },
			contract.CodeRecordCorrupt, `{"role":"attach"}`},
		"unsafe wait file": {true, chmod(filepath.Join("attach", wpConversation+".wait"), 0644),
			contract.CodeUnsafeLocation, `{"role":"attach"}`},
		"unsafe attach directory": {true, chmod("attach", 0755), contract.CodeUnsafeLocation, `{"role":"attach"}`},
		"unsafe attach lock": {true, chmod(filepath.Join("attach", wpConversation+".lock"), 0644),
			contract.CodeUnsafeLocation, `{"role":"attach"}`},
		"corrupt record": {false, func(f *waitLive) {
			if err := platform.WriteAtomicStrict(f.local.attemptFile(waitRef), []byte("{}"), 0600); err != nil {
				f.t.Fatal(err)
			}
		}, contract.CodeRecordCorrupt, "null"},
		"unsafe record": {true, chmod(filepath.Join("attempts", waitRef+".json"), 0644),
			contract.CodeUnsafeLocation, `{"role":"attempts"}`},
		"unsafe attempt lock": {true, func(f *waitLive) {
			f.lock(waitRef)()
			chmod(filepath.Join(platform.AttemptLocksDir, waitRef+platform.AttemptLockSuffix), 0644)(f)
		}, contract.CodeUnsafeLocation, `{"role":"attempts"}`},
		"unsafe attempt lock directory": {true, func(f *waitLive) {
			f.lock(waitRef)()
			chmod(platform.AttemptLocksDir, 0755)(f)
		}, contract.CodeUnsafeLocation, `{"role":"attempts"}`},
	}
	for name, tc := range cases {
		if tc.unix && !unix {
			continue
		}
		t.Run(name+"/before", func(t *testing.T) {
			f := newWaitLive(t)
			f.wantWait(f.status(), AckNeedsAction, waitRef)
			tc.change(f)
			// status validates the refusal against the published wake status schema.
			f.wantRefused(f.status(), tc.code, tc.data)
		})
		t.Run(name+"/between the checks", func(t *testing.T) {
			f := newWaitLive(t)
			f.between = func() { tc.change(f) }
			f.wantRefused(f.status(), tc.code, tc.data)
			if len(f.gaps) != 1 {
				t.Fatalf("the change was not made between the two checks: pauses %v", f.gaps)
			}
		})
	}
	// With no attach running the file still can't be read as "no wait".
	t.Run("corrupt wait file, no attach", func(t *testing.T) {
		f := newWaitLive(t)
		f.unhold()
		waitPlant(t, f.local, `{"schema_version":1`)
		f.wantRefused(f.status(), contract.CodeRecordCorrupt, `{"role":"attach"}`)
	})
	// The same holds for the record a readable wait file names.
	t.Run("corrupt record, no attach", func(t *testing.T) {
		f := newWaitLive(t)
		f.unhold()
		if err := platform.WriteAtomicStrict(f.local.attemptFile(waitRef), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
		f.wantRefused(f.status(), contract.CodeRecordCorrupt, "null")
	})
}

// Risk: a file that turns unsafe after its path was checked is read as "no wait" or as a free lock.
func TestWakeStatusWaitFileUnsafeAfterPathCheck(t *testing.T) {
	if os.Geteuid() == 0 || os.PathSeparator != '/' {
		t.Skip("needs Unix permission bits")
	}
	for _, suffix := range []string{".wait", ".lock"} {
		t.Run(suffix, func(t *testing.T) {
			f := newWaitLive(t)
			target, changed := filepath.Join(f.local.stateDir, "attach", wpConversation+suffix), 0
			ownerCheck = func(path string) error {
				err := platform.CheckOwnerOnly(path)
				if path == target {
					changed++
					err = errors.Join(err, os.Chmod(path, 0644))
				}
				return err
			}
			t.Cleanup(func() { ownerCheck = platform.CheckOwnerOnly })
			f.wantRefused(f.status(), contract.CodeUnsafeLocation, `{"role":"attach"}`)
			if changed != 1 {
				t.Fatalf("the file was changed %d times, want once after its path check", changed)
			}
		})
	}
}

// A missing or unreadable configuration keeps its own refusal, also on a live wait.
func TestWakeStatusWaitKeepsConfigurationRefusal(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		f := newWaitLive(t)
		f.wantWait(f.status(), AckNeedsAction, waitRef)
		if err := os.Remove(f.local.ConfigFile()); err != nil {
			t.Fatal(err)
		}
		f.wantNoWait(f.status())
		if len(f.gaps) != 1 {
			t.Fatalf("a missing configuration looked for a wait: pauses %v", f.gaps)
		}
	})
	t.Run("unreadable", func(t *testing.T) {
		f := newWaitLive(t)
		f.wantWait(f.status(), AckNeedsAction, waitRef)
		if err := platform.WriteAtomic(f.local.ConfigFile(), []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
		f.wantRefused(f.status(), contract.CodeUnsafeLocation, `{"role":"config"}`)
	})
	// The wait file is not looked at: one that can't be read would show.
	t.Run("missing, beside a corrupt wait file", func(t *testing.T) {
		f := newWaitLive(t)
		waitPlant(t, f.local, `{"schema_version":1`)
		f.wantRefused(f.status(), contract.CodeRecordCorrupt, `{"role":"attach"}`)
		if err := os.Remove(f.local.ConfigFile()); err != nil {
			t.Fatal(err)
		}
		f.wantNoWait(f.status())
	})
	t.Run("removed between the checks", func(t *testing.T) {
		f := newWaitLive(t)
		f.between = func() {
			if err := os.Remove(f.local.ConfigFile()); err != nil {
				t.Fatal(err)
			}
		}
		f.wantNoWait(f.status())
	})
}

// command runs wake status as the command does, with the caller's context.
func (f *waitLive) command(ctx context.Context) error {
	cmd, _ := commandFor("wake.status")
	_, err := NewClient(f.local, f.clock).callUnkeyed(ctx, cmd, Request{Operation: "wake.status", Conversation: wpConversation}, false, true)
	return err
}

// The pause ends at once when the caller is cancelled, and nothing is answered from one check.
func TestWakeStatusWaitCancelledDuringGap(t *testing.T) {
	f := newWaitLive(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	paused := 0
	ackGap.after = func(time.Duration) <-chan time.Time {
		paused++
		cancel()
		return make(chan time.Time) // never fires
	}
	done := make(chan error, 1)
	go func() { done <- f.command(ctx) }()
	select {
	case err := <-done:
		if refusalCode(err) != contract.CodeInterrupted || paused != 1 || f.requests != 0 {
			t.Fatalf("got %v after %d pauses and %d requests, want interrupted", err, paused, f.requests)
		}
	case <-time.After(time.Second):
		t.Fatal("a cancelled context did not end the pause")
	}
}

// waitCancelled is a cancelled context whose Done channel never fires, so the pause always ends first.
type waitCancelled struct{ context.Context }

func (waitCancelled) Done() <-chan struct{} { return nil }
func (waitCancelled) Err() error            { return context.Canceled }

// Risk: the pause ends and the caller is cancelled at the same moment, the
// pause wins and the second look runs.
func TestWakeStatusWaitCancelledAsGapEnds(t *testing.T) {
	f := newWaitLive(t)
	probes := 0
	f.onProbe(waitRef, func(int) { probes++ })
	err := f.command(waitCancelled{t.Context()})
	if refusalCode(err) != contract.CodeInterrupted || probes != 1 || len(f.gaps) != 1 || f.requests != 0 {
		t.Fatalf("got %v after %d probes, pauses %v and %d requests, want interrupted after one probe", err, probes, f.gaps, f.requests)
	}
}

// The local answer belongs to the command. Callers inside the client keep today's refusal.
func TestWakeStatusWaitIsNotGivenToInternalCallers(t *testing.T) {
	// The call attach's supervisor makes (readWakeStatus).
	t.Run("Client.Call", func(t *testing.T) {
		for name, change := range map[string]func(f *waitLive){
			"live wait":         func(*waitLive) {},
			"corrupt wait file": func(f *waitLive) { waitPlant(f.t, f.local, `{"schema_version":1`) },
		} {
			f := newWaitLive(t)
			if err := f.command(t.Context()); refusalCode(err) != contract.CodeAcknowledgementUnsettled {
				t.Fatalf("%s: the command gave %v on the live fixture", name, err)
			}
			change(f)
			_, err := NewClient(f.local, f.clock).Call(t.Context(), Request{Operation: "wake.status", Conversation: wpConversation})
			if wantRefusal(t, err, contract.CodeCredentialMissing, ""); f.requests != 0 || len(f.gaps) != 1 {
				t.Fatalf("%s: %d requests, pauses %v", name, f.requests, f.gaps)
			}
		}
	})
	// enroll advance saw a saved session, which is gone when it reads the status.
	// record_corrupt is not in its response schema.
	t.Run("enroll advance", func(t *testing.T) {
		f := newWaitLive(t)
		waitPlant(t, f.local, `{"schema_version":1`)
		_, err := NewClient(f.local, f.clock).enrollSession(t.Context(), wpConversation, wpSession, 0)
		if wantRefusal(t, err, contract.CodeCredentialMissing, ""); f.requests != 0 || len(f.gaps) != 0 {
			t.Fatalf("%d requests, pauses %v", f.requests, f.gaps)
		}
	})
}

// Point 2 of the review brief depends on the file keeping its deadline: no read path deletes or rewrites it.
func TestWakeStatusNeverChangesTheWaitFile(t *testing.T) {
	stamp := func(f *waitLive) string {
		info, err := os.Lstat(waitPath(f.local))
		raw, readErr := os.ReadFile(waitPath(f.local))
		if err != nil || readErr != nil {
			f.t.Fatal(err, readErr)
		}
		return info.ModTime().String() + info.Mode().String() + string(raw)
	}
	changes := map[string]func(f *waitLive){"live": func(*waitLive) {}}
	for _, name := range []string{"no attach lock", "deadline passed", "record gone", "record settled", "no pending join"} {
		changes[name] = waitEnded[name]
	}
	for name, change := range changes {
		for _, held := range []bool{true, false} {
			f := newWaitLive(t)
			if held {
				defer f.lock(waitRef)()
			}
			change(f)
			before := stamp(f)
			f.status()
			if after := stamp(f); after != before {
				t.Fatalf("%s (lock held %t): wake status changed the wait file", name, held)
			}
		}
	}
}

// NFR-004: no bearer, nonce or proof in the wait file. status checks stdout and stderr on every run.
func TestAttachWaitHoldsNoSecret(t *testing.T) {
	f := newWaitLive(t)
	f.wantWait(f.status(), AckNeedsAction, waitRef)
	f.status("wake", "status", "--conversation", wpConversation)
	// Each secret is planted where the client keeps one of its kind.
	for _, planted := range []struct{ kind, path, secret string }{
		{"bearer", f.local.bearerFile(), waitBearer},
		{"nonce", f.local.attemptFile(waitRef), waitNonce},
		{"retry key", f.local.attemptFile(waitRef), waitRetry},
		{"proof", f.local.attemptFile("proof00001"), waitProof},
	} {
		raw, err := os.ReadFile(planted.path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(raw, []byte(planted.secret)) {
			t.Fatalf("the fixture holds no planted %s", planted.kind)
		}
	}
	if len(waitSecrets) != 4 {
		t.Fatalf("%d secrets are searched for, want the 4 planted", len(waitSecrets))
	}
	entries, err := os.ReadDir(filepath.Dir(waitPath(f.local)))
	if err != nil || len(entries) != 2 {
		t.Fatalf("attach directory: %v, %v, want the lock and the wait file", entries, err)
	}
	locks := 0
	for _, entry := range entries {
		file, err := os.Open(filepath.Join(filepath.Dir(waitPath(f.local)), entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		// attach holds its lock here, and Windows lets no other handle read a
		// locked file. The lock file is meant to be empty, so its size shows
		// that it holds no secret. The size is asked of the open file, because
		// a directory listing on Windows can give an old one.
		if entry.Name() == wpConversation+".lock" {
			locks++
			info, err := file.Stat()
			if err != nil {
				t.Fatal(err)
			}
			if info.Size() != 0 {
				t.Fatalf("%s holds %d bytes, want an empty lock file", entry.Name(), info.Size())
			}
			continue
		}
		raw, err := io.ReadAll(file)
		if err != nil {
			t.Fatal(err)
		}
		for i, secret := range waitSecrets {
			if bytes.Contains(raw, []byte(secret)) {
				t.Fatalf("%s holds the planted %s", entry.Name(), waitSecretKinds[i])
			}
		}
	}
	if locks != 1 {
		t.Fatalf("%d lock files in the attach directory, want 1", locks)
	}
}

// T011: the text output, checked apart from the JSON.
func TestWakeStatusWaitText(t *testing.T) {
	const head = "acknowledgement_unsettled: The acknowledgement for this conversation is not finished on this machine.\n" +
		"{\n  \"conversation_ref\": \"" + wpConversation + "\",\n  \"state\": \"%s\",\n  \"deadline\": \"2026-12-21T10:30:00.000Z\"\n}\n" +
		"Run the command if one is given. Otherwise wait. attach continues by itself.\n"
	text := []string{"wake", "status", "--conversation", wpConversation}
	t.Run("needs action", func(t *testing.T) {
		f := newWaitLive(t)
		got := f.status(text...)
		want := strings.Replace(head, "%s", AckNeedsAction, 1) + "agent-bus governance acknowledge --attempt " + waitRef + "\n"
		if got.exit != 2 || string(got.stdout) != want || f.requests != 0 {
			t.Fatalf("exit %d, %d requests\n got %q\nwant %q", got.exit, f.requests, got.stdout, want)
		}
	})
	t.Run("saving", func(t *testing.T) {
		f := newWaitLive(t)
		defer f.lock(waitRef)()
		got := f.status(text...)
		want := strings.Replace(head, "%s", AckSaving, 1) + "agent-bus wake status --conversation " + wpConversation + "\n"
		if got.exit != 2 || string(got.stdout) != want || f.requests != 0 {
			t.Fatalf("exit %d, %d requests\n got %q\nwant %q", got.exit, f.requests, got.stdout, want)
		}
	})
}

// Guard: everything else behaves as before, also while a wait is live.
func TestWakeStatusWaitLeavesOtherCallsAlone(t *testing.T) {
	sent := func(t *testing.T, f *waitLive, args ...string) {
		t.Helper()
		got := f.status(append(args, "--json")...)
		if got.exit != 0 || got.Code != contract.CodeOK || f.requests != 1 || len(f.gaps) != 0 {
			t.Fatalf("exit %d, %d requests, pauses %v: %s\nwant the normal request", got.exit, f.requests, f.gaps, got.stdout)
		}
	}
	t.Run("saved session", func(t *testing.T) {
		f := newWaitLive(t)
		f.bearers(func(st *bearerStore) {
			st.Sessions = []sessionEntry{{wpConversation, wpSession, "project", "worker", waitBearer + "-session", ""}}
		})
		sent(t, f, "wake", "status", "--conversation", wpConversation)
	})
	t.Run("by project, as operator", func(t *testing.T) {
		sent(t, newWaitLive(t), "wake", "status", "--project", "project")
	})
	t.Run("by session, as operator", func(t *testing.T) {
		sent(t, newWaitLive(t), "wake", "status", "--session", wpSession)
	})
	// Without a conversation there is no wait to look for.
	t.Run("by project, no operator credential", func(t *testing.T) {
		f := newWaitLive(t)
		f.bearers(func(st *bearerStore) { st.Operator = nil })
		f.wantNoWait(f.status("wake", "status", "--project", "project", "--json"))
		if len(f.gaps) != 0 {
			t.Fatalf("the command paused: %v", f.gaps)
		}
	})
	missing := map[string][]string{
		"message read":                      {"message", "read", "--conversation", wpConversation},
		"governance status":                 {"governance", "status", "--conversation", wpConversation, "--project", "project"},
		"wake status, another conversation": {"wake", "status", "--conversation", "other-conversation"},
		"wake status, no such name":         {"wake", "status", "--conversation", "not/a/name"},
	}
	for name, args := range missing {
		t.Run(name, func(t *testing.T) {
			f := newWaitLive(t)
			var stdout, stderr bytes.Buffer
			exit := MainWithClock(append(args, "--json"), strings.NewReader(""), &stdout, &stderr, nil, f.clock)
			var got struct {
				Code contract.Code
				Data json.RawMessage
			}
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || exit != contract.ExitCode(contract.CodeCredentialMissing) ||
				got.Code != contract.CodeCredentialMissing || string(got.Data) != "null" || f.requests != 0 || len(f.gaps) != 0 {
				t.Fatalf("exit %d, %d requests, pauses %v: %s (%v)\nwant credential_missing", exit, f.requests, f.gaps, stdout.Bytes(), err)
			}
		})
	}
}
