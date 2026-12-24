package migrate

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Format 1 is pinned to the store-slice1.db producer, commit 860db905.
// Formats 2 and 3 replace only the definitions they change.
// All use the shared storage/keylayout codecs for the family names here.
var (
	format1     = format1Families()
	format2     = widen(format1, format2Changes, format2Additions...)
	format3Base = widen(format2, format3Changes)
	// Format 3 was widened in place with the optional lifecycle members.
	format3 = widen(format3Base, lifecycleChanges(format3Base))
	// Format 4 changes the meaning of project acknowledgements (step4.go), not
	// any stored shape. Strict migration reopen must match the live reader, so
	// it also checks the additive capacity family that a format-3 store may hold.
	format4 = widen(format3, nil, slices.Concat([]storage.Family{{Name: "messaging/capacity", Additive: true, Kind: storage.Record,
		Shape: storage.RecordShape(pattern(`^cp-[0-9a-z]{26}$`), req("project", slug), req("role", slug), req("proposer", session),
			req("proposed_capacity", &contract.Shape{Kind: contract.Integer, HasMin: true, HasMax: true, Max: 64}),
			req("reason", boundedText(1, 2000)), req("at", timestamp))}},
		commitmentFamilies(), waitFamilies())...)
	// Format 5 adds the away state (step5.go): the session's state and four
	// members, the session_away alert and its embedded event, and the away
	// commitment pause. A later format widens format5 in the same way.
	format5 = widen(format4, format5Changes(format4))
	// Format 6 (step6.go, D110) adds the attended backend, three seat members, optional
	// policy repos and the seat grant basis. A later format widens format6 in the same way.
	format6 = widen(format5, format6Changes(format5))
	// Format 7 (step7.go, D112) takes the admin settings out of policies, roles
	// and programs. A later format changes format7 in the same way.
	format7 = widen(format6, format7Changes(format6))
	// Format 8 (step8.go, D122) adds the seat's optional pending_adoption. A
	// later format widens format8 in the same way.
	format8        = widen(format7, format8Changes(format7))
	frozenFamilies = [...][]storage.Family{nil, format1, format2, format3, format4, format5, format6, format7, format8}
)

func familyShape(families []storage.Family, name string) *contract.Shape {
	for _, family := range families {
		if family.Name == name {
			return family.Shape
		}
	}
	panic("missing frozen family " + name)
}

func memberShape(shape *contract.Shape, name string) *contract.Shape {
	for _, m := range shape.Members {
		if m.Name == name {
			return m.Shape
		}
	}
	panic("missing frozen member " + name)
}

func widen(source []storage.Family, changes map[string]*contract.Shape, additions ...storage.Family) []storage.Family {
	result := slices.Concat(source, additions)
	for i, family := range result {
		if shape := changes[family.Name]; shape != nil {
			result[i].Shape = shape
		}
	}
	return result
}

