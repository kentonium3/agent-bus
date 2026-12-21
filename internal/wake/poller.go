package wake

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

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
		Message  json.RawMessage
		Delivery struct{ ID, Consumption, Handover string }
	}
	More bool
}

func (s *supervisor) poll(ctx context.Context, session sessionView, timing intervals, failures chan<- contract.Code, preferences *preferenceCache) {
	// Keep program presentations for this binding, even across gaps in inbox visibility.
	presented := make(map[string]bool)
	var episode bool
	for ctx.Err() == nil {
		candidates, nonempty, stale, code := s.readInbox(ctx, presented)
		var notified bool
		if code == contract.CodeOK {
			var ids []string
			var programs []deliveryCandidate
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
					switch {
					case candidate.program != "":
						if status.Preferences.Wake == "on" {
							programs = append(programs, candidate)
						}
					case candidate.hint && status.Preferences.allows(session.ID, candidate):
						ids = append(ids, candidate.id)
					}
				}
			}
			if len(ids)+len(programs) > 0 && !s.held(ctx, session) {
				var complete bool
				var reminder string
				if stale {
					reminder = s.staleReminders(ctx, session.ID)
				}
				notified, code, complete = s.notifyPending(ctx, session.ID, programs, ids, presented, reminder)
				if notified {
					s.observe(ctx, s.currentTimers(timing), "wake_notification", "notified", session, "")
				}
				if !complete {
					return
				}
			}
		}
		if sessionFailure(code) {
			reportFailure(ctx, failures, code)
			return
		}
		if code != contract.CodeOK {
			s.logTransport(ctx, &episode, code)
		} else {
			episode = false
			if notified || !nonempty {
				continue
			}
		}
		if !wait(ctx, s.currentTimers(timing).heartbeat) {
			return
		}
	}
}

func (s *supervisor) readInbox(ctx context.Context, presented map[string]bool) ([]deliveryCandidate, bool, bool, contract.Code) {
	limit := s.pageLimit
	if limit == 0 {
		limit = 50
	}
	query := map[string]string{"wait_seconds": "30", "limit": strconv.Itoa(limit)}
	seen := make(map[string]bool)
	var candidates []deliveryCandidate
	var nonempty, stale bool
	var after int64
	for {
		reply, err := s.client.Call(ctx, cli.Request{Operation: "message.read", Conversation: s.conversation, Query: query})
		if code := codeOf(reply, err); code != contract.CodeOK {
			if code == contract.CodeResponseTooLarge && limit > 1 {
				limit /= 2
				s.pageLimit = limit
				query["limit"] = strconv.Itoa(limit)
				continue
			}
			// At limit 1 an oversized delivery logs response_too_large and blocks wakes until read or acknowledged (lead ruling Q2, 2026-12-12).
			return nil, false, false, code
		}
		var page readPage
		if json.Unmarshal(reply.Data, &page) != nil {
			return nil, false, false, contract.CodeResponseInvalid
		}
		stale = stale || slices.Contains(reply.Warnings, contract.WarnAcknowledgementStale)
		nonempty = nonempty || len(page.Items) > 0
		var last int64
		for _, item := range page.Items {
			var message struct {
				ID, Kind, Conversation string
				Sequence               int64
				To                     []string
				Sender                 struct{ Session, Role string }
			}
			if json.Unmarshal(item.Message, &message) != nil {
				return nil, false, false, contract.CodeResponseInvalid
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
				candidates = append(candidates, deliveryCandidate{
					id: id, kind: message.Kind, to: message.To, hint: hint, handover: handover,
					program: program, messageID: message.ID, senderSession: message.Sender.Session,
					senderRole: message.Sender.Role, sequence: message.Sequence,
				})
				seen[id] = true
			}
		}
		if !page.More {
			return candidates, nonempty, stale, contract.CodeOK
		}
		if last <= after {
			return nil, false, false, contract.CodeResponseInvalid
		}
		after = last
		query["after"] = strconv.FormatInt(after, 10)
	}
}

// staleReminders reads session status after an inbox read carried
// acknowledgement_stale and returns one reminder line per stale scope (D98),
// or "" if status cannot be read; the wake still goes out.
func (s *supervisor) staleReminders(ctx context.Context, session string) string {
	state, err := s.local.ReadConversation(s.conversation)
	var reply cli.Reply
	if err == nil {
		reply, err = s.client.Call(ctx, cli.Request{Operation: "session.status", Conversation: s.conversation,
			Query: map[string]string{"project": state.Project, "session": session}})
	}
	var data struct {
		Stale []struct {
			Scope    string
			NextStep string `json:"next_step"`
		} `json:"stale_acknowledgements"`
	}
	if codeOf(reply, err) != contract.CodeOK || json.Unmarshal(reply.Data, &data) != nil {
		if ctx.Err() == nil {
			s.log.write("could not read session status for the acknowledgement reminder.")
		}
		return ""
	}
	lines := make([]string, 0, len(data.Stale))
	for _, stale := range data.Stale {
		lines = append(lines, staleReminder(stale.Scope, stale.NextStep))
	}
	return strings.Join(lines, "\n")
}

// staleReminder is one wake reminder line, naming the exact inspect command
// session status gave for the scope.
func staleReminder(scope, next string) string {
	return "agent-bus: instructions for " + scope + " changed; inspect them with " + next + ", then acknowledge."
}
