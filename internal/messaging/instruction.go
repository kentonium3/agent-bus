package messaging

import (
	"errors"
	"fmt"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// PublishInstructionChanged publishes one system message for an affected live
// session as part of the caller's transaction.
func (s *Service) PublishInstructionChanged(tx *storage.Tx, project, session, scope, digest string) (string, error) {
	if session == "" || scope == "" || digest == "" {
		return "", errors.New("instruction change requires a session, scope and digest")
	}
	recipient, ok, err := s.deps.Members.Session(tx, session)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errors.New("instruction change recipient missing")
	}
	subject := "Instructions changed"
	body := fmt.Sprintf("The instructions for %s changed (digest %s). Run %q to read them, then acknowledge the digest that inspect shows.",
		scope, digest, contract.InspectInstructionsCommand(recipient.ConversationRef))
	if _, program := programOf(scope); program {
		inspect := programInspectCommand(recipient.ConversationRef, scope)
		acknowledge := fmt.Sprintf("agent-bus governance acknowledge --conversation %s --scope %s --digest %s", recipient.ConversationRef, scope, digest)
		body = fmt.Sprintf("The instructions for %s changed (digest %s). Run %q to read them, then acknowledge with %q.", scope, digest, inspect, acknowledge)
	}
	defer tx.Change(tx.CurrentChange())
	tx.Change(storage.Change{By: "rule", Name: "instruction_changed"})
	published, err := s.publish(tx, core.NewMessage{
		Project: project, Kind: "instruction_changed", Sender: core.MessageSender{Kind: "system", Component: "governance"},
		To: []string{session}, Recipients: []string{session}, Subject: &subject, Body: body,
	})
	return published.ID, err
}