var (
	record                                          = storage.MigrationRecordShape
	invalid                                         = contract.Refuse(contract.CodeRecordCorrupt)
	text                                            = &contract.Shape{Kind: contract.String}
	boolean                                         = &contract.Shape{Kind: contract.Boolean}
	integer                                         = &contract.Shape{Kind: contract.Integer}
	positive                                        = number(1, 0)
	nonnegative                                     = number(0, 0)
	timestamp                                       = pattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	slug                                            = pattern(`^[a-z][a-z0-9-]{0,47}$`)
	hash                                            = pattern(`^[0-9a-f]{64}$`)
	origin                                          = pattern(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)
	program                                         = pattern(`^[a-z0-9][a-z0-9-]{0,63}$`)
	workspaceRef                                    = pattern(`^[A-Za-z0-9_-]{1,64}$`)
	conversation                                    = pattern(`^[A-Za-z0-9._:-]{1,128}$`)
	agentID, credential, session, message, delivery = id("a"), id("c"), id("s"), id("m"), id("d")
	launch, approval                                = id("l"), id("p")
	grant                                           = enum("send", "respond", "assign", "roster", "remove", "work", "observe", "wake", "reconcile")
	directives                                      = array(boundedText(1, 65536))
	role                                            = object(req("role", slug), req("limit", number(1, 64)), req("capacity", number(0, 64)),
		req("needs_approval", boolean), req("instructions", boundedText(1, 32768)),
		req("grants", &contract.Shape{Kind: contract.Array, Items: grant, Unique: true}))
	longTimer, shortTimer = number(1, 31536000), number(1, 3600)
	expiry                = object(req("session_lease_seconds", longTimer), req("heartbeat_seconds", shortTimer), req("retirement_seconds", longTimer),
		req("observation_interval_seconds", shortTimer), req("handover_lease_seconds", longTimer), req("join_intent_seconds", longTimer),
		req("launch_join_seconds", longTimer), req("stall_not_begun_seconds", longTimer))
	provider    = enum("claude_code", "codex")
	reservation = object(req("launch_id", launch), req("conversation_ref", conversation), req("launcher", credential),
		req("launch_proof_sha256", hash), req("mode", enum("new", "resume")), req("reserved_at", timestamp), req("join_deadline", timestamp),
		req("dispatch", enum("outstanding", "completed", "abandoned", "unknown")), req("process", enum("alive", "absent", "unknown")))
	intentStates = []string{"available", "awaiting_approval", "awaiting_acknowledgement", "joined", "cancelled", "expired", "superseded"}
	choice       = object(req("number", positive), req("label", boundedText(0, 200)), req("command", nullable(boundedText(0, 400))),
		req("approver", enum("agent", "operator")))
	approval1 = record(req("kind", enum("intent")), req("bound_to", id("j")), req("approved_by", credential),
		req("approved_at", timestamp), req("state", enum("approved", "consumed")))
	export1 = versioned(req("source", object(req("name", pattern(`^[a-z][a-z0-9-]{0,63}$`)), req("revision", pattern(`^[A-Za-z0-9._-]{1,64}$`)))),
		req("project", slug), req("roles", &contract.Shape{Kind: contract.Array, Items: role, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 16}), req("expiry", expiry))
	policy1 = record(req("project", slug), req("project_digest", hash),
		req("roles", array(object(req("role", slug), req("digest", hash)))), req("policy", export1))
	credential1 = record(req("kind", enum("base", "session", "operator")), req("subject", text), req("hash", hash), req("capabilities", array(text)),
		req("audience", object(req("origin", origin), req("hat", slug))), req("issued_at", timestamp),
		req("expires_at", nullable(timestamp)), req("revoked_at", nullable(timestamp)))
	key2 = record(req("hash", hash), req("status", enum("active", "revoked")), req("expires_at", timestamp),
		req("max_registrations", integer), req("uses", nonnegative))
	ack1    = record(req("session", session), req("scope", enum("project")), req("digest", hash), req("state", enum("current", "stale")), req("acknowledged_at", timestamp))
	ack2    = change(ack1, req("scope", pattern(`^(project|program:[a-z0-9][a-z0-9-]{0,63})$`)))
	intent1 = record(req("state", enum(intentStates...)), req("principal", object(req("agent", agentID), req("base", credential))),
		req("conversation_ref", conversation), req("hat", slug), req("origin", origin), req("scope", nullable(object(req("project", slug), req("role", slug)))),
		req("presented_digest", nullable(hash)), req("approval", nullable(approval)), req("choices", array(choice)),
		req("deadline", timestamp), req("launch_id", nullable(launch)), req("bearer_sha256", hash), req("session", nullable(session)))
	credential2    = change(credential1, opt("renewed_at", nullable(timestamp)))
	epoch          = req("epoch", number(1, storage.MaxIdentityEpoch))
	format2Changes = map[string]*contract.Shape{
		"identity/credentials":        credential2,
		"governance/policies":         change(policy1, req("policy", format2Export())),
		"governance/approvals":        format2Approval(),
		"membership/acknowledgements": ack2,
		"membership/join_intents": change(intent1, req("state", enum(append(slices.Clone(intentStates), "offered", "choosing_workspace")...)),
			opt("offer", nullable(object(req("by", pattern(`^(operator|s-[0-9a-z]{26})$`)), req("project", slug), req("role", slug)))),
			opt("workspace", nullable(object(req("reference", workspaceRef), req("mapping_id", nullable(approval)))))),
	}
	program2 = change(record(req("projects", &contract.Shape{Kind: contract.Array, Items: slug, HasMinLen: true, MinLen: 1, Unique: true}),
		req("directives", directives), req("digest", hash)), req("id", program))
	format2Additions = []storage.Family{
		indexFamily("identity/lockouts", req("failures", number(1, 5)), req("window_start", timestamp), req("until", nullable(timestamp))),
		{Name: "governance/programs", Shape: program2},
	}
	session1 = record(req("agent", agentID), req("conversation_ref", conversation), req("project", slug), req("role", slug),
		req("state", enum("idle", "working", "gone", "left", "retired")), req("presence", enum("idle", "working")), req("restriction", enum("none")),
		req("lease_deadline", timestamp), req("retire_deadline", nullable(timestamp)), req("incarnation", positive), req("seat", nullable(slug)))
	format3Changes = map[string]*contract.Shape{
		"identity/credentials":       change(credential2, epoch),
		"identity/registration_keys": change(key2, epoch),
		"governance/programs": change(program2, opt("role_filter", array(object(req("project", slug),
			req("roles", &contract.Shape{Kind: contract.Array, Items: slug, HasMinLen: true, MinLen: 1, Unique: true})))),
			opt("floors", object(opt("commitment_unresponsive_windows", number(1, 100)), opt("lead_absent_seconds", longTimer)))),
		"membership/acknowledgements": change(ack2, opt("notified_digest", hash)),
		"membership/seats": change(format1Seat, req("reservation", nullable(change(reservation,
			opt("readiness_challenge", pattern(`^[A-Za-z0-9_-]{43}$`)),
			opt("hosted_create_claim", hash), opt("predecessor_launch_id", launch))))),
		"membership/sessions": change(session1, opt("wake", object(req("conduct", enum("silent", "headlines", "commentary")),
			req("wake", enum("on", "off")), req("wake_group_progress", boolean)))),
		"messaging/messages": change(message1,
			req("conversation", pattern(`^([a-z][a-z0-9-]{0,47}|program:[a-z0-9][a-z0-9-]{0,63})$`)),
			req("to", array(pattern(`^(s-[0-9a-z]{26}|[a-z][a-z0-9-]{0,47}:[a-z][a-z0-9-]{0,47}|program:[a-z0-9][a-z0-9-]{0,63})$`)))),
		"messaging/deliveries": change(delivery1, opt("pending_since", timestamp)),
	}
)

