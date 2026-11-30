package governance

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func policyDigests(policy policyExport) (string, []RoleDigest, error) {
	// Published digests cover the exported exceptions, including expired ones.
	fields := digestFields(policy)
	roles := make([]RoleDigest, 0, len(policy.Roles))
	for _, role := range policy.Roles {
		fields["role"] = role
		digest, err := digestOf(fields)
		if err != nil {
			return "", nil, err
		}
		roles = append(roles, RoleDigest{Role: role.Role, Digest: digest})
	}
	delete(fields, "role")
	fields["roles"] = policy.Roles
	digest, err := digestOf(fields)
	return digest, roles, err
}

func digestFields(policy policyExport) map[string]any {
	fields := map[string]any{"schema_version": policy.Version, "project": policy.Project, "expiry": policy.Expiry}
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
