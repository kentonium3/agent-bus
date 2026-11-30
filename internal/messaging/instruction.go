package messaging

import (
	"errors"
	"fmt"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// PublishInstructionChanged publishes one system message for an affected live
// session as part of the caller's transaction.
func (s *Service) PublishInstructionChanged(tx *storage.Tx, project, session, scope, digest string) (string, error) {
	if session == "" || scope == "" || digest == "" {
		return "", errors.New("instruction change requires a session, scope and digest")
	}
	subject := "Instructions changed"
	body := fmt.Sprintf(`The instructions for %s changed (digest %s). Run "agent-bus governance inspect" to read them, then acknowledge with "agent-bus governance acknowledge".`, scope, digest)
	defer tx.Change(tx.CurrentChange())
	tx.Change(storage.Change{By: "rule", Name: "instruction_changed"})
	published, err := s.publish(tx, core.NewMessage{
		Project: project, Kind: "instruction_changed", Sender: core.MessageSender{Kind: "system", Component: "governance"},
		To: []string{session}, Recipients: []string{session}, Subject: &subject, Body: body,
	})
	return published.ID, err
}
