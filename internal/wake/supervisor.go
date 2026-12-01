package wake

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

type attachClient interface {
	BindSession(context.Context, string, string) (context.Context, error)
	Call(context.Context, cli.Request) (cli.Reply, error)
	ReplayAttempt(context.Context, string) (cli.Reply, error)
	AttachJoin(context.Context, string, *cli.JoinScope) (cli.Reply, error)
	AttachRecover(context.Context, string) (cli.Reply, error)
	AttachRejoin(context.Context, string) (cli.Reply, error)
}

type supervisor struct {
	local          *cli.Local
	client         attachClient
	conversation   string
	second         time.Duration
	peer           mcpPeer
	log            *diagnostic
	hold           holdCheck
	hinted         map[string]bool
	fallbackLogged bool
}

type joinResult struct {
	Intent struct {
		ID, State string
		Scope     *cli.JoinScope
	}
	Choices []struct{ Command *string }
	Policy  *struct {
		Digest string
		Policy struct {
			Project string
			Role    struct{ Role, Instructions string }
			Expiry  expiry
		}
	}
}

type sessionView struct {
	ID   string
	Seat *string
}

func (s *supervisor) run(ctx context.Context) contract.Code {
	state, err := s.local.ReadConversation(s.conversation)
	if err != nil {
		return codeOf(cli.Reply{}, err)
	}
	var reply cli.Reply
	var session sessionView
	var policy *expiry
	var nonce string
	liveCtx := ctx
	if state.Session == "" {
		session, reply, policy, nonce = s.join(ctx, state)
	} else {
		liveCtx, err = s.client.BindSession(ctx, s.conversation, state.Session)
		if err != nil {
			return codeOf(cli.Reply{}, err)
		}
		reply = s.retry(liveCtx, s.cachedHeartbeat(), func(ctx context.Context) (cli.Reply, error) {
			return s.client.AttachRecover(ctx, s.conversation)
		})
		if reply.Code == contract.CodeOK {
			if code := s.continuityWait(ctx, reply); code != "" {
				return code
			}
			liveCtx, err = s.client.BindSession(ctx, s.conversation, state.Session)
			if err != nil {
				return codeOf(cli.Reply{}, err)
			}
		}
		if reply.Code == "" || reply.Code == contract.CodeOK {
			reply = s.retry(liveCtx, s.cachedHeartbeat(), s.refreshWrite())
		}
	}
	for ctx.Err() == nil {
		if reply.Code == contract.CodeSessionExpired {
			reply = s.retry(liveCtx, s.cachedHeartbeat(), func(ctx context.Context) (cli.Reply, error) {
				return s.client.AttachRejoin(ctx, s.conversation)
			})
			if code := s.continuityWait(ctx, reply); code != "" {
				return code
			}
			session, policy, nonce, liveCtx = sessionView{}, nil, "", ctx
		}
		if session.ID == "" {
			if reply.Code != contract.CodeOK {
				return reply.Code
			}
			var result struct{ Session sessionView }
			if json.Unmarshal(reply.Data, &result) != nil || result.Session.ID == "" {
				return contract.CodeResponseInvalid
			}
			session = result.Session
		}
		liveCtx, err = s.client.BindSession(liveCtx, s.conversation, session.ID)
		if err != nil {
			return codeOf(cli.Reply{}, err)
		}
		code := s.live(liveCtx, session, s.intervals(policy), nonce)
		if code != contract.CodeSessionExpired {
			return code
		}
		reply = cli.Reply{Code: code}
	}
	return ""
}

