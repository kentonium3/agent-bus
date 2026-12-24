package membership

import (
	"cmp"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var errSeatContinuity = errors.New("saved seat continuity is invalid")

// resumeSeat asks the resume decision (D109, D121) about the seat's own
// session, in any state, after its due transitions. A refusal of the decision
// is returned as it is, with the session it judged.
func (s *Service) resumeSeat(c *op.Call, r seatRecord) (sessionRecord, intentRecord, error) {
	if r.ConversationRef == nil || r.Workspace == nil {
		return sessionRecord{}, intentRecord{}, errSeatContinuity
	}
	session, found, err := s.seatOwnSession(c.Tx, r)
	if err != nil || !found {
		return sessionRecord{}, intentRecord{}, cmp.Or(err, errSeatContinuity)
	}
	if c.Tx.Writable() {
		_, err = s.advance(c.Tx, &session, c.Now)
	} else {
		_, err = s.effective(c.Tx, &session, c.Now)
	}
	if err != nil {
		return sessionRecord{}, intentRecord{}, err
	}
	if session.live() {
		return session, intentRecord{}, errSeatContinuity
	}
	if refusal, err := s.resumeDecision(c.Tx, session, c.Now); err != nil {
		return sessionRecord{}, intentRecord{}, err
	} else if refusal != nil {
		return session, intentRecord{}, refusal
	}
	intents, err := s.conversationIntents(c.Tx, session.Agent, session.ConversationRef)
	if err != nil {
		return sessionRecord{}, intentRecord{}, err
	}
	// A hand-joined session never had a launch: the session the seat's
	// adoption mark names resumes on its joined intent without one (D122).
	adopted := r.PendingAdoption != nil && r.PendingAdoption.Session == session.ID
	var joined intentRecord
	for _, intent := range intents {
		if intent.State == intentJoined && intent.Session != nil && *intent.Session == session.ID &&
			(intent.LaunchID != nil || adopted) && intent.Scope != nil && intent.Scope.Project == r.Project && intent.Scope.Role == r.Role {
			if intent.Origin != s.deps.Origin || intent.Hat != s.deps.Hat {
				continue
			}
			if err := s.seatPrincipal(c.Tx, r, intent.Principal.Agent, intent.Principal.Base); err != nil {
				var refusal *contract.Refusal
				if errors.As(err, &refusal) {
					continue
				}
				return sessionRecord{}, intentRecord{}, err
			}
			joined = newestIntent([]intentRecord{joined, intent})
		}
	}
	if joined.ID == "" {
		return session, intentRecord{}, errSeatContinuity
	}
	return session, joined, nil
}

// seatOwnSession is the one session bound to this seat on its recorded
// conversation, whatever its state. A seat resumes only the session whose
// seat it is, widened for one session: the hand-started session its adoption
// mark names, in either credential state (D122).
func (s *Service) seatOwnSession(tx *storage.Tx, r seatRecord) (sessionRecord, bool, error) {
	sessions, err := s.sessions(tx, func(session sessionRecord) bool {
		return r.ConversationRef != nil && session.ConversationRef == *r.ConversationRef && session.Project == r.Project && session.Role == r.Role &&
			(session.Seat != nil && *session.Seat == r.ID || r.PendingAdoption != nil && r.PendingAdoption.Session == session.ID)
	})
	if err != nil || len(sessions) != 1 {
		return sessionRecord{}, false, err
	}
	return sessions[0], true, nil
}

// The operator's credential recovery step; identity register follows it.
const identityIssueCommand = "agent-bus identity issue --max-registrations 1 --expires-in-seconds 3600 --secret-out <FILE>"

// restartSeat is seat.start's resume (D121). A session that can never resume
// is refused with a disposition, fresh or recover, and its command. Any other
// refusal of the resume decision passes through: one inside the window is
// never turned into fresh.
//
// Departure answers first. Only then is every resume refused while the seat's
// adoption mark is source: the hand profile still holds the session's usable
// credential, so its provider may be running (D122).
func (s *Service) restartSeat(c *op.Call, r seatRecord) (sessionRecord, intentRecord, error) {
	session, joined, err := s.resumeSeat(c, r)
	if session.ID == "" || session.live() {
		return session, joined, err
	}
	replacements, recovery, ferr := s.freshEligible(c.Tx, r, session, c.Now)
	fresh := replacements != nil
	switch {
	case ferr != nil:
		return session, joined, ferr
	case recovery:
		refusal := contract.Refuse(contract.CodeUnauthenticated).WithData(map[string]any{"disposition": "recover"}).WithCommand(identityIssueCommand)
		refusal.Header.Set("WWW-Authenticate", "Bearer")
		return session, joined, refusal.Committing()
	case fresh:
		data := map[string]any{"disposition": "fresh"}
		if session.State == "retired" {
			data["reason"] = "session_retired"
		}
		// A revoked base: the client starts fresh only when the launch
		// account holds one of these agents.
		if len(replacements) != 0 {
			data["replacement_agents"] = replacements
		}
		return session, joined, contract.Refuse(contract.CodeNotMember).WithData(data).WithCommand("agent-bus start --seat " + r.ID).Committing()
	case r.PendingAdoption != nil && r.PendingAdoption.Credential == "source":
		return session, joined, contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]any{"reason": "provider_exit_unconfirmed"}).
			WithCommand("agent-bus start --seat " + r.ID + " --provider-exited")
	}
	return session, joined, err
}

