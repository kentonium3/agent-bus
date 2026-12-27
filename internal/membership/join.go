package membership

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var intentIDShape = contract.PatternedString(`^j-[0-9a-z]{26}$`)

type joinBody struct {
	ConversationRef     string `json:"conversation_ref"`
	BearerSHA256        string `json:"bearer_sha256"`
	Project             string `json:"project"`
	Role                string `json:"role"`
	LaunchProof         string `json:"launch_proof"`
	LaunchID            string `json:"launch_id"`
	AttachHandle        string `json:"attach_handle"`
	ThreadID            string `json:"thread_id"`
	FromIntent          string `json:"from_intent"`
	Choice              string `json:"choice"`
	WorkspaceRef        string `json:"workspace_ref"`
	ChannelConfirmation string `json:"channel_confirmation"`
}

func IsLaunchChannelConfirmation(raw json.RawMessage) bool {
	var body joinBody
	return json.Unmarshal(raw, &body) == nil && body.ChannelConfirmation != ""
}

func joinPolicy(json.RawMessage, op.Principal) op.Policy {
	return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}
}

// boundJoinBody decodes a join. A session bearer is the continuity proof for
// its own session only: the join must name that session's conversation, and
// the resume decision, taken again here at redemption, must let the session
// come back. The session is returned as it stands at now. An omitted project
// and role are taken from it; a launch join keeps its own scope rule.
func (s *Service) boundJoinBody(c *op.Call) (joinBody, sessionRecord, error) {
	var body joinBody
	var none sessionRecord
	if err := json.Unmarshal(c.Body, &body); err != nil || c.Principal.Kind != op.Session {
		return body, none, err
	}
	r, ok, err := s.loadSession(c.Tx, c.Principal.SessionID)
	if err != nil {
		return body, none, err
	}
	if !ok || r.Agent != c.Principal.AgentID || r.ConversationRef != body.ConversationRef {
		return body, none, contract.Refuse(contract.CodeStateConflict)
	}
	if c.Tx.Writable() {
		_, err = s.advance(c.Tx, &r, c.Now)
	} else {
		_, err = s.effective(c.Tx, &r, c.Now)
	}
	if err != nil {
		return body, none, err
	}
	if r.live() {
		return body, none, contract.Refuse(contract.CodeStateConflict)
	}
	if refusal, err := s.resumeDecision(c.Tx, r, c.Now); err != nil {
		return body, none, err
	} else if refusal != nil {
		return body, none, refusal
	}
	if body.LaunchID == "" {
		if body.Project == "" {
			body.Project = r.Project
		}
		if body.Role == "" {
			body.Role = r.Role
		}
		if r.Project != body.Project || r.Role != body.Role {
			return body, none, contract.Refuse(contract.CodeStateConflict)
		}
	}
	return body, r, nil
}

func (s *Service) joinRetryScope(c *op.Call) ([]any, error) {
	if IsLaunchChannelConfirmation(c.Body) {
		if c.Principal.Kind != op.Session {
			return nil, seatForbidden("session")
		}
		return []any{"session", c.Principal.SessionID}, nil
	}
	body, _, err := s.boundJoinBody(c)
	if err != nil {
		return nil, err
	}
	return []any{"base", c.Principal.AgentID, body.ConversationRef}, nil
}

var configureHostedAttach func(*Service, *op.Op)

func (s *Service) joinOps() []op.Op {
	join := op.Op{Name: "session.join", Method: "POST", Bearers: op.Base | op.Session, Owner: "membership",
		OK: 200, Shape: joinShape, Policy: joinPolicy, Scope: s.joinRetryScope, Handle: s.join, Warnings: joinWarnings,
		Project: s.projectLaunchChallenge, Replay: s.replayCurrentExpiry}
	if configureHostedAttach != nil {
		configureHostedAttach(s, &join)
	}
	return []op.Op{
		join,
		{Name: "governance.acknowledge", Method: "POST", Bearers: op.Base | op.Session, Owner: "membership",
			OK: 200, Shape: acknowledgeShape, Policy: sessionWritePolicy, Scope: s.acknowledgeRetryScope, Handle: s.acknowledge, Replay: s.replayAcknowledge, Warnings: acknowledgementWarnings},
	}
}

