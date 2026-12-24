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
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const adoptSeat = "desk"

// The source bearer is named here and never printed.
var adoptSource = strings.Repeat("S", 43)

// adoptBus fakes the bus for one adoption: a default profile that joined the
// conversation, an absent seat profile, and replies from WP01's schemas.
type adoptBus struct {
	t              *testing.T
	local, profile *Local
	c              *Client
	req            AdoptRequest
	cp             AdoptCheckpoint
	reply          func(subject string) (int, []byte) // Answers one seat.adopt; subject is source, staged or other.
	mark           string                             // The seat view's adoption credential; "refused" refuses the read.
	identity       bool                               // The launch account holds another agent.
	onSave         func()
	subjects       []string // The session proof of each seat.adopt, in order.
	bodies         [][]byte
	reads          int // Operator-only seat status reads.
	seen           []string
}

func newAdoptBus(t *testing.T) *adoptBus {
	t.Helper()
	b := &adoptBus{t: t}
	fixture := wpFake(t, b.serve)
	previousDial, previousChild := readDial, invokeSeatChild
	readDial = writeDial
	invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
		if mode != "--check" || input.Mode != "new" || !slices.Equal(input.Agents, []string{wpAgent}) {
			t.Error("the launch account was not checked for the session's agent")
		}
		if b.identity {
			return launcher.ChildResult{Failure: "identity"}
		}
		return launcher.ChildResult{}
	}
	t.Cleanup(func() { readDial, invokeSeatChild = previousDial, previousChild })
	b.local, b.c = fixture.local, NewClient(fixture.local, nil)
	if err := b.local.updateBearers(func(st *bearerStore) error {
		st.Base = &baseEntry{wpBase, wpAgent, "example-base"}
		st.Sessions = []sessionEntry{{wpConversation, wpSession, "project", "worker", adoptSource, ""}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	b.req = AdoptRequest{Seat: adoptSeat, Conversation: wpConversation, Session: wpSession, Agent: wpAgent,
		Project: "project", Role: "worker", Machine: "example", Workspace: t.TempDir(), WorkspaceRef: "example-reference",
		Config: &AdoptSeatConfig{Provider: "claude_code"}, ProviderExited: true, RetryKey: "example-adopt-retry-key"}
	home, err := filepath.EvalSymlinks(os.Getenv("HOME"))
	if err != nil {
		t.Fatal(err)
	}
	dir := launcher.TerminalProfileDir(launcher.PrivateTerminalDir(home), fixture.config.Origin, fixture.config.Hat,
		launcher.SeatTitle("project", "worker", "example", adoptSeat))
	b.profile = NewLocal(dir, dir)
	b.reply = func(string) (int, []byte) { return b.answer("moved", nil) }
	t.Cleanup(b.clean)
	return b
}

func (b *adoptBus) serve(r *http.Request) (int, []byte) {
	if r.Header.Get("Authorization") != "Bearer example-operator" {
		b.t.Error("a request did not carry the operator credential")
	}
	proof := r.Header.Get(contract.SessionAuthorizationHeader)
	if r.URL.Path == "/v1/seat/status" {
		b.reads++
		if proof != "" {
			b.t.Error("the seat status read carried a session bearer")
		}
		if b.mark == "refused" {
			return 401, wpRefused("seat.status", contract.CodeUnauthenticated)
		}
		view := map[string]any{"id": adoptSeat, "state": "vacant", "hold_epoch": 0, "adoption": nil}
		if b.mark != "" {
			view["adoption"] = map[string]string{"session": wpSession, "credential": b.mark}
		}
		return 200, wpOK("seat.status", map[string]any{"seat": view})
	}
	body, err := io.ReadAll(r.Body)
	a, recorded := b.attempt()
	if err != nil || r.URL.Path != "/v1/seat/adopt" || r.Header.Get("Idempotency-Key") != b.req.RetryKey ||
		!recorded || !bytes.Equal(a.Intent.Body, body) {
		b.t.Fatal("the adoption did not send its recorded intent under its key")
	}
	subject := "other"
	switch candidate := b.candidate(); proof {
	case "Bearer " + adoptSource:
		subject = "source"
	case "Bearer " + candidate:
		subject = "staged"
	}
	b.subjects, b.bodies = append(b.subjects, subject), append(b.bodies, body)
	return b.reply(subject)
}

func (b *adoptBus) answer(credential string, reason any) (int, []byte) {
	var body struct {
		Digest string `json:"bearer_sha256"`
	}
	_ = json.Unmarshal(b.bodies[len(b.bodies)-1], &body)
	return 200, wpOK(adoptOp, map[string]any{"seat": map[string]any{"id": adoptSeat, "state": "vacant", "hold_epoch": 0},
		"adoption": map[string]any{"session": wpSession, "credential": credential, "reason": reason,
			"candidate": sha256Hex([]byte("agent-bus seat.adopt candidate\x00" + body.Digest))}})
}

func adoptRefusal(code contract.Code, data any, command string) (int, []byte) {
	return contract.HTTPStatus(code, 200), contract.RefusalEnvelope(adoptOp, contract.Refuse(code).WithData(data).WithCommand(command))
}

func adoptLost(string) (int, []byte) { return 0, nil }

func (b *adoptBus) run() (AdoptOutcome, Reply, error) {
	b.t.Helper()
	return b.c.Adopt(context.Background(), b.req, &b.cp, func() error {
		if b.onSave != nil {
			b.onSave()
		}
		return nil
	})
}

func (b *adoptBus) seat() bearerStore {
	b.t.Helper()
	st, err := b.profile.loadBearers()
	if err != nil {
		b.t.Fatal(err)
	}
	return st
}

// candidate is the staged replacement, remembered so that every file is scanned for it.
func (b *adoptBus) candidate() string {
	for _, p := range b.seat().Pending {
		if p.Kind == "adoption" {
			if !slices.Contains(b.seen, p.Bearer) {
				b.seen = append(b.seen, p.Bearer)
			}
			return p.Bearer
		}
	}
	return ""
}

func (b *adoptBus) attempt() (attemptRecord, bool) {
	b.t.Helper()
	ref := sha256Hex([]byte(adoptOp + "\x00https://bus.example.test\x00" + adoptSeat + "\x00" + b.req.RetryKey))[:16]
	a, err := b.local.readAttempt(ref)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		b.t.Fatal(err)
	}
	return a, err == nil
}

func (b *adoptBus) source() (sessionEntry, bool) {
	b.t.Helper()
	st, err := b.local.loadBearers()
	if err != nil {
		b.t.Fatal(err)
	}
	return st.sessionFor(wpConversation)
}

// clean scans the default profile's state folder and the checkpoint: no file
// there may hold a bearer or the digest of the source bearer, and only the
// attempt record may hold the candidate's digest.
func (b *adoptBus) clean() {
	secrets := append([]string{adoptSource, sha256Hex([]byte(adoptSource)), "example-operator", "example-base"}, b.seen...)
	holds := func(raw []byte, more ...string) bool {
		return slices.ContainsFunc(append(more, secrets...), func(s string) bool { return bytes.Contains(raw, []byte(s)) })
	}
	var digests []string
	for _, bearer := range b.seen {
		digests = append(digests, sha256Hex([]byte(bearer)))
	}
	if holds(jsonValue(b.cp), digests...) {
		b.t.Error("the checkpoint holds a secret")
	}
	_ = filepath.WalkDir(b.local.stateDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		raw, _ := os.ReadFile(path)
		if filepath.Base(filepath.Dir(path)) == "attempts" && holds(raw) || filepath.Base(filepath.Dir(path)) != "attempts" && holds(raw, digests...) {
			b.t.Errorf("a state file under %s holds a secret", filepath.Base(filepath.Dir(path)))
		}
		return nil
	})
}

