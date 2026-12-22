//go:build hostedintegration && (linux || darwin)

package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

const hostedKey = "fixture-hosted-start-key"
const hostedHandle = "fixture-attach-handle"

var hostedCreated = t3double.Counts{Launch: 1, Threads: 1, Projection: 1}

// DropHostedStartReply lets the lifecycle worker lose the initial start reply
// after the real controller responds. Status and evidence requests pass through.
func DropHostedStartReply() {
	dial := writeDial
	writeDial = func(ctx context.Context, dst target) (net.Conn, error) {
		conn, err := dial(ctx, dst)
		if err != nil {
			return nil, err
		}
		return &hostedLostStartReply{Conn: conn}, nil
	}
}

type hostedLostStartReply struct {
	net.Conn
	drop bool
}

func (c *hostedLostStartReply) Write(p []byte) (int, error) {
	c.drop = c.drop || bytes.HasPrefix(p, []byte("POST /v1/seat/start "))
	return c.Conn.Write(p)
}

func (c *hostedLostStartReply) Read(p []byte) (int, error) {
	if !c.drop {
		return c.Conn.Read(p)
	}
	var discard [1]byte
	if _, err := io.ReadFull(c.Conn, discard[:]); err != nil {
		return 0, err
	}
	return 0, io.EOF
}

type hostedFault map[string]func() t3double.Action
type hostedFixture struct {
	*Client
	*t3double.Fixture
	*testing.T
	view                  map[string]any
	launch                json.RawMessage
	config                Config
	ca                    []byte
	journal, ref, receipt string
	runtimeBase           string
	fence                 sync.RWMutex
	fault                 atomic.Pointer[hostedFault]
	configEpoch           atomic.Int32
	lookup                func(string) (t3.Projection, error)
	agent                 func(*http.Request) (int, []byte)
	report                func(*http.Request, map[string]json.RawMessage) (int, []byte)
	resumeBus             func(*http.Request) (int, []byte)
	claim                 string
	dropClaim             bool
}