func (s *Service) replayAcknowledge(c *op.Call, saved contract.Result) (contract.Result, error) {
	if c.Principal.Kind != op.Session {
		return saved, nil
	}
	var body acknowledgeBody
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	id, program := strings.CutPrefix(body.Scope, "program:")
	if !program {
		return saved, nil
	}
	r, ok, err := s.loadSession(c.Tx, c.Principal.SessionID)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok {
		return contract.Result{}, contract.Refuse(contract.CodeForbidden)
	}
	if _, err := s.programForAcknowledgement(c.Tx, id, r); err != nil {
		return contract.Result{}, err
	}
	return saved, nil
}

func (s *Service) checkJoinHash(tx *storage.Tx, hash string) error {
	taken, err := s.deps.Credentials.HashTaken(tx, hash)
	if err != nil {
		return err
	}
	if taken {
		return contract.Refuse(contract.CodeStateConflict)
	}
	return scanIntents(s.owned.In(tx), func(r intentRecord) error {
		if r.State == "cancelled" && r.LastChange.Name == ruleRestore && r.BearerSHA256 == hash {
			return contract.Refuse(contract.CodeStateConflict)
		}
		return nil
	})
}

func (s *Service) join(c *op.Call) (contract.Result, error) {
	if IsLaunchChannelConfirmation(c.Body) {
		return s.confirmLaunchChannel(c)
	}
	body, session, err := s.boundJoinBody(c)
	if err != nil {
		return contract.Result{}, err
	}
	if body.LaunchID != "" {
		return s.joinLaunch(c, body)
	}
	if _, launch, err := s.unboundLaunch(c.Tx, "", body.ConversationRef); err != nil || launch != nil {
		if err == nil {
			err = contract.Refuse(contract.CodeStateConflict)
		}
		return contract.Result{}, err
	}
	if err := s.checkJoinHash(c.Tx, body.BearerSHA256); err != nil {
		return contract.Result{}, err
	}
	agent := c.Principal.AgentID
	intents, err := s.conversationIntents(c.Tx, agent, body.ConversationRef)
	if err != nil {
		return contract.Result{}, err
	}
	for _, r := range intents {
		if r.State == "cancelled" && r.BearerSHA256 == body.BearerSHA256 &&
			(c.Principal.Kind == op.Session || r.Principal.Base == c.Principal.CredentialID) {
			return contract.Result{}, cancelledJoin(r)
		}
	}
	var answer intentRecord
	if body.FromIntent != "" {
		if c.Principal.Kind == op.Base {
			for _, r := range intents {
				if r.ID == body.FromIntent && r.Principal.Base != c.Principal.CredentialID {
					return contract.Result{}, contract.Refuse(contract.CodeNotFound)
				}
			}
			if body.Choice == "" {
				newest := newestIntent(intents)
				if newest.ID == body.FromIntent && newest.Principal.Base == c.Principal.CredentialID &&
					newest.Session == nil && newest.BearerSHA256 == body.BearerSHA256 &&
					(newest.State == intentAck || newest.State == intentApproval) {
					if body.WorkspaceRef != "" && newest.Workspace != nil && newest.Workspace.Reference != body.WorkspaceRef {
						return contract.Result{}, s.staleAnswer(c.Tx, contract.CodeStateConflict, newest)
					}
					return s.pendingJoinResult(c, newest)
				}
			}
		}
		if err := s.checkMenuAnswer(c.Tx, intents, body); err != nil {
			return contract.Result{}, err
		}
		answer = newestIntent(intents)
		if answer.State == intentOffered && body.Choice == "decline_offer" {
			return s.answerOffer(c, answer, body)
		}
		if answer.State == intentOffered || answer.State == intentWorkspace {
			body.Project, body.Role = answer.Scope.Project, answer.Scope.Role
		}
	}
	scope := core.IntentScope{Project: body.Project, Role: body.Role}
	// Conversation ownership spans every project and role (D109). Only a
	// fresh join names its destination scope; a continuity join never does.
	fresh := &scope
	if session.ID != "" {
		fresh = nil
	}
	if held, err := s.conversationHeld(c.Tx, agent, body.ConversationRef, session.ID, fresh, c.Now); err != nil {
		return contract.Result{}, err
	} else if held != nil {
		return contract.Result{}, held
	}
	if session.ID != "" {
		// Continuity: the candidate is the authenticated session itself.
		return s.rejoin(c, body, &session, intents)
	}
	if answer.State == intentOffered {
		return s.answerOffer(c, answer, body)
	}
	for _, r := range intents {
		if c.Principal.Kind == op.Base && r.Principal.Base != c.Principal.CredentialID {
			continue
		}
		if r.pending() && (body.Project == "" && (r.Scope == nil || r.State == intentOffered || r.BearerSHA256 == body.BearerSHA256) ||
			r.Scope != nil && *r.Scope == scope) {
			if r.BearerSHA256 != body.BearerSHA256 {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict).
					WithData(map[string]any{"intent": r.view()})
			}
			if body.WorkspaceRef != "" {
				if r.State == intentWorkspace {
					if r.Workspace != nil && r.Workspace.Reference != "" && r.Workspace.Reference != body.WorkspaceRef {
						return s.newJoin(c, body, intents)
					}
					return s.chooseWorkspace(c, r, body.WorkspaceRef)
				}
				if r.Workspace != nil && r.Workspace.Reference != body.WorkspaceRef {
					return contract.Result{}, s.staleAnswer(c.Tx, contract.CodeStateConflict, r)
				}
				if r.State == intentAvailable && r.Scope == nil && r.Workspace == nil {
					r.Workspace = &intentWorkspaceRecord{Reference: body.WorkspaceRef}
					if err := s.saveIntent(c.Tx, &r); err != nil {
						return contract.Result{}, err
					}
				}
			}
			return s.pendingJoinResult(c, r)
		}
	}
	return s.newJoin(c, body, intents)
}

