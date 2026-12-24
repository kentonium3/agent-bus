package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const adoptOp = "seat.adopt"

// ErrAdoptionRestart reports that the source session's credential changed
// after an adoption that did not commit, so the attempt and its candidate were
// discarded. The caller starts the adoption again with new retry keys.
var ErrAdoptionRestart = errors.New("the session's credential changed: start the adoption again with new retry keys")

// AdoptSeatConfig is the seat configuration the add form carries beyond the
// scope and workspace every adoption names.
type AdoptSeatConfig struct {
	Provider        string
	Autostart       bool
	OperatorProfile *OperatorProfile
}

// AdoptRequest is one seat.adopt attempt (D122): the add form when Config is
// set, the deferred form of start --seat otherwise.
//
// Lock order for every entry point: the seat's provision lock, held by the
// caller, then the attempt lock, then one bearer store's lock at a time, taken
// and released for each step. Two bearer stores are never locked at once.
type AdoptRequest struct {
	Seat, Conversation, Session, Agent string
	Project, Role, Machine, Workspace  string // The seat's scope; they name its launch profile.
	Config                             *AdoptSeatConfig
	WorkspaceRef                       string
	ProviderExited                     bool   // The operator declared the provider's exit in this run.
	RetryKey                           string // retry_keys[0] at seat add, [1] at start.
	// Recovery by start and by --attempt, of an attempt that is already recorded.
	ReconcileOnly bool // Finish the recorded attempt; never begin one.
	Discard       bool // Give the attempt up. The caller has read that its move did not commit.
}

// AdoptOutcome is the adoption's result with no bearer in it. It is saved as
// the checkpoint's outcome before any clean-up.
type AdoptOutcome struct {
	Credential  string `json:"credential"`   // moved | pending
	Reason      string `json:"reason"`       // "" | session_live | provider_exit_unconfirmed
	SourceEntry string `json:"source_entry"` // deleted | kept_changed | ""
}

// AdoptCheckpoint is the adoption members of <seat dir>/provision.json. It
// never holds a bearer, a bearer's digest or the source proof.
type AdoptCheckpoint struct {
	Mode               string        `json:"mode,omitempty"` // "" is a new-seat recipe.
	AdoptSession       string        `json:"adopt_session,omitempty"`
	ProviderExited     bool          `json:"provider_exited,omitempty"`
	Outcome            *AdoptOutcome `json:"outcome,omitempty"`
	SeatProfileCreated bool          `json:"seat_profile_created,omitempty"`
}

type adoption struct {
	c       *Client
	run     *writeRun
	req     AdoptRequest
	cp      *AdoptCheckpoint
	save    func() error
	profile *Local // The seat's launch profile.
	digest  string // The intent's bearer_sha256.
	flagged bool   // The intent's provider_exited.
}