func newHostedFixture(t *testing.T, driver, receipt string, inputs ...hostedCreateInputs) *hostedFixture {
	provider := map[string]string{"codex": "codex", "claude": "claude_code"}[driver]
	f := &hostedFixture{T: t, receipt: receipt,
		view: map[string]any{"id": "seat", "backend": "hosted", "provider": provider, "hold_epoch": 3, "state": "vacant", "project": "project", "role": "worker", "machine": "machine",
			"session_state": nil}, // A format-6 server: the conversation never joined.
		launch: fmt.Appendf(nil, `{"launch_id":%q,"conversation_ref":%q,"mode":"new","dispatch":"outstanding","join_deadline":%q}`,
			evidenceLaunch, wpConversation, contract.FormatTime(time.Now().Truncate(time.Second).Add(time.Minute)))}
	intent := jsonValue(map[string]any{"schema_version": 1, "seat": "seat", "mode": "new", "launch_proof_sha256": hostedStartDigest})
	bus := wpFake(t, func(req *http.Request) (int, []byte) {
		if f.resumeBus != nil {
			return f.resumeBus(req)
		}
		switch {
		case req.URL.Path == "/v1/seat/status" && f.receipt == "stale":
			return 503, wpRefused("seat.status", contract.CodeCouldNotCheck)
		case req.URL.Path == "/v1/seat/status":
			if epoch := f.configEpoch.Load(); epoch != 0 {
				f.view["hold"], f.view["hold_epoch"] = epoch == 4, epoch
			}
			return 200, wpOK("seat.status", map[string]any{"seat": f.view})
		case req.URL.Path == "/v1/seat/report":
			got := wpBody(t, req)
			if fieldString(got, "hosted_step") == "claim" {
				claim := fieldString(got, "claim")
				f.check(len(got) == 6 && fieldString(got, "seat") == "seat" &&
					fieldString(got, "launch_id") == evidenceLaunch && string(got["hold_epoch"]) == "3" &&
					hexDigest.Pattern.MatchString(claim) && req.Header.Get("Idempotency-Key") != "" &&
					req.Header.Get("Authorization") == "Bearer example-operator", "invalid hosted create claim")
				if f.claim != "" && f.claim != claim {
					return 409, wpRefused("seat.report", contract.CodeStateConflict)
				}
				f.claim = claim
				if f.dropClaim {
					return 0, nil
				}
				return 200, wpOK("seat.report", map[string]any{"seat": f.view})
			}
			if f.report != nil {
				return f.report(req, got)
			}
			j, err := readDispatchJournal(f.journal, evidenceLaunch)
			f.check(hostedAttachHook != nil && err == nil && j.Hosted != nil && j.HostedTurn == nil && len(got) == 5 &&
				fieldString(got, "seat") == "seat" && fieldString(got, "launch_id") == evidenceLaunch &&
				string(got["hold_epoch"]) == "3" && fieldString(got, "thread_id") == j.Hosted.Thread &&
				req.Header.Get("Idempotency-Key") != "" && req.Header.Get("Authorization") == "Bearer example-operator",
				"attach mint was not authenticated and pinned to the D74 reservation")
			return 200, wpOK("seat.report", map[string]any{"seat": f.view, "attach_handle": hostedHandle + strings.Repeat("a", 22)})
		case f.agent != nil && req.URL.Path != "/v1/seat/start":
			return f.agent(req)
		}
		f.check(req.URL.Path == "/v1/seat/start", "unexpected controller operation, including release or readiness")
		body, err := io.ReadAll(req.Body)
		f.check(err == nil && bytes.Equal(body, intent) && req.Header.Get("Idempotency-Key") == hostedKey &&
			req.Header.Get(contract.SeatStartCheckOnlyHeader) == "", "original keyed hosted intent differs")
		if f.view["state"] == "vacant" {
			f.view["state"], f.view["reservation"] = "starting", f.launch
			switch f.receipt {
			case "hold-then-release":
				f.view["hold"], f.view["hold_epoch"] = true, 4
				f.view["hold"], f.view["hold_epoch"] = false, 5
			case "missing-pin":
				f.check(os.Remove(f.local.predecessor(f.ref)) == nil, "epoch pin removal failed")
			}
		}
		switch f.receipt {
		case "fresh":
			return 200, wpOK("seat.start", map[string]any{"seat": f.view, "launch": f.launch, "current": nil})
		case "lost":
			return 0, nil
		case "settled":
			return 200, contract.Envelope("seat.start", contract.Result{Code: contract.CodeOK, Replayed: true,
				Data: map[string]any{"seat": f.view, "launch": f.launch, "current": nil}})
		}
		return seatStartPending(f.launch)
	})
	oldRead, oldChild, oldHook, oldCrash, oldWrite := readDial, invokeSeatChild, hostedCreateHook, crashPoint, t3.AfterLaunchWrite
	oldAttach, oldEvidence := hostedAttachHook, hostedEvidenceHook
	hostedAttachHook = nil
	readDial, invokeSeatChild = writeDial, func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
		t.Fatal("hosted intent invoked a terminal child")
		return launcher.ChildResult{}
	}
	t.Cleanup(func() {
		hostedAttachHook, hostedEvidenceHook = oldAttach, oldEvidence
		readDial, invokeSeatChild, hostedCreateHook, crashPoint, t3.AfterLaunchWrite = oldRead, oldChild, oldHook, oldCrash, oldWrite
	})
	f.Client, f.config, f.ca = NewClient(bus.local, nil), bus.config, bus.ca
	f.ref = sha256Hex([]byte("seat.start\x00" + bus.config.Origin + "\x00seat\x00" + hostedKey))[:16]
	f.journal = filepath.Join(f.local.stateDir, "launches", evidenceLaunch+".journal")
	f.Fixture = t3double.New(func(stage string) t3double.Action {
		f.checkFence(stage == "upgrade")
		if faults := f.fault.Load(); faults != nil && (*faults)[stage] != nil {
			return (*faults)[stage]()
		}
		return t3double.Action{}
	})
	base := f.Base(t)
	f.runtimeBase = base
	env, err := t3.Discover(t.Context(), base, "")
	f.check(err == nil && env.ID() == f.EnvironmentID(), "fixture discovery failed")
	pairing, err := env.Exchange(t.Context(), f.Code())
	f.check(err == nil, "fixture pairing failed")
	selection := func(context.Context, *Local, seatView, t3.Environment, t3.Credential) (string, string, error) {
		return "project", driver + "-model", nil
	}
	if len(inputs) != 0 {
		selection = inputs[0]
	}
	installHostedCreate("", base, "", nil,
		func(_, _, _ string) (func() error, contract.Code) {
			if !f.fence.TryRLock() {
				return nil, contract.CodeBusy
			}
			return func() error { f.fence.RUnlock(); return nil }, contract.CodeOK
		}, func(_, _, _, env string) (string, time.Time, contract.Code) {
			f.checkFence(true)
			if f.receipt == "journal-write-failure" {
				f.check(os.Mkdir(f.journal, 0700) == nil, "fixture journal obstruction failed")
			}
			f.check(env == f.EnvironmentID(), "pairing loaded for a different environment")
			return pairing.AccessToken(), pairing.ExpiresAt, contract.CodeOK
		}, selection, true)
	f.lookup = func(thread string) (t3.Projection, error) {
		f.check(f.fence.TryRLock(), "fixture fence acquisition failed")
		defer f.fence.RUnlock()
		return env.Lookup(t.Context(), pairing, thread)
	}
	return f
}

