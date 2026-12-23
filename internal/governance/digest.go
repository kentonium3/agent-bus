package governance

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func policyDigests(policy policyExport) (string, []RoleDigest, error) {
	// Published digests cover the exported exceptions, including expired ones.
	fields := acknowledgementFields(policy)
	roles := make([]RoleDigest, 0, len(policy.Roles))
	for _, role := range policy.Roles {
		fields["role"] = role
		digest, err := digestOf(fields)
		if err != nil {
			return "", nil, err
		}
		roles = append(roles, RoleDigest{Role: role.Role, Digest: digest})
	}
	// The project digest binds the operator's approval of every role and of the
	// repo list (AD-11). The repo list enters no acknowledgement digest.
	delete(fields, "role")
	fields["roles"] = policy.Roles
	if len(policy.Repos) != 0 {
		fields["repos"] = policy.Repos
	}
	digest, err := digestOf(fields)
	return digest, roles, err
}

// acknowledgementFields is the shared input for role and effective
// acknowledgement digests.
func acknowledgementFields(policy policyExport) map[string]any {
	version := digestVersion(policy)
	fields := map[string]any{"schema_version": version, "project": policy.Project}
	if version == 2 {
		if len(policy.Exceptions) != 0 {
			fields["exceptions"] = policy.Exceptions
		}
		if len(policy.Programs) != 0 {
			fields["programs"] = policy.Programs
		}
	}
	return fields
}

// digestVersion is the version a digest states. Export version 3 removed
// members and changed no digest rule, so it is mapped explicitly: a policy
// with exceptions or programs hashes as version 2, and any other as version 1.
// Without the mapping a version 3 policy would lose its exceptions from every
// digest. No digest from before D112 can equal one made here: those always
// covered a role's limit, and the project digest also covered the timers.
func digestVersion(policy policyExport) int {
	if policy.Version != 3 {
		return policy.Version
	}
	if len(policy.Exceptions) != 0 || len(policy.Programs) != 0 {
		return 2
	}
	return 1
}

func digestOf(value any) (string, error) {
	raw, err := contract.Canonical(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
