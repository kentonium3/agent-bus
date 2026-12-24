package cli

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// adoptProvision is what start and attempt recovery read of the checkpoint
// that seat add --conversation keeps in <seat dir>/provision.json (D122).
// seat add owns the file, and its package imports this one. So only the
// adoption's outcome is written back, and every other member stays as read.
type adoptProvision struct {
	Project, Role, Machine, Workspace, Conversation string
	RetryKeys                                       [2]string `json:"retry_keys"`
	AdoptCheckpoint
	seat, file string
	members    map[string]json.RawMessage
}

// lockAdoption takes the seat's provision lock, the first lock of every
// adoption entry point, and reads the checkpoint under it. It returns nil for
// a seat with no adoption checkpoint in this profile, which is left as it is.
func (c *Client) lockAdoption(seat string) (*adoptProvision, func()) {
	dir := c.local.SeatDir(seat)
	p := &adoptProvision{seat: seat, file: filepath.Join(dir, "provision.json")}
	if _, err := os.Lstat(p.file); err != nil {
		return nil, func() {}
	}
	unlock, err := platform.Lock(filepath.Join(dir, "provision.lock"))
	if err != nil {
		return nil, func() {}
	}
	raw, err := platform.ReadOwnerFile(p.file)
	if err != nil || json.Unmarshal(raw, &p.members) != nil || json.Unmarshal(raw, p) != nil || p.Mode != "adopt" {
		_ = unlock()
		return nil, func() {}
	}
	return p, func() { _ = unlock() }
}

// save is Client.Adopt's checkpoint write: the outcome, and whether the
// adoption created the seat's launch profile.
func (p *adoptProvision) save() error {
	if p.Outcome != nil {
		p.members["outcome"] = jsonValue(p.Outcome)
	}
	if p.SeatProfileCreated {
		p.members["seat_profile_created"] = jsonValue(true)
	}
	raw, err := json.MarshalIndent(p.members, "", "  ")
	if err != nil || platform.WriteAtomic(p.file, append(raw, '\n'), 0600) != nil {
		return unsafeLocation("state")
	}
	return nil
}

// request names the checkpoint's seat.adopt under one of its two keys:
// retry_keys[0] is seat add's and retry_keys[1] the deferred move's at start.
// A recorded attempt is sent again as it was recorded, whichever form it has.
func (p *adoptProvision) request(key int) AdoptRequest {
	return AdoptRequest{Seat: p.seat, Conversation: p.Conversation, Session: p.AdoptSession, Project: p.Project, Role: p.Role,
		Machine: p.Machine, Workspace: p.Workspace, RetryKey: p.RetryKeys[key]}
}

// finishAdoption runs before the start of a seat that carries an adoption mark
// (D122). Under the provision lock it first reconciles a recorded seat.adopt
// under either key, before the declaration is read: a move committed behind a
// lost reply is promoted. While the credential is still the hand profile's, it
// then asks the server with a check-only start and follows the answer: fresh
// and recover as any refused resume, and the exit guard by the deferred move
// when the operator declared the exit in this run. It reports whether the
// credential moved, so that the caller reads the seat again. A reply or an
// error ends the command.
func (c *Client) finishAdoption(ctx context.Context, w writeCommand, status Reply, view seatView) (moved bool, _ Reply, _ error) {
	exited := w.Options[exitedOption] != ""
	p, unlock := c.lockAdoption(view.ID)
	defer unlock()
	if p == nil || p.AdoptSession != view.Adoption.Session {
		// Not adopted from this profile: the server's own guard answers the start.
		return false, Reply{}, nil
	}
	for key := range p.RetryKeys {
		req := p.request(key)
		req.ReconcileOnly, req.ProviderExited = true, exited
		outcome, reply, err := c.Adopt(ctx, req, &p.AdoptCheckpoint, p.save)
		// A rejoined hand session discarded its attempt: nothing had committed.
		if err != nil && !errors.Is(err, ErrAdoptionRestart) || outcome.Credential == "" && reply.Code != "" {
			return false, seatReplyFor(reply, "seat.start"), err
		}
		moved = moved || outcome.Credential == "moved"
	}
	if moved || view.Adoption.Credential != "source" {
		return moved, Reply{}, nil
	}
	guard, err := c.askStart(ctx, w, view.ID)
	if err != nil || contract.Status(guard.Code) == "ok" {
		return false, Reply{}, err // The server would start it, so the ordinary start goes on.
	}
	var refused struct{ Reason string }
	_ = json.Unmarshal(guard.Data, &refused)
	if !exited || guard.Code != contract.CodeCouldNotCheck || refused.Reason != "provider_exit_unconfirmed" {
		unlock()
		follow := w
		follow.Options = maps.Clone(w.Options)
		follow.Options[decidedOption] = string(jsonValue(seatRetirement(status)))
		reply, err := c.refusedResume(ctx, follow, guard)
		return false, reply, err
	}
	// The deferred move: its own key and attempt, and the workspace reference computed again.
	source, err := c.local.ReadConversation(p.Conversation)
	if err != nil {
		return false, Reply{}, err
	}
	req := p.request(1)
	req.Agent, req.ProviderExited = source.Agent, true
	if req.WorkspaceRef, err = WorkspaceReference(p.Workspace); err != nil {
		return false, Reply{}, contract.Refuse(contract.CodeWorkspaceMissing).WithData(map[string]string{"path": platform.ToContractPath(p.Workspace)})
	}
	outcome, reply, err := c.Adopt(ctx, req, &p.AdoptCheckpoint, p.save)
	if err != nil || outcome.Credential != "moved" {
		if err == nil && contract.Status(reply.Code) == "ok" {
			reply = guard // Nothing moved, so the guard still stands.
		}
		return false, seatReplyFor(reply, "seat.start"), err
	}
	return true, Reply{}, nil
}