func (f *hostedFixture) check(pass bool, message string, args ...any) {
	f.Helper()
	if !pass {
		f.Fatalf(message, args...)
	}
}

func (f *hostedFixture) checkFence(required bool) {
	if required && f.fence.TryLock() {
		f.fence.Unlock()
		f.Error("exclusive restore was not fenced")
	}
}

func (f *hostedFixture) start(ctx context.Context, explicit bool) (Reply, error) {
	if explicit {
		return f.ReplayAttempt(ctx, f.ref)
	}
	return f.seatWrite(ctx, writeCommand{Request: Request{Operation: "seat.start", RetryKey: hostedKey}, Options: map[string]string{"seat": "seat"}})
}

func (f *hostedFixture) expect(reopen bool, code contract.Code, want t3double.Counts) decodedReply {
	f.Helper()
	raw, beforeErr := os.ReadFile(f.journal)
	reply, err := f.start(f.Context(), reopen)
	var out decodedReply
	current, afterErr := os.ReadFile(f.journal)
	journalOK := !reopen || os.IsNotExist(beforeErr) && os.IsNotExist(afterErr) || beforeErr == nil && afterErr == nil && bytes.Equal(raw, current)
	f.check(err == nil && reply.Code == code && json.Unmarshal(reply.Raw, &out) == nil && out.Code == code &&
		f.CleanText(string(reply.Raw)) && journalOK && sameEffects(f.Counts(), want),
		"expected a redacted %s reply, unchanged replay journal and launch/thread/projection counts %d/%d/%d", code, want.Launch, want.Threads, want.Projection)
	if code == contract.CodeRePairRequired {
		var machine, human bytes.Buffer
		jsonExit := render(&machine, reply.Operation, reply, nil, true)
		humanExit := render(&human, reply.Operation, reply, nil, false)
		f.check(jsonExit == 2 && humanExit == 2 && json.Unmarshal(machine.Bytes(), &out) == nil && out.Code == code &&
			out.NextStep != nil && out.NextStep.Text == "Re-pair with T3." && bytes.HasPrefix(human.Bytes(), []byte(string(code)+": ")) &&
			bytes.Contains(human.Bytes(), []byte("Re-pair with T3.\n")) && f.CleanText(machine.String()+human.String()+f.RequestLog()),
			"re-pair refusal lost its code, guidance, exit status or redaction")
	}
	return out
}

func (f *hostedFixture) saved(marker bool) launchJournal {
	f.Helper()
	a := wpSingleAttempt(f.T, f.local)
	j, err := readDispatchJournal(f.journal, evidenceLaunch)
	info, statErr := os.Stat(f.journal)
	f.check(err == nil && statErr == nil && info.Mode().Perm() == 0600 && j.Hosted != nil && j.Attempt == f.ref &&
		j.Epoch == 3 && j.Hosted.Environment == f.EnvironmentID() && a.Ref == f.ref && a.State == "pending_reconciliation" &&
		(a.Dispatch != nil) == marker && (!marker || *a.Dispatch == (dispatchJournal{evidenceLaunch, "dispatching"})), "durable D74 or open attempt differs")
	return j
}