// Adopt moves the session's usable credential from this profile to the seat's
// launch profile through one seat.adopt attempt, or finishes an interrupted
// one. The replacement is staged in the seat profile before anything is sent,
// and only its digest leaves this machine. save persists cp, so the outcome
// is on disk before the candidate is dropped, the source entry deleted or the
// attempt settled. The reply is the bus's when one settled the attempt.
func (c *Client) Adopt(ctx context.Context, req AdoptRequest, cp *AdoptCheckpoint, save func() error) (AdoptOutcome, Reply, error) {
	var none AdoptOutcome
	cmd, _ := commandFor(adoptOp)
	run, cfg, err := c.writeTarget(ctx, cmd, nil, "", nil)
	if err != nil {
		return none, Reply{}, err
	}
	home, err := os.UserHomeDir()
	if err == nil {
		home, err = filepath.EvalSymlinks(home)
	}
	if err != nil || cfg.LaunchAccount != nil {
		// Another account's launch profile cannot be written from here.
		return none, Reply{}, contract.Refuse(contract.CodeUnsupported).WithData(map[string]string{"role": "launch_account"})
	}
	if !retryKey.Pattern.MatchString(req.RetryKey) {
		return none, Reply{}, contract.Refuse(contract.CodeRequestInvalid)
	}
	tuple := run.store.tuple()
	dir := launcher.TerminalProfileDir(launcher.PrivateTerminalDir(home), tuple.Origin, tuple.Hat,
		launcher.SeatTitle(req.Project, req.Role, req.Machine, req.Seat))
	h := &adoption{c: c, run: &run, req: req, cp: cp, save: save, profile: NewLocal(dir, dir)}
	// The reference is pinned to the key, so a rerun finds its own record.
	ref := sha256Hex([]byte(adoptOp + "\x00" + cfg.Origin + "\x00" + req.Seat + "\x00" + req.RetryKey))[:16]
	if _, err := c.local.stateFile("attempts", ref, ".json", true); err != nil {
		return none, Reply{}, err
	}
	unlock, err := c.local.lockAttempt(ref, false)
	if err != nil {
		return none, Reply{}, err
	}
	defer unlock()
	if req.Discard {
		run.attempt.Ref = ref
		if err := h.dropCandidate(); err != nil {
			return none, Reply{}, err
		}
		return none, Reply{}, h.close()
	}
	a, err := c.local.readAttempt(ref)
	recorded := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return none, Reply{}, err
	}
	seat, err := h.profile.loadBearers()
	if err != nil {
		return none, Reply{}, err
	}
	run.screened = seat.bearers()
	candidate := seat.pending(ref)
	// Reconcile from the pinned attempt and the checkpoint first, before the
	// source entry is read or the declaration is interpreted.
	if recorded {
		var intent struct {
			Conversation   string `json:"conversation_ref"`
			Session        string
			Digest         string `json:"bearer_sha256"`
			ProviderExited bool   `json:"provider_exited"`
		}
		if json.Unmarshal(a.Intent.Body, &intent) != nil || a.Scope.Origin != cfg.Origin ||
			intent.Conversation != req.Conversation || intent.Session != req.Session {
			return none, Reply{}, contract.Refuse(contract.CodeRetryKeyReused)
		}
		if err := c.local.confirmAttempt(ref); err != nil {
			return none, Reply{}, err
		}
		run.attempt, h.digest, h.flagged = a, intent.Digest, intent.ProviderExited
		promoted, _ := seat.sessionFor(req.Conversation)
		switch {
		case candidate != nil:
			reply, viaSource, err := h.resend(ctx, candidate.Bearer)
			if err != nil {
				if !errors.Is(err, ErrAdoptionRestart) {
					_ = c.record(&run.attempt, "pending_reconciliation")
				}
				return none, Reply{}, err
			}
			return h.settle(reply, viaSource)
		case promoted.Seat == req.Seat && sha256Hex([]byte(promoted.Bearer)) == h.digest:
			if cp.Outcome == nil || cp.Outcome.Credential != "moved" {
				cp.Outcome = &AdoptOutcome{Credential: "moved"}
			}
			return h.finish(Reply{})
		case cp.Outcome != nil:
			return h.finish(Reply{})
		}
		// A definite refusal dropped the candidate; only its record is left.
		if err := h.close(); err != nil || req.ReconcileOnly {
			return none, Reply{}, err
		}
	} else if req.ReconcileOnly {
		return none, Reply{}, nil
	} else if candidate == nil && cp.Outcome != nil && (cp.Outcome.Credential == "moved" || !req.ProviderExited) {
		// The attempt settled, and its saved outcome answers this request.
		return *cp.Outcome, Reply{}, nil
	}

	run.attempt = attemptRecord{Version: 1, Ref: ref, Operation: adoptOp, Key: req.RetryKey,
		Created: contract.FormatTime(c.clock.Now()), Scope: attemptScope{Origin: cfg.Origin}}
	source, err := h.readSource()
	if err != nil {
		return none, Reply{}, err
	}
	proof := filepath.Join(c.local.SeatDir(req.Seat), sourceProofFile)
	if err := ensureDirectory(filepath.Dir(proof), "state"); err != nil {
		return none, Reply{}, err
	}
	if platform.WriteAtomicStrict(proof, []byte(sha256Hex(jsonValue(source))), 0600) != nil {
		return none, Reply{}, unsafeLocation("state")
	}
	staged := ""
	if candidate != nil {
		// Staged, then interrupted before the record: nothing was sent, so the
		// same intent is rebuilt from the request and this candidate.
		staged = candidate.Bearer
	} else if staged, err = h.stage(ctx, cfg); err != nil {
		return none, Reply{}, err
	}
	// The record holds the candidate's digest and never a bearer.
	h.digest, h.flagged = sha256Hex([]byte(staged)), req.ProviderExited
	run.attempt.Intent = attemptIntent{post, cmd.route, h.body()}
	if run.attempt.Digest, err = contract.IntentSHA256(adoptOp, run.attempt.Intent.Body); err != nil {
		return none, Reply{}, err
	}
	if err := c.record(&run.attempt, "recorded"); err != nil {
		return none, Reply{}, err
	}
	return h.settle(h.send(ctx, source.Bearer), true)
}

