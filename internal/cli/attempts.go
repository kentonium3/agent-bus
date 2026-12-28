package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type attemptRecord struct {
	Version   int              `json:"schema_version"`
	Ref       string           `json:"attempt"`
	Operation string           `json:"operation"`
	State     string           `json:"state"`
	Key       string           `json:"retry_key"`
	Scope     attemptScope     `json:"scope"`
	Intent    attemptIntent    `json:"intent"`
	Digest    string           `json:"intent_sha256"`
	Local     attemptInputs    `json:"local"`
	Dispatch  *dispatchJournal `json:"dispatch,omitempty"`
	Created   string           `json:"created_at"`
	Updated   string           `json:"updated_at"`
}

type attemptScope struct {
	Origin       string  `json:"origin"`
	Conversation *string `json:"conversation_ref"`
	Project      *string `json:"project"`
	Session      *string `json:"session"`
}

type attemptIntent struct {
	Method string          `json:"method"`
	Path   string          `json:"path"`
	Body   json.RawMessage `json:"body"`
}

type attemptInputs struct {
	Nonce              *string `json:"channel_nonce"`
	Output             *string `json:"secret_out"`
	Registration       *string `json:"registration_secret_file"`
	RegistrationDigest *string `json:"registration_secret_sha256"`
	Decided            *string `json:"decided_identity,omitempty"` // The identity an implicit start was decided on.
}

var (
	attemptRef  = contract.PatternedString(`^[a-z0-9]{6,16}$`)
	retryKey    = contract.PatternedString(`^[A-Za-z0-9_-]{16,128}$`)
	hexDigest   = contract.PatternedString(`^[0-9a-f]{64}$`)
	attemptTime = contract.PatternedString(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)

	attemptShape = versioned(object(
		contract.RequiredMember("attempt", attemptRef), contract.RequiredMember("operation", str), contract.RequiredMember("retry_key", retryKey),
		contract.RequiredMember("state", contract.PatternedString(`^(recorded|sent|settled|unknown|pending_reconciliation|discarded)$`)),
		contract.RequiredMember("scope", object(contract.RequiredMember("origin", originShape), contract.RequiredMember("conversation_ref", nullable(conversationRef)),
			contract.RequiredMember("project", nullable(slugShape)), contract.RequiredMember("session", nullable(sessionID)))),
		contract.RequiredMember("intent", object(contract.RequiredMember("method", contract.PatternedString(`^POST$`)), contract.RequiredMember("path", str), contract.RequiredMember("body", open()))),
		contract.RequiredMember("intent_sha256", hexDigest), contract.RequiredMember("created_at", attemptTime), contract.RequiredMember("updated_at", attemptTime),
		contract.RequiredMember("local", object(contract.RequiredMember("channel_nonce", nullable(retryKey)), contract.RequiredMember("secret_out", nullable(str)),
			contract.RequiredMember("registration_secret_file", nullable(str)), contract.RequiredMember("registration_secret_sha256", nullable(hexDigest)), optional("decided_identity", nullable(str)))),
		optional("dispatch", object(contract.RequiredMember("launch_id", contract.PatternedString(`^l-[0-9a-z]{26}$`)),
			contract.RequiredMember("state", contract.PatternedString(`^(dispatching|dispatched)$`)))),
	))

	crashPoint func(string)
	writeDial  = dialTLS
)

func published(step string) {
	if crashPoint != nil {
		crashPoint(step)
	}
}

func (l *Local) attemptFile(ref string) string {
	return filepath.Join(l.stateDir, "attempts", ref+".json")
}