func sameEffects(got, want t3double.Counts) bool {
	return got.Launch == want.Launch && got.Threads == want.Threads && got.Projection == want.Projection
}

func TestHostedProjectSelection(t *testing.T) {
	// Risk: launching outside the operator-approved workspace or picking one of multiple matches.
	f := newHostedFixture(t, "codex", "fresh", nativeHostedCreateInputs)
	const workspace = "/example/approved"
	f.view["workspace"] = workspace
	reply, err := f.start(t.Context(), false)
	f.check(err == nil && reply.Code == contract.CodePrerequisiteMissing &&
		reply.Command == "agent-bus hosted pair --model codex=<model>" && f.Counts().Launch == 0,
		"a missing model did not refuse with the seat provider's pairing flag")
	f.receipt = ""
	config := filepath.Join(f.local.configDir, hostedConfigFile)
	f.check(os.WriteFile(config, []byte(`{"models":{"codex":"codex-model"}}`), 0600) == nil, "write fixture models")
	other := t3double.Project{ID: "unrelated", WorkspaceRoot: "/example/other"}
	matching := t3double.Project{ID: "matching", WorkspaceRoot: workspace + "/"}
	for _, projects := range [][]t3double.Project{{other}, {other, matching, {ID: "duplicate", WorkspaceRoot: workspace}}} {
		f.SetProjects(projects...)
		reply, err := f.start(t.Context(), true)
		f.check(err == nil && reply.Code == contract.CodeChoiceRequired &&
			bytes.Contains(reply.Raw, []byte("Create or select a T3 project for "+workspace)) &&
			f.Counts().Launch == 0, "missing or ambiguous project did not refuse before launch")
	}
	f.SetProjects(other, matching)
	reply, err = f.start(t.Context(), true)
	f.check(err == nil && reply.Code == contract.CodeOK && sameEffects(f.Counts(), hostedCreated),
		"a unique matching project did not permit one create")
	j := f.saved(true)
	payload, err := t3.EncodeCreate(t3.CreateInput{CommandID: j.Hosted.Command, ThreadID: j.Hosted.Thread,
		ProjectID: matching.ID, Title: launcher.SeatTitle("project", "worker", "machine", "seat"),
		ModelSelection: t3.ModelSelection{InstanceID: "codex-instance", Model: "codex-model"}})
	f.check(err == nil && f.LastLaunchMatches(payload), "create did not select the approved workspace's project")
}

func TestHostedCreateBindsOriginBeforeCredentials(t *testing.T) {
	f := newHostedFixture(t, "codex", "fresh")
	crashWP12At(t, "hosted_journal", func() { _, _ = f.start(t.Context(), false) })
	f.check(f.CredentialRequests() > 0, "first origin never authenticated")
	replacement := t3double.New(nil)
	t.Cleanup(replacement.Close)
	f.check(replacement.EnvironmentID() == f.EnvironmentID() && replacement.Origin() != f.Origin(),
		"fixture must replace only the origin")
	f.check(replacement.WriteRuntime(f.runtimeBase, "userdata") == nil, "replacement runtime publication failed")
	f.expect(true, contract.CodeStateConflict, f.Counts())
	f.check(replacement.CredentialRequests() == 0, "replacement origin received a credential")
}

