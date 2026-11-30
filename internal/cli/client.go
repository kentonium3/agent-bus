package cli

import (
	"bytes"
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func NewClient(local *Local, clock platform.Clock) *Client {
	if clock == nil {
		clock = platform.SystemClock{}
	}
	return &Client{local: local, clock: clock}
}

type sessionBindingKey struct{}

type sessionBinding struct {
	entry sessionEntry
	tuple ProvisioningTuple
}

func (c *Client) BindSession(ctx context.Context, conversation, id string) (context.Context, error) {
	st, err := c.local.loadBearers()
	if err != nil {
		return ctx, err
	}
	entry, _ := st.sessionFor(conversation)
	if _, err := checkSessionBinding(ctx, st, conversation); err != nil || id == "" || entry.Session != id {
		return ctx, contract.Refuse(contract.CodeNotMember)
	}
	return context.WithValue(ctx, sessionBindingKey{}, sessionBinding{entry, st.tuple()}), nil
}

func checkSessionBinding(ctx context.Context, st bearerStore, conversation string) (bool, error) {
	binding, bound := ctx.Value(sessionBindingKey{}).(sessionBinding)
	entry, _ := st.sessionFor(conversation)
	if bound && (binding.entry != entry || binding.tuple != st.tuple()) {
		return true, contract.Refuse(contract.CodeNotMember)
	}
	return bound, nil
}

func (c *Client) Call(ctx context.Context, input Request) (Reply, error) {
	cmd, ok := commandFor(input.Operation)
	if !ok || cmd.method == "" {
		return Reply{}, usage(command{})
	}
	if cmd.keyed {
		return c.executeWrite(ctx, writeCommand{Request: input})
	}
	return c.callUnkeyed(ctx, cmd, input, input.Root != "", input.Conversation != "")
}

func (c *Client) callUnkeyed(
	ctx context.Context,
	cmd command,
	input Request,
	useRoot, hasConversation bool,
) (Reply, error) {
	var root *string
	if useRoot {
		root = &input.Root
	}
	if cmd.bearer == sessionOrOperatorBearer {
		cmd.bearer = operatorBearer
		if hasConversation {
			cmd.bearer = sessionBearer
		}
	}
	run, _, err := c.writeTarget(ctx, cmd, root, input.Conversation, nil)
	if err != nil {
		return Reply{}, err
	}
	return c.callWithRotation(ctx, cmd, input, run.dst, &run.session, &run.bearer)
}

func callTarget(ctx context.Context, cmd command, input Request, destination target, bearer string) (Reply, error) {
	path := cmd.route
	query := make(url.Values)
	for key, value := range input.Query {
		query.Add(key, value)
	}
	if len(query) != 0 {
		path += "?" + query.Encode()
	}
	var wait time.Duration
	if cmd.operation == "message.read" {
		seconds, _ := strconv.ParseInt(input.Query["wait_seconds"], 10, 64)
		if seconds > 0 && seconds <= int64((time.Duration(1<<63-1)-destination.timeout)/time.Second) {
			wait = time.Duration(seconds) * time.Second
		}
	}
	raw := send(ctx, destination, request{method: cmd.method, path: path, body: input.Body, bearer: bearer, wait: wait})
	if err := raw.readError(); err != nil {
		return Reply{}, err
	}
	return acceptReply(cmd, raw)
}

func open(members ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Members: members, Open: true}
}

var responseCodes = strings.Fields(
	"ok unchanged usage_invalid request_invalid request_too_large version_unsupported method_not_allowed " +
		"unsupported confirmation_required interrupted credential_missing insecure_endpoint unauthenticated " +
		"session_expired forbidden not_member root_not_found not_found state_conflict retry_key_reused busy " +
		"recipient_unknown role_vacant reply_target_invalid approval_stale prerequisite_missing unsafe_location " +
		"record_corrupt migration_required choice_required outcome_unknown bus_unreachable response_invalid " +
		"redirect_refused response_too_large could_not_check internal_error")
var envelopeText = &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 300}
var envelopeShape = versioned(object(
	required("operation", str), required("status", str),
	required("code", &contract.Shape{Kind: contract.String, Enum: responseCodes}), required("message", envelopeText),
	required("data", nullable(open())),
	required("next_step", nullable(object(required("text", envelopeText), required("command", nullable(envelopeText))))),
	required("warnings", array(object(
		required("code", &contract.Shape{
			Kind: contract.String,
			Enum: []string{
				"kind_synonym",
				"no_eligible_candidate",
				"scope_not_found",
				"seat_state_changed",
				"wake_not_observed",
			},
		}),
		required("message", envelopeText),
	))),
	required("exclusions", &contract.Shape{Kind: contract.Array, HasMaxLen: true}),
	optional("checks", array(object(
		required("name", str),
		required("result", &contract.Shape{
			Kind: contract.String,
			Enum: []string{"true", "false", "could_not_check"},
		}),
		required("code", nullable(str)),
	))),
	optional("scope", object(
		optional("origin", originShape),
		optional("project", slugShape),
		optional("session", sessionID),
		optional("seat", slugShape),
		optional("root_sha256", hexDigest),
	)),
	optional("replayed", boolean), optional("attempt", attemptRef), optional("retry_after_seconds", integer),
))

