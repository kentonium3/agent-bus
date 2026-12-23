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
	record, policy, exists, err := s.currentPolicy(tx, project)
	if err != nil || !exists {
		return core.PolicyView{}, false, err
	}
	for _, entry := range policy.Roles {
		if entry.Role == role {
			restoreGeneration, err := tx.LastRestoreGeneration()
			if err != nil {
				return core.PolicyView{}, false, err
			}
			view, err := effective(policy, entry, base, now, record.Generation, restoreGeneration)
			// The digest covers team rules only, so the admin's values cannot stale it.
			view.Role, view.Expiry = s.withAdminValues(project, view.Role), s.presented(project)
			return view, err == nil, err
		}
	}
	return core.PolicyView{}, false, nil
}

func effective(policy policyExport, role PolicyRole, base string, now time.Time, policyGeneration, restoreGeneration uint64) (core.PolicyView, error) {
	var live []policyException
	var denied []string
	role.Grants = slices.Clone(role.Grants)
	for _, exception := range policy.Exceptions {
		appliesToBase := exception.Scope == "base:"+base && (exception.Rule.Effect != "allow" || policyGeneration > restoreGeneration)
		if exception.Scope != "project" && exception.Scope != "role:"+role.Role && !appliesToBase {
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
		switch {
		case exception.Rule.Effect == "allow" && !slices.Contains(role.Grants, grant):
			role.Grants = append(role.Grants, grant)
		case exception.Rule.Effect == "deny":
			denied = append(denied, grant)
		}
	}
	if len(denied) > 0 {
		role.Grants = slices.DeleteFunc(role.Grants, func(grant string) bool {
			return slices.Contains(denied, grant)
		})
	}
	// Project standing covers the role policy and its live exceptions. Program
	// directives have separate standing, and an unmodified role keeps its v1 digest.
	policy.Exceptions = live
	policy.Programs = nil
	if len(live) == 0 {
		policy.Version = 1
	}
	fields := acknowledgementFields(policy)
	fields["role"] = role
	digest, err := digestOf(fields)
	return core.PolicyView{Digest: digest, Role: role.entry(), Repos: policy.Repos}, err
}