// freshEligible reports whether the session can never resume, so its seat
// starts fresh (D121): it was removed, it is past its resume window, or its
// agent's base is revoked and an unrevoked agent is registered for the seat's
// machine and provider. fresh is then non-nil, and for a revoked base it
// lists those agents in id order. A revoked base that nothing replaces is
// recovery.
func (s *Service) freshEligible(tx *storage.Tx, seat seatRecord, session sessionRecord, now time.Time) (fresh []string, recovery bool, err error) {
	revoked, err := s.deps.Credentials.BaseRevoked(tx, session.Agent)
	if err != nil {
		return nil, false, err
	}
	if revoked {
		err = s.owned.In(tx).Scan("agents", nil, func(_ []any, raw []byte) error {
			var agent agentRecord
			if err := json.Unmarshal(raw, &agent); err != nil || agent.Machine != seat.Machine || agent.Provider != seat.Provider {
				return err
			}
			revoked, err := s.deps.Credentials.BaseRevoked(tx, agent.ID)
			if !revoked {
				fresh = append(fresh, agent.ID)
			}
			return err
		})
		slices.Sort(fresh)
		return fresh, fresh == nil, err
	}
	// The session an adoption mark names is also fresh once it has left: no
	// other path frees its seat. An unmarked seat keeps D121's plain refusal.
	if seat.PendingAdoption != nil && seat.PendingAdoption.Session == session.ID && session.State == "left" {
		return []string{}, false, nil
	}
	// Fresh needs evidence: a retirement with no record is unknown history.
	if session.State != "retired" || session.Retirement == nil {
		return nil, false, nil
	}
	open, err := resumeWindowOpen(session, now)
	if err != nil || open {
		return nil, false, err
	}
	return []string{}, false, nil
}

func (s *Service) seatPrincipal(tx *storage.Tx, seat seatRecord, agentID, base string) error {
	agent, found, err := loadMembershipRecord[agentRecord](s, tx, "agents", agentID)
	if err != nil {
		return err
	}
	if !found || agent.Machine != seat.Machine || agent.Provider != seat.Provider || base != "" && agent.Base != base {
		return contract.Refuse(contract.CodeStateConflict)
	}
	return nil
}

func (s *Service) unboundLaunch(tx *storage.Tx, id, conversation string) (seatRecord, *seatLaunch, error) {
	var matched seatRecord
	var launch *seatLaunch
	err := s.scanSeats(tx, func(r seatRecord) error {
		if r.BoundSession != nil || r.Workspace == nil || (r.State != "starting" && r.State != "uncertain") {
			return nil
		}
		if current := r.Reservation; current != nil && (id == "" || current.ID == id) && current.Conversation == conversation {
			matched, launch = r, current
		}
		return nil
	})
	if err == nil && launch == nil && id != "" {
		err = contract.Refuse(contract.CodeStateConflict)
	}
	return matched, launch, err
}

var redeemHostedAttach func(*Service, *op.Call, seatRecord, joinBody) error