var message1 = record(req("sequence", positive), req("conversation", slug),
	req("kind", enum("request", "question", "progress", "blocker", "reply", "note", "proposal", "decision", "alert", "instruction_changed")),
	req("sender", senderShape()), req("to", array(pattern(`^(s-[0-9a-z]{26}|role:[a-z][a-z0-9-]{0,47})$`))), req("recipients", array(session)),
	req("subject", nullable(boundedText(1, 200))), req("body", boundedText(1, 65536)), req("reply_to", nullable(message)),
	req("outcome", nullable(enum("completed", "failed", "cancelled"))), req("work_ref", nullable(text)), req("alert", nullable(alertShape())),
	req("intent_sha256", nullable(hash)))

var delivery1 = record(req("message", object(req("id", message), req("sequence", positive))), req("recipient", session),
	req("consumption", enum("pending", "leased", "stalled", "acknowledged", "withdrawn")),
	req("handover", enum("not_handed", "handing", "handed", "handover_uncertain")), req("effect_key", hash),
	req("claim", nullable(object(req("holder", session), req("claim_epoch", nonnegative)))), req("claim_epoch", nonnegative),
	req("handover_lease", nullable(object(req("holder", session), req("handover_epoch", nonnegative), req("deadline", timestamp)))),
	req("handover_epoch", nonnegative), req("evidence", array(evidenceShape())), req("external_effect", nullable(enum("unknown"))))

var format1Seat = record(req("project", slug), req("role", slug), req("machine", slug), req("backend", enum("terminal", "hosted")),
	req("provider", provider), req("workspace", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 4096, Pattern: regexp.MustCompile(`^/[^\r\n\x{2028}\x{2029}]*$`)}),
	req("state", enum("vacant", "starting", "ready", "paused", "uncertain", "retired")), req("hold", boolean), req("hold_epoch", nonnegative),
	req("reservation", nullable(reservation)), req("bound_session", nullable(session)), req("conversation_ref", nullable(conversation)))

