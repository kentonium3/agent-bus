package messaging

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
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

// readView adds the work.read facts (research F-04, F-05). Reads never write.
func (s *Service) readView(tx *storage.Tx, project string, o obligationRecord, d deliveryRecord) (data, error) {
	view := obligationView(o, d)
	if o.CancelRequestedBy != "" {
		cancellation := data{"requested_by": o.CancelRequestedBy, "requested_at": o.CancelRequestedAt}
		if o.CancelReason != "" {
			cancellation["reason"] = o.CancelReason
		}
		view["cancellation"] = cancellation
	}
	if d.LastDefer != nil {
		view["last_defer"] = data{"at": d.LastDefer.At}
	}
	if o.State != "open" {
		return view, nil
	}
	if s.deps.Waits != nil {
		waits, err := s.deps.Waits.OpenWaits(tx, project, d.ID)
		if err != nil {
			return nil, err
		}
		if len(waits) != 0 {
			view["waits"] = waits
		}
	}
	if d.Stall == nil {
		return view, nil
	}
	// The recorded stall shows only while its rule's live condition holds.
	show := false
	switch d.Stall.Rule {
	case core.RuleInactive:
		show = d.Consumption == "leased"
	case core.RuleDeliveryStalled:
		show = d.Consumption == "stalled"
	case core.RuleNotBegun, core.RuleAssigneeGone:
		if d.Consumption == "pending" {
			assignee, found, err := s.deps.Members.Session(tx, o.Assignee)
			if err != nil {
				return nil, err
			}
			show = (found && liveSession(assignee)) == (d.Stall.Rule == core.RuleNotBegun)
		}
	}
	if show {
		view["stall"] = data{"rule": d.Stall.Rule, "since": d.Stall.Since}
	}
	return view, nil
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

// OpenWork reports an open obligation whose request is in project. Manager
// reads it only when a lead-absence deadline is due (research F-13).
func (s *Service) OpenWork(tx *storage.Tx, project string) (bool, error) {
	open := false
	err := s.scanObligations(tx, nil, func(o obligationRecord) error {
		if open || o.State != "open" {
			return nil
		}
		m, found, err := s.loadMessageByID(tx, o.Request)
		open = found && m.Conversation == project
		return err
	})
	return open, err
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
		view, err := s.readView(c.Tx, caller.Project, o, d)
		if err == nil {
			entries = append(entries, entry{d.Message.Sequence, view})
		}
		return err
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
