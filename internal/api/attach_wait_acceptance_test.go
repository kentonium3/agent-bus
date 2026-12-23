package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/wake"
)

// End-to-end acceptance of the acknowledgement wait (D113, agent-bus#260):
// the real server handlers, the real client and a running attach.
//
// Every slow-acknowledgement test follows one event order. No step is timed
// against another; each waits for the one before it.
//
//  1. The bus commits the acknowledgement.
//  2. A join poll that was in flight is answered with the conflict, and attach
//     shows that it has received it: its wait file names the join intent.
//  3. 2.5 times the old grace period passes. attach is still running, no
//     session is saved, and no bus request was sent.
//  4. Only then is the reply, or the local save, released.
//
// Before D113 attach ended one attach second after the conflict, so step 2 fails.
//
// No failure message prints a value that attach or the client wrote before
// that value was checked for the fixture's secrets (NFR-004).

const (
	// waitUnit is one attach second in these tests.
	waitUnit = 100 * time.Millisecond
	// waitDelay is the 2.5-second delay of research R7, in attach seconds.
	waitDelay = 5 * waitUnit / 2
	// waitSlack is the upper limit for something that must happen at once. It
	// is generous for slow runners; the order of events does the real checking.
	waitSlack = 2 * time.Second
	// pickUpTarget is the product's target for picking up a saved session
	// (NFR-001). It's measured in real time, so a slow runner can miss it.
	pickUpTarget = time.Second
	// pickUpCeiling fails a pick-up. A runner once paused attach for just over
	// 1 second (agent-bus#359); normal is about 25 ms here and 250 ms at real
	// speed.
	pickUpCeiling = 5 * time.Second
	// waitLook is how often a test looks at local state that sends no signal.
	waitLook = 5 * time.Millisecond

	otherRole         = "reviewer"
	otherConversation = "example-other"
	waitFileSchema    = "urn:agent-bus:contract:local.attach-wait:1"
	waitStatusSchema  = "urn:agent-bus:contract:cli.wake.status.response:1"
	waitNoticeText    = "the acknowledgement for this conversation is not finished on this machine. Run: "
	waitChildEnv      = "AGENT_BUS_ATTACH_WAIT_CHILD"
)

// The tests change directory, so the module is found once, at start-up.
var waitModuleRoot, waitModuleRootErr = load.FindModuleRoot(".")

// waitSchemas compiles the contract schemas that WP01 published.
var waitSchemas = sync.OnceValues(func() (*jsonschema.Compiler, error) {
	if waitModuleRootErr != nil {
		return nil, waitModuleRootErr
	}
	pkg, findings := load.Load(filepath.Join(waitModuleRoot, "docs", "design", "slice-4a-contracts"))
	if len(findings) != 0 {
		return nil, fmt.Errorf("load the contract package: %v", findings)
	}
	return load.NewCompiler(pkg), nil
})

func newAttachWait(t *testing.T) *attachAcceptance {
	t.Helper()
	// These tests hold requests on purpose. The client must not give one up
	// before the test's own time limits do, or the order of events is lost: a
	// gate can be held across several steps, each with its own limit.
	f := newAttachAcceptanceWithTimeout(t, 120, nil)
	f.responseTimeoutSeconds = 4 // the test's time limits stay as in the other attach tests
	// The real default. A short join expiry would end a slow run by itself.
	f.expiry.JoinIntentSeconds = 1800
	return f
}

func (f *attachAcceptance) startWait() *runningAttach {
	f.t.Helper()
	return f.startAttach(false, wake.AttachTiming{Unit: waitUnit})
}

func (f *attachAcceptance) statePath(parts ...string) string {
	f.t.Helper()
	dir, err := platform.ClientStateDir()
	attachMust(f.t, err)
	return filepath.Join(append([]string{dir}, parts...)...)
}

func (f *attachAcceptance) bearersPath() string {
	return filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json")
}

// until looks at local state every few milliseconds, because a file sends no signal.
func (f *attachAcceptance) until(what string, ok func() bool) {
	f.t.Helper()
	limit := time.Now().Add(f.transportBudget())
	for !ok() {
		if time.Now().After(limit) {
			f.t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(waitLook)
	}
}

// valid checks raw against a published contract schema.
func (f *attachAcceptance) valid(schema, what string, raw []byte) {
	f.t.Helper()
	f.noSecret(what, raw) // the schema error below can quote the value
	compiler, err := waitSchemas()
	attachMust(f.t, err)
	compiled, err := compiler.Compile(schema)
	attachMust(f.t, err)
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		f.t.Fatalf("%s is not JSON", what)
	}
	if err := compiled.Validate(instance); err != nil {
		f.t.Fatalf("%s does not match %s: %v", what, schema, err)
	}
}

// know records a secret of this fixture for every later scan.
func (f *attachAcceptance) know(kind, value string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.secrets == nil {
		f.secrets = map[string][]string{"bearer": {wiringBase, wiringOperator}}
	}
	if len(value) >= 16 && !slices.Contains(f.secrets[kind], value) {
		f.secrets[kind] = append(f.secrets[kind], value)
	}
}