func (l *Local) readAttempt(ref string) (attemptRecord, error) {
	var a attemptRecord
	if !attemptRef.Pattern.MatchString(ref) {
		return a, os.ErrNotExist
	}
	path, err := l.stateFile("attempts", ref, ".json", false)
	if err != nil {
		return a, err
	}
	raw, err := platform.ReadOwnerFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return a, err
	}
	if err != nil {
		return a, unsafeLocation("attempts")
	}
	bad := contract.Refuse(contract.CodeRecordCorrupt)
	if err := decodeMachine(raw, attemptShape, &a, bad); err != nil {
		return a, err
	}
	cmd, found := commandFor(a.Operation)
	digest, err := contract.IntentSHA256(a.Operation, a.Intent.Body)
	if !found || !cmd.keyed || a.Intent.Path != cmd.route || a.Ref != ref || err != nil || digest != a.Digest ||
		(a.Scope.Project == nil) != (a.Scope.Session == nil) ||
		a.Local.Output != nil && !filepath.IsAbs(*a.Local.Output) ||
		a.Local.Registration != nil && !filepath.IsAbs(*a.Local.Registration) {
		return a, bad
	}
	return a, nil
}

// confirmAttempt flushes the attempts folder, so that a record that was read
// is on disk before it is sent again. The caller holds the attempt lock.
func (l *Local) confirmAttempt(ref string) error {
	if syncAttemptDirectory(filepath.Dir(l.attemptFile(ref))) != nil {
		return unsafeLocation("attempts")
	}
	return nil
}

func (c *Client) record(a *attemptRecord, state string) error {
	if err := c.writeRecord(a, state); err != nil {
		return err
	}
	published(state)
	return nil
}

func (c *Client) writeRecord(a *attemptRecord, state string) error {
	a.State, a.Updated = state, contract.FormatTime(c.clock.Now())
	raw := jsonValue(a)
	if _, invalid := contract.Decode(raw, attemptShape); invalid != nil {
		return invalid
	}
	if err := platform.WriteAtomicStrict(c.local.attemptFile(a.Ref), raw, 0600); err != nil {
		return writeRefusal(c.local, "attempts", err)
	}
	return nil
}

// attemptStateFile is stateFile for writing in one of the attempt store's two
// directories, for first writes and replays alike. It creates the same
// directories, in the same order, as stateFile does after it, so that a
// participant's denied mkdir is location_not_writable, role attempts (D136).
func (l *Local) attemptStateFile(dir, name, suffix string) (string, error) {
	for _, path := range []string{l.stateDir, filepath.Join(l.stateDir, dir)} {
		if err := l.ensureLeafDirectory(path, dir, "attempts"); err != nil {
			return "", err
		}
	}
	return l.stateFile(dir, name, suffix, true)
}

func (l *Local) newReference() (string, error) {
	for _, dir := range []string{"attempts", platform.AttemptLocksDir} {
		if _, err := l.attemptStateFile(dir, "candidate", ".json"); err != nil {
			return "", err
		}
	}
	for {
		ref := strings.ToLower(rand.Text()[:10])
		if _, err := os.Lstat(l.attemptFile(ref)); errors.Is(err, os.ErrNotExist) {
			return ref, nil
		} else if err != nil {
			return "", unsafeLocation("attempts")
		}
	}
}

func (l *Local) lockAttempt(ref string, removeWhenEmpty bool) (func(), error) {
	return l.lockAttemptWithin(ref, removeWhenEmpty, -1)
}

// lockAttemptWithin waits for the lock without limit when timeout is
// negative. With a zero timeout it tries once: a busy lock is an error.
func (l *Local) lockAttemptWithin(ref string, removeWhenEmpty bool, timeout time.Duration) (func(), error) {
	path, err := l.attemptStateFile(platform.AttemptLocksDir, ref, platform.AttemptLockSuffix)
	if err != nil {
		return nil, err
	}
	unlock, err := platform.LockWithin(path, false, timeout)
	if err != nil {
		return nil, writeRefusal(l, "attempts", err)
	}
	return func() {
		_ = unlock()
		if !removeWhenEmpty {
			return
		}
		// Waiters reread the attempt under the lock before they can send.
		if _, err := os.Lstat(l.attemptFile(ref)); errors.Is(err, os.ErrNotExist) {
			_ = os.Remove(path)
		}
	}, nil
}

func (l *Local) predecessor(ref string) string {
	return filepath.Join(l.stateDir, platform.AttemptLocksDir, ref+".base")
}