type decodedReply struct {
	Operation  string          `json:"operation"`
	Status     string          `json:"status"`
	Code       contract.Code   `json:"code"`
	Message    string          `json:"message"`
	Data       json.RawMessage `json:"data"`
	Attempt    json.RawMessage `json:"attempt"`
	Scope      *contract.Scope `json:"scope"`
	Replayed   *bool           `json:"replayed"`
	RetryAfter *int            `json:"retry_after_seconds"`
	Warnings   []struct {
		Code    contract.Code `json:"code"`
		Message string        `json:"message"`
	} `json:"warnings"`
	NextStep *struct {
		Text    string `json:"text"`
		Command string `json:"command"`
	} `json:"next_step"`
}

func (decoded decodedReply) reply(raw []byte) Reply {
	r := Reply{Raw: raw, Operation: decoded.Operation, Status: decoded.Status, Code: decoded.Code,
		Data: decoded.Data, Attempt: decoded.Attempt, Scope: decoded.Scope, Replayed: decoded.Replayed != nil}
	if decoded.RetryAfter != nil {
		r.RetryAfter = *decoded.RetryAfter
	}
	if decoded.NextStep != nil {
		r.Command = decoded.NextStep.Command
	}
	for _, w := range decoded.Warnings {
		r.Warnings = append(r.Warnings, w.Code)
	}
	return r
}

func acceptReply(cmd command, raw transportReply) (Reply, error) {
	failure := contract.Refuse(contract.CodeResponseInvalid)
	if _, invalid := contract.Decode(raw.body, envelopeShape); invalid != nil {
		return Reply{}, failure
	}
	var decoded decodedReply
	if err := jsonv2.Unmarshal(raw.body, &decoded); err != nil || decoded.Operation != cmd.operation ||
		decoded.Replayed != nil && !*decoded.Replayed ||
		decoded.Status != contract.Status(decoded.Code) || decoded.Message != contract.Message(decoded.Code) {
		return Reply{}, failure
	}
	for _, warning := range decoded.Warnings {
		if warning.Message != contract.Message(warning.Code) {
			return Reply{}, failure
		}
	}
	if (decoded.Code == contract.CodeBusy) != (decoded.RetryAfter != nil) ||
		decoded.RetryAfter != nil && *decoded.RetryAfter < 1 {
		return Reply{}, failure
	}
	if decoded.Status == "ok" {
		if decoded.NextStep != nil || raw.status != contract.HTTPStatus(decoded.Code, cmd.okStatus) ||
			!validResult(cmd.operation, decoded.Data) {
			return Reply{}, failure
		}
	} else if decoded.NextStep == nil || decoded.NextStep.Text != contract.NextStepText(decoded.Code) {
		return Reply{}, failure
	}
	return decoded.reply(bytes.TrimRight(raw.body, " \t\r\n")), nil
}

// A result may have distinct wire forms. Each form validates its required
// members recursively and leaves additions available to callers.
func validResult(operation string, data []byte) bool {
	for _, shape := range resultShapes[operation] {
		if _, invalid := contract.Decode(data, shape); invalid == nil {
			return true
		}
	}
	return false
}