func (s *Service) joinLaunch(c *op.Call, body joinBody) (contract.Result, error) {
	r, launch, err := s.unboundLaunch(c.Tx, body.LaunchID, body.ConversationRef)
	digest := sha256.Sum256([]byte(body.LaunchProof))
	hash := hex.EncodeToString(digest[:])
	if refusal, ok := errors.AsType[*contract.Refusal](err); ok && refusal.Code == contract.CodeStateConflict && c.Principal.Kind == op.Session {
		return contract.Result{}, s.launchReconnectHint(c, body, hash, refusal)
	}
	if err != nil {
		return contract.Result{}, err
	}
	if (body.AttachHandle == "" && subtle.ConstantTimeCompare([]byte(launch.Proof), []byte(hash)) != 1) ||
		body.Project != "" && body.Project != r.Project || body.Role != "" && body.Role != r.Role ||
		body.Choice != "" || body.WorkspaceRef != "" {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	base := ""
	if c.Principal.Kind == op.Base {
		base = c.Principal.CredentialID
	}
	if err := s.seatPrincipal(c.Tx, r, c.Principal.AgentID, base); err != nil {
		return contract.Result{}, err
	}
	if err := s.checkJoinHash(c.Tx, body.BearerSHA256); err != nil {
		return contract.Result{}, err
	}
	body.Project, body.Role = r.Project, r.Role
	intents, err := s.conversationIntents(c.Tx, c.Principal.AgentID, body.ConversationRef)
	if err != nil {
		return contract.Result{}, err
	}
	var current intentRecord
	if body.FromIntent != "" {
		current = newestIntent(intents)
		if current.ID != body.FromIntent || !current.pending() || current.LaunchID == nil || *current.LaunchID != launch.ID ||
			current.BearerSHA256 != body.BearerSHA256 || base != "" && current.Principal.Base != base {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
	}
	var gone sessionRecord
	if launch.Mode == "resume" {
		// Only the seat's own session learns how its resume is decided.
		own, _, err := s.seatOwnSession(c.Tx, r)
		if err != nil {
			return contract.Result{}, err
		}
		if c.Principal.Kind != op.Session || c.Principal.SessionID != own.ID || c.Principal.AgentID != own.Agent {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
		if gone, _, err = s.resumeSeat(c, r); errors.Is(err, errSeatContinuity) {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
		if err != nil {
			return contract.Result{}, err
		}
	}
	if body.AttachHandle == "" && r.Backend == "hosted" && hostedReRead(launch, body) &&
		(launch.Mode == "resume") == (c.Principal.Kind == op.Session) {
		// A read, not an admission: it compares, binds, rotates and creates
		// nothing. The acknowledgement of what it shows is compared.
		return s.pendingJoinResult(c, current)
	}
	if gone.ID == "" && c.Principal.Kind == op.Base {
		// A new conversation adds a holder. Its own reservation is left out,
		// so it has room until the launch deadline; after that the slot may
		// be taken. The refusal changes nothing, so the launch can be
		// redeemed again once a slot is free.
		room, err := s.roleOccupancy(c.Tx, core.IntentScope{Project: r.Project, Role: r.Role}, r.ID, c.Now)
		if err != nil {
			return contract.Result{}, err
		}
		if !room.open() {
			data := room.data()
			data["reason"], data["seat"] = "role_full", r.ID
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(data).
				WithCommand("agent-bus seat status --seat " + r.ID)
		}
	}
	if body.AttachHandle != "" {
		if redeemHostedAttach == nil {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
		if err := redeemHostedAttach(s, c, r, body); err != nil {
			return contract.Result{}, err
		}
	} else if r.Backend == "hosted" {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).
			WithData(map[string]string{"pointer": "/attach_handle", "reason": "missing"})
	}
	if gone.ID != "" {
		return s.rejoin(c, body, &gone, intents)
	}
	if c.Principal.Kind != op.Base {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	for _, pending := range intents {
		if pending.pending() && pending.LaunchID != nil && *pending.LaunchID == launch.ID {
			if pending.BearerSHA256 != body.BearerSHA256 || pending.Principal.Base != base {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
			}
			return s.pendingJoinResult(c, pending)
		}
	}
	return s.newJoin(c, body, intents)
}

// An away or gone session, or one retired by rule that can still resume, may reconnect
// through ordinary continuity to its existing launch. The join has already
// applied the resume decision, so a retired caller here is resumable. Refuse
// proof reuse and identify only that authenticated binding.
func (s *Service) launchReconnectHint(c *op.Call, body joinBody, hash string, refusal *contract.Refusal) error {
	session, found, err := s.loadSession(c.Tx, c.Principal.SessionID)
	if err != nil {
		return err
	}
	if found && !session.live() && session.State != "left" && session.Seat != nil && session.ConversationRef == body.ConversationRef {
		_, launch, err := s.boundLaunch(c.Tx, session)
		if err != nil {
			return err
		}
		if launch != nil && launch.ID == body.LaunchID && launch.Conversation == body.ConversationRef &&
			subtle.ConstantTimeCompare([]byte(launch.Proof), []byte(hash)) == 1 {
			return refusal.WithData(map[string]any{"launch": launch.seatLaunchView})
		}
	}
	return refusal
}

func (s *Service) intentSeat(c *op.Call, intent intentRecord, resume bool) (seatRecord, error) {
	r, launch, err := s.unboundLaunch(c.Tx, *intent.LaunchID, intent.ConversationRef)
	if err != nil {
		return r, err
	}
	if r.hostedLaunchClosed() || intent.Scope == nil || r.Project != intent.Scope.Project || r.Role != intent.Scope.Role ||
		intent.Origin != s.deps.Origin || intent.Hat != s.deps.Hat || (launch.Mode == "resume") != resume {
		return r, contract.Refuse(contract.CodeStateConflict)
	}
	return r, s.seatPrincipal(c.Tx, r, intent.Principal.Agent, intent.Principal.Base)
}

func (s *Service) retainedLaunchSeat(tx *storage.Tx, session sessionRecord) (seatRecord, error) {
	if session.Seat == nil {
		return seatRecord{}, nil
	}
	seat, launch, err := s.boundLaunch(tx, session)
	if err != nil || launch == nil {
		return seatRecord{}, err
	}
	if seat.hostedLaunchClosed() {
		return seatRecord{}, contract.Refuse(contract.CodeStateConflict)
	}
	return seat, nil
}

func (s *Service) clearSeatReadiness(tx *storage.Tx, sessionID string) error {
	if s.deps.ClearReadiness == nil {
		return errors.New("launch readiness invalidation is not wired")
	}
	return s.deps.ClearReadiness(tx, sessionID)
}

// bindSeat binds the seat and the session to each other. The bind consumes an
// adoption mark: from here the session is the seat's own (D122).
func (s *Service) bindSeat(c *op.Call, r seatRecord, session *sessionRecord) error {
	session.Seat, r.BoundSession = &r.ID, &session.ID
	r.ConversationRef, r.PendingAdoption = &session.ConversationRef, nil
	return s.rotateSeatReadiness(c, r, session.ID)
}

func (s *Service) rotateSeatReadiness(c *op.Call, r seatRecord, session string) error {
	if err := s.clearSeatReadiness(c.Tx, session); err != nil {
		return err
	}
	challenge, err := core.GenerateSecret()
	if err != nil {
		return err
	}
	r.Reservation.ReadinessChallenge = challenge
	return s.saveSeat(c.Tx, r)
}

func (s *Service) launchChannelBinding(c *op.Call, body joinBody) (seatRecord, sessionRecord, error) {
	if c.Principal.Kind != op.Session {
		return seatRecord{}, sessionRecord{}, seatForbidden("session")
	}
	session, found, err := s.loadSession(c.Tx, c.Principal.SessionID)
	if err != nil {
		return seatRecord{}, session, err
	}
	if !found || session.Seat == nil || session.ConversationRef != body.ConversationRef {
		return seatRecord{}, session, contract.Refuse(contract.CodeStateConflict)
	}
	seat, launch, err := s.boundLaunch(c.Tx, session)
	if err != nil {
		return seat, session, err
	}
	digest := sha256.Sum256([]byte(body.LaunchProof))
	if launch == nil || launch.ID != body.LaunchID || launch.Conversation != body.ConversationRef ||
		subtle.ConstantTimeCompare([]byte(launch.Proof), []byte(hex.EncodeToString(digest[:]))) != 1 ||
		!s.seatLeaseCurrent(c, seat) || seat.hostedLaunchClosed() {
		return seat, session, contract.Refuse(contract.CodeStateConflict)
	}
	return seat, session, nil
}

func (s *Service) confirmLaunchChannel(c *op.Call) (contract.Result, error) {
	var body joinBody
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	seat, session, err := s.launchChannelBinding(c, body)
	if err != nil {
		return contract.Result{}, err
	}
	intents, err := s.conversationIntents(c.Tx, session.Agent, session.ConversationRef)
	if err != nil {
		return contract.Result{}, err
	}
	for _, intent := range intents {
		if intent.State != intentJoined || intent.Session == nil || *intent.Session != session.ID {
			continue
		}
		if body.ChannelConfirmation == "fresh" {
			if err := s.rotateSeatReadiness(c, seat, session.ID); err != nil {
				return contract.Result{}, err
			}
		}
		view, err := s.sessionView(c.Tx, &session)
		if err != nil {
			return contract.Result{}, err
		}
		return s.joinedResult(c, intent, view)
	}
	return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
}

// Only the currently bound session can receive the challenge, including on replay.
func (s *Service) projectLaunchChallenge(c *op.Call, result contract.Result) (contract.Result, error) {
	var body joinBody
	if err := json.Unmarshal(c.Body, &body); err != nil || body.ChannelConfirmation == "" {
		return result, err
	}
	seat, _, err := s.launchChannelBinding(c, body)
	if err != nil {
		return result, err
	}
	var data joinData
	if err := json.Unmarshal(result.Data.(json.RawMessage), &data); err != nil {
		return result, err
	}
	data.ReadinessChallenge = seat.Reservation.ReadinessChallenge
	result.Data = data
	return result, nil
}