const sourceProofFile = "adoption-source.sha256"

func (h *adoption) body() json.RawMessage {
	req := h.req
	body := map[string]any{"schema_version": 1, "seat": req.Seat, "conversation_ref": req.Conversation, "session": req.Session,
		"agent": req.Agent, "bearer_sha256": h.digest, "provider_exited": req.ProviderExited, "workspace_ref": req.WorkspaceRef}
	if cfg := req.Config; cfg != nil {
		body["project"], body["role"], body["machine"], body["workspace"] = req.Project, req.Role, req.Machine, req.Workspace
		body["backend"], body["provider"], body["autostart"] = "terminal", cfg.Provider, cfg.Autostart
		body["operator_profile"], body["role_approval"] = cfg.OperatorProfile, true
	}
	return jsonValue(body)
}

// readSource copies this profile's session entry for the conversation, and its
// base, under the store lock. The bearer stays in memory and in the header.
func (h *adoption) readSource() (sessionEntry, error) {
	var source sessionEntry
	req := h.req
	err := h.c.local.withBearersLocked(func(st *bearerStore) (bool, error) {
		entry, found := st.sessionFor(req.Conversation)
		if !found {
			// Run from the profile that joined the conversation.
			return false, contract.Refuse(contract.CodeCredentialMissing).WithData(map[string]any{"profile": h.c.local.OperatorProfile()})
		}
		if entry.Session != req.Session || entry.Project != req.Project || entry.Role != req.Role || entry.Seat != "" ||
			st.tuple() != h.run.store.tuple() || st.Base == nil || st.Base.Agent != req.Agent {
			return false, h.conflict(h.c.local)
		}
		source, h.run.store.Base = entry, st.Base
		return false, nil
	})
	return source, err
}

func (h *adoption) conflict(holder *Local) *contract.Refusal {
	return contract.Refuse(contract.CodeStateConflict).
		WithData(map[string]string{"seat": h.req.Seat, "path": platform.ToContractPath(holder.bearerFile())}).
		WithCommand("agent-bus seat status --seat " + h.req.Seat)
}

// stage writes the replacement into the seat's launch profile as a pending
// entry, after checking that the profile and the launch account can take it.
// A missing base is installed only at promotion.
func (h *adoption) stage(ctx context.Context, cfg Config) (string, error) {
	req, tuple := h.req, h.run.store.tuple()
	// The first start's resume preflight needs the launch account to hold the session's agent.
	_, err := checkStart(ctx, seatChild(cfg), launcher.ChildInput{Seat: req.Seat, Machine: req.Machine, Workspace: req.Workspace, Mode: "new",
		Origin: tuple.Origin, Hat: tuple.Hat, TrustRootSHA256: tuple.TrustRootSHA256,
		Title: launcher.SeatTitle(req.Project, req.Role, req.Machine, req.Seat), Agents: []string{req.Agent}})
	if errors.Is(err, errLaunchIdentity) {
		err = h.conflict(h.profile)
	}
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(h.profile.bearerFile()); errors.Is(err, os.ErrNotExist) && !h.cp.SeatProfileCreated {
		h.cp.SeatProfileCreated = true
		if err := h.save(); err != nil {
			return "", err
		}
	}
	bearer, err := GenerateSecret()
	if err != nil {
		return "", err
	}
	if err := ensureDirectory(filepath.Dir(h.profile.configDir), "config"); err != nil {
		return "", err
	}
	err = h.profile.withBearersLocked(func(st *bearerStore) (bool, error) {
		_, joined := st.sessionFor(req.Conversation)
		if st.checkProvisioning(tuple) != nil || st.Operator != nil || st.Base != nil && st.Base.Agent != req.Agent || joined {
			return false, h.conflict(h.profile)
		}
		st.Origin, st.Hat, st.TrustRootSHA256 = tuple.Origin, tuple.Hat, tuple.TrustRootSHA256
		st.Pending = append(st.Pending, pendingEntry{Attempt: h.run.attempt.Ref, Kind: "adoption", ConversationRef: &req.Conversation,
			Scope: &JoinScope{Project: req.Project, Role: req.Role}, Bearer: bearer, ReplacesSession: &req.Session})
		return true, nil
	})
	if err != nil {
		return "", err
	}
	h.run.screened = append(h.run.screened, bearer)
	published("pending_unrecorded")
	return bearer, nil
}