func cancelledJoin(r intentRecord) *contract.Refusal {
	return contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"intent": r.view()}).
		WithCommand("agent-bus session join --conversation " + r.ConversationRef)
}

func (s *Service) checkMenuAnswer(tx *storage.Tx, intents []intentRecord, body joinBody) error {
	id := body.FromIntent
	for _, r := range intents {
		if r.ID == id {
			newest := newestIntent(intents)
			if newest.ID != id {
				if body.Choice != "" {
					return s.staleAnswer(tx, contract.CodeStateConflict, newest)
				}
				return s.staleAnswer(tx, contract.CodeChoiceRequired, newest)
			}
			switch {
			case newest.State == intentAvailable && body.Choice == "":
				return nil
			case newest.State == intentOffered && (body.Choice == "accept_offer" || body.Choice == "decline_offer"),
				newest.State == intentWorkspace && body.Choice == "use_approved_clone":
				// An offer answer must name the offered project and role
				// (K-16); one that names none could accept any later offer.
				if body.Project == "" && newest.State == intentWorkspace || *newest.Scope == (core.IntentScope{Project: body.Project, Role: body.Role}) {
					return nil
				}
				return s.staleAnswer(tx, contract.CodeStateConflict, newest)
			}
			return s.staleAnswer(tx, contract.CodeChoiceRequired, newest)
		}
	}
	if body.Choice != "" {
		return s.staleAnswer(tx, contract.CodeStateConflict, newestIntent(intents))
	}
	return contract.Refuse(contract.CodeNotFound)
}

func (s *Service) newJoin(c *op.Call, body joinBody, intents []intentRecord) (contract.Result, error) {
	r, err := s.newIntent(c, body)
	if err != nil {
		return contract.Result{}, err
	}
	open := r.LaunchID != nil
	if !open {
		open, err = s.joinRoleOpen(c.Tx, body)
		if err != nil {
			return contract.Result{}, err
		}
	}
	var policy core.PolicyView
	var full []fullRole
	if open {
		r.Scope = &core.IntentScope{Project: body.Project, Role: body.Role}
		if r.LaunchID == nil {
			// A launch keeps its configured seat id. Any other join is named
			// at its mint, so a name that cannot fit is refused here (D135),
			// unless an operator's seat only records the conversation: that
			// join gets no name. The mint decides again.
			if recorded, owns := s.operatorSeatOwns(c.Tx, r.ConversationRef); owns != nil || !recorded {
				if _, _, _, err := s.nextAgentName(c.Tx, r.Principal.Agent, body.Project, body.Role); err != nil {
					return contract.Result{}, err
				}
			}
		}
		policy, err = s.intentPolicy(c.Tx, r)
		if err != nil {
			return contract.Result{}, err
		}
		if r.LaunchID != nil {
			if err = s.seatGrant(c, &r, policy); err == nil {
				err = s.afterWorkspace(c.Tx, &r, policy)
			}
		} else {
			reference := body.WorkspaceRef
			menu := newestIntent(intents)
			if reference == "" && menu.State == intentAvailable && menu.Scope == nil &&
				menu.Principal.Base == r.Principal.Base && menu.Workspace != nil {
				reference = menu.Workspace.Reference
			}
			err = s.prepareScopedIntent(c.Tx, &r, policy, reference)
		}
		if err != nil {
			return contract.Result{}, err
		}
	} else {
		r.State = intentAvailable
		if body.WorkspaceRef != "" {
			r.Workspace = &intentWorkspaceRecord{Reference: body.WorkspaceRef}
		}
		r.Choices, full, err = s.joinMenu(c.Tx, r)
		if err != nil {
			return contract.Result{}, err
		}
	}
	if err := s.supersedeIntents(c.Tx, intents); err != nil {
		return contract.Result{}, err
	}
	if err := s.createIntent(c, &r, policy); err != nil {
		return contract.Result{}, err
	}
	if !open {
		return menuResult(c, r, full), nil
	}
	return joinResult(c, r, presentedPolicy(r, policy), nil), nil
}

