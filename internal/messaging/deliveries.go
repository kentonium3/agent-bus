package messaging

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var (
	deliveryShape      = object(contract.RequiredMember("message", messageIDShape))
	deliveryStoreShape = record(
		contract.RequiredMember("message", object(contract.RequiredMember("id", messageIDShape), contract.RequiredMember("sequence", sequenceShape))),
		contract.RequiredMember("recipient", sessionIDShape), contract.RequiredMember("consumption", enum("pending", "leased", "stalled", "acknowledged", "withdrawn")),
		contract.RequiredMember("handover", enum("not_handed", "handing", "handed", "handover_uncertain")), contract.RequiredMember("effect_key", hashShape),
		contract.RequiredMember("claim", nullable(object(contract.RequiredMember("holder", sessionIDShape), contract.RequiredMember("claim_epoch", epochShape)))),
		contract.RequiredMember("claim_epoch", epochShape),
		contract.RequiredMember("handover_lease", nullable(object(contract.RequiredMember("holder", sessionIDShape), contract.RequiredMember("handover_epoch", epochShape), contract.RequiredMember("deadline", timeShape)))),
		contract.RequiredMember("handover_epoch", epochShape), contract.RequiredMember("evidence", array(evidenceShape)), contract.RequiredMember("external_effect", nullable(enum("unknown"))),
		optional("pending_since", timeShape), optional("last_activity_at", timeShape), optional("episode_seq", sequenceShape),
		optional("last_defer", object(contract.RequiredMember("at", timeShape), contract.RequiredMember("by", sessionIDShape))),
		optional("stall", object(contract.RequiredMember("rule", enum(core.RuleNotBegun, core.RuleInactive, core.RuleDeliveryStalled, core.RuleAssigneeGone)),
			contract.RequiredMember("since", timeShape))),
	)
)

func (s *Service) loadDelivery(tx *storage.Tx, id string) (deliveryRecord, bool, error) {
	return loadRecord[deliveryRecord](s.owned.In(tx), "deliveries", id)
}
func (s *Service) saveDelivery(tx *storage.Tx, d *deliveryRecord) error {
	// Store the pending age only when PutRecord's updated_at cannot represent it.
	stored := *d
	stored.PendingSince = ""
	if age := d.pendingAge(); d.Consumption == "pending" && age != contract.FormatTime(tx.Now()) {
		stored.PendingSince = age
	}
	return s.owned.In(tx).PutRecord("deliveries", []any{d.ID}, &stored)
}

func (d deliveryRecord) pendingAge() string {
	if d.PendingSince != "" {
		return d.PendingSince
	}
	return d.UpdatedAt
}

// enterPending is used on creation and when consumption returns to pending
// (defer, reconcile from stalled); a new pending period carries no stall.
func (d *deliveryRecord) enterPending(now time.Time) {
	d.Consumption, d.Claim, d.Stall = "pending", nil, nil
	d.PendingSince = contract.FormatTime(now)
}

func inboxKey(d *deliveryRecord) []any { return []any{d.Recipient, d.Message.Sequence, d.ID} }
func (s *Service) putInbox(tx *storage.Tx, d *deliveryRecord) error {
	return s.owned.In(tx).PutIndex("inbox", inboxKey(d), nil)
}
func (s *Service) deleteInbox(tx *storage.Tx, d *deliveryRecord) error {
	return s.owned.In(tx).Delete("inbox", inboxKey(d))
}

func (s *Service) createDelivery(tx *storage.Tx, m messageRecord, recipient string) (core.DeliveryRef, error) {
	id, err := contract.NewID('d')
	if err != nil {
		return core.DeliveryRef{}, err
	}
	d := deliveryRecord{
		RecordMeta: storage.RecordMeta{ID: id}, Message: messagePointer{ID: m.ID, Sequence: m.Sequence},
		Recipient: recipient, Handover: "not_handed",
		EffectKey: contract.HandoverEffectKey(id), Evidence: []json.RawMessage{},
	}
	d.enterPending(tx.Now())
	if err := s.saveDelivery(tx, &d); err != nil {
		return core.DeliveryRef{}, err
	}
	if err := s.putInbox(tx, &d); err != nil {
		return core.DeliveryRef{}, err
	}
	ref := core.DeliveryRef{ID: id, MessageID: m.ID, Sequence: m.Sequence, Recipient: recipient, Project: m.Conversation}
	if m.Kind == "request" {
		ref.Request = &m.ID
	}
	return ref, nil
}