func format1Families() []storage.Family {
	return []storage.Family{
		{Name: "identity/credentials", Shape: credential1},
		indexFamily("identity/credential_by_hash", req("target", pattern(`^c-`))),
		{Name: "identity/registration_keys", Shape: key2},
		recordFamily("governance/projects", req("enabled", boolean)),
		recordFamily("governance/roles", req("project", slug), req("role", role)),
		{Name: "governance/policies", Shape: policy1},
		indexFamily("governance/policy_current", req("target", positive)),
		{Name: "governance/approvals", Shape: approval1},
		recordFamily("membership/agents", req("machine", slug), req("provider", provider), req("model", text),
			req("capabilities_declared", array(slug)), req("base", credential)),
		{Name: "membership/join_intents", Shape: intent1},
		{Name: "membership/acknowledgements", Shape: ack1},
		{Name: "membership/seats", Kind: storage.Record, Shape: format1Seat},
		{Name: "membership/sessions", Shape: session1},
		indexFamily("membership/session_by_conversation", req("target", session)),
		indexFamily("membership/deadlines"),
		{Name: "messaging/messages", Kind: storage.Record, Shape: message1},
		indexFamily("messaging/message_ids", req("target", positive)),
		{Name: "messaging/deliveries", Kind: storage.Record, Shape: delivery1},
		indexFamily("messaging/inbox"),
		recordFamily("messaging/cursors", req("sequence", nonnegative)),
		recordFamily("messaging/obligations", req("request", message), req("assignee", session), req("requester", session),
			req("state", enum("open", "completed", "failed", "cancelled")), req("delivery", delivery), req("cancel_requested", boolean), req("reply", nullable(message))),
		indexFamily("messaging/deadlines"),
		recordFamily("manager/alerts", req("rule", alertRules()), req("subject", delivery), req("episode", positive), req("raised_at", timestamp), req("message", nullable(message))),
		{Name: "status/observations", Shape: observationsShape()},
		recordFamily("status/counters", req("value", nonnegative)),
	}
}

func format2Export() *contract.Shape {
	shape := change(export1,
		opt("exceptions", array(object(req("scope", pattern(`^(project|role:[a-z][a-z0-9-]{0,47}|base:c-[0-9a-z]{26})$`)),
			req("name", slug), req("rule", object(req("grant", grant), req("effect", enum("allow", "deny")))), req("valid_until", timestamp)))),
		opt("programs", array(object(req("program", program), req("directives", directives)))))
	shape.Members = slices.Insert(shape.Members, 0, req("schema_version", integer))
	shape.Version = false
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		if version, _ := obj.Get("schema_version"); version == json.Number("1") && !obj.Has("exceptions") && !obj.Has("programs") || version == json.Number("2") {
			return nil
		}
		return invalid
	}
	return shape
}

// Formats 2 and 3 both include S2's scoped intent approvals.
func format2Approval() *contract.Shape {
	shape := change(approval1, req("kind", enum("intent", "workspace_mapping")), req("approved_by", pattern(`^(c-[0-9a-z]{26}|first_use)$`)),
		opt("base", credential), opt("project", slug), opt("role", slug), opt("workspace_ref", workspaceRef))
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		kind, _ := obj.Get("kind")
		state, _ := obj.Get("state")
		switch kind {
		case "intent":
			if !obj.Has("base") && !obj.Has("workspace_ref") && obj.Has("project") == obj.Has("role") {
				return nil
			}
		case "workspace_mapping":
			if obj.Has("base") && obj.Has("project") && obj.Has("workspace_ref") && !obj.Has("role") && state == "approved" {
				return nil
			}
		}
		return invalid
	}
	return shape
}

func senderShape() *contract.Shape {
	shape := object(req("kind", enum("session", "system")), opt("agent", agentID), opt("session", session), opt("role", slug),
		opt("component", enum("manager", "governance")))
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		kind, _ := obj.Get("kind")
		if kind == "session" && obj.Has("agent") && obj.Has("session") && obj.Has("role") && !obj.Has("component") ||
			kind == "system" && obj.Has("component") && !obj.Has("agent") && !obj.Has("session") && !obj.Has("role") {
			return nil
		}
		return invalid
	}
	return shape
}

func alertRules() *contract.Shape { return enum("not_begun", "delivery_stalled", "handover_uncertain") }

func alertShape() *contract.Shape {
	return object(req("rule", alertRules()), req("delivery", delivery), req("request", nullable(message)), req("episode", positive))
}

func evidenceShape() *contract.Shape {
	return object(req("kind", enum("provider_received", "provider_rejected", "provider_idempotent", "holder_no_effect",
		"destination_absent", "destination_idempotent", "recovered_result")),
		opt("effect_key", hash), opt("note", boundedText(0, 2000)), opt("reference", boundedText(1, 200)))
}