func TestHostedCreateRecovery(t *testing.T) {
	interrupted := t3double.Counts{Launch: 1, Threads: 1}
	drop := t3double.Action{Mode: "drop"}
	for _, tc := range []struct {
		name, driver, checkpoint, faultStage string
		fault                                t3double.Action
		code                                 contract.Code
		want                                 t3double.Counts
	}{
		{"journal-only", "codex", "hosted_journal", "", t3double.Action{}, "", t3double.Counts{}},
		{"reply-interrupted", "claude", "hosted_reply", "", t3double.Action{}, "", interrupted},
		{"pre-commit-drop", "codex", "", "launch-before-commit", drop, "outcome_unknown", t3double.Counts{Launch: 1}},
		{"post-commit-drop", "claude", "", "launch-after-commit", drop, "outcome_unknown", interrupted},
		{"confirmed-checkpoints", "codex", "", "", t3double.Action{}, "ok", hostedCreated},
		{"typed-projection-miss", "codex", "", "projection", t3double.Action{Mode: "miss"}, "outcome_unknown", hostedCreated},
		{"wrong-nested-id", "codex", "", "projection", t3double.Action{Body: `{"_tag":"Success","value":{"thread":{"id":"other"},"messages":[],"runs":[]}}`}, "outcome_unknown", hostedCreated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newHostedFixture(t, tc.driver, "fresh")
			f.fault.Store(&hostedFault{tc.faultStage: func() t3double.Action { return tc.fault }})
			watch := tc.name == "confirmed-checkpoints"
			writes, replies := 0, 0
			if watch {
				frame := make(chan struct{})
				f.fault.Store(&hostedFault{"launch-after-commit": func() t3double.Action {
					select {
					case frame <- struct{}{}:
						return t3double.Action{}
					case <-time.After(2 * time.Second):
						return drop
					}
				}})
				crashPoint = func(stage string) {
					if stage == "hosted_reply" {
						replies++
						f.check(f.Counts().Projection == 0, "lookup preceded validated-reply checkpoint")
					}
				}
				t3.AfterLaunchWrite = func() {
					writes++
					select {
					case <-frame:
					case <-time.After(2 * time.Second):
						t.Fatal("complete frame unavailable at checkpoint")
					}
				}
			}
			if tc.checkpoint != "" {
				crashWP12At(t, tc.checkpoint, func() { _, _ = f.start(t.Context(), false) })
			} else {
				f.expect(false, tc.code, tc.want)
			}
			j := f.saved(tc.checkpoint != "hosted_journal")
			wire := fmt.Appendf(nil, `{"commandId":%q,"threadId":%q,"projectId":"project","title":"project worker @machine · seat","modelSelection":{"instanceId":%q,"model":%q},"runtimeMode":"approval-required","interactionMode":"default","workspaceStrategy":{"type":"root"}}`, j.Hosted.Command, j.Hosted.Thread, tc.driver+"-instance", tc.driver+"-model")
			n := f.Counts()
			f.check(sha256Hex(wire) == j.Hosted.Request && (n.Launch == 0 || f.LastLaunchMatches(wire)) &&
				(tc.checkpoint == "" || sameEffects(n, tc.want)) && f.view["state"] == "starting" &&
				bytes.Equal(jsonValue(f.view["reservation"]), f.launch) && f.view["bound_session"] == nil, "launch or original reservation differs")
			if tc.checkpoint == "hosted_journal" {
				f.receipt = "lost"
				f.expect(true, contract.CodeOutcomeUnknown, n)
				f.saved(false)
				f.check(f.Counts() == n, "inconclusive receipt contacted T3")
			}
			if tc.fault.Mode == "miss" {
				_, err := f.lookup(j.Hosted.Thread)
				f.check(err == t3.ProjectionMissing, "correlated projection failure lost its type")
			}
			f.check(!watch || writes == 1 && replies == 1, "checkpoint counts differ")
			f.receipt, crashPoint, t3.AfterLaunchWrite = "", nil, nil
			before := f.Counts()
			f.fault.Store(&hostedFault{"projection": func() t3double.Action {
				if n := f.Counts(); n.Launch-before.Launch != n.Projection-before.Projection || !f.LastLaunchMatches(wire) {
					t.Error("projection preceded exact launch replay")
				}
				return t3double.Action{}
			}})
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			results := make(chan bool, 2)
			reopen := func() {
				r, err := f.start(ctx, true)
				results <- err == nil && r.Code == contract.CodeOK && f.CleanText(string(r.Raw))
			}
			go reopen()
			go reopen()
			for range 2 {
				select {
				case ok := <-results:
					f.check(ok, "concurrent reopen failed")
				case <-ctx.Done():
					t.Fatal("concurrent reopen exceeded its deadline")
				}
			}
			f.fault.Store(nil)
			n = f.Counts()
			p, err := f.lookup(j.Hosted.Thread)
			f.check(sameEffects(n, t3double.Counts{Launch: before.Launch + 2, Threads: 1, Projection: before.Projection + 2}) &&
				*f.saved(true).Hosted == *j.Hosted && (!watch || writes == 1 && replies == 1) && err == nil &&
				p.Thread.ID == j.Hosted.Thread && len(p.Messages) == 0 && len(p.Runs) == 0, "exact replay, checkpoint or direct projection differs")
		})
	}
}

