package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

type adoptSent struct {
	key, subject string // subject is source, staged or other
	body         map[string]any
	locked       bool // The seat's provision lock was held while the request was served.
}

// adoptStartBus is one seat's bus through an adoption (D122): seatBus's seat
// transitions, the adoption mark with seat.start's guard, and a seat.adopt that
// moves the session credential once. The server rules are WP04's and WP05's;
// this stands in for them so that the tests prove the commands.
type adoptStartBus struct {
	*seatBus
	profile    *Local // The seat's launch profile.
	workspace  string
	keys       [2]string
	live, left bool   // The hand session's provider is running; the session left.
	moved      string // The digest that authenticates the session once the credential moved.
	lose       string // "sent" loses the next seat.adopt before the bus sees it, "committed" after it commits.
	adopts     []adoptSent
	checkOnly  []bool   // For each seat.start, whether it was check-only.
	seen       []string // Every staged replacement, for the secret scan.
	printed    bytes.Buffer
	dispatched *[]launcher.ChildInput
}

func newAdoptStartBus(t *testing.T) *adoptStartBus {
	t.Helper()
	b := &adoptStartBus{seatBus: &seatBus{t: t}, keys: [2]string{"example-seat-add-retry-key", "example-start-retry-key"}}
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b.workspace = workspace
	b.view = map[string]any{"id": adoptSeat, "project": "project", "role": "worker", "machine": "example", "backend": "terminal",
		"provider": "claude_code", "workspace": workspace, "state": "vacant", "hold": false, "hold_epoch": 2,
		"reservation": nil, "bound_session": nil, "session_state": "away", "conversation_ref": wpConversation}
	b.mark("source")
	b.fixture = wpFake(t, b.serve)
	previous := readDial
	readDial = writeDial
	b.dispatched = detachedChild(t)
	// The hand profile joined the conversation.
	if err := b.fixture.local.updateBearers(func(st *bearerStore) error {
		st.Base = &baseEntry{wpBase, wpAgent, "example-base"}
		st.Sessions = []sessionEntry{{wpConversation, wpSession, "project", "worker", adoptSource, ""}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	home, err := filepath.EvalSymlinks(os.Getenv("HOME"))
	if err != nil {
		t.Fatal(err)
	}
	dir := launcher.TerminalProfileDir(launcher.PrivateTerminalDir(home), b.fixture.config.Origin, b.fixture.config.Hat,
		launcher.SeatTitle("project", "worker", "example", adoptSeat))
	b.profile = NewLocal(dir, dir)
	// seat.start's order for a marked seat (WP05): departure, live, the exit guard.
	b.refuseStart = func(body map[string]any) []byte {
		mark, _ := b.view["adoption"].(map[string]string)
		refusal := contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]any{"reason": "provider_exit_unconfirmed"}).
			WithCommand("agent-bus start --seat " + adoptSeat + " --provider-exited")
		switch {
		case mark == nil || mark["credential"] != "source" || body["mode"] != "resume":
			return nil
		case b.left:
			refusal = contract.Refuse(contract.CodeNotMember).WithData(map[string]any{"disposition": "fresh"}).WithCommand("agent-bus start --seat " + adoptSeat)
		case b.live:
			refusal = contract.Refuse(contract.CodeSessionLive)
		}
		return contract.RefusalEnvelope("seat.start", refusal)
	}
	// Every record is scanned as it is published: settlement removes attempt files.
	crashPoint = func(string) { b.scan() }
	t.Cleanup(func() {
		readDial, crashPoint = previous, nil
		b.scan()
	})
	return b
}

func (b *adoptStartBus) mark(credential string) {
	b.view["adoption"] = nil
	if credential != "" {
		b.view["adoption"] = map[string]string{"session": wpSession, "credential": credential}
	}
}

func (b *adoptStartBus) serve(req *http.Request) (int, []byte) {
	switch req.URL.Path {
	case "/v1/seat/adopt":
		return b.adopt(req)
	case "/v1/seat/start":
		b.checkOnly = append(b.checkOnly, req.Header.Get(contract.SeatStartCheckOnlyHeader) == "true")
	case "/v1/seat/configure":
		b.mark("") // The fenced fresh configure clears the mark (WP04).
	}
	return b.seatBus.serve(req)
}

func (b *adoptStartBus) adopt(req *http.Request) (int, []byte) {
	sent := adoptSent{key: req.Header.Get("Idempotency-Key"), subject: "other"}
	if raw, _ := io.ReadAll(req.Body); json.Unmarshal(raw, &sent.body) != nil {
		b.t.Fatal("seat.adopt carried no JSON body")
	}
	proof, _ := strings.CutPrefix(req.Header.Get(contract.SessionAuthorizationHeader), "Bearer ")
	switch staged := b.staged(); proof {
	case adoptSource:
		sent.subject = "source"
	case staged:
		sent.subject = "staged"
	}
	free, err := platform.LockWithin(filepath.Join(b.fixture.local.SeatDir(adoptSeat), "provision.lock"), false, 0)
	if sent.locked = err != nil; !sent.locked {
		_ = free()
	}
	b.adopts = append(b.adopts, sent)
	lose := b.lose
	if b.lose = ""; lose == "sent" {
		return 0, nil
	}
	digest, _ := sent.body["bearer_sha256"].(string)
	switch {
	case b.moved == "" && proof != adoptSource || b.moved != "" && sha256Hex([]byte(proof)) != b.moved:
		return 401, wpRefused(adoptOp, contract.CodeUnauthenticated)
	case b.moved != "" && digest != b.moved:
		return adoptRefusal(contract.CodeStateConflict, nil, "agent-bus seat status --seat "+adoptSeat)
	case b.live && sent.body["provider_exited"] == true:
		return adoptRefusal(contract.CodeSessionLive, nil, "")
	}
	credential, reason := "unchanged", any("provider_exit_unconfirmed")
	switch {
	case b.live:
		reason = "session_live"
	case b.moved != "" || sent.body["provider_exited"] == true:
		credential, reason, b.moved = "moved", nil, digest
		b.mark("seat")
	}
	if lose == "committed" {
		return 0, nil
	}
	return 200, wpOK(adoptOp, map[string]any{"seat": map[string]any{"id": adoptSeat, "state": "vacant", "hold_epoch": 2},
		"adoption": map[string]any{"session": wpSession, "credential": credential, "reason": reason,
			"candidate": sha256Hex([]byte("agent-bus seat.adopt candidate\x00" + digest))}})
}

func (b *adoptStartBus) seat() bearerStore {
	b.t.Helper()
	st, err := b.profile.loadBearers()
	if err != nil {
		b.t.Fatal(err)
	}
	return st
}

// staged is the replacement staged in the seat profile, remembered for the scan.
func (b *adoptStartBus) staged() string {
	st := b.seat()
	for _, s := range st.Sessions {
		if !slices.Contains(b.seen, s.Bearer) {
			b.seen = append(b.seen, s.Bearer)
		}
	}
	for _, p := range st.Pending {
		if !slices.Contains(b.seen, p.Bearer) {
			b.seen = append(b.seen, p.Bearer)
		}
		return p.Bearer
	}
	return ""
}

// scan guards C-003: nothing printed, and no file of the hand profile's state
// folder (attempt records, the checkpoint, start proofs), holds the source
// bearer, a replacement or the digest of either. Only an attempt record may
// hold a replacement's digest, as its intent. No bearer is rotated by a join
// here, so the post-join bearer is WP09's to scan. A failure names no value.
func (b *adoptStartBus) scan() {
	b.staged()
	(&adoptBus{t: b.t, local: b.fixture.local, seen: b.seen}).clean()
	secrets := []string{adoptSource, sha256Hex([]byte(adoptSource)), "example-operator", "example-base"}
	for _, bearer := range b.seen {
		secrets = append(secrets, bearer, sha256Hex([]byte(bearer)))
	}
	if slices.ContainsFunc(secrets, func(s string) bool { return bytes.Contains(b.printed.Bytes(), []byte(s)) }) {
		b.t.Error("a command printed a bearer or a bearer's digest")
	}
}

// provision writes the checkpoint that a finished seat add --conversation
// leaves. This package cannot import internal/install, whose seat add writes
// the file (install imports cli), so it is written here in the exact shape of
// seat-provision.schema.json, as install writes it, and checked against it.
func (b *adoptStartBus) provision(outcome AdoptOutcome) {
	b.t.Helper()
	raw, err := json.MarshalIndent(map[string]any{"bus_origin": b.fixture.config.Origin, "seat": adoptSeat, "project": "project", "role": "worker",
		"machine": "example", "backend": "terminal", "autostart": false, "workspace": b.workspace, "conversation": wpConversation,
		"operator_profile": b.fixture.local.OperatorProfile(), "retry_keys": b.keys, "step": "approved", "mode": "adopt",
		"adopt_session": wpSession, "outcome": outcome}, "", "  ")
	if err != nil {
		b.t.Fatal(err)
	}
	if err := os.MkdirAll(b.fixture.local.SeatDir(adoptSeat), 0700); err != nil {
		b.t.Fatal(err)
	}
	if err := os.WriteFile(b.checkpointFile(), append(raw, '\n'), 0600); err != nil {
		b.t.Fatal(err)
	}
	b.checkpoint()
}

func (b *adoptStartBus) checkpointFile() string {
	return filepath.Join(b.fixture.local.SeatDir(adoptSeat), "provision.json")
}

// checkpoint reads the checkpoint back. Whatever start wrote, the file still
// matches the published schema and keeps what seat add put there.
func (b *adoptStartBus) checkpoint() (outcome AdoptOutcome) {
	b.t.Helper()
	raw, err := os.ReadFile(b.checkpointFile())
	if err != nil {
		b.t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	design := filepath.Join("..", "..", "docs", "design")
	for _, path := range []string{"slice-1-contracts/schemas/common.schema.json", "slice-4-contracts/schemas/local/seat-provision.schema.json"} {
		schema, err := os.ReadFile(filepath.Join(design, filepath.FromSlash(path)))
		if err != nil {
			b.t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema))
		if err != nil {
			b.t.Fatal(err)
		}
		if err := compiler.AddResource(doc.(map[string]any)["$id"].(string), doc); err != nil {
			b.t.Fatal(err)
		}
	}
	schema, err := compiler.Compile("urn:agent-bus:contract:local.seat-provision:1")
	if err != nil {
		b.t.Fatal(err)
	}
	waitValid(b.t, schema, raw)
	var p struct {
		Seat, Workspace, Step string
		Keys                  [2]string `json:"retry_keys"`
		Outcome               AdoptOutcome
	}
	if json.Unmarshal(raw, &p) != nil || p.Seat != adoptSeat || p.Workspace != b.workspace || p.Step != "approved" || p.Keys != b.keys {
		b.t.Fatal("the checkpoint lost a member that seat add wrote")
	}
	return p.Outcome
}

// pending is a seat that seat add --conversation recorded without the
// declaration: the mark is source and the credential is still the hand profile's.
func (b *adoptStartBus) pending() *adoptStartBus {
	b.provision(AdoptOutcome{Credential: "pending", Reason: "provider_exit_unconfirmed"})
	return b
}

func (b *adoptStartBus) start(args ...string) (int, string) {
	b.t.Helper()
	exit, stdout := b.run(append(append([]string{"start"}, args...), "--json")...)
	b.printed.WriteString(stdout)
	b.printed.Write(b.stderr.Bytes())
	return exit, stdout
}

// unsettled leaves the deferred move's attempt pending behind a lost reply:
// the bus either never saw the request ("sent") or committed it ("committed").
func (b *adoptStartBus) unsettled(lose string) (ref string) {
	b.t.Helper()
	b.pending().lose = lose
	if exit, stdout := b.start("--seat", adoptSeat, "--provider-exited"); exit != 3 || !strings.Contains(stdout, `"code":"outcome_unknown"`) {
		b.t.Fatalf("a lost seat.adopt reply was not reported as unknown: exit %d, %s", exit, stdout)
	}
	ref = sha256Hex([]byte(adoptOp + "\x00" + b.fixture.config.Origin + "\x00" + adoptSeat + "\x00" + b.keys[1]))[:16]
	if a, err := b.fixture.local.readAttempt(ref); err != nil || a.State != "pending_reconciliation" || b.staged() == "" {
		b.t.Fatalf("the lost deferred move left no attempt and candidate to recover: %v", err)
	}
	return ref
}

func (b *adoptStartBus) recorded(ref string) bool {
	_, err := b.fixture.local.readAttempt(ref)
	return err == nil
}

func (b *adoptStartBus) subjects() (subjects []string) {
	for _, sent := range b.adopts {
		subjects = append(subjects, sent.subject)
	}
	return subjects
}

// wantResumed checks that the start went on to an ordinary resume of the
// conversation, and that only the seat's launch profile holds the session.
func (b *adoptStartBus) wantResumed(exit int, stdout string) {
	b.t.Helper()
	st := b.seat()
	hand, err := b.fixture.local.loadBearers()
	if err != nil {
		b.t.Fatal(err)
	}
	_, kept := hand.sessionFor(wpConversation)
	if exit != 0 || len(*b.dispatched) != 1 || (*b.dispatched)[0].Mode != "resume" || (*b.dispatched)[0].Conversation != wpConversation ||
		len(b.configures) != 0 || len(st.Pending) != 0 || len(st.Sessions) != 1 || st.Sessions[0].Session != wpSession ||
		st.Sessions[0].Seat != adoptSeat || kept || b.checkpoint() != (AdoptOutcome{Credential: "moved", SourceEntry: "deleted"}) {
		b.t.Fatalf("the seat did not resume its session with one seat-profile credential: exit %d, dispatched %+v, %s", exit, *b.dispatched, stdout)
	}
}

// wantUntouched checks that a refused start reserved, staged and recorded nothing.
func (b *adoptStartBus) wantUntouched() {
	b.t.Helper()
	attempts, _ := os.ReadDir(filepath.Join(b.fixture.local.stateDir, "attempts"))
	proofs, _ := os.ReadDir(filepath.Join(b.fixture.local.stateDir, "start-proofs"))
	if _, err := os.Lstat(b.profile.bearerFile()); !errors.Is(err, os.ErrNotExist) || len(attempts)+len(proofs) != 0 || len(*b.dispatched) != 0 ||
		slices.Contains(b.checkOnly, false) || len(b.adopts) != 0 || b.checkpoint().Credential != "pending" {
		b.t.Fatalf("a refused start left something behind: %d attempts, %d proofs, %d adoptions", len(attempts), len(proofs), len(b.adopts))
	}
	if source, found := (&adoptBus{t: b.t, local: b.fixture.local}).source(); !found || source.Bearer != adoptSource {
		b.t.Fatal("a refused start touched the hand profile's entry")
	}
}

func refusedWith(stdout string, code contract.Code, command string) bool {
	var reply struct {
		Code contract.Code
		Next struct{ Command string } `json:"next_step"`
	}
	return json.Unmarshal([]byte(stdout), &reply) == nil && reply.Code == code && reply.Next.Command == command
}

// TestAdoptRecoveryAndStart is the driver of vector adopt-recovery-start
// (D122): start --seat on an adopted seat, and --attempt with and without
// --discard for a seat.adopt, against a faked bus.
func TestAdoptRecoveryAndStart(t *testing.T) {
	plain, flagged := "agent-bus start --seat "+adoptSeat, "agent-bus start --seat "+adoptSeat+" --provider-exited"

	// Risk: a replay bypasses the provision lock and races seat add, or presents
	// the source bearer for a flagged body with no fresh declaration.
	t.Run("replay-hand-off", func(t *testing.T) {
		b := newAdoptStartBus(t)
		ref := b.unsettled("sent")
		exit, stdout := b.start("--attempt", ref)
		if exit == 0 || !refusedWith(stdout, contract.CodeCouldNotCheck, flagged) || !slices.Equal(b.subjects(), []string{"source", "staged"}) ||
			!b.adopts[1].locked || !b.recorded(ref) || b.staged() == "" {
			t.Fatalf("an undeclared replay presented %v, or was not told to declare: exit %d, %s", b.subjects(), exit, stdout)
		}
		// The move committed after all: the replay settles it through the seat flow.
		b.moved, b.view["adoption"] = sha256Hex([]byte(b.staged())), map[string]string{"session": wpSession, "credential": "seat"}
		exit, stdout = b.start("--attempt", ref)
		st := b.seat()
		if exit != 0 || !slices.Equal(b.subjects(), []string{"source", "staged", "staged"}) || !b.adopts[2].locked || b.adopts[2].key != b.keys[1] ||
			b.recorded(ref) || len(st.Pending) != 0 || len(st.Sessions) != 1 || st.Sessions[0].Seat != adoptSeat ||
			b.checkpoint().Credential != "moved" || len(b.starts) != 1 {
			t.Fatalf("a replay of a committed move did not settle through the seat flow: exit %d, %s", exit, stdout)
		}
	})

	// Risk: a discard erases the record and leaves the candidate and a created profile behind.
	t.Run("discard-hand-off", func(t *testing.T) {
		b := newAdoptStartBus(t)
		ref := b.unsettled("sent")
		exit, stdout := b.start("--attempt", ref, "--discard")
		if _, err := os.Lstat(filepath.Dir(filepath.Dir(b.profile.configDir))); exit != 0 || b.recorded(ref) || !errors.Is(err, os.ErrNotExist) ||
			len(b.adopts) != 1 || !strings.Contains(stdout, `"target":"`+ref+`"`) {
			t.Fatalf("a discard left the attempt, the candidate or the created seat profile: exit %d, %s", exit, stdout)
		}
		if source, found := (&adoptBus{t: t, local: b.fixture.local}).source(); !found || source.Bearer != adoptSource || b.checkpoint().Credential != "pending" {
			t.Fatal("a discard touched the hand profile's entry or the checkpoint's outcome")
		}
	})

	// Risk: a discard strands the session's only usable credential.
	t.Run("discard-refused-when-moved", func(t *testing.T) {
		b := newAdoptStartBus(t)
		ref := b.unsettled("committed")
		exit, stdout := b.start("--attempt", ref, "--discard")
		if exit == 0 || !refusedWith(stdout, contract.CodeStateConflict, plain) || !b.recorded(ref) || b.staged() == "" || len(b.adopts) != 1 {
			t.Fatalf("a discard after the move was not refused with everything kept: exit %d, %s", exit, stdout)
		}
	})

	// Risk: start runs a second provider beside a live hand provider (US2).
	t.Run("start-live-refused", func(t *testing.T) {
		for _, args := range [][]string{{"--seat", adoptSeat}, {"--seat", adoptSeat, "--provider-exited"}} {
			b := newAdoptStartBus(t).pending()
			b.live, b.view["session_state"] = true, "working"
			exit, stdout := b.start(args...)
			if exit == 0 || !refusedWith(stdout, contract.CodeSessionLive, plain) {
				t.Fatalf("%v: a live hand session was not refused: exit %d, %s", args, exit, stdout)
			}
			b.wantUntouched()
		}
	})

	// Risk: an away hand session is cut over without the operator's declaration (FR-006).
	t.Run("start-guard-names-flag", func(t *testing.T) {
		b := newAdoptStartBus(t).pending()
		exit, stdout := b.start("--seat", adoptSeat)
		if exit == 0 || !refusedWith(stdout, contract.CodeCouldNotCheck, flagged) || !strings.Contains(stdout, `"reason":"provider_exit_unconfirmed"`) ||
			!slices.Equal(b.checkOnly, []bool{true}) {
			t.Fatalf("the guard did not reach the operator from one check-only start: exit %d, starts %v, %s", exit, b.checkOnly, stdout)
		}
		b.wantUntouched()
	})

	// Risk: the deferred move reuses seat add's key, or the start stops after the move (FR-007).
	t.Run("start-deferred-move", func(t *testing.T) {
		b := newAdoptStartBus(t).pending()
		b.replayStart = true
		exit, stdout := b.start("--seat", adoptSeat, "--provider-exited")
		b.wantResumed(exit, stdout)
		reference, err := WorkspaceReference(b.workspace)
		if err != nil {
			t.Fatal(err)
		}
		if sent := b.adopts; len(sent) != 1 || sent[0].key != b.keys[1] || sent[0].subject != "source" || !sent[0].locked ||
			sent[0].body["provider_exited"] != true || sent[0].body["workspace_ref"] != reference || sent[0].body["project"] != nil ||
			len(b.checkOnly) < 2 || !b.checkOnly[0] || b.checkOnly[1] || b.starts[1]["mode"] != "resume" {
			t.Fatalf("the start was not a check, one deferred seat.adopt under the second key, then a resume: %+v, starts %v", b.adopts, b.checkOnly)
		}
		adoptRequestValid(t, jsonValue(b.adopts[0].body))
	})

	// Risk: a lost deferred reply is refused as a flag on a moved seat, or the start resumes with no promoted credential.
	t.Run("start-deferred-lost-reply", func(t *testing.T) {
		for _, args := range [][]string{{"--seat", adoptSeat}, {"--seat", adoptSeat, "--provider-exited"}} {
			b := newAdoptStartBus(t)
			b.unsettled("committed")
			b.replayStart = true
			exit, stdout := b.start(args...)
			b.wantResumed(exit, stdout)
			if !slices.Equal(b.subjects(), []string{"source", "staged"}) || !b.adopts[1].locked || !slices.Equal(b.checkOnly[:2], []bool{true, false}) {
				t.Fatalf("%v: the rerun did not reconcile with the candidate before it started: %v, starts %v", args, b.subjects(), b.checkOnly)
			}
		}
	})

	// Risk: the client decides departure itself, or follows the guard past the server's fresh answer.
	t.Run("start-fresh-on-departure", func(t *testing.T) {
		b := newAdoptStartBus(t).pending()
		b.left, b.replayStart, b.view["session_state"] = true, true, "retired"
		exit, stdout := b.start("--seat", adoptSeat, "--provider-exited")
		fresh, _ := b.view["conversation_ref"].(string)
		if exit != 0 || len(b.adopts) != 0 || !b.checkOnly[0] || len(b.configures) != 1 || b.configures[0]["expected_conversation"] != wpConversation ||
			fresh == wpConversation || b.view["adoption"] != nil || len(*b.dispatched) != 1 || (*b.dispatched)[0].Mode != "new" ||
			(*b.dispatched)[0].Conversation != fresh || !strings.Contains(stdout, `"identity_resumed":false`) {
			t.Fatalf("a departed session did not start fresh on the server's answer: exit %d, adoptions %d, %s", exit, len(b.adopts), stdout)
		}
	})

	// Risk: a seat whose credential already moved asks for the declaration again (NFR-003).
	t.Run("start-after-moved", func(t *testing.T) {
		b := newAdoptStartBus(t)
		b.provision(AdoptOutcome{Credential: "moved", SourceEntry: "deleted"})
		b.mark("seat")
		b.replayStart = true
		exit, stdout := b.start("--seat", adoptSeat)
		if exit != 0 || len(b.adopts) != 0 || b.checkOnly[0] || b.starts[0]["mode"] != "resume" || len(*b.dispatched) != 1 || (*b.dispatched)[0].Mode != "resume" {
			t.Fatalf("a moved seat did not resume plainly: exit %d, starts %v, %s", exit, b.checkOnly, stdout)
		}
	})

	// Risk: the declaration passes a launch fence, or moves a credential on a seat that is no adoption (D2(a)).
	t.Run("flag-refused-launch-record", func(t *testing.T) {
		for name, arrange := range map[string]func(*adoptStartBus){
			"no mark":       func(b *adoptStartBus) { b.mark("") },
			"launch record": func(b *adoptStartBus) { b.reserve("ready") },
		} {
			b := newAdoptStartBus(t).pending()
			arrange(b)
			exit, stdout := b.start("--seat", adoptSeat, "--provider-exited")
			if exit == 0 || !refusedWith(stdout, contract.CodeStateConflict, plain) || len(b.starts) != 0 {
				t.Fatalf("%s: the declaration was not refused before anything was sent: exit %d, %s", name, exit, stdout)
			}
			b.wantUntouched()
		}
	})
}

// Risk (NFR-003): finishing a live adoption takes more than the one adoption
// command, start --seat and one --provider-exited rerun, or a file edited by
// hand. US2's sequence runs with each next command taken from the last reply.
func TestAdoptionStepCount(t *testing.T) {
	b := newAdoptStartBus(t)
	b.mark("")
	// Command 1, seat add --conversation without the declaration: its
	// seat.adopt, sent by the code seat add calls, and the checkpoint seat add
	// saves around it (see provision).
	save := func(outcome AdoptOutcome) { b.provision(outcome) }
	request := AdoptRequest{Seat: adoptSeat, Conversation: wpConversation, Session: wpSession, Agent: wpAgent, Project: "project", Role: "worker",
		Machine: "example", Workspace: b.workspace, WorkspaceRef: "example-reference", Config: &AdoptSeatConfig{Provider: "claude_code"}, RetryKey: b.keys[0]}
	var cp AdoptCheckpoint
	outcome, _, err := NewClient(b.fixture.local, nil).Adopt(t.Context(), request, &cp, func() error { return nil })
	if err != nil || outcome != (AdoptOutcome{Credential: "pending", Reason: "provider_exit_unconfirmed"}) {
		t.Fatalf("seat add did not record the adoption as pending: %v", err)
	}
	save(outcome)
	b.mark("source")
	// Command 2 is the launch line seat add prints for a session it has not
	// seen exit, without the flag: the refusal names command 3.
	commands := 1
	next := []string{"start", "--seat", adoptSeat}
	for range 2 {
		commands++
		b.replayStart = true
		exit, stdout := b.start(next[1:]...)
		if exit == 0 {
			b.wantResumed(exit, stdout)
			break
		}
		var refusal struct {
			Next struct{ Command string } `json:"next_step"`
		}
		if json.Unmarshal([]byte(stdout), &refusal) != nil || refusal.Next.Command == "" {
			t.Fatalf("a refused start named no next command: %s", stdout)
		}
		next = strings.Fields(strings.TrimPrefix(refusal.Next.Command, "agent-bus "))
	}
	if commands != 3 || !slices.Equal(next, []string{"start", "--seat", adoptSeat, "--provider-exited"}) || len(*b.dispatched) != 1 {
		t.Fatalf("the adoption took %d commands, the last one %v", commands, next)
	}
}
