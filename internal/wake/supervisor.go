package wake

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/wake/instructions"
)

type attachClient interface {
	BindSession(context.Context, string, string) (context.Context, error)
	Call(context.Context, cli.Request) (cli.Reply, error)
	ReplayAttempt(context.Context, string) (cli.Reply, error)
	RecoverHandoverConfirms(context.Context) error
	AttachJoin(context.Context, string, *cli.JoinScope) (cli.Reply, error)
	AttachLaunchPollRequest(context.Context, string, string) (cli.Request, error)
	AttachRecover(context.Context, string) (cli.Reply, error)
	AttachRejoin(context.Context, string) (cli.Reply, error)
	LaunchChannelConfirmation(ctx context.Context, conversation, launch, key string, fresh bool) (cli.Reply, error)
}

type supervisor struct {
	local          *cli.Local
	client         attachClient
	conversation   string
	launch         string
	waitForJoin    bool                      // the launcher's attach: the operator's /agent-bus joins, never attach (agent-bus#428)
	confirm        channelConfirmation       // process-local; survives rejoins (AD-9)
	timers         atomic.Pointer[intervals] // the live binding's current timers (AD-10)
	second         time.Duration
	now            func() time.Time
	peer           mcpPeer
	log            *diagnostic
	hinted         map[string]bool
	dispatch       ProviderDispatch
	fallbackLogged bool
	// terminalStep, when set, takes the place of the catalogue next step in the
	// terminal report: the replay command of an expired acknowledgement wait (D113).
	terminalStep string

	wakesForPrinted bool

	pageLimit int // message.read page size, halved on response_too_large until attach restarts.

	continuityPollFloor time.Duration
	onRefresh           func(time.Time)
	onContinuityPoll    func(final bool)
}

type joinResult struct {
	Intent struct {
		ID, State string
		Deadline  string `json:"deadline"`
		LaunchID  string `json:"launch_id"`
		Scope     *cli.JoinScope
	}
	Choices []struct {
		Number   int
		Label    string
		Command  *string
		Approver string
	}
	// FullRoles is absent from an older server and outside a menu: read as empty.
	FullRoles []struct{ Message, Command, Approver string } `json:"full_roles"`
	Session   *sessionView
	Policy    *struct {
		Digest string
		Policy struct {
			Project string
			Role    struct{ Role, Instructions string }
			Expiry  expiry
			Repos   []struct {
				Repo, Charter string
				AgentsMD      string `json:"agents_md"`
			}
		}
	}
}

type sessionView struct {
	ID                        string
	Seat                      *string
	launch                    string
	adopted, currentChallenge bool
}