// joinRoleOpen reports whether the menu offers the role (joinMenu's rule). The
// admission itself is compared when the join is acknowledged.
func (s *Service) joinRoleOpen(tx *storage.Tx, body joinBody) (bool, error) {
	if body.Project == "" {
		return false, nil
	}
	room, err := s.roleOccupancy(tx, core.IntentScope{Project: body.Project, Role: body.Role}, "", tx.Now())
	return room.open(), err
}

func (s *Service) pendingJoinResult(c *op.Call, r intentRecord) (contract.Result, error) {
	if r.State == intentAvailable {
		// Computed for this reply only; the read saves nothing.
		choices, full, err := s.joinMenu(c.Tx, r)
		if err != nil {
			return contract.Result{}, err
		}
		r.Choices = choices
		return menuResult(c, r, full), nil
	}
	if r.State != intentApproval && r.State != intentAck {
		if r.State == intentOffered {
			r.Choices = offerChoices(r)
		}
		return joinResult(c, r, nil, nil), nil
	}
	policy, err := s.intentPolicy(c.Tx, r)
	if err != nil {
		return contract.Result{}, err
	}
	if r.State == intentApproval {
		if policy.Role.NeedsApproval || r.LaunchID == nil && (r.Session != nil || !r.workspaceMapped()) {
			r.Choices = approvalChoices(r)
			return joinResult(c, r, nil, nil), nil
		}
	} else if r.workspaceMapped() || r.LaunchID != nil {
		// Recheck the grant even when the digest is unchanged.
		_, needsApproval, err := s.requiredApproval(c.Tx, r, policy)
		if err != nil {
			return contract.Result{}, err
		}
		if needsApproval {
			r.waitForApproval()
			if err := s.saveIntent(c.Tx, &r); err != nil {
				return contract.Result{}, err
			}
			return joinResult(c, r, nil, nil), nil
		}
	}
	if r.State == intentApproval || r.PresentedDigest == nil || policy.Digest != *r.PresentedDigest {
		if err := r.present(policy); err != nil {
			return contract.Result{}, err
		}
		if err := s.saveIntent(c.Tx, &r); err != nil {
			return contract.Result{}, err
		}
	}
	return joinResult(c, r, presentedPolicy(r, policy), nil), nil
}

func presentedPolicy(r intentRecord, policy core.PolicyView) any {
	if r.State != intentAck {
		return nil
	}
	role := policy.Role
	if role.Grants == nil {
		role.Grants = []string{}
	}
	presented := map[string]any{"schema_version": 1, "project": r.Scope.Project, "role": role, "expiry": policy.Expiry}
	// Repo pointers ride beside the role, outside the presented digest (AD-11).
	if len(policy.Repos) != 0 {
		presented["repos"] = policy.Repos
	}
	return map[string]any{"digest": r.PresentedDigest, "policy": presented}
}

type joinData struct {
	Intent             core.IntentView   `json:"intent"`
	Choices            []intentChoice    `json:"choices"`
	FullRoles          []fullRole        `json:"full_roles,omitzero"`
	Policy             any               `json:"policy"`
	Session            *core.SessionView `json:"session"`
	ReadinessChallenge string            `json:"readiness_challenge,omitempty"`
	Expiry             *core.Expiry      `json:"expiry,omitempty"`
}