// fixtureSecrets collects every secret this fixture really holds, by kind:
// the credentials in the client's store, the nonces attach displayed or a
// journal record keeps, and the launch proofs in the journal. A secret stays
// known for the fixture's lifetime, also after its file or entry is removed.
func (f *attachAcceptance) fixtureSecrets() map[string][]string {
	f.t.Helper()
	f.know("bearer", wiringBase)
	var walk func(kind, key string, value any)
	walk = func(kind, key string, value any) {
		switch value := value.(type) {
		case map[string]any:
			for name, member := range value {
				if text, ok := member.(string); ok && name == key {
					f.know(kind, text)
				}
				walk(kind, key, member)
			}
		case []any:
			for _, item := range value {
				walk(kind, key, item)
			}
		}
	}
	if f.local != nil { // a fixture with a client
		if raw, err := platform.ReadFile(f.bearersPath()); err == nil {
			var store any
			attachMust(f.t, json.Unmarshal(raw, &store))
			walk("bearer", "bearer", store)
		}
		records, _ := filepath.Glob(f.statePath("attempts", "*.json"))
		for _, path := range records {
			raw, err := platform.ReadFile(path)
			if err != nil {
				continue // settled meanwhile
			}
			var record any
			if json.Unmarshal(raw, &record) == nil {
				walk("nonce", "channel_nonce", record)
				walk("proof", "launch_proof", record)
			}
		}
	}
	f.mu.Lock()
	var shown []string
	for _, p := range f.attaches {
		for _, message := range p.messages {
			shown = append(shown, message.Params.Meta.Nonce)
		}
	}
	f.mu.Unlock()
	for _, nonce := range shown {
		f.know("nonce", nonce)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	secrets := make(map[string][]string)
	for kind, values := range f.secrets {
		secrets[kind] = slices.Clone(values)
	}
	return secrets
}

// secretKind names the kind of the first fixture secret that an output shows:
// "bearer", "nonce" or "proof". It is empty when no output shows one.
func (f *attachAcceptance) secretKind(outputs ...[]byte) string {
	f.t.Helper()
	secrets := f.fixtureSecrets()
	for _, kind := range []string{"bearer", "nonce", "proof"} {
		for _, value := range secrets[kind] {
			for _, output := range outputs {
				if bytes.Contains(output, []byte(value)) {
					return kind
				}
			}
		}
	}
	return ""
}

// noSecret fails if an output shows a bearer, nonce or proof of this fixture
// (NFR-004). The failure names the kind and never prints the value. It runs
// on the raw bytes before any check whose failure prints them.
func (f *attachAcceptance) noSecret(what string, outputs ...[]byte) {
	f.t.Helper()
	if kind := f.secretKind(outputs...); kind != "" {
		f.t.Fatalf("%s shows a %s of this fixture", what, kind)
	}
}

// redacted returns text for a failure message, with each fixture secret
// replaced by its kind.
func (f *attachAcceptance) redacted(text string) string {
	f.t.Helper()
	for kind, values := range f.fixtureSecrets() {
		for _, value := range values {
			text = strings.ReplaceAll(text, value, "["+kind+" withheld]")
		}
	}
	return text
}

// plantProof puts a launch proof where the client keeps one: in the journal
// record of a join, here of another conversation.
func (f *attachAcceptance) plantProof() {
	f.t.Helper()
	proof, err := cli.GenerateSecret()
	attachMust(f.t, err)
	f.know("proof", proof)
	key, err := cli.GenerateSecret()
	attachMust(f.t, err)
	body, err := json.Marshal(map[string]any{"schema_version": 1, "conversation_ref": otherConversation, "launch_proof": proof})
	attachMust(f.t, err)
	digest, err := contract.IntentSHA256("session.join", body)
	attachMust(f.t, err)
	at := contract.FormatTime(f.clock.Now())
	raw, err := json.Marshal(map[string]any{
		"schema_version": 1, "attempt": "exampleproof", "operation": "session.join", "retry_key": key, "state": "sent",
		"scope":         map[string]any{"origin": testOrigin, "conversation_ref": otherConversation, "project": nil, "session": nil},
		"intent":        map[string]any{"method": "POST", "path": "/v1/session/join", "body": json.RawMessage(body)},
		"intent_sha256": digest, "created_at": at, "updated_at": at,
		"local": map[string]any{"channel_nonce": nil, "secret_out": nil, "registration_secret_file": nil, "registration_secret_sha256": nil},
	})
	attachMust(f.t, err)
	path := f.statePath("attempts", "exampleproof.json")
	attachMust(f.t, ownerOnlyDirs(filepath.Dir(path)))
	attachMust(f.t, platform.WriteAtomic(path, raw, 0600))
}

// ownerOnlyDirs makes path and its missing parents the way the client makes
// its own directories: owner-only. os.MkdirAll won't do. On Windows its
// directory inherits the access list of its parent, and the client refuses
// that directory as unsafe. A directory that exists is left as it is.
func ownerOnlyDirs(path string) error {
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := ownerOnlyDirs(filepath.Dir(path)); err != nil {
		return err
	}
	if err := platform.CreateOwnerOnlyDir(path); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}

// waitRecord is the wait file as attach wrote it, read by the field names of
// the contract and not through the client's own reader.
type waitRecord struct {
	raw          []byte
	Version      int    `json:"schema_version"`
	Conversation string `json:"conversation_ref"`
	Intent       string `json:"intent"`
	Attempt      string `json:"attempt"`
	Deadline     string `json:"deadline"`
	Waiting      bool   `json:"waiting"`
}

func (r waitRecord) command() string {
	return "agent-bus governance acknowledge --attempt " + r.Attempt
}

func (r waitRecord) deadline(t *testing.T) time.Time {
	t.Helper()
	at, err := contract.ParseTime(r.Deadline)
	attachMust(t, err)
	return at
}

// waitFile reads the bytes of the wait file. Only a file that does not exist
// is "not found". The reader lets attach replace or remove the file meanwhile,
// on Windows too.
func (f *attachAcceptance) waitFile() (waitRecord, bool) {
	f.t.Helper()
	raw, err := platform.ReadFile(f.statePath("attach", attachConversation+".wait"))
	if errors.Is(err, os.ErrNotExist) {
		return waitRecord{}, false
	}
	if err != nil {
		f.t.Fatal("the wait file could not be read")
	}
	record := waitRecord{raw: raw}
	if json.Unmarshal(raw, &record) != nil {
		f.t.Fatal("the wait file is not JSON")
	}
	return record, true
}

// wantWaitFile requires the file to say exactly this, once attach has written it.
func (f *attachAcceptance) wantWaitFile(what, intent, attempt string, deadline time.Time, waiting bool) waitRecord {
	f.t.Helper()
	var got waitRecord
	var found bool
	limit := time.Now().Add(f.transportBudget())
	for {
		got, found = f.waitFile()
		if found && got.Intent == intent && got.Attempt == attempt && got.Deadline == contract.FormatTime(deadline) && got.Waiting == waiting {
			break
		}
		if time.Now().After(limit) {
			f.noSecret("the wait file", got.raw)
			f.t.Fatalf("%s: the wait file is found=%t intent=%s attempt=%s deadline=%s waiting=%t, want intent=%s attempt=%s deadline=%s waiting=%t",
				what, found, got.Intent, got.Attempt, got.Deadline, got.Waiting, intent, attempt, contract.FormatTime(deadline), waiting)
		}
		time.Sleep(waitLook)
	}
	f.valid(waitFileSchema, "the wait file", got.raw)
	f.noSecret("the wait file", got.raw)
	return got
}

func (f *attachAcceptance) session() string {
	f.t.Helper()
	state, err := f.local.ReadConversation(attachConversation)
	attachMust(f.t, err)
	return state.Session
}

// cliAnswer is what one agent-bus command printed.
type cliAnswer struct {
	exit           int
	stdout, stderr []byte
	Code           contract.Code
	Status         string
	Data           json.RawMessage
	NextStep       struct {
		Text    string
		Command *string
	} `json:"next_step"`
}

func (a cliAnswer) command() string {
	if a.NextStep.Command == nil {
		return ""
	}
	return *a.NextStep.Command
}

func (a cliAnswer) waitData() (data struct {
	Conversation string `json:"conversation_ref"`
	State        string
	Deadline     string
}) {
	_ = json.Unmarshal(a.Data, &data)
	return data
}

// runCLI runs args through the real argument parser, on the given clock, and
// asks for the JSON envelope. It is safe off the test goroutine.
func runCLI(clock platform.Clock, args ...string) cliAnswer {
	answer := runExact(clock, append(slices.Clone(args), "--json")...)
	_ = json.Unmarshal(answer.stdout, &answer)
	return answer
}

// runExact runs exactly args, with nothing added.
func runExact(clock platform.Clock, args ...string) cliAnswer {
	var stdout, stderr bytes.Buffer
	answer := cliAnswer{exit: cli.MainWithClock(args, nil, &stdout, &stderr, nil, clock)}
	answer.stdout, answer.stderr = stdout.Bytes(), stderr.Bytes()
	return answer
}

func (f *attachAcceptance) checkCLI(answer cliAnswer) cliAnswer {
	f.t.Helper()
	f.noSecret("the command output", answer.stdout, answer.stderr)
	if answer.Code == "" {
		f.t.Fatalf("the command printed no envelope (exit %d)", answer.exit)
	}
	if answer.exit != contract.ExitCode(answer.Code) {
		f.t.Fatalf("the command exited %d with code %s", answer.exit, answer.Code)
	}
	return answer
}

// cli runs one command as the agent would, on the fixture's clock.
func (f *attachAcceptance) cli(args ...string) cliAnswer {
	f.t.Helper()
	return f.checkCLI(runCLI(f.clock, args...))
}

// commandArgs splits a command that an answer or notification gave.
func (f *attachAcceptance) commandArgs(command string) []string {
	f.t.Helper()
	args := strings.Fields(command)
	if len(args) < 2 || args[0] != "agent-bus" {
		f.t.Fatal("the next step is not an agent-bus command")
	}
	return args[1:]
}

// returned runs the command that an answer or notification gave, and reads its envelope.
func (f *attachAcceptance) returned(command string) cliAnswer {
	f.t.Helper()
	return f.cli(f.commandArgs(command)...)
}

// displayed runs exactly the command that was displayed, as the agent would
// type it: no argument is added, so there is no envelope to read.
func (f *attachAcceptance) displayed(command string) (exit int) {
	f.t.Helper()
	answer := runExact(f.clock, f.commandArgs(command)...)
	f.noSecret("the command output", answer.stdout, answer.stderr)
	return answer.exit
}

func (f *attachAcceptance) status() cliAnswer {
	f.t.Helper()
	return f.cli("wake", "status", "--conversation", attachConversation)
}

// wantReported requires the status answer for a wait in the given state.
func (f *attachAcceptance) wantReported(state string, file waitRecord) cliAnswer {
	f.t.Helper()
	answer := f.status()
	data := answer.waitData()
	command := "agent-bus wake status --conversation " + attachConversation
	if state == cli.AckNeedsAction {
		command = file.command()
	}
	if answer.exit != 2 || answer.Code != contract.CodeAcknowledgementUnsettled || answer.Status != "refused" ||
		data.Conversation != attachConversation || data.State != state || data.Deadline != file.Deadline || answer.command() != command {
		f.t.Fatalf("wake status answered exit=%d code=%s status=%s state=%s deadline=%s command=%q, want the %s wait until %s with %q",
			answer.exit, answer.Code, answer.Status, data.State, data.Deadline, answer.command(), state, file.Deadline, command)
	}
	f.valid(waitStatusSchema, "the wake status answer", answer.stdout)
	return answer
}

// wantNotReported requires the answer the command gives with no wait to report.
func (f *attachAcceptance) wantNotReported(what string, answer cliAnswer, want contract.Code) {
	f.t.Helper()
	if answer.Code != want || answer.exit != contract.ExitCode(want) {
		f.t.Fatalf("%s: wake status answered %s (exit %d), want %s and no wait", what, answer.Code, answer.exit, want)
	}
	f.valid(waitStatusSchema, "the wake status answer", answer.stdout)
}

// cliRun is a command running beside the test.
type cliRun struct {
	done   chan struct{}
	answer cliAnswer
}

// cliStart starts one command on the fixture's clock and does not wait for it.
func (f *attachAcceptance) cliStart(args ...string) *cliRun {
	f.t.Helper()
	run := &cliRun{done: make(chan struct{})}
	go func() {
		defer close(run.done)
		run.answer = runCLI(f.clock, args...)
	}()
	// Registered after the gates, so it runs first: open them, or the command never ends.
	f.t.Cleanup(func() {
		f.releaseGates()
		select {
		case <-run.done:
		case <-time.After(f.transportBudget()):
			f.t.Error("a command started by the test did not end")
		}
	})
	return run
}

func (f *attachAcceptance) finished(run *cliRun) cliAnswer {
	f.t.Helper()
	select {
	case <-run.done:
	case <-time.After(f.transportBudget()):
		f.t.Fatal("timed out waiting for the command to end")
	}
	return f.checkCLI(run.answer)
}

func (f *attachAcceptance) releaseGates() {
	f.mu.Lock()
	gates := slices.Clone(f.gates)
	f.mu.Unlock()
	for _, g := range gates {
		g.release()
	}
}

// heldBy waits for the first request the gate holds that arrived at or after
// place from in the recorder's history.
func (f *attachAcceptance) heldBy(g *attachGate, from int, what string) attachRequest {
	f.t.Helper()
	var held attachRequest
	f.until(what, func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		for _, r := range g.held {
			if r.seq >= from {
				held = r
				return true
			}
		}
		return false
	})
	return held
}

// lockHeld reports whether some process holds the lock file at path.
func (f *attachAcceptance) lockHeld(path string) bool {
	f.t.Helper()
	held, err := platform.LockHeld(path)
	attachMust(f.t, err)
	return held
}

func (f *attachAcceptance) credentialLock() string { return f.bearersPath() + ".lock" }

func (f *attachAcceptance) attemptLock(ref string) string {
	return f.statePath("attempt-locks", ref+".lock")
}

// holdSave lets the acknowledgement's reply reach the client and stops that
// client inside its save. To save a session whose acknowledgement carried a
// nonce, the client takes the credential lock and then the conversation's
// nonce lock, and publishes the session only after both. The test holds the
// nonce lock, so the client is seen to stop while it holds the credential
// lock: it has read the reply and reached the save, which can't finish.
func (f *attachAcceptance) holdSave(reply func()) (release func()) {
	f.t.Helper()
	if f.lockHeld(f.credentialLock()) {
		f.t.Fatal("the credential lock is held before the reply is released")
	}
	path := f.statePath("channel", attachConversation+".nonce.lock")
	attachMust(f.t, ownerOnlyDirs(filepath.Dir(path)))
	unlock, err := platform.Lock(path)
	attachMust(f.t, err)
	release = sync.OnceFunc(func() { _ = unlock() })
	f.t.Cleanup(release)
	reply()
	f.until("the acknowledging client to reach the save", func() bool { return f.lockHeld(f.credentialLock()) })
	return release
}