func (s *supervisor) run(ctx context.Context) terminal {
	state, err := s.local.ReadConversation(s.conversation)
	if err != nil {
		return terminal{code: codeOf(cli.Reply{}, err)}
	}
	var reply cli.Reply
	var session sessionView
	var policy *expiry
	var nonce string
	liveCtx := ctx
	needsBind := state.Session == ""
	var launchFirst bool // the launch-bound join precedes the first refresh
	var refused terminal // that join's refusal, after the fallback to a refresh
	useCurrentChallenge := needsBind
	if needsBind && s.waitForJoin {
		if session, err = s.awaitOperatorJoin(ctx); err != nil {
			return terminal{code: codeOf(cli.Reply{}, err)}
		}
	} else if needsBind {
		session, reply, policy, nonce = s.join(cli.WithLaunch(ctx, s.launch), state)
	} else {
		liveCtx, err = s.client.BindSession(ctx, s.conversation, state.Session)
		if err != nil {
			return terminal{code: codeOf(cli.Reply{}, err)}
		}
		reply = s.retry(liveCtx, s.cachedHeartbeat(), func(ctx context.Context) (cli.Reply, error) {
			return s.client.AttachRecover(ctx, s.conversation)
		})
		if reply.Code == contract.CodeOK {
			// The configured launch does not turn a retained ordinary intent
			// into a launch-bound poll.
			recoveryCtx := liveCtx
			var prior joinResult
			if s.launch != "" && reply.Operation == "session.join" && json.Unmarshal(reply.Data, &prior) == nil &&
				prior.Intent.LaunchID != "" && (prior.Intent.State == "awaiting_approval" || prior.Intent.State == "awaiting_acknowledgement") {
				if prior.Intent.LaunchID != s.launch {
					return terminal{code: contract.CodeStateConflict}
				}
				recoveryCtx = cli.WithLaunch(liveCtx, s.launch)
			}
			var end terminal
			reply, end = s.resumeContinuity(ctx, recoveryCtx, state.Session, reply)
			if end.code != "" || ctx.Err() != nil {
				return end
			}
			useCurrentChallenge = reply.Operation == "session.join" && reply.Code == contract.CodeOK
			liveCtx, err = s.client.BindSession(ctx, s.conversation, state.Session)
			if err != nil {
				return terminal{code: codeOf(cli.Reply{}, err)}
			}
		}
		// A launch id with a stored session may name a new reservation. A
		// refresh would resume an away session in place and skip the binding,
		// and no stored record tells the two apart, so the launch-bound join
		// goes first, once (AD-5). A recovered rotation already was that join.
		if launchFirst = reply.Code == "" && s.launch != "" && ctx.Err() == nil; launchFirst {
			reply.Code = contract.CodeSessionExpired
		} else if reply.Code == "" || reply.Code == contract.CodeOK {
			reply = s.retry(liveCtx, s.cachedHeartbeat(), s.refreshWrite())
		}
	}
	for ctx.Err() == nil {
		if reply.Code == contract.CodeSessionExpired {
			if refused.code != "" {
				return refused // The launch was offered once; it is not offered again.
			}
			joinCtx := cli.WithLaunch(liveCtx, s.launch)
			if session.Seat != nil {
				joinCtx = cli.WithSeatedReconnect(joinCtx)
			}
			rejoin := func(ctx context.Context) (cli.Reply, error) {
				return s.client.AttachRejoin(ctx, s.conversation)
			}
			next := s.retry(joinCtx, s.cachedHeartbeat(), rejoin)
			if s.reconnectHint(next) {
				joinCtx = cli.WithSeatedReconnect(liveCtx)
				next = s.retry(joinCtx, s.cachedHeartbeat(), rejoin)
			} else if launchFirst && liveJoinRefusal(next) {
				// The bus refuses a live session's join before any change, so the
				// stored credential is still current: reconnect as an attach with
				// no launch id does. Any other refusal ends attach below, with no
				// refresh, which would bring an away session back unbound.
				launchFirst, refused = false, stopped(next, nil)
				reply = s.retry(liveCtx, s.cachedHeartbeat(), s.refreshWrite())
				continue
			}
			launchFirst = false
			original := session.ID
			if original == "" {
				original = state.Session
			}
			next, end := s.resumeContinuity(ctx, joinCtx, original, next)
			if end.code != "" || ctx.Err() != nil {
				return end
			}
			if next.Code == "" {
				continue // The saved wait is settled. Rejoin the expired session.
			}
			reply = next
			session, policy, nonce, needsBind = sessionView{}, nil, "", true
			useCurrentChallenge = true
		}
		// A refresh, a continuity rejoin and any other join that returns a
		// session carry the project's current timers (AD-10, D103).
		if current := replyExpiry(reply); current != nil {
			policy = current
		}
		if session.ID == "" {
			if reply.Code != contract.CodeOK {
				return stopped(reply, nil)
			}
			var result struct{ Session sessionView }
			if json.Unmarshal(reply.Data, &result) != nil || result.Session.ID == "" {
				return terminal{code: contract.CodeResponseInvalid}
			}
			session = result.Session
			if !needsBind && session.ID != state.Session {
				return terminal{code: contract.CodeNotMember}
			}
		}
		if needsBind {
			liveCtx, err = s.client.BindSession(ctx, s.conversation, session.ID)
			if err != nil {
				return terminal{code: codeOf(cli.Reply{}, err)}
			}
			needsBind = false
			if session.adopted {
				refresh := s.retry(liveCtx, s.cachedHeartbeat(), s.refreshWrite())
				var joined struct{ Session sessionView }
				if refresh.Code != contract.CodeOK {
					return stopped(refresh, nil)
				}
				if json.Unmarshal(refresh.Data, &joined) != nil || joined.Session.ID != session.ID {
					return terminal{code: contract.CodeResponseInvalid}
				}
				session = joined.Session
				if current := replyExpiry(refresh); current != nil {
					policy = current
				}
			}
		}
		if session.Seat != nil {
			seat, end := s.readSeat(liveCtx, session)
			if end.code != contract.CodeOK {
				return end
			}
			if seat.Reservation != nil { // An unlaunched join seat takes the ordinary readiness path (D-9).
				session.launch = seat.Reservation.ID
				session.currentChallenge = useCurrentChallenge
				nonce = "" // The enrollment nonce precedes seat binding.
			}
		} else if s.launch != "" {
			return terminal{code: contract.CodeStateConflict}
		}
		refused = terminal{}
		// Recovery after this binding uses ordinary continuity.
		s.launch = ""

		// A session_expired binding joins again; its command passes through
		// only when the loop stops.
		end := s.live(liveCtx, session, s.intervals(policy), nonce)
		if end.code != contract.CodeSessionExpired {
			return end
		}
		reply = cli.Reply{Code: end.code}
	}
	return terminal{}
}

