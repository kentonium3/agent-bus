package governance

import (
	"encoding/json"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func enumeration(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}
func integer(min, max int64) *contract.Shape {
	return &contract.Shape{Kind: contract.Integer, HasMin: true, Min: min, HasMax: max != 0, Max: max}
}
func object(version bool, members ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Version: version, Members: members}
}

func invalid(pointer, reason string) *contract.Refusal {
	return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{"pointer": pointer, "reason": reason})
}

var (
	slug         = contract.PatternedString(`^[a-z][a-z0-9-]{0,47}$`)
	hash         = contract.PatternedString(`^[0-9a-f]{64}$`)
	timestamp    = contract.PatternedString(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	boolean      = &contract.Shape{Kind: contract.Boolean}
	intentID     = contract.PatternedString(`^j-[0-9a-z]{26}$`)
	programID    = contract.PatternedString(`^[a-z0-9][a-z0-9-]{0,63}$`)
	bearerID     = contract.PatternedString(`^c-[0-9a-z]{26}$`)
	workspaceRef = contract.PatternedString(`^[A-Za-z0-9_-]{1,64}$`)
	grant        = enumeration("send", "respond", "assign", "roster", "remove", "work", "observe", "wake", "reconcile")
	// A role states team rules only. Its limit and capacity are admin settings (D112).
	roleShape = object(false, contract.RequiredMember("role", slug), contract.RequiredMember("needs_approval", boolean), contract.RequiredMember("instructions", &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 32768}),
		contract.RequiredMember("grants", &contract.Shape{Kind: contract.Array, Unique: true, Items: grant}))
	exceptionScope  = contract.PatternedString(`^(project|role:[a-z][a-z0-9-]{0,47}|base:c-[0-9a-z]{26})$`)
	exceptionRule   = object(false, contract.RequiredMember("grant", grant), contract.RequiredMember("effect", enumeration("allow", "deny")))
	exceptionFields = []contract.Member{
		contract.RequiredMember("scope", exceptionScope), contract.RequiredMember("name", slug),
		contract.RequiredMember("rule", exceptionRule), contract.RequiredMember("valid_until", timestamp),
	}
	directivesShape = &contract.Shape{Kind: contract.Array, Items: &contract.Shape{
		Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 65536,
	}}
	exportShape    = newExportShape()
	planShape      = object(true, contract.RequiredMember("export", exportShape))
	publishShape   = object(true, contract.RequiredMember("export", exportShape), contract.RequiredMember("approved_digest", hash), contract.RequiredMember("expected_revision", integer(0, 0)))
	configureShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		contract.RequiredMember("action", enumeration("create", "approve_intent", "approve_workspace")), contract.RequiredMember("project", slug), {Name: "intent", Shape: &contract.Shape{Kind: contract.Any}},
		{Name: "role", Shape: slug},
	}, Check: func(obj *contract.Object) *contract.Refusal {
		action, _ := obj.Get("action")
		if action == "create" && obj.Has("intent") {
			return invalid("", "unknown_member")
		}
		if action != "create" {
			value, exists := obj.Get("intent")
			path := obj.Pointer("intent")
			if !exists {
				return invalid(path, "missing")
			}
			id, ok := value.(string)
			if !ok {
				return invalid(path, "type")
			}
			if !intentID.Pattern.MatchString(id) {
				return invalid(path, "format")
			}
		}
		if action == "approve_intent" {
			if !obj.Has("role") {
				return invalid(obj.Pointer("role"), "missing")
			}
		} else if obj.Has("role") {
			return invalid("", "unknown_member")
		}
		return nil
	}}
)

var roleFilterShape = &contract.Shape{Kind: contract.Array, Items: object(false,
	contract.RequiredMember("project", slug),
	contract.RequiredMember("roles", &contract.Shape{Kind: contract.Array, Items: slug, HasMinLen: true, MinLen: 1, Unique: true}))}

var programConfigureShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
	contract.RequiredMember("program", programID),
	contract.RequiredMember("projects", &contract.Shape{Kind: contract.Array, Items: slug, HasMinLen: true, MinLen: 1, Unique: true}),
	contract.RequiredMember("directives", directivesShape),
	{Name: "role_filter", Shape: roleFilterShape},
}, Check: func(obj *contract.Object) *contract.Refusal {
	filter, _ := obj.Get("role_filter")
	entries, _ := filter.([]any)
	projects, _ := obj.Get("projects")
	seen := make(map[any]bool, len(entries))
	for _, entry := range entries {
		row := entry.(*contract.Object)
		project, _ := row.Get("project")
		if seen[project] || !slices.Contains(projects.([]any), project) {
			return invalid(row.Pointer("project"), "format")
		}
		seen[project] = true
	}
	return nil
}}

