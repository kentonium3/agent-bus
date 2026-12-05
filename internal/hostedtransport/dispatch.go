//go:build hostedintegration && (linux || darwin)

package hostedtransport

import (
	"context"
	"encoding/json"
)

const dispatchMethod = "orchestration.dispatchCommand"

type DispatchInput struct {
	ThreadID, CommandID, MessageID, Text string
}

type DispatchResult struct{ Sequence uint64 }

func (e Environment) Dispatch(ctx context.Context, c Credential, in DispatchInput) (DispatchResult, error) {
	payload, _ := json.Marshal(map[string]any{
		"type": "message.dispatch", "commandId": in.CommandID, "threadId": in.ThreadID,
		"messageId": in.MessageID, "text": in.Text, "attachments": []struct{}{},
		"dispatchMode": map[string]string{"type": "start_immediately"}, "createdBy": "user", "creationSource": "web",
	})
	return e.dispatchCommand(ctx, c, payload)
}

func (e Environment) dispatchCommand(ctx context.Context, c Credential, payload []byte) (DispatchResult, error) {
	var reply map[string]*uint64
	if err := e.rpc(ctx, c, dispatchMethod, payload, &reply, "", nil); err != nil {
		return DispatchResult{}, err
	}
	if len(reply) != 1 || reply["sequence"] == nil {
		return DispatchResult{}, RPCError{ResponseInvalid, true}
	}
	return DispatchResult{Sequence: *reply["sequence"]}, nil
}
