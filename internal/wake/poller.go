package wake

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

type wakeSeat struct {
	ID          string
	Hold        *bool
	Bound       string `json:"bound_session"`
	Reservation *struct {
		ID           string `json:"launch_id"`
		Conversation string `json:"conversation_ref"`
	}
}

func (s *supervisor) readSeat(ctx context.Context, session sessionView) (wakeSeat, terminal) {
	reply, err := s.client.Call(ctx, cli.Request{
		Operation: "seat.status", Conversation: s.conversation, Query: map[string]string{"seat": *session.Seat},
	})
	var result struct{ Seat wakeSeat }
	if end := stopped(reply, err); end.code != contract.CodeOK {
		return result.Seat, end
	}
	seat := &result.Seat
	if json.Unmarshal(reply.Data, &result) != nil || seat.ID != *session.Seat || seat.Hold == nil {
		return *seat, terminal{code: contract.CodeResponseInvalid}
	}
	if seat.Reservation == nil && seat.Bound == session.ID && session.launch == "" && s.launch == "" {
		return *seat, terminal{code: contract.CodeOK} // A join seat: bound, never launched (D-9).
	}
	if seat.Reservation == nil || seat.Bound != session.ID || seat.Reservation.Conversation != s.conversation ||
		!contract.ValidLaunchID(seat.Reservation.ID) || session.launch != "" && seat.Reservation.ID != session.launch ||
		s.launch != "" && seat.Reservation.ID != s.launch {
		return *seat, terminal{code: contract.CodeStateConflict}
	}
	return *seat, terminal{code: contract.CodeOK}
}

func (s *supervisor) held(ctx context.Context, session sessionView) (bool, terminal) {
	if session.Seat == nil {
		return false, terminal{}
	}
	seat, end := s.readSeat(ctx, session)
	return end.code != contract.CodeOK || *seat.Hold, end
}

type readPage struct {
	Items []struct {
		Message  json.RawMessage
		Delivery struct{ ID, Consumption, Handover string }
	}
	More bool
}

func (s *supervisor) poll(ctx context.Context, session sessionView, timing intervals, failures chan<- terminal, preferences *preferenceCache) {
	// Keep program presentations for this binding, even across gaps in inbox visibility.
	presented := make(map[string]bool)
	var episode bool
	for ctx.Err() == nil {
		candidates, last, warnings, end := s.readInbox(ctx, presented)
		var notified bool
		if end.code == contract.CodeOK {
			var ids []string
			var programs []deliveryCandidate
			signals := make(map[string]string) // the newest pending signal of each type
			if len(candidates) > 0 {
				status, read := preferences.read(ctx, s, session.ID)
				if sessionFailure(read.code) {
					reportFailure(ctx, failures, read)
					return
				}
				for _, candidate := range candidates {
					if candidate.handover {
						s.handover(ctx, session.ID, candidate.id)
					}
					switch {
					case candidate.program != "":
						if status.Preferences.Wake == "on" {
							programs = append(programs, candidate)
						}
					case candidate.hint && status.Preferences.allows(session.ID, candidate):
						ids = append(ids, candidate.id)
						if candidate.signal != "" {
							signals[candidate.signalType] = candidate.signal
						}
					}
				}
			}
			if len(ids)+len(programs) > 0 {
				// A session failure on the seat read ends the binding like one
				// on the inbox read; other read errors keep their fallback.
				held, side := s.held(ctx, session)
				if sessionFailure(side.code) {
					reportFailure(ctx, failures, side)
					return
				}
				if !held {
					var complete bool
					notified, end, complete = s.notifyPending(ctx, session.ID, programs, ids, signals, presented, warnings)
					if notified {
						s.observe(ctx, s.currentTimers(timing), "wake_notification", "notified", session, "")
					}
					if !complete {
						return
					}
				}
			}
		}
		if sessionFailure(end.code) {
			reportFailure(ctx, failures, end)
			return
		}
		if end.code != contract.CodeOK {
			s.logTransport(ctx, &episode, end.code)
		} else {
			episode = false
			if !notified && last > 0 {
				s.awaitNewer(ctx, last, s.currentTimers(timing).heartbeat)
			}
			continue
		}
		if !wait(ctx, s.currentTimers(timing).heartbeat) {
			return
		}
	}
}