func (l *Local) settle(ref string, dropPending bool) error {
	if err := unlinkAttempt(l.attemptFile(ref)); err != nil {
		return unsafeLocation("attempts")
	}
	if dropPending {
		if err := l.mutateBearers(func(st *bearerStore) (bool, error) {
			p := st.pending(ref)
			return p != nil && p.Intent == nil && st.dropPending(ref), nil
		}); err != nil {
			return err
		}
	}
	_ = os.Remove(l.predecessor(ref))
	published("settled")
	return nil
}

func (w writeCommand) key(cmd command) (string, error) {
	key := w.Request.RetryKey
	if path, ok := w.Options["retry-key-file"]; ok {
		var raw []byte
		var err error
		if path == "-" && w.Stdin != nil {
			raw, err = io.ReadAll(io.LimitReader(w.Stdin, 130))
		} else {
			raw, err = platform.ReadOwnerFile(path)
		}
		if err != nil {
			return "", unsafeLocation("retry_key_file")
		}
		key = strings.TrimSuffix(string(raw), "\n")
	} else if key == "" {
		return GenerateSecret()
	}
	if !retryKey.Pattern.MatchString(key) {
		return "", usage(cmd)
	}
	return key, nil
}

type writeRun struct {
	client        *Client
	cmd           command
	attempt       attemptRecord
	store         bearerStore
	session       sessionEntry
	dst           target
	bearer        string
	stderr        io.Writer
	continuity    bool
	bound         bool
	recoveredJoin bool
	renewalBearer string
	checkOnly     bool
}

func (c *Client) writeTarget(
	ctx context.Context,
	cmd command,
	root *string,
	conversation string,
	stderr io.Writer,
) (writeRun, Config, error) {
	run := writeRun{client: c, cmd: cmd, stderr: stderr}
	if cmd.bearer == sessionOrOperatorBearer {
		cmd.bearer = operatorBearer
		if conversation != "" {
			cmd.bearer = sessionBearer
		}
	}
	if cmd.bearer != noBearer {
		if err := c.local.CheckProvisioningLocations(); err != nil {
			return run, Config{}, err
		}
	}
	cfg, err := c.local.ReadConfig()
	if err != nil {
		return run, cfg, err
	}
	var endpoint *rootEndpoint
	if root != nil {
		endpoint, err = readEndpoint(*root)
		if err != nil {
			return run, cfg, err
		}
	}
	if cmd.bearer == noBearer {
		run.dst, err = connectTarget(cfg, endpoint, nil)
		return run, cfg, err
	}
	run.store, err = c.local.loadBearers()
	if err == nil {
		run.bound, err = checkSessionBinding(ctx, run.store, conversation)
	}
	if err != nil {
		return run, cfg, err
	}

	if cmd.bearer == registrationBearer && run.store.SchemaVersion == 0 {
		certs, err := platform.ReadFile(cfg.TrustRootFile)
		if err != nil {
			return run, cfg, contract.Refuse(contract.CodeInsecureEndpoint)
		}
		run.store.Origin, run.store.Hat, run.store.TrustRootSHA256 = cfg.Origin, cfg.Hat, sha256Hex(certs)
	} else if cmd.bearer != registrationBearer {
		switch cmd.bearer {
		case acknowledgeBearer:
			// Replay needs the session for its scope check before selecting a bearer.
			run.session, _ = run.store.sessionFor(conversation)
		case baseBearer:
			if run.store.Base != nil {
				run.bearer = run.store.Base.Bearer
			}
		case operatorBearer:
			if run.store.Operator != nil {
				run.bearer = run.store.Operator.Bearer
			}
		case baseOrSessionBearer:
			switch {
			case conversation != "":
				run.session, _ = run.store.sessionFor(conversation)
				run.bearer = run.session.Bearer
			case run.store.Base != nil:
				run.bearer = run.store.Base.Bearer
			case run.store.Operator != nil:
				// Let the server report forbidden for an operator-only caller.
				run.bearer = run.store.Operator.Bearer
			}
		default:
			run.session, _ = run.store.sessionFor(conversation)
			run.bearer = run.session.Bearer
			if cmd.bearer == joinBearer && run.session.Session == "" && run.store.Base != nil {
				run.bearer = run.store.Base.Bearer
			}
		}
		if run.bearer == "" && cmd.bearer != acknowledgeBearer {
			return run, cfg, contract.Refuse(contract.CodeCredentialMissing)
		}
	}
	bound := run.store.tuple()
	run.dst, err = connectTarget(cfg, endpoint, &bound)
	return run, cfg, err
}

