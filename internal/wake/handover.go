package wake

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// ProviderDispatch reports whether the provider explicitly accepted the effect.
// A refused or ambiguous dispatch both leave the claim unconfirmed.
type ProviderDispatch func(ctx context.Context, delivery, key string, epoch uint64) bool

func (s *supervisor) handover(ctx context.Context, session, delivery string) {
	intent := struct {
		Version  int    `json:"schema_version"`
		Delivery string `json:"delivery"`
		Epoch    uint64 `json:"handover_epoch,omitempty"`
	}{Version: 1, Delivery: delivery}
	body, _ := json.Marshal(intent)
	reply, err := s.client.Call(ctx, cli.Request{Operation: "wake.handover_claim", Conversation: s.conversation, Body: body})
	var claim struct {
		Delivery struct {
			ID, Recipient, Handover string
			Epoch                   uint64 `json:"handover_epoch"`
			Key                     string `json:"effect_key"`
		}
		Lease struct {
			Epoch    uint64
			Deadline time.Time
		} `json:"handover_lease"`
		Key string `json:"effect_key"`
	}
	key := fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, `["handover",%q]`, delivery)))
	if codeOf(reply, err) != contract.CodeOK || reply.Replayed || json.Unmarshal(reply.Data, &claim) != nil ||
		claim.Delivery.ID != delivery || claim.Delivery.Recipient != session || claim.Delivery.Handover != "handing" ||
		claim.Key != key || claim.Delivery.Key != key || claim.Lease.Epoch == 0 || claim.Delivery.Epoch != claim.Lease.Epoch ||
		ctx.Err() != nil || !s.domainNow().Before(claim.Lease.Deadline) {
		return
	}
	intent.Epoch = claim.Lease.Epoch
	if !s.dispatch(ctx, delivery, key, intent.Epoch) {
		return
	}
	body, _ = json.Marshal(intent)
	_, _ = s.client.Call(ctx, cli.Request{Operation: "wake.handover_confirm", Conversation: s.conversation, Body: body})
}
