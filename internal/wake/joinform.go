package wake

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// joinFormWait bounds an open form, so a client that drops the call without a
// cancel cannot leave the server busy. It is Codex's tool timeout (D134).
const joinFormWait = 15 * time.Minute

// joinClient is what the join tools need of the CLI client.
type joinClient interface {
	JoinChoices(context.Context, string) ([]cli.JoinChoice, error)
	EnrollAdvance(context.Context, map[string]string, io.Reader) (contract.Result, error)
	Call(context.Context, cli.Request) (cli.Reply, error)
}

// acceptedPair is the join the operator accepted in this process and the
// instructions it presented. join_acknowledge checks all four (D134).
type acceptedPair struct{ project, role, intent, digest string }

// joinTools serve join_form and join_acknowledge before the session is bound
// (D134). The conversation is fixed for the process and no tool names another.
type joinTools struct {
	client       joinClient
	state        func(string) (cli.Conversation, error)
	conversation string
	request      func(context.Context, string, any) (json.RawMessage, *rpcError, error)
	formCapable  func() bool

	// busy is the conversation's join lock: attach holds the conversation
	// (D92), so one flag in this process covers it. It is held from before the
	// form until the join it started has ended.
	mu       sync.Mutex
	busy     bool
	accepted *acceptedPair
}

func (t *channelTools) joinCall(ctx context.Context, op string, args map[string]any) (cli.Reply, error) {
	if t == nil || t.join == nil {
		return cli.Reply{}, contract.Refuse(contract.CodeJoinFormUnavailable)
	}
	result, err := contract.Result{}, error(nil)
	if op == "join.form" {
		result, err = t.join.form(ctx)
	} else {
		result, err = t.join.acknowledge(ctx, args["digest"].(string))
	}
	if err != nil {
		return cli.Reply{}, err
	}
	return cli.Reply{Raw: contract.Envelope(op, result), Status: contract.Status(result.Code), Code: result.Code}, nil
}

var notAcceptingWords = map[string]string{"lead_taken": "taken", "role_full": "full", "not_open": "not open",
	"project_full": "project full", "name_too_long": "name too long"}

func (j *joinTools) form(ctx context.Context) (contract.Result, error) {
	j.mu.Lock()
	if j.busy {
		j.mu.Unlock()
		return contract.Result{}, contract.Refuse(contract.CodeJoinFormBusy)
	}
	j.busy = true
	j.mu.Unlock()
	defer func() {
		j.mu.Lock()
		j.busy = false
		j.mu.Unlock()
	}()
	state, err := j.state(j.conversation)
	if err != nil {
		return contract.Result{}, err
	}
	if state.Session != "" {
		return contract.Result{}, contract.Refuse(contract.CodeJoinAlreadyJoined).
			WithCommand("agent-bus session status --project " + state.Project + " --conversation " + j.conversation)
	}
	if !j.formCapable() {
		return contract.Result{}, contract.Refuse(contract.CodeJoinFormUnavailable)
	}
	pairs, err := j.client.JoinChoices(ctx, j.conversation)
	if err != nil {
		return contract.Result{}, err
	}
	listed := map[string]cli.JoinScope{}
	options, closed := []map[string]string{}, []string{}
	for _, pair := range pairs {
		label := pair.Project + " · " + pair.Role
		if !pair.Accepting {
			closed = append(closed, label+" ("+notAcceptingWords[pair.Reason]+")")
			continue
		}
		value := pair.Project + "/" + pair.Role
		listed[value] = cli.JoinScope{Project: pair.Project, Role: pair.Role}
		options = append(options, map[string]string{"const": value, "title": label})
	}
	if len(options) == 0 {
		return contract.Result{}, contract.Refuse(contract.CodeJoinNotAccepting).WithData(map[string]any{"pairs": append([]cli.JoinChoice{}, pairs...)})
	}
	message := "Choose the project and role for this session."
	if len(closed) > 0 {
		message += "\n\nNot accepting more agents: " + strings.Join(closed, ", ") + "."
	}
	wait, stop := context.WithTimeout(ctx, joinFormWait)
	defer stop()
	raw, fault, err := j.request(wait, "elicitation/create", map[string]any{"message": message, "requestedSchema": map[string]any{
		"type": "object", "required": []string{"scope"}, "properties": map[string]any{
			"scope": map[string]any{"type": "string", "title": "Project and role", "oneOf": options}}}})
	var answer struct {
		Action  string
		Content struct{ Scope string }
	}
	switch _ = json.Unmarshal(raw, &answer); {
	case fault != nil:
		// The client declared a form and then refused the request.
		return contract.Result{}, contract.Refuse(contract.CodeJoinFormUnavailable)
	case err != nil || answer.Action != "accept" && answer.Action != "decline":
		return contract.Result{}, contract.Refuse(contract.CodeJoinCancelled)
	case answer.Action == "decline":
		return contract.Result{}, contract.Refuse(contract.CodeJoinDeclined)
	}
	scope, ok := listed[answer.Content.Scope]
	if !ok {
		return contract.Result{}, contract.Refuse(contract.CodeJoinChoiceInvalid)
	}
	// The commit point (D134): the accept and the call's cancel are compared
	// once, here. A cancel that came first drops the answer and nothing is
	// written. After it, the join runs to its end whatever the client does.
	if ctx.Err() != nil {
		return contract.Result{}, contract.Refuse(contract.CodeJoinCancelled)
	}
	return j.advance(context.WithoutCancel(ctx), scope, "", nil, true)
}