func acknowledgeArgs(intent, digest, nonce string) []string {
	args := []string{"governance", "acknowledge", "--conversation", attachConversation, "--intent", intent, "--digest", digest}
	if nonce != "" {
		args = append(args, "--channel-nonce", nonce)
	}
	return args
}

func acknowledgement(r attachRequest) bool { return r.path == acknowledgePath }

// ackRecord finds the journal record of the acknowledgement of intent.
func (f *attachAcceptance) ackRecord(intent string) (path string, record map[string]json.RawMessage, found bool) {
	f.t.Helper()
	paths, err := filepath.Glob(f.statePath("attempts", "*.json"))
	attachMust(f.t, err)
	for _, candidate := range paths {
		raw, err := platform.ReadFile(candidate)
		if err != nil {
			continue
		}
		var fields map[string]json.RawMessage
		var request struct{ Body struct{ Intent string } }
		if json.Unmarshal(raw, &fields) != nil || string(fields["operation"]) != `"governance.acknowledge"` ||
			json.Unmarshal(fields["intent"], &request) != nil || request.Body.Intent != intent {
			continue
		}
		if found {
			f.t.Fatalf("two acknowledgement records name intent %s", intent)
		}
		path, record, found = candidate, fields, true
	}
	return path, record, found
}

func ackRef(path string) string { return strings.TrimSuffix(filepath.Base(path), ".json") }

func (f *attachAcceptance) recordCreated(ref string) time.Time {
	f.t.Helper()
	raw, err := platform.ReadFile(f.statePath("attempts", ref+".json"))
	attachMust(f.t, err)
	var record struct {
		Created string `json:"created_at"`
	}
	attachMust(f.t, json.Unmarshal(raw, &record))
	at, err := contract.ParseTime(record.Created)
	attachMust(f.t, err)
	return at
}

// recordChange is what a test does to the acknowledgement's record, and to
// nothing else, between the commit and the conflict.
type recordChange string

const (
	recordKept              recordChange = "waits"
	recordRemoved           recordChange = "record_removed"
	recordOtherConversation recordChange = "record_of_another_conversation"
	recordOtherIntent       recordChange = "record_of_another_intent"
	pendingJoinRemoved      recordChange = "pending_join_removed"
)

func (f *attachAcceptance) change(change recordChange, intent string) {
	f.t.Helper()
	f.fixtureSecrets() // what the change removes stays known to the scans
	if change == recordKept {
		return
	}
	// The client marks its record as sent after the request has left, which
	// can be after the bus has committed. Wait for that write: it would undo
	// the change.
	var path string
	var record map[string]json.RawMessage
	f.until("the acknowledging client to mark its record as sent", func() bool {
		var found bool
		path, record, found = f.ackRecord(intent)
		return found && string(record["state"]) == `"sent"`
	})
	rewrite := func() {
		raw, err := json.Marshal(record)
		attachMust(f.t, err)
		attachMust(f.t, platform.WriteAtomic(path, raw, 0600))
	}
	switch change {
	case recordRemoved:
		attachMust(f.t, os.Remove(path))
	case recordOtherConversation:
		var scope map[string]json.RawMessage
		attachMust(f.t, json.Unmarshal(record["scope"], &scope))
		scope["conversation_ref"] = json.RawMessage(`"` + otherConversation + `"`)
		record["scope"], _ = json.Marshal(scope)
		rewrite()
	case recordOtherIntent:
		var request, body map[string]json.RawMessage
		attachMust(f.t, json.Unmarshal(record["intent"], &request))
		attachMust(f.t, json.Unmarshal(request["body"], &body))
		body["intent"] = json.RawMessage(`"j-` + strings.Repeat("0", 26) + `"`)
		request["body"], _ = json.Marshal(body)
		digest, err := contract.IntentSHA256("governance.acknowledge", request["body"])
		attachMust(f.t, err)
		record["intent"], _ = json.Marshal(request)
		record["intent_sha256"], _ = json.Marshal(digest)
		rewrite()
	case pendingJoinRemoved:
		f.editPending(func(pending []map[string]any) []map[string]any {
			return slices.DeleteFunc(pending, func(entry map[string]any) bool { return entry["intent"] == intent })
		})
	}
}

// editPending rewrites the pending credentials of the fixture's own store.
func (f *attachAcceptance) editPending(edit func([]map[string]any) []map[string]any) {
	f.t.Helper()
	f.fixtureSecrets() // what the edit removes stays known to the scans
	raw, err := platform.ReadFile(f.bearersPath())
	attachMust(f.t, err)
	var store map[string]json.RawMessage
	attachMust(f.t, json.Unmarshal(raw, &store))
	var pending []map[string]any
	attachMust(f.t, json.Unmarshal(store["pending"], &pending))
	store["pending"], err = json.Marshal(edit(pending))
	attachMust(f.t, err)
	raw, err = json.Marshal(store)
	attachMust(f.t, err)
	attachMust(f.t, platform.WriteAtomic(f.bearersPath(), raw, 0600))
}

func pendingJoin(attempt, intent, role, candidate string) map[string]any {
	return map[string]any{"attempt": attempt, "kind": "session", "intent": intent, "conversation_ref": attachConversation,
		"scope": map[string]string{"project": wiringProject, "role": role}, "bearer": candidate, "replaces_session": nil}
}

// postJoin starts a join of the attach conversation with its own credential.
func (f *attachAcceptance) postJoin(key, role, candidate string) core.IntentView {
	f.t.Helper()
	var joined attachResult
	f.ok(f.post("session/join", wiringBase, key, map[string]any{
		"conversation_ref": attachConversation, "project": wiringProject, "role": role,
		"workspace_ref": f.workspace(), "bearer_sha256": wiringHash(candidate),
	}), 200, &joined)
	if joined.Intent.ID == "" || joined.Intent.State != "awaiting_acknowledgement" {
		f.t.Fatalf("the fixture join for %s is %s", role, joined.Intent.State)
	}
	return joined.Intent
}

func (p *runningAttach) ended() bool {
	select {
	case <-p.exited:
		return true
	default:
		return false
	}
}

// attachEnd is how an attach ended: its exit code and its terminal report (D100).
type attachEnd struct {
	exit    int
	at      time.Time
	code    contract.Code
	content string
	message string
	step    string
	raw     string
}

