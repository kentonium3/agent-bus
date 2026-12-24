package wake

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// choiceLines renders one numbered choice (D107). An operator's command is
// followed by who runs it (D126): the seat's agent relays it, never runs it.
func choiceLines(number int, label, approver string, command *string) []string {
	lines := []string{fmt.Sprintf("%d. %s (%s)", number, label, approver)}
	if command != nil {
		lines = append(lines, *command)
		if approver == "operator" {
			lines = append(lines, "The operator runs this with `!`.")
		}
	}
	return lines
}

// relayQuestions tells the bound session what its seat waits on (D110, D126):
// the ids, numbers, approvers and commands of its own seat.questions read,
// sent only when they change. It reads as this binding's session, never as the
// operator, and answers nothing. A session failure is the poller's to report.
func (s *supervisor) relayQuestions(ctx context.Context, seat string, timing intervals) {
	var last string
	var episode bool
	for ctx.Err() == nil {
		reply, err := s.client.Call(ctx, cli.Request{Operation: "seat.questions", Conversation: s.conversation, Query: map[string]string{"seat": seat}})
		var data struct {
			Questions []struct {
				ID, Kind, Prompt string
				Choices          []struct {
					Number                   int
					Label, Approver, Command string
				}
			}
		}
		switch code := codeOf(reply, err); {
		case sessionFailure(code):
			return
		case transient(code):
			s.logTransport(ctx, &episode, code)
		case code == contract.CodeOK && json.Unmarshal(reply.Data, &data) == nil:
			episode = false
			var lines []string
			for _, question := range data.Questions {
				lines = append(lines, fmt.Sprintf("%s (%s): %s", question.ID, question.Kind, question.Prompt))
				for _, choice := range question.Choices {
					lines = append(lines, choiceLines(choice.Number, choice.Label, choice.Approver, &choice.Command)...)
				}
			}
			// An answered question is no longer relayed; nothing announces it.
			if text := strings.Join(lines, "\n"); text == "" || text != last && s.peer.notify(ctx, text, map[string]string{"seat": seat}) {
				last = text
			}
		}
		if !wait(ctx, s.currentTimers(timing).heartbeat) {
			return
		}
	}
}
