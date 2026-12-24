package cli

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func (c *Client) Join(ctx context.Context, conversation string, scope *JoinScope) (Reply, error) {
	return c.join(ctx, conversation, scope, "", ordinaryWrite)
}

// EnrollJoin sends the first join for a conversation with no session: attach's first join
// and every enroll advance join. It is the only first-join writer.
func (c *Client) EnrollJoin(ctx context.Context, conversation string, scope *JoinScope, fromIntent string) (Reply, error) {
	return c.join(ctx, conversation, scope, fromIntent, firstAttachJoin)
}

func (c *Client) join(ctx context.Context, conversation string, scope *JoinScope, fromIntent string, mode attachJoinMode) (Reply, error) {
	req, err := c.boundJoinRequest(ctx, conversation, scope, fromIntent, mode != continuityAttachJoin)
	if err != nil {
		return Reply{}, err
	}
	w := writeCommand{Request: req}
	if id, _ := ctx.Value(attachIntentKey{}).(string); mode == continuityAttachJoin && id != "" {
		w.Options = map[string]string{"attach-intent": id}
	}
	return c.executeWriteMode(ctx, w, mode)
}

// AttachPollRequest builds a fresh join pinned to the waiting intent.
func AttachPollRequest(conversation, intent string) (Request, error) {
	return joinRequest(conversation, nil, intent, "", "", true, "")
}

type launchBindingKey struct{}
type seatedReconnectKey struct{}

// WithLaunch pins the initial attach join to the launched conversation.
// Attach should drop this context after binding and use ordinary continuity.
func WithLaunch(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, launchBindingKey{}, id)
}

// WithSeatedReconnect carries server-confirmed seat binding for older local
// session entries that predate the stored seat.
func WithSeatedReconnect(ctx context.Context) context.Context {
	return context.WithValue(ctx, seatedReconnectKey{}, true)
}

// AttachLaunchPollRequest retains launch binding while the initial intent is pending.
func (c *Client) AttachLaunchPollRequest(ctx context.Context, conversation, intent string) (Request, error) {
	return c.boundJoinRequest(ctx, conversation, nil, intent, true)
}

func (c *Client) boundJoinRequest(ctx context.Context, conversation string, scope *JoinScope, intent string, includeWorkspace bool) (Request, error) {
	id, _ := ctx.Value(launchBindingKey{}).(string)
	if id == "" {
		return joinRequest(conversation, scope, intent, "", "", includeWorkspace, "")
	}
	proof, err := c.local.launchProof(id)
	if err != nil {
		return Request{}, err
	}
	return joinRequest(conversation, scope, intent, id, string(proof), false, "")
}

func (l *Local) launchProof(id string) ([]byte, error) {
	if !contract.ValidLaunchID(id) {
		return nil, contract.Refuse(contract.CodeRequestInvalid)
	}
	proof, err := platform.ReadOwnerFile(filepath.Join(launchMaterial(l, id), "proof"))
	if err != nil || !retryKey.Pattern.Match(proof) {
		return nil, contract.Refuse(contract.CodeCredentialMissing)
	}
	return proof, nil
}

// LaunchReadinessQuery signs a confirmed nonce with the child-local proof.
func (l *Local) LaunchReadinessQuery(launch, session, nonce string, body json.RawMessage) (map[string]string, error) {
	proof, err := l.launchProof(launch)
	if err != nil {
		return nil, err
	}
	confirmation, err := core.LaunchReadinessConfirmation(sha256Hex(proof), launch, session, nonce, body)
	return map[string]string{"launch_id": launch, "launch_nonce": nonce, "launch_confirmation": confirmation}, err
}

// LaunchChannelConfirmation uses the bound session directly. Its private
// reply and retry key are kept in memory by attach.
func (c *Client) LaunchChannelConfirmation(ctx context.Context, conversation, launch, key string, fresh bool) (Reply, error) {
	if _, bound := ctx.Value(sessionBindingKey{}).(sessionBinding); !bound {
		return Reply{}, contract.Refuse(contract.CodeNotMember)
	}
	proof, err := c.local.launchProof(launch)
	if err != nil {
		return Reply{}, err
	}
	cmd, _ := commandFor("session.join")
	cmd.bearer = sessionBearer
	run, _, err := c.writeTarget(ctx, cmd, nil, conversation, nil)
	if err != nil {
		return Reply{}, err
	}
	mode := "current"
	if fresh {
		mode = "fresh"
	}
	body := jsonValue(map[string]any{"schema_version": 1, "conversation_ref": conversation, "launch_id": launch,
		"launch_proof": string(proof), "channel_confirmation": mode})
	raw := send(ctx, run.dst, request{method: cmd.method, path: cmd.route, bearer: run.bearer, retryKey: key, body: body})
	if err := raw.readError(); err != nil {
		return Reply{}, err
	}
	return acceptReply(cmd, raw)
}