// end waits for attach to end by itself and returns its terminal report.
// waiting, when set, is told at once if attach starts a wait instead.
func (p *runningAttach) end(what string, waiting func(waitRecord)) attachEnd {
	p.f.t.Helper()
	limit := time.Now().Add(p.f.transportBudget())
	for !p.ended() {
		if waiting != nil {
			if record, found := p.f.waitFile(); found && record.Waiting {
				p.f.noSecret("the wait file", record.raw) // the callback may print parts of it
				waiting(record)
			}
		}
		if time.Now().After(limit) {
			p.f.t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(waitLook)
	}
	select {
	case <-p.drained:
	case <-time.After(p.f.transportBudget()):
		p.f.t.Fatal("timed out reading the output of an attach that ended")
	}
	end := attachEnd{exit: p.code, at: p.exitedAt}
	p.f.mu.Lock()
	for _, message := range p.messages {
		if meta := message.Params.Meta; message.Method == launcher.ClaudeChannelMethod && meta.Code != "" && meta.NextStep != "" {
			end.code, end.content, end.message, end.step, end.raw = contract.Code(meta.Code), message.Params.Content, meta.Message, meta.NextStep, message.raw
		}
	}
	p.f.mu.Unlock()
	// Every caller may print parts of the report.
	p.f.noSecret("the terminal report", []byte(end.raw), []byte(p.stderrText()))
	return end
}

func (p *runningAttach) stderrText() string {
	p.f.mu.Lock()
	defer p.f.mu.Unlock()
	return p.stderr.String()
}

// wantEnd requires exit 2 and the terminal report of code with the given next
// step, on the channel and on stderr.
func (p *runningAttach) wantEnd(end attachEnd, code contract.Code, step string) {
	p.f.t.Helper()
	text := string(code) + ": " + contract.Message(code) + " Next: " + step
	if end.exit != 2 || end.code != code || end.content != "agent-bus: "+text || end.message != contract.Message(code) || end.step != step {
		p.f.t.Fatalf("attach ended with exit %d and the report %q, want exit 2 and %q", end.exit, end.content, "agent-bus: "+text)
	}
	if !strings.Contains(p.stderrText(), "agent-bus: "+text+"\n") {
		p.f.t.Fatalf("the diagnostic does not say %q", text)
	}
}

// notices returns the needs-action notifications attach sent (D113).
func (p *runningAttach) notices() []attachMessage {
	p.f.mu.Lock()
	defer p.f.mu.Unlock()
	var notices []attachMessage
	for _, message := range p.messages {
		if message.Method == launcher.ClaudeChannelMethod && message.Params.Meta.Code == string(contract.CodeAcknowledgementUnsettled) {
			notices = append(notices, message)
		}
	}
	return notices
}

// wantOneNotice requires exactly one needs-action notification, on the
// channel and on stderr, naming the replay command of the record.
func (p *runningAttach) wantOneNotice(file waitRecord) attachMessage {
	p.f.t.Helper()
	p.await("the needs-action notification", func() bool {
		return slices.ContainsFunc(p.messages, func(message attachMessage) bool {
			return message.Params.Meta.Code == string(contract.CodeAcknowledgementUnsettled)
		})
	})
	notices := p.notices()
	for _, notice := range notices {
		p.f.noSecret("the needs-action notification", []byte(notice.raw), []byte(p.stderrText()))
	}
	if len(notices) != 1 {
		p.f.t.Fatalf("attach sent %d needs-action notifications, want 1", len(notices))
	}
	notice, text := notices[0], waitNoticeText+file.command()
	meta := notice.Params.Meta
	if notice.Params.Content != "agent-bus: "+text || meta.Conversation != attachConversation || meta.Deadline != file.Deadline || meta.Command != file.command() {
		p.f.t.Fatalf("the notification says %q for %s until %s with %q, want %q until %s",
			notice.Params.Content, meta.Conversation, meta.Deadline, meta.Command, text, file.Deadline)
	}
	if lines := strings.Count(p.stderrText(), "agent-bus: "+text+"\n"); lines != 1 {
		p.f.t.Fatalf("the diagnostic names the replay command %d times, want once", lines)
	}
	return notice
}

// wantReply is the reply a join poll must get: its code, and the intent and
// state it names. A test can't pass on a different reply from the one it names.
type wantReply struct {
	code          contract.Code
	intent, state string
}

var plainConflict = wantReply{code: contract.CodeStateConflict}

func (want wantReply) check(t *testing.T, what string, r attachRequest) {
	t.Helper()
	if r.code != want.code || r.data.Intent.ID != want.intent || r.data.Intent.State != want.state {
		t.Fatalf("%s was answered %s naming intent %q in state %q, want %s naming %q in state %q",
			what, r.code, r.data.Intent.ID, r.data.Intent.State, want.code, want.intent, want.state)
	}
}

// answered waits for the bus to answer poll, the very request a gate held
// while the bus changed, and requires the named reply to that request.
func (p *runningAttach) answered(poll attachRequest, want wantReply) attachRequest {
	p.f.t.Helper()
	if poll.seq < p.first || !poll.read() {
		p.f.t.Fatal("the held request is not a join poll of this attach")
	}
	var got attachRequest
	p.awaitWithin(p.joinPollBudget(), "the bus to answer the held join poll", func() bool {
		got = p.f.requests[poll.seq]
		return !got.completedAt.IsZero()
	})
	want.check(p.f.t, "the held join poll", got)
	return got
}

// firstAnswer is for an attach that started after the bus changed: its first
// join poll must get the named reply.
func (p *runningAttach) firstAnswer(want wantReply) attachRequest {
	p.f.t.Helper()
	got := p.joinRead(1)
	want.check(p.f.t, "the first join poll", got)
	return got
}

// waitsOn returns once attach waits on the unfinished acknowledgement of
// intent. Its wait file is the evidence that it has received the conflict;
// the old grace period is counted from here, never from the server's side.
// An attach that ends instead did not wait: the conflict ended it while the
// session was still unsaved, which is the defect of agent-bus#260.
func (p *runningAttach) waitsOn(intent string) waitRecord {
	p.f.t.Helper()
	limit := time.Now().Add(p.joinPollBudget())
	for {
		if record, found := p.f.waitFile(); found && record.Waiting && record.Intent == intent {
			p.f.valid(waitFileSchema, "the wait file", record.raw)
			p.f.noSecret("the wait file", record.raw)
			return record
		}
		if p.ended() {
			end := p.end("attach to end", nil)
			p.f.t.Fatalf("attach ended with %s (exit %d) on the conflict, before the session was saved: it did not wait on the unfinished acknowledgement",
				end.code, end.exit)
		}
		if time.Now().After(limit) {
			p.f.t.Fatalf("timed out waiting for attach to wait on intent %s", intent)
		}
		time.Sleep(waitLook)
	}
}

// outlastsGrace lets 2.5 times the old grace period pass and requires attach
// to be still running, with no session saved and no bus request sent (NFR-003).
func (p *runningAttach) outlastsGrace() {
	p.f.t.Helper()
	before := requestCount(p.f)
	time.Sleep(waitDelay)
	if p.ended() {
		end := p.end("attach to end", nil)
		p.f.t.Fatalf("attach ended with %s (exit %d) during the wait, before the session was saved", end.code, end.exit)
	}
	if p.f.session() != "" {
		p.f.t.Fatal("the session was saved while the test held it back: the test delayed nothing")
	}
	if sent := requestCount(p.f) - before; sent != 0 {
		p.f.t.Fatalf("%d bus requests were sent during the wait, want 0", sent)
	}
}

// picksUp runs release, which lets the session be saved, and returns the
// saved session with the first moment at which it was seen saved.
//
// From the conflict until the session is saved, attach must send no bus
// request at all (NFR-003); allowed names the requests the test itself sends
// in that time. Once the session is saved, the same attach must send its
// first request as that session. The target is 1 second (NFR-001): a slower
// pick-up is logged, and one over pickUpCeiling fails. The session is seen
// unsaved before the release. A watcher then brackets the save between its
// last unsaved look and its first saved look. The time counts from the first
// saved look, so a stalled test goroutine is not charged to attach.
func (p *runningAttach) picksUp(candidate string, conflict attachRequest, allowed func(attachRequest) bool, release func()) (session string, saved time.Time) {
	p.f.t.Helper()
	start := requestCount(p.f)
	type sighting struct {
		session       string
		unsaved, seen time.Time
		err           error
	}
	unsaved := time.Now()
	if p.f.session() != "" {
		p.f.t.Fatal("the session was saved before the test released it")
	}
	seen := make(chan sighting, 1)
	ctx, cancel := context.WithTimeout(p.f.t.Context(), p.joinPollBudget())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			at := time.Now()
			state, err := p.f.local.ReadConversation(attachConversation)
			if err != nil || state.Session != "" {
				seen <- sighting{state.Session, unsaved, time.Now(), err}
				return
			}
			unsaved = at
			time.Sleep(time.Millisecond)
		}
		seen <- sighting{}
	}()
	release()
	got := <-seen
	attachMust(p.f.t, got.err)
	if got.session == "" {
		p.f.t.Fatal("the session was not saved after the release")
	}
	for _, r := range requestWindow(p.f, 0) {
		if r.arrivedAt.After(conflict.completedAt) && r.arrivedAt.Before(got.unsaved) && (allowed == nil || !allowed(r)) {
			p.f.t.Fatalf("a bus request (%s %s) was sent %s after the conflict, while the session was not saved: want none during the wait",
				r.method, r.path, r.arrivedAt.Sub(conflict.completedAt).Round(time.Millisecond))
		}
	}
	var first attachRequest
	p.await("the first request of the same attach as the saved session", func() bool {
		for _, r := range p.f.requests[start:] {
			if r.bearerHash == candidate {
				first = r
				return true
			}
		}
		return false
	})
	switch took, atMost := first.arrivedAt.Sub(got.seen), first.arrivedAt.Sub(got.unsaved); {
	case took > pickUpCeiling:
		p.f.t.Fatalf("attach picked the session up %s after it was seen saved, want at most %s (the target is %s)", took, pickUpCeiling, pickUpTarget)
	case took > pickUpTarget:
		p.f.t.Logf("attach picked the session up %s after it was seen saved, over the %s target: a slow runner, or attach got slower", took, pickUpTarget)
	case atMost > pickUpTarget:
		// The save is somewhere in the bracket, and the bracket is too wide to decide.
		p.f.t.Logf("the pick-up came %s after the last unsaved look and %s after the first saved look: the test goroutine stalled, so this run doesn't show whether the %s target was met",
			atMost, took, pickUpTarget)
	}
	return got.session, got.seen
}

// readyAfter requires readiness of the adopted session. A process that
// displayed the nonce the acknowledgement carried is confirmed by it. One
// that displayed none, as after a restart, prompts, and the channel is then
// confirmed in the normal way.
func (p *runningAttach) readyAfter(start int, saved time.Time, session, candidate string, shown bool) {
	p.f.t.Helper()
	if shown {
		p.assertReady(start, p.readinessCutoff(saved), session, candidate)
		return
	}
	challenge := p.notification("", "", "Confirm this wake channel by running:")
	if challenge.Params.Meta.Nonce == "" {
		p.f.t.Fatal("an attach that displayed no nonce did not ask for a channel confirmation")
	}
	if slices.ContainsFunc(requestWindow(p.f, start), func(r attachRequest) bool {
		return r.path == observationPath && r.body.Subject == "wake_readiness"
	}) {
		p.f.t.Fatal("attach reported readiness before the channel was confirmed")
	}
	confirmed := time.Now()
	if wake.Main([]string{"attach", "--conversation", attachConversation, "--channel-nonce", challenge.Params.Meta.Nonce},
		nil, io.Discard, io.Discard) != 0 {
		p.f.t.Fatal("the channel confirmation failed")
	}
	p.assertReady(start, p.readinessCutoff(confirmed), session, candidate)
}

// stopsClean requires that only the provider ended this attach.
func (p *runningAttach) stopsClean() {
	p.f.t.Helper()
	if p.ended() {
		p.f.t.Fatalf("attach ended by itself with exit %d", p.code)
	}
	p.stop()
	if p.code != 0 {
		p.f.t.Fatalf("attach exited %d when the provider closed it, want 0", p.code)
	}
}

// slowAck is one case of T019: an attach whose acknowledgement will be slow.
type slowAck struct {
	attachMint
	// save holds the local save once the reply has arrived; otherwise the reply
	// is held. attach itself takes the credential lock when it handles a join
	// reply, and a stalled lock is not what is tested here. So the reply is held
	// until attach waits, and only then does the save take over as the barrier:
	// the reply arrives, and the save is held for the whole old grace period.
	save bool
	// polls, when the case needs a poll in flight before it is built, already holds p's join polls.
	polls *attachGate
	// pin and hash are what the poll in flight must carry: the intent it asks
	// about and its candidate credential. An empty pin means the case's intent;
	// an empty hash is not checked.
	pin, hash string
	// conflict is the reply that poll must get once the bus has committed.
	conflict wantReply
	// shown says that p displayed the nonce the acknowledgement carries.
	shown bool
	// restart stops p after the acknowledgement was sent and starts the attach that must survive.
	restart bool
}

// heldPoll waits for the gate to hold a join poll of p and requires it to be
// the poll the case is about.
func (c slowAck) heldPoll(f *attachAcceptance, p *runningAttach, polls *attachGate) attachRequest {
	f.t.Helper()
	poll := f.heldBy(polls, p.first, "a join poll in flight")
	pin := c.pin
	if pin == "" {
		pin = c.intent
	}
	if poll.body.Pin != pin || c.hash != "" && poll.body.Hash != c.hash {
		f.t.Fatal("the join poll in flight does not ask about the case's intent with its candidate credential")
	}
	return poll
}

