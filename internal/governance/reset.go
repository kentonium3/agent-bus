package governance

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/storage"
)

// ResetWorkspaces removes the workspace approvals that would otherwise authorize
// reuse of a workspace after a restore.
func (s *Service) ResetWorkspaces(tx *storage.Tx) error {
	bucket := s.owned.In(tx)
	var keys [][]any
	if err := bucket.Scan("approvals", nil, func(key []any, raw []byte) error {
		var approval approvalRecord
		if err := json.Unmarshal(raw, &approval); err != nil {
			return err
		}
		if approval.Kind == "workspace_mapping" {
			keys = append(keys, key)
		}
		return nil
	}); err != nil {
		return err
	}
	for _, key := range keys {
		if err := bucket.Delete("approvals", key); err != nil {
			return err
		}
	}
	return nil
}