func (run *writeRun) selectAcknowledgementBearer(join bool) error {
	if join {
		run.session = sessionEntry{}
		if run.store.Base != nil {
			run.bearer = run.store.Base.Bearer
		}
	} else {
		run.bearer = run.session.Bearer
	}
	if run.bearer == "" {
		return contract.Refuse(contract.CodeCredentialMissing)
	}
	return nil
}

func (c *Client) executeWrite(ctx context.Context, w writeCommand) (Reply, error) {
	return c.executeWriteMode(ctx, w, ordinaryWrite)
}

func (c *Client) executeWriteMode(ctx context.Context, w writeCommand, mode attachJoinMode) (Reply, error) {
	req := w.Request
	cmd, _ := commandFor(req.Operation)
	if ref, ok := w.Options["attempt"]; ok {
		return c.replay(ctx, ref, cmd, w.Options["discard"] != "", w.Stderr, sessionEntry{})
	}
	if _, hasConversation := w.Options["conversation"]; w.Options["discard"] != "" ||
		hasConversation && req.Conversation == "" {
		return Reply{}, usage(cmd)
	}
	if cmd.operation == "session.remove" && w.Options["confirm"] == "" && w.Options["dry-run"] == "" {
		return Reply{}, contract.Refuse(contract.CodeConfirmationRequired)
	}
	root := optionalString(req.Root)
	if _, present := w.Options["root"]; present {
		root = &req.Root
	}
	run, cfg, err := c.writeTarget(ctx, cmd, root, req.Conversation, w.Stderr)
	if err != nil {
		return Reply{}, err
	}
	run.continuity = mode == continuityAttachJoin
	if mode == firstAttachJoin && run.session.Session != "" {
		return Reply{}, contract.Refuse(contract.CodeStateConflict)
	}
	if run.continuity && run.session.Session == "" {
		return Reply{}, contract.Refuse(contract.CodeUnauthenticated)
	}
	var body map[string]json.RawMessage
	if json.Unmarshal(req.Body, &body) != nil || body == nil {
		return Reply{}, contract.Refuse(contract.CodeRequestInvalid)
	}
	if cmd.bearer == acknowledgeBearer {
		if err := run.selectAcknowledgementBearer(body["intent"] != nil); err != nil {
			return Reply{}, err
		}
	}
	if run.continuity {
		body["project"], body["role"] = jsonValue(run.session.Project), jsonValue(run.session.Role)
		if body["launch_id"] == nil && run.session.Seat == "" && !(run.bound && ctx.Value(seatedReconnectKey{}) == true) {
			ref, err := workspaceReference()
			if err != nil {
				return Reply{}, err
			}
			body["workspace_ref"] = jsonValue(ref)
		}
	}
	a := &run.attempt
	if w.Options["dry-run"] == "" {
		a.Key, err = w.key(cmd)
		if err != nil {
			if ctx.Err() != nil {
				return Reply{}, contract.Refuse(contract.CodeInterrupted)
			}
			return Reply{}, err
		}
	}
	var preview removeView
	if cmd.operation == "session.remove" {
		reply, view, err := run.previewRemove(ctx, body)
		if err != nil || reply.Code != contract.CodeOK {
			return reply, err
		}
		preview = view
		confirm := w.Options["dry-run"] == ""
		if err := run.confirmRemove(body, preview, confirm); err != nil || !confirm {
			return reply, err
		}
	}
	now := c.clock.Now()
	a.Version, a.Operation, a.Created = 1, cmd.operation, contract.FormatTime(now)
	if (cmd.operation == "wait.declare" || cmd.operation == "wait.renew") && strings.HasPrefix(w.Options["deadline"], "+") {
		duration, err := time.ParseDuration(w.Options["deadline"])
		if err != nil {
			return Reply{}, usage(cmd)
		}
		body["deadline"] = jsonValue(contract.FormatTime(now.Add(duration)))
	}
	a.Scope.Origin, a.Scope.Conversation = cfg.Origin, optionalString(req.Conversation)
	if bound := run.session; bound.Session != "" {
		a.Scope.Project, a.Scope.Session = &bound.Project, &bound.Session
		if cmd.operation == "message.send" {
			body["project"], body["session"] = jsonValue(run.session.Project), jsonValue(run.session.Session)
		}
		switch cmd.operation {
		case "wait.declare", "wait.renew", "wait.clear", "event.report":
			body["project"] = jsonValue(bound.Project)
		}
	}
	if out := w.Options["secret-out"]; (cmd.operation == "identity.issue" || cmd.operation == "signal.issue") && out != "" {
		// Check before the first client file is created for this attempt.
		if err := c.local.checkSecretOutput(out, false); err != nil {
			return Reply{}, err
		}
	}
	a.Ref, err = c.local.newReference()
	if err != nil {
		return Reply{}, err
	}
	// Lock before the record is visible, so that no other process can replay
	// or discard it before this command ends (agent-bus#283). The order is
	// attempt lock, then store lock.
	unlock, err := c.local.lockAttempt(a.Ref, true)
	if err != nil {
		return Reply{}, err
	}
	defer unlock()
	pending, err := run.prepareSecret(w, cfg, body)
	if err != nil {
		return Reply{}, err
	}
	if !pending {
		if err := run.recordIntent(body); err != nil {
			return Reply{}, err
		}
	}
	published("recorded")
	if a.Operation == "governance.acknowledge" {
		if err := run.retainAcknowledgement(); err != nil {
			return Reply{}, errors.Join(err, c.local.settle(a.Ref, false))
		}
	}
	reply, used := run.dispatch(ctx, false)
	if reply.Code == contract.CodeOutcomeUnknown && cmd.operation == "session.remove" {
		reply = run.verifyRemoval(ctx, reply, preview)
	}
	return run.finish(reply, used, false)
}