var (
	intentViewResult = open(
		required("id", str),
		required("state", str),
		required("scope", nullable(open(required("project", str), required("role", str)))),
		required("deadline", str),
		required("launch_id", nullable(str)),
	)
	sessionViewResult = open(
		required("id", str),
		required("agent", str),
		required("conversation_ref", str),
		required("project", str),
		required("role", str),
		required("state", str),
		required("presence", str),
		required("lease_deadline", str),
		required("retire_deadline", nullable(str)),
		required("incarnation", integer),
		required("seat", nullable(str)),
		required("last_notified_at", nullable(str)),
	)
	roleDigestResult = open(required("role", str), required("digest", str))
	agentViewResult  = open(
		required("id", str),
		required("machine", str),
		required("provider", str),
		required("model", str),
		required("capabilities_declared", array(str)),
		required("registered_at", str),
	)
	effectResult = object(required("kind", str), required("target", str), required("result", str))
	senderResult = senderShape()
	alertResult  = open(
		required("rule", str),
		required("delivery", str),
		required("request", nullable(str)),
		required("episode", integer),
	)
	messageHeaderResult = open(
		required("id", str),
		required("sequence", integer),
		required("conversation", str),
		required("kind", str),
		required("sender", senderResult),
		required("to", array(str)),
		required("reply_to", nullable(str)),
		required("outcome", nullable(str)),
		required("work_ref", nullable(str)),
		required("alert", nullable(alertResult)),
		required("created_at", str),
	)
	deliveryDetailResult = open(
		required("id", str), required("message", str), required("recipient", str),
		required("consumption", str), required("handover", str), required("claim_epoch", integer),
		required("handover_epoch", integer), required("effect_key", str),
		required("external_effect", nullable(str)), required("updated_at", str),
		optional("evidence", array(open(required("kind", str)))),
	)
	deliveryViewResult = open(required("id", str), required("consumption", str), required("handover", str))
	messageViewResult  = open(
		required("id", str),
		required("sequence", integer),
		required("conversation", str),
		required("kind", str),
		required("sender", senderResult),
		required("to", array(str)),
		required("subject", nullable(str)),
		required("body", str),
		required("reply_to", nullable(str)),
		required("outcome", nullable(str)),
		required("work_ref", nullable(str)),
		required("alert", nullable(alertResult)),
		required("created_at", str),
	)
	readinessViewResult = open(
		required("value", str),
		required("observed_at", str),
		required("received_at", str),
		required("fresh", boolean),
	)
	candidateResult = open(
		required("session", str),
		required("agent", agentViewResult),
		required("state", str),
		required("lease_deadline", str),
		required("open_work", integer),
		required("capacity_available", integer),
		required("idle_since", nullable(str)),
		required("readiness", nullable(readinessViewResult)),
		required("seat", nullable(open(required("id", str), required("state", str)))),
	)
	exclusionResult      = open(required("session", str), required("reasons", array(str)))
	availableAgentResult = open(required("agent", agentViewResult), required("waiting_since", str))
	choiceResult         = open(
		required("number", integer),
		required("label", str),
		required("command", nullable(str)),
		required("approver", str),
	)
	roleEntryResult = open(
		required("role", str),
		required("limit", integer),
		required("capacity", integer),
		required("needs_approval", boolean),
		required("instructions", str),
		required("grants", array(str)),
	)
	expiryResult = open(
		required("session_lease_seconds", integer),
		required("heartbeat_seconds", integer),
		required("retirement_seconds", integer),
		required("observation_interval_seconds", integer),
		required("handover_lease_seconds", integer),
		required("join_intent_seconds", integer),
		required("launch_join_seconds", integer),
		required("stall_not_begun_seconds", integer),
	)
	rolePolicyResult = open(
		required("schema_version", integer),
		required("project", str),
		required("role", roleEntryResult),
		required("expiry", expiryResult),
	)
	presentedPolicyResult = open(required("digest", str), required("policy", rolePolicyResult))
	obligationViewResult  = open(
		required("request", str),
		required("assignee", str),
		required("requester", str),
		required("state", str),
		required("reply", nullable(str)),
		required("delivery", deliveryViewResult),
	)
)

func senderShape() *contract.Shape {
	shape := open(required("kind", str), optional("agent", str), optional("session", str),
		optional("role", str), optional("component", str))
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		kind, _ := obj.Get("kind")
		switch kind {
		case "session":
			if obj.Has("agent") && obj.Has("session") && obj.Has("role") {
				return nil
			}
		case "system":
			if obj.Has("component") {
				return nil
			}
		}
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	return shape
}