// send transmits the recorded intent with subject as the session's proof. The
// reply is screened for every known secret before it is returned.
func (h *adoption) send(ctx context.Context, subject string) Reply {
	if subject == "" {
		// A request without the session header would count toward the lockout.
		return localReply(adoptOp, contract.Refuse(contract.CodeCredentialMissing))
	}
	h.run.subject = subject
	reply, _ := h.run.transmit(ctx, h.run.bearer)
	return reply
}

// resend replays a recorded attempt whose candidate is still staged. It
// presents the candidate first: a committed move answers from its receipt. An
// unauthenticated reply does not say which credential failed, so the seat is
// read with the operator credential alone. The source bearer is presented only
// when the move did not commit, the body cannot move a credential or the
// operator declared the exit again in this run, and the source entry is the
// one the proof was taken from.
func (h *adoption) resend(ctx context.Context, staged string) (reply Reply, viaSource bool, err error) {
	req := h.req
	if reply = h.send(ctx, staged); reply.Code != contract.CodeUnauthenticated {
		return reply, false, nil
	}
	status, view, err := seatStatus(ctx, h.c, "", req.Seat)
	if err != nil || status.Code != contract.CodeOK {
		// The operator credential failed too: everything is kept.
		return seatReplyFor(status, adoptOp), false, err
	}
	if mark := view.Adoption; mark != nil && mark.Session == req.Session && mark.Credential == "seat" {
		// The move committed, yet its candidate is refused.
		return Reply{}, false, contract.Refuse(contract.CodeCredentialMissing)
	}
	if h.flagged && !req.ProviderExited {
		return Reply{}, false, contract.Refuse(contract.CodeCouldNotCheck).
			WithData(map[string]string{"seat": req.Seat, "reason": "provider_exit_unconfirmed"}).
			WithCommand("agent-bus start --seat " + req.Seat + " --provider-exited")
	}
	source, err := h.readSource()
	if err != nil {
		return Reply{}, false, err
	}
	proof, err := platform.ReadOwnerFile(filepath.Join(h.c.local.SeatDir(req.Seat), sourceProofFile))
	if err != nil || string(proof) != sha256Hex(jsonValue(source)) {
		// The hand provider rejoined and rotated its bearer. Nothing committed.
		if err := h.dropCandidate(); err != nil {
			return Reply{}, false, err
		}
		return Reply{}, false, errors.Join(ErrAdoptionRestart, h.close())
	}
	if reply = h.send(ctx, source.Bearer); reply.Code == contract.CodeUnauthenticated {
		// Neither bearer authenticates. The candidate is kept for identity recovery.
		return Reply{}, false, contract.Refuse(contract.CodeCredentialMissing)
	}
	return reply, true, nil
}

// These refusals say that the bus changed nothing, so the candidate can go.
var adoptDefinite = map[contract.Code]bool{
	contract.CodeNotFound: true, contract.CodeStateConflict: true, contract.CodeSessionLive: true, contract.CodeWorkspaceMismatch: true,
	contract.CodeForbidden: true, contract.CodeNotMember: true, contract.CodeRequestInvalid: true, contract.CodeRequestTooLarge: true,
	contract.CodeVersionUnsupported: true, contract.CodeMethodNotAllowed: true, contract.CodeRetryKeyReused: true,
}

// settle acts on a screened reply. Only a verified moved promotes. The
// candidate is dropped only when the source bearer was the proof and the reply
// is a verified unchanged or a definite refusal: a candidate that authenticated
// as the session is never dropped. Anything else keeps it for a rerun.
func (h *adoption) settle(reply Reply, viaSource bool) (AdoptOutcome, Reply, error) {
	var data struct {
		Seat     struct{ ID string }
		Adoption struct{ Session, Credential, Reason, Candidate string }
	}
	verified := reply.Status == "ok" && json.Unmarshal(reply.Data, &data) == nil && data.Seat.ID == h.req.Seat &&
		data.Adoption.Session == h.req.Session && data.Adoption.Candidate == sha256Hex([]byte("agent-bus seat.adopt candidate\x00"+h.digest))
	switch {
	case verified && data.Adoption.Credential == "moved":
		if err := h.promote(); err != nil {
			_ = h.c.record(&h.run.attempt, "pending_reconciliation")
			return AdoptOutcome{}, Reply{}, err
		}
		h.cp.Outcome = &AdoptOutcome{Credential: "moved"}
		return h.finish(reply)
	case verified && viaSource && data.Adoption.Credential == "unchanged":
		h.cp.Outcome = &AdoptOutcome{Credential: "pending", Reason: data.Adoption.Reason}
		return h.finish(reply)
	case viaSource && adoptDefinite[reply.Code]:
		if err := h.dropCandidate(); err != nil {
			return AdoptOutcome{}, Reply{}, err
		}
		if err := h.close(); err != nil {
			return AdoptOutcome{}, Reply{}, err
		}
		return AdoptOutcome{}, reply, nil
	}
	if reply.Status == "ok" {
		// A success that does not name this seat, session and candidate is not trusted.
		reply = localReply(adoptOp, contract.Refuse(contract.CodeResponseInvalid))
	}
	_ = h.c.record(&h.run.attempt, "pending_reconciliation")
	return AdoptOutcome{}, reply, nil
}