// run drives one slow acknowledgement through the four steps. With a record
// change, attach has no unfinished acknowledgement of its own and must end as
// it did before D113 (FR-003, FR-004, SC-004).
func (c slowAck) run(t *testing.T, f *attachAcceptance, change recordChange) {
	t.Helper()
	p := c.p
	polls := c.polls
	if polls == nil {
		polls = f.gate(true, attachRequest.read)
	}
	poll := c.heldPoll(f, p, polls)
	acks := f.gate(false, acknowledgement)

	// 1. The bus commits the acknowledgement.
	var sent *cliRun
	if c.tool != 0 {
		p.callAcknowledgeTool(c.tool, c.intent, c.digest, c.nonce)
	} else {
		sent = f.cliStart(acknowledgeArgs(c.intent, c.digest, c.nonce)...)
	}
	commit := f.heldBy(acks, 0, "the bus to commit the acknowledgement")
	if commit.status != 200 || commit.code != contract.CodeOK || commit.data.Intent.ID != c.intent ||
		commit.data.Intent.State != "joined" || commit.data.Session.ID == "" {
		t.Fatalf("the bus answered the acknowledgement %s for intent %s in state %s", commit.code, commit.data.Intent.ID, commit.data.Intent.State)
	}
	if c.restart {
		// The first attach's poll is dropped with it. The poll that gets the
		// conflict is the new process's own.
		p.stop()
		p = f.startWait()
		poll = c.heldPoll(f, p, polls)
	}
	f.change(change, c.intent)

	// 2. The join poll in flight gets the conflict.
	polls.release()
	conflict := p.answered(poll, c.conflict)
	if change != recordKept {
		end := p.end("attach to end on a conflict that is not its own acknowledgement", func(file waitRecord) {
			t.Fatalf("attach waits on intent %s, though this machine does not hold both its pending join and its unfinished acknowledgement", file.Intent)
		})
		p.wantEnd(end, c.conflict.code, contract.NextStepText(c.conflict.code))
		if took := end.at.Sub(conflict.completedAt); took > waitUnit+waitSlack {
			t.Fatalf("attach ended %s after the conflict; before D113 it ended one attach second (%s) after it", took, waitUnit)
		}
		if _, found := f.waitFile(); found {
			t.Fatal("attach left a wait file for a conflict it did not wait on")
		}
		if len(p.notices()) != 0 {
			t.Fatal("attach sent a needs-action notification for a conflict it did not wait on")
		}
		return
	}
	file := p.waitsOn(c.intent)
	release := acks.release
	if c.save {
		release = f.holdSave(acks.release)
	}

	// 3. The old grace period passes 2.5 times over.
	p.outlastsGrace()
	if c.save && !f.lockHeld(f.credentialLock()) {
		t.Fatal("the acknowledging client left the save while the test held it")
	}

	// 4. Only now is the reply, or the save, released.
	start := requestCount(f)
	session, saved := p.picksUp(c.candidate, conflict, nil, release)
	if sent != nil {
		if answer := f.finished(sent); answer.Code != contract.CodeOK {
			t.Fatalf("the acknowledgement ended with %s", answer.Code)
		}
	} else if reply := p.toolReply(c.tool); reply.Result.IsError || reply.Result.StructuredContent.Code != contract.CodeOK {
		t.Fatalf("the acknowledgement tool ended with %s", reply.Result.StructuredContent.Code)
	}
	p.readyAfter(start, saved, session, c.candidate, c.shown)
	if len(p.notices()) != 0 {
		t.Fatal("attach asked for action while the acknowledgement was only slow")
	}
	// The wait is over. The file is gone, or, when the acknowledging command had
	// not yet finished its record at the pick-up, it says that nobody waits and
	// is otherwise as it was.
	var kept waitRecord
	f.until("the wait file to say that nobody waits", func() bool {
		var found bool
		kept, found = f.waitFile()
		return !found || !kept.Waiting
	})
	if kept.raw != nil {
		f.valid(waitFileSchema, "the wait file kept after the pick-up", kept.raw)
		if kept.Intent != file.Intent || kept.Attempt != file.Attempt || kept.Deadline != file.Deadline {
			t.Fatal("the wait file kept after the pick-up no longer names the wait's intent, record and deadline")
		}
	}
	if p.ended() {
		t.Fatalf("attach ended by itself with exit %d after it went live", p.code)
	}
	if c.shown && !c.restart {
		c.finish() // stops attach and checks what it presented
	} else {
		p.stop()
	}
	if p.code != 0 {
		t.Fatalf("attach exited %d when the provider closed it, want 0", p.code)
	}
}

// seededAck is the plain fixture: one join waiting for its acknowledgement,
// and an attach that has displayed its instructions and their nonce.
func seededAck(t *testing.T, f *attachAcceptance, start func() *runningAttach) attachMint {
	t.Helper()
	f.mapWorkspace()
	digest := f.publishRole(1, false)
	intent := f.agentJoin("seed", "", "")
	p := start()
	nonce := p.instructions(intent.ID, digest)
	command := "agent-bus " + strings.Join(acknowledgeArgs(intent.ID, digest, nonce), " ")
	p.f.mu.Lock()
	displayed := slices.ContainsFunc(p.messages, func(message attachMessage) bool {
		return strings.Contains(message.Params.Content, command)
	})
	p.f.mu.Unlock()
	if !displayed {
		t.Fatal("the tests do not run the acknowledgement command that attach displays")
	}
	return attachMint{p: p, intent: intent.ID, digest: digest, nonce: nonce, candidate: f.agentRequest("seed").body.Hash,
		known: true, presentations: [][2]string{{intent.ID, digest}}}
}

// seededPoll holds the join polls of a seededAck attach and returns the one in flight.
func (f *attachAcceptance) seededPoll(m attachMint) (*attachGate, attachRequest) {
	f.t.Helper()
	polls := f.gate(true, attachRequest.read)
	return polls, slowAck{attachMint: m}.heldPoll(f, m.p, polls)
}

// ownCredentials publishes two roles and makes two credentials, for a join A
// and a join B of the attach conversation that each have their own.
func (f *attachAcceptance) ownCredentials() (credentialA, credentialB string, digests map[string]string) {
	f.t.Helper()
	f.mapWorkspace()
	digests = f.publishRoles(1, false, attachRole, otherRole)
	credentialA, err := cli.GenerateSecret()
	attachMust(f.t, err)
	credentialB, err = cli.GenerateSecret()
	attachMust(f.t, err)
	f.know("bearer", credentialA)
	f.know("bearer", credentialB)
	return credentialA, credentialB, digests
}

// ownCredentialJoin is the case of the review brief's first point. attach
// displays the instructions of join A. Join B of the same conversation then
// starts with its own credential and is acknowledged, with the nonce attach
// displayed, while a poll for A is in flight. The bus answers that poll by
// naming joined B.
func ownCredentialJoin(t *testing.T, f *attachAcceptance, start func() *runningAttach) slowAck {
	t.Helper()
	credentialA, credentialB, digests := f.ownCredentials()
	a := f.postJoin("attach-wait-a", attachRole, credentialA)
	f.seedPending(pendingJoin("examplejoina", a.ID, attachRole, credentialA))
	p := start()
	nonce := p.instructions(a.ID, digests[attachRole])
	polls := f.gate(true, attachRequest.read)
	f.heldBy(polls, p.first, "a poll for join A in flight")
	f.clock.step.Add(1) // The server orders newer intents by creation time, then ID.
	b := f.postJoin("attach-wait-b", otherRole, credentialB)
	if b.ID == a.ID {
		t.Fatal("the fixture did not start a second join")
	}
	f.seedPending(pendingJoin("examplejoina", a.ID, attachRole, credentialA), pendingJoin("examplejoinb", b.ID, otherRole, credentialB))
	return slowAck{
		attachMint: attachMint{p: p, intent: b.ID, digest: digests[otherRole], nonce: nonce, candidate: wiringHash(credentialB),
			known: true, presentations: [][2]string{{a.ID, digests[attachRole]}}},
		save: true, polls: polls, shown: true, pin: a.ID, hash: wiringHash(credentialA),
		conflict: wantReply{contract.CodeChoiceRequired, b.ID, "joined"},
	}
}

type slowAckCase struct {
	name  string
	reach func(t *testing.T, f *attachAcceptance) slowAck
}

// slowAckCases are the cases of T019. Each one fails before D113: attach ends
// one attach second after the conflict, with the code of the reply named here.
func slowAckCases() []slowAckCase {
	cases := []slowAckCase{
		{"reply_held_cli", func(t *testing.T, f *attachAcceptance) slowAck {
			return slowAck{attachMint: seededAck(t, f, f.startWait), conflict: plainConflict, shown: true}
		}},
		{"reply_held_attach_tool", func(t *testing.T, f *attachAcceptance) slowAck {
			c := slowAck{attachMint: seededAck(t, f, f.startWait), conflict: plainConflict, shown: true}
			c.tool = 2
			return c
		}},
		{"save_held", func(t *testing.T, f *attachAcceptance) slowAck {
			return slowAck{attachMint: seededAck(t, f, f.startWait), save: true, conflict: plainConflict, shown: true}
		}},
		// The attach that must survive starts after the acknowledgement was sent. It
		// displayed no nonce, and never learned the join's expiry.
		{"attach_restarted_after_acknowledgement", func(t *testing.T, f *attachAcceptance) slowAck {
			return slowAck{attachMint: seededAck(t, f, f.startWait), conflict: plainConflict, restart: true}
		}},
		// A role choice moves the conversation from join A to join B, and B commits,
		// while a poll for A is in flight. B carries A's credential, so the bus
		// answers the poll with a plain conflict and attach must follow B.
		{"role_choice_moves_to_intent_B", func(t *testing.T, f *attachAcceptance) slowAck {
			f.mapWorkspace()
			digest := f.publishRole(1, false)
			p := f.startWait()
			a := p.joinRead(1).data.Intent.ID
			p.notification(a, "", "--role "+attachRole+" --from-intent "+a)
			polls := f.gate(true, attachRequest.read)
			f.heldBy(polls, p.first, "a poll for join A in flight")
			f.clock.step.Add(1)
			b := f.agentJoin("select", a, "")
			if b.ID == a || b.State != "awaiting_acknowledgement" {
				t.Fatalf("the role choice did not move to a waiting intent B, got %s", b.State)
			}
			candidate := f.agentRequest("select").body.Hash
			return slowAck{attachMint: attachMint{p: p, intent: b.ID, digest: digest, candidate: candidate},
				polls: polls, pin: a, hash: candidate, conflict: plainConflict}
		}},
		{"shows_A_instructions_adopts_B_session", func(t *testing.T, f *attachAcceptance) slowAck {
			return ownCredentialJoin(t, f, f.startWait)
		}},
	}
	// The seven combinations of research R7, which are what SC-001 counts: the
	// acknowledgement of each attach scenario with its reply delayed, and with
	// its save delayed.
	for _, combination := range []struct {
		kind      string
		save      bool
		scenarios []string
	}{
		{"reply_delayed_", false, []string{"requirement_drop", "approval_after_demotion", "role_selection_hands_off_pin"}},
		{"save_delayed_", true, []string{"requirement_drop", "approval_after_demotion", "role_selection_hands_off_pin", "slot_loss_and_same_scope_offer"}},
	} {
		for _, name := range combination.scenarios {
			cases = append(cases, slowAckCase{combination.kind + name, func(t *testing.T, f *attachAcceptance) slowAck {
				for _, scenario := range attachScenarios {
					if scenario.name == name {
						return slowAck{attachMint: scenario.reach(t, f, f.startWait), save: combination.save, conflict: plainConflict, shown: true}
					}
				}
				t.Fatalf("no attach scenario is named %s", name)
				return slowAck{}
			}})
		}
	}
	return cases
}

