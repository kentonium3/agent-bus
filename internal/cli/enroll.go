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

type enrollJoin struct {
	Intent  *enrollIntent
	Choices []enrollChoice
	Policy  *struct {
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
	Instructions *enrollInstructions `json:"instructions,omitempty"`
	Waited       int                 `json:"waited_seconds"`
	Next         *string             `json:"next_command"`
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
		opts["digest"] != "" && (!hexDigest.Pattern.MatchString(opts["digest"]) || opts["project"] != "" || opts["role"] != "") {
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
	rerun := "agent-bus enroll advance --conversation " + conversation
	state, err := c.local.ReadConversation(conversation)
	if err != nil {
		return contract.Result{}, err
	}
	if state.Project != "" && (opts["project"] != "" && opts["project"] != state.Project || opts["role"] != "" && opts["role"] != state.Role) {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithCommand(rerun)
	}
	var reply Reply
	followed, over := false, false
	if state.Session == "" {
		// Step 2 (retained acknowledgement replay). Its replies can change the
		// store, so the conversation is read again.
		if result, handled, err := c.enrollRecover(ctx, conversation, rerun, &reply); handled {
			return result, err
		}
		if state, err = c.local.ReadConversation(conversation); err != nil {
			return contract.Result{}, err
		}
		// A replay showed that the run's join is over, and no entry names another:
		// the run ends at that reply. A join that names none could replace another
		// client's join (D117).
		over = reply.Code != "" && state.Intent == ""
	}
	if state.Session != "" {
		return c.enrollSession(ctx, conversation, state.Session, 0)
	}
	switch {
	case over:
	case state.Intent != "":
		if reply, err = c.enrollPinned(ctx, conversation, state.Intent, false, ""); err == nil {
			reply, followed, err = c.enrollFollow(ctx, conversation, state.Intent, reply)
		}
	default:
		var scope *JoinScope
		if state.Pending && state.Project != "" {
			scope = &JoinScope{Project: state.Project, Role: state.Role}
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
	for {
		if err != nil {
			return contract.Result{}, err
		}
		var joined enrollJoin
		_ = json.Unmarshal(reply.Data, &joined)
		terminal := joined.Intent != nil && (joined.Intent.State == "cancelled" || joined.Intent.State == "expired" || joined.Intent.State == "superseded")
		if contract.Status(reply.Code) != "ok" && !((reply.Code == contract.CodeStateConflict || reply.Code == contract.CodeChoiceRequired) && terminal) {
			return contract.Result{}, enrollRefusal(reply, rerun)
		}
		if json.Unmarshal(reply.Data, &joined) != nil || joined.Intent == nil {
			return contract.Result{}, contract.Refuse(contract.CodeResponseInvalid)
		}
		if scope := joined.Intent.Scope; scope != nil && (opts["project"] != "" && opts["project"] != scope.Project || opts["role"] != "" && opts["role"] != scope.Role) {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithCommand(rerun)
		}
		if joined.Intent.State == "joined" {
			state, err = c.local.ReadConversation(conversation)
			if err != nil {
				return contract.Result{}, err
			}
			if state.Session == "" {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithCommand(rerun)
			}
			return c.enrollSession(ctx, conversation, state.Session, waited)
		}
		data := enrollData{Conversation: conversation, Actor: "agent", Intent: joined.Intent, Choices: []enrollChoice{}, Waited: waited, Next: &rerun}
		changed := waiting != nil && !bytes.Equal(waiting, enrollWaitingView(joined))
		switch joined.Intent.State {
		case "available":
			scope, boundary, choices := enrollMenu(joined.Choices, opts, rerun)
			data.Boundary, data.Choices = boundary, choices
			if scope != nil && !changed && !menuSent {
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
						if json.Unmarshal(reply.Data, &current) == nil && current.Intent != nil && current.Intent.State == "awaiting_acknowledgement" {
							data := enrollAcknowledgement(current, conversation, rerun, waited)
							return contract.Result{}, contract.Refuse(contract.CodeAcknowledgementRequired).WithData(data).WithCommand(*data.Next)
						}
					}
				}
				continue
			}
		case "cancelled", "expired", "superseded":
			data.Boundary = "restart"
			command := rerun
			if scope := joined.Intent.Scope; scope != nil {
				command += " --project " + scope.Project + " --role " + scope.Role
			}
			if value := opts["wait"]; value != "" {
				command += " --wait " + value
			}
			data.Next = &command
		default:
			return contract.Result{}, contract.Refuse(contract.CodeChoiceRequired).WithData(json.RawMessage(reply.Data)).WithCommand(reply.Command)
		}
		if data.Actor == "operator" {
			for _, choice := range joined.Choices {
				if choice.Approver == "operator" {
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
				return contract.Result{Code: contract.CodeOK, Data: data}, nil
			}
			// The wait deadline bounds sleep; an in-flight poll keeps its request budget.
			waited = int(c.clock.Now().Sub(start) / time.Second)
			reply, err = c.enrollPinned(ctx, conversation, joined.Intent.ID, data.Boundary == "workspace", "")
			continue
		}
		return contract.Result{Code: contract.CodeOK, Data: data}, nil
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
func (c *Client) enrollFollow(ctx context.Context, conversation, polled string, refused Reply) (Reply, bool, error) {
	_, open := joinFacts(refused)
	var view membershipView
	_ = json.Unmarshal(refused.Data, &view)
	workspace := view.Intent.State == "choosing_workspace"
	if refused.Status == "ok" || open == "" || open == polled && !workspace {
		return refused, false, nil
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

func (c *Client) enrollSession(ctx context.Context, conversation, session string, waited int) (contract.Result, error) {
	before, err := c.local.loadBearers()
	if err != nil {
		return contract.Result{}, err
	}
	reply, err := c.Call(ctx, Request{Operation: "wake.status", Conversation: conversation})
	if err != nil {
		return contract.Result{}, err
	}
	rerun := "agent-bus enroll advance --conversation " + conversation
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
	return contract.Result{Code: contract.CodeOK, Data: data}, nil
}

func enrollMenu(choices []enrollChoice, opts map[string]string, rerun string) (*JoinScope, string, []enrollChoice) {
	type offered struct {
		scope JoinScope
		label string
	}
	offers := []offered{}
	projects := map[string]bool{}
	for _, choice := range choices {
		if choice.Command == nil {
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
		offers = append(offers, offered{scope, choice.Label})
		projects[scope.Project] = true
	}
	project, role := opts["project"], opts["role"]
	if project == "" && len(projects) == 1 {
		for p := range projects {
			project = p
		}
	}
	boundary := "role"
	if project == "" {
		boundary = "project"
	}
	if role == "" {
		role = "worker"
	}
	result := []enrollChoice{}
	var selected *JoinScope
	seen := map[string]bool{}
	for _, offer := range offers {
		if project != "" && offer.scope.Project != project {
			continue
		}
		if offer.scope.Project == project && offer.scope.Role == role {
			scope := offer.scope
			selected = &scope
		}
		command := rerun + " --project " + offer.scope.Project
		label := offer.scope.Project
		if boundary == "role" {
			command += " --role " + offer.scope.Role
			label = offer.label
		} else if opts["role"] != "" {
			command += " --role " + opts["role"]
		}
		if !seen[command] {
			result = append(result, enrollChoice{label, &command, "agent"})
			seen[command] = true
		}
	}
	return selected, boundary, result
}

func renderEnroll(w io.Writer, reply Reply, exit int) int {
	var decoded struct {
		Data     enrollData
		NextStep *struct{ Command string } `json:"next_step"`
	}
	_ = json.Unmarshal(reply.Raw, &decoded)
	var text strings.Builder
	status := contract.Message(reply.Code)
	if decoded.Data.Boundary != "" {
		status = decoded.Data.Boundary
	}
	fmt.Fprintf(&text, "%s: %s\n", reply.Code, status)
	if decoded.Data.Instructions != nil {
		fmt.Fprintln(&text, decoded.Data.Instructions.Quoted)
	}
	for _, choice := range decoded.Data.Choices {
		fmt.Fprintf(&text, "%s (%s)", choice.Label, choice.Approver)
		if choice.Command != nil {
			fmt.Fprintf(&text, ": %s", *choice.Command)
		}
		fmt.Fprintln(&text)
	}
	if decoded.Data.Next != nil {
		fmt.Fprintln(&text, *decoded.Data.Next)
	} else if decoded.NextStep != nil && decoded.NextStep.Command != "" {
		fmt.Fprintln(&text, decoded.NextStep.Command)
	}
	return writeOutput(w, []byte(text.String()), exit)
}