// promote moves the candidate to the seat profile's sessions, with the source
// base if the profile has none.
func (h *adoption) promote() error {
	req, ref := h.req, h.run.attempt.Ref
	err := h.profile.withBearersLocked(func(st *bearerStore) (bool, error) {
		p := st.pending(ref)
		if p == nil || p.Kind != "adoption" || sha256Hex([]byte(p.Bearer)) != h.digest {
			return false, contract.Refuse(contract.CodeResponseInvalid)
		}
		if st.Base == nil {
			st.Base = h.run.store.Base
		}
		st.Sessions = append(st.Sessions, sessionEntry{req.Conversation, req.Session, req.Project, req.Role, p.Bearer, req.Seat})
		return st.dropPending(ref), nil
	})
	if err == nil {
		published("promoted")
	}
	return err
}

// finish completes an adoption whose outcome is in the checkpoint. The outcome
// is saved first. A move then deletes this profile's source entry, unless it
// changed since the proof was taken; any other outcome drops the candidate.
// The attempt is settled last, so an interruption reruns into this.
func (h *adoption) finish(reply Reply) (AdoptOutcome, Reply, error) {
	outcome, req := h.cp.Outcome, h.req
	if err := h.save(); err != nil {
		return AdoptOutcome{}, Reply{}, err
	}
	if outcome.Credential != "moved" {
		if err := h.dropCandidate(); err != nil {
			return AdoptOutcome{}, Reply{}, err
		}
	} else if outcome.SourceEntry == "" {
		proof, _ := platform.ReadOwnerFile(filepath.Join(h.c.local.SeatDir(req.Seat), sourceProofFile))
		outcome.SourceEntry = "deleted"
		err := h.c.local.mutateBearers(func(st *bearerStore) (bool, error) {
			entry, found := st.sessionFor(req.Conversation)
			if found && sha256Hex(jsonValue(entry)) != string(proof) {
				// A newer entry of the hand provider. The bus already refuses the moved one.
				outcome.SourceEntry = "kept_changed"
				return false, nil
			}
			return found && st.removeSessionIf(entry), nil
		})
		if err == nil {
			err = h.save()
		}
		if err != nil {
			return AdoptOutcome{}, Reply{}, err
		}
	}
	if err := h.close(); err != nil {
		return AdoptOutcome{}, Reply{}, err
	}
	return *outcome, reply, nil
}

// dropCandidate removes this attempt's pending entry from the seat profile and
// nothing else. A store that this adoption created and that again holds only
// the tuple is removed with its folders, so the profile is absent as before.
func (h *adoption) dropCandidate() error {
	dir, restored := h.profile.configDir, false
	err := h.profile.withBearersLocked(func(st *bearerStore) (bool, error) {
		dropped := st.dropPending(h.run.attempt.Ref)
		restored = h.cp.SeatProfileCreated && st.Operator == nil && st.Base == nil && len(st.Sessions)+len(st.Pending) == 0
		if !restored {
			return dropped, nil
		}
		if err := os.Remove(h.profile.bearerFile()); err != nil && !errors.Is(err, os.ErrNotExist) {
			return false, unsafeLocation("bearer_store")
		}
		return false, nil
	})
	if err == nil && restored {
		// Only empty folders go: anything else in them is not this attempt's.
		for _, path := range []string{h.profile.bearerFile() + ".lock", dir, filepath.Dir(dir), filepath.Dir(filepath.Dir(dir))} {
			_ = os.Remove(path)
		}
	}
	return err
}

// close settles the attempt record and removes its source proof.
func (h *adoption) close() error {
	if err := h.c.local.settle(h.run.attempt.Ref, false); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(h.c.local.SeatDir(h.req.Seat), sourceProofFile))
	return nil
}
