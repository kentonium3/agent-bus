package wake

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/wake/instructions"
)

func matchesNonce(nonce, candidate string) bool {
	return nonce != "" && subtle.ConstantTimeCompare([]byte(nonce), []byte(candidate)) == 1
}

func (s *supervisor) instructions(ctx context.Context, joined joinResult) string {
	s.peer.tools.clearPresentation()
	nonce, err := cli.GenerateSecret()
	if err != nil {
		s.log.write("could not generate a channel nonce.")
		return ""
	}
	policy, digest := joined.Policy.Policy, joined.Policy.Digest
	content := instructions.Quote(policy.Role.Role, policy.Project, policy.Role.Instructions) +
		fmt.Sprintf("\nAcknowledge them by running:\nagent-bus governance acknowledge --conversation %s --intent %s --digest %s --channel-nonce %s",
			s.conversation, joined.Intent.ID, digest, nonce)
	// Repo pointers follow the quote and the command: they are a project fact,
	// in neither the quoted instructions nor the acknowledged digest (AD-11).
	if len(policy.Repos) != 0 {
		content += "\n\nProject repos (pointers only, not part of the instructions you acknowledge):"
	}
	for _, pointer := range policy.Repos {
		content += fmt.Sprintf("\n- %s: instructions in %s", pointer.Repo, pointer.AgentsMD)
		if pointer.Charter != "" {
			content += ", charter in " + pointer.Charter
		}
	}
	complete := s.peer.tools.present(joined.Intent.ID, digest, nonce)
	written := s.peer.notify(ctx, content, map[string]string{"intent": joined.Intent.ID, "digest": digest, "channel_nonce": nonce})
	complete(written)
	if !written {
		return ""
	}
	return nonce
}

// channelConfirmation is the process-local channel confirmation (AD-9, D102). It
// lives as long as the supervisor process, across continuity rejoins:
//
//	none        + first check       -> one prompt, outstanding(handle)
//	outstanding + matching answer   -> confirmed
//	outstanding + other answer      -> discarded, still outstanding (D93)
//	outstanding + launch deadline   -> unchanged, no prompt
//	any         + continuity rejoin -> unchanged, no prompt
//	confirmed   + anything          -> confirmed for the life of the process
//
// It is separate from the server launch challenge, which proves the current
// binding and is re-read after every binding without prompting.
type channelConfirmation struct {
	checked   bool   // the first check of the process has run
	handle    string // the outstanding handle, if any
	confirmed bool
}

// answer reports the local comparison. Once confirmed, every answer gets
// the already-confirmed receipt for the rest of the process.
func (c *channelConfirmation) answer(candidate string) string {
	if c.confirmed {
		return "already_confirmed"
	}
	if matchesNonce(c.handle, candidate) {
		c.confirmed, c.handle = true, ""
		return "accepted"
	}
	return "stale"
}

// launchChallenge reads the server launch challenge for this binding. A
// binding made by this process reads the current challenge; a startup
// reconnect asks for a fresh one, so an earlier process cannot reuse it.
func (s *supervisor) launchChallenge(ctx context.Context, session sessionView, delay time.Duration) (string, contract.Code) {
	key, err := cli.GenerateSecret()
	if err != nil {
		s.log.write("could not generate a channel confirmation key.")
		return "", ""
	}
	fetch := func(ctx context.Context) (cli.Reply, error) {
		return s.client.LaunchChannelConfirmation(ctx, s.conversation, session.launch, key, !session.currentChallenge)
	}
	reply := s.retry(ctx, delay, fetch, contract.CodeBusy)
	if reply.Code == contract.CodeCouldNotCheck && wait(ctx, delay) {
		reply = s.retry(ctx, delay, fetch, contract.CodeBusy)
	}
	if ctx.Err() != nil {
		return "", ""
	}
	if reply.Code != contract.CodeOK {
		s.log.write("could not obtain the launch readiness challenge.")
		return "", reply.Code
	}
	var data struct {
		Challenge string `json:"readiness_challenge"`
	}
	if json.Unmarshal(reply.Data, &data) != nil || !nonceForm.MatchString(data.Challenge) || matchesNonce(s.confirm.handle, data.Challenge) {
		s.log.write("could not obtain the launch readiness challenge.")
		return "", contract.CodeResponseInvalid
	}
	return data.Challenge, ""
}

// prompt sends the process's one confirmation request and returns its handle,
// or "" if it could not be sent. A lost prompt is not re-sent: restarting the
// seat is the recovery (AD-9 lean note). The wait is bounded so a stalled
// provider cannot stall live; a prompt the writer accepted keeps its handle,
// since a stdout that resumes still delivers it.
func (s *supervisor) prompt(ctx context.Context) string {
	handle, err := cli.GenerateSecret()
	if err != nil {
		s.log.write("could not generate a channel confirmation handle.")
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, terminalNoticeSeconds*s.second)
	defer cancel()
	if accepted, _ := s.peer.post(ctx, "Confirm this wake channel by running: agent-bus attach --conversation "+s.conversation+" --channel-nonce "+handle,
		map[string]string{"channel_nonce": handle}); !accepted {
		return ""
	}
	return handle
}
