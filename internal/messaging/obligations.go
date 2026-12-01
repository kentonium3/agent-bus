package messaging

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func obligationID(request, assignee string) string { return request + "/" + assignee }

func (s *Service) loadObligation(tx *storage.Tx, request, assignee string) (obligationRecord, bool, error) {
	return loadRecord[obligationRecord](s.owned.In(tx), "obligations", request, assignee)
}

func (s *Service) saveObligation(tx *storage.Tx, o *obligationRecord) error {
	o.ID = obligationID(o.Request, o.Assignee)
	return s.owned.In(tx).PutRecord("obligations", []any{o.Request, o.Assignee}, o)
}

func (s *Service) scanObligations(tx *storage.Tx, prefix []any, visit func(obligationRecord) error) error {
	return s.owned.In(tx).Scan("obligations", prefix, func(_ []any, raw []byte) error {
		var o obligationRecord
		if err := json.Unmarshal(raw, &o); err != nil {
			return err
		}
		return visit(o)
	})
}

func obligationView(o obligationRecord, d deliveryRecord) data {
	return data{"request": o.Request, "assignee": o.Assignee, "requester": o.Requester,
		"state": o.State, "reply": o.Reply, "delivery": deliveryView(d)}
}

func (s *Service) OpenObligations(tx *storage.Tx, sessionID string) (int, error) {
	count := 0
	err := s.scanObligations(tx, nil, func(o obligationRecord) error {
		if o.Assignee == sessionID && o.State == "open" {
			count++
		}
		return nil
	})
	return count, err
}

func (s *Service) readWork(c *op.Call) (contract.Result, error) {
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	assigned := c.Query["view"] == "assigned"
	var currentLead bool
	if !assigned {
		currentLead, err = s.deps.Members.CurrentLead(c.Tx, caller.ID, caller.Project, c.Now)
		if err != nil {
			return contract.Result{}, err
		}
	}
	type entry struct {
		sequence uint64
		view     data
	}
	var entries []entry
	err = s.scanObligations(c.Tx, nil, func(o obligationRecord) error {
		if assigned {
			if o.Assignee != caller.ID {
				return nil
			}
		} else if o.Requester != caller.ID {
			if !currentLead {
				return nil
			}
			request, ok, err := s.loadMessageByID(c.Tx, o.Request)
			if err != nil {
				return err
			}
			if !ok {
				return errors.New("obligation request missing")
			}
			if request.Conversation != caller.Project {
				return nil
			}
			requester, ok, err := s.deps.Members.Session(c.Tx, o.Requester)
			if err != nil || ok && liveSession(requester) {
				return err
			}
		}
		d, err := s.obligationDelivery(c.Tx, o)
		if err != nil {
			return err
		}
		entries = append(entries, entry{d.Message.Sequence, obligationView(o, d)})
		return nil
	})
	if err != nil {
		return contract.Result{}, err
	}
	slices.SortStableFunc(entries, func(a, b entry) int { return cmp.Compare(a.sequence, b.sequence) })
	views := make([]data, 0, len(entries))
	for _, entry := range entries {
		views = append(views, entry.view)
	}
	return contract.Result{Code: contract.CodeOK, Data: data{"obligations": views},
		Scope: &contract.Scope{Project: caller.Project, Session: caller.ID}}, nil
}