func (run *writeRun) recordIntent(body map[string]json.RawMessage) error {
	a := &run.attempt
	a.Intent = attemptIntent{post, run.cmd.route, jsonValue(body)}
	digest, err := contract.IntentSHA256(a.Operation, a.Intent.Body)
	if err != nil {
		return err
	}
	a.Digest = digest
	return run.client.writeRecord(a, "recorded")
}

func (run *writeRun) transmit(ctx context.Context, bearer string) (Reply, bool) {
	return run.transmitWithHook(ctx, bearer, func() error { return run.client.record(&run.attempt, "sent") })
}

func (run *writeRun) transmitWithHook(ctx context.Context, bearer string, sent func() error) (Reply, bool) {
	a := &run.attempt
	raw := sendWithDial(ctx, run.dst, request{method: a.Intent.Method, path: a.Intent.Path, body: a.Intent.Body,
		bearer: bearer, retryKey: a.Key, sent: sent, checkOnly: run.checkOnly}, writeDial)
	if raw.outcome == completeReply {
		if reply, err := acceptReply(run.cmd, raw); err == nil {
			if a.Operation != "identity.renew" || !run.renewalReplyExposesSecret(reply) {
				return reply, true
			}
		}
	}
	if raw.written != 0 {
		return localReply(a.Operation, contract.Refuse(contract.CodeOutcomeUnknown)), true
	}
	return localReply(a.Operation, raw.readError().(*contract.Refusal)), false
}

