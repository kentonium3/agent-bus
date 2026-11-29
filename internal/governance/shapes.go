package governance

import (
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
	return object(true, append([]contract.Member{
		required("id", &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 300}),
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
	slug        = pattern(`^[a-z][a-z0-9-]{0,47}$`)
	hash        = pattern(`^[0-9a-f]{64}$`)
	timestamp   = pattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	boolean     = &contract.Shape{Kind: contract.Boolean}
	intentID    = pattern(`^j-[0-9a-z]{26}$`)
	shortTimer  = integer(1, 3600)
	longTimer   = integer(1, 31536000)
	expiryShape = object(false, required("session_lease_seconds", longTimer), required("heartbeat_seconds", shortTimer),
		required("retirement_seconds", longTimer), required("observation_interval_seconds", shortTimer),
		required("handover_lease_seconds", longTimer), required("join_intent_seconds", longTimer),
		required("launch_join_seconds", longTimer), required("stall_not_begun_seconds", longTimer))
	roleShape = object(false, required("role", slug), required("limit", integer(1, 64)), required("capacity", integer(0, 64)),
		required("needs_approval", boolean), required("instructions", &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 32768}),
		required("grants", &contract.Shape{Kind: contract.Array, Unique: true, Items: enumeration("send", "respond", "assign", "roster", "remove", "work", "observe", "wake", "reconcile")}))
	exportShape = object(true, required("source", object(false, required("name", pattern(`^[a-z][a-z0-9-]{0,63}$`)),
		required("revision", pattern(`^[A-Za-z0-9._-]{1,64}$`)))), required("project", slug),
		required("roles", &contract.Shape{Kind: contract.Array, Items: roleShape, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 16}), required("expiry", expiryShape))
	planShape      = object(true, required("export", exportShape))
	publishShape   = object(true, required("export", exportShape), required("approved_digest", hash), required("expected_revision", integer(0, 0)))
	configureShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		required("action", enumeration("create", "approve_intent")), required("project", slug), {Name: "intent", Shape: &contract.Shape{Kind: contract.Any}},
	}, Check: func(obj *contract.Object) *contract.Refusal {
		action, _ := obj.Get("action")
		if action == "create" && obj.Has("intent") {
			return invalid("", "unknown_member")
		}
		if action == "approve_intent" {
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
		return nil
	}}
)

func governanceFamilies() []storage.Family {
	return []storage.Family{
		{Name: "governance/projects", Kind: storage.Record, Shape: record(required("enabled", boolean))},
		{Name: "governance/roles", Kind: storage.Record, Shape: record(required("project", slug), required("role", roleShape))},
		{Name: "governance/policies", Kind: storage.Record, Shape: record(required("project", slug), required("project_digest", hash),
			required("roles", &contract.Shape{Kind: contract.Array, Items: object(false, required("role", slug), required("digest", hash))}), required("policy", exportShape))},
		{Name: "governance/policy_current", Kind: storage.Index, Shape: object(true, required("target", integer(1, 0)))},
		{Name: "governance/approvals", Kind: storage.Record, Shape: record(required("kind", enumeration("intent")), required("bound_to", intentID),
			required("approved_by", pattern(`^c-[0-9a-z]{26}$`)), required("approved_at", timestamp), required("state", enumeration("approved", "consumed")))},
	}
}
