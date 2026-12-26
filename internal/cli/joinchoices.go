package cli

import (
	"context"
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// JoinChoice is one published role in the join.choices answer (D134). Reason
// is empty exactly when the role is accepting.
type JoinChoice struct {
	Project   string `json:"project"`
	Role      string `json:"role"`
	Accepting bool   `json:"accepting"`
	Reason    string `json:"reason,omitempty"`
}

// The command row is in commands.go; the result form is read from the frozen
// CLI schema, so a reply that does not fit it is response_invalid.
func init() {
	resultShapes["join.choices"] = resultDefs.forms(readResultSchema("cli", "join.choices"), false)
}

// JoinChoices reads the pairs the operator's join form is built from, in the
// server's order. It goes through the join.choices command row, so it takes
// the credential session.join takes for the conversation: the base one while
// it has no session. The read starts no join. A refused read is returned as
// its refusal, unmapped.
func (c *Client) JoinChoices(ctx context.Context, conversation string) ([]JoinChoice, error) {
	reply, err := c.Call(ctx, Request{Operation: "join.choices", Conversation: conversation})
	if err != nil {
		return nil, err
	}
	if contract.Status(reply.Code) != "ok" {
		return nil, enrollRefusal(reply, reply.Command)
	}
	var data struct {
		Pairs []JoinChoice `json:"pairs"`
	}
	if err := json.Unmarshal(reply.Data, &data); err != nil {
		return nil, contract.Refuse(contract.CodeResponseInvalid)
	}
	return data.Pairs, nil
}