func (b *adoptBus) wantKept(state string) {
	b.t.Helper()
	a, recorded := b.attempt()
	if b.candidate() == "" || !recorded || a.State != state {
		b.t.Fatalf("the candidate or the attempt was not kept as %s", state)
	}
	if _, found := b.source(); !found {
		b.t.Fatal("the source entry was touched")
	}
}

func (b *adoptBus) wantMoved(outcome AdoptOutcome, err error) {
	b.t.Helper()
	st := b.seat()
	_, recorded := b.attempt()
	_, source := b.source()
	if err != nil || outcome != (AdoptOutcome{Credential: "moved", SourceEntry: "deleted"}) || b.cp.Outcome == nil || *b.cp.Outcome != outcome ||
		len(st.Pending) != 0 || len(st.Sessions) != 1 || st.Sessions[0].Seat != adoptSeat || st.Sessions[0].Session != wpSession ||
		!slices.Contains(b.seen, st.Sessions[0].Bearer) || st.Base == nil || st.Base.Agent != wpAgent || recorded || source {
		b.t.Fatalf("the move did not end with one seat-profile credential: %v", err)
	}
}

func (b *adoptBus) wantNoProfile() {
	b.t.Helper()
	if _, err := os.Lstat(filepath.Dir(filepath.Dir(b.profile.configDir))); !errors.Is(err, os.ErrNotExist) {
		b.t.Fatal("the seat profile this adoption created was left behind")
	}
}

