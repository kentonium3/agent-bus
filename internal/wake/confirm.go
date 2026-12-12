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
	complete := s.peer.tools.present(joined.Intent.ID, digest, nonce)
	written := s.peer.notify(ctx, content, map[string]string{"intent": joined.Intent.ID, "digest": digest, "channel_nonce": nonce})
	complete(written)
	if !written {
		return ""
	}
	s.nonceDeadline = time.Now().Add(defaultSeconds * s.second)
	return nonce
}

type channelConfirmation struct {
	handle, challenge string
}

func (s *supervisor) challenge(ctx context.Context, session sessionView, current bool, delay time.Duration) (channelConfirmation, contract.Code) {
	handle, err := cli.GenerateSecret()
	if err != nil {
		s.log.write("could not generate a channel confirmation handle.")
		return channelConfirmation{}, ""
	}
	confirmation := channelConfirmation{handle: handle}
	if session.launch != "" {
		key, err := cli.GenerateSecret()
		if err != nil {
			s.log.write("could not generate a channel confirmation key.")
			return channelConfirmation{}, ""
		}
		fetch := func(ctx context.Context) (cli.Reply, error) {
			return s.client.LaunchChannelConfirmation(ctx, s.conversation, session.launch, key, !current)
		}
		reply := s.retry(ctx, delay, fetch, contract.CodeBusy)
		if reply.Code == contract.CodeCouldNotCheck && wait(ctx, delay) {
			reply = s.retry(ctx, delay, fetch, contract.CodeBusy)
		}
		if ctx.Err() != nil {
			return channelConfirmation{}, ""
		}
		if reply.Code != contract.CodeOK {
			s.log.write("could not obtain the launch readiness challenge.")
			return channelConfirmation{}, reply.Code
		}
		var data struct {
			Challenge string `json:"readiness_challenge"`
		}
		if json.Unmarshal(reply.Data, &data) != nil || !nonceForm.MatchString(data.Challenge) || matchesNonce(handle, data.Challenge) {
			s.log.write("could not obtain the launch readiness challenge.")
			return channelConfirmation{}, contract.CodeResponseInvalid
		}
		confirmation.challenge = data.Challenge
	}
	if !s.peer.notify(ctx, "Confirm this wake channel by running: agent-bus attach --conversation "+s.conversation+" --channel-nonce "+handle,
		map[string]string{"channel_nonce": handle}) {
		return channelConfirmation{}, ""
	}
	s.nonceDeadline = time.Now().Add(defaultSeconds * s.second)
	return confirmation, ""
}