// Fails before D113 (FR-001, FR-002, NFR-001, NFR-003, SC-001): a slow
// acknowledgement no longer ends attach. The same process picks the session up
// and goes ready.
//
// Guards (FR-003, FR-004, NFR-002, SC-004), paired with each case on the same
// fixture: with only the record removed, or only its owner changed, attach
// ends with the code of the original reply and the terminal report it gave
// before D113, no later than it did then.
func TestAttachWaitSlowAcknowledgement(t *testing.T) {
	cases := slowAckCases()
	if len(cases) != 13 {
		t.Fatalf("%d slow acknowledgement cases, want the 6 named cases and the 7 combinations of research R7", len(cases))
	}
	for index, test := range cases {
		changes := []recordChange{recordKept, recordRemoved}
		if index < 6 {
			changes = append(changes, recordOtherConversation)
		}
		switch test.name {
		case "reply_held_cli":
			changes = append(changes, recordOtherIntent)
		case "shows_A_instructions_adopts_B_session":
			// The first point of the review brief: the pending join is required too.
			changes = append(changes, pendingJoinRemoved)
		}
		for _, change := range changes {
			t.Run(test.name+"/"+string(change), func(t *testing.T) {
				f := newAttachWait(t)
				test.reach(t, f).run(t, f, change)
			})
		}
	}
}

// NFR-001 at the real length of an attach second: the target is to pick the
// session up within 1 second of the save, and picksUp sets the limit. The
// cases above run 10 times faster.
func TestAttachWaitPicksUpWithinOneSecond(t *testing.T) {
	f := newAttachWait(t)
	m := seededAck(t, f, func() *runningAttach { return f.startAttach(false, wake.AttachTiming{}) })
	p := m.p
	polls, poll := f.seededPoll(m)
	acks := f.gate(false, acknowledgement)
	sent := f.cliStart(acknowledgeArgs(m.intent, m.digest, m.nonce)...)
	f.heldBy(acks, 0, "the bus to commit the acknowledgement")
	polls.release()
	conflict := p.answered(poll, plainConflict)
	p.waitsOn(m.intent)
	start := requestCount(f)
	session, saved := p.picksUp(m.candidate, conflict, nil, acks.release)
	if answer := f.finished(sent); answer.Code != contract.CodeOK {
		t.Fatalf("the acknowledgement ended with %s", answer.Code)
	}
	p.readyAfter(start, saved, session, m.candidate, true)
	m.finish()
}

// waitChild is a real child process that a test starts and kills.
type waitChild struct {
	stdin io.WriteCloser
	// kill ends the child and returns once the operating system has reaped it.
	kill func()
}

// startChild runs this test binary again as an agent-bus process. It shares
// the fixture's profile through the environment and the working directory.
func (f *attachAcceptance) startChild(mode string, args ...string) *waitChild {
	f.t.Helper()
	program, err := os.Executable()
	attachMust(f.t, err)
	encoded, err := json.Marshal(args)
	attachMust(f.t, err)
	cmd := exec.Command(program, "-test.run=^TestAttachWaitChildProcess$", "-test.count=1")
	cmd.Env = append(os.Environ(), waitChildEnv+"="+mode, waitChildEnv+"_ARGS="+string(encoded))
	stdin, err := cmd.StdinPipe()
	attachMust(f.t, err)
	stdout, err := cmd.StdoutPipe()
	attachMust(f.t, err)
	attachMust(f.t, cmd.Start())
	read := make(chan struct{})
	go func() {
		defer close(read)
		_, _ = io.Copy(io.Discard, bufio.NewReader(stdout))
	}()
	// Kill ends only this child. The operating system then frees its locks.
	child := &waitChild{stdin: stdin, kill: sync.OnceFunc(func() {
		_ = cmd.Process.Kill()
		<-read
		_ = cmd.Wait()
	})}
	f.t.Cleanup(child.kill)
	return child
}

// TestAttachWaitChildProcess is the body of the child processes above. Run as
// a test it does nothing.
func TestAttachWaitChildProcess(t *testing.T) {
	mode := os.Getenv(waitChildEnv)
	if mode == "" {
		return
	}
	var args []string
	if json.Unmarshal([]byte(os.Getenv(waitChildEnv+"_ARGS")), &args) != nil {
		os.Exit(2)
	}
	switch mode {
	case "acknowledge":
		os.Exit(cli.Main(args, nil, io.Discard, io.Discard))
	case "attach":
		// The child keeps the fixture's deadline clock where the test left it.
		at, err := time.Parse(time.RFC3339Nano, args[0])
		if err != nil {
			os.Exit(2)
		}
		os.Exit(wake.MainWithTiming([]string{"attach", "--conversation", attachConversation}, os.Stdin, os.Stdout, io.Discard,
			wake.AttachTiming{Unit: waitUnit, Now: func() time.Time { return at }}))
	}
	os.Exit(2)
}

// Fails before D113 (FR-006, FR-007, SC-002): the acknowledging process dies
// after the bus commits and before it saves. A real child process is killed,
// so that the operating system, not the test, frees its lock. The child is
// seen at work on its record first, and its lock is seen free afterwards.
// attach sends one notification. The command it displays is run once, exactly
// as displayed, through the real argument parser, and the same attach goes
// live with 0 restarts.
func TestAttachWaitRecoveryByOneCommand(t *testing.T) {
	f := newAttachWait(t)
	m := seededAck(t, f, f.startWait)
	p := m.p
	polls, poll := f.seededPoll(m)
	acks := f.gate(false, acknowledgement)

	child := f.startChild("acknowledge", acknowledgeArgs(m.intent, m.digest, m.nonce)...)
	commit := f.heldBy(acks, 0, "the bus to commit the child's acknowledgement")
	if commit.code != contract.CodeOK || commit.data.Intent.State != "joined" {
		t.Fatalf("the bus answered the child's acknowledgement %s", commit.code)
	}
	path, _, found := f.ackRecord(m.intent)
	if !found {
		t.Fatal("the child's acknowledgement left no record")
	}
	polls.release()
	conflict := p.answered(poll, plainConflict)
	file := p.waitsOn(m.intent)
	if file.Attempt != ackRef(path) {
		t.Fatal("attach does not wait on the child's record")
	}

	// The child is alive, waits for the reply that the test holds, and holds its record.
	f.wantReported(cli.AckSaving, file)
	if !f.lockHeld(f.attemptLock(file.Attempt)) || len(p.notices()) != 0 {
		t.Fatal("the child no longer holds its record, or attach asked for action while it did")
	}
	child.kill()
	f.until("the dead child's lock on its record to be free", func() bool { return !f.lockHeld(f.attemptLock(file.Attempt)) })
	acks.release() // nobody is left to read the reply
	if _, _, found := f.ackRecord(m.intent); !found || f.session() != "" {
		t.Fatal("the killed acknowledgement did not leave an unfinished record and no session")
	}
	notice := p.wantOneNotice(file)
	f.wantReported(cli.AckNeedsAction, file)

	// One command, run once, recovers the wait.
	start := requestCount(f)
	exit := -1
	session, saved := p.picksUp(m.candidate, conflict, acknowledgement, func() { exit = f.displayed(notice.Params.Meta.Command) })
	if exit != 0 {
		t.Fatalf("the displayed command exited %d, want 0", exit)
	}
	p.readyAfter(start, saved, session, m.candidate, true)
	p.wantOneNotice(file)
	f.wantNotReported("after the session is saved", f.status(), contract.CodeOK)
	if replays := len(slices.DeleteFunc(requestWindow(f, start), func(r attachRequest) bool { return !acknowledgement(r) })); replays != 1 {
		t.Fatalf("%d acknowledgement requests were sent to recover, want the one from the displayed command", replays)
	}
	// 0 restarts: the attach that showed the instructions is the one that is live.
	if len(f.attaches) != 1 || p.ended() {
		t.Fatalf("%d attach processes ran, want the same one throughout", len(f.attaches))
	}
	m.finish()
	if p.code != 0 {
		t.Fatalf("attach exited %d when the provider closed it, want 0", p.code)
	}
}

