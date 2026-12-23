package messaging

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var ackShape = versioned(contract.RequiredMember("deliveries", &contract.Shape{
	Kind: contract.Array, Items: deliveryIDShape, Unique: true, HasMaxLen: true, MaxLen: 200,
}), optional("cursor", epochShape))

func (s *Service) loadCursor(tx *storage.Tx, sessionID string) (cursorRecord, bool, error) {
	return loadRecord[cursorRecord](s.owned.In(tx), "cursors", sessionID)
}
func (s *Service) saveCursor(tx *storage.Tx, cursor *cursorRecord) error {
	return s.owned.In(tx).PutRecord("cursors", []any{cursor.ID}, cursor)
}

type ackRequest struct {
	Deliveries []string
	Cursor     uint64
}

func (s *Service) ackDeliveries(c *op.Call, ids []string) ([]deliveryRecord, error) {
	deliveries := make([]deliveryRecord, 0, len(ids))
	for _, deliveryID := range ids {
		d, err := s.recipientDelivery(c, deliveryID)
		if err != nil {
			return nil, err
		}
		m, err := s.requiredDeliveryMessage(c.Tx, d)
		if err != nil {
			return nil, err
		}
		if program, isProgram := programOf(m.Conversation); isProgram {
			eligible, err := s.admittedInProgram(c, program)
			if err != nil {
				return nil, err
			}
			if !eligible {
				return nil, contract.Refuse(contract.CodeNotFound)
			}
		}
		if m.Kind == "request" {
			caller, err := s.caller(c)
			if err != nil {
				return nil, err
			}
			return nil, contract.Refuse(contract.CodeStateConflict).WithCommand(contract.BeginWorkCommand(caller.ConversationRef, d.ID))
		}
		deliveries = append(deliveries, d)
	}
	return deliveries, nil
}

func (s *Service) replayAck(c *op.Call, saved contract.Result) (contract.Result, error) {
	var request ackRequest
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	if _, err := s.ackDeliveries(c, request.Deliveries); err != nil {
		return contract.Result{}, err
	}
	return saved, nil
}

func (s *Service) ack(c *op.Call) (contract.Result, error) {
	var request ackRequest
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	deliveries, err := s.ackDeliveries(c, request.Deliveries)
	if err != nil {
		return contract.Result{}, err
	}
	id := c.Principal.SessionID
	cursor, _, err := s.loadCursor(c.Tx, id)
	if err != nil {
		return contract.Result{}, err
	}

	code := contract.CodeUnchanged
	effects := make([]contract.Effect, 0, len(deliveries))
	for _, d := range deliveries {
		effect := contract.Effect{Kind: "delivery", Target: d.ID, Result: "kept"}
		if d.Consumption == "pending" {
			d.Consumption = "acknowledged"
			if err := s.saveDelivery(c.Tx, &d); err != nil {
				return contract.Result{}, err
			}
			if err := s.deleteInbox(c.Tx, &d); err != nil {
				return contract.Result{}, err
			}
			effect.Result, code = "applied", contract.CodeOK
		}
		effects = append(effects, effect)
	}
	if request.Cursor > cursor.Sequence {
		cursor.ID, cursor.Sequence = id, request.Cursor
		if err := s.saveCursor(c.Tx, &cursor); err != nil {
			return contract.Result{}, err
		}
		code = contract.CodeOK
	}
	return contract.Result{Code: code, Data: data{"effects": effects, "cursor": cursor.Sequence}}, nil
}