func joinResult(c *op.Call, r intentRecord, policy any, session *core.SessionView) contract.Result {
	data := joinData{Intent: r.view(), Choices: r.Choices, Policy: policy, Session: session}
	return contract.Result{Code: contract.CodeOK, Data: data, Warnings: joinWarnings(c.Body, data)}
}

// menuResult answers with a menu that was computed in this transaction.
func menuResult(c *op.Call, r intentRecord, full []fullRole) contract.Result {
	data := joinData{Intent: r.view(), Choices: r.Choices, FullRoles: full}
	return contract.Result{Code: contract.CodeOK, Data: data, Warnings: joinWarnings(c.Body, data)}
}

// joinedResult answers a join that returns a live session. It carries the
// project's current expiry, so a rejoined client refreshes its timers without
// an acknowledgement (D103).
func (s *Service) joinedResult(c *op.Call, r intentRecord, view core.SessionView) (contract.Result, error) {
	expiry, err := s.currentExpiry(c.Tx, view.Project)
	result := joinResult(c, r, nil, &view)
	data := result.Data.(joinData)
	data.Expiry = expiry
	result.Data = data
	return result, err
}

func joinWarnings(raw json.RawMessage, saved any) []contract.Warning {
	var body joinBody
	// An offer answer names the offer's scope, not a scope the caller asked for.
	if json.Unmarshal(raw, &body) != nil || body.Project == "" || body.Role == "" || body.Choice == "accept_offer" || body.Choice == "decline_offer" {
		return nil
	}
	data, ok := saved.(joinData)
	if !ok {
		encoded, err := json.Marshal(saved)
		if err != nil || json.Unmarshal(encoded, &data) != nil {
			return nil
		}
	}
	if data.Intent.ID != "" && data.Intent.Scope == nil {
		return []contract.Warning{{Code: contract.WarnScopeNotFound}}
	}
	return nil
}

