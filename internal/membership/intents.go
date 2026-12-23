package membership

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	intentAvailable = "available"
	intentWorkspace = "choosing_workspace"
	intentApproval  = "awaiting_approval"
	intentAck       = "awaiting_acknowledgement"
	intentJoined    = "joined"
)

func (s *Service) CreateAgent(tx *storage.Tx, spec core.AgentSpec) (string, error) {
	id, err := contract.NewID('a')
	if err != nil {
		return "", err
	}
	record := agentRecord{
		RecordMeta: storage.RecordMeta{ID: id},
		Machine:    spec.Machine, Provider: spec.Provider, Model: spec.Model, Base: spec.BaseID,
		CapabilitiesDeclared: append([]string{}, spec.CapabilitiesDeclared...),
	}
	if err := s.owned.In(tx).PutRecord("agents", []any{id}, &record); err != nil {
		return "", err
	}
	return id, nil
}

func (r intentRecord) view() core.IntentView {
	return core.IntentView{ID: r.ID, State: r.State, Scope: r.Scope, Deadline: r.Deadline, LaunchID: r.LaunchID}
}

func (r intentRecord) pending() bool {
	return r.State == intentAvailable || r.State == intentOffered || r.State == intentWorkspace || r.State == intentApproval || r.State == intentAck
}

func (r intentRecord) inConversation(agent, conversation string) bool {
	return r.Principal.Agent == agent && r.ConversationRef == conversation
}

func (r intentRecord) inProject(project string) bool {
	return r.Scope != nil && r.Scope.Project == project
}

func (s *Service) loadIntent(tx *storage.Tx, id string) (intentRecord, bool, error) {
	return loadMembershipRecord[intentRecord](s, tx, "join_intents", id)
}

func (s *Service) saveIntent(tx *storage.Tx, r *intentRecord) error {
	return s.owned.In(tx).PutRecord("join_intents", []any{r.ID}, r)
}

func (s *Service) conversationIntents(tx *storage.Tx, agent, conversation string) ([]intentRecord, error) {
	var intents []intentRecord
	err := scanIntents(s.owned.In(tx), func(r intentRecord) error {
		if r.inConversation(agent, conversation) {
			intents = append(intents, r)
		}
		return nil
	})
	return intents, err
}

var errDamagedIntent = errors.New("damaged join intent record")

func scanIntents(bucket *storage.Bucket, visit func(intentRecord) error) error {
	return bucket.Scan("join_intents", nil, func(key []any, raw []byte) error {
		var r intentRecord
		if err := json.Unmarshal(raw, &r); err != nil {
			return errors.Join(errDamagedIntent, err)
		}
		if key[0] != r.ID {
			return fmt.Errorf("%w: key does not match record ID", errDamagedIntent)
		}
		return visit(r)
	})
}

func newestIntent(intents []intentRecord) intentRecord {
	var newest intentRecord
	for _, r := range intents {
		if r.CreatedAt > newest.CreatedAt || r.CreatedAt == newest.CreatedAt &&
			(r.pending() && !newest.pending() || r.pending() == newest.pending() &&
				(r.State != "superseded" && newest.State == "superseded" || (r.State == "superseded") == (newest.State == "superseded") && r.ID > newest.ID)) {
			newest = r
		}
	}
	return newest
}

func (s *Service) newIntent(c *op.Call, body joinBody) (intentRecord, error) {
	id, err := contract.NewID('j')
	if err != nil {
		return intentRecord{}, err
	}
	base := c.Principal.CredentialID
	if c.Principal.Kind == op.Session {
		agent, ok, err := loadMembershipRecord[agentRecord](s, c.Tx, "agents", c.Principal.AgentID)
		if err != nil {
			return intentRecord{}, err
		}
		if !ok {
			return intentRecord{}, fmt.Errorf("intent agent %q missing", c.Principal.AgentID)
		}
		base = agent.Base
	}
	var launchID *string
	if body.LaunchID != "" {
		launchID = &body.LaunchID
	}
	return intentRecord{
		LaunchID:        launchID,
		RecordMeta:      storage.RecordMeta{ID: id},
		Principal:       intentPrincipal{Agent: c.Principal.AgentID, Base: base},
		ConversationRef: body.ConversationRef, Hat: s.deps.Hat, Origin: s.deps.Origin,
		BearerSHA256: body.BearerSHA256,
	}, nil
}