func observationsShape() *contract.Shape {
	wake := func(subject, value *contract.Shape) *contract.Shape {
		return record(req("source", session), req("subject", subject), req("observation_id", id("o")), req("observed_at", timestamp),
			req("received_at", timestamp), req("interval_seconds", positive), req("value", value), req("content_sha256", hash))
	}
	shapes := map[string]*contract.Shape{
		"wake_readiness":    wake(enum("wake_readiness"), enum("ready", "not_ready")),
		"wake_notification": wake(enum("wake_notification"), enum("notified")),
		"seat_report": record(req("source", pattern(`^seat:[a-z][a-z0-9-]{0,47}$`)), req("subject", enum("seat_report")),
			req("received_at", timestamp), req("content_sha256", hash),
			req("value", object(req("launch_id", launch), req("hold_epoch", nonnegative), req("applied", boolean),
				req("dispatch", nullable(enum("outstanding", "completed", "abandoned"))), req("process", nullable(enum("alive", "absent", "unknown")))))),
	}
	return &contract.Shape{Kind: contract.ObjectKind, Open: true, Version: true, Check: func(obj *contract.Object) *contract.Refusal {
		subject, _ := obj.Get("subject")
		name, _ := subject.(string)
		shape := shapes[name]
		if shape == nil {
			return invalid
		}
		raw, err := contract.Canonical(obj)
		if err != nil {
			return invalid
		}
		_, refusal := contract.Decode(raw, shape)
		return refusal
	}}
}

func req(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape, Required: true}
}
func opt(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape}
}
func pattern(expr string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(expr)}
}
func id(prefix string) *contract.Shape { return pattern("^" + prefix + "-[0-9a-z]{26}$") }
func enum(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}
func number(min, max int64) *contract.Shape {
	return &contract.Shape{Kind: contract.Integer, HasMin: true, Min: min, HasMax: max != 0, Max: max}
}
func boundedText(min, max int64) *contract.Shape {
	return &contract.Shape{Kind: contract.String, HasMinLen: min > 0, MinLen: min, HasMaxLen: true, MaxLen: max}
}
func array(items *contract.Shape) *contract.Shape {
	return &contract.Shape{Kind: contract.Array, Items: items}
}
func nullable(shape *contract.Shape) *contract.Shape {
	copy := *shape
	copy.Nullable = true
	return &copy
}
func object(fields ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Members: fields}
}
func versioned(fields ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: fields}
}
func recordFamily(name string, fields ...contract.Member) storage.Family {
	return storage.Family{Name: name, Kind: storage.Record, Shape: record(fields...)}
}
func indexFamily(name string, fields ...contract.Member) storage.Family {
	return storage.Family{Name: name, Kind: storage.Index, Shape: versioned(fields...)}
}

func change(source *contract.Shape, fields ...contract.Member) *contract.Shape {
	shape := *source
	shape.Members = slices.Clone(source.Members)
	for _, field := range fields {
		i := slices.IndexFunc(shape.Members, func(member contract.Member) bool { return member.Name == field.Name })
		if i >= 0 {
			shape.Members[i] = field
		} else {
			shape.Members = append(shape.Members, field)
		}
	}
	return &shape
}

// without copies source and leaves the named members out.
func without(source *contract.Shape, names ...string) *contract.Shape {
	shape := *source
	shape.Members = slices.DeleteFunc(slices.Clone(source.Members), func(m contract.Member) bool { return slices.Contains(names, m.Name) })
	return &shape
}

