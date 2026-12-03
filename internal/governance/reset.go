package governance

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/storage"
)

// ResetWorkspaces removes the workspace approvals that would otherwise authorize
// reuse of a workspace after a restore.
func (s *Service) ResetWorkspaces(tx *storage.Tx) error {
	return s.owned.In(tx).DeleteScanned("approvals", func(_ []any, raw []byte) (bool, error) {
		var approval approvalRecord
		if err := json.Unmarshal(raw, &approval); err != nil {
			return false, err
		}
		return approval.Kind == "workspace_mapping", nil
	})
}
