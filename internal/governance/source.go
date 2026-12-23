package governance

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

// policyExport is a project's team rules. It holds no timer, limit or
// capacity: those are admin settings (D112).
type policyExport struct {
	Version    int                `json:"schema_version"`
	Source     ExportSource       `json:"source"`
	Project    string             `json:"project"`
	Roles      []PolicyRole       `json:"roles"`
	Exceptions []policyException  `json:"exceptions,omitzero"`
	Programs   []exportProgram    `json:"programs,omitzero"`
	Repos      []core.RepoPointer `json:"repos,omitzero"`
}

// PolicyRole is a role as the team rules state it. Digests and stored
// policies use this form, so an admin value can never reach either.
type PolicyRole struct {
	Role          string   `json:"role"`
	NeedsApproval bool     `json:"needs_approval"`
	Instructions  string   `json:"instructions"`
	Grants        []string `json:"grants"`
}

// entry is the role without admin values. Callers that present a role add
// them with withAdminValues, after any digest is computed.
func (r PolicyRole) entry() core.RoleEntry {
	return core.RoleEntry{Role: r.Role, NeedsApproval: r.NeedsApproval, Instructions: r.Instructions, Grants: r.Grants}
}

type policyException struct {
	Name       string            `json:"name"`
	Scope      string            `json:"scope"`
	Rule       exceptionRuleData `json:"rule"`
	ValidUntil string            `json:"valid_until"`
}

type exceptionRuleData struct {
	Grant  string `json:"grant"`
	Effect string `json:"effect"`
}

type exportProgram struct {
	Program    string   `json:"program"`
	Directives []string `json:"directives"`
}

func (SpecKittyExport) Compile(raw json.RawMessage) (Compiled, error) {
	if _, refusal := contract.Decode(raw, exportShape); refusal != nil {
		if data, ok := refusal.Data.(map[string]any); ok {
			if pointer, ok := data["pointer"].(string); ok {
				data["pointer"] = "/export" + pointer
			}
		}
		return Compiled{}, refusal
	}
	var policy policyExport
	if err := json.Unmarshal(raw, &policy); err != nil {
		return Compiled{}, err
	}
	seen := make(map[string]bool, len(policy.Roles))
	for i, role := range policy.Roles {
		if seen[role.Role] {
			return Compiled{}, invalid(fmt.Sprintf("/export/roles/%d/role", i), "format")
		}
		seen[role.Role] = true
	}
	for i, exception := range policy.Exceptions {
		if _, err := contract.ParseTime(exception.ValidUntil); err != nil {
			return Compiled{}, invalid(fmt.Sprintf("/export/exceptions/%d/valid_until", i), "format")
		}
	}
	listed := make(map[string]bool, len(policy.Repos))
	for i, pointer := range policy.Repos {
		if listed[pointer.Repo] {
			return Compiled{}, invalid(fmt.Sprintf("/export/repos/%d/repo", i), "format")
		}
		listed[pointer.Repo] = true
	}
	slices.SortFunc(policy.Roles, func(a, b PolicyRole) int { return strings.Compare(a.Role, b.Role) })
	slices.SortFunc(policy.Repos, func(a, b core.RepoPointer) int { return strings.Compare(a.Repo, b.Repo) })
	projectDigest, roleDigests, err := policyDigests(policy)
	if err != nil {
		return Compiled{}, err
	}
	canonical, err := contract.Canonical(policy)
	if err != nil {
		return Compiled{}, err
	}
	return Compiled{Project: policy.Project, Source: policy.Source, ProjectDigest: projectDigest, Roles: policy.Roles,
		RoleDigests: roleDigests, Policy: canonical}, nil
}
