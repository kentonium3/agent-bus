package messaging

import (
	"encoding/json"
	"errors"
	"strconv"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

var programReadShape = object(
	contract.RequiredMember("program", programIDShape),
	optional("limit", contract.PatternedString(`^([1-9]|[1-9][0-9]|1[0-9][0-9]|200)$`)),
	optional("wait_seconds", contract.PatternedString(`^([0-9]|[1-5][0-9]|60)$`)),
	optional("after", contract.PatternedString(`^(0|[1-9][0-9]{0,18})$`)),
)

func (s *Service) programReadOps() []op.Op {
	return []op.Op{
		{Name: "program.read", Method: "GET", Bearers: op.Session, Owner: "messaging", Policy: readPolicy, OK: 200, Shape: programReadShape, Handle: s.programRead, Wait: readWait},
	}
}

type programHistoryItem struct {
	Message messageProjection `json:"message"`
}

func (s *Service) programRead(c *op.Call) (contract.Result, error) {
	program := c.Query["program"]
	policy, err := s.access(c, program)
	if err != nil {
		return contract.Result{}, err
	}
	session := c.Principal.SessionID
	// A held read takes a new snapshot. Recheck the lease along with program
	// and admission before each scan, after access has applied the ordered refusals.
	eligible, err := s.admitted(c.Tx, session, policy, c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	if !eligible {
		// The join command names the caller's own conversation (agent-bus#258); none is guessed.
		refusal := contract.Refuse(contract.CodeSessionExpired)
		if view, found, err := s.deps.Members.Session(c.Tx, session); err != nil {
			return contract.Result{}, err
		} else if found {
			refusal.WithCommand(core.JoinCommand(view.ConversationRef))
		}
		refusal.Header.Set("WWW-Authenticate", "Bearer")
		return contract.Result{}, refusal
	}
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	limit := 50
	if c.Query["limit"] != "" {
		limit, _ = strconv.Atoi(c.Query["limit"])
	}
	after, _ := strconv.ParseUint(c.Query["after"], 10, 64)
	start := after
	if c.Held != nil {
		start = max(after, c.Held.Position)
	}
	last, examined := start, 0
	cursor := after
	conversation := "program:" + program
	items := make([]programHistoryItem, 0, limit)
	pageFull := errors.New("program history contains another match")
	err = s.owned.In(c.Tx).ScanFrom("messages", []any{start + 1}, func(key []any, raw []byte) error {
		last = key[0].(uint64)
		examined++
		var m messageRecord
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		if m.Conversation != conversation {
			return nil
		}
		if len(items) == limit {
			return pageFull
		}
		items = append(items, programHistoryItem{Message: messageView(m)})
		cursor = last
		return nil
	})
	more := errors.Is(err, pageFull)
	if err != nil && !more {
		return contract.Result{}, err
	}
	if c.Held != nil {
		c.Held.Examined = examined
		// The single writer appends increasing sequences, so no record can appear at or below last.
		// Every snapshot rechecks access before scanning, so revocation still refuses the read.
		if len(items) == 0 && examined > 0 {
			c.Held.Position = last
		}
	}
	return contract.Result{
		Code:  contract.CodeOK,
		Data:  data{"program": program, "items": items, "more": more, "cursor": cursor},
		Scope: &contract.Scope{Project: caller.Project, Session: session},
	}, nil
}
