package messaging

import (
	"errors"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

var readShape = object(
	optional("kind", kindShape),
	optional("limit", contract.PatternedString(`^([1-9]|[1-9][0-9]|1[0-9][0-9]|200)$`)),
	optional("wait_seconds", contract.PatternedString(`^([0-9]|[1-5][0-9]|60)$`)),
	optional("after", contract.PatternedString(`^(0|[1-9][0-9]{0,18})$`)),
)

func readWait(c *op.Call) time.Duration {
	seconds, _ := strconv.Atoi(c.Query["wait_seconds"])
	return time.Duration(seconds) * time.Second
}

type inboxItem struct {
	Delivery deliveryProjection `json:"delivery"`
	Message  messageProjection  `json:"message"`
}

func (s *Service) read(c *op.Call) (contract.Result, error) {
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	limit := 50
	if c.Query["limit"] != "" {
		limit, _ = strconv.Atoi(c.Query["limit"])
	}
	after, _ := strconv.ParseUint(c.Query["after"], 10, 64)
	kind := c.Query["kind"]
	items := make([]inboxItem, 0, limit)
	programAccess := make(map[string]bool)
	pageFull := errors.New("inbox contains another match")
	err = s.owned.In(c.Tx).Scan("inbox", []any{c.Principal.SessionID}, func(key []any, _ []byte) error {
		seq := key[1].(uint64)
		if seq <= after {
			return nil
		}
		d, ok, err := s.loadDelivery(c.Tx, key[2].(string))
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("inbox delivery missing")
		}
		switch d.Consumption {
		case "pending", "leased", "stalled":
		default:
			return nil
		}
		m, ok, err := s.loadMessage(c.Tx, seq)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("inbox message missing")
		}
		if kind != "" && kind != m.Kind {
			return nil
		}
		if program, isProgram := programOf(m.Conversation); isProgram {
			eligible, checked := programAccess[program]
			if !checked {
				eligible, err = s.eligibleInProgram(c, program)
				if err != nil {
					return err
				}
				programAccess[program] = eligible
			}
			if !eligible {
				return nil
			}
		}
		if len(items) == limit {
			return pageFull
		}
		items = append(items, inboxItem{Delivery: deliveryView(d), Message: messageView(m)})
		return nil
	})
	more := errors.Is(err, pageFull)
	if err != nil && !more {
		return contract.Result{}, err
	}
	cursor, _, err := s.loadCursor(c.Tx, c.Principal.SessionID)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: data{"items": items, "more": more, "cursor": cursor.Sequence},
		Scope: &contract.Scope{Project: caller.Project, Session: c.Principal.SessionID}}, nil
}