func (s *supervisor) continuityWait(ctx context.Context, reply cli.Reply) contract.Code {
	if reply.Code != contract.CodeOK || reply.Status != "ok" || reply.Operation != "session.join" {
		return ""
	}
	var joined struct {
		joinResult
		Session *sessionView
	}
	if json.Unmarshal(reply.Data, &joined) != nil || joined.Intent.State != "awaiting_acknowledgement" {
		return ""
	}
	if joined.Session != nil || joined.Policy == nil || !conversationRef.MatchString(s.conversation) ||
		!policyIntent.MatchString(joined.Intent.ID) || !policyDigest.MatchString(joined.Policy.Digest) {
		return contract.CodeResponseInvalid
	}
	policy, digest := joined.Policy.Policy, joined.Policy.Digest
	content := fmt.Sprintf("agent-bus: your instructions as %s in %s follow. %s",
		policy.Role.Role, policy.Project, policy.Role.Instructions)
	if !s.peer.notify(ctx, content, map[string]any{"intent": joined.Intent.ID, "digest": digest}) {
		return ""
	}
	s.log.write(fmt.Sprintf("the project policy changed. Acknowledge it, then restart attach.\n"+
		"agent-bus governance acknowledge --conversation %s --intent %s --digest %s",
		s.conversation, joined.Intent.ID, digest))
	return contract.CodeAcknowledgementRequired
}

func (s *supervisor) join(ctx context.Context, state cli.Conversation) (sessionView, cli.Reply, *expiry, string) {
	var policy *expiry
	var pollIntent, lastMenu, lastMenuIntent string
	if state.Project == "" {
		pollIntent = state.Intent
	}
	for first := true; ctx.Err() == nil; first = false {
		var scope *cli.JoinScope
		if state.Project != "" && state.Role != "" {
			scope = &cli.JoinScope{Project: state.Project, Role: state.Role}
		}
		reply := s.retry(ctx, s.cachedHeartbeat(), replayable(s.client, func(ctx context.Context) (cli.Reply, error) {
			if pollIntent != "" {
				return s.pollJoin(ctx, pollIntent)
			}
			return s.client.AttachJoin(ctx, s.conversation, scope)
		}))
		menuReply := pollIntent != "" && reply.Code == contract.CodeChoiceRequired
		if reply.Code != contract.CodeOK && !menuReply {
			if reply.Code == contract.CodeStateConflict {
				// A concurrent acknowledgement may have published the session
				// before the CLI could select a bearer for the pending join.
				current, err := s.local.ReadConversation(s.conversation)
				if err == nil && current.Session != "" {
					return sessionView{ID: current.Session}, cli.Reply{}, policy, ""
				}
				var conflict joinResult
				if json.Unmarshal(reply.Data, &conflict) == nil && conflict.Intent.State == "cancelled" &&
					conflict.Intent.ID == state.Intent {
					if first && state.Pending && err == nil && !current.Pending {
						s.log.write("the previous join was cancelled. Starting a new join.")
						state, pollIntent = current, ""
						continue
					}
					s.log.write("the join was cancelled. Run session join to start a new join.")
				}
			}
			return sessionView{}, reply, nil, ""
		}
		var joined joinResult
		if json.Unmarshal(reply.Data, &joined) != nil {
			return sessionView{}, cli.Reply{Code: contract.CodeResponseInvalid}, nil, ""
		}
		if joined.Policy != nil {
			policy = &joined.Policy.Policy.Expiry
		}
		if menuReply && (joined.Intent.State == "awaiting_acknowledgement" || joined.Intent.State == "awaiting_approval") {
			if joined.Intent.Scope == nil {
				return sessionView{}, cli.Reply{Code: contract.CodeResponseInvalid}, nil, ""
			}
			// The menu refusal carries the scope. Read the full join result for its policy.
			state.Project, state.Role = joined.Intent.Scope.Project, joined.Intent.Scope.Role
			pollIntent = ""
			continue
		}
		var nonce string
		pollIntent = ""
		switch joined.Intent.State {
		case "joined":
			return sessionView{}, reply, policy, nonce
		case "cancelled":
			return sessionView{}, cli.Reply{}, nil, ""
		case "available", "offered", "choosing_workspace":
			title := "agent-bus: choose a role by running one of these commands."
			switch joined.Intent.State {
			case "offered":
				title = "agent-bus: accept or decline the offer."
			case "choosing_workspace":
				title = "agent-bus: choose a workspace."
			}
			lines := []string{title}
			for _, choice := range joined.Choices {
				if choice.Command != nil {
					lines = append(lines, *choice.Command)
				}
			}
			menu := strings.Join(lines, "\n")
			if menu != lastMenu || joined.Intent.ID != lastMenuIntent {
				s.peer.notify(ctx, menu, map[string]any{"intent": joined.Intent.ID})
			}
			lastMenu, lastMenuIntent, pollIntent = menu, joined.Intent.ID, joined.Intent.ID
		case "awaiting_acknowledgement":
			if joined.Policy == nil {
				return sessionView{}, cli.Reply{Code: contract.CodeResponseInvalid}, nil, ""
			}
			nonce = s.instructions(ctx, joined)
		case "awaiting_approval":
			// Poll the pending intent until the operator's decision is visible.
		default:
			return sessionView{}, cli.Reply{Code: contract.CodeStateConflict}, nil, ""
		}
		delay := s.second / 4
		if pollIntent != "" {
			delay = s.second
		} else if joined.Intent.State == "awaiting_approval" {
			// Approval is server-side. Bound those requests by the heartbeat.
			delay = s.cachedHeartbeat()
		}
		for wait(ctx, delay) {
			var err error
			state, err = s.local.ReadConversation(s.conversation)
			if err != nil {
				return sessionView{}, cli.Reply{Code: codeOf(cli.Reply{}, err)}, nil, ""
			}
			if state.Session != "" {
				return sessionView{ID: state.Session}, cli.Reply{}, policy, nonce
			}
			if pollIntent != "" {
				if state.Project != "" && state.Intent != pollIntent {
					pollIntent = ""
				}
				break
			}
			if joined.Intent.State == "awaiting_approval" || state.Intent != joined.Intent.ID || !matchesScope(state, joined.Intent.Scope) {
				break
			}
		}
	}
	return sessionView{}, cli.Reply{}, nil, ""
}

