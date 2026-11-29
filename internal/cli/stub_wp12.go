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

// Acknowledge sends the intent and presented digest. The optional channel
// nonce is stored only as local attempt input and is never sent.
func (c *Client) Acknowledge(ctx context.Context, conversation, intentID, digest string, channelNonce *string) (Reply, error) {
	return Reply{}, contract.ErrNotBuilt
}

// ReplayAttempt resends the retained body with the same retry key, using the
// same membership-binding and settlement rules as --attempt.
func (c *Client) ReplayAttempt(ctx context.Context, ref string) (Reply, error) {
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

// TakeNonce reads and removes the candidate without racing WriteNonce.
// found is false when no candidate exists.
func (l *Local) TakeNonce(conversation string) (nonce string, found bool, err error) {
	return "", false, contract.ErrNotBuilt
}

// InstallOperator revalidates the tuple under WP11's locked store mutation
// primitive and reports whether it published a change, including an
// operator-only change when the client configuration and tuple already match.
// WP12 owns this mutation so it uses the same interrupted-preparation sweep
// as other locked writes and preserves pending entries with a bound intent.
func (l *Local) InstallOperator(tuple ProvisioningTuple, bearer string) (changed bool, err error) {
	return false, contract.ErrNotBuilt
}

// GenerateSecret supplies the common opaque bearer generator to provisioning.
func GenerateSecret() (string, error) { return "", contract.ErrNotBuilt }

func (l *Local) WriteNonce(conversation, nonce string) error {
	return contract.ErrNotBuilt
}

func (c *Client) executeWrite(ctx context.Context, command writeCommand) (Reply, error) {
	return Reply{}, contract.ErrNotBuilt
}