// liveJoinRefusal reports the pipeline's refusal of a join from a session
// that is still live: forbidden with capability base.
func liveJoinRefusal(reply cli.Reply) bool {
	var data struct{ Capability string }
	return reply.Code == contract.CodeForbidden && json.Unmarshal(reply.Data, &data) == nil && data.Capability == "base"
}

func (s *supervisor) reconnectHint(reply cli.Reply) bool {
	var data struct {
		Launch struct {
			ID           string `json:"launch_id"`
			Conversation string `json:"conversation_ref"`
		}
	}
	return s.launch != "" && reply.Code == contract.CodeStateConflict && json.Unmarshal(reply.Data, &data) == nil &&
		data.Launch.ID == s.launch && data.Launch.Conversation == s.conversation
}

func (s *supervisor) resumeContinuity(parent, bound context.Context, sessionID string, reply cli.Reply) (cli.Reply, terminal) {
	var joined joinResult
	if reply.Code != contract.CodeOK || reply.Status != "ok" || reply.Operation != "session.join" ||
		json.Unmarshal(reply.Data, &joined) != nil || joined.Intent.State != "awaiting_acknowledgement" && !s.approvalPending(joined) {
		return reply, terminal{}
	}
	if reply.Replayed && joined.Intent.State == "awaiting_acknowledgement" {
		if !validContinuityWait(joined) {
			return cli.Reply{}, terminal{code: contract.CodeResponseInvalid}
		}
		// Replay kept the pending bearer. Resume under D97 without presenting
		// the saved digest (D105).
		return cli.Reply{}, terminal{}
	}
	deadline, err := contract.ParseTime(joined.Intent.Deadline)
	if err != nil || !s.continuityPending(joined) || joined.Intent.Scope == nil {
		return reply, terminal{code: contract.CodeResponseInvalid}
	}
	id, scope := joined.Intent.ID, *joined.Intent.Scope
	pollCtx, cancel := s.boundIntent(cli.WithAttachIntent(bound, id), deadline)
	defer cancel()
	presented := make(map[string]bool)
	var ack string // the acknowledgement choice last returned, on its own line
	var approvalShown string
	// A refusal's own command goes to the terminal report with the code.
	stop := func(message string, code contract.Code) (cli.Reply, terminal) {
		s.log.write(message + ack)
		return cli.Reply{}, terminal{code, stopped(reply, nil).command}
	}
	heartbeat := s.cachedHeartbeat()
	floor := s.continuityPollFloor
	if floor == 0 {
		floor = s.second
	}
	poll := replayable(s.client, func(ctx context.Context) (cli.Reply, error) {
		return s.client.AttachRejoin(ctx, s.conversation)
	})
	var finalPoll bool
	for parent.Err() == nil {
		if pollCtx.Err() != nil || s.intentRemaining(deadline) <= 0 {
			return stop("the continuity intent expired.", contract.CodeSessionExpired)
		}
		if joined.Intent.State == "awaiting_approval" {
			ack = ""
			// The numbered menu, once per shown state, as join sends it (D126).
			if menu, shown := joinMenu(joined); shown != approvalShown {
				s.peer.notify(pollCtx, menu, map[string]string{"intent": id})
				approvalShown = shown
			}
		} else {
			digest := joined.Policy.Digest
			ack = acknowledgeLine(joined)
			if !presented[digest] {
				code := s.continuityWait(pollCtx, reply)
				if code != contract.CodeAcknowledgementRequired {
					if pollCtx.Err() != nil {
						continue
					}
					return cli.Reply{}, terminal{code: code}
				}
				presented[digest] = true
			}
		}
		delay, final := intentPollDelay(s.intentRemaining(deadline), floor, heartbeat, finalPoll)
		if !wait(pollCtx, delay) || finalPoll {
			if parent.Err() != nil {
				return cli.Reply{}, terminal{}
			}
			return stop("the continuity intent expired.", contract.CodeSessionExpired)
		}
		finalPoll = final
		if s.onContinuityPoll != nil {
			s.onContinuityPoll(finalPoll)
		}
		reply = s.retry(pollCtx, heartbeat, poll)
		if pollCtx.Err() != nil || s.intentRemaining(deadline) <= 0 {
			continue
		}
		joined = joinResult{}
		_ = json.Unmarshal(reply.Data, &joined)
		if reply.Code == contract.CodeNotMember || joined.Intent.ID != "" && joined.Intent.ID != id ||
			joined.Session != nil && joined.Session.ID != sessionID || joined.Intent.State == "superseded" {
			return stop("the continuity intent or membership was replaced.", contract.CodeNotMember)
		}
		switch {
		case reply.Code == contract.CodeSessionExpired || joined.Intent.State == "expired":
			return stop("the continuity intent expired.", contract.CodeSessionExpired)
		case joined.Intent.State == "cancelled":
			return stop("the continuity intent was cancelled.", contract.CodeStateConflict)
		case reply.Code != contract.CodeOK:
			return reply, stopped(reply, nil)
		case joined.Intent.ID != id:
			return reply, terminal{code: contract.CodeResponseInvalid}
		case joined.Intent.State == "joined" && joined.Session != nil:
			return reply, terminal{}
		case !s.continuityPending(joined) ||
			joined.Intent.Scope == nil || *joined.Intent.Scope != scope:
			return reply, terminal{code: contract.CodeResponseInvalid}
		}
	}
	return cli.Reply{}, terminal{}
}