// askStart sends a check-only resume of the seat, as askDisposition does: it
// reserves no launch and records no attempt.
func (c *Client) askStart(ctx context.Context, w writeCommand, seat string) (Reply, error) {
	cmd, _ := commandFor("seat.start")
	run, _, err := c.writeTarget(ctx, cmd, optionalString(w.Request.Root), "", w.Stderr)
	if err != nil {
		return Reply{}, err
	}
	key, err := GenerateSecret()
	if err != nil {
		return Reply{}, err
	}
	body := map[string]any{"schema_version": 1, "seat": seat, "mode": "resume", "launch_proof_sha256": hostedStartDigest}
	run.attempt, run.checkOnly = attemptRecord{Operation: cmd.operation, Key: key, Intent: attemptIntent{post, cmd.route, jsonValue(body)}}, true
	reply, _ := run.transmitWithHook(ctx, run.bearer, nil)
	return reply, nil
}

// recoverAdoption is --attempt, with or without --discard, for a seat.adopt.
// The seat flow owns the attempt: the provision lock comes first. A replay
// only reconciles: it presents the staged candidate and, for a flagged body,
// never the source bearer, because it carries no fresh declaration. A discard
// is refused once the credential has moved, since the seat's launch profile
// then holds its only usable copy. Otherwise the candidate, a profile the
// adoption created and the attempt are dropped.
func (c *Client) recoverAdoption(ctx context.Context, a attemptRecord, discard bool) (Reply, error) {
	var intent struct{ Seat string }
	if json.Unmarshal(a.Intent.Body, &intent) != nil || !slugShape.Pattern.MatchString(intent.Seat) {
		return Reply{}, contract.Refuse(contract.CodeRecordCorrupt)
	}
	status := "agent-bus seat status --seat " + intent.Seat
	p, unlock := c.lockAdoption(intent.Seat)
	defer unlock()
	if p == nil || !slices.Contains(p.RetryKeys[:], a.Key) {
		return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand(status)
	}
	req := p.request(slices.Index(p.RetryKeys[:], a.Key))
	if req.ReconcileOnly = !discard; discard {
		// Read with the operator credential alone, which revives no session.
		read, view, err := seatStatus(ctx, c, "", intent.Seat)
		if err != nil || read.Code != contract.CodeOK && read.Code != contract.CodeNotFound {
			return seatReplyFor(read, adoptOp), err // Whether the move committed is not known, so everything is kept.
		}
		if mark := view.Adoption; mark != nil && mark.Session == p.AdoptSession && mark.Credential == "seat" {
			return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus start --seat " + intent.Seat)
		}
		req.Discard = true
	}
	outcome, reply, err := c.Adopt(ctx, req, &p.AdoptCheckpoint, p.save)
	switch {
	case errors.Is(err, ErrAdoptionRestart):
		err = nil // The hand session rejoined, so the attempt and its candidate were dropped.
	case err != nil || reply.Code != "":
		return reply, err
	case outcome.Credential != "":
		return resultReply(adoptOp, contract.Result{Code: contract.CodeOK, Data: map[string]any{"attempt": a.Ref, "adoption": outcome}}), nil
	}
	return discardedReply(a), err
}