func (s *Service) rejoin(c *op.Call, body joinBody, session *sessionRecord, intents []intentRecord) (contract.Result, error) {
	var retainedSeat seatRecord
	if body.LaunchID == "" {
		var err error
		retainedSeat, err = s.retainedLaunchSeat(c.Tx, *session)
		if err != nil {
			return contract.Result{}, err
		}
	}
	// A continuity join takes an away session before its hold ends, a gone one,
	// or one the rule retired that may still resume (resumeDecision).
	away, gone := session.State == "away", session.State == "gone"
	var retirement time.Time
	if gone {
		var err error
		if retirement, err = retirementDeadline(session); err != nil {
			return contract.Result{}, err
		}
	}
	r, err := s.newIntent(c, body)
	if err != nil {
		return contract.Result{}, err
	}
	r.Scope = &core.IntentScope{Project: session.Project, Role: session.Role}
	var joined []intentRecord
	for _, pending := range intents {
		if pending.Session == nil || *pending.Session != session.ID {
			continue
		}
		if pending.State == intentJoined {
			joined = append(joined, pending)
		}
		if (pending.State == intentAck || pending.State == intentApproval && pending.LaunchID != nil) && r.Session == nil && sameString(pending.LaunchID, r.LaunchID) {
			if pending.BearerSHA256 != body.BearerSHA256 {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"intent": pending.view()})
			}
			r = pending
		}
	}
	previous := newestIntent(joined)
	if r.Session == nil {
		r.Approval = previous.Approval
	}
	policy, err := s.intentPolicy(c.Tx, r)
	if err != nil {
		return contract.Result{}, err
	}
	ack, acknowledged, err := s.loadAcknowledgement(c.Tx, session.ID, projectScope)
	if err != nil {
		return contract.Result{}, err
	}
	var workspaceChanged bool
	if body.WorkspaceRef != "" {
		workspace, err := s.resolveContinuityWorkspace(c.Tx, r, body.WorkspaceRef)
		if err != nil {
			return contract.Result{}, err
		}
		workspaceChanged = r.Workspace == nil || r.Workspace.Reference != workspace.Reference ||
			r.Workspace.MappingID == nil || *r.Workspace.MappingID != *workspace.MappingID
		r.Workspace = workspace
	}
	var seat seatRecord
	if body.LaunchID != "" {
		// The session already holds its slot, so nothing is compared (FR-014).
		seat, err = s.intentSeat(c, r, true)
		if err != nil {
			return contract.Result{}, err
		}
		// The predecessor's grant is consumed. An eligible resume launch on an
		// approved seat gets its own, as a new launch does.
		if r.Session == nil {
			if err := s.seatGrant(c, &r, policy); err != nil {
				return contract.Result{}, err
			}
		}
	}
	var approvalID string
	var needsApproval bool
	if seat.ID != "" {
		approvalID, needsApproval, err = s.requiredApproval(c.Tx, r, policy)
		if err != nil {
			return contract.Result{}, err
		}
	}
	if needsApproval {
		return s.presentContinuity(c, r, session.ID, workspaceChanged, policy, intents)
	}
	if seat.ID != "" {
		if err := s.bindSeat(c, seat, session); err != nil {
			return contract.Result{}, err
		}
	} else if retainedSeat.ID != "" {
		if err := s.rotateSeatReadiness(c, retainedSeat, session.ID); err != nil {
			return contract.Result{}, err
		}
	} else if joinSeat, own, err := s.ownJoinSeat(c.Tx, *session); err != nil {
		return contract.Result{}, err
	} else if own {
		// The name stays with its conversation (D135).
		bindJoinSeat(&joinSeat, session)
		if err := s.saveSeat(c.Tx, joinSeat); err != nil {
			return contract.Result{}, err
		}
	} else if session.Seat != nil {
		session.Seat = nil
		if err := s.clearSeatReadiness(c.Tx, session.ID); err != nil {
			return contract.Result{}, err
		}
	}
	// A rejoin resumes on a stale acknowledgement and keeps it stale (D97);
	// only an actual acknowledgement makes a changed digest current.
	if acknowledged {
		state := "stale"
		if ack.Digest == policy.Digest {
			state = "current"
		}
		if err := s.setAcknowledgementState(c.Tx, &ack, state); err != nil {
			return contract.Result{}, err
		}
	}
	if r.Workspace == nil {
		r.Workspace = previous.Workspace
	}
	if _, err := s.deps.Credentials.ReplaceSession(c.Tx, c.Principal.CredentialID, body.BearerSHA256); err != nil {
		return contract.Result{}, err
	}
	// Every continuity join rotates the credential and bumps the incarnation,
	// from away too (A-4).
	session.Incarnation++
	if away {
		// The in-place return's effects, then nothing the gone path repeats.
		if err := s.comeBack(c.Tx, session, c.Now); err != nil {
			return contract.Result{}, err
		}
	} else {
		session.State, session.Presence = "idle", "idle"
		session.RetireDeadline, session.Retirement = nil, nil
		if gone {
			if err := s.replaceDeadline(c.Tx, core.RuleRetirement, session.ID, &retirement, nil); err != nil {
				return contract.Result{}, err
			}
		}
		if err := s.startSessionLease(c, session); err != nil {
			return contract.Result{}, err
		}
		if !gone {
			// Rule retirement does not release the conversation, but a later
			// session in the same scope may have replaced this one's index
			// entry. Putting it again points the entry at the scope's
			// current session; the holder rule reads the sessions, not it.
			if err := s.putSessionByConversation(c.Tx, session.Agent, session.ConversationRef, session.ID); err != nil {
				return contract.Result{}, err
			}
		}
		if err := s.noteAssignee(c.Tx, session.ID, c.Now, true); err != nil {
			return contract.Result{}, err
		}
	}
	if approvalID != "" {
		if err := s.deps.Policies.ConsumeApproval(c.Tx, approvalID); err != nil {
			return contract.Result{}, err
		}
	}
	known := r.Session != nil
	if known {
		r.Choices = []intentChoice{}
		if err := s.closeIntent(c.Tx, &r, intentJoined); err != nil {
			return contract.Result{}, err
		}
	}
	if err := s.supersedeIntents(c.Tx, slices.DeleteFunc(intents, func(pending intentRecord) bool { return pending.ID == r.ID })); err != nil {
		return contract.Result{}, err
	}
	if !known {
		r.State, r.Session, r.Choices = intentJoined, &session.ID, []intentChoice{}
		if err := s.createIntent(c, &r, policy); err != nil {
			return contract.Result{}, err
		}
	}
	var view core.SessionView
	if away {
		view, err = s.sessionView(c.Tx, session) // comeBack ran the arrival
	} else {
		view, err = s.arrived(c, session)
	}
	if err != nil {
		return contract.Result{}, err
	}
	return s.joinedResult(c, r, view)
}

