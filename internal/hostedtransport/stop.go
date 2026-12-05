//go:build hostedintegration && (linux || darwin)

package hostedtransport

import (
	"context"
	"crypto/rand"
	"encoding/json"
)

const forceStopMethod = "orchestration.forceStopThread"

// Superseded means T3 refused a force-stop because a newer run started.
const Superseded Kind = "T3 force-stop superseded"

// Interrupt requests an interrupt of one exact run and returns its command receipt.
func (e Environment) Interrupt(ctx context.Context, c Credential, threadID, runID string) (DispatchResult, error) {
	if threadID == "" || runID == "" {
		return DispatchResult{}, ResponseInvalid
	}
	payload, _ := json.Marshal(map[string]string{
		"type": "run.interrupt", "commandId": rand.Text(), "threadId": threadID, "runId": runID,
	})
	return e.dispatchCommand(ctx, c, payload)
}

// ForceStop targets one run. The call has no deduplication.
// Only the projection can establish teardown.
func (e Environment) ForceStop(ctx context.Context, c Credential, threadID, runID string) (string, error) {
	if threadID == "" || runID == "" {
		return "", ResponseInvalid
	}
	payload, _ := json.Marshal(map[string]string{"threadId": threadID, "runId": runID})
	var reply struct{ Outcome string }
	if err := e.rpc(ctx, c, forceStopMethod, payload, &reply, "", nil); err != nil {
		return "", err
	}
	switch reply.Outcome {
	case "killed", "released", "releasing", "shared":
		return reply.Outcome, nil
	default:
		return "", RPCError{ResponseInvalid, true}
	}
}
