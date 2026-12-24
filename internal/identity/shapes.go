package identity

import (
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

var (
	slug          = contract.PatternedString(`^[a-z][a-z0-9-]{0,47}$`)
	hashShape     = contract.PatternedString(`^[0-9a-f]{64}$`)
	timestamp     = contract.PatternedString(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	nullableTime  = &contract.Shape{Kind: contract.String, Pattern: timestamp.Pattern, Nullable: true}
	text          = &contract.Shape{Kind: contract.String}
	audienceShape = object(false, contract.RequiredMember("origin", contract.PatternedString(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)), contract.RequiredMember("hat", slug))
	issueShape    = object(true, contract.RequiredMember("bearer_sha256", hashShape), contract.RequiredMember("max_registrations", integer(1, 100)), contract.RequiredMember("expires_in_seconds", integer(60, 2592000)))
	registerShape = object(true, contract.RequiredMember("bearer_sha256", hashShape), contract.RequiredMember("machine", slug),
		contract.RequiredMember("provider", enumeration("claude_code", "codex")), contract.RequiredMember("model", contract.PatternedString(`^[A-Za-z0-9._-]{1,64}$`)),
		contract.RequiredMember("capabilities_declared", &contract.Shape{Kind: contract.Array, Items: slug, Unique: true, HasMaxLen: true, MaxLen: 16}))
	renewShape  = object(true, contract.RequiredMember("bearer_sha256", hashShape))
	listShape   = object(false)
	revokeShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		{Name: "agent", Shape: contract.PatternedString(`^a-[0-9a-z]{26}$`)}, {Name: "registration_key", Shape: contract.PatternedString(`^r-[0-9a-z]{26}$`)},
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
		{Name: "identity/credentials", Kind: storage.Record, Shape: storage.RecordShape(nil,
			contract.RequiredMember("kind", enumeration("base", "session", "operator", "producer")), contract.RequiredMember("subject", text), contract.RequiredMember("hash", hashShape),
			contract.RequiredMember("capabilities", &contract.Shape{Kind: contract.Array, Items: text}), contract.RequiredMember("audience", audienceShape),
			contract.RequiredMember("issued_at", timestamp), contract.RequiredMember("expires_at", nullableTime), contract.RequiredMember("revoked_at", nullableTime),
			contract.Member{Name: "renewed_at", Shape: nullableTime}, contract.RequiredMember("epoch", integer(1, storage.MaxIdentityEpoch)))},
		{Name: "identity/credential_by_hash", Kind: storage.Index, Shape: object(true, contract.RequiredMember("target", contract.PatternedString(`^c-`)))},
		{Name: "identity/registration_keys", Kind: storage.Record, Shape: storage.RecordShape(nil,
			contract.RequiredMember("hash", hashShape), contract.RequiredMember("status", enumeration("active", "revoked")), contract.RequiredMember("expires_at", timestamp),
			contract.RequiredMember("max_registrations", &contract.Shape{Kind: contract.Integer}), contract.RequiredMember("uses", integer(0, 0)),
			contract.RequiredMember("epoch", integer(1, storage.MaxIdentityEpoch)))},
		{Name: "identity/lockouts", Kind: storage.Index, Shape: object(true,
			contract.RequiredMember("failures", integer(1, 5)), contract.RequiredMember("window_start", timestamp), contract.RequiredMember("until", nullableTime))},
	}
}