func (s *supervisor) approvalPending(joined joinResult) bool {
	return s.launch != "" && joined.Intent.LaunchID == s.launch && joined.Intent.State == "awaiting_approval"
}

func (s *supervisor) continuityPending(joined joinResult) bool {
	if s.approvalPending(joined) {
		return joined.Session == nil && joined.Policy == nil && policyIntent.MatchString(joined.Intent.ID)
	}
	return joined.Intent.State == "awaiting_acknowledgement" && validContinuityWait(joined)
}

func validContinuityWait(joined joinResult) bool {
	return joined.Session == nil && joined.Policy != nil &&
		policyIntent.MatchString(joined.Intent.ID) && policyDigest.MatchString(joined.Policy.Digest)
}

// acknowledgeLine is the acknowledgement choice the bus returned, on its own
// line. A reply without one (a receipt saved before D97) gives "": wake never
// builds the command (R-16 item 9).
func acknowledgeLine(joined joinResult) string {
	for _, choice := range joined.Choices {
		if choice.Approver == "agent" && choice.Command != nil && strings.HasPrefix(*choice.Command, "agent-bus governance acknowledge ") {
			return "\n" + *choice.Command
		}
	}
	return ""
}

// continuityWait presents the policy and reports that the intent still needs acknowledgement.
func (s *supervisor) continuityWait(ctx context.Context, reply cli.Reply) contract.Code {
	if reply.Code != contract.CodeOK || reply.Status != "ok" || reply.Operation != "session.join" {
		return ""
	}
	var joined joinResult
	if json.Unmarshal(reply.Data, &joined) != nil || joined.Intent.State != "awaiting_acknowledgement" {
		return ""
	}
	if !validContinuityWait(joined) || !conversationRef.MatchString(s.conversation) {
		return contract.CodeResponseInvalid
	}
	policy, digest := joined.Policy.Policy, joined.Policy.Digest
	content := instructions.Quote(policy.Role.Role, policy.Project, policy.Role.Instructions)
	if !s.peer.notify(ctx, content, map[string]string{"intent": joined.Intent.ID, "digest": digest}) {
		return ""
	}
	s.log.write("the project policy changed. Acknowledge it to resume attach." + acknowledgeLine(joined))
	return contract.CodeAcknowledgementRequired
}