var inspectShape = object(false,
	contract.Member{Name: "project", Shape: slug},
	contract.Member{Name: "role", Shape: slug},
	contract.Member{Name: "base", Shape: bearerID},
	contract.Member{Name: "scope", Shape: contract.PatternedString(`^(project|program:[a-z0-9][a-z0-9-]{0,63})$`)})

var statusShape = object(false, contract.Member{Name: "project", Shape: slug})

// repoPath is a repo-relative path with no parent segment (common.schema.json repos).
var repoPath = contract.PatternedString(`^(?:[A-Za-z0-9_-]|\.+[A-Za-z0-9_-])[A-Za-z0-9._-]*(?:/(?:[A-Za-z0-9_-]|\.+[A-Za-z0-9_-])[A-Za-z0-9._-]*)*$`)

func newExportShape() *contract.Shape {
	shape := object(false, contract.RequiredMember("schema_version", &contract.Shape{Kind: contract.Integer}),
		contract.RequiredMember("source", object(false, contract.RequiredMember("name", contract.PatternedString(`^[a-z][a-z0-9-]{0,63}$`)),
			contract.RequiredMember("revision", contract.PatternedString(`^[A-Za-z0-9._-]{1,64}$`)))), contract.RequiredMember("project", slug),
		contract.RequiredMember("roles", &contract.Shape{Kind: contract.Array, Items: roleShape, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 16}),
		contract.Member{Name: "exceptions", Shape: &contract.Shape{Kind: contract.Array, Items: object(false, exceptionFields...)}},
		contract.Member{Name: "programs", Shape: &contract.Shape{Kind: contract.Array, Items: object(false,
			contract.RequiredMember("program", programID), contract.RequiredMember("directives", directivesShape))}},
		// Store format 6 (D110, C-8): an export may list the project's repos.
		contract.Member{Name: "repos", Shape: &contract.Shape{Kind: contract.Array, Unique: true, Items: object(false,
			contract.RequiredMember("repo", contract.PatternedString(`^[A-Za-z0-9_-][A-Za-z0-9_.-]*/[A-Za-z0-9_-][A-Za-z0-9_.-]*$`)),
			contract.RequiredMember("agents_md", repoPath), contract.Member{Name: "charter", Shape: repoPath})}},
	)
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		// Version 3 is the only export version (D112). Older ones are refused
		// before this shape runs, with their obsolete members (obsolete.go).
		if version, _ := obj.Get("schema_version"); version != json.Number("3") {
			return contract.Refuse(contract.CodeVersionUnsupported)
		}
		return nil
	}
	return shape
}

func approvalShape() *contract.Shape {
	shape := storage.RecordShape(nil, contract.RequiredMember("kind", enumeration("intent", "workspace_mapping")), contract.RequiredMember("bound_to", intentID),
		contract.RequiredMember("approved_by", contract.PatternedString(`^(c-[0-9a-z]{26}|first_use)$`)), contract.RequiredMember("approved_at", timestamp), contract.RequiredMember("state", enumeration("approved", "consumed")),
		contract.Member{Name: "base", Shape: bearerID}, contract.Member{Name: "project", Shape: slug},
		contract.Member{Name: "role", Shape: slug}, contract.Member{Name: "workspace_ref", Shape: workspaceRef},
		// Store format 6 (D110, C-3): a seat grant records the launch it was issued for.
		contract.Member{Name: "basis", Shape: object(false, contract.RequiredMember("seat", slug),
			contract.RequiredMember("launch_id", contract.PatternedString(`^l-[0-9a-z]{26}$`)), contract.RequiredMember("approved_at", timestamp))})
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		kind, _ := obj.Get("kind")
		// A seat grant is a scoped intent approval by an operator credential.
		if by, _ := obj.Get("approved_by"); obj.Has("basis") && (kind != "intent" || !obj.Has("project") || by == "first_use") {
			return invalid(obj.Pointer("basis"), "unknown_member")
		}
		if kind == "intent" {
			if obj.Has("base") || obj.Has("workspace_ref") {
				return invalid("", "unknown_member")
			}
			if obj.Has("project") && !obj.Has("role") {
				return invalid(obj.Pointer("role"), "missing")
			}
			if obj.Has("role") && !obj.Has("project") {
				return invalid(obj.Pointer("project"), "missing")
			}
			return nil
		}
		if obj.Has("role") {
			return invalid("", "unknown_member")
		}
		for _, name := range []string{"base", "project", "workspace_ref"} {
			if !obj.Has(name) {
				return invalid(obj.Pointer(name), "missing")
			}
		}
		if state, _ := obj.Get("state"); state != "approved" {
			return invalid(obj.Pointer("state"), "format")
		}
		return nil
	}
	return shape
}