func adoptCode(reply Reply, err error) contract.Code {
	if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
		return refusal.Code
	}
	return reply.Code
}

func adoptRequestValid(t *testing.T, body []byte) {
	t.Helper()
	compiler := jsonschema.NewCompiler()
	design := filepath.Join("..", "..", "docs", "design")
	for _, path := range []string{"slice-1-contracts/schemas/common.schema.json", "slice-4-contracts/schemas/http/seat.adopt.request.schema.json"} {
		raw, err := os.ReadFile(filepath.Join(design, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(doc.(map[string]any)["$id"].(string), doc); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile("urn:agent-bus:contract:op.seat.adopt.request:1")
	if err != nil {
		t.Fatal(err)
	}
	waitValid(t, schema, body)
}

// TestSeatAdoptClient is the driver of vector adopt-client (D122): the client
// half of the credential handover, against a faked bus.
func TestSeatAdoptClient(t *testing.T) {
	// Risk: a reply is lost before the candidate is durable, so no copy of the new credential exists.
	t.Run("staged-before-send", func(t *testing.T) {
		b := newAdoptBus(t)
		b.reply = func(subject string) (int, []byte) {
			a, _ := b.attempt()
			candidate := b.candidate()
			if subject != "source" || candidate == "" || a.State != "recorded" ||
				!bytes.Contains(a.Intent.Body, []byte(sha256Hex([]byte(candidate)))) || bytes.Contains(jsonValue(a), []byte(candidate)) {
				t.Error("the candidate was not staged and recorded by digest before the request was sent")
			}
			adoptRequestValid(t, b.bodies[0])
			return adoptLost(subject)
		}
		_, reply, err := b.run()
		if adoptCode(reply, err) != contract.CodeOutcomeUnknown || !b.cp.SeatProfileCreated {
			t.Fatalf("a lost reply was not reported as unknown: %v", err)
		}
		b.wantKept("pending_reconciliation")
	})

	// Risk: the seat profile never gets the credential.
	t.Run("promote-on-moved", func(t *testing.T) {
		b := newAdoptBus(t)
		saved := false
		b.onSave = func() {
			_, recorded := b.attempt()
			if _, source := b.source(); b.cp.Outcome != nil && !saved && (!source || !recorded) {
				t.Error("the source entry or the attempt went before the outcome was saved")
			}
			saved = saved || b.cp.Outcome != nil
		}
		outcome, reply, err := b.run()
		b.wantMoved(outcome, err)
		if reply.Code != contract.CodeOK || !saved || !slices.Equal(b.subjects, []string{"source"}) {
			t.Fatal("the move was not one request under the source bearer, saved before clean-up")
		}
		if _, err := os.Lstat(filepath.Join(b.local.SeatDir(adoptSeat), sourceProofFile)); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("the source proof outlived the attempt")
		}
	})

	// Risk: an unchanged adoption leaves a dead candidate or touches the source.
	t.Run("drop-on-unchanged", func(t *testing.T) {
		b := newAdoptBus(t)
		b.req.ProviderExited = false
		b.reply = func(string) (int, []byte) { return b.answer("unchanged", "provider_exit_unconfirmed") }
		outcome, _, err := b.run()
		source, found := b.source()
		if _, recorded := b.attempt(); err != nil || outcome != (AdoptOutcome{Credential: "pending", Reason: "provider_exit_unconfirmed"}) ||
			recorded || !found || source.Bearer != adoptSource {
			t.Fatalf("an unchanged adoption did not leave the source alone and settle: %v", err)
		}
		b.wantNoProfile()
		// The settled answer is repeated from the checkpoint, and nothing is sent.
		if again, _, err := b.run(); err != nil || again != outcome || len(b.subjects) != 1 {
			t.Fatal("a rerun did not repeat the saved outcome")
		}
	})

	// Risk: an unknown outcome drops the only usable credential.
	t.Run("keep-on-inconclusive", func(t *testing.T) {
		for want, reply := range map[contract.Code]func(*adoptBus) (int, []byte){
			contract.CodeOutcomeUnknown: func(*adoptBus) (int, []byte) { return 0, nil },
			contract.CodeBusy:           func(*adoptBus) (int, []byte) { return 503, wpRefused(adoptOp, contract.CodeBusy) },
			contract.CodeResponseInvalid: func(b *adoptBus) (int, []byte) {
				b.bodies[0] = []byte(`{"bearer_sha256":"another"}`) // A success for another candidate.
				return b.answer("moved", nil)
			},
			contract.CodeUnauthenticated: func(*adoptBus) (int, []byte) { return 401, wpRefused(adoptOp, contract.CodeUnauthenticated) },
		} {
			b := newAdoptBus(t)
			b.reply = func(string) (int, []byte) { return reply(b) }
			if _, got, err := b.run(); adoptCode(got, err) != want {
				t.Fatalf("got %s for %s: %v", got.Code, want, err)
			}
			b.wantKept("pending_reconciliation")
		}
	})

	// Risk: a reply carrying a bearer or its digest is printed or trusted.
	t.Run("screen-refuses-secret", func(t *testing.T) {
		for _, leak := range []func(*adoptBus) string{
			func(b *adoptBus) string { return sha256Hex([]byte(b.candidate())) },
			func(b *adoptBus) string { return adoptSource },
			func(b *adoptBus) string { return sha256Hex([]byte("example-base")) },
		} {
			b := newAdoptBus(t)
			secret := ""
			b.reply = func(string) (int, []byte) {
				secret = leak(b)
				return adoptRefusal(contract.CodeStateConflict, map[string]string{"reason": secret}, "")
			}
			_, reply, err := b.run()
			if err != nil || reply.Code != contract.CodeResponseInvalid || secret == "" || bytes.Contains(append(reply.Raw, reply.Data...), []byte(secret)) {
				t.Fatalf("a reply that exposed a secret was not refused whole: %v", err)
			}
			b.wantKept("pending_reconciliation")
		}
	})

	// Risk: two profiles hold usable credentials (NFR-002).
	t.Run("old-bearer-refused", func(t *testing.T) {
		b := newAdoptBus(t)
		outcome, _, err := b.run()
		b.wantMoved(outcome, err)
		raw, err := os.ReadFile(b.local.bearerFile())
		if err != nil || bytes.Contains(raw, []byte(adoptSource)) || b.seat().Sessions[0].Bearer == adoptSource {
			t.Fatal("the hand profile still holds the session's bearer after the move")
		}
		// No command of the hand profile can present it again.
		_, err = b.c.Call(context.Background(), Request{Operation: "message.read", Conversation: wpConversation})
		if adoptCode(Reply{}, err) != contract.CodeCredentialMissing {
			t.Fatalf("the hand profile still reached the bus for the conversation: %v", err)
		}
	})

	// Risk: adoption from a profile that never joined the conversation (FR-002).
	t.Run("no-source-entry", func(t *testing.T) {
		b := newAdoptBus(t)
		if err := b.local.updateBearers(func(st *bearerStore) error { st.Sessions = nil; return nil }); err != nil {
			t.Fatal(err)
		}
		_, _, err := b.run()
		refusal, _ := errors.AsType[*contract.Refusal](err)
		if refusal == nil || refusal.Code != contract.CodeCredentialMissing || refusal.Data == nil || len(b.subjects) != 0 {
			t.Fatalf("a profile without the session was not refused before anything was sent: %v", err)
		}
		if _, err := os.Lstat(b.local.SeatDir(adoptSeat)); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("a source proof was written for no source")
		}
		b.wantNoProfile()
	})

	// Risk: compare-delete removes a newer hand entry.
	t.Run("source-kept-changed", func(t *testing.T) {
		b := newAdoptBus(t)
		rotated := strings.Repeat("R", 43)
		b.seen = append(b.seen, rotated)
		b.reply = func(string) (int, []byte) {
			if err := b.local.updateBearers(func(st *bearerStore) error { st.Sessions[0].Bearer = rotated; return nil }); err != nil {
				t.Error(err)
			}
			return b.answer("moved", nil)
		}
		outcome, _, err := b.run()
		source, found := b.source()
		if err != nil || outcome != (AdoptOutcome{Credential: "moved", SourceEntry: "kept_changed"}) || !found || source.Bearer != rotated ||
			len(b.seat().Sessions) != 1 {
			t.Fatalf("a rotated source entry was not kept: %v", err)
		}
	})

	// Risk: the 409 refusal becomes outcome_unknown.
	t.Run("workspace-mismatch-rendered", func(t *testing.T) {
		b := newAdoptBus(t)
		command := "agent-bus seat add --project project --role worker --seat desk --conversation " + wpConversation + " --workspace '<workspace>'"
		b.reply = func(string) (int, []byte) {
			return adoptRefusal(contract.CodeWorkspaceMismatch, map[string]string{"workspace_ref": "recorded-reference"}, command)
		}
		_, reply, err := b.run()
		if _, recorded := b.attempt(); err != nil || reply.Code != contract.CodeWorkspaceMismatch || reply.Command != command ||
			!bytes.Contains(reply.Data, []byte("recorded-reference")) || recorded {
			t.Fatalf("the workspace refusal did not reach the caller as itself: %s %v", reply.Code, err)
		}
		if _, found := b.source(); !found {
			t.Fatal("a refusal touched the source entry")
		}
		b.wantNoProfile()
	})

	// Risk: the credential moves into a seat that can never start (slice 2 KL-3).
	t.Run("launch-account-other-agent", func(t *testing.T) {
		b := newAdoptBus(t)
		b.identity = true
		_, _, err := b.run()
		refusal, _ := errors.AsType[*contract.Refusal](err)
		if _, recorded := b.attempt(); refusal == nil || refusal.Code != contract.CodeStateConflict ||
			refusal.Command != "agent-bus seat status --seat "+adoptSeat || recorded || len(b.subjects) != 0 || b.cp.SeatProfileCreated {
			t.Fatalf("a launch account of another agent was not refused before staging: %v", err)
		}
		b.wantNoProfile()
	})

	// Risk: a refused adoption leaves a new child profile behind.
	t.Run("restore-absent-profile", func(t *testing.T) {
		b := newAdoptBus(t)
		b.reply = func(string) (int, []byte) { return adoptRefusal(contract.CodeSessionLive, nil, "") }
		_, reply, err := b.run()
		if _, recorded := b.attempt(); err != nil || reply.Code != contract.CodeSessionLive || !b.cp.SeatProfileCreated || recorded || b.cp.Outcome != nil {
			t.Fatalf("a definite refusal did not settle: %v", err)
		}
		b.wantNoProfile()
		// A profile that existed before is kept, with its other entries.
		b = newAdoptBus(t)
		hand, err := b.local.loadBearers()
		if err != nil {
			t.Fatal(err)
		}
		if err := b.profile.updateBearers(func(st *bearerStore) error {
			st.Origin, st.Hat, st.TrustRootSHA256 = hand.Origin, hand.Hat, hand.TrustRootSHA256
			st.Sessions = []sessionEntry{{"other-conversation", "s-" + strings.Repeat("9", 26), "project", "worker", strings.Repeat("K", 43), adoptSeat}}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		b.reply = func(string) (int, []byte) { return adoptRefusal(contract.CodeSessionLive, nil, "") }
		if _, _, err := b.run(); err != nil || b.cp.SeatProfileCreated || len(b.seat().Sessions) != 1 || len(b.seat().Pending) != 0 {
			t.Fatalf("an existing seat profile lost an unrelated entry or kept the candidate: %v", err)
		}
	})

	// Risk: a lost reply mints again or loses the moved credential.
	t.Run("lost-reply-staged-first", func(t *testing.T) {
		b := newAdoptBus(t)
		b.reply = adoptLost
		if _, reply, err := b.run(); adoptCode(reply, err) != contract.CodeOutcomeUnknown {
			t.Fatalf("the first reply was not lost: %v", err)
		}
		// A candidate that authenticated as the session is kept even on a refusal.
		b.reply = func(string) (int, []byte) { return adoptRefusal(contract.CodeStateConflict, nil, "") }
		if _, reply, err := b.run(); adoptCode(reply, err) != contract.CodeStateConflict {
			t.Fatalf("the refusal did not reach the caller: %v", err)
		}
		b.wantKept("pending_reconciliation")
		b.reply = func(subject string) (int, []byte) {
			if subject != "staged" {
				return 401, wpRefused(adoptOp, contract.CodeUnauthenticated)
			}
			return b.answer("moved", nil)
		}
		outcome, _, err := b.run()
		b.wantMoved(outcome, err)
		if !slices.Equal(b.subjects, []string{"source", "staged", "staged"}) || !bytes.Equal(b.bodies[0], b.bodies[2]) || len(b.seen) != 1 {
			t.Fatal("the rerun did not replay the same body with the staged bearer first")
		}
	})

	// Risk: a 401 is misread and the candidate dropped.
	t.Run("unauthenticated-reads-status", func(t *testing.T) {
		for mark, want := range map[string]contract.Code{"seat": contract.CodeCredentialMissing, "refused": contract.CodeUnauthenticated} {
			b := newAdoptBus(t)
			b.reply = adoptLost
			_, _, _ = b.run()
			b.mark = mark
			b.reply = func(string) (int, []byte) { return 401, wpRefused(adoptOp, contract.CodeUnauthenticated) }
			_, reply, err := b.run()
			if adoptCode(reply, err) != want || b.reads != 1 || !slices.Equal(b.subjects, []string{"source", "staged"}) {
				t.Fatalf("mark %s: got %s after %d status reads: %v", mark, adoptCode(reply, err), b.reads, err)
			}
			b.wantKept("pending_reconciliation")
		}
	})

	// Risk: a flagged body moves a credential from a provider that came back.
	t.Run("source-retry-needs-declaration", func(t *testing.T) {
		b := newAdoptBus(t)
		b.req.Config = nil // The deferred form of start --seat.
		b.reply = adoptLost
		_, _, _ = b.run()
		adoptRequestValid(t, b.bodies[0])
		b.reply = func(subject string) (int, []byte) {
			if subject == "staged" { // The move never committed, so the candidate is unknown to the bus.
				return 401, wpRefused(adoptOp, contract.CodeUnauthenticated)
			}
			return b.answer("moved", nil)
		}
		b.req.ProviderExited = false // attempt replay, or start without the flag
		_, reply, err := b.run()
		refusal, _ := errors.AsType[*contract.Refusal](err)
		if refusal == nil || refusal.Code != contract.CodeCouldNotCheck || reply.Code != "" ||
			refusal.Command != "agent-bus start --seat "+adoptSeat+" --provider-exited" || !slices.Equal(b.subjects, []string{"source", "staged"}) {
			t.Fatalf("an undeclared rerun presented the source bearer or was not told to declare: %v", err)
		}
		b.wantKept("pending_reconciliation")
		b.req.ProviderExited = true // The operator declares again.
		outcome, _, err := b.run()
		b.wantMoved(outcome, err)
		if !slices.Equal(b.subjects, []string{"source", "staged", "staged", "source"}) {
			t.Fatal("the declared rerun did not present the candidate, then the source bearer")
		}
	})

	// Risk: a stale attempt falls back to a rotated hand bearer.
	t.Run("rejoined-source-restarts", func(t *testing.T) {
		b := newAdoptBus(t)
		b.reply = adoptLost
		_, _, _ = b.run()
		rotated := strings.Repeat("R", 43)
		b.seen = append(b.seen, rotated)
		if err := b.local.updateBearers(func(st *bearerStore) error { st.Sessions[0].Bearer = rotated; return nil }); err != nil {
			t.Fatal(err)
		}
		b.reply = func(string) (int, []byte) { return 401, wpRefused(adoptOp, contract.CodeUnauthenticated) }
		_, _, err := b.run()
		source, found := b.source()
		if _, recorded := b.attempt(); !errors.Is(err, ErrAdoptionRestart) || recorded || !found || source.Bearer != rotated ||
			!slices.Equal(b.subjects, []string{"source", "staged"}) {
			t.Fatalf("a rejoined source did not discard the stale attempt: %v", err)
		}
		b.wantNoProfile()
	})

	// Risk: each interruption point strands the adoption (FR-008).
	t.Run("publication-states", func(t *testing.T) {
		for stage, sent := range map[string][]string{
			"pending_unrecorded": {"source"},           // Staged, no record: the same intent is rebuilt and sent.
			"sent":               {"source", "staged"}, // Recorded, no reply: resent with the staged bearer.
			"promoted":           {"source"},           // Promoted, source not deleted: finished with nothing sent.
		} {
			b := newAdoptBus(t)
			crashWP12At(t, stage, func() { _, _, _ = b.run() })
			candidate := b.candidate()
			outcome, _, err := b.run()
			b.wantMoved(outcome, err)
			if !slices.Equal(b.subjects, sent) || stage != "promoted" && b.seat().Sessions[0].Bearer != candidate {
				t.Fatalf("%s: the rerun sent %v or changed the candidate", stage, b.subjects)
			}
		}
		// Outcome saved and candidate gone, attempt unsettled: the answer is repeated and nothing is sent.
		b := newAdoptBus(t)
		b.reply = adoptLost
		_, _, _ = b.run()
		saved := AdoptOutcome{Credential: "pending", Reason: "provider_exit_unconfirmed"}
		b.cp.Outcome = &saved
		if err := b.profile.updateBearers(func(st *bearerStore) error { st.Pending = nil; return nil }); err != nil {
			t.Fatal(err)
		}
		outcome, _, err := b.run()
		if _, recorded := b.attempt(); err != nil || outcome != saved || recorded || len(b.subjects) != 1 {
			t.Fatalf("an unsettled attempt with a saved outcome was not finished from the checkpoint: %v", err)
		}
		b.wantNoProfile()
	})
}
