// Throwaway probe for D-039 measurement; this PR is closed unmerged.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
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
	return c.unkeyed(ctx, cmd, input, input.Root != "", input.Conversation != "", false)
}

// RecoverHandoverConfirms replays only the bound receiver's retained H2 intents.
func (c *Client) RecoverHandoverConfirms(ctx context.Context) error {
	binding, bound := ctx.Value(sessionBindingKey{}).(sessionBinding)
	if !bound {
		return contract.Refuse(contract.CodeNotMember)
	}
	path, err := c.local.stateFile("attempts", "candidate", ".json", false)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		ref, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !attemptRef.Pattern.MatchString(ref) {
			continue
		}
		a, err := c.local.readAttempt(ref)
		s := binding.entry
		if err != nil || a.Operation != "wake.handover_confirm" || a.State == "settled" || a.State == "discarded" ||
			a.Scope.Origin != binding.tuple.Origin || !sameString(a.Scope.Conversation, &s.ConversationRef) ||
			!sameString(a.Scope.Project, &s.Project) || !sameString(a.Scope.Session, &s.Session) {
			continue
		}
		cmd, _ := commandFor(a.Operation)
		if _, err := c.replay(ctx, ref, cmd, false, nil, sessionEntry{}); err != nil && ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return nil
}

// callUnkeyed runs an unkeyed command as the person or agent typed it.
func (c *Client) callUnkeyed(
	ctx context.Context,
	cmd command,
	input Request,
	useRoot, hasConversation bool,
) (Reply, error) {
	return c.unkeyed(ctx, cmd, input, useRoot, hasConversation, true)
}

// unkeyed sends an unkeyed request. Only a typed command reports attach's wait
// on an unfinished acknowledgement (D113); callers inside the client keep
// credential_missing.
func (c *Client) unkeyed(
	ctx context.Context,
	cmd command,
	input Request,
	useRoot, hasConversation, typed bool,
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
	target := func() (writeRun, Config, error) { return c.writeTarget(ctx, cmd, root, input.Conversation, nil) }
	run, cfg, err := target()
	if typed && cmd.operation == "wake.status" && noSession(cfg, err) {
		run, err = c.unsettledWait(ctx, input.Conversation, cfg.Origin, err, target)
	}
	if err != nil {
		return Reply{}, err
	}
	return run.callWithRotation(ctx, input)
}

