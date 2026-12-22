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
	// The project digest binds the operator's approval, so it keeps the timers
	// and the repo list (AD-11). Neither enters an acknowledgement digest.
	delete(fields, "role")
	fields["roles"] = policy.Roles
	fields["expiry"] = policy.Expiry
	if len(policy.Repos) != 0 {
		fields["repos"] = policy.Repos
	}
	digest, err := digestOf(fields)
	return digest, roles, err
}

// acknowledgementFields is the shared input for role and effective
// acknowledgement digests. It leaves out expiry (D95): timers reach sessions
// on the operational path, so a timer-only change stales no acknowledgement.
func acknowledgementFields(policy policyExport) map[string]any {
	fields := map[string]any{"schema_version": policy.Version, "project": policy.Project}
	if policy.Version == 2 {
		if len(policy.Exceptions) != 0 {
			fields["exceptions"] = policy.Exceptions
		}
		if len(policy.Programs) != 0 {
			fields["programs"] = policy.Programs
		}
	}
	return fields
}

func digestOf(value any) (string, error) {
	raw, err := contract.Canonical(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
