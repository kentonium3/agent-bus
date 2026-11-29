package cli

import (
	"context"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

// Join selects the continuity bearer for a matching session or uses the base
// bearer and pending join state when the conversation has no session.
func (c *Client) Join(ctx context.Context, conversation string, scope *JoinScope) (Reply, error) {
	return Reply{}, contract.ErrNotBuilt
}
func (c *Client) Acknowledge(ctx context.Context, conversation, intentID string, choice int) (Reply, error) {
	return Reply{}, contract.ErrNotBuilt
}

// Recover replays a pending credential rotation for attach. It leaves the
// existing session entry in place when recovery is absent or refused.
func (c *Client) Recover(ctx context.Context, conversation string) (Reply, error) {
	return Reply{}, contract.ErrNotBuilt
}
func (l *Local) ReadPolicy(conversation string) (core.Expiry, error) {
	return core.Expiry{}, contract.ErrNotBuilt
}
func (l *Local) WritePolicy(conversation string, expiry core.Expiry) error {
	return contract.ErrNotBuilt
}
func (l *Local) ReadNonce(conversation string) (string, error) { return "", contract.ErrNotBuilt }
func (l *Local) RemoveNonce(conversation string) error         { return contract.ErrNotBuilt }

// GenerateSecret supplies the common opaque bearer generator to provisioning.
func GenerateSecret() (string, error) { return "", contract.ErrNotBuilt }

func (l *Local) WriteNonce(conversation, nonce string) error {
	return contract.ErrNotBuilt
}

func (c *Client) executeWrite(ctx context.Context, command writeCommand) (Reply, error) {
	return Reply{}, contract.ErrNotBuilt
}
