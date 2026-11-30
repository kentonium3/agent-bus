package governance

import (
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// EffectivePolicy reads grants and the project-scope acknowledgement digest
// for one role and authenticated base at the caller's authorization time.
func (s *Service) EffectivePolicy(tx *storage.Tx, project, role, base string, now time.Time) (core.PolicyView, bool, error) {
	// The embedded export in governance/policies is the sole authority for
	// exceptions. The governance/exceptions family is never written here.
	_, policy, exists, err := s.currentPolicy(tx, project)
	if err != nil || !exists {
		return core.PolicyView{}, false, err
	}
	for _, entry := range policy.Roles {
		if entry.Role == role {
			view, err := effective(policy, entry, base, now)
			return view, err == nil, err
		}
	}
	return core.PolicyView{}, false, nil
}

func effective(policy policyExport, role core.RoleEntry, base string, now time.Time) (core.PolicyView, error) {
	var live []policyException
	role.Grants = slices.Clone(role.Grants)
	for _, exception := range policy.Exceptions {
		if exception.Scope != "project" && exception.Scope != "role:"+role.Role && exception.Scope != "base:"+base {
			continue
		}
		until, err := contract.ParseTime(exception.ValidUntil)
		if err != nil {
			return core.PolicyView{}, err
		}
		if !now.Before(until) {
			continue
		}
		live = append(live, exception)
		grant := exception.Rule.Grant
		index := slices.Index(role.Grants, grant)
		switch {
		case exception.Rule.Effect == "allow" && index < 0:
			role.Grants = append(role.Grants, grant)
		case exception.Rule.Effect == "deny" && index >= 0:
			role.Grants = slices.Delete(role.Grants, index, index+1)
		}
	}
	// The effective digest includes only the live exceptions for this scope.
	policy.Exceptions = live
	fields := digestFields(policy)
	fields["role"] = role
	digest, err := digestOf(fields)
	return core.PolicyView{Digest: digest, Role: role, Expiry: policy.Expiry}, err
}