// Derive additions from the current source shapes, preserving concurrent format-3 widening.
func lifecycleChanges(source []storage.Family) map[string]*contract.Shape {
	shapes := make(map[string]*contract.Shape, len(source))
	for _, f := range source {
		shapes[f.Name] = f.Shape
	}
	member := memberShape
	rules := enum("not_begun", "delivery_stalled", "handover_uncertain", "inactive", "assignee_gone")
	msg := shapes["messaging/messages"]
	relation := object(opt("request", message), opt("commitment", id("cm")))
	relation.Check = func(o *contract.Object) *contract.Refusal {
		if o.Has("request") == o.Has("commitment") {
			return invalid
		}
		return nil
	}
	policy := shapes["governance/policies"]
	export := member(policy, "policy")
	return map[string]*contract.Shape{
		"messaging/obligations": change(shapes["messaging/obligations"], opt("cancel_requested_by", session), opt("cancel_requested_at", timestamp), opt("cancel_reason", boundedText(1, 2000))),
		"messaging/deliveries":  change(shapes["messaging/deliveries"], opt("last_activity_at", timestamp), opt("episode_seq", positive), opt("last_defer", object(req("at", timestamp), req("by", session))), opt("stall", object(req("rule", enum("not_begun", "inactive", "delivery_stalled", "assignee_gone")), req("since", timestamp)))),
		"messaging/messages": change(msg, opt("relates_to", relation), req("alert", nullable(change(member(msg, "alert"),
			req("rule", enum(append(slices.Clone(rules.Enum), "commitment_quiet", "commitment_unresponsive", "commitment_abandoned", "lead_absent")...)),
			opt("delivery", delivery), opt("commitment", id("cm")), opt("project", slug), opt("owner_unreachable", boolean),
			// D108 (declared-waits WP03): optional, so earlier format-3 and format-4 alerts stay valid.
			opt("recipient_role", enum("owner", "lead")), opt("command", boundedText(1, 300)), opt("cause", enum("no_progress", "away_limit")))))),
		"manager/alerts": change(shapes["manager/alerts"], req("rule", rules)),
		"governance/policies": change(policy, req("policy", change(export, req("expiry", change(member(export, "expiry"), opt("stall_inactive_seconds", longTimer),
			opt("commitment_window_seconds", longTimer), opt("commitment_unresponsive_windows", number(1, 100)), opt("commitment_abandoned_seconds", longTimer),
			opt("commitment_away_limit_seconds", longTimer), opt("lead_absent_seconds", longTimer)))))),
	}
}

// format5Changes derives the format-5 shapes from the format-4 ones (D109).
func format5Changes(source []storage.Family) map[string]*contract.Shape {
	sessions, alerts := familyShape(source, "membership/sessions"), familyShape(source, "manager/alerts")
	commitments, messages := familyShape(source, "manager/commitments"), familyShape(source, "messaging/messages")
	// The session_away subject detail, captured at the lapse.
	away := object(req("project", slug), req("role", slug), req("seat", nullable(slug)), req("since", timestamp), req("held_until", timestamp))
	rule := func(shape *contract.Shape) contract.Member {
		return req("rule", enum(append(slices.Clone(memberShape(shape, "rule").Enum), "session_away")...))
	}
	alert := change(alerts, rule(alerts), req("subject", pattern(`^[ds]-[0-9a-z]{26}$`)), opt("away", away))
	// A session_away record names the session and carries away; every other rule names a delivery.
	alert.Check = func(o *contract.Object) *contract.Refusal {
		rule, _ := o.Get("rule")
		subject, _ := o.Get("subject")
		id, _ := subject.(string)
		if sessionAway := rule == "session_away"; o.Has("away") != sessionAway || strings.HasPrefix(id, "s-") != sessionAway {
			return invalid
		}
		return nil
	}
	event := memberShape(messages, "alert")
	event = change(event, rule(event), opt("session", session), opt("away", away))
	// The session_away branch of events/alert.schema.json: session and away with
	// a null request and no other subject; no other rule carries either.
	event.Check = func(o *contract.Object) *contract.Refusal {
		rule, _ := o.Get("rule")
		request, _ := o.Get("request")
		other := o.Has("delivery") || o.Has("commitment") || o.Has("project") || o.Has("owner_unreachable")
		if rule == "session_away" && o.Has("session") && o.Has("away") && request == nil && !other ||
			rule != "session_away" && !o.Has("session") && !o.Has("away") {
			return nil
		}
		return invalid
	}
	return map[string]*contract.Shape{
		"membership/sessions": change(sessions, req("state", enum("idle", "working", "away", "gone", "left", "retired")),
			req("away_since", nullable(timestamp)), req("away_episode", nonnegative),
			req("retirement", nullable(object(req("cause", enum("rule", "deliberate")), req("at", timestamp)))),
			req("returned_at", nullable(timestamp))),
		"manager/alerts":      alert,
		"manager/commitments": change(commitments, req("pause", change(memberShape(commitments, "pause"), req("source", enum("operator", "away"))))),
		"messaging/messages":  change(messages, req("alert", event)),
	}
}