func (s *supervisor) join(ctx context.Context, state cli.Conversation) (sessionView, cli.Reply, *expiry, string) {
	var policy *expiry
	var nonce, lastMenu string
	var currentPresentation [2]string
	defer s.peer.tools.clearPresentation()
	pin := state.Intent
	cancellationRestart := state.Pending && pin != ""
	menuCadence := false
	pollCtx, cancelPoll := ctx, func() {}
	defer func() { cancelPoll() }()
	var deadline time.Time
	var deadlineIntent string
	var finalPoll bool
	// ended is the exit after a reply that is not ok, or after the poll ran out.
	// The session can be saved after the last read: a saved session wins.
	ended := func(reply func() cli.Reply) (sessionView, cli.Reply, *expiry, string) {
		if current, err := s.local.ReadConversation(s.conversation); err == nil && current.Session != "" {
			return sessionView{ID: current.Session, adopted: true}, cli.Reply{}, policy, nonce
		}
		return sessionView{}, reply(), nil, ""
	}
	for ctx.Err() == nil {
		if !deadline.IsZero() && s.intentRemaining(deadline) <= 0 {
			return ended(s.expiredJoin)
		}
		var localSession string
		reply, retrySession := s.retryJoin(pollCtx, replayable(s.client, func(ctx context.Context) (cli.Reply, error) {
			if pin == "" || menuCadence {
				current, err := s.local.ReadConversation(s.conversation)
				if err != nil {
					return cli.Reply{}, err
				}
				localSession = current.Session
				if localSession != "" {
					return cli.Reply{}, nil
				}
				if pin == "" {
					pin, state = current.Intent, current
				} else if pin, err = s.adoptNewer(pin, current); err != nil {
					return cli.Reply{}, err
				}
			}
			if pin != "" {
				return s.pollJoin(ctx, pin)
			}
			var scope *cli.JoinScope
			if state.Project != "" && state.Role != "" {
				scope = &cli.JoinScope{Project: state.Project, Role: state.Role}
				// The last named scope guards attach's first join too (D107).
				if commands, err := s.local.NamedRoleConflict(s.conversation, *scope); err != nil {
					if len(commands) == 2 {
						s.log.write("the saved join is in " + state.Project + " as " + state.Role + ", not the scope last named. Run one of:\n" + commands[0] + "\n" + commands[1])
					}
					return cli.Reply{}, err
				}
			}
			return s.client.AttachJoin(ctx, s.conversation, scope)
		}))
		if retrySession != "" {
			localSession = retrySession
		}
		if localSession != "" {
			return sessionView{ID: localSession, adopted: true}, cli.Reply{}, policy, nonce
		}
		if pollCtx.Err() == context.DeadlineExceeded && ctx.Err() == nil {
			return ended(s.expiredJoin)
		}
		var joined joinResult
		decoded := json.Unmarshal(reply.Data, &joined) == nil
		id := joined.Intent.ID
		if decoded && id != "" {
			if !isJoinMenu(joined.Intent.State) && joined.Intent.State != "awaiting_approval" {
				lastMenu = ""
			}
			if currentPresentation[0] != "" && (joined.Intent.State != "awaiting_acknowledgement" || currentPresentation[0] != id) {
				s.peer.tools.clearPresentation()
				currentPresentation = [2]string{}
			}
		}
		switch {
		case reply.Code == contract.CodeStateConflict && id == pin && joined.Intent.State == "cancelled":
			current, err := s.local.ReadConversation(s.conversation)
			if err == nil && current.Session != "" {
				return sessionView{ID: current.Session, adopted: true}, cli.Reply{}, policy, nonce
			}
			if cancellationRestart && err == nil && !current.Pending {
				s.log.write("the previous join was cancelled. Starting a new join.")
				pin, cancellationRestart = "", false
				continue
			}
			s.log.write("the join was cancelled.") // the reply's command follows in the terminal report
			return sessionView{}, reply, nil, ""
		case mintConflict(reply, joined):
			// The session may be saved late: wait on this conversation's unfinished
			// acknowledgement, if there is one (D113).
			current, code := s.awaitMint(ctx, pin, joined, deadline, deadlineIntent)
			if code != "" {
				return sessionView{}, cli.Reply{Code: code}, nil, ""
			}
			if current != "" {
				return sessionView{ID: current, adopted: true}, cli.Reply{}, policy, nonce
			}
			if id == "" || pin == "" || id == pin || joined.Intent.State == "joined" {
				return sessionView{}, reply, nil, ""
			}
			fallthrough
		case reply.Code == contract.CodeChoiceRequired && pin != "" && id != pin:
			if !decoded || id == "" {
				return sessionView{}, cli.Reply{Code: contract.CodeResponseInvalid}, nil, ""
			}
			adopted, err := s.local.AdoptJoinCandidate(s.conversation, id, "", pin)
			if err != nil {
				return sessionView{}, cli.Reply{Code: codeOf(cli.Reply{}, err)}, nil, ""
			}
			if adopted {
				pin = id
				menuCadence = isJoinMenu(joined.Intent.State)
			}
		case reply.Code == contract.CodeOK || reply.Code == contract.CodeChoiceRequired && pin != "":
			if !decoded || id == "" || pin != "" && id != pin {
				return sessionView{}, cli.Reply{Code: contract.CodeResponseInvalid}, nil, ""
			}
			pin = id
			menuCadence = isJoinMenu(joined.Intent.State)
			switch joined.Intent.State {
			case "joined":
				return sessionView{}, reply, policy, nonce
			case "cancelled":
				return sessionView{}, cli.Reply{}, nil, ""
			case "available", "offered", "choosing_workspace", "awaiting_approval":
				// Approval is shown like a menu but keeps the heartbeat
				// interval: menuCadence above decides polling, not this (R2-9).
				menu, shown := joinMenu(joined)
				if shown != lastMenu {
					s.peer.notify(ctx, menu, map[string]string{"intent": id})
				}
				lastMenu = shown
			case "awaiting_acknowledgement":
				if joined.Policy == nil {
					if reply.Code == contract.CodeChoiceRequired {
						return ended(func() cli.Reply { return reply })
					}
					return sessionView{}, cli.Reply{Code: contract.CodeResponseInvalid}, nil, ""
				}
				policy = &joined.Policy.Policy.Expiry
				key := [2]string{id, joined.Policy.Digest}
				if key != currentPresentation || nonce == "" {
					currentPresentation = key
					nonce = s.instructions(ctx, joined)
				}
			default:
				return ended(func() cli.Reply { return cli.Reply{Code: contract.CodeStateConflict} })
			}
		default:
			return ended(func() cli.Reply { return reply })
		}
		cancellationRestart = false
		delay := s.cachedHeartbeat()
		if menuCadence {
			delay = s.second
		}
		nextDeadline, err := contract.ParseTime(joined.Intent.Deadline)
		if err != nil {
			nextDeadline = time.Time{}
		}
		if nextDeadline != deadline || id != deadlineIntent {
			cancelPoll()
			deadline, deadlineIntent, finalPoll = nextDeadline, id, false
			pollCtx, cancelPoll = s.boundIntent(ctx, deadline)
		}
		stopAfterWait := finalPoll
		if !deadline.IsZero() {
			remaining := s.intentRemaining(deadline)
			if remaining <= 0 {
				return ended(s.expiredJoin)
			}
			delay, finalPoll = intentPollDelay(remaining, s.second, delay, finalPoll)
		} else {
			delay = s.second
		}
		session, err := s.waitForMint(pollCtx, delay)
		if err != nil {
			return sessionView{}, cli.Reply{Code: codeOf(cli.Reply{}, err)}, nil, ""
		}
		if session != "" {
			return sessionView{ID: session, adopted: true}, cli.Reply{}, policy, nonce
		}
		if ctx.Err() == nil && (stopAfterWait || pollCtx.Err() == context.DeadlineExceeded) {
			return ended(s.expiredJoin)
		}
	}
	return sessionView{}, cli.Reply{}, nil, ""
}

