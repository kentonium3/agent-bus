package wake

import (
	"context"
	"crypto/subtle"
	"fmt"

	"github.com/kentonium3/agent-bus/internal/cli"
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
	content := fmt.Sprintf("agent-bus: your instructions as %s in %s follow. %s Acknowledge them by running: agent-bus governance acknowledge --conversation %s --intent %s --digest %s --channel-nonce %s",
		policy.Role.Role, policy.Project, policy.Role.Instructions, s.conversation, joined.Intent.ID, digest, nonce)
	complete := s.peer.tools.present(joined.Intent.ID, digest, nonce)
	written := s.peer.notify(ctx, content, map[string]any{"intent": joined.Intent.ID, "digest": digest, "channel_nonce": nonce})
	complete(written)
	if !written {
		return ""
	}
	return nonce
}

func (s *supervisor) challenge(ctx context.Context) string {
	nonce, err := cli.GenerateSecret()
	if err != nil {
		s.log.write("could not generate a channel nonce.")
		return ""
	}
	s.peer.notify(ctx, "Confirm this wake channel by running: agent-bus attach --conversation "+s.conversation+" --channel-nonce "+nonce,
		map[string]any{"channel_nonce": nonce})
	return nonce
}