// Fails before D113 (FR-008): a replay whose result is uncertain returns the
// wait to "needs action" and is not notified again. The replay is seen at work
// on the record and held there, so attach sees the record busy and then free
// again: the change that could notify twice.
func TestAttachWaitUncertainReplay(t *testing.T) {
	w := newWaitingAttach(t)
	f, p := w.f, w.p
	w.loseReply()
	notice := p.wantOneNotice(w.file)
	f.wantReported(cli.AckNeedsAction, w.file)

	replays := f.gate(false, acknowledgement)
	from := requestCount(f)
	replay := f.cliStart(f.commandArgs(notice.Params.Meta.Command)...)
	if held := f.heldBy(replays, from, "the bus to answer the replay"); held.code != contract.CodeOK {
		t.Fatalf("the bus answered the replay %s", held.code)
	}
	// The replay holds the record for five attach seconds, which is twenty of
	// attach's looks at it. attach gives no sign of a look, so the test waits.
	f.wantReported(cli.AckSaving, w.file)
	time.Sleep(5 * waitUnit)
	if !f.lockHeld(f.attemptLock(w.file.Attempt)) {
		t.Fatal("the replay does not hold the record while it waits for its reply")
	}
	replays.lose.Store(true)
	replays.release()
	if answer := f.finished(replay); answer.Code != contract.CodeOutcomeUnknown || answer.command() != w.file.command() || f.session() != "" {
		t.Fatalf("the replay with a lost reply ended with %s", answer.Code)
	}
	replays.lose.Store(false)
	// Another real second with the record free: attach checks it many times
	// and would notify again if it were going to.
	f.wantReported(cli.AckNeedsAction, w.file)
	p.wantOneNotice(w.file)

	// The wait is still recovered by the same command.
	start := requestCount(f)
	var again cliAnswer
	session, saved := p.picksUp(w.candidate, w.conflict, acknowledgement, func() { again = f.returned(notice.Params.Meta.Command) })
	if again.Code != contract.CodeOK {
		t.Fatalf("the replay ended with %s", again.Code)
	}
	p.readyAfter(start, saved, session, w.candidate, true)
	p.wantOneNotice(w.file)
	w.finish()
}

// waitingAttach is an attach that waits on an acknowledgement whose command is
// still running with its reply held: the state is "saving".
type waitingAttach struct {
	attachMint
	f        *attachAcceptance
	acks     *attachGate
	sent     *cliRun
	conflict attachRequest
	file     waitRecord
}

func newWaitingAttach(t *testing.T) waitingAttach {
	t.Helper()
	f := newAttachWait(t)
	f.plantProof()
	w := waitingAttach{attachMint: seededAck(t, f, f.startWait), f: f}
	polls, poll := f.seededPoll(w.attachMint)
	w.acks = f.gate(false, acknowledgement)
	w.sent = f.cliStart(acknowledgeArgs(w.intent, w.digest, w.nonce)...)
	f.heldBy(w.acks, 0, "the bus to commit the acknowledgement")
	polls.release()
	w.conflict = w.p.answered(poll, plainConflict)
	w.file = w.p.waitsOn(w.intent)
	return w
}

// loseReply ends the acknowledging command without its reply: the record
// stays unfinished and nobody works on it.
func (w waitingAttach) loseReply() {
	w.f.t.Helper()
	w.acks.lose.Store(true)
	w.acks.release()
	if answer := w.f.finished(w.sent); answer.Code != contract.CodeOutcomeUnknown || answer.command() != w.file.command() {
		w.f.t.Fatalf("the acknowledgement with a lost reply ended with %s", answer.Code)
	}
	w.acks.lose.Store(false)
}

// Fails before D113 (FR-008, FR-009, SC-003): wake status reports the wait in
// both states while it lasts, and never afterwards. Each case sees the wait
// reported first, on the same fixture.
func TestAttachWaitStatus(t *testing.T) {
	// NFR-004, C-004. The secrets looked for are the ones this fixture really
	// holds, so the scans in every other test can find one. A secret that is
	// found is named by its kind, and its value is never printed.
	t.Run("holds_secrets_and_shows_none", func(t *testing.T) {
		w := newWaitingAttach(t)
		secrets := w.f.fixtureSecrets()
		if len(secrets["bearer"]) < 3 || len(secrets["nonce"]) < 1 || len(secrets["proof"]) < 1 {
			t.Fatalf("the fixture holds %d bearers, %d nonces and %d proofs to look for",
				len(secrets["bearer"]), len(secrets["nonce"]), len(secrets["proof"]))
		}
		for kind, values := range secrets {
			for _, value := range values {
				output := "agent-bus: example output " + value + " and more"
				if got := w.f.secretKind([]byte("clean"), []byte(output)); got != kind {
					t.Fatalf("an output with a planted %s is reported as %q", kind, got)
				}
				if text := w.f.redacted(output); strings.Contains(text, value) || !strings.Contains(text, "["+kind+" withheld]") {
					t.Fatalf("a failure message would print a planted %s", kind)
				}
			}
		}
		if platform.CheckOwnerOnly(w.f.statePath("attach", attachConversation+".wait")) != nil {
			t.Fatal("the wait file is not owner-only")
		}
		saving := w.f.wantReported(cli.AckSaving, w.file)
		w.loseReply()
		needs := w.f.wantReported(cli.AckNeedsAction, w.file)
		notice := w.p.wantOneNotice(w.file)
		w.f.clock.step.Add(int64(w.f.expiry.JoinIntentSeconds))
		end := w.p.end("attach to end at the deadline", nil)
		w.p.wantEnd(end, contract.CodeStateConflict, w.file.command())
		file, _ := w.f.waitFile()
		w.f.noSecret("a new output of the wait", saving.stdout, saving.stderr, needs.stdout, needs.stderr,
			[]byte(notice.raw), []byte(end.raw), []byte(w.p.stderrText()), w.file.raw, file.raw)
	})

	t.Run("both_states_then_session_saved", func(t *testing.T) {
		w := newWaitingAttach(t)
		w.f.wantReported(cli.AckSaving, w.file)
		w.loseReply()
		w.f.wantReported(cli.AckNeedsAction, w.file)
		start := requestCount(w.f)
		var replay cliAnswer
		session, saved := w.p.picksUp(w.candidate, w.conflict, acknowledgement, func() { replay = w.f.returned(w.file.command()) })
		if replay.Code != contract.CodeOK {
			t.Fatalf("the replay ended with %s", replay.Code)
		}
		w.f.wantNotReported("after the session is saved", w.f.status(), contract.CodeOK)
		w.p.readyAfter(start, saved, session, w.candidate, true)
		w.finish()
	})

	t.Run("deadline_passed", func(t *testing.T) {
		w := newWaitingAttach(t)
		w.f.wantReported(cli.AckSaving, w.file)
		// Only the deadline: attach still waits, and the reader's clock has reached it.
		at := fixedClock(w.file.deadline(t))
		answer := w.f.checkCLI(runCLI(at, "wake", "status", "--conversation", attachConversation))
		w.f.wantNotReported("at the deadline, with attach still waiting", answer, contract.CodeCredentialMissing)
		if file, found := w.f.waitFile(); !found || !file.Waiting || w.p.ended() {
			t.Fatal("attach did not keep waiting while the reader's clock reached the deadline")
		}
		// The join intent expires during the wait (FR-005).
		w.f.clock.step.Add(int64(w.f.expiry.JoinIntentSeconds))
		end := w.p.end("attach to end at the deadline", nil)
		w.p.wantEnd(end, contract.CodeStateConflict, w.file.command())
		w.f.wantWaitFile("after the expiry", w.intent, w.file.Attempt, w.file.deadline(t), false)
		w.f.wantNotReported("after the expiry", w.f.status(), contract.CodeCredentialMissing)
	})

	t.Run("provider_closed_attach", func(t *testing.T) {
		w := newWaitingAttach(t)
		w.f.wantReported(cli.AckSaving, w.file)
		w.p.stopsClean()
		w.f.wantWaitFile("after the provider closed attach", w.intent, w.file.Attempt, w.file.deadline(t), false)
		w.f.wantNotReported("after the provider closed attach", w.f.status(), contract.CodeCredentialMissing)
	})

	// A discard that can lose the session is refused, and attach waits on (D117).
	// The record finishes as discarded, with no session and no other record
	// for the join: attach stops waiting and ends as it did before D113.
	t.Run("record_finished_without_session", func(t *testing.T) {
		w := newWaitingAttach(t)
		w.loseReply()
		w.f.wantReported(cli.AckNeedsAction, w.file)
		if answer := w.f.returned(w.file.command() + " --discard"); answer.Code != contract.CodeStateConflict {
			t.Fatalf("discarding the only way back to the session ended with %s, want a refusal", answer.Code)
		}
		w.p.outlastsGrace()
		path, record, _ := w.f.ackRecord(w.intent)
		record["state"] = json.RawMessage(`"discarded"`)
		raw, err := json.Marshal(record)
		attachMust(t, err)
		attachMust(t, platform.WriteAtomic(path, raw, 0600))
		end := w.p.end("attach to end once its record is gone", nil)
		w.p.wantEnd(end, contract.CodeStateConflict, contract.NextStepText(contract.CodeStateConflict))
		if _, found := w.f.waitFile(); found {
			t.Fatal("the wait file outlived the last unfinished acknowledgement of its join")
		}
		w.f.wantNotReported("after the record finished", w.f.status(), contract.CodeCredentialMissing)
	})

	// attach dies without cleaning up: a real child process is killed. Its
	// wait file still says "waiting", and only the freed attach lock tells.
	t.Run("attach_killed", func(t *testing.T) {
		f := newAttachWait(t)
		f.mapWorkspace()
		digest := f.publishRole(1, false)
		intent := f.agentJoin("seed", "", "")
		acks := f.gate(false, acknowledgement)
		f.cliStart(acknowledgeArgs(intent.ID, digest, "")...)
		f.heldBy(acks, 0, "the bus to commit the acknowledgement")
		child := f.startChild("attach", f.clock.Now().Format(time.RFC3339Nano))
		for _, line := range []string{`{"jsonrpc":"2.0","id":1,"method":"initialize"}`, `{"jsonrpc":"2.0","method":"notifications/initialized"}`} {
			if _, err := fmt.Fprintln(child.stdin, line); err != nil {
				t.Fatal("could not write to the child attach")
			}
		}
		var file waitRecord
		f.until("the child attach to wait", func() bool {
			var found bool
			file, found = f.waitFile()
			return found && file.Waiting && file.Intent == intent.ID
		})
		f.valid(waitFileSchema, "the wait file", file.raw)
		f.wantReported(cli.AckSaving, file)
		child.kill()
		if after, found := f.waitFile(); !found || !after.Waiting {
			t.Fatal("the killed attach cleaned its wait file up, so this case shows nothing")
		}
		f.wantNotReported("after attach was killed", f.status(), contract.CodeCredentialMissing)
	})
}

