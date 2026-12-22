package wake

import (
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func reportAnswer(local *cli.Local, conversation, candidate string, deadline time.Time, second time.Duration, log *diagnostic) int {
	id, err := local.SubmitNonce(conversation, candidate, deadline)
	var receipt string
	for id != "" && err == nil {
		time.Sleep(max(0, min(second/8, time.Until(deadline))))
		final := !time.Now().Before(deadline)
		receipt, err = local.AnswerReceipt(conversation, id, deadline, final)
		if final || receipt != "" {
			break
		}
	}
	if err != nil {
		log.write(string(codeOf(cli.Reply{}, err)))
		return 2
	}
	switch receipt {
	case "accepted":
		return 0
	case "already_confirmed":
		log.write("this wake channel is already confirmed; nothing to do.")
		return 0
	case "stale":
		log.write(terminalText(contract.CodeChannelAnswerStale))
	default:
		log.write(strings.ReplaceAll(terminalText(contract.CodeChannelAnswerNotConsumed), "<conversation>", conversation))
	}
	return 2
}
