package identity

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

var (
	slug          = pattern(`^[a-z][a-z0-9-]{0,47}$`)
	hashShape     = pattern(`^[0-9a-f]{64}$`)
	timestamp     = pattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	nullableTime  = &contract.Shape{Kind: contract.String, Pattern: timestamp.Pattern, Nullable: true}
	text          = &contract.Shape{Kind: contract.String}
	audienceShape = object(false, required("origin", pattern(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)), required("hat", slug))
	issueShape    = object(true, required("bearer_sha256", hashShape), required("max_registrations", integer(1, 100)), required("expires_in_seconds", integer(60, 2592000)))
	registerShape = object(true, required("bearer_sha256", hashShape), required("machine", slug),
		required("provider", enumeration("claude_code", "codex")), required("model", pattern(`^[A-Za-z0-9._-]{1,64}$`)),
		required("capabilities_declared", &contract.Shape{Kind: contract.Array, Items: slug, Unique: true, HasMaxLen: true, MaxLen: 16}))
	renewShape  = object(true, required("bearer_sha256", hashShape))
	listShape   = object(false)
	revokeShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		{Name: "agent", Shape: pattern(`^a-[0-9a-z]{26}$`)}, {Name: "registration_key", Shape: pattern(`^r-[0-9a-z]{26}$`)},
	}, Check: func(obj *contract.Object) *contract.Refusal {
		agent, key := obj.Has("agent"), obj.Has("registration_key")
		if agent != key {
			return nil
		}
		field, reason := "agent", "missing"
		if agent {
			field, reason = "registration_key", "not_allowed"
		}
		return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{"pointer": obj.Pointer(field), "reason": reason})
	}}
)

func identityFamilies() []storage.Family {
	return []storage.Family{
		{Name: "identity/credentials", Kind: storage.Record, Shape: record(
			required("kind", enumeration("base", "session", "operator")), required("subject", text), required("hash", hashShape),
			required("capabilities", &contract.Shape{Kind: contract.Array, Items: text}), required("audience", audienceShape),
			required("issued_at", timestamp), required("expires_at", nullableTime), required("revoked_at", nullableTime),
			contract.Member{Name: "renewed_at", Shape: nullableTime}, required("epoch", integer(1, storage.MaxIdentityEpoch)))},
		{Name: "identity/credential_by_hash", Kind: storage.Index, Shape: object(true, required("target", pattern(`^c-`)))},
		{Name: "identity/registration_keys", Kind: storage.Record, Shape: record(
			required("hash", hashShape), required("status", enumeration("active", "revoked")), required("expires_at", timestamp),
			required("max_registrations", &contract.Shape{Kind: contract.Integer}), required("uses", integer(0, 0)),
			required("epoch", integer(1, storage.MaxIdentityEpoch)))},
		{Name: "identity/lockouts", Kind: storage.Index, Shape: object(true,
			required("failures", integer(1, 5)), required("window_start", timestamp), required("until", nullableTime))},
	}
}