// awaitNewer returns when the inbox has an item after last, or after one
// heartbeat. The caller then reads the whole inbox again: only that read
// notifies, and only it sees a lower sequence that has become visible.
func (s *supervisor) awaitNewer(ctx context.Context, last int64, heartbeat time.Duration) {
	deadline := time.Now().Add(heartbeat)
	for left := heartbeat; left > 0 && ctx.Err() == nil; left = time.Until(deadline) {
		held := min(30*time.Second, (left + time.Second - 1).Truncate(time.Second))
		// An answer that came early must not turn this into a busy loop.
		again := time.Now().Add(min(held, left))
		reply, err := s.client.Call(ctx, cli.Request{Operation: "message.read", Conversation: s.conversation, Query: map[string]string{
			"after": strconv.FormatInt(last, 10), "limit": "1", "wait_seconds": strconv.Itoa(int(held / time.Second)),
		}})
		end := stopped(reply, err)
		if sessionFailure(end.code) {
			return // The full read meets the same refusal and reports it.
		}
		var page struct {
			Items []struct{ Message struct{ Sequence int64 } }
		}
		if end.code != contract.CodeOK || json.Unmarshal(reply.Data, &page) != nil {
			again = deadline
		} else if len(page.Items) > 0 {
			if page.Items[0].Message.Sequence > last {
				return
			}
			again = deadline
		}
		wait(ctx, time.Until(again))
	}
}

// readInbox also returns the highest sequence it saw, 0 for an empty inbox.
func (s *supervisor) readInbox(ctx context.Context, presented map[string]bool) ([]deliveryCandidate, int64, []cli.Warning, terminal) {
	limit := s.pageLimit
	if limit == 0 {
		limit = 50
	}
	query := map[string]string{"wait_seconds": "30", "limit": strconv.Itoa(limit)}
	seen := make(map[string]bool)
	var candidates []deliveryCandidate
	var after int64
	for {
		reply, err := s.client.Call(ctx, cli.Request{Operation: "message.read", Conversation: s.conversation, Query: query})
		if end := stopped(reply, err); end.code != contract.CodeOK {
			if end.code == contract.CodeResponseTooLarge && limit > 1 {
				limit /= 2
				s.pageLimit = limit
				query["limit"] = strconv.Itoa(limit)
				continue
			}
			// At limit 1 an oversized delivery logs response_too_large and blocks wakes until read or acknowledged (lead ruling Q2, 2026-12-12).
			return nil, 0, nil, end
		}
		var page readPage
		if json.Unmarshal(reply.Data, &page) != nil {
			return nil, 0, nil, terminal{code: contract.CodeResponseInvalid}
		}
		var last int64
		for _, item := range page.Items {
			var message struct {
				ID, Kind, Conversation string
				Sequence               int64
				To                     []string
				Sender                 struct{ Session, Role string }
				Alert                  json.RawMessage
			}
			if json.Unmarshal(item.Message, &message) != nil {
				return nil, 0, nil, terminal{code: contract.CodeResponseInvalid}
			}
			last = message.Sequence
			program, isProgram := strings.CutPrefix(message.Conversation, "program:")
			if !isProgram {
				program = ""
			} else {
				message.To = nil
			}
			id := item.Delivery.ID
			hint := item.Delivery.Consumption == "pending" && !s.hinted[id] && !presented[id]
			handover := program == "" && s.dispatch != nil && item.Delivery.Handover == "not_handed"
			if (hint || handover) && !seen[id] {
				signalType, signal := readSignal(message.Alert)
				candidates = append(candidates, deliveryCandidate{
					signalType: signalType, signal: signal,
					id: id, kind: message.Kind, to: message.To, hint: hint, handover: handover,
					program: program, messageID: message.ID, senderSession: message.Sender.Session,
					senderRole: message.Sender.Role, sequence: message.Sequence,
				})
				seen[id] = true
			}
		}
		if !page.More {
			return candidates, max(after, last), reply.Warnings, terminal{code: contract.CodeOK}
		}
		if last <= after {
			return nil, 0, nil, terminal{code: contract.CodeResponseInvalid}
		}
		after = last
		query["after"] = strconv.FormatInt(after, 10)
	}
}
