package membership

import (
	"regexp"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var (
	workspaceReferenceShape   = pattern(`^[A-Za-z0-9_-]{1,64}$`)
	acknowledgementScopeShape = pattern(`^(project|program:[a-z0-9][a-z0-9-]{0,63})$`)
)

var joinShape = func() *contract.Shape {
	shape := versioned(
		required("conversation_ref", pattern(`^[A-Za-z0-9._:-]{1,128}$`)),
		contract.Member{Name: "bearer_sha256", Shape: shaShape},
		contract.Member{Name: "project", Shape: slugShape},
		contract.Member{Name: "role", Shape: slugShape},
		contract.Member{Name: "launch_id", Shape: pattern(`^l-[0-9a-z]{26}$`)},
		contract.Member{Name: "launch_proof", Shape: pattern(`^[A-Za-z0-9_-]{43}$`)},
		contract.Member{Name: "channel_confirmation", Shape: strEnum("current", "fresh")},
		contract.Member{Name: "from_intent", Shape: intentIDShape},
		contract.Member{Name: "workspace_ref", Shape: workspaceReferenceShape},
		contract.Member{Name: "choice", Shape: strEnum("accept_offer", "decline_offer", "use_approved_clone")},
	)
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		if obj.Has("channel_confirmation") {
			for _, field := range []string{"launch_id", "launch_proof"} {
				if !obj.Has(field) {
					return invalidSeatField("/"+field, "missing")
				}
			}
			for _, field := range []string{"bearer_sha256", "project", "role", "from_intent", "choice", "workspace_ref"} {
				if obj.Has(field) {
					return invalidSeatField("/"+field, "not_allowed")
				}
			}
			return nil
		}
		if !obj.Has("bearer_sha256") {
			return invalidSeatField("/bearer_sha256", "missing")
		}
		if obj.Has("choice") && !obj.Has("from_intent") {
			return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{
				"pointer": obj.Pointer("from_intent"), "reason": "missing",
			})
		}
		if obj.Has("launch_id") {
			if !obj.Has("launch_proof") {
				return invalidSeatField("/launch_proof", "missing")
			}
			return nil
		}
		var missing string
		switch {
		case obj.Has("launch_proof"):
			missing = "launch_id"
		case obj.Has("project") && !obj.Has("role"):
			missing = "role"
		case obj.Has("role") && !obj.Has("project"):
			missing = "project"
		default:
			return nil
		}
		return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{
			"pointer": obj.Pointer(missing), "reason": "missing",
		})
	}
	return shape
}()

var acknowledgeShape = versioned(
	contract.Member{Name: "intent", Shape: intentIDShape},
	required("digest", shaShape),
	contract.Member{Name: "scope", Shape: acknowledgementScopeShape},
)