func joinRequest(conversation string, scope *JoinScope, fromIntent, launchID, proof string, includeWorkspace bool, choice string) (Request, error) {
	body := map[string]any{"schema_version": 1, "conversation_ref": conversation}
	if includeWorkspace {
		ref, err := workspaceReference()
		if err != nil {
			return Request{}, err
		}
		body["workspace_ref"] = ref
	}
	if scope != nil {
		body["project"], body["role"] = scope.Project, scope.Role
	}
	if fromIntent != "" {
		body["from_intent"] = fromIntent
	}
	if choice != "" {
		body["choice"] = choice
	}
	if launchID != "" {
		body["launch_id"], body["launch_proof"] = launchID, proof
	}
	return Request{Operation: "session.join", Conversation: conversation, Body: jsonValue(body)}, nil
}

func workspaceReference() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return WorkspaceReference(cwd)
}

// WorkspaceReference is the reference a join from dir records: a hash of its
// workspace root. Seat adoption computes it for the workspace it names (D122).
func WorkspaceReference(dir string) (string, error) {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	root, err := findWorkspaceRoot(dir, os.Stat, os.ReadFile, filepath.EvalSymlinks)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256([]byte(root))
	return base64.RawURLEncoding.EncodeToString(hash[:]), nil
}

func findWorkspaceRoot(cwd string, stat func(string) (os.FileInfo, error), read func(string) ([]byte, error), realpath func(string) (string, error)) (string, error) {
	for dir := cwd; ; dir = filepath.Dir(dir) {
		marker, err := stat(filepath.Join(dir, ".git"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if err == nil && (marker.IsDir() || marker.Mode().IsRegular()) {
			if marker.Mode().IsRegular() {
				if main := mainWorktree(dir, stat, read, realpath); main != "" {
					return main, nil
				}
			}
			return dir, nil
		}
		if dir == filepath.Dir(dir) {
			return cwd, nil
		}
	}
}

func mainWorktree(dir string, stat func(string) (os.FileInfo, error), read func(string) ([]byte, error), realpath func(string) (string, error)) string {
	readPath := func(base, file, prefix string) string {
		data, err := read(filepath.Join(base, file))
		path, ok := strings.CutPrefix(string(data), prefix)
		path = strings.TrimRight(path, "\r\n")
		if err != nil || !ok || path == "" {
			return ""
		}
		if !filepath.IsAbs(path) {
			// Preserve symlink/.. components until the filesystem resolves them.
			path = base + string(filepath.Separator) + path
		}
		resolved, err := realpath(path)
		if err != nil {
			return ""
		}
		return filepath.Clean(resolved)
	}
	gitdir := readPath(dir, ".git", "gitdir: ")
	if gitdir == "" {
		return ""
	}
	common := readPath(gitdir, "commondir", "")
	if filepath.Base(common) != ".git" {
		return ""
	}
	main := filepath.Dir(common)
	for _, path := range []string{common, main} {
		if info, err := stat(path); err != nil || !info.IsDir() {
			return ""
		}
	}
	marker, err := realpath(filepath.Join(main, ".git"))
	if err != nil || filepath.Clean(marker) != common || readPath(gitdir, "gitdir", "") != filepath.Join(dir, ".git") {
		return ""
	}
	config, err := read(filepath.Join(common, "config"))
	if err != nil || !hasMainWorktreeConfig(string(config), false) {
		return ""
	}
	config, err = read(filepath.Join(common, "config.worktree"))
	if !errors.Is(err, os.ErrNotExist) && (err != nil || !hasMainWorktreeConfig(string(config), true)) {
		return ""
	}
	resolved, err := realpath(main)
	if err != nil {
		return ""
	}
	return filepath.Clean(resolved)
}

func hasMainWorktreeConfig(config string, worktreeConfig bool) bool {
	core := false
	for line := range strings.SplitSeq(strings.TrimPrefix(config, "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		// Includes and continued lines can hide settings from a plain line scan.
		if strings.HasSuffix(line, "\\") || strings.ContainsRune(line, '\x00') {
			return false
		}
		if strings.HasPrefix(line, "[") {
			end := strings.IndexByte(line, ']')
			if end < 0 {
				return false
			}
			section := strings.ToLower(strings.TrimSpace(line[1:end]))
			name := section
			if suffix := strings.IndexAny(name, " \t."); suffix >= 0 {
				name = name[:suffix]
			}
			if name == "include" || name == "includeif" {
				return false
			}
			core = section == "core"
			line = strings.TrimSpace(line[end+1:])
		}
		if comment := strings.IndexAny(line, "#;"); comment >= 0 {
			line = line[:comment]
		}
		key, value, assigned := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if core && strings.EqualFold(key, "worktree") {
			return false
		}
		if core && strings.EqualFold(key, "bare") {
			if !assigned || worktreeConfig {
				return false
			}
			value = strings.TrimSpace(value)
			if unquoted, ok := strings.CutPrefix(value, `"`); ok {
				var closed bool
				value, closed = strings.CutSuffix(unquoted, `"`)
				if !closed {
					return false
				}
			}
			switch strings.ToLower(value) {
			case "", "false", "no", "off", "0":
			default:
				return false
			}
		}
	}
	return true
}

type attachJoinMode uint8

const (
	ordinaryWrite attachJoinMode = iota
	firstAttachJoin
	continuityAttachJoin
)

// AttachJoin starts or resumes a join before a session has been minted.
func (c *Client) AttachJoin(ctx context.Context, conversation string, scope *JoinScope) (Reply, error) {
	return c.EnrollJoin(ctx, conversation, scope, "")
}

// AttachRecover replays a pending session rotation before attach reconnects.
// A zero reply means there was no matching retained attempt.
func (c *Client) AttachRecover(ctx context.Context, conversation string) (Reply, error) {
	st, err := c.local.loadBearers()
	if err != nil {
		return Reply{}, err
	}
	old, _ := st.sessionFor(conversation)
	reply, _, err := c.replayRotation(ctx, old, st.Pending, true)
	return reply, err
}

type attachIntentKey struct{}

// WithAttachIntent pins attach's continuity polls and their replays to the waiting intent.
func WithAttachIntent(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, attachIntentKey{}, id)
}

// AttachRejoin rotates the current session's bearer after expiry. The attach
// path must preserve the stored membership if the server refuses continuity.
func (c *Client) AttachRejoin(ctx context.Context, conversation string) (Reply, error) {
	if ctx.Value(attachIntentKey{}) == nil {
		if reply, err := c.AttachRecover(ctx, conversation); err != nil || reply.Code != "" {
			return reply, err
		}
	}
	return c.join(ctx, conversation, nil, "", continuityAttachJoin)
}

func (c *Client) Acknowledge(
	ctx context.Context,
	conversation, intentID, digest string,
	channelNonce *string,
) (Reply, error) {
	req := Request{Operation: "governance.acknowledge", Conversation: conversation,
		Body: jsonValue(map[string]any{"schema_version": 1, "intent": intentID, "digest": digest})}
	w := writeCommand{Request: req}
	if channelNonce != nil {
		w.Options = map[string]string{"channel-nonce": *channelNonce}
	}
	return c.executeWrite(ctx, w)
}

type statusSession struct {
	ID, State  string
	Retirement *struct{ Cause string }
}

// sessionRetired reports the bus's tagged refusal of a session that cannot
// resume: not_member with reason session_retired (A-6). Its next step is the
// enrol command, so it is never treated as a stale join.
func sessionRetired(code contract.Code, data json.RawMessage) bool {
	var tagged struct{ Reason string }
	return code == contract.CodeNotMember && json.Unmarshal(data, &tagged) == nil && tagged.Reason == "session_retired"
}

// savedSession reports whether the default profile holds a session for the
// conversation. A join from one is a continuity join: the bus takes project,
// role and workspace from the session, so the printed join command works from
// any directory.
func savedSession(conversation []string) bool {
	if len(conversation) == 0 {
		return false
	}
	local, err := DefaultLocal()
	if err != nil {
		return false
	}
	st, err := local.loadBearers()
	if err != nil {
		return false
	}
	_, saved := st.sessionFor(conversation[0])
	return saved
}

// dropRetired clears, on the session_retired refusal, only the entry that sent
// the request, so the next command cannot send the retired credential again
// and a newer binding survives a delayed reply.
func (run *writeRun) dropRetired(reply Reply) bool {
	retired := sessionRetired(reply.Code, reply.Data)
	if retired {
		_ = run.client.local.dropSession(run.store.tuple(), run.session)
	}
	return retired
}

func probeSession(
	ctx context.Context,
	dst target,
	bearer, project, session string,
	departed bool,
) (Reply, []statusSession) {
	cmd, _ := commandFor("session.status")
	input := Request{Query: map[string]string{"project": project, "session": session}}
	if departed {
		input.Query["include_departed"] = "true"
	}
	reply, _ := callTarget(ctx, cmd, input, dst, bearer)
	var result struct{ Sessions []statusSession }
	if reply.Code == contract.CodeOK {
		_ = json.Unmarshal(reply.Data, &result)
	}
	return reply, result.Sessions
}

func (run *writeRun) dispatch(ctx context.Context, replay bool) (Reply, bool) {
	if run.cmd.operation == "identity.renew" {
		send := func() (Reply, bool) { return run.transmit(ctx, run.bearer) }
		if replay {
			send = func() (Reply, bool) { return run.replayRenewal(ctx) }
		}
		reply, sent := send()
		run.dropRetired(reply)
		return reply, sent
	}
	reply, sent := run.transmit(ctx, run.bearer)
	if run.dropRetired(reply) {
		// Before every join fallback: the reply goes back unchanged and nothing
		// is sent again with the base bearer.
		return reply, sent
	}
	if run.continuity {
		return run.verifiedRotation(run.verifyAttachIntent(ctx, reply)), sent
	}
	if run.session.Session == "" || run.bound && !replay {
		return reply, sent
	}
	join := run.cmd.bearer == joinBearer
	if join && replay {
		if reply.Code == contract.CodeUnauthenticated && run.store.Base != nil {
			run.bearer = run.store.Base.Bearer
			return run.transmit(ctx, run.bearer)
		}
		return reply, sent
	}
	if !run.bound && reply.Code == contract.CodeUnauthenticated {
		// Recover only attempts that preceded this write, so nested locks cannot cycle.
		recovery, next, err := run.client.replayRotation(ctx, run.session, run.store.Pending)
		if join && err == nil && recovery.Status == "ok" {
			// The refused triggering request could not register its prospective bearer.
			run.recoveredJoin = true
			return recovery, sent
		}
		if err == nil && next.Session != "" {
			run.session, run.bearer = next, next.Bearer
			return run.transmit(ctx, run.bearer)
		}
		if err != nil || recovery.Status == "uncertain" {
			return reply, sent
		}
	}
	if !join || !run.staleJoin(ctx, reply) || run.store.Base == nil {
		return reply, sent
	}
	cleared := false
	err := run.client.local.mutateBearers(func(st *bearerStore) (bool, error) {
		p := st.pending(run.attempt.Ref)
		if p != nil && st.Base != nil && st.tuple() == run.store.tuple() && st.removeSessionIf(run.session) {
			// The inherited intent belonged to the cleared session; the base join supplies a new one.
			cleared, p.Intent, p.ReplacesSession, run.bearer, run.store.Base = true, nil, nil, st.Base.Bearer, st.Base
		}
		return cleared, nil
	})
	if err != nil || !cleared {
		return reply, sent
	}
	run.session = sessionEntry{}
	if err := run.firstJoinBody(); err != nil {
		return reply, sent
	}
	return run.transmit(ctx, run.bearer)
}

// firstJoinBody turns the saved session's join, which omits the workspace,
// into the first join the fallback sends: it restores the workspace default
// and journals the new body, so a replay sends what was sent.
func (run *writeRun) firstJoinBody() error {
	var body map[string]json.RawMessage
	if err := json.Unmarshal(run.attempt.Intent.Body, &body); err != nil || body["workspace_ref"] != nil || body["launch_id"] != nil {
		return err
	}
	ref, err := workspaceReference()
	if err != nil {
		return err
	}
	body["workspace_ref"] = jsonValue(ref)
	return run.recordIntent(body)
}

func (run *writeRun) staleJoin(ctx context.Context, reply Reply) bool {
	switch reply.Code {
	case contract.CodeUnauthenticated, contract.CodeNotMember:
		return true
	case contract.CodeForbidden:
		var data struct{ Capability string }
		if json.Unmarshal(reply.Data, &data) != nil || data.Capability != "base" {
			return false
		}
		old := run.session
		probe, sessions := probeSession(ctx, run.dst, run.bearer, old.Project, old.Session, false)
		if probe.Code == contract.CodeNotMember {
			return true
		}
		for _, s := range sessions {
			if run.stderr != nil && s.ID == old.Session && (s.State == "idle" || s.State == "working") {
				fmt.Fprintf(
					run.stderr,
					"agent-bus: this conversation still has a live session %s; run agent-bus session leave --conversation %s before joining another scope.\n",
					old.Session, old.ConversationRef,
				)
				break
			}
		}
	}
	return false
}
