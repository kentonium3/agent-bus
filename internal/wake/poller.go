package wake

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

type wakeSeat struct {
	ID          string
	Hold        *bool
	Bound       string `json:"bound_session"`
	Reservation struct {
		ID           string `json:"launch_id"`
		Conversation string `json:"conversation_ref"`
	}
}

func (s *supervisor) readSeat(ctx context.Context, session sessionView) (wakeSeat, contract.Code) {
	reply, err := s.client.Call(ctx, cli.Request{
		Operation: "seat.status", Conversation: s.conversation, Query: map[string]string{"seat": *session.Seat},
	})
	code := codeOf(reply, err)
	var result struct{ Seat wakeSeat }
	if code != contract.CodeOK {
		return result.Seat, code
	}
	seat := &result.Seat
	if json.Unmarshal(reply.Data, &result) != nil || seat.ID != *session.Seat || seat.Hold == nil {
		return *seat, contract.CodeResponseInvalid
	}
	if seat.Bound != session.ID || seat.Reservation.Conversation != s.conversation ||
		!contract.ValidLaunchID(seat.Reservation.ID) || session.launch != "" && seat.Reservation.ID != session.launch ||
		s.launch != "" && seat.Reservation.ID != s.launch {
		return *seat, contract.CodeStateConflict
	}
	return *seat, contract.CodeOK
}

func (s *supervisor) held(ctx context.Context, session sessionView) bool {
	if session.Seat == nil {
		return false
	}
	seat, code := s.readSeat(ctx, session)
	return code != contract.CodeOK || *seat.Hold
}

type readPage struct {
	Items []struct {
		Message struct {
			Sequence int64
			Kind     string
			To       []string
		}
		Delivery struct{ ID, Consumption, Handover string }
	}
	More bool
}

func (s *supervisor) poll(ctx context.Context, session sessionView, timing intervals, failures chan<- contract.Code, preferences *preferenceCache) {
	var episode bool
	for ctx.Err() == nil {
		candidates, nonempty, code := s.readInbox(ctx)
		if sessionFailure(code) {
			reportFailure(ctx, failures, code)
			return
		}
		if code != contract.CodeOK {
			s.logTransport(ctx, &episode, code)
		} else {
			episode = false
			var ids []string
			if len(candidates) > 0 {
				status, code := preferences.read(ctx, s, session.ID)
				if sessionFailure(code) {
					reportFailure(ctx, failures, code)
					return
				}
				for _, candidate := range candidates {
					if candidate.handover {
						s.handover(ctx, session.ID, candidate.id)
					}
					if candidate.hint && status.Preferences.allows(session.ID, candidate) {
						ids = append(ids, candidate.id)
					}
				}
			}
			if len(ids) > 0 && !s.held(ctx, session) {
				if !s.peer.notify(ctx, "agent-bus: new deliveries are pending; run agent-bus message read.",
					map[string]any{"deliveries": ids}) {
					return
				}
				for _, id := range ids {
					s.hinted[id] = true
				}
				s.observe(ctx, timing, "wake_notification", "notified", session, "")
				continue
			}
			if !nonempty {
				continue
			}
		}
		if !wait(ctx, timing.heartbeat) {
			return
		}
	}
}

func (s *supervisor) readInbox(ctx context.Context) ([]deliveryCandidate, bool, contract.Code) {
	query := map[string]string{"wait_seconds": "30"}
	seen := make(map[string]bool)
	var candidates []deliveryCandidate
	var nonempty bool
	var after int64
	for {
		reply, err := s.client.Call(ctx, cli.Request{Operation: "message.read", Conversation: s.conversation, Query: query})
		if code := codeOf(reply, err); code != contract.CodeOK {
			return nil, false, code
		}
		var page readPage
		if json.Unmarshal(reply.Data, &page) != nil {
			return nil, false, contract.CodeResponseInvalid
		}
		nonempty = nonempty || len(page.Items) > 0
		for _, item := range page.Items {
			id := item.Delivery.ID
			hint := item.Delivery.Consumption == "pending" && !s.hinted[id]
			handover := s.dispatch != nil && item.Delivery.Handover == "not_handed"
			if (hint || handover) && !seen[id] {
				candidates = append(candidates, deliveryCandidate{id: id, kind: item.Message.Kind, to: item.Message.To, hint: hint, handover: handover})
				seen[id] = true
			}
		}
		if !page.More {
			return candidates, nonempty, contract.CodeOK
		}
		if len(page.Items) == 0 || page.Items[len(page.Items)-1].Message.Sequence <= after {
			return nil, false, contract.CodeResponseInvalid
		}
		after = page.Items[len(page.Items)-1].Message.Sequence
		query["after"] = strconv.FormatInt(after, 10)
	}
}