func membershipFamilies() []storage.Family {
	text := &contract.Shape{Kind: contract.String}
	ts := pattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	positive := &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}
	conv := pattern(`^[A-Za-z0-9._:-]{1,128}$`)
	agent := pattern(`^a-[0-9a-z]{26}$`)
	bearer := pattern(`^c-[0-9a-z]{26}$`)
	launch := pattern(`^l-[0-9a-z]{26}$`)
	approval := pattern(`^p-[0-9a-z]{26}$`)
	provider := strEnum("claude_code", "codex")
	record := func(fields ...contract.Member) *contract.Shape {
		return versioned(append([]contract.Member{
			required("id", &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 300}),
			required("revision", positive), required("generation", positive), required("created_at", ts), required("updated_at", ts),
			required("last_change", object(required("by", strEnum("command", "rule")),
				required("name", pattern(`^[a-z][a-z0-9_.]{0,63}$`)),
				required("actor", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 64}))),
		}, fields...)...)
	}
	choice := object(required("number", positive),
		required("label", &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 200}),
		required("command", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 400}),
		required("approver", strEnum("agent", "operator")))
	reservation := object(required("launch_id", launch), required("conversation_ref", conv), required("launcher", bearer),
		required("launch_proof_sha256", shaShape), required("mode", strEnum("new", "resume")), required("reserved_at", ts),
		required("join_deadline", ts), required("dispatch", strEnum("outstanding", "completed", "abandoned", "unknown")),
		required("process", strEnum("alive", "absent", "unknown")),
		contract.Member{Name: "readiness_challenge", Shape: pattern(`^[A-Za-z0-9_-]{43}$`)})
	offer := object(required("by", pattern(`^(operator|s-[0-9a-z]{26})$`)),
		required("project", slugShape), required("role", slugShape))
	workspace := object(required("reference", workspaceReferenceShape), required("mapping_id", nullable(approval)))
	return []storage.Family{
		{Name: "membership/agents", Kind: storage.Record, Shape: record(
			required("machine", slugShape), required("provider", provider), required("model", text),
			required("capabilities_declared", &contract.Shape{Kind: contract.Array, Items: slugShape}), required("base", bearer))},
		{Name: "membership/join_intents", Kind: storage.Record, Shape: record(
			required("state", strEnum("available", "offered", "choosing_workspace", "awaiting_approval", "awaiting_acknowledgement", "joined", "cancelled", "expired", "superseded")),
			required("principal", object(required("agent", agent), required("base", bearer))), required("conversation_ref", conv),
			required("hat", slugShape), required("origin", pattern(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)),
			required("scope", nullable(object(required("project", slugShape), required("role", slugShape)))),
			required("presented_digest", nullable(shaShape)), required("approval", nullable(approval)),
			required("choices", &contract.Shape{Kind: contract.Array, Items: choice}), required("deadline", ts),
			required("launch_id", nullable(launch)), required("bearer_sha256", shaShape), required("session", nullable(sessionIDShape)),
			contract.Member{Name: "offer", Shape: nullable(offer)}, contract.Member{Name: "workspace", Shape: nullable(workspace)})},
		{Name: "membership/acknowledgements", Kind: storage.Record, Shape: record(
			required("session", sessionIDShape), required("scope", acknowledgementScopeShape), required("digest", shaShape),
			required("state", strEnum("current", "stale")), required("acknowledged_at", ts),
			contract.Member{Name: "notified_digest", Shape: shaShape})},
		{Name: "membership/seats", Kind: storage.Record, Shape: record(
			required("project", slugShape), required("role", slugShape), required("machine", slugShape),
			required("backend", strEnum("terminal", "hosted")), required("provider", provider),
			required("workspace", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 4096,
				Pattern: regexp.MustCompile(`^/[^\r\n\x{2028}\x{2029}]*$`)}),
			required("state", strEnum("vacant", "starting", "ready", "paused", "uncertain", "retired")), required("hold", boolShape),
			required("hold_epoch", &contract.Shape{Kind: contract.Integer, HasMin: true}), required("reservation", nullable(reservation)),
			required("bound_session", nullable(sessionIDShape)), required("conversation_ref", nullable(conv)))},
		{Name: "membership/sessions", Kind: storage.Record, Shape: record(
			required("agent", agent), required("conversation_ref", conv), required("project", slugShape), required("role", slugShape),
			required("state", strEnum("idle", "working", "gone", "left", "retired")), required("presence", presenceShape),
			required("restriction", strEnum("none")), required("lease_deadline", ts), required("retire_deadline", nullable(ts)),
			required("incarnation", positive), required("seat", nullable(slugShape)),
			contract.Member{Name: "wake", Shape: object(required("conduct", wakeConduct), required("wake", wakeMode), required("wake_group_progress", wakeGroupProgress))})},
		{Name: "membership/session_by_conversation", Kind: storage.Index, Shape: versioned(required("target", sessionIDShape))},
		{Name: "membership/deadlines", Kind: storage.Index, Shape: versioned()},
	}
}

var offerShape = versioned(
	required("selection", &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^[A-Za-z0-9_-]+$`), HasMaxLen: true, MaxLen: 128}),
	required("project", slugShape),
	required("role", slugShape),
)

var cancelShape = versioned(required("intent", intentIDShape))

var programStatusShape = object(required("program", pattern(`^[a-z0-9][a-z0-9-]{0,63}$`)))