// format6Changes derives the format-6 shapes from the format-5 ones (D110, C-1).
// Only membership/seats rows change bytes; the other two only admit new members.
func format6Changes(source []storage.Family) map[string]*contract.Shape {
	seats, policies, approvals := familyShape(source, "membership/seats"), familyShape(source, "governance/policies"), familyShape(source, "governance/approvals")
	nativePath := &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 4096,
		Pattern: regexp.MustCompile(`^(/|[A-Za-z]:[\\/]|\\\\[^\\/\r\n\x{2028}\x{2029}]+[\\/])[^\r\n\x{2028}\x{2029}]*$`)}
	seat := change(seats, req("backend", enum("terminal", "hosted", "attended")), req("workspace", nullable(nativePath)), req("autostart", boolean),
		req("role_approval", nullable(object(req("by", credential), req("at", timestamp)))),
		req("operator_profile", nullable(object(req("config_home", nativePath), req("state_home", nativePath)))))
	// Only a terminal seat autostarts; only an attended seat has a non-POSIX workspace.
	seat.Check = func(o *contract.Object) *contract.Refusal {
		backend, _ := o.Get("backend")
		autostart, _ := o.Get("autostart")
		workspace, _ := o.Get("workspace")
		if path, _ := workspace.(string); autostart == true && backend != "terminal" || backend != "attended" && path != "" && path[0] != '/' {
			return invalid
		}
		return nil
	}
	export := memberShape(policies, "policy")
	repoPath := pattern(`^(?:[A-Za-z0-9_-]|\.+[A-Za-z0-9_-])[A-Za-z0-9._-]*(?:/(?:[A-Za-z0-9_-]|\.+[A-Za-z0-9_-])[A-Za-z0-9._-]*)*$`)
	repos := change(export, opt("repos", &contract.Shape{Kind: contract.Array, Unique: true, Items: object(
		req("repo", pattern(`^[A-Za-z0-9_-][A-Za-z0-9_.-]*/[A-Za-z0-9_-][A-Za-z0-9_.-]*$`)), req("agents_md", repoPath), opt("charter", repoPath))}))
	version := export.Check
	repos.Check = func(o *contract.Object) *contract.Refusal {
		if v, _ := o.Get("schema_version"); v == json.Number("1") && o.Has("repos") {
			return invalid
		}
		return version(o)
	}
	grant := change(approvals, opt("basis", object(req("seat", slug), req("launch_id", launch), req("approved_at", timestamp))))
	scoped := approvals.Check
	// A seat grant is a scoped intent approval by an operator credential.
	grant.Check = func(o *contract.Object) *contract.Refusal {
		kind, _ := o.Get("kind")
		by, _ := o.Get("approved_by")
		if o.Has("basis") && (kind != "intent" || !o.Has("project") || by == "first_use") {
			return invalid
		}
		return scoped(o)
	}
	return map[string]*contract.Shape{"membership/seats": seat, "governance/policies": change(policies, req("policy", repos)), "governance/approvals": grant}
}

// format8Changes derives the format-8 seat from the format-7 one (D122): a seat
// may name the session it adopts at its first launch. The mark holds
// identifiers only, never a credential or its digest.
func format8Changes(source []storage.Family) map[string]*contract.Shape {
	return map[string]*contract.Shape{"membership/seats": change(familyShape(source, "membership/seats"), opt("pending_adoption",
		nullable(object(req("session", session), req("credential", enum("source", "seat")), req("recorded_at", timestamp)))))}
}

// format7Changes derives the format-7 shapes from the format-6 ones (D112). A
// policy is a version-3 export: no timers, and no role limit or capacity. A
// program has no floors. Everything taken out is in the settings file.
func format7Changes(source []storage.Family) map[string]*contract.Shape {
	roles, policies := familyShape(source, "governance/roles"), familyShape(source, "governance/policies")
	rule := without(memberShape(roles, "role"), "limit", "capacity")
	export := without(memberShape(policies, "policy"), "expiry")
	list := *memberShape(export, "roles")
	list.Items = rule
	export = change(export, req("roles", &list))
	export.Check = func(o *contract.Object) *contract.Refusal {
		if version, _ := o.Get("schema_version"); version != json.Number("3") {
			return invalid
		}
		return nil
	}
	return map[string]*contract.Shape{
		"governance/roles":    change(roles, req("role", rule)),
		"governance/policies": change(policies, req("policy", export)),
		"governance/programs": without(familyShape(source, "governance/programs"), "floors"),
	}
}