// uncertainAck acknowledges the join through the CLI and loses the reply: the
// bus has committed, the record is unfinished and nobody works on it.
func (f *attachAcceptance) uncertainAck(intent, digest, nonce string) (ref string) {
	f.t.Helper()
	acks := f.gate(false, acknowledgement)
	acks.lose.Store(true)
	acks.release()
	answer := f.cli(acknowledgeArgs(intent, digest, nonce)...)
	acks.lose.Store(false)
	path, _, found := f.ackRecord(intent)
	committed := slices.DeleteFunc(requestWindow(f, 0), func(r attachRequest) bool {
		return !acknowledgement(r) || r.code != contract.CodeOK || r.data.Intent.ID != intent || r.data.Intent.State != "joined"
	})
	if answer.Code != contract.CodeOutcomeUnknown || !found || len(committed) != 1 {
		f.t.Fatalf("the acknowledgement with a lost reply ended with %s, and the bus committed %d", answer.Code, len(committed))
	}
	return ackRef(path)
}

// Fails before D113. The second point of the review brief (FR-005): the saved
// deadline is kept while an unfinished acknowledgement remains for its join.
// A restart after the provider closed attach waits until the saved deadline,
// not the fallback, and a restart right after the expiry ends at once and
// never starts a second wait.
func TestAttachWaitRestartKeepsSavedDeadline(t *testing.T) {
	f := newAttachWait(t)
	m := seededAck(t, f, f.startWait)
	first := m.p
	saved, err := contract.ParseTime(first.joinRead(1).data.Intent.Deadline)
	attachMust(t, err)
	polls, poll := f.seededPoll(m)
	// The record is made 100 seconds into the join, so its fallback differs from the join's expiry.
	f.clock.step.Add(100)
	ref := f.uncertainAck(m.intent, m.digest, m.nonce)
	fallback := f.recordCreated(ref).Add(1800 * time.Second)
	if !saved.Before(fallback) {
		t.Fatalf("the join expires at %s and the fallback is %s: the test can't tell them apart", saved, fallback)
	}
	polls.release()
	first.answered(poll, plainConflict)
	f.wantWaitFile("the first attach, which knows the join's expiry", m.intent, ref, saved, true)
	first.stopsClean()
	f.wantWaitFile("after the provider closed attach", m.intent, ref, saved, false)

	// Restarted, attach gets a plain conflict and knows the deadline only from the file.
	second := f.startWait()
	second.firstAnswer(plainConflict)
	file := f.wantWaitFile("the restart, which never learned the join's expiry", m.intent, ref, saved, true)
	f.clock.step.Add(int64(saved.Sub(f.clock.Now())/time.Second) + 1)
	if now := f.clock.Now(); !now.After(saved) || !now.Before(fallback) {
		t.Fatalf("the clock is at %s, want between the saved deadline and the fallback", now)
	}
	end := second.end("the restart to end at the saved deadline", nil)
	second.wantEnd(end, contract.CodeStateConflict, file.command())
	f.wantWaitFile("after the expiry", m.intent, ref, saved, false)

	// Right after the expiry: no second wait.
	third := f.startWait()
	conflict := third.firstAnswer(plainConflict)
	end = third.end("the restart after the expiry to end at once", func(file waitRecord) {
		t.Fatalf("the restart after the expiry started a second wait, until %s", file.Deadline)
	})
	third.wantEnd(end, contract.CodeStateConflict, file.command())
	if took := end.at.Sub(conflict.completedAt); took > waitSlack {
		t.Fatalf("the restart after the expiry ended %s after the conflict, want at once", took)
	}
	f.wantWaitFile("after the second expiry", m.intent, ref, saved, false)
}

// Fails without the rule. The third point of the review brief (FR-005): a
// saved deadline only moves earlier. The first attach never learns the join's
// expiry and saves the fallback. The restart polls for join A and is told
// about joined B with B's real, later expiry; it must still end at the saved
// deadline.
func TestAttachWaitSavedDeadlineOnlyMovesEarlier(t *testing.T) {
	f := newAttachWait(t)
	f.expiry.JoinIntentSeconds = 3600 // B's real expiry is later than the fallback of 1800 seconds
	credentialA, credentialB, digests := f.ownCredentials()
	a := f.postJoin("attach-wait-a", attachRole, credentialA)
	f.clock.step.Add(1)
	b := f.postJoin("attach-wait-b", otherRole, credentialB)
	// B is the conversation's newest pending join, so attach starts on B with B's credential.
	f.seedPending(pendingJoin("examplejoina", a.ID, attachRole, credentialA), pendingJoin("examplejoinb", b.ID, otherRole, credentialB))
	ref := f.uncertainAck(b.ID, digests[otherRole], "")
	fallback := f.recordCreated(ref).Add(1800 * time.Second)

	first := f.startWait()
	if poll := first.firstAnswer(plainConflict); poll.body.Pin != b.ID || poll.body.Hash != wiringHash(credentialB) {
		t.Fatal("the first attach did not poll for join B with B's credential")
	}
	f.wantWaitFile("the first attach, on the fallback", b.ID, ref, fallback, true)
	first.stopsClean()
	f.wantWaitFile("after the provider closed attach", b.ID, ref, fallback, false)

	// The restart starts on join A, whose credential the bus has not used.
	f.editPending(func(pending []map[string]any) []map[string]any {
		index := slices.IndexFunc(pending, func(entry map[string]any) bool { return entry["intent"] == a.ID })
		if index < 0 {
			t.Fatal("the fixture lost join A's pending credential")
		}
		joinA := pending[index]
		return append(slices.Delete(pending, index, index+1), joinA)
	})
	second := f.startWait()
	named := second.firstAnswer(wantReply{contract.CodeChoiceRequired, b.ID, "joined"})
	if named.body.Pin != a.ID || named.body.Hash != wiringHash(credentialA) {
		t.Fatal("the restart did not poll for join A with A's credential")
	}
	later, err := contract.ParseTime(named.data.Intent.Deadline)
	attachMust(t, err)
	if !later.After(fallback) {
		t.Fatalf("the reply names B's expiry %s, which is not later than the saved %s", later, fallback)
	}
	file := f.wantWaitFile("the restart, which learned a later real deadline", b.ID, ref, fallback, true)
	f.clock.step.Add(int64(fallback.Sub(f.clock.Now())/time.Second) + 1)
	if now := f.clock.Now(); !now.After(fallback) || !now.Before(later) {
		t.Fatalf("the clock is at %s, want between the saved deadline and B's real expiry", now)
	}
	end := second.end("the restart to end at the saved deadline", nil)
	second.wantEnd(end, contract.CodeStateConflict, file.command())
	f.wantWaitFile("after the expiry", b.ID, ref, fallback, false)
}

// Fails without the rule. The fourth point of the review brief (FR-005): the
// wait belongs to the join intent, not to one record. Record B replaces record
// A in the wait and then finishes without a session; the wait on A keeps the
// deadline already saved, which is earlier than either record's fallback.
//
// B finishes while no attach runs, and the next attach waits on A; or B
// finishes under a running attach, and that same attach goes back to A.
func TestAttachWaitBelongsToTheJoinIntent(t *testing.T) {
	for name, running := range map[string]bool{"B_finishes_between_attaches": false, "B_finishes_under_the_running_attach": true} {
		t.Run(name, func(t *testing.T) {
			f := newAttachWait(t)
			f.expiry.JoinIntentSeconds = 600
			m := seededAck(t, f, f.startWait)
			first := m.p
			saved, err := contract.ParseTime(first.joinRead(1).data.Intent.Deadline)
			attachMust(t, err)
			polls, poll := f.seededPoll(m)
			recordA := f.uncertainAck(m.intent, m.digest, m.nonce)
			if fallback := f.recordCreated(recordA).Add(1800 * time.Second); !saved.Before(fallback) {
				t.Fatalf("the join expires at %s and record A's fallback is %s: the test can't tell them apart", saved, fallback)
			}
			polls.release()
			first.answered(poll, plainConflict)
			f.wantWaitFile("the first attach, which knows the join's expiry", m.intent, recordA, saved, true)
			first.stopsClean()

			// This attach knows the deadline only from the file, and sees B replace A.
			waiter := f.startWait()
			waiter.firstAnswer(plainConflict)
			f.wantWaitFile("the restart, waiting on A", m.intent, recordA, saved, true)
			f.clock.step.Add(60)
			held := f.gate(true, acknowledgement)
			from := requestCount(f)
			sentB := f.cliStart(acknowledgeArgs(m.intent, m.digest, "")...)
			f.heldBy(held, from, "the second acknowledgement in flight")
			var recordB string
			f.until("record B to replace A in the wait", func() bool {
				file, found := f.waitFile()
				recordB = file.Attempt
				return found && file.Waiting && file.Attempt != recordA
			})
			f.wantWaitFile("B replaced A", m.intent, recordB, saved, true)
			if !running {
				waiter.stopsClean()
				f.wantWaitFile("after the provider closed attach", m.intent, recordB, saved, false)
			}

			// B finishes without a session: the bus refuses a second acknowledgement of a joined intent.
			held.release()
			if answer := f.finished(sentB); answer.Code != contract.CodeStateConflict || f.session() != "" {
				t.Fatalf("the second acknowledgement ended with %s", answer.Code)
			}
			if path, _, found := f.ackRecord(m.intent); !found || ackRef(path) != recordA {
				t.Fatal("record B did not finish and leave record A alone")
			}

			if !running {
				waiter = f.startWait()
				waiter.firstAnswer(plainConflict)
			}
			file := f.wantWaitFile("the wait on A after B finished", m.intent, recordA, saved, true)
			if waiter.ended() {
				t.Fatalf("attach ended with exit %d when B finished, though A is unfinished", waiter.code)
			}
			f.clock.step.Add(int64(saved.Sub(f.clock.Now())/time.Second) + 1)
			end := waiter.end("the wait on A to end at the saved deadline", nil)
			waiter.wantEnd(end, contract.CodeStateConflict, file.command())
			if running && len(f.attaches) != 2 {
				t.Fatalf("%d attach processes ran, want the same one from B back to A", len(f.attaches))
			}
		})
	}
}
