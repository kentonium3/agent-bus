package governance

import (
	"encoding/json"
	"regexp"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func pattern(expr string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(expr)}
}
func enumeration(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}
func integer(min, max int64) *contract.Shape {
	return &contract.Shape{Kind: contract.Integer, HasMin: true, Min: min, HasMax: max != 0, Max: max}
}
func required(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape, Required: true}
}
func object(version bool, members ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Version: version, Members: members}
}
func record(fields ...contract.Member) *contract.Shape {
	return recordWithID(&contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 300}, fields...)
}
func recordWithID(id *contract.Shape, fields ...contract.Member) *contract.Shape {
	return object(true, append([]contract.Member{
		required("id", id),
		required("revision", integer(1, 0)), required("generation", integer(1, 0)),
		required("created_at", timestamp), required("updated_at", timestamp),
		required("last_change", object(false, required("by", enumeration("command", "rule")),
			required("name", pattern(`^[a-z][a-z0-9_.]{0,63}$`)), required("actor", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 64}))),
	}, fields...)...)
}

func invalid(pointer, reason string) *contract.Refusal {
	return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{"pointer": pointer, "reason": reason})
}

var (
	slug         = pattern(`^[a-z][a-z0-9-]{0,47}$`)
	hash         = pattern(`^[0-9a-f]{64}$`)
	timestamp    = pattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	boolean      = &contract.Shape{Kind: contract.Boolean}
	intentID     = pattern(`^j-[0-9a-z]{26}$`)
	programID    = pattern(`^[a-z0-9][a-z0-9-]{0,63}$`)
	bearerID     = pattern(`^c-[0-9a-z]{26}$`)
	workspaceRef = pattern(`^[A-Za-z0-9_-]{1,64}$`)
	shortTimer   = integer(1, 3600)
	longTimer    = integer(1, 31536000)
	expiryShape  = object(false, required("session_lease_seconds", longTimer), required("heartbeat_seconds", shortTimer),
		required("retirement_seconds", longTimer), required("observation_interval_seconds", shortTimer),
		required("handover_lease_seconds", longTimer), required("join_intent_seconds", longTimer),
		required("launch_join_seconds", longTimer), required("stall_not_begun_seconds", longTimer))
	grant     = enumeration("send", "respond", "assign", "roster", "remove", "work", "observe", "wake", "reconcile")
	roleShape = object(false, required("role", slug), required("limit", integer(1, 64)), required("capacity", integer(0, 64)),
		required("needs_approval", boolean), required("instructions", &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 32768}),
		required("grants", &contract.Shape{Kind: contract.Array, Unique: true, Items: grant}))
	exceptionScope  = pattern(`^(project|role:[a-z][a-z0-9-]{0,47}|base:c-[0-9a-z]{26})$`)
	exceptionRule   = object(false, required("grant", grant), required("effect", enumeration("allow", "deny")))
	exceptionFields = []contract.Member{
		required("scope", exceptionScope), required("name", slug),
		required("rule", exceptionRule), required("valid_until", timestamp),
	}
	directivesShape = &contract.Shape{Kind: contract.Array, Items: &contract.Shape{
		Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 65536,
	}}
	exportShape    = newExportShape()
	planShape      = object(true, required("export", exportShape))
	publishShape   = object(true, required("export", exportShape), required("approved_digest", hash), required("expected_revision", integer(0, 0)))
	configureShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		required("action", enumeration("create", "approve_intent", "approve_workspace")), required("project", slug), {Name: "intent", Shape: &contract.Shape{Kind: contract.Any}},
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

var programConfigureShape = object(true, required("program", programID),
	required("projects", &contract.Shape{Kind: contract.Array, Items: slug, HasMinLen: true, MinLen: 1, Unique: true}),
	required("directives", directivesShape))

var inspectShape = object(false,
	contract.Member{Name: "project", Shape: slug},
	contract.Member{Name: "role", Shape: slug},
	contract.Member{Name: "base", Shape: bearerID},
	contract.Member{Name: "scope", Shape: pattern(`^(project|program:[a-z0-9][a-z0-9-]{0,63})$`)})

var statusShape = object(false, contract.Member{Name: "project", Shape: slug})

func newExportShape() *contract.Shape {
	shape := object(false, required("schema_version", &contract.Shape{Kind: contract.Integer}),
		required("source", object(false, required("name", pattern(`^[a-z][a-z0-9-]{0,63}$`)),
			required("revision", pattern(`^[A-Za-z0-9._-]{1,64}$`)))), required("project", slug),
		required("roles", &contract.Shape{Kind: contract.Array, Items: roleShape, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 16}),
		required("expiry", expiryShape),
		contract.Member{Name: "exceptions", Shape: &contract.Shape{Kind: contract.Array, Items: object(false, exceptionFields...)}},
		contract.Member{Name: "programs", Shape: &contract.Shape{Kind: contract.Array, Items: object(false,
			required("program", programID), required("directives", directivesShape))}},
	)
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		switch version, _ := obj.Get("schema_version"); version {
		case json.Number("1"):
			if obj.Has("exceptions") || obj.Has("programs") {
				return invalid("", "unknown_member")
			}
		case json.Number("2"):
		default:
			return contract.Refuse(contract.CodeVersionUnsupported)
		}
		return nil
	}
	return shape
}

func approvalShape() *contract.Shape {
	shape := record(required("kind", enumeration("intent", "workspace_mapping")), required("bound_to", intentID),
		required("approved_by", pattern(`^(c-[0-9a-z]{26}|first_use)$`)), required("approved_at", timestamp), required("state", enumeration("approved", "consumed")),
		contract.Member{Name: "base", Shape: bearerID}, contract.Member{Name: "project", Shape: slug},
		contract.Member{Name: "role", Shape: slug}, contract.Member{Name: "workspace_ref", Shape: workspaceRef})
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		kind, _ := obj.Get("kind")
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
		{Name: "governance/projects", Kind: storage.Record, Shape: record(required("enabled", boolean))},
		{Name: "governance/roles", Kind: storage.Record, Shape: record(required("project", slug), required("role", roleShape))},
		{Name: "governance/policies", Kind: storage.Record, Shape: record(required("project", slug), required("project_digest", hash),
			required("roles", &contract.Shape{Kind: contract.Array, Items: object(false, required("role", slug), required("digest", hash))}), required("policy", exportShape))},
		{Name: "governance/policy_current", Kind: storage.Index, Shape: object(true, required("target", integer(1, 0)))},
		{Name: "governance/approvals", Kind: storage.Record, Shape: approvalShape()},
		{Name: "governance/programs", Kind: storage.Record, Shape: recordWithID(programID,
			required("projects", &contract.Shape{Kind: contract.Array, Items: slug, HasMinLen: true, MinLen: 1, Unique: true}),
			required("directives", directivesShape), required("digest", hash))},
	}
}