// createIntent saves a new intent with its deadline. The time allowed comes
// from the admin settings: the scope's project, or the defaults for an intent
// with no scope yet.
func (s *Service) createIntent(c *op.Call, r *intentRecord, _ core.PolicyView) error {
	project := ""
	if r.Scope != nil {
		project = r.Scope.Project
	}
	expiry, _, err := s.deps.Policies.Expiry(c.Tx, project)
	if err != nil {
		return err
	}
	deadline := c.Now.Add(time.Duration(expiry.JoinIntentSeconds) * time.Second)
	r.Deadline = contract.FormatTime(deadline)
	if err := s.saveIntent(c.Tx, r); err != nil {
		return err
	}
	if r.pending() {
		return s.replaceDeadline(c.Tx, core.RuleIntentDeadline, r.ID, nil, &deadline)
	}
	return nil
}

func (s *Service) closeIntent(tx *storage.Tx, r *intentRecord, state string) error {
	deadline, err := contract.ParseTime(r.Deadline)
	if err != nil {
		return err
	}
	r.State = state
	if err := s.saveIntent(tx, r); err != nil {
		return err
	}
	return s.replaceDeadline(tx, core.RuleIntentDeadline, r.ID, &deadline, nil)
}

func (s *Service) supersedeIntents(tx *storage.Tx, intents []intentRecord) error {
	for _, r := range intents {
		if r.pending() {
			if err := s.closeIntent(tx, &r, "superseded"); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) applyIntentDeadline(tx *storage.Tx, due core.Due) error {
	r, ok, err := s.loadIntent(tx, due.Subject)
	if err != nil {
		return err
	}
	defer ruleChange(tx, core.RuleIntentDeadline)()
	if ok && r.pending() && r.Deadline == contract.FormatTime(due.Deadline) {
		return s.closeIntent(tx, &r, "expired")
	}
	return s.replaceDeadline(tx, core.RuleIntentDeadline, due.Subject, &due.Deadline, nil)
}

func (s *Service) ConversationOfIntent(tx *storage.Tx, intentID string) (string, string, bool, error) {
	r, ok, err := s.loadIntent(tx, intentID)
	return r.Principal.Agent, r.ConversationRef, ok, err
}

func (s *Service) Intent(tx *storage.Tx, project, intentID string) (core.IntentView, bool, error) {
	r, ok, err := s.loadIntent(tx, intentID)
	if err != nil || !ok || !r.inProject(project) {
		return core.IntentView{}, false, err
	}
	return r.approvalView(), true, nil
}

func (r intentRecord) approvalView() core.IntentView {
	view := r.view()
	if r.Approval != nil && (r.Session == nil || r.LaunchID != nil) {
		return view.WithApprovalReference(*r.Approval)
	}
	return view
}

// requiredApproval returns the verified grant for an approval-required join or seat revival.
func (s *Service) requiredApproval(tx *storage.Tx, r intentRecord, policy core.PolicyView) (string, bool, error) {
	if !policy.Role.NeedsApproval || r.Session != nil && r.LaunchID == nil {
		return "", false, nil
	}
	if r.Approval == nil {
		return "", true, nil
	}
	policies, ok := s.deps.Policies.(interface {
		ReferencedApproval(*storage.Tx, core.IntentView) (core.ApprovalView, bool, error)
	})
	if !ok {
		return "", false, fmt.Errorf("membership approval lookup is not wired")
	}
	intent := r.approvalView()
	approval, ok, err := policies.ReferencedApproval(tx, intent)
	if err != nil {
		return "", false, err
	}
	if ok && intent.MatchesApproval(approval) {
		return approval.ID, false, nil
	}
	return "", true, nil
}

func (r *intentRecord) waitForApproval() {
	r.State, r.PresentedDigest, r.Choices = intentApproval, nil, approvalChoices(*r)
}

func (s *Service) ApproveIntent(tx *storage.Tx, project, intentID, approvalID string) (core.IntentView, error) {
	r, ok, err := s.loadIntent(tx, intentID)
	if err != nil {
		return core.IntentView{}, err
	}
	if !ok || !r.inProject(project) {
		return core.IntentView{}, contract.Refuse(contract.CodeNotFound)
	}
	if r.Session != nil && r.LaunchID == nil || r.State != intentApproval && (r.State != intentAck || !r.workspaceMapped() && r.LaunchID == nil) {
		return core.IntentView{}, contract.Refuse(contract.CodeStateConflict)
	}
	policy, err := s.intentPolicy(tx, r)
	if err != nil {
		return core.IntentView{}, err
	}
	if err := r.present(policy); err != nil {
		return core.IntentView{}, err
	}
	r.Approval = &approvalID
	if err := s.saveIntent(tx, &r); err != nil {
		return core.IntentView{}, err
	}
	return r.view(), nil
}

func (r *intentRecord) present(policy core.PolicyView) error {
	digest := policy.Digest
	if digest == "" {
		return fmt.Errorf("role %q lacks an effective digest", r.Scope.Role)
	}
	r.State, r.PresentedDigest = intentAck, &digest
	r.Choices = acknowledgementChoices(*r)
	return nil
}

func (s *Service) intentPolicy(tx *storage.Tx, r intentRecord) (core.PolicyView, error) {
	if s.deps.Effective == nil {
		return core.PolicyView{}, fmt.Errorf("membership effective policy is not wired")
	}
	policy, ok, err := s.deps.Effective.EffectivePolicy(tx, r.Scope.Project, r.Scope.Role, r.Principal.Base, tx.Now())
	if err == nil && !ok {
		err = contract.Refuse(contract.CodeStateConflict)
	}
	return policy, err
}

// WorkspaceIntent gives governance the authenticated mapping key for a workspace choice.
func (s *Service) WorkspaceIntent(tx *storage.Tx, project, intentID string) (base, reference string, ok bool, err error) {
	r, ok, err := s.loadIntent(tx, intentID)
	if err != nil || !ok || !r.inProject(project) {
		return "", "", false, err
	}
	if r.State != intentWorkspace || r.Workspace == nil {
		return "", "", false, contract.Refuse(contract.CodeStateConflict)
	}
	return r.Principal.Base, r.Workspace.Reference, true, nil
}

func (s *Service) ApproveWorkspace(tx *storage.Tx, intentID, mappingID string, _ time.Time) (core.IntentView, error) {
	r, ok, err := s.loadIntent(tx, intentID)
	if err != nil {
		return core.IntentView{}, err
	}
	if !ok {
		return core.IntentView{}, contract.Refuse(contract.CodeNotFound)
	}
	if r.State != intentWorkspace || r.Workspace == nil || mappingID == "" {
		return core.IntentView{}, contract.Refuse(contract.CodeStateConflict)
	}
	policy, err := s.intentPolicy(tx, r)
	if err != nil {
		return core.IntentView{}, err
	}
	r.Workspace.MappingID = &mappingID
	if err := s.afterWorkspace(tx, &r, policy); err != nil {
		return core.IntentView{}, err
	}
	if err := s.saveIntent(tx, &r); err != nil {
		return core.IntentView{}, err
	}
	return r.view(), nil
}

// changedDigestCommand is the next command of a pending join whose digest is
// not the presented one (FR-020): the join read that shows the replacement.
// A launched conversation reads its join with its launch proof, which no
// command carries, so its refusal names the seat's status.
func changedDigestCommand(r intentRecord, seat seatRecord) string {
	if r.LaunchID != nil {
		return "agent-bus seat status --seat " + seat.ID
	}
	return *readPolicyChoice(r).Command
}

// hostedReRead reports a redeemed launch reading its own pending intent again
// (FR-020). joinLaunch has compared the proof that the redemption returned,
// checked that the named intent is the conversation's pending one for this
// launch with the same bearer and base, and, for a resume, that the caller is
// the session being resumed. A proof alone never stands in for the handle.
func hostedReRead(launch *seatLaunch, body joinBody) bool {
	return body.FromIntent != "" && hostedAttachOpened != nil && hostedAttachOpened(launch)
}
