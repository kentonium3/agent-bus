package manager

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Away holds a commitment's clock (FR-015). Source names the absence source
// holding it: "operator" for commitment.pause, "away" for the owner's absence.
type Away struct{ Source, Reason string }

// The bus's own pause while the owner's session is away (D109); fixed reason.
const awaySource, awayReason = "away", "Owner session is away."

type lifecycleRequest struct {
	Commitment  string `json:"commitment"`
	EvidenceRef string `json:"evidence_ref"`
	Reason      string `json:"reason"`
}

func lifecycleShape(members ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Version: true,
		Members: append([]contract.Member{contract.RequiredMember("commitment", commitmentID)}, members...)}
}

func (s *Service) lifecycleOps() []op.Op {
	reason := contract.RequiredMember("reason", statement)
	return []op.Op{
		{Name: "commitment.keep", Method: "POST", Bearers: op.Session, Owner: "manager", Policy: writePolicy, OK: 200,
			Shape: lifecycleShape(contract.RequiredMember("evidence_ref", text(1, 200))), Handle: s.keepCommitment, Replay: s.replayKeep, Project: s.staleWarning},
		{Name: "commitment.withdraw", Method: "POST", Bearers: op.Session | op.Operator, Owner: "manager", Policy: writePolicy, OK: 200,
			Shape: lifecycleShape(reason), Handle: s.withdrawCommitment, Replay: s.replayWithdraw, Project: s.staleWarning},
		{Name: "commitment.pause", Method: "POST", Bearers: op.Operator, Owner: "manager", Policy: writePolicy, OK: 200,
			Shape: lifecycleShape(reason), Handle: s.awayOp(false)},
		{Name: "commitment.resume", Method: "POST", Bearers: op.Operator, Owner: "manager", Policy: writePolicy, OK: 200,
			Shape: lifecycleShape(), Handle: s.awayOp(true)},
	}
}

func loadCommitment(bucket *storage.Bucket, project, id string) (commitmentRecord, error) {
	var r commitmentRecord
	raw, found, err := bucket.Get(commitmentsFamily, []any{project, id})
	if err == nil && !found {
		err = contract.Refuse(contract.CodeNotFound)
	}
	if err == nil {
		err = json.Unmarshal(raw, &r)
	}
	return r, err
}

// findCommitment loads a commitment within a session's project (another
// project's id is not_found), or by its globally unique id when project is
// empty (the operator).
func findCommitment(bucket *storage.Bucket, project, id string) (commitmentRecord, error) {
	if project == "" {
		err := bucket.Scan(commitmentsFamily, nil, func(key []any, _ []byte) error {
			if key[1] == id {
				project = key[0].(string)
			}
			return nil
		})
		if err == nil && project == "" {
			err = contract.Refuse(contract.CodeNotFound)
		}
		if err != nil {
			return commitmentRecord{}, err
		}
	}
	return loadCommitment(bucket, project, id)
}

func (s *Service) viewResult(c *op.Call, code contract.Code, r commitmentRecord, err error) (contract.Result, error) {
	if err != nil {
		return contract.Result{}, err
	}
	view, err := s.commitmentView(c, r)
	return contract.Result{Code: code, Data: map[string]any{"commitment": view}}, err
}

// save writes r ("operator" as the actor for an operator bearer) and returns its
// view with the stamped record metadata.
func (s *Service) save(c *op.Call, r commitmentRecord) (contract.Result, error) {
	err := s.asOperator(c, func() error { return s.owned.In(c.Tx).PutRecord(commitmentsFamily, []any{r.Project, r.ID}, r) })
	if err == nil {
		r, err = findCommitment(s.owned.In(c.Tx), r.Project, r.ID)
	}
	return s.viewResult(c, contract.CodeOK, r, err)
}

// end closes an active commitment from any stage, paused or not; the ladder is
// never evaluated again.
func (s *Service) end(c *op.Call, r commitmentRecord, err error, state string, end commitmentEnd) (contract.Result, error) {
	if err == nil && r.State != "active" {
		err = contract.Refuse(contract.CodeStateConflict)
	}
	if err != nil {
		return contract.Result{}, err
	}
	end.At = contract.FormatTime(c.Now)
	r.State, r.End, r.Pause = state, &end, nil
	result, err := s.save(c, r)
	if err == nil {
		err = s.asOperator(c, func() error {
			return s.endRelatedWaits(c.Tx, r.Project, waitSubject{Commitment: r.ID}, core.WaitAwaited{Kind: "commitment", Ref: r.ID}, state == "kept")
		})
	}
	return result, err
}