func (s *supervisor) pollJoin(ctx context.Context, intent string) (cli.Reply, error) {
	// An unpinned join can create a new intent after the waiting one is cancelled.
	req, err := cli.AttachPollRequest(s.conversation, intent)
	if err != nil {
		return cli.Reply{}, err
	}
	return s.client.Call(ctx, req)
}

func matchesScope(state cli.Conversation, scope *cli.JoinScope) bool {
	if scope == nil {
		return state.Project == "" && state.Role == ""
	}
	return state.Project == scope.Project && state.Role == scope.Role
}

func (s *supervisor) live(ctx context.Context, session sessionView, timing intervals, nonce string) contract.Code {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() {
		cancel()
		workers.Wait()
	}()
	failures := make(chan contract.Code)
	workers.Go(func() { s.heartbeat(ctx, timing, failures) })

	var readiness *worker
	check := func(initial bool) {
		candidate, found, err := s.local.TakeNonce(s.conversation)
		if err != nil {
			s.log.write("could not read the channel confirmation candidate.")
		}
		if found && err == nil && matchesNonce(nonce, candidate) {
			nonce = ""
			if readiness == nil {
				readiness = startWorker(ctx, func(ctx context.Context) { s.readiness(ctx, timing) })
			}
		} else if initial || found {
			if readiness != nil {
				readiness.stop()
				readiness = nil
			}
			nonce = s.challenge(ctx)
		}
	}
	defer func() {
		if readiness != nil {
			readiness.stop()
		}
	}()
	check(true)
	pollCtx, stopPoll := context.WithCancel(ctx)
	defer stopPoll()
	workers.Go(func() { s.poll(pollCtx, session, timing, failures) })
	// Confirmation is a local file handoff and is independent of refresh.
	ticker := time.NewTicker(s.second / 4)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ""
		case code := <-failures:
			return code
		case <-ticker.C:
			check(false)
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

func (s *supervisor) retry(ctx context.Context, delay time.Duration, run call) cli.Reply {
	var episode bool
	for ctx.Err() == nil {
		reply, err := run(ctx)
		if ctx.Err() != nil {
			break
		}
		code := codeOf(reply, err)
		if !transient(code) {
			reply.Code = code
			return reply
		}
		s.logTransport(ctx, &episode, code)
		if !wait(ctx, delay) {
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

func reportFailure(ctx context.Context, failures chan<- contract.Code, code contract.Code) {
	select {
	case failures <- code:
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