func TestHostedCreateAccountFingerprint(t *testing.T) {
	account, err := user.LookupId(strconv.Itoa(os.Geteuid()))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"pre-change journal", "account changed before socket"} {
		t.Run(name, func(t *testing.T) {
			f := newHostedFixture(t, "codex", "fresh")
			f.config.LaunchAccount = &account.Username
			f.check(f.local.WriteConfig(f.config, nil) == nil, "fixture config write failed")
			if name == "pre-change journal" {
				crashWP12At(t, "hosted_journal", func() { _, _ = f.start(t.Context(), false) })
				j := f.saved(false)
				username, _ := json.Marshal(account.Username)
				uid, _ := json.Marshal(account.Uid)
				j.Hosted.Target = fmt.Sprintf("%x", sha256.Sum256([]byte(`{"Account":`+string(username)+`,"UID":`+string(uid)+`}`)))
				seedLaunchJournal(t, f.Client, j)
				f.receipt, crashPoint = "", nil
				f.expect(true, contract.CodeOK, hostedCreated)
				return
			}
			preflight, writes := false, 0
			t3.AfterLaunchWrite = func() { writes++ }
			crashPoint = func(stage string) {
				if stage != "dispatching" {
					return
				}
				preflight = true
				other, err := user.LookupId("0")
				if account.Uid == "0" {
					other, err = user.Lookup("nobody")
				}
				f.check(err == nil, "fixture second account lookup failed")
				f.config.LaunchAccount = &other.Username
				f.check(f.local.WriteConfig(f.config, nil) == nil, "fixture config change failed")
			}
			f.expect(false, contract.CodeStateConflict, t3double.Counts{})
			f.check(preflight && writes == 0, "expected completed preflight and no launch frame")
		})
	}
}

func TestHostedCreateRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, faultStage string
		reopen           bool
		code             contract.Code
		fault            t3double.Action
		setup            func(*hostedFixture)
		legacyTarget     *launchTarget
	}{
		{name: "matching-epoch-fence", code: "ok"},
		{name: "hold-then-release", code: "state_conflict"},
		{name: "hold-then-release-during-config", code: "state_conflict", faultStage: "config"},
		{name: "missing-pin", code: "state_conflict"},
		{name: "nil-hook-with-journal", reopen: true, code: "state_conflict", setup: func(*hostedFixture) { hostedCreateHook = nil }},
		{name: "restore-contention", code: "busy"},
		{name: "changed-environment", reopen: true, code: "state_conflict", faultStage: "descriptor", fault: t3double.Action{Body: `{"environmentId":"other"}`}},
		{name: "changed-account-uid", reopen: true, code: "state_conflict"},
		{name: "changed-payload", reopen: true, code: "retry_key_reused", setup: func(f *hostedFixture) { f.view["project"] = "other" }},
		{name: "changed-executable", reopen: true, code: "ok", setup: func(f *hostedFixture) { f.config.ProviderProgram = "other" }},
		{name: "replaced-reservation", reopen: true, code: "state_conflict"},
		{name: "bound", reopen: true, code: "state_conflict", setup: func(f *hostedFixture) { f.view["bound_session"] = wpSession }},
		{name: "stale", reopen: true, code: "could_not_check"},
		{name: "marker-only", reopen: true, code: "state_conflict", setup: func(f *hostedFixture) { f.check(os.Remove(f.journal) == nil, "fixture journal removal failed") }},
		{name: "malformed-D74", reopen: true, code: "record_corrupt"},
		{name: "unsafe-D74", reopen: true, code: "unsafe_location", setup: func(f *hostedFixture) { f.check(os.Chmod(f.journal, 0644) == nil, "fixture chmod failed") }},
		{name: "D63-with-target", reopen: true, code: "state_conflict", legacyTarget: &launchTarget{Endpoint: "fixture"}},
		{name: "D63-without-target", reopen: true, code: "state_conflict"},
		{name: "journal-write-failure", code: "unsafe_location"},
		{name: "marker-write-failure", code: "unsafe_location"},
		{name: "terminal-426", code: "version_unsupported", faultStage: "upgrade", fault: t3double.Action{Status: 426}},
		{name: "upgrade-401", reopen: true, code: contract.CodeRePairRequired, faultStage: "upgrade", fault: t3double.Action{Status: 401}},
		{name: "invalid-config", code: "response_invalid", faultStage: "config", fault: t3double.Action{Body: `{"_tag":"Success","value":{}}`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newHostedFixture(t, "codex", "")
			var j launchJournal
			if tc.reopen {
				f.expect(false, contract.CodeOK, hostedCreated)
				j = f.saved(true)
			}
			f.receipt = tc.name
			if tc.setup != nil {
				tc.setup(f)
			}
			switch tc.name {
			case "restore-contention":
				f.check(f.fence.TryLock(), "fixture restore lock failed")
				defer f.fence.Unlock()
			case "changed-account-uid", "changed-executable":
				if tc.name == "changed-account-uid" {
					account, err := user.LookupId("0")
					if os.Geteuid() == 0 {
						account, err = user.Lookup("nobody")
					}
					f.check(err == nil, "fixture account lookup failed")
					f.config.LaunchAccount = &account.Username
				}
				f.check(f.local.WriteConfig(f.config, nil) == nil, "fixture config write failed")
			case "replaced-reservation":
				f.view["reservation"] = json.RawMessage(bytes.ReplaceAll(f.launch, []byte(evidenceLaunch), []byte("l-00000000000000000000000002")))
			case "malformed-D74":
				f.check(os.WriteFile(f.journal, bytes.Replace(jsonValue(j), []byte(`"command_id":`), []byte(`"extra":0,"command_id":`), 1), 0600) == nil, "fixture journal write failed")
			case "D63-with-target", "D63-without-target":
				j.Hosted, j.Target = nil, tc.legacyTarget
				seedLaunchJournal(t, f.Client, j)
				legacy, err := readDispatchJournal(f.journal, evidenceLaunch)
				f.check(err == nil && legacy.Hosted == nil && (legacy.Target != nil) == (j.Target != nil), "legacy journal form differs")
			case "marker-write-failure":
				crashPoint = func(stage string) {
					if stage == "hosted_journal" {
						path := f.local.attemptFile(f.ref)
						f.check(os.Remove(path) == nil && os.Mkdir(path, 0700) == nil, "fixture marker obstruction failed")
					}
				}
			}
			f.fault.Store(&hostedFault{tc.faultStage: func() t3double.Action {
				if tc.name == "hold-then-release-during-config" && f.Counts().Config == 2 {
					f.configEpoch.Store(4)
					f.configEpoch.Store(5)
				}
				return tc.fault
			}})
			want := f.Counts()
			if tc.code == contract.CodeOK {
				want.Launch, want.Threads, want.Projection = want.Launch+1, 1, want.Projection+1
			}
			r := f.expect(tc.reopen, tc.code, want)
			if tc.code == contract.CodeOK {
				f.saved(true)
			} else if tc.name == "hold-then-release" || tc.name == "missing-pin" {
				_, err := os.Stat(f.journal)
				f.check(os.IsNotExist(err), "epoch refusal published a journal")
			}
			switch tc.name {
			case "hold-then-release-during-config":
				f.check(f.Counts().Config == 2 && f.configEpoch.Load() == 5, "hold and release did not occur during the second config call")
			case "terminal-426":
				want.Descriptor, want.Upgrade, want.Protocol2 = want.Descriptor+2, want.Upgrade+1, want.Protocol2+1
				f.check(f.Counts() == want && r.NextStep != nil && r.NextStep.Text == "Check that T3 supports orchestration protocol 2.", "426 retried or lost protocol guidance")
			case "restore-contention":
				f.check(f.Counts() == want && r.RetryAfter != nil && *r.RetryAfter == 1, "busy receipt reached T3 or lost retry advice")
			case "matching-epoch-fence":
				f.check(f.fence.TryLock(), "shared fence remained held")
				f.fence.Unlock()
			}
		})
	}
}