// authorizeKeep runs membership, project scope and ownership (the
// caller holds the owner role or sits in the owner seat) for Handle and Replay.
func (s *Service) authorizeKeep(c *op.Call) (lifecycleRequest, commitmentRecord, error) {
	var request lifecycleRequest
	var r commitmentRecord
	project, role, seat, err := s.member(c)
	if err == nil {
		err = json.Unmarshal(c.Body, &request)
	}
	if err == nil {
		r, err = findCommitment(s.owned.In(c.Tx), project, request.Commitment)
	}
	if err == nil && !ownedBy(r, role, seat) {
		err = contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "owner"})
	}
	return request, r, err
}

func (s *Service) keepCommitment(c *op.Call) (contract.Result, error) {
	request, r, err := s.authorizeKeep(c)
	return s.end(c, r, err, "kept", commitmentEnd{By: c.Principal.SessionID, EvidenceRef: request.EvidenceRef})
}

func (s *Service) replayKeep(c *op.Call, saved contract.Result) (contract.Result, error) {
	_, _, err := s.authorizeKeep(c)
	return saved, err
}

// authorizeWithdraw admits the operator, or a member that is the project's
// current lead, for Handle and Replay.
func (s *Service) authorizeWithdraw(c *op.Call) (lifecycleRequest, commitmentRecord, string, error) {
	var request lifecycleRequest
	var r commitmentRecord
	project, by, err := "", operatorActor, json.Unmarshal(c.Body, &request)
	if err == nil && c.Principal.Kind != op.Operator {
		by = c.Principal.SessionID
		project, _, _, err = s.member(c)
		lead := false
		if err == nil {
			lead, err = s.deps.Members.CurrentLead(c.Tx, by, project, c.Now)
		}
		if err == nil && !lead {
			err = contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "lead"})
		}
	}
	if err == nil {
		r, err = findCommitment(s.owned.In(c.Tx), project, request.Commitment)
	}
	return request, r, by, err
}

func (s *Service) withdrawCommitment(c *op.Call) (contract.Result, error) {
	request, r, by, err := s.authorizeWithdraw(c)
	return s.end(c, r, err, "withdrawn", commitmentEnd{By: by, Reason: request.Reason})
}

func (s *Service) replayWithdraw(c *op.Call, saved contract.Result) (contract.Result, error) {
	_, _, _, err := s.authorizeWithdraw(c)
	return saved, err
}

// awayOp is commitment.pause (resume false) or commitment.resume, operator only;
// both write the pause through SetAway alone. The operator takes precedence
// over the away hook: a pause over an away pause takes the operator's source
// and reason, and a resume clears a pause of either source (D109).
func (s *Service) awayOp(resume bool) func(*op.Call) (contract.Result, error) {
	return func(c *op.Call) (contract.Result, error) {
		var request lifecycleRequest
		err := json.Unmarshal(c.Body, &request)
		var r commitmentRecord
		if err == nil {
			r, err = findCommitment(s.owned.In(c.Tx), "", request.Commitment)
		}
		if err == nil && r.State != "active" {
			err = contract.Refuse(contract.CodeStateConflict)
		}
		if err != nil || resume && r.Pause == nil || !resume && r.Pause != nil && r.Pause.Source == operatorActor {
			return s.viewResult(c, contract.CodeUnchanged, r, err)
		}
		var away *Away
		if !resume {
			away = &Away{Source: operatorActor, Reason: request.Reason}
		}
		err = s.asOperator(c, func() error { return s.SetAway(c.Tx, r.Project, r.ID, away, c.Now) })
		if err == nil {
			r, err = findCommitment(s.owned.In(c.Tx), r.Project, r.ID)
		}
		return s.viewResult(c, contract.CodeOK, r, err)
	}
}

// SetAway is the one writer of a commitment's pause (FR-015); keep and
// withdraw clear it as a terminal exception. A wait's hold is derived from the
// open waits and never written to pause (R-01). A non-nil away holds the clock,
// from the current spell's start when open waits already hold (post-plan fold
// 1). nil resumes: the clock restarts at at and the ladder returns to none,
// keeping the episode count, unless an open wait still holds; then only the
// pause is cleared (R-01). It never touches work.
func (s *Service) SetAway(tx *storage.Tx, project, id string, away *Away, at time.Time) error {
	bucket := s.owned.In(tx)
	r, err := loadCommitment(bucket, project, id)
	if err == nil && r.State != "active" {
		err = contract.Refuse(contract.CodeStateConflict)
	}
	var open []waitRecord
	if err == nil {
		open, err = s.holds(tx, project, id)
	}
	if err != nil {
		return err
	}
	spell, spellStart := holdOf(r, open) // An operator's takeover of an away pause keeps the spell's start.
	if r.Pause = nil; away != nil {
		if !spell {
			spellStart = contract.FormatTime(at)
		}
		r.Pause = &commitmentPause{Source: away.Source, Reason: away.Reason, Since: spellStart}
	} else if held, _ := holdOf(r, open); !held {
		r.Ladder = commitmentLadder{Stage: "none", Episode: r.Ladder.Episode, ClockStart: contract.FormatTime(at)}
	}
	return bucket.PutRecord(commitmentsFamily, []any{project, id}, r)
}