// awaitOperatorJoin waits for the session the operator's /agent-bus run saves
// and adopts it. It makes no bus call and sends no notification, and it leaves
// a saved pending intent to that run (agent-bus#428).
func (s *supervisor) awaitOperatorJoin(ctx context.Context) (sessionView, error) {
	for {
		state, err := s.local.ReadConversation(s.conversation)
		if err != nil || state.Session != "" || !wait(ctx, s.second) {
			return sessionView{ID: state.Session, adopted: state.Session != ""}, err
		}
	}
}

func (s *supervisor) expiredJoin() cli.Reply {
	s.log.write("the join intent expired. Run session join to start a new join.")
	return cli.Reply{Code: contract.CodeStateConflict}
}

func isJoinMenu(state string) bool {
	return state == "available" || state == "offered" || state == "choosing_workspace"
}

// joinMenu renders the notification, and what decides whether to send it
// again: the intent, its state and scope, and the ordered choices. A full
// role's holder count is left out, so it alone never wakes a seat (FR-011).
func joinMenu(joined joinResult) (menu, shown string) {
	var scope cli.JoinScope // An offer always has one.
	if joined.Intent.Scope != nil {
		scope = *joined.Intent.Scope
	}
	title := "agent-bus: choose a role by running one of these commands."
	if len(joined.Choices) == 1 && joined.Choices[0].Command == nil {
		title = "agent-bus: join choices." // No role is open: the only choice is to wait.
	}
	switch joined.Intent.State {
	case "offered":
		title = "agent-bus: accept or decline the offer of " + scope.Role + " in " + scope.Project + "."
	case "choosing_workspace":
		title = "agent-bus: choose a workspace."
	case "awaiting_approval":
		title = "agent-bus: this join is waiting for operator approval."
	}
	lines := []string{title}
	number := 0
	for _, choice := range joined.Choices {
		lines = append(lines, choiceLines(&number, choice.Label, choice.Approver, choice.Command)...)
	}
	shown = strings.Join(append([]string{joined.Intent.ID, joined.Intent.State, scope.Project, scope.Role}, lines[1:]...), "\n")
	for _, role := range joined.FullRoles {
		lines = append(lines, role.Message) // A status line: no number, no tag (D134).
		if role.Command != "" {
			lines = append(lines, role.Command)
			if role.Approver == "operator" {
				lines = append(lines, operatorRuns)
			}
		}
	}
	return strings.Join(lines, "\n"), shown
}