// commitmentFamilies freezes the three additive manager families of
// agent-bus#114 part 1 (D104) in format 4, so strict reopen checks them.
func commitmentFamilies() []storage.Family {
	one := func(first, second string) func(*contract.Object) *contract.Refusal {
		return func(o *contract.Object) *contract.Refusal {
			if o.Has(first) == o.Has(second) {
				return invalid
			}
			return nil
		}
	}
	statement, msgID, stepID := boundedText(1, 2000), id("m"), id("os")
	by := pattern(`^(?:s-[0-9a-z]{26}|operator)$`)
	owner := object(opt("role", slug), opt("seat", slug))
	owner.Check = one("role", "seat")
	end := nullable(object(req("by", by), req("at", timestamp), opt("evidence_ref", boundedText(1, 200)), opt("reason", statement)))
	end.Check = one("evidence_ref", "reason")
	tracks := &contract.Shape{Kind: contract.Array, Items: boundedText(1, 200), Unique: true, HasMaxLen: true, MaxLen: 32}
	ladder := object(req("stage", enum("none", "quiet", "unresponsive", "abandoned")), req("episode", number(0, 0)),
		req("clock_start", timestamp), req("due_at", nullable(timestamp)), req("entered_at", nullable(timestamp)),
		req("owner_prompt", nullable(msgID)), req("owner_unreachable", boolean),
		req("lead_alert", nullable(object(req("rule", enum("commitment_quiet", "commitment_abandoned")), req("message", nullable(msgID)),
			opt("cause", enum("no_progress", "away_limit"))))),
		req("step", nullable(stepID)))
	return []storage.Family{
		{Name: "manager/commitments", Kind: storage.Record, Additive: true, Shape: storage.RecordShape(id("cm"),
			req("project", slug), req("owner", owner), req("statement", statement), req("tracks", tracks),
			req("created_by", by), req("state", enum("active", "kept", "withdrawn")),
			req("pause", nullable(object(req("source", enum("operator")), req("reason", statement), req("since", timestamp)))),
			req("last_progress_at", nullable(timestamp)), req("ladder", ladder), req("end", end))},
		{Name: "manager/operator_steps", Kind: storage.Record, Additive: true, Shape: storage.RecordShape(id("os"),
			req("project", slug), req("cause", enum("commitment_unresponsive", "lead_absent")),
			req("subject", pattern(`^(?:cm-[0-9a-z]{26}|[a-z][a-z0-9-]{0,47})$`)), req("episode", positive),
			req("lead_message", nullable(msgID)))},
		{Name: "manager/lead_absence", Kind: storage.Record, Additive: true, Shape: storage.RecordShape(slug,
			req("project", slug), req("episode", positive), req("since", timestamp),
			req("outcome", nullable(enum("raised", "ended"))), req("step", nullable(stepID)))},
	}
}

// D108 adds declared waits to format 4 without requiring an empty family on reopen.
func waitFamilies() []storage.Family {
	waitText := boundedText(1, 512)
	byteLimit := func(names ...string) func(*contract.Object) *contract.Refusal {
		return func(o *contract.Object) *contract.Refusal {
			for _, name := range names {
				value, _ := o.Get(name)
				if s, ok := value.(string); ok && len(s) > 512 {
					return invalid
				}
			}
			return nil
		}
	}
	subject := object(opt("commitment", id("cm")), opt("request", message), opt("delivery", delivery))
	subject.Check = func(o *contract.Object) *contract.Refusal {
		if o.Has("commitment") == o.Has("request") || o.Has("request") != o.Has("delivery") {
			return invalid
		}
		return nil
	}
	awaited := object(req("kind", enum("operator", "commitment", "obligation", "external")), req("ref", waitText))
	awaited.Check = byteLimit("ref")
	end := nullable(object(req("at", timestamp), req("by", slug), opt("event_ref", waitText), opt("decision_ref", waitText), opt("reason", waitText)))
	end.Check = byteLimit("event_ref", "decision_ref", "reason")
	shape := storage.RecordShape(id("wt"), req("project", slug), req("subject", subject), req("awaited", awaited), req("reason", waitText),
		req("declared_by", &contract.Shape{}), req("declared_at", timestamp), req("deadline", timestamp), req("renewals", nonnegative),
		req("spell_start", timestamp), req("state", enum("open", "met", "cleared", "expired", "failed")), req("end", end))
	member := object(req("role", slug), opt("seat", slug))
	shape.Check = func(o *contract.Object) *contract.Refusal {
		by, _ := o.Get("declared_by")
		if by != "operator" {
			raw, _ := contract.Canonical(by)
			if _, refusal := contract.Decode(raw, member); refusal != nil {
				return invalid
			}
		}
		return byteLimit("reason")(o)
	}
	return []storage.Family{{Name: "manager/waits", Kind: storage.Record, Additive: true, Shape: shape}}
}