func (run *writeRun) finish(reply Reply, sent, replay bool) (Reply, error) {
	a := &run.attempt
	if a.Operation == "identity.renew" {
		reply = run.verifiedRotation(reply)
	}
	var over core.IntentView
	var open string
	if a.Operation == "session.join" || a.Operation == "session.cancel" || a.Operation == "governance.acknowledge" && a.Scope.Session == nil {
		over, open = joinFacts(reply)
	}
	if reply.Status == "ok" && !run.recoveredJoin {
		if err := run.promote(reply, open); err != nil {
			reply, over, open = localReply(a.Operation, contract.Refuse(contract.CodeOutcomeUnknown)), core.IntentView{}, ""
		} else if view := (membershipView{}); a.Operation == "governance.acknowledge" && a.Scope.Session == nil && a.Scope.Conversation != nil &&
			json.Unmarshal(reply.Data, &view) == nil && view.Session != nil {
			// The session is saved first; then the join's other records go.
			_ = run.client.dropFirstJoins(&run.store, *a.Scope.Conversation, view.Session.ID, view.Intent.ID, a.Ref)
		}
	}
	// A record that went with its join is settled: the reply names no attempt.
	settled, err := run.dropCancelledJoin(reply, over, open)
	if err != nil {
		return Reply{}, err
	}
	if settled {
		return reply, nil
	}
	if replay && reply.Status != "ok" || sent && reply.Status == "uncertain" {
		state := "unknown"
		if replay {
			state = "pending_reconciliation"
		}
		// The earlier durable record is still replayable if this publication fails.
		_ = run.client.record(a, state)
		if replay && reply.Status != "uncertain" && reply.Command != "" {
			// The bus's prerequisite command stays the next step; the handle goes in attempt (K-10).
			return withAttemptHandle(reply, a.Ref), nil
		}
		return withAttempt(reply, run.cmd, a.Ref, false), nil
	}
	if run.recoveredJoin {
		// The bus refused this request, and the older receipt is the result
		// whatever happens to the clean-up. The request is never offered again.
		if marked, _ := run.client.discardAttempt(a); !marked && run.stderr != nil {
			_, _ = io.WriteString(run.stderr, "agent-bus: this join's own attempt was not discarded. Run agent-bus session join --attempt "+a.Ref+" --discard\n")
		}
		return reply, nil
	}
	if err := run.client.local.settle(
		a.Ref,
		reply.Status != "ok" || a.Operation == "governance.acknowledge" && a.Scope.Session == nil,
	); err != nil && reply.Status == "ok" {
		// The result is saved. If the record is gone, only clean-up failed: the
		// reply names no attempt, and a later sweep drops the pending entry.
		if _, gone := os.Lstat(run.client.local.attemptFile(a.Ref)); !errors.Is(gone, os.ErrNotExist) {
			return withAttempt(localReply(a.Operation, contract.Refuse(contract.CodeOutcomeUnknown)), run.cmd, a.Ref, false), nil
		}
	}
	if reply.Status == "ok" {
		run.cachePolicy(reply)
	}
	return run.refusedCancel(reply), nil
}

func jsonValue(value any) json.RawMessage {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return raw
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func localReply(op string, refusal *contract.Refusal) Reply {
	raw := contract.RefusalEnvelope(op, refusal)
	return Reply{
		Operation: op,
		Code:      refusal.Code,
		Status:    contract.Status(refusal.Code),
		Raw:       raw,
		Data:      jsonValue(refusal.Data),
	}
}

func withAttempt(reply Reply, cmd command, ref string, discard bool) Reply {
	reply.Command = "agent-bus " + cmd.path() + " --attempt " + ref
	if discard {
		reply.Command += " --discard"
	}
	return withAttemptHandle(reply, ref)
}

// AttemptCommand reports whether the command is the CLI's own replay or discard command for this reply's attempt.
func (r Reply) AttemptCommand() bool {
	var ref string
	if json.Unmarshal(r.Attempt, &ref) != nil || ref == "" {
		return false
	}
	return strings.HasSuffix(strings.TrimSuffix(r.Command, " --discard"), " --attempt "+ref)
}

// withAttemptHandle adds the handle and keeps the reply's command as the next step.
func withAttemptHandle(reply Reply, ref string) Reply {
	var envelope map[string]json.RawMessage
	_ = json.Unmarshal(reply.Raw, &envelope)
	reply.Attempt = jsonValue(ref)
	envelope["attempt"] = reply.Attempt
	envelope["next_step"] = jsonValue(map[string]string{"text": contract.NextStepText(reply.Code), "command": reply.Command})
	reply.Raw = jsonValue(envelope)
	return reply
}