func mintConflict(reply cli.Reply, joined joinResult) bool {
	switch reply.Code {
	case contract.CodeStateConflict:
		return true
	case contract.CodeChoiceRequired:
		return joined.Intent.State == "joined" && joined.Session == nil
	case contract.CodeForbidden:
		var data struct{ Capability string }
		return json.Unmarshal(reply.Data, &data) == nil && data.Capability == "base"
	}
	return false
}

func (s *supervisor) waitForMint(ctx context.Context, delay time.Duration) (string, error) {
	deadline := time.NewTimer(delay)
	defer deadline.Stop()
	ticker := time.NewTicker(s.second / 4)
	defer ticker.Stop()
	for {
		state, err := s.local.ReadConversation(s.conversation)
		if err != nil || state.Session != "" {
			return state.Session, err
		}
		select {
		case <-ctx.Done():
			return "", nil
		case <-deadline.C:
			state, err := s.local.ReadConversation(s.conversation)
			return state.Session, err
		case <-ticker.C:
		}
	}
}

func (s *supervisor) retryJoin(ctx context.Context, run call) (cli.Reply, string) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan cli.Reply, 1)
	go func() {
		defer close(done)
		done <- s.retry(ctx, s.cachedHeartbeat(), run)
	}()

	// Local acknowledgement can finish while a heartbeat is still in flight.
	ticker := time.NewTicker(s.second / 4)
	defer ticker.Stop()
	for {
		select {
		case reply := <-done:
			return reply, ""
		case <-ticker.C:
			state, err := s.local.ReadConversation(s.conversation)
			if err != nil || state.Session != "" {
				cancel()
				<-done
				return cli.Reply{Code: codeOf(cli.Reply{}, err)}, state.Session
			}
		}
	}
}

func (s *supervisor) pollJoin(ctx context.Context, intent string) (cli.Reply, error) {
	// An unpinned join can create a new intent after the waiting one is cancelled.
	var req cli.Request
	var err error
	if s.launch != "" {
		req, err = s.client.AttachLaunchPollRequest(ctx, s.conversation, intent)
	} else {
		req, err = cli.AttachPollRequest(s.conversation, intent)
	}
	if err != nil {
		return cli.Reply{}, err
	}
	return s.client.Call(ctx, req)
}

