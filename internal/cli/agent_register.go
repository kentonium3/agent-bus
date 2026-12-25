package cli

import (
	"context"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// RegisterAgent runs identity.register for this profile as the command line
// does: the same grammar, attempt record and bearer store. The operation reads
// the secret from its file; the caller never holds it.
func RegisterAgent(ctx context.Context, secretFile, provider, model string) error {
	inv, refusal := parseArgs([]string{"identity", "register", "--registration-secret-file", secretFile, "--provider", provider, "--model", model})
	if refusal != nil {
		return refusal
	}
	reply, err := inv.call(ctx, nil, nil, nil)
	if err != nil || contract.Status(reply.Code) == "ok" {
		return err
	}
	// The code, the command and the retry delay are kept; the refusal's data is not.
	refusal = contract.Refuse(reply.Code).WithCommand(reply.Command)
	refusal.RetryAfter = reply.RetryAfter
	return refusal
}