func (run *writeRun) callWithRotation(ctx context.Context, input Request) (Reply, error) {
	reply, err := callTarget(ctx, run.cmd, input, run.dst, run.bearer)
	if !run.bound && err == nil && reply.Code == contract.CodeUnauthenticated && run.session.Session != "" {
		st, storeErr := run.client.local.loadBearers()
		if storeErr != nil {
			return reply, nil
		}
		if _, next, replayErr := run.client.replayRotation(ctx, run.session, st.Pending); replayErr == nil && next.Session != "" {
			run.session, run.bearer = next, next.Bearer
			reply, err = callTarget(ctx, run.cmd, input, run.dst, run.bearer)
		}
	}
	if err == nil {
		run.dropRetired(reply)
	}
	return reply, err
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
	if cmd.operation == "message.read" || cmd.operation == "program.read" {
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
		"redirect_refused response_too_large could_not_check operator_stopped channel_not_ready lease_not_held session_live internal_error admin_setting_in_export role_owner_ambiguous seat_name_too_long")
var envelopeText = &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 300}
var envelopeShape = versioned(object(
	contract.RequiredMember("operation", str), contract.RequiredMember("status", str),
	contract.RequiredMember("code", &contract.Shape{Kind: contract.String, Enum: responseCodes}), contract.RequiredMember("message", envelopeText),
	contract.RequiredMember("data", nullable(open())),
	contract.RequiredMember("next_step", nullable(object(contract.RequiredMember("text", envelopeText), contract.RequiredMember("command", nullable(envelopeText))))),
	contract.RequiredMember("warnings", array(object(
		contract.RequiredMember("code", &contract.Shape{
			Kind: contract.String,
			Enum: []string{
				"acknowledgement_stale",
				"kind_synonym",
				"no_eligible_candidate",
				"scope_not_found",
				"seat_state_changed",
				"wake_not_observed",
				"workspace_unverified",
			},
		}),
		contract.RequiredMember("message", envelopeText),
		optional("command", &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 300}),
	))),
	contract.RequiredMember("exclusions", &contract.Shape{Kind: contract.Array, HasMaxLen: true}),
	optional("checks", array(object(
		contract.RequiredMember("name", str),
		contract.RequiredMember("result", &contract.Shape{
			Kind: contract.String,
			Enum: []string{"true", "false", "could_not_check"},
		}),
		contract.RequiredMember("code", nullable(str)),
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
	Warnings   []Warning       `json:"warnings"`
	NextStep   *struct {
		Text    string `json:"text"`
		Command string `json:"command"`
	} `json:"next_step"`
}

func (decoded decodedReply) reply(raw []byte) Reply {
	r := Reply{Raw: raw, Operation: decoded.Operation, Status: decoded.Status, Code: decoded.Code,
		Data: decoded.Data, Attempt: decoded.Attempt, Scope: decoded.Scope, Warnings: decoded.Warnings, Replayed: decoded.Replayed != nil}
	if decoded.RetryAfter != nil {
		r.RetryAfter = *decoded.RetryAfter
	}
	if decoded.NextStep != nil {
		r.Command = decoded.NextStep.Command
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
	if shape := handoverResultShapes[operation]; shape != nil {
		_, invalid := contract.Decode(data, shape)
		return invalid == nil
	}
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
	contract.RequiredMember("setting", hostedEnum("on", "off", "unknown")),
	contract.RequiredMember("source", hostedEnum("default", "feature_record")),
	contract.RequiredMember("health", hostedEnum("ok", "unsafe", "unreadable", "corrupt")),
)

// The settings bytes a snapshot carries: required from store format 7 and
// refused below it, as the manifest schema states.
var snapshotManifestShape = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
	contract.RequiredMember("format_version", integer), contract.RequiredMember("generation", integer),
	contract.RequiredMember("last_sequence", integer), contract.RequiredMember("sha256", str),
	contract.RequiredMember("taken_at", str), contract.RequiredMember("hat", str), contract.RequiredMember("origin", str),
	optional("admin_settings", object(contract.RequiredMember("sha256", contract.PatternedString(`^[0-9a-f]{64}$`)),
		contract.RequiredMember("size", &contract.Shape{Kind: contract.Integer, HasMin: true}))),
}, Check: func(obj *contract.Object) *contract.Refusal {
	format, _ := obj.Get("format_version")
	if n, _ := format.(json.Number).Int64(); obj.Has("admin_settings") != (n >= 7) {
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	return nil
}}

var controllerResultShapes = map[string][]*contract.Shape{
	"controller.snapshot": {open(
		contract.RequiredMember("snapshot", str),
		contract.RequiredMember("manifest", snapshotManifestShape),
	)},
	"controller.configure": {
		object(contract.RequiredMember("root", str), contract.RequiredMember("hat", slugShape), contract.RequiredMember("origin", originShape),
			contract.RequiredMember("listen", str), contract.RequiredMember("trust_root_file", str), contract.RequiredMember("operator_bearer_file", str),
			contract.RequiredMember("endpoint_file", str), contract.RequiredMember("operator_id", str)),
		object(contract.RequiredMember("hosted_backend", hostedStatusShape)),
	},
	"controller.status": {open(
		optional("hosted_backend", hostedStatusShape),
		contract.RequiredMember("server", object(contract.RequiredMember("version", str), contract.RequiredMember("started_at", str), contract.RequiredMember("ready", boolean))),
		contract.RequiredMember("store", object(
			contract.RequiredMember("format", integer), contract.RequiredMember("binary_format", integer), contract.RequiredMember("generation", integer),
			contract.RequiredMember("file_bytes", integer), contract.RequiredMember("last_reopen_ms", integer),
		)),
		contract.RequiredMember("migrations", array(object(
			contract.RequiredMember("sequence", integer), contract.RequiredMember("from_version", integer), contract.RequiredMember("to_version", integer),
			contract.RequiredMember("generation_before", integer), contract.RequiredMember("generation_after", integer),
			contract.RequiredMember("started_at", str), contract.RequiredMember("finished_at", nullable(str)), contract.RequiredMember("result", str),
		))),
		contract.RequiredMember("sessions", object(
			contract.RequiredMember("idle", integer), contract.RequiredMember("working", integer), contract.RequiredMember("away", integer), contract.RequiredMember("gone", integer),
			contract.RequiredMember("left", integer), contract.RequiredMember("retired", integer),
		)),
		contract.RequiredMember("components", array(object(
			contract.RequiredMember("component", str), contract.RequiredMember("at", nullable(str)), contract.RequiredMember("interval_ms", integer),
			contract.RequiredMember("state", str), contract.RequiredMember("code", nullable(str)),
		))),
		contract.RequiredMember("counters", open()),
		contract.RequiredMember("families", array(object(contract.RequiredMember("name", str), contract.RequiredMember("owner", str), contract.RequiredMember("kind", str), contract.RequiredMember("records", integer), contract.RequiredMember("read", str)))),
		contract.RequiredMember("retention", array(object(contract.RequiredMember("rule", str), contract.RequiredMember("age_seconds", integer), contract.RequiredMember("last_run", nullable(str)), contract.RequiredMember("deleted", integer)))),
		contract.RequiredMember("stalled_pending", array(object(contract.RequiredMember("session", str), contract.RequiredMember("project", str), contract.RequiredMember("role", str), contract.RequiredMember("count", integer), contract.RequiredMember("oldest", str)))),
	)},
}