func (s *supervisor) live(ctx context.Context, session sessionView, timing intervals, nonce string) terminal {
	ctx, cancel := context.WithCancel(ctx)
	s.peer.tools.bind(ctx)
	defer s.peer.tools.bind(nil)
	failures := make(chan terminal)
	changes := make(chan expiry)
	var heartbeat, poll, readiness, questions *worker
	defer func() {
		cancel()
		for _, w := range []*worker{heartbeat, poll, readiness, questions} {
			if w != nil {
				w.stop()
			}
		}
	}()
	startHeartbeat := func(timing intervals) {
		heartbeat = startWorker(ctx, func(ctx context.Context) { s.heartbeat(ctx, timing, failures, changes) })
	}
	startHeartbeat(timing)
	current := timing // a copy: timing changes below
	s.timers.Store(&current)
	defer s.timers.Store(nil)
	if !s.confirm.checked && nonce != "" && session.launch == "" {
		s.confirm.handle = nonce // the enrolment nonce is the outstanding handle
	}
	// The server launch challenge proves this binding; it is re-read after
	// every binding and never prompts (AD-9, D102).
	var challenge string
	if session.launch != "" {
		var code contract.Code
		if challenge, code = s.launchChallenge(ctx, session, timing.heartbeat); code != "" {
			return terminal{code: code}
		}
	}

	var preferences preferenceCache
	check := func(timing intervals) {
		if err := s.local.CompareNonce(s.conversation, s.confirm.answer); err != nil {
			s.log.write("could not read the channel confirmation candidate.")
		}
		if s.confirm.confirmed {
			s.confirm.checked = true
			if readiness == nil && (session.launch == "" || challenge != "") {
				readiness = startWorker(ctx, func(ctx context.Context) {
					s.printWakesFor(ctx, session.ID, &preferences)
					s.readiness(ctx, session, timing, challenge)
				})
			}
		} else if !s.confirm.checked {
			// The process's one prompt (D102), unless this check accepted the
			// outstanding enrolment nonce. A binding that ends before the
			// prompt is sent leaves it to the next binding's first check.
			s.confirm.handle = s.prompt(ctx)
			s.confirm.checked = s.confirm.handle != "" || ctx.Err() == nil
		}
	}
	check(timing)
	if err := s.client.RecoverHandoverConfirms(ctx); err != nil {
		s.log.write("could not recover handover confirmations.")
	}
	// The poller lives for the whole binding: it keeps the presented and
	// hinted deliveries, and reads changed timers through s.timers.
	initial := timing
	poll = startWorker(ctx, func(ctx context.Context) { s.poll(ctx, session, initial, failures, &preferences) })
	if session.Seat != nil { // One reader per seated binding, outside the readiness gate (D126).
		questions = startWorker(ctx, func(ctx context.Context) { s.relayQuestions(ctx, *session.Seat, initial) })
	}
	// Confirmation is a local file handoff and is independent of refresh.
	ticker := time.NewTicker(s.second / 4)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return terminal{}
		case end := <-failures:
			return end
		case next := <-changes:
			// Changed timers (AD-10): stop heartbeat and readiness before their
			// replacements start, so no heartbeat doubles; a restarted readiness
			// reporter reports at once, so no report is dropped. The poller
			// keeps running and picks the new timers up from s.timers.
			for _, w := range []*worker{heartbeat, readiness} {
				if w != nil {
					w.stop()
				}
			}
			heartbeat, readiness = nil, nil
			timing = s.makeIntervals(next)
			current := timing
			s.timers.Store(&current)
			startHeartbeat(timing)
			check(timing)
		case <-ticker.C:
			check(timing)
		}
	}
}

type worker struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func startWorker(ctx context.Context, run func(context.Context)) *worker {
	ctx, cancel := context.WithCancel(ctx)
	w := &worker{cancel, make(chan struct{})}
	go func() {
		defer close(w.done)
		run(ctx)
	}()
	return w
}

func (w *worker) stop() {
	w.cancel()
	<-w.done
}

type call func(context.Context) (cli.Reply, error)

func replayable(client attachClient, fresh call) call {
	var attempt string
	return func(ctx context.Context) (cli.Reply, error) {
		var reply cli.Reply
		var err error
		if attempt == "" {
			reply, err = fresh(ctx)
		} else {
			reply, err = client.ReplayAttempt(ctx, attempt)
		}
		// A before-write failure has no attempt on a first call.
		if !transient(codeOf(reply, err)) {
			attempt = ""
		} else if len(reply.Attempt) != 0 {
			_ = json.Unmarshal(reply.Attempt, &attempt)
		}
		return reply, err
	}
}

func transient(code contract.Code) bool {
	return code == contract.CodeBusUnreachable || code == contract.CodeOutcomeUnknown
}

func (s *supervisor) retry(ctx context.Context, delay time.Duration, run call, retryCodes ...contract.Code) cli.Reply {
	var episode bool
	for ctx.Err() == nil {
		reply, err := run(ctx)
		if ctx.Err() != nil {
			break
		}
		code := codeOf(reply, err)
		if !transient(code) && !slices.Contains(retryCodes, code) {
			reply.Code = code
			return reply
		}
		s.logTransport(ctx, &episode, code)
		if !wait(ctx, max(delay, time.Duration(reply.RetryAfter)*s.second)) {
			break
		}
	}
	return cli.Reply{}
}

func (s *supervisor) logTransport(ctx context.Context, episode *bool, code contract.Code) {
	if !*episode && ctx.Err() == nil {
		s.log.write(string(code) + ", retrying.")
	}
	*episode = true
}

func reportFailure(ctx context.Context, failures chan<- terminal, end terminal) {
	select {
	case failures <- end:
	case <-ctx.Done():
	}
}

func sessionFailure(code contract.Code) bool {
	switch code {
	case contract.CodeSessionExpired, contract.CodeNotMember, contract.CodeUnauthenticated, contract.CodeCredentialMissing:
		return true
	}
	return false
}