func (j *joinTools) acknowledge(ctx context.Context, digest string) (contract.Result, error) {
	unexpected := contract.Refuse(contract.CodeJoinAcknowledgeUnexpected)
	j.mu.Lock()
	pair := j.accepted
	if pair == nil || pair.digest != digest || j.busy {
		j.mu.Unlock()
		return contract.Result{}, unexpected
	}
	j.accepted = nil // Taken, so a second call at the same time finds none.
	j.mu.Unlock()
	state, err := j.state(j.conversation)
	if err == nil && state.Session == "" && state.Intent != pair.intent {
		return contract.Result{}, unexpected // Another join replaced the accepted one.
	}
	var result contract.Result
	if err == nil {
		// A cancel does not stop a started acknowledgement.
		result, err = j.advance(context.WithoutCancel(ctx), cli.JoinScope{Project: pair.project, Role: pair.role}, digest, pair, false)
	}
	refusal, _ := errors.AsType[*contract.Refusal](err)
	j.mu.Lock()
	defer j.mu.Unlock()
	if err != nil && j.accepted == nil && (refusal == nil || refusal.Code != contract.CodeJoinAcknowledgeUnexpected) {
		j.accepted = pair // Not acknowledged: the same call can be made again.
	}
	return result, err
}

// advance runs the scoped enrol advance for the accepted pair, never an
// unscoped one, and maps its result (D134). prior is the pair join_acknowledge
// holds. again allows one more run: after an offer for this pair is accepted,
// or when the pair's earlier join has ended.
func (j *joinTools) advance(ctx context.Context, scope cli.JoinScope, digest string, prior *acceptedPair, again bool) (contract.Result, error) {
	opts := map[string]string{"conversation": j.conversation, "project": scope.Project, "role": scope.Role}
	if digest != "" {
		opts["digest"] = digest
	}
	result, err := j.client.EnrollAdvance(ctx, opts, nil)
	stale := contract.Refuse(contract.CodeJoinChoiceStale)
	if prior != nil {
		// To join_acknowledge, a join that can no longer be acknowledged is one it did not expect.
		stale = contract.Refuse(contract.CodeJoinAcknowledgeUnexpected)
	}
	refusal, refused := errors.AsType[*contract.Refusal](err)
	if err != nil && !refused {
		return contract.Result{}, err
	}
	source := result.Data
	if refused {
		source = refusal.Data
	}
	raw, _ := json.Marshal(source)
	var view struct {
		Boundary string
		Session  *string
		Intent   *struct {
			ID, State string
			Scope     *cli.JoinScope
		}
		Instructions *struct{ Digest string }
		Choices      []struct{ Command *string }
	}
	_ = json.Unmarshal(raw, &view)
	command := func(mark string) string {
		for _, choice := range view.Choices {
			if choice.Command != nil && strings.Contains(*choice.Command, mark) {
				return *choice.Command
			}
		}
		return ""
	}
	switch {
	case refused && refusal.Code == contract.CodeAcknowledgementRequired && view.Instructions != nil:
		view.Boundary = "acknowledgement" // A --digest run that presents the instructions again.
	case refused && (refusal.Code == contract.CodeStateConflict || refusal.Code == contract.CodeChoiceRequired):
		// A command for a join in another scope never reaches the model. The
		// operator gets the command that ends such a join, when there is one.
		offered := view.Intent != nil && view.Intent.State == "offered" && view.Intent.Scope != nil
		if accept := command(" --choice accept_offer"); again && offered && *view.Intent.Scope == scope && accept != "" {
			if request, err := cli.ToolRequest(strings.Fields(accept)[1:], nil); err == nil {
				if reply, err := j.client.Call(ctx, request); err == nil && contract.Status(reply.Code) != "refused" {
					return j.advance(ctx, scope, digest, prior, false)
				}
			}
			return contract.Result{}, stale
		}
		if end := cmp.Or(command("agent-bus session cancel --intent "), command(" --choice decline_offer")); end != "" && prior == nil {
			return contract.Result{}, contract.Refuse(contract.CodeJoinChoiceConflict).WithCommand(end)
		}
		return contract.Result{}, stale
	case refused:
		return contract.Result{}, err
	}
	var data map[string]any
	_ = json.Unmarshal(raw, &data)
	switch view.Boundary {
	case "acknowledgement":
		if view.Intent == nil || view.Instructions == nil {
			return contract.Result{}, contract.Refuse(contract.CodeResponseInvalid)
		}
		if prior != nil && view.Intent.ID != prior.intent {
			return contract.Result{}, stale
		}
		j.mu.Lock()
		j.accepted = &acceptedPair{scope.Project, scope.Role, view.Intent.ID, view.Instructions.Digest}
		j.mu.Unlock()
		// The model's step is the tool, not the enrol command.
		step := `join_acknowledge {"digest":"` + view.Instructions.Digest + `"}`
		data["next_command"] = step
		data["choices"] = []map[string]any{{"label": "Acknowledge the presented instructions", "command": step, "approver": "agent"}}
		return contract.Result{}, contract.Refuse(contract.CodeAcknowledgementRequired).WithData(data).WithCommand(step)
	case "role", "project":
		return contract.Result{}, stale // The pair filled since it was listed.
	case "restart":
		if again {
			return j.advance(ctx, scope, digest, prior, false)
		}
		return contract.Result{}, stale
	default:
		if view.Session != nil {
			j.mu.Lock()
			j.accepted = nil
			j.mu.Unlock()
		}
	}
	return result, nil
}