func deliveryView(d deliveryRecord) deliveryProjection {
	return deliveryProjection{ID: d.ID, Consumption: d.Consumption, Handover: d.Handover}
}

func deliveryDetail(d deliveryRecord, party bool) data {
	detail := data{
		"id": d.ID, "message": d.Message.ID, "recipient": d.Recipient, "consumption": d.Consumption,
		"handover": d.Handover, "claim_epoch": d.ClaimEpoch, "handover_epoch": d.HandoverEpoch,
		"effect_key": d.EffectKey, "external_effect": d.ExternalEffect, "updated_at": d.UpdatedAt,
	}
	if party {
		detail["evidence"] = d.Evidence
	}
	return detail
}

func (s *Service) eligibleInProgram(c *op.Call, program string) (bool, error) {
	if s.deps.Programs == nil {
		return false, errors.New("programs not wired")
	}
	policy, found, err := s.deps.Programs.Program(c.Tx, program)
	if err != nil || !found {
		return false, err
	}
	return s.eligible(c.Tx, c.Principal.SessionID, policy, c.Now)
}

func (s *Service) delivery(c *op.Call) (contract.Result, error) {
	m, ok, err := s.loadMessageByID(c.Tx, c.Query["message"])
	if err != nil {
		return contract.Result{}, err
	}
	if !ok {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	id := c.Principal.SessionID
	session := c.Principal.Kind == op.Session
	sender := session && m.Sender.Session == id
	recipient := session && slices.Contains(m.Recipients, id)
	all := sender || c.Principal.Kind == op.Operator
	scope := &contract.Scope{}
	program, isProgram := programOf(m.Conversation)
	if isProgram {
		if session {
			if !sender && !recipient {
				return contract.Result{}, contract.Refuse(contract.CodeNotFound)
			}
			eligible, err := s.eligibleInProgram(c, program)
			if err != nil {
				return contract.Result{}, err
			}
			if !eligible {
				return contract.Result{}, contract.Refuse(contract.CodeNotFound)
			}
			caller, err := s.caller(c)
			if err != nil {
				return contract.Result{}, err
			}
			scope.Project, scope.Session = caller.Project, id
		}
	} else {
		scope.Project = m.Conversation
	}
	if session && !isProgram && !all && slices.Contains(c.Principal.Grants, "roster") {
		caller, found, err := s.deps.Members.Session(c.Tx, id)
		if err != nil {
			return contract.Result{}, err
		}
		all = found && caller.Project == m.Conversation
	}
	if !all && !recipient {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}

	// The inbox excludes terminal deliveries. The message's recipients retain
	// the creation order even after their inbox entries have been removed.
	byRecipient := make(map[string]data)
	err = s.owned.In(c.Tx).Scan("deliveries", nil, func(_ []any, raw []byte) error {
		var d deliveryRecord
		if err := json.Unmarshal(raw, &d); err != nil {
			return err
		}
		own := session && d.Recipient == id
		if d.Message.ID == m.ID && (all || own) {
			byRecipient[d.Recipient] = deliveryDetail(d, sender || own)
		}
		return nil
	})
	if err != nil {
		return contract.Result{}, err
	}
	deliveries := make([]data, 0, len(byRecipient))
	for _, to := range m.Recipients {
		if detail, found := byRecipient[to]; found {
			deliveries = append(deliveries, detail)
		} else if all || to == id {
			return contract.Result{}, errors.New("message delivery missing")
		}
	}
	var message any = messageHeader(m)
	if sender || recipient {
		message = messageView(m)
	}
	return contract.Result{Code: contract.CodeOK, Data: data{"message": message, "deliveries": deliveries},
		Scope: scope}, nil
}