func (s *Service) prepareScopedIntent(tx *storage.Tx, r *intentRecord, policy core.PolicyView, reference string) error {
	r.Workspace = nil
	if reference != "" {
		r.Workspace = &intentWorkspaceRecord{Reference: reference}
		if s.deps.Workspaces != nil {
			mapping, ok, err := s.deps.Workspaces.ResolveWorkspace(tx, r.ID, r.Principal.Base, r.Scope.Project, reference)
			if err != nil {
				return err
			}
			if ok && mapping != "" {
				r.Workspace.MappingID = &mapping
				return s.afterWorkspace(tx, r, policy)
			}
		}
	}
	r.State, r.Choices = intentWorkspace, workspaceChoices(*r)
	return nil
}

func (r intentRecord) workspaceMapped() bool {
	return r.Workspace != nil && r.Workspace.MappingID != nil
}

func (s *Service) afterWorkspace(tx *storage.Tx, r *intentRecord, policy core.PolicyView) error {
	_, needsApproval, err := s.requiredApproval(tx, *r, policy)
	if err != nil {
		return err
	}
	if needsApproval {
		r.waitForApproval()
		return nil
	}
	return r.present(policy)
}

func (s *Service) chooseWorkspace(c *op.Call, r intentRecord, reference string) (contract.Result, error) {
	policy, err := s.intentPolicy(c.Tx, r)
	if err != nil {
		return contract.Result{}, err
	}
	previous := r.Workspace
	if err := s.prepareScopedIntent(c.Tx, &r, policy, reference); err != nil {
		return contract.Result{}, err
	}
	if r.State != intentWorkspace || previous == nil || previous.Reference != reference {
		if err := s.saveIntent(c.Tx, &r); err != nil {
			return contract.Result{}, err
		}
	}
	return joinResult(c, r, presentedPolicy(r, policy), nil), nil
}

func (s *Service) resolveContinuityWorkspace(tx *storage.Tx, r intentRecord, reference string) (*intentWorkspaceRecord, error) {
	if s.deps.Workspaces == nil {
		return nil, fmt.Errorf("membership workspace mapping is not wired")
	}
	mapping, ok, err := s.deps.Workspaces.ResolveWorkspace(tx, r.ID, r.Principal.Base, r.Scope.Project, reference)
	if err != nil {
		return nil, err
	}
	if !ok || mapping == "" {
		return nil, contract.Refuse(contract.CodeStateConflict)
	}
	return &intentWorkspaceRecord{Reference: reference, MappingID: &mapping}, nil
}

// presentContinuity holds a continuity rejoin whose seat needs approval.
func (s *Service) presentContinuity(c *op.Call, r intentRecord, sessionID string, workspaceChanged bool, policy core.PolicyView, intents []intentRecord) (contract.Result, error) {
	changed := r.State != intentApproval
	r.waitForApproval()
	if r.Session != nil {
		if changed || workspaceChanged {
			if err := s.saveIntent(c.Tx, &r); err != nil {
				return contract.Result{}, err
			}
		}
	} else {
		r.Session = &sessionID
		if err := s.supersedeIntents(c.Tx, intents); err != nil {
			return contract.Result{}, err
		}
		if err := s.createIntent(c, &r, policy); err != nil {
			return contract.Result{}, err
		}
	}
	return s.pendingJoinResult(c, r)
}

func sameString(a, b *string) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// seatGrant asks governance for the seat's grant on a new launch-bound join to
// a role that needs approval. Without a grant the join waits as before.
func (s *Service) seatGrant(c *op.Call, r *intentRecord, policy core.PolicyView) error {
	if !policy.Role.NeedsApproval || s.deps.SeatGrants == nil {
		return nil
	}
	seat, launch, err := s.unboundLaunch(c.Tx, *r.LaunchID, r.ConversationRef)
	if err != nil {
		return err
	}
	id, err := s.deps.SeatGrants.IssueSeatGrant(c.Tx, r.ID, seat.ID, launch.ID, r.ConversationRef, *r.Scope, c.Now)
	if id != "" {
		r.Approval = &id
	}
	return err
}
