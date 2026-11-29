package wake

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

type holdCheck interface {
	held(context.Context, sessionView) bool
}

// Slice 1 sessions have no seats. Slice 4 can supply a seat.status check.
type seatless struct{}

func (seatless) held(context.Context, sessionView) bool { return false }

type readPage struct {
	Items []struct {
		Message  struct{ Sequence int64 }
		Delivery struct{ ID, Consumption string }
	}
	More bool
}

func (s *supervisor) poll(ctx context.Context, session sessionView, timing intervals, failures chan<- contract.Code) {
	var episode bool
	for ctx.Err() == nil {
		ids, nonempty, code := s.readInbox(ctx)
		if sessionFailure(code) {
			reportFailure(ctx, failures, code)
			return
		}
		if code != contract.CodeOK {
			s.logTransport(ctx, &episode, code)
		} else {
			episode = false
			if len(ids) > 0 && !s.hold.held(ctx, session) {
				if !s.peer.notify(ctx, "agent-bus: new deliveries are pending; run agent-bus message read.",
					map[string]any{"deliveries": ids}) {
					return
				}
				for _, id := range ids {
					s.hinted[id] = true
				}
				s.observe(ctx, timing, "wake_notification", "notified")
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

func (s *supervisor) readInbox(ctx context.Context) ([]string, bool, contract.Code) {
	query := map[string]string{"wait_seconds": "30"}
	seen := make(map[string]bool)
	var ids []string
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
			if item.Delivery.Consumption == "pending" && !s.hinted[id] && !seen[id] {
				ids = append(ids, id)
				seen[id] = true
			}
		}
		if !page.More {
			return ids, nonempty, contract.CodeOK
		}
		if len(page.Items) == 0 || page.Items[len(page.Items)-1].Message.Sequence <= after {
			return nil, false, contract.CodeResponseInvalid
		}
		after = page.Items[len(page.Items)-1].Message.Sequence
		query["after"] = strconv.FormatInt(after, 10)
	}
}