func governanceFamilies() []storage.Family {
	return []storage.Family{
		{Name: "governance/projects", Kind: storage.Record, Shape: storage.RecordShape(nil, contract.RequiredMember("enabled", boolean))},
		{Name: "governance/roles", Kind: storage.Record, Shape: storage.RecordShape(nil, contract.RequiredMember("project", slug), contract.RequiredMember("role", roleShape))},
		{Name: "governance/policies", Kind: storage.Record, Shape: storage.RecordShape(nil, contract.RequiredMember("project", slug), contract.RequiredMember("project_digest", hash),
			contract.RequiredMember("roles", &contract.Shape{Kind: contract.Array, Items: object(false, contract.RequiredMember("role", slug), contract.RequiredMember("digest", hash))}), contract.RequiredMember("policy", exportShape))},
		{Name: "governance/policy_current", Kind: storage.Index, Shape: object(true, contract.RequiredMember("target", integer(1, 0)))},
		{Name: "governance/approvals", Kind: storage.Record, Shape: approvalShape()},
		{Name: "governance/programs", Kind: storage.Record, Shape: storage.RecordShape(programID,
			contract.RequiredMember("projects", &contract.Shape{Kind: contract.Array, Items: slug, HasMinLen: true, MinLen: 1, Unique: true}),
			contract.RequiredMember("directives", directivesShape), contract.RequiredMember("digest", hash), contract.Member{Name: "role_filter", Shape: roleFilterShape})},
	}
}

// obsoleteExport lists every member of a request's export that is now an
// admin setting, in one refusal (D112). It reads the parsed body before the
// shape check, so an old export learns everything to remove at once instead
// of failing on its first unknown member. An export of version 1 or 2 is
// refused even when it carries none.
func obsoleteExport(body any) *contract.Refusal {
	request, _ := body.(*contract.Object)
	if request == nil {
		return nil
	}
	value, _ := request.Get("export")
	members, old := ObsoleteExportMembers(value)
	if len(members) == 0 && !old {
		return nil
	}
	return contract.Refuse(contract.CodeAdminSettingInExport).WithData(map[string]any{"members": members, "required_version": exportVersion})
}

// exportVersion is the only export version plan and publish accept.
const exportVersion = 3

// ObsoleteExportMembers returns the pointer of each admin setting in a parsed
// export: the timers first, then each role's limit and capacity in role
// order. It also reports whether the export states version 1 or 2.
func ObsoleteExportMembers(value any) (members []string, old bool) {
	members = []string{}
	export, _ := value.(*contract.Object)
	if export == nil {
		return members, false
	}
	if export.Has("expiry") {
		members = append(members, export.Pointer("expiry"))
	}
	roles, _ := export.Get("roles")
	list, _ := roles.([]any)
	for _, item := range list {
		role, _ := item.(*contract.Object)
		if role == nil {
			continue
		}
		for _, name := range []string{"limit", "capacity"} {
			if role.Has(name) {
				members = append(members, role.Pointer(name))
			}
		}
	}
	version, _ := export.Get("schema_version")
	return members, version == json.Number("1") || version == json.Number("2")
}

// obsoleteProgram refuses program floors, which only the settings file sets.
func obsoleteProgram(body any) *contract.Refusal {
	if request, _ := body.(*contract.Object); request != nil && request.Has("floors") {
		return contract.Refuse(contract.CodeAdminSettingInExport).WithData(map[string]any{"members": []string{request.Pointer("floors")}})
	}
	return nil
}
