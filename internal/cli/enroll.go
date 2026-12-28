package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/wake/instructions"
)

type enrollSleeperKey struct{}

// WithEnrollSleeper is N3's timing seam: advance its injected clock without
// real sleeps. Production waits remain cancellable through the command context.
func WithEnrollSleeper(ctx context.Context, sleep func(context.Context, time.Duration) error) context.Context {
	return context.WithValue(ctx, enrollSleeperKey{}, sleep)
}

func enrollSleep(ctx context.Context, d time.Duration) error {
	if sleep, ok := ctx.Value(enrollSleeperKey{}).(func(context.Context, time.Duration) error); ok {
		return sleep(ctx, d)
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type enrollChoice struct {
	Label    string  `json:"label"`
	Command  *string `json:"command"`
	Approver string  `json:"approver"`
}

type enrollIntent struct {
	ID    string     `json:"id"`
	State string     `json:"state"`
	Scope *JoinScope `json:"scope"`
}

// enrollFullRole is the server's reason for a role that is not on the menu.
type enrollFullRole struct {
	Project  string `json:"project"`
	Role     string `json:"role"`
	Limit    int    `json:"limit"`
	Holders  int    `json:"holders"`
	Message  string `json:"message"`
	Command  string `json:"command"`
	Approver string `json:"approver"`
}

type enrollJoin struct {
	Intent  *enrollIntent
	Choices []enrollChoice
	// FullRoles is nil when an older server sent no list (R2-8).
	FullRoles *[]enrollFullRole `json:"full_roles"`
	Policy    *struct {
		Digest string
		Policy struct {
			Project string
			Role    struct{ Role, Instructions string }
		}
	}
}

type enrollData struct {
	Conversation string              `json:"conversation_ref"`
	Boundary     string              `json:"boundary"`
	Actor        string              `json:"actor"`
	Intent       *enrollIntent       `json:"intent"`
	Session      *string             `json:"session"`
	Choices      []enrollChoice      `json:"choices"`
	Waits        []enrollWait        `json:"waits,omitempty"`
	FullRoles    *[]enrollFullRole   `json:"full_roles,omitempty"`
	Instructions *enrollInstructions `json:"instructions,omitempty"`
	Waited       int                 `json:"waited_seconds"`
	Next         *string             `json:"next_command"`
	Seat         *string             `json:"seat,omitempty"`
}

// enrollWait is a status entry of the server's menu: it has no command, so it
// is not a choice (D134).
type enrollWait struct {
	Message string `json:"message"`
}

type enrollInstructions struct {
	Project string `json:"project"`
	Role    string `json:"role"`
	Digest  string `json:"digest"`
	Quoted  string `json:"quoted"`
}

func enrollAdvance(ctx context.Context, opts map[string]string, stdin io.Reader) (contract.Result, error) {
	// Validate before reading local configuration, including on an unconfigured host.
	if _, err := enrollOptions(opts); err != nil {
		return contract.Result{}, err
	}
	local, err := DefaultLocal()
	if err != nil {
		return contract.Result{}, err
	}
	local.markParticipant("enroll.advance")
	return NewClient(local, nil).EnrollAdvance(ctx, opts, stdin)
}

func enrollOptions(opts map[string]string) (int, error) {
	seconds := 0
	var err error
	if value, ok := opts["wait"]; ok {
		seconds, err = strconv.Atoi(value)
	}
	if err != nil || seconds < 0 || seconds > 30 || !conversationRef.Pattern.MatchString(opts["conversation"]) ||
		opts["project"] != "" && !slugShape.Pattern.MatchString(opts["project"]) ||
		opts["role"] != "" && !slugShape.Pattern.MatchString(opts["role"]) ||
		opts["digest"] != "" && !hexDigest.Pattern.MatchString(opts["digest"]) {
		cmd, _ := commandFor("enroll.advance")
		return 0, usage(cmd)
	}
	return seconds, nil
}

// EnrollAdvance advances only a first join; attach owns session continuity.
func (c *Client) EnrollAdvance(ctx context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
	seconds, err := enrollOptions(opts)
	if err != nil {
		return contract.Result{}, err
	}
	conversation := opts["conversation"]
	state, err := c.local.ReadConversation(conversation)
	if err != nil {
		return contract.Result{}, err
	}
	flags, current := JoinScope{Project: opts["project"], Role: opts["role"]}, &JoinScope{Project: state.Project, Role: state.Role}
	// A join has already started for this conversation: a role that is not
	// known is asked for, never defaulted (the first call alone defaults to worker).
	requested, known := flags, state.Intent != ""
	if state.Session != "" {
		if scopeConflict(requested, current) {
			// A live session in another scope: no command changes it for the caller.
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
		st, err := c.local.loadBearers()
		if err != nil {
			return contract.Result{}, err
		}
		entry, _ := st.sessionFor(conversation)
		result, err := c.enrollSession(ctx, conversation, state.Session, 0)
		refusal, refused := errors.AsType[*contract.Refusal](err)
		if !refused {
			return result, err
		}
		raw, _ := refusal.Data.(json.RawMessage)
		if !sessionRetired(refusal.Code, raw) {
			return result, err
		}
		// The bus retired this session for good (A-6). Clear exactly the binding
		// that was refused and enrol fresh, so the printed command cannot loop.
		if err := c.local.dropSession(st.tuple(), entry); err != nil {
			return contract.Result{}, err
		}
		if state, err = c.local.ReadConversation(conversation); err != nil {
			return contract.Result{}, err
		}
		var held struct {
			Fresh bool `json:"fresh_conversation"`
		}
		_ = json.Unmarshal(raw, &held)
		// A newer binding is not the one refused, and a held conversation
		// would refuse the fresh join too: the agent needs a new one.
		if state.Session != "" || held.Fresh {
			return contract.Result{}, refusal
		}
	}
	// Requested scope (AD-8): each flag, else what this conversation last asked for.
	remembered, started, err := c.local.selectEnrollRequest(conversation)
	if err != nil {
		return contract.Result{}, err
	}
	// The worker shortcut (D133) is only for a fresh or demonstrably unscoped
	// join: no --digest; no request file and no cancel marker, so no project or
	// role was ever named (the last named scope lives in that file, and this
	// run's flags are recorded only below); and no saved scope, so a known join
	// is the unscoped menu that attach's first join opened. A marker keeps
	// named_role: a worker command handed back over it would replace that role.
	shortcut := opts["digest"] == "" && !started && state.Project == "" && state.Role == ""
	if flags != (JoinScope{}) {
		// Recorded even when this request is refused for a pending join in another scope.
		if err := c.local.nameEnrollScope(conversation, flags); err != nil {
			return contract.Result{}, err
		}
	}
	// A request, or the marker a cancel left in its place, also means a join was started.
	known = known || started
	if requested.Project == "" {
		requested.Project = remembered.Project
	}
	if requested.Role == "" {
		requested.Role = remembered.Role
	}
	local := false
	// place compares the request with the saved state. It runs again after the
	// replays of step 2, which can change that state.
	place := func() error {
		current = &JoinScope{Project: state.Project, Role: state.Role}
		// A remembered request for another scope than the saved one was not made
		// for that join: the saved scope may be an offer, so the read below decides.
		local = state.Project != "" && scopeConflict(requested, current)
		kept := state.Intent == "" && state.Pending && c.local.keptAcknowledgementOnly(conversation)
		offer := state.Intent != "" && (remembered == (JoinScope{}) || scopeConflict(remembered, current))
		// A join in the requested scope whose reply was lost can be the current one:
		// the read below decides, or no run could continue it (D117).
		var lost *JoinScope
		if local {
			lost = c.local.unansweredJoin(conversation, requested)
		}
		if local && !offer && !kept && lost == nil {
			return enrollConflict(conversation, *current, state.Intent)
		}
		if lost != nil && state.Intent == "" {
			// No join has a saved intent: the run sends the lost join again, not another one.
			state.Project, state.Role, current = lost.Project, lost.Role, lost
		}
		if kept {
			// Only an acknowledgement kept for recovery names that scope: there is
			// no join to continue, and none is started or retried in its scope.
			state.Project, state.Role = "", ""
		}
		// The last named scope (D107): a run neither sends nor completes a join in
		// another project or role than the last named, and replays no
		// acknowledgement for it. Naming the scope in this run has just recorded it.
		acting := requested
		if lost != nil {
			acting = *lost
		} else if state.Project != "" && !offer {
			acting = *current
		}
		_, err := c.local.NamedRoleConflict(conversation, acting)
		return err
	}
	if err := place(); err != nil {
		return contract.Result{}, err
	}
	// Recorded before the first request, so it survives whatever interrupts the
	// run. Only a request that would replace an earlier one waits for a known
	// intent to be read: looking at an offer or at a join in another scope
	// must not replace what the caller asked for.
	rerun := ""
	record := func() (err error) {
		if requested != remembered {
			// A selection whose file changed since it was read is dropped for the flags alone.
			requested, err = c.local.saveEnrollRequest(conversation, remembered, requested, flags)
			remembered = requested
		}
		rerun = enrollCommand(conversation, requested)
		return err
	}
	// A first request that differs from the saved scope waits too: only an offer saves it.
	if state.Intent == "" || remembered == (JoinScope{}) && !local {
		if err := record(); err != nil {
			return contract.Result{}, err
		}
	}
	rerun = enrollCommand(conversation, requested)
	// Step 2 (retained acknowledgement replay): WP04. A saved acknowledgement
	// belongs to the pending join: when that join's scope conflicts with the
	// request, the read below refuses first and the attempt stays for "continue".
	var reply Reply
	followed, over := false, false
	if !(local && state.Intent != "") {
		if result, handled, err := c.enrollRecover(ctx, conversation, rerun, requested, &reply); handled {
			return result, err
		}
		if state, err = c.local.ReadConversation(conversation); err != nil {
			return contract.Result{}, err
		}
		if state.Session != "" {
			if scopeConflict(requested, &JoinScope{Project: state.Project, Role: state.Role}) {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
			}
			return c.enrollSession(ctx, conversation, state.Session, 0)
		}
		// A replay showed that the run's join is over, and no entry names another:
		// the run ends at that reply. A join that names none could replace another
		// client's join (D117).
		if over = reply.Code != "" && state.Intent == ""; !over {
			if err := place(); err != nil {
				return contract.Result{}, err
			}
		}
	}
	switch {
	case over:
	case state.Intent != "":
		if reply, err = c.enrollPinned(ctx, conversation, state.Intent, false, ""); err == nil {
			reply, followed, err = c.enrollFollow(ctx, conversation, state.Intent, reply, requested)
		}
		if ended, open := joinFacts(reply); err == nil && local && reply.Code == contract.CodeStateConflict && open == "" && ended.ID == "" {
			// The saved join is in another scope, so step 2 didn't replay its
			// acknowledgement, and the bus says nothing about it. It can have a session.
			err = enrollConflict(conversation, *current, state.Intent)
		}
	default:
		// The first join stays unscoped on the wire, so enrol and attach converge.
		var scope *JoinScope
		if state.Pending && state.Project != "" {
			scope = current
		}
		reply, err = c.EnrollJoin(ctx, conversation, scope, "")
	}
	start := c.clock.Now()
	deadline := start.Add(time.Duration(seconds) * time.Second)
	waitCtx, cancelWait := context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
	defer cancelWait()
	waited := 0
	// The check of a followed join takes the place of the workspace step, so
	// that the run stays within 5 requests.
	menuSent, workspaceSent, ackSent := false, followed, false
	var waiting []byte
	own := state.Intent
	for {
		if err != nil {
			return contract.Result{}, err
		}
		var joined enrollJoin
		var warnings []contract.Warning
		_ = json.Unmarshal(reply.Data, &joined)
		terminal := joined.Intent != nil && (joined.Intent.State == "cancelled" || joined.Intent.State == "expired" || joined.Intent.State == "superseded")
		conflict := !terminal && joined.Intent != nil && scopeConflict(requested, joined.Intent.Scope)
		if joined.Intent != nil && joined.Intent.State == "offered" {
			// An offer is answered by its own commands and never replaces the
			// request; a first request is saved, so declining keeps it.
			if remembered == (JoinScope{}) {
				if err := record(); err != nil {
					return contract.Result{}, err
				}
			}
			return contract.Result{}, enrollOffer(conversation, *joined.Intent, reply, conflict)
		}
		// R2-3: no success or refusal for a join in another scope is passed on.
		if conflict {
			if joined.Intent.State == "joined" {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
			}
			id := joined.Intent.ID
			if contract.Status(reply.Code) != "ok" && id != own {
				id = "" // It can be another client's join: no command to cancel it (D117).
			}
			return contract.Result{}, enrollConflict(conversation, *joined.Intent.Scope, id)
		}
		if joined.Intent != nil && contract.Status(reply.Code) == "ok" {
			own = joined.Intent.ID
		}
		// A menu inside a refusal is shown like any other menu, never as the server
		// wrote it. Another join's menu can be another client's: it isn't answered
		// (D117), and is shown only when it refused this run's own answer (D107).
		menu := terminal || joined.Intent != nil && joined.Intent.State == "available" && len(joined.Choices) > 0 && (joined.Intent.ID == own || menuSent)
		if contract.Status(reply.Code) != "ok" && !((reply.Code == contract.CodeStateConflict || reply.Code == contract.CodeChoiceRequired) && menu) {
			return contract.Result{}, enrollRefusal(reply, rerun)
		}
		if err := record(); err != nil {
			return contract.Result{}, err
		}
		if json.Unmarshal(reply.Data, &joined) != nil || joined.Intent == nil {
			return contract.Result{}, contract.Refuse(contract.CodeResponseInvalid)
		}
		if joined.Intent.State == "joined" {
			state, err = c.local.ReadConversation(conversation)
			if err != nil {
				return contract.Result{}, err
			}
			if state.Session == "" || !producedBy(reply, state) {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithCommand(rerun)
			}
			return c.enrollSession(ctx, conversation, state.Session, waited)
		}
		data := enrollData{Conversation: conversation, Actor: "agent", Intent: joined.Intent, Choices: []enrollChoice{}, Waited: waited, Next: &rerun}
		changed := waiting != nil && !bytes.Equal(waiting, enrollWaitingView(joined))
		switch joined.Intent.State {
		case "available":
			// Only the first call for a conversation may default to worker. A
			// --digest run never defaults (R2-1), and at a known intent a missing
			// role was lost, so the caller chooses: no command would be safe to repeat.
			first := opts["digest"] == "" && !known
			// D134: a run that names nothing, with no --digest and no remembered
			// request or marker, is asked for the project, even the only open one.
			ask := opts["digest"] == "" && flags == (JoinScope{}) && !started
			scope, unpublished := enrollMenu(&data, joined, requested, first, shortcut && joined.Intent.Scope == nil, ask)
			if unpublished {
				warnings = []contract.Warning{{Code: contract.WarnScopeNotFound}}
			}
			if scope != nil && !changed && !menuSent {
				// The menu may fill in a project the run did not name (D107).
				if _, err := c.local.NamedRoleConflict(conversation, *scope); err != nil {
					return contract.Result{}, err
				}
				if requested.Role == "" {
					// The default is named (D107): saved before the join is
					// sent, so every command handed for it says worker.
					requested = *scope
					if err := record(); err != nil {
						return contract.Result{}, err
					}
					if requested != *scope {
						data.Next = nil
						break
					}
				}
				menuSent = true
				reply, err = c.EnrollJoin(ctx, conversation, scope, joined.Intent.ID)
				continue
			}
		case "choosing_workspace":
			data.Boundary, data.Actor = "workspace", "operator"
			if !workspaceSent && !changed && joined.Intent.Scope != nil {
				workspaceSent = true
				reply, err = c.enrollPinned(ctx, conversation, joined.Intent.ID, true, "")
				continue
			}
		case "awaiting_approval":
			data.Boundary, data.Actor = "approval", "operator"
		case "awaiting_acknowledgement":
			if joined.Policy == nil {
				return contract.Result{}, contract.Refuse(contract.CodeResponseInvalid)
			}
			data = enrollAcknowledgement(joined, conversation, rerun, waited)
			command := *data.Next
			policy := joined.Policy
			if opts["digest"] != "" && !ackSent && !changed {
				if opts["digest"] != policy.Digest {
					return contract.Result{}, contract.Refuse(contract.CodeAcknowledgementRequired).WithData(data).WithCommand(command)
				}
				ackSent = true
				reply, err = c.Acknowledge(ctx, conversation, joined.Intent.ID, policy.Digest, nil)
				if err == nil && reply.Code == contract.CodeChoiceRequired {
					reply, err = c.enrollPinned(ctx, conversation, joined.Intent.ID, false, "")
					// Re-present once; never acknowledge a replacement policy in this run.
					if err == nil && contract.Status(reply.Code) == "ok" {
						var current enrollJoin
						if json.Unmarshal(reply.Data, &current) == nil && current.Intent != nil && current.Intent.State == "awaiting_acknowledgement" && !scopeConflict(requested, current.Intent.Scope) {
							data := enrollAcknowledgement(current, conversation, rerun, waited)
							return contract.Result{}, contract.Refuse(contract.CodeAcknowledgementRequired).WithData(data).WithCommand(*data.Next)
						}
					}
				}
				continue
			}
		case "cancelled", "expired", "superseded":
			data.Boundary = "restart"
			scope := requested
			if ended := joined.Intent.Scope; ended != nil && !scopeConflict(requested, ended) {
				scope = *ended
			}
			command := enrollCommand(conversation, scope)
			if value := opts["wait"]; value != "" {
				command += " --wait " + value
			}
			data.Next = &command
		default:
			return contract.Result{}, contract.Refuse(contract.CodeChoiceRequired).WithData(json.RawMessage(reply.Data)).WithCommand(reply.Command)
		}
		if data.Actor == "operator" {
			for _, choice := range joined.Choices {
				if choice.Command == nil { // A status entry, whoever it is for: the agent's "Wait for approval" too.
					data.Waits = append(data.Waits, enrollWait{choice.Label})
				} else if choice.Approver == "operator" {
					data.Choices = append(data.Choices, choice)
				}
			}
		}
		if (data.Boundary == "approval" || data.Boundary == "workspace") && !changed && seconds > 0 && c.clock.Now().Add(time.Second).Compare(deadline) <= 0 {
			waiting = enrollWaitingView(joined)
			if err = enrollSleep(waitCtx, time.Second); err != nil {
				if ctx.Err() != nil {
					return contract.Result{}, contract.Refuse(contract.CodeInterrupted)
				}
				data.Waited = seconds
				return contract.Result{Code: contract.CodeOK, Data: data, Warnings: warnings}, nil
			}
			// The wait deadline bounds sleep; an in-flight poll keeps its request budget.
			waited = int(c.clock.Now().Sub(start) / time.Second)
			reply, err = c.enrollPinned(ctx, conversation, joined.Intent.ID, data.Boundary == "workspace", "")
			continue
		}
		return contract.Result{Code: contract.CodeOK, Data: data, Warnings: warnings}, nil
	}
}

func enrollAcknowledgement(joined enrollJoin, conversation, rerun string, waited int) enrollData {
	p := joined.Policy
	command := rerun + " --digest " + p.Digest
	return enrollData{Conversation: conversation, Boundary: "acknowledgement", Actor: "agent", Intent: joined.Intent, Choices: []enrollChoice{{"Acknowledge the presented instructions", &command, "agent"}}, Waited: waited, Next: &command,
		Instructions: &enrollInstructions{p.Policy.Project, p.Policy.Role.Role, p.Digest, instructions.Quote(p.Policy.Role.Role, p.Policy.Project, p.Policy.Role.Instructions)}}
}

func enrollWaitingView(joined enrollJoin) []byte {
	raw, _ := json.Marshal(joined)
	return raw
}

// enrollPinned sends the request that reads or continues one join. It names
// the join in from_intent, so it never starts a join or replaces another
// client's (D117). In the workspace step it carries the choice of the mapped
// clone. source is the attempt reference of the entry whose credential the
// request takes; without it, that is the entry that names the join.
func (c *Client) enrollPinned(ctx context.Context, conversation, intent string, workspace bool, source string) (Reply, error) {
	request, err := joinRequest(conversation, nil, intent, "", "", true, map[bool]string{true: "use_approved_clone"}[workspace])
	if err != nil {
		return Reply{}, err
	}
	reply, err := c.executeWrite(ctx, writeCommand{Request: request, Options: map[string]string{"join-entry": source}})
	var view membershipView
	_ = json.Unmarshal(reply.Data, &view)
	if moved := view.Intent.State == "awaiting_approval" || view.Intent.State == "awaiting_acknowledgement"; workspace && err == nil &&
		reply.Code == contract.CodeChoiceRequired && view.Intent.ID == intent && moved {
		// The clone was approved, so the join left the workspace step: read it once without the choice.
		return c.enrollPinned(ctx, conversation, intent, false, source)
	}
	return reply, err
}

// enrollFollow continues with the join that is current on the bus (D117,
// agent-bus#298). refused is the reply to the read of the join that polled
// names. If it names another open join, or the polled join in the workspace
// step, one pinned request checks that this join is ours. Its credential
// comes from the entry that names the join; or else from the newest
// unanswered first session.join with the join's scope, which a lost reply
// leaves; or else from the polled entry. If the bus answers the check with
// choice_required or state_conflict, or the source is gone by then, the first
// refusal stays. Any other reply is the run's.
func (c *Client) enrollFollow(ctx context.Context, conversation, polled string, refused Reply, requested JoinScope) (Reply, bool, error) {
	_, open := joinFacts(refused)
	var view membershipView
	_ = json.Unmarshal(refused.Data, &view)
	workspace := view.Intent.State == "choosing_workspace"
	if refused.Status == "ok" || open == "" || open == polled && !workspace {
		return refused, false, nil
	}
	// A join in another scope is neither followed nor continued (D107).
	if scope := view.Intent.Scope; scope != nil {
		if scopeConflict(requested, scope) {
			return refused, false, nil
		}
		if _, err := c.local.NamedRoleConflict(conversation, *scope); err != nil {
			return refused, false, err
		}
	}
	st, err := c.local.loadBearers()
	if err != nil {
		return refused, false, err
	}
	source, lost := "", ""
	for _, p := range st.Pending {
		a, err := c.local.readAttempt(p.Attempt)
		if err == nil && a.Operation == "session.join" && a.Created >= lost && p.matchesJoin(&conversation, nil, nil) && sameScope(p.Scope, view.Intent.Scope) {
			source, lost = p.Attempt, a.Created
		} else if source == "" && p.matchesJoin(&conversation, &polled, nil) {
			source = p.Attempt
		}
	}
	if slices.ContainsFunc(st.Pending, func(p pendingEntry) bool { return p.matchesJoin(&conversation, &open, nil) }) {
		source = ""
	} else if source == "" {
		return refused, false, nil
	}
	reply, err := c.enrollPinned(ctx, conversation, open, workspace, source)
	if errors.Is(err, errAttemptGone) || err == nil && (reply.Code == contract.CodeChoiceRequired || reply.Code == contract.CodeStateConflict) {
		return refused, false, nil
	}
	return reply, true, err
}

func enrollRefusal(reply Reply, rerun string) *contract.Refusal {
	command := reply.Command
	if reply.Code == contract.CodeOutcomeUnknown {
		command = rerun
	}
	refusal := contract.Refuse(reply.Code).WithCommand(command).WithScope(reply.Scope)
	if len(reply.Data) > 0 {
		refusal.Data = json.RawMessage(reply.Data)
	}
	refusal.RetryAfter = reply.RetryAfter
	return refusal
}

// producedBy reports whether saved is the session that the joined reply names:
// its id, project and role. The saved entry is read after the reply was
// stored, and another actor can have left that session and joined another
// project or role since; that session is not this run's to return.
func producedBy(reply Reply, saved Conversation) bool {
	var view membershipView
	if json.Unmarshal(reply.Data, &view) != nil || view.Session == nil {
		return false
	}
	return saved.Session == view.Session.ID && saved.Project == view.Session.Project && saved.Role == view.Session.Role
}

func (c *Client) enrollSession(ctx context.Context, conversation, session string, waited int) (contract.Result, error) {
	before, err := c.local.loadBearers()
	if err != nil {
		return contract.Result{}, err
	}
	// A session exists, so the remembered request has done its work. Each run
	// retries a removal that failed; the failure does not hide the session.
	_ = c.local.clearEnrollRequest(conversation)
	reply, err := c.Call(ctx, Request{Operation: "wake.status", Conversation: conversation})
	if err != nil {
		return contract.Result{}, err
	}
	rerun := enrollCommand(conversation, JoinScope{})
	if contract.Status(reply.Code) != "ok" {
		return contract.Result{}, enrollRefusal(reply, rerun)
	}
	var status struct {
		Sessions []struct {
			Session   string
			Readiness *struct {
				Value *string
				Fresh bool
			}
		}
	}
	if json.Unmarshal(reply.Data, &status) != nil {
		return contract.Result{}, contract.Refuse(contract.CodeResponseInvalid)
	}
	data := enrollData{Conversation: conversation, Boundary: "channel", Actor: "agent", Session: &session, Choices: []enrollChoice{}, Waited: waited}
	// The agent's name is the seat saved with this session's bearer; wake.status rows carry none.
	if saved, ok := before.sessionFor(conversation); ok && saved.Session == session && saved.Seat != "" {
		data.Seat = &saved.Seat
	}
	for _, s := range status.Sessions {
		if s.Session != session {
			continue
		}
		// The session is live, so what other first joins left can go (D117). A
		// clean-up that fails doesn't change the result; the next run repeats it.
		_ = c.dropFirstJoins(&before, conversation, session, "", "")
		if s.Readiness != nil && s.Readiness.Value != nil && *s.Readiness.Value == "ready" && s.Readiness.Fresh {
			data.Boundary, data.Actor = "ready", "none"
		}
	}
	if data.Boundary == "channel" {
		command := "agent-bus attach --conversation " + conversation + " --channel-nonce <from the prompt>"
		data.Choices = append(data.Choices, enrollChoice{"Confirm the wake channel", &command, "agent"})
	}
	// The session's own read may say its instructions are stale: pass it on as received (AD-5).
	result := contract.Result{Code: contract.CodeOK, Data: data}
	for _, w := range reply.Warnings {
		result.Warnings = append(result.Warnings, contract.Warning{Code: w.Code, Command: w.Command, Message: w.Message})
	}
	return result, nil
}

// enrollMenu fills the project or role boundary from the server's menu and
// returns the scope to answer it with, if the requested one is open. It also
// reports a named project or role that the server lists as neither open nor full.
// A project's lead is vacant while the menu offers it (D133): the project is
// labelled so, its role choice lists lead first and nothing is defaulted. With
// shortcut, a command handed back for a project whose lead is not vacant names
// worker when worker is open; the run itself still sends no join for it.
// With ask, the only open project is not taken for the caller (D134): the run
// stops at project, with one project or several, and selects nothing. The server's entries that have no
// command are status entries: they go to data.Waits, never to the choices.
func enrollMenu(data *enrollData, joined enrollJoin, requested JoinScope, defaultWorker, shortcut, ask bool) (*JoinScope, bool) {
	matches := func(scope JoinScope) bool { return !scopeConflict(requested, &scope) }
	var offers []enrollChoice
	var scopes []JoinScope
	projects, open := map[string]bool{}, map[JoinScope]bool{}
	known := false
	for _, choice := range joined.Choices {
		if choice.Command == nil {
			if choice.Approver == "agent" {
				data.Waits = append(data.Waits, enrollWait{choice.Label})
			}
			continue
		}
		args := strings.Fields(*choice.Command)
		if len(args) < 2 {
			continue
		}
		inv, err := parseArgs(args[1:])
		if err != nil || inv.operation != "session.join" || len(inv.values["project"]) == 0 || len(inv.values["role"]) == 0 {
			continue
		}
		scope := JoinScope{Project: inv.values["project"][0], Role: inv.values["role"][0]}
		offers, scopes = append(offers, choice), append(scopes, scope)
		projects[scope.Project], open[scope] = true, true
		known = known || matches(scope)
	}
	full := []enrollFullRole{}
	if joined.FullRoles != nil {
		for _, role := range *joined.FullRoles {
			if matches(JoinScope{Project: role.Project, Role: role.Role}) {
				full = append(full, role)
			}
		}
	}
	project, role := requested.Project, requested.Role
	asked := ask && project == ""
	if project == "" && len(projects) == 1 && !asked {
		for p := range projects {
			project = p
		}
	}
	data.Boundary = "role"
	if project == "" {
		data.Boundary = "project"
	}
	lead := func(p string) JoinScope { return JoinScope{Project: p, Role: "lead"} }
	vacant := func(p string) bool { return open[lead(p)] }
	worker := JoinScope{Project: project, Role: "worker"}
	if role == "" && (asked || !defaultWorker || data.Boundary == "role" && vacant(project)) {
		data.Next = nil
		if shortcut && data.Boundary == "role" && !vacant(project) && open[worker] {
			command := enrollCommand(data.Conversation, worker)
			data.Next = &command
		}
	} else if role == "" {
		role = "worker"
	}
	var selected *JoinScope
	var above []enrollChoice
	seen := map[string]bool{}
	for i, scope := range scopes {
		// Only the requested scope is offered: another role's command would replace the request.
		if project != "" && scope.Project != project || !matches(scope) {
			continue
		}
		if scope.Project == project && scope.Role == role {
			chosen := scope
			selected = &chosen
		}
		choice := enrollChoice{scope.Project, nil, "agent"}
		top := false
		if data.Boundary == "role" {
			choice.Label = offers[i].Label
			if top = requested.Role == "" && scope == lead(scope.Project); top {
				choice.Label = "Lead " + scope.Project + " (vacant)"
			}
		} else {
			if scope.Role = requested.Role; vacant(scope.Project) {
				choice.Label += " (lead vacant)"
			} else if scope.Role == "" && shortcut && open[JoinScope{Project: scope.Project, Role: "worker"}] {
				scope.Role = "worker"
			}
		}
		command := enrollCommand(data.Conversation, scope)
		if choice.Command = &command; seen[command] {
			continue
		}
		seen[command] = true
		if top {
			above = append(above, choice)
		} else {
			data.Choices = append(data.Choices, choice)
		}
	}
	// Never nil: with the wait gone, a menu can hold no choice at all (D134).
	data.Choices, data.FullRoles = append(append([]enrollChoice{}, above...), data.Choices...), &full
	named := requested != JoinScope{}
	return selected, joined.FullRoles != nil && named && !known && len(full) == 0
}

// operatorRunsLine follows a command that only the operator may run (D126),
// in the same words as the wake menu.
const operatorRunsLine = "The operator runs this with `!`."

func renderEnroll(w io.Writer, reply Reply, exit int) int {
	var decoded struct {
		Data     enrollData
		Warnings []Warning
		NextStep *struct{ Command string } `json:"next_step"`
	}
	_ = json.Unmarshal(reply.Raw, &decoded)
	var text strings.Builder
	status := contract.Message(reply.Code)
	if decoded.Data.Boundary != "" {
		status = decoded.Data.Boundary
	}
	fmt.Fprintf(&text, "%s: %s\n", reply.Code, status)
	if decoded.Data.Seat != nil {
		fmt.Fprintf(&text, "Agent name: %s\n", *decoded.Data.Seat)
	}
	for _, warning := range decoded.Warnings {
		printWarning(&text, warning)
	}
	if decoded.Data.Instructions != nil {
		fmt.Fprintln(&text, decoded.Data.Instructions.Quoted)
	}
	// D134: no line carries an approver tag. A line with a command names who
	// runs it when that is the operator; a line without one is a status line.
	line := func(label, approver string, command *string) {
		if command == nil {
			fmt.Fprintln(&text, label)
			return
		}
		fmt.Fprintf(&text, "%s: %s\n", label, *command)
		if approver == "operator" {
			fmt.Fprintln(&text, operatorRunsLine)
		}
	}
	for _, choice := range decoded.Data.Choices {
		line(choice.Label, choice.Approver, choice.Command)
	}
	for _, wait := range decoded.Data.Waits {
		line(wait.Message, "", nil)
	}
	if full := decoded.Data.FullRoles; full != nil {
		for _, role := range *full {
			line(role.Message, role.Approver, &role.Command)
		}
	}
	if decoded.Data.Next != nil {
		fmt.Fprintln(&text, *decoded.Data.Next)
	} else if decoded.NextStep != nil && decoded.NextStep.Command != "" {
		fmt.Fprintln(&text, decoded.NextStep.Command)
	}
	return writeOutput(w, []byte(text.String()), exit)
}
