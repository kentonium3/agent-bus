package governance

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (*Service) Current(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
	return core.PolicyView{}, false, contract.ErrNotBuilt
}
func (*Service) Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
	return core.RoleEntry{}, false, contract.ErrNotBuilt
}
func (*Service) Roles(tx *storage.Tx) ([]core.ProjectRole, error) { return nil, contract.ErrNotBuilt }
func (*Service) Approval(tx *storage.Tx, intentID string) (core.ApprovalView, bool, error) {
	return core.ApprovalView{}, false, contract.ErrNotBuilt
}
func (*Service) ConsumeApproval(tx *storage.Tx, id string) error { return contract.ErrNotBuilt }
func (*Service) Project(tx *storage.Tx, project string) (bool, error) {
	return false, contract.ErrNotBuilt
}
func (*Service) Expiry(tx *storage.Tx, project string) (core.Expiry, bool, error) {
	return core.Expiry{}, false, contract.ErrNotBuilt
}
func (SpecKittyExport) Compile(export json.RawMessage) (Compiled, error) {
	return Compiled{}, contract.ErrNotBuilt
}

// governanceOps registers governance.plan, governance.publish and project.configure.
func (s *Service) governanceOps() []op.Op  { panic(contract.ErrNotBuilt) }
func governanceFamilies() []storage.Family { panic(contract.ErrNotBuilt) }
