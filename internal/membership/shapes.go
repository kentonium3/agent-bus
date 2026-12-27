package membership

import (
	"regexp"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var (
	workspaceReferenceShape   = contract.PatternedString(`^[A-Za-z0-9_-]{1,64}$`)
	acknowledgementScopeShape = contract.PatternedString(`^(project|program:[a-z0-9][a-z0-9-]{0,63})$`)
)

var joinShape = func() *contract.Shape {
	shape := versioned(
		contract.RequiredMember("conversation_ref", contract.PatternedString(`^[A-Za-z0-9._:-]{1,128}$`)),
		contract.Member{Name: "bearer_sha256", Shape: shaShape},
		contract.Member{Name: "project", Shape: slugShape},
		contract.Member{Name: "role", Shape: slugShape},
		contract.Member{Name: "launch_id", Shape: contract.PatternedString(`^l-[0-9a-z]{26}$`)},
		contract.Member{Name: "launch_proof", Shape: contract.PatternedString(`^[A-Za-z0-9_-]{43}$`)},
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
	contract.RequiredMember("digest", shaShape),
	contract.Member{Name: "scope", Shape: acknowledgementScopeShape},
)

func membershipFamilies() []storage.Family {
	text := &contract.Shape{Kind: contract.String}
	ts := contract.PatternedString(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	positive := &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}
	conv := contract.PatternedString(`^[A-Za-z0-9._:-]{1,128}$`)
	agent := contract.PatternedString(`^a-[0-9a-z]{26}$`)
	bearer := contract.PatternedString(`^c-[0-9a-z]{26}$`)
	launch := contract.PatternedString(`^l-[0-9a-z]{26}$`)
	approval := contract.PatternedString(`^p-[0-9a-z]{26}$`)
	provider := strEnum("claude_code", "codex")
	choice := object(contract.RequiredMember("number", positive),
		contract.RequiredMember("label", &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 200}),
		contract.RequiredMember("command", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 400}),
		contract.RequiredMember("approver", strEnum("agent", "operator")))
	reservation := object(contract.RequiredMember("launch_id", launch), contract.RequiredMember("conversation_ref", conv), contract.RequiredMember("launcher", bearer),
		contract.RequiredMember("launch_proof_sha256", shaShape), contract.RequiredMember("mode", strEnum("new", "resume")), contract.RequiredMember("reserved_at", ts),
		contract.RequiredMember("join_deadline", ts), contract.RequiredMember("dispatch", strEnum("outstanding", "completed", "abandoned", "unknown")),
		contract.RequiredMember("process", strEnum("alive", "absent", "unknown")),
		contract.Member{Name: "readiness_challenge", Shape: contract.PatternedString(`^[A-Za-z0-9_-]{43}$`)},
		contract.Member{Name: "hosted_create_claim", Shape: shaShape}, contract.Member{Name: "predecessor_launch_id", Shape: launch})
	offer := object(contract.RequiredMember("by", contract.PatternedString(`^(operator|s-[0-9a-z]{26})$`)),
		contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape))
	workspace := object(contract.RequiredMember("reference", workspaceReferenceShape), contract.RequiredMember("mapping_id", nullable(approval)))
	// common.schema.json native_abs_path: POSIX, drive-letter or UNC.
	nativePath := &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 4096,
		Pattern: regexp.MustCompile(`^(/|[A-Za-z]:[\\/]|\\\\[^\\/\r\n\x{2028}\x{2029}]+[\\/])[^\r\n\x{2028}\x{2029}]*$`)}
	return []storage.Family{
		{Name: "membership/agents", Kind: storage.Record, Shape: storage.RecordShape(nil,
			contract.RequiredMember("machine", slugShape), contract.RequiredMember("provider", provider), contract.RequiredMember("model", text),
			contract.RequiredMember("capabilities_declared", &contract.Shape{Kind: contract.Array, Items: slugShape}), contract.RequiredMember("base", bearer))},
		{Name: "membership/join_intents", Kind: storage.Record, Shape: storage.RecordShape(nil,
			contract.RequiredMember("state", strEnum("available", "offered", "choosing_workspace", "awaiting_approval", "awaiting_acknowledgement", "joined", "cancelled", "expired", "superseded")),
			contract.RequiredMember("principal", object(contract.RequiredMember("agent", agent), contract.RequiredMember("base", bearer))), contract.RequiredMember("conversation_ref", conv),
			contract.RequiredMember("hat", slugShape), contract.RequiredMember("origin", contract.PatternedString(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)),
			contract.RequiredMember("scope", nullable(object(contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape)))),
			contract.RequiredMember("presented_digest", nullable(shaShape)), contract.RequiredMember("approval", nullable(approval)),
			contract.RequiredMember("choices", &contract.Shape{Kind: contract.Array, Items: choice}), contract.RequiredMember("deadline", ts),
			contract.RequiredMember("launch_id", nullable(launch)), contract.RequiredMember("bearer_sha256", shaShape), contract.RequiredMember("session", nullable(sessionIDShape)),
			contract.Member{Name: "offer", Shape: nullable(offer)}, contract.Member{Name: "workspace", Shape: nullable(workspace)})},
		{Name: "membership/acknowledgements", Kind: storage.Record, Shape: storage.RecordShape(nil,
			contract.RequiredMember("session", sessionIDShape), contract.RequiredMember("scope", acknowledgementScopeShape), contract.RequiredMember("digest", shaShape),
			contract.RequiredMember("state", strEnum("current", "stale")), contract.RequiredMember("acknowledged_at", ts),
			contract.Member{Name: "notified_digest", Shape: shaShape})},
		{Name: "membership/seats", Kind: storage.Record, Shape: seatEntryChecked(storage.RecordShape(nil,
			contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape), contract.RequiredMember("machine", slugShape),
			contract.RequiredMember("backend", strEnum("terminal", "hosted", "attended")), contract.RequiredMember("provider", provider),
			contract.RequiredMember("workspace", nullable(nativePath)),
			contract.RequiredMember("state", strEnum("vacant", "starting", "ready", "paused", "uncertain", "retired")), contract.RequiredMember("hold", boolShape),
			contract.RequiredMember("hold_epoch", &contract.Shape{Kind: contract.Integer, HasMin: true}), contract.RequiredMember("reservation", nullable(reservation)),
			contract.RequiredMember("bound_session", nullable(sessionIDShape)), contract.RequiredMember("conversation_ref", nullable(conv)),
			// Store format 6 (D110): every seat carries these three.
			contract.RequiredMember("autostart", boolShape),
			contract.RequiredMember("role_approval", nullable(object(contract.RequiredMember("by", bearer), contract.RequiredMember("at", ts)))),
			contract.RequiredMember("operator_profile", nullable(object(contract.RequiredMember("config_home", nativePath), contract.RequiredMember("state_home", nativePath))))))},
		{Name: "membership/sessions", Kind: storage.Record, Shape: storage.RecordShape(nil,
			contract.RequiredMember("agent", agent), contract.RequiredMember("conversation_ref", conv), contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape),
			contract.RequiredMember("state", strEnum("idle", "working", "away", "gone", "left", "retired")), contract.RequiredMember("presence", presenceShape),
			contract.RequiredMember("restriction", strEnum("none")), contract.RequiredMember("lease_deadline", ts), contract.RequiredMember("retire_deadline", nullable(ts)),
			contract.RequiredMember("incarnation", positive), contract.RequiredMember("seat", nullable(slugShape)),
			contract.Member{Name: "wake", Shape: object(contract.RequiredMember("conduct", wakeConduct), contract.RequiredMember("wake", wakeMode), contract.RequiredMember("wake_group_progress", wakeGroupProgress))},
			// Store format 5 (D109): away_episode is never null; retirement is set exactly while retired.
			contract.RequiredMember("away_since", nullable(ts)), contract.RequiredMember("away_episode", &contract.Shape{Kind: contract.Integer, HasMin: true}),
			contract.RequiredMember("retirement", nullable(object(contract.RequiredMember("cause", strEnum("rule", "deliberate")), contract.RequiredMember("at", ts)))),
			contract.RequiredMember("returned_at", nullable(ts)))},
		{Name: "membership/session_by_conversation", Kind: storage.Index, Shape: versioned(contract.RequiredMember("target", sessionIDShape))},
		{Name: "membership/deadlines", Kind: storage.Index, Shape: versioned()},
		// Store format 9 (D135): the highest number given for a project and role,
		// and the seats a join created. Both are additive: a store holds them from
		// the first numbered seat on.
		{Name: "membership/seat_numbers", Kind: storage.Record, Additive: true, Shape: storage.RecordShape(nil,
			contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape), contract.RequiredMember("highest", positive))},
		{Name: "membership/join_seats", Kind: storage.Index, Additive: true, Shape: versioned()},
	}
}

// seatEntryChecked adds the stored seat schema's conditional branches: only a
// terminal seat autostarts, and only an attended seat has a non-POSIX workspace.
func seatEntryChecked(shape *contract.Shape) *contract.Shape {
	shape.Check = func(o *contract.Object) *contract.Refusal {
		backend, _ := o.Get("backend")
		autostart, _ := o.Get("autostart")
		workspace, _ := o.Get("workspace")
		if path, _ := workspace.(string); autostart == true && backend != "terminal" || backend != "attended" && path != "" && path[0] != '/' {
			return contract.Refuse(contract.CodeRequestInvalid)
		}
		return nil
	}
	return shape
}

var offerShape = versioned(
	contract.RequiredMember("selection", &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^[A-Za-z0-9_-]+$`), HasMaxLen: true, MaxLen: 128}),
	contract.RequiredMember("project", slugShape),
	contract.RequiredMember("role", slugShape),
)

var cancelShape = versioned(contract.RequiredMember("intent", intentIDShape))

var programStatusShape = object(contract.RequiredMember("program", contract.PatternedString(`^[a-z0-9][a-z0-9-]{0,63}$`)))