var resultShapes = map[string][]*contract.Shape{
	"controller.snapshot": {open(
		required("snapshot", str),
		required("manifest", object(
			required("format_version", integer), required("generation", integer),
			required("last_sequence", integer), required("sha256", str),
			required("taken_at", str), required("hat", str), required("origin", str),
		)),
	)},
	"controller.status": {open(
		required("server", object(required("version", str), required("started_at", str), required("ready", boolean))),
		required("store", object(
			required("format", integer), required("binary_format", integer), required("generation", integer),
			required("file_bytes", integer), required("last_reopen_ms", integer),
		)),
		required("migrations", array(object(
			required("sequence", integer), required("from_version", integer), required("to_version", integer),
			required("generation_before", integer), required("generation_after", integer),
			required("started_at", str), required("finished_at", nullable(str)), required("result", str),
		))),
		required("sessions", object(
			required("idle", integer), required("working", integer), required("gone", integer),
			required("left", integer), required("retired", integer),
		)),
		required("components", array(object(
			required("component", str), required("at", nullable(str)), required("interval_ms", integer),
			required("state", str), required("code", nullable(str)),
		))),
		required("counters", open()),
		required("families", array(object(required("name", str), required("owner", str), required("kind", str), required("records", integer), required("read", str)))),
		required("retention", array(object(required("rule", str), required("age_seconds", integer), required("last_run", nullable(str)), required("deleted", integer)))),
		required("stalled_pending", array(object(required("session", str), required("project", str), required("role", str), required("count", integer), required("oldest", str)))),
	)},
	"governance.acknowledge": {
		open(
			required("intent", intentViewResult),
			required("session", sessionViewResult),
			required("acknowledgement", open(required("digest", str), required("state", str), required("acknowledged_at", str))),
		),
	},
	"governance.plan": {
		open(
			required("project", str),
			required("project_digest", str),
			required("roles", array(roleDigestResult)),
			required("expected_revision", integer),
		),
	},
	"governance.publish": {
		open(
			required("project", str),
			required("revision", integer),
			required("project_digest", str),
			required("roles", array(roleDigestResult)),
		),
	},
	"health.live":  {open(required("process", str))},
	"health.ready": {open(required("store", str), required("generation", integer))},
	"identity.issue": {
		open(required("registration", open(
			required("id", str),
			required("max_registrations", integer),
			required("uses", integer),
			required("expires_at", str),
			required("status", str),
		))),
	},
	"identity.register": {
		open(
			required("agent", agentViewResult),
			required("base", open(
				required("id", str),
				required("audience", open(required("origin", str), required("hat", str))),
			)),
		),
	},
	"identity.revoke": {
		open(required("agent", str), required("effects", array(effectResult))),
		open(
			required("registration", open(
				required("id", str),
				required("max_registrations", integer),
				required("uses", integer),
				required("expires_at", str),
				required("status", str),
			)),
			required("effects", array(effectResult)),
		),
	},
	"message.ack": {open(required("effects", array(effectResult)), required("cursor", integer))},
	"message.delivery": {
		open(required("message", messageHeaderResult), required("deliveries", array(deliveryDetailResult))),
	},
	"message.plan": {
		open(required("intent", str), required("kind", str), required("command", str), required("scope_kind", str)),
	},
	"message.read": {
		open(
			required("cursor", integer),
			required("items", array(open(required("delivery", deliveryViewResult), required("message", messageViewResult)))),
			required("more", boolean),
		),
	},
	"message.reconcile": {open(required("delivery", deliveryDetailResult))},
	"message.reply": {
		open(
			required("message", messageViewResult),
			required("deliveries", array(open(required("id", str), required("recipient", str)))),
		),
	},
	"message.send": {
		open(
			required("message", messageViewResult),
			required("deliveries", array(open(required("id", str), required("recipient", str)))),
		),
	},
	"observation.report": {
		open(
			required("observation", open(required("id", str), required("applied", boolean))),
			required("readiness", nullable(readinessViewResult)),
		),
	},
	"project.configure": {
		open(required("project", open(required("id", str), required("enabled", boolean)))),
		open(
			required("approval", open(required("id", str), required("intent", str), required("state", str))),
			required("intent", intentViewResult),
		),
	},
	"project.roster": {
		open(
			required("observed_at", str),
			required("revision", integer),
			required("role", str),
			required("eligible", array(candidateResult)),
			required("excluded", array(exclusionResult)),
			required("available", array(availableAgentResult)),
		),
	},
	"session.join": {
		open(
			required("intent", intentViewResult),
			required("choices", array(choiceResult)),
			required("policy", nullable(presentedPolicyResult)),
			required("session", nullable(sessionViewResult)),
		),
	},
	"session.leave":   {open(required("session", sessionViewResult), required("effects", array(effectResult)))},
	"session.refresh": {open(required("session", sessionViewResult))},
	"session.remove":  {open(required("session", sessionViewResult), required("effects", array(effectResult)))},
	"session.status":  {open(required("sessions", array(sessionViewResult)))},
	"work.assign": {
		open(
			required("message", messageViewResult),
			required("delivery", open(required("id", str), required("recipient", str))),
			required("obligation", obligationViewResult),
			required("effects", array(effectResult)),
		),
	},
	"work.begin": {
		open(
			required("delivery", deliveryDetailResult),
			required("session", sessionViewResult),
			required("current", nullable(open(
				required("consumption", str),
				required("claim_epoch", integer),
				required("holder", nullable(str)),
			))),
		),
	},
	"work.cancel": {
		open(
			required("obligation", obligationViewResult),
			required("delivery", deliveryDetailResult),
			required("effects", array(effectResult)),
		),
	},
	"work.finish": {
		open(
			required("reply", messageViewResult),
			required("obligation", obligationViewResult),
			required("delivery", deliveryViewResult),
		),
	},
	"work.read": {open(required("obligations", array(obligationViewResult)))},
}
