package cli

import (
	"bytes"
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"io"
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
		"recipient_unknown role_vacant reply_target_invalid approval_stale acknowledgement_required prerequisite_missing " +
		"disabled unsafe_location record_corrupt migration_required choice_required outcome_unknown bus_unreachable response_invalid " +
		"redirect_refused response_too_large could_not_check operator_stopped channel_not_ready internal_error")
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
			!cmd.validResult(decoded.Data) {
			return Reply{}, failure
		}
	} else if decoded.NextStep == nil || decoded.NextStep.Text != contract.NextStepText(decoded.Code) {
		return Reply{}, failure
	}
	if cmd.operation == "seat.start" {
		switch decoded.Code {
		case contract.CodeDisabled:
			if raw.status != 409 || !bytes.Equal(bytes.TrimSpace(decoded.Data), []byte("null")) {
				return Reply{}, failure
			}
		case contract.CodeUnsafeLocation:
			if raw.status != 500 || !validHostedUnsafeData(decoded.Data) {
				return Reply{}, failure
			}
		}
	}
	return decoded.reply(bytes.TrimRight(raw.body, " \t\r\n")), nil
}

func validHostedUnsafeData(data []byte) bool {
	var fields map[string]string
	if json.Unmarshal(data, &fields) != nil || len(fields) != 1 {
		return false
	}
	switch fields["role"] {
	case "root", "store", "attempts", "retry_key_file", "config", "bearer_store", "output_file", "launch_account", "workspace":
		return true
	}
	return false
}

func (cmd command) validResult(data []byte) bool {
	if cmd.operation != "project.roster" {
		return validResult(cmd.operation, data)
	}
	shape, ok := rosterResultShapes[cmd.bearer]
	if !ok {
		return false
	}
	_, invalid := contract.Decode(data, shape)
	return invalid == nil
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

func init() {
	for operation, shapes := range controllerResultShapes {
		resultShapes[operation] = shapes
	}
}

// ValidateControllerConfigure checks the exact local bootstrap or hosted result
// before the command can render it.
func ValidateControllerConfigure(handler Handler) Handler {
	return func(ctx context.Context, options map[string]string, stdin io.Reader) (contract.Result, error) {
		result, err := handler(ctx, options, stdin)
		if err == nil && !validResult("controller.configure", jsonValue(result.Data)) {
			return contract.Result{}, contract.Refuse(contract.CodeInternalError)
		}
		return result, err
	}
}

func hostedEnum(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}

var hostedStatusShape = object(
	required("setting", hostedEnum("on", "off", "unknown")),
	required("source", hostedEnum("default", "feature_record")),
	required("health", hostedEnum("ok", "unsafe", "unreadable", "corrupt")),
)

var controllerResultShapes = map[string][]*contract.Shape{
	"controller.snapshot": {open(
		required("snapshot", str),
		required("manifest", object(
			required("format_version", integer), required("generation", integer),
			required("last_sequence", integer), required("sha256", str),
			required("taken_at", str), required("hat", str), required("origin", str),
		)),
	)},
	"controller.configure": {
		object(required("root", str), required("hat", slugShape), required("origin", originShape),
			required("listen", str), required("trust_root_file", str), required("operator_bearer_file", str),
			required("endpoint_file", str), required("operator_id", str)),
		object(required("hosted_backend", hostedStatusShape)),
	},
	"controller.status": {open(
		optional("hosted_backend", hostedStatusShape),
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
}
