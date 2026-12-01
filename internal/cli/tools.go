package cli

import (
	"context"
	"io"
)

// ToolRequest constructs the same first-call request as a CLI invocation.
func ToolRequest(args []string, stdin io.Reader) (Request, error) {
	inv, refusal := parseArgs(args)
	if refusal != nil {
		return Request{}, refusal
	}
	if inv.help || inv.method == "" {
		return Request{}, usage(inv.command)
	}
	return inv.request(stdin)
}

type toolReplayBinding struct {
	operation, conversation string
}

// ReplayToolAttempt requires a session-bound context from BindSession.
func (c *Client) ReplayToolAttempt(ctx context.Context, ref, operation, conversation string) (Reply, error) {
	return c.ReplayAttempt(context.WithValue(ctx, toolReplayBinding{}, toolReplayBinding{operation, conversation}), ref)
}