// SessionAway pauses, from away_since, each unpaused active commitment the
// session owns: by its seat, or by its role when no other session holds the
// role live (FR-008). A commitment whose clock restarted at or after the lapse
// (an operator resume before a late sweep) is already past it and stays
// unpaused. With SessionBack it implements membership.AwayHook.
func (s *Service) SessionAway(tx *storage.Tx, view core.SessionView, _ uint64, at time.Time) error {
	return s.awayPauses(tx, view, at, storage.Change{By: "rule", Name: core.RuleSessionLease}, &Away{Source: awaySource, Reason: awayReason})
}

// SessionBack clears, at every exit from away, the away pauses of the
// commitments the session owns. An operator pause is never touched, and only
// a cleared pause restarts a ladder. The clear keeps its cause: away_hold when
// the session is gone (the hold's end or a confirmed stop), otherwise the
// transaction's change, with any actor that is not a session recorded as
// "operator", never a credential id.
func (s *Service) SessionBack(tx *storage.Tx, view core.SessionView, at time.Time) error {
	change := tx.CurrentChange()
	if actor := operatorActor; view.State == "gone" {
		change = storage.Change{By: "rule", Name: core.RuleAwayHold}
	} else if change.Actor != nil && !strings.HasPrefix(*change.Actor, "s-") {
		change.Actor = &actor
	}
	return s.awayPauses(tx, view, at, change, nil)
}

func (s *Service) awayPauses(tx *storage.Tx, view core.SessionView, at time.Time, change storage.Change, away *Away) error {
	owned, err := activeCommitments(s.owned.In(tx), view.Project, func(r commitmentRecord) bool {
		owns := view.Seat != nil && r.Owner.Seat == *view.Seat || r.Owner.Role != "" && r.Owner.Role == view.Role
		if away == nil {
			return owns && r.Pause != nil && r.Pause.Source == awaySource
		}
		return owns && r.Pause == nil && r.Ladder.ClockStart < contract.FormatTime(at)
	})
	previous := tx.CurrentChange()
	defer tx.Change(previous)
	tx.Change(change)
	for _, r := range owned {
		covered := false
		if err == nil && away != nil && r.Owner.Role != "" {
			_, covered, _, err = s.deps.Members.OwnerSession(tx, view.Project, r.Owner.Role, "", at)
		}
		if err == nil && !covered {
			err = s.SetAway(tx, view.Project, r.ID, away, at)
		}
	}
	return err
}

// commitmentAction is one operation the caller may run on a commitment now.
// Command omits each flag in Needs, whose value only the caller can supply, so
// running it unchanged fails the CLI's required-flag check and sends nothing.
type commitmentAction struct {
	Operation string   `json:"operation"`
	Command   string   `json:"command"`
	Needs     []string `json:"needs,omitempty"`
}

// actions lists what this caller may run on r now, with each exact command
// (FR-016). The ops' own authorizers and bearer kinds decide; nothing here
// restates their rules.
func (s *Service) actions(c *op.Call, r commitmentRecord) ([]commitmentAction, error) {
	if r.State != "active" {
		return nil, nil
	}
	probe := *c
	body, err := json.Marshal(lifecycleRequest{Commitment: r.ID})
	if probe.Body = body; err != nil {
		return nil, err
	}
	var actions []commitmentAction
	add := func(name, command string, err error, needs ...string) error {
		if _, refused := errors.AsType[*contract.Refusal](err); refused {
			return nil
		}
		if err == nil {
			actions = append(actions, commitmentAction{"commitment." + name, "agent-bus commitment " + name + command, needs})
		}
		return err
	}
	target := " --commitment " + r.ID
	if c.Principal.Kind == op.Operator {
		_, _, _, err = s.authorizeWithdraw(&probe)
		// An away pause (D109) admits both: pause takes it over, resume clears it.
		if err = add("withdraw", target, err, "--reason"); err == nil && (r.Pause == nil || r.Pause.Source != operatorActor) {
			err = add("pause", target, nil, "--reason")
		}
		if err == nil && r.Pause != nil {
			err = add("resume", target, nil)
		}
		return actions, err
	}
	caller, _, err := s.deps.Members.Session(c.Tx, c.Principal.SessionID)
	if err != nil {
		return nil, err
	}
	target = " --conversation " + caller.ConversationRef + target
	_, _, err = s.authorizeKeep(&probe)
	if err = add("keep", target, err, "--evidence-ref"); err == nil {
		_, _, _, err = s.authorizeWithdraw(&probe)
		err = add("withdraw", target, err, "--reason")
	}
	return actions, err
}
