package wake

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

const acknowledgeTool = "governance_acknowledge"
const replyToBusTool = "reply_to_bus"

type toolDescriptor struct {
	Operation    string          `json:"operation"`
	Name         string          `json:"name"`
	Title        string          `json:"title,omitempty"` // Title and Annotations: the join tools only (D134).
	Description  string          `json:"description"`
	InputSchema  json.RawMessage `json:"inputSchema"`
	OutputSchema json.RawMessage `json:"outputSchema"`
	Annotations  json.RawMessage `json:"annotations,omitempty"`
}

type toolInput struct {
	Ref               string                `json:"$ref"`
	Type              string                `json:"type"`
	Properties        map[string]*toolInput `json:"properties"`
	Required          []string              `json:"required"`
	Additional        *bool                 `json:"additionalProperties"`
	OneOf             []*toolInput          `json:"oneOf"`
	AnyOf             []*toolInput          `json:"anyOf"`
	DependentRequired map[string][]string   `json:"dependentRequired"`
	Enum              []string              `json:"enum"`
	Const             any                   `json:"const"`
	Items             *toolInput            `json:"items"`
	UniqueItems       bool                  `json:"uniqueItems"`
	Pattern           string                `json:"pattern"`
	MinProperties     int                   `json:"minProperties"`
	MinItems          int                   `json:"minItems"`
	MaxItems          *int                  `json:"maxItems"`
	MinLength         int                   `json:"minLength"`
	MaxLength         *int                  `json:"maxLength"`
	Minimum           *int64                `json:"minimum"`
	Maximum           *int64                `json:"maximum"`
}

const commonToolRef = "urn:agent-bus:contract:common:1#/$defs/"

var commonToolDefinitions = cli.CommonSchemaDefinitions()
var advertisedTools, toolsByName, toolInputs, inputDefinitions = loadTools()

func toolSchemaDefinition(ref string) json.RawMessage {
	if name, ok := strings.CutPrefix(ref, commonToolRef); ok {
		return commonToolDefinitions[name]
	}
	return json.RawMessage(toolSchemaDefinitions[ref])
}

func loadTools() ([]toolDescriptor, map[string]string, map[string]*toolInput, map[string]*toolInput) {
	var tools []toolDescriptor
	decodeToolSchema([]byte(frozenToolDescriptors), &tools)
	names := make(map[string]string)
	inputs := make(map[string]*toolInput)
	definitions := make(map[string]*toolInput)
	for i := range tools {
		tool := &tools[i]
		names[tool.Name] = tool.Operation
		var input *toolInput
		decodeToolSchema(tool.InputSchema, &input)
		inputs[tool.Name] = input
		tool.InputSchema = bundleSchema(tool.InputSchema, func(ref string, raw json.RawMessage) {
			var definition *toolInput
			decodeToolSchema(raw, &definition)
			definitions[ref] = definition
		})
		tool.OutputSchema = bundleSchema(tool.OutputSchema, nil)
	}
	return tools, names, inputs, definitions
}

func decodeToolSchema(raw []byte, into any) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(into); err != nil {
		panic(err)
	}
}

// Bundle each schema independently so an MCP consumer can resolve its refs
// without loading any external documents.
func bundleSchema(raw json.RawMessage, visit func(string, json.RawMessage)) json.RawMessage {
	var schema map[string]any
	decodeToolSchema(raw, &schema)
	defs := make(map[string]any)
	var rewrite func(any)
	rewrite = func(value any) {
		switch node := value.(type) {
		case []any:
			for _, child := range node {
				rewrite(child)
			}
		case map[string]any:
			for key, child := range node {
				if key != "$ref" {
					rewrite(child)
					continue
				}
				ref := child.(string)
				name := ref
				if visit == nil {
					name = strings.TrimPrefix(ref, commonToolRef)
				}
				pointer := strings.NewReplacer("~", "~0", "/", "~1").Replace(name)
				node[key] = (&url.URL{Fragment: "/$defs/" + pointer}).String()
				if _, exists := defs[name]; !exists {
					definition := toolSchemaDefinition(ref)
					if len(definition) == 0 {
						panic("missing tool schema: " + ref)
					}
					if visit != nil {
						visit(ref, definition)
					}
					var nested any
					decodeToolSchema(definition, &nested)
					if ref == envelopeRef {
						withoutOperatorClauses(nested)
					}
					defs[name] = nested
					rewrite(nested)
				}
			}
		}
	}
	rewrite(schema)
	if len(defs) > 0 {
		schema["$defs"] = defs
	}
	bundled, err := json.Marshal(schema)
	if err != nil {
		panic(err)
	}
	return bundled
}

const envelopeRef = "urn:agent-bus:contract:envelope:1"

// The envelope is one schema for every command, so it describes results that
// only an operator or admin command gives. An agent is not shown those: the
// copy a tool advertises leaves out each alternative of a oneOf that is
// limited to operations no tool has, or whose next step is a command a
// session cannot call. The CLI and HTTP contracts keep the whole envelope.
// Nothing else is removed.
func withoutOperatorClauses(value any) {
	switch node := value.(type) {
	case []any:
		for _, child := range node {
			withoutOperatorClauses(child)
		}
	case map[string]any:
		if alternatives, ok := node["oneOf"].([]any); ok {
			node["oneOf"] = slices.DeleteFunc(alternatives, operatorClause)
		}
		for _, child := range node {
			withoutOperatorClauses(child)
		}
	}
}

func operatorClause(alternative any) bool {
	member := func(value any, path ...string) any {
		for _, name := range path {
			object, _ := value.(map[string]any)
			value = object[name]
		}
		return value
	}
	var operations []any
	if operation, ok := member(alternative, "properties", "operation").(map[string]any); ok {
		operations, _ = operation["enum"].([]any)
		if only, ok := operation["const"]; ok {
			operations = []any{only}
		}
	}
	advertised := func(operation any) bool {
		return slices.ContainsFunc(cli.SurfaceCommands(), func(c cli.SurfaceCommand) bool {
			return c.Operation == operation && (c.Session || c.Class == "everyday")
		})
	}
	if len(operations) > 0 && !slices.ContainsFunc(operations, advertised) {
		return true
	}
	command, _ := member(alternative, "properties", "next_step", "properties", "command", "pattern").(string)
	return slices.ContainsFunc(cli.SurfaceCommands(), func(c cli.SurfaceCommand) bool {
		return !c.Session && c.Class != "everyday" && strings.HasPrefix(command, "^agent-bus "+c.Path+" ")
	})
}

// The frozen input schemas use this subset of Draft 2020-12. Validation
// precedes argv generation, so unsupported options cannot reach the CLI.
func (s *toolInput) accepts(value any) bool {
	if s.Ref != "" && !inputDefinitions[s.Ref].accepts(value) {
		return false
	}
	if s.Const != nil && s.Const != value {
		return false
	}
	if len(s.Enum) > 0 {
		text, ok := value.(string)
		if !ok || !slices.Contains(s.Enum, text) {
			return false
		}
	}
	if !s.acceptsType(value) {
		return false
	}
	matches := func(alternatives []*toolInput) int {
		count := 0
		for _, alternative := range alternatives {
			if alternative.accepts(value) {
				count++
			}
		}
		return count
	}
	return (len(s.OneOf) == 0 || matches(s.OneOf) == 1) && (len(s.AnyOf) == 0 || matches(s.AnyOf) > 0)
}

func (s *toolInput) acceptsType(value any) bool {
	switch s.Type {
	case "":
		switch v := value.(type) {
		case map[string]any:
			return s.acceptsObject(v)
		case []any:
			return len(v) >= s.MinItems
		}
		return true
	case "object":
		obj, ok := value.(map[string]any)
		return ok && s.acceptsObject(obj)
	case "array":
		items, ok := value.([]any)
		if !ok || len(items) < s.MinItems || s.MaxItems != nil && len(items) > *s.MaxItems {
			return false
		}
		seen := make(map[string]bool)
		for _, item := range items {
			if s.Items != nil && !s.Items.accepts(item) {
				return false
			}
			if s.UniqueItems {
				text, ok := item.(string) // The contract's unique arrays contain identifiers.
				if !ok || seen[text] {
					return false
				}
				seen[text] = true
			}
		}
		return true
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "string":
		text, ok := value.(string)
		n := utf8.RuneCountInString(text)
		matches, _ := regexp.MatchString(s.Pattern, text)
		return ok && n >= s.MinLength && (s.MaxLength == nil || n <= *s.MaxLength) && matches
	case "integer":
		number, ok := value.(json.Number)
		if !ok {
			return false
		}
		n, valid := new(big.Rat).SetString(string(number))
		return valid && n.IsInt() && (s.Minimum == nil || n.Num().Cmp(big.NewInt(*s.Minimum)) >= 0) &&
			(s.Maximum == nil || n.Num().Cmp(big.NewInt(*s.Maximum)) <= 0)
	}
	return false
}

func (s *toolInput) acceptsObject(obj map[string]any) bool {
	if len(obj) < s.MinProperties || !hasMembers(obj, s.Required) {
		return false
	}
	for key, value := range obj {
		member, ok := s.Properties[key]
		if ok && !member.accepts(value) || !ok && s.Additional != nil && !*s.Additional {
			return false
		}
		if !hasMembers(obj, s.DependentRequired[key]) {
			return false
		}
	}
	return true
}

func hasMembers(obj map[string]any, required []string) bool {
	for _, key := range required {
		if _, ok := obj[key]; !ok {
			return false
		}
	}
	return true
}

type toolClient interface {
	Call(context.Context, cli.Request) (cli.Reply, error)
	Acknowledge(context.Context, string, string, string, *string) (cli.Reply, error)
	ReplayToolAttempt(context.Context, string, string, string) (cli.Reply, error)
}

type presentedPolicy struct {
	intent, digest, nonce string
	output                chan struct{}
	armed                 bool
}

type replyTarget struct {
	messageID, session string
	output             chan struct{}
	armed              bool
}

type channelTools struct {
	client       toolClient
	conversation string
	join         *joinTools // join_form and join_acknowledge (D134); nil serves neither.

	mu           sync.Mutex
	live         context.Context
	admitted     map[string]context.Context // Codex mode: the bindings of admitted calls not yet run, by token.
	admissions   int
	presentation *presentedPolicy
	replies      map[string]*replyTarget
	blocked      map[string]bool // In-flight or uncertain acknowledgements by intent.
}

func (t *channelTools) bind(ctx context.Context) {
	if t != nil {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.live = ctx
		t.presentation = nil
		t.replies = nil
	}
}

// codexSession keys the session id on a Codex-mode binding (D134), and
// admissionKey names, in params._meta, the admission a forwarded call carries.
type codexSession struct{}

const admissionKey = "agent-bus/admission"

// admitCall captures resolved, the binding the call's gate resolved (nil for
// unbound), and returns the token the call carries to its worker. It does not
// read the live binding, which another call may have published since the gate.
func (t *channelTools) admitCall(resolved context.Context) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.admitted == nil {
		t.admitted = make(map[string]context.Context)
	}
	t.admissions++
	token := strconv.Itoa(t.admissions)
	t.admitted[token] = resolved
	return token
}

// boundFor is the context a bound tool call runs on. In Codex mode that is
// only the binding the call was admitted under, and only while it is still
// the server's session: a call admitted under one session never runs as a
// session bound later, and there is no fallback to the current binding. A nil
// context is refused not_member. Each admission is taken once.
func (t *channelTools) boundFor(params map[string]any) context.Context {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.admitted == nil {
		return t.live
	}
	meta, _ := params["_meta"].(map[string]any)
	token, _ := meta[admissionKey].(string)
	call := t.admitted[token]
	delete(t.admitted, token)
	if call == nil || call.Value(codexSession{}) != t.live.Value(codexSession{}) {
		return nil
	}
	return call
}

func (t *channelTools) clearPresentation() {
	if t != nil {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.presentation = nil
		t.replies = nil
	}
}

func (t *channelTools) present(intent, digest, nonce string) func(bool) {
	if t == nil {
		return func(bool) {}
	}
	p := &presentedPolicy{intent: intent, digest: digest, nonce: nonce, output: make(chan struct{})}
	t.mu.Lock()
	t.presentation = p
	t.mu.Unlock()
	return func(written bool) {
		t.mu.Lock()
		defer t.mu.Unlock()
		p.armed = written
		close(p.output)
	}
}

func (t *channelTools) registerReply(decisionID, messageID, session string) func(bool) {
	if t == nil {
		return func(bool) {}
	}
	target := &replyTarget{messageID: messageID, session: session, output: make(chan struct{})}
	t.mu.Lock()
	if t.replies == nil {
		t.replies = make(map[string]*replyTarget)
	}
	t.replies[decisionID] = target
	t.mu.Unlock()
	return func(written bool) {
		t.mu.Lock()
		defer t.mu.Unlock()
		target.armed = written
		close(target.output)
	}
}

func (t *channelTools) replyToBus(ctx context.Context, args map[string]any) (cli.Reply, error) {
	id := args["decision_id"].(string)
	invalid := contract.Refuse(contract.CodeReplyTargetInvalid)
	if !strings.HasPrefix(id, "program:") {
		return cli.Reply{}, invalid.WithCommand(contract.ReplyCommand(t.conversation))
	}
	t.mu.Lock()
	target := t.replies[id]
	t.mu.Unlock()
	if target == nil {
		return cli.Reply{}, invalid
	}
	// A reply can arrive before the poller resumes after writing the notification.
	select {
	case <-target.output:
	case <-ctx.Done():
		return cli.Reply{}, invalid
	}
	t.mu.Lock()
	live := t.live
	armed := t.replies[id] == target && target.armed
	t.mu.Unlock()
	if !armed {
		return cli.Reply{}, invalid
	}
	if live == nil || live.Err() != nil {
		return cli.Reply{}, contract.Refuse(contract.CodeNotMember)
	}
	sum := sha256.Sum256([]byte(replyToBusTool + "\x00" + target.session + "\x00" + id))
	body, _ := json.Marshal(map[string]any{"schema_version": 1, "reply_to": target.messageID, "body": args["body"]})
	return t.client.Call(live, cli.Request{
		Operation: "message.reply", Conversation: t.conversation, RetryKey: base64.RawURLEncoding.EncodeToString(sum[:]), Body: body,
	})
}

func (t *channelTools) acknowledge(ctx context.Context, args map[string]any) (cli.Reply, error) {
	forbidden := contract.Refuse(contract.CodeForbidden)
	t.mu.Lock()
	p := t.presentation
	t.mu.Unlock()
	nonce := args["channel_nonce"].(string)
	if p == nil || p.intent != args["intent"] || p.digest != args["digest"] || !matchesNonce(p.nonce, nonce) {
		return cli.Reply{}, forbidden
	}
	// A caller can read the notification before the supervisor resumes.
	select {
	case <-p.output:
	case <-ctx.Done():
		return cli.Reply{}, forbidden
	}
	t.mu.Lock()
	if t.presentation != p || !p.armed || t.blocked[p.intent] {
		t.mu.Unlock()
		return cli.Reply{}, forbidden
	}
	if t.blocked == nil {
		t.blocked = make(map[string]bool)
	}
	t.blocked[p.intent] = true
	t.mu.Unlock()
	reply, err := t.client.Acknowledge(ctx, t.conversation, p.intent, p.digest, &nonce)
	status := contract.Status(codeOf(reply, err))
	if status != "uncertain" {
		t.mu.Lock()
		if status == "ok" {
			p.armed = false
		}
		delete(t.blocked, p.intent)
		t.mu.Unlock()
	}
	return reply, err
}

func (t *channelTools) call(ctx context.Context, params any) (any, *rpcError) {
	invalid := &rpcError{-32602, "Invalid params"}
	obj, ok := params.(map[string]any)
	if !ok {
		return nil, invalid
	}
	name, _ := obj["name"].(string)
	bound := t.boundFor(obj) // Before any return, so an admission never outlives its call.
	args := map[string]any{}
	if value, exists := obj["arguments"]; exists {
		args, ok = value.(map[string]any)
		if !ok {
			return nil, invalid
		}
	}
	input := toolInputs[name]
	if input == nil || !input.accepts(args) {
		return nil, invalid
	}
	op := toolsByName[name]
	var reply cli.Reply
	var err error
	switch {
	case op == "join.form" || op == "join.acknowledge":
		// The join tools work before binding (D134): not the unbound rule below.
		reply, err = t.joinCall(ctx, op, args)
	case name == acknowledgeTool && t != nil:
		reply, err = t.acknowledge(ctx, args)
	case name == replyToBusTool && t != nil:
		reply, err = t.replyToBus(ctx, args)
	default:
		reply, err = t.callBound(bound, op, args)
	}
	return toolResult(op, reply, err), nil
}

func (t *channelTools) callBound(ctx context.Context, op string, args map[string]any) (cli.Reply, error) {
	if ctx == nil || ctx.Err() != nil {
		return cli.Reply{}, contract.Refuse(contract.CodeNotMember)
	}
	if ref, replay := args["attempt"].(string); replay {
		return t.client.ReplayToolAttempt(ctx, ref, op, t.conversation)
	}
	argv, stdin := toolArgv(op, t.conversation, args)
	request, err := cli.ToolRequest(argv, stdin)
	if err != nil {
		return cli.Reply{}, err
	}
	return t.client.Call(ctx, request)
}

func toolArgv(op, conversation string, args map[string]any) ([]string, io.Reader) {
	argv := append(strings.Split(op, "."), "--conversation="+conversation)
	var stdin io.Reader
	for key, value := range args {
		option := "--" + strings.ReplaceAll(key, "_", "-")
		switch key {
		case "body":
			argv = append(argv, "--body-file=-")
			stdin = strings.NewReader(value.(string))
		case "wait_seconds":
			n, _ := new(big.Rat).SetString(string(value.(json.Number)))
			argv = append(argv, "--wait="+n.Num().String())
		case "deliveries", "to":
			if key == "deliveries" {
				option = "--delivery"
			}
			for _, item := range value.([]any) {
				argv = append(argv, option+"="+item.(string))
			}
		case "force", "include_departed", "allow_not_wake_ready", "no_external_effect":
			if value.(bool) {
				argv = append(argv, option)
			}
		default:
			switch v := value.(type) {
			case string:
				argv = append(argv, option+"="+v)
			case bool:
				argv = append(argv, option+"="+strconv.FormatBool(v))
			case json.Number:
				n, _ := new(big.Rat).SetString(string(v))
				argv = append(argv, option+"="+n.Num().String())
			}
		}
	}
	return argv, stdin
}

func toolResult(op string, reply cli.Reply, err error) any {
	raw, status := reply.Raw, reply.Status
	if err != nil || len(raw) == 0 {
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) {
			refusal = contract.Refuse(contract.CodeInternalError)
		}
		raw, status = contract.RefusalEnvelope(op, refusal), contract.Status(refusal.Code)
	}
	return struct {
		Content           []map[string]string `json:"content"`
		StructuredContent json.RawMessage     `json:"structuredContent"`
		IsError           bool                `json:"isError"`
	}{[]map[string]string{{"type": "text", "text": string(raw)}}, raw, status != "ok"}
}

// Frozen descriptors and referenced definitions from the slice-4a and slice-1
// contract packages. TestToolDescriptors checks their published schemas.
const frozenToolDescriptors = `[
{"operation":"message.send","name":"message_send","description":"Send a message. This discusses and never closes work. With relates_to set to a work request's message ID or a commitment ID, the kind must be question, progress or blocker and to may be omitted: request discussion goes to the request's other party (to must then name exactly that party), and a commitment's message records progress and goes to the live lead.","inputSchema":{"type":"object","properties":{"kind":{"enum":["question","progress","blocker","blocked","request","reply","response","note","proposal","decision","alert","instruction_changed"]},"to":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/address"},"minItems":1,"maxItems":32,"uniqueItems":true},"relates_to":{"$ref":"urn:agent-bus:contract:common:1#/$defs/relates_to_id"},"subject":{"$ref":"urn:agent-bus:contract:common:1#/$defs/subject_text"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"kind":{"enum":["question","progress","blocker","blocked","request","reply","response","note","proposal","decision","alert","instruction_changed"]},"to":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/address"},"minItems":1,"maxItems":32,"uniqueItems":true},"relates_to":{"$ref":"urn:agent-bus:contract:common:1#/$defs/relates_to_id"},"subject":{"$ref":"urn:agent-bus:contract:common:1#/$defs/subject_text"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"}},"required":["kind","body"],"additionalProperties":false,"anyOf":[{"required":["to"]},{"required":["relates_to"]}]},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.message.send.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"message.reply","name":"message_reply","description":"Reply to a message that is not a work request. This discusses and never closes work; use work_finish to answer a work request.","inputSchema":{"type":"object","properties":{"reply_to":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"reply_to":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"}},"required":["reply_to","body"],"additionalProperties":false},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.message.reply.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"message.reply","name":"reply_to_bus","description":"Reply to a delivered program message by its decision id.","inputSchema":{"type":"object","properties":{"decision_id":{"type":"string","minLength":1,"maxLength":200},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"}},"required":["decision_id","body"],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.message.reply.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"message.read","name":"message_read","description":"Read the session inbox. Reading never begins or closes work.","inputSchema":{"type":"object","properties":{"kind":{"enum":["request","question","progress","blocker","reply","note","proposal","decision","alert","instruction_changed"]},"limit":{"type":"integer","minimum":1,"maximum":200},"wait_seconds":{"type":"integer","minimum":0,"maximum":60},"after":{"type":"integer","minimum":0}},"required":[],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.message.read.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"message.ack","name":"message_ack","description":"Acknowledge deliveries or advance the read cursor. This never closes work: acknowledging a work request is refused, so use work_begin and work_finish.","inputSchema":{"type":"object","properties":{"deliveries":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"maxItems":200,"uniqueItems":true},"cursor":{"type":"integer","minimum":0},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"deliveries":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"maxItems":200,"uniqueItems":true},"cursor":{"type":"integer","minimum":0}},"required":[],"additionalProperties":false,"anyOf":[{"required":["deliveries"],"properties":{"deliveries":{"minItems":1}}},{"required":["cursor"]}]},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.message.ack.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"message.plan","name":"message_plan","description":"Read the message plan for an intent.","inputSchema":{"type":"object","properties":{"intent":{"type":"string","maxLength":64}},"required":["intent"],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.message.plan.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"message.delivery","name":"message_delivery","description":"Read delivery state for a message.","inputSchema":{"type":"object","properties":{"message":{"type":"string","pattern":"^m-[0-9a-z]{26}$"}},"required":["message"],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.message.delivery.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"message.reconcile","name":"message_reconcile","description":"Reconcile a delivery.","inputSchema":{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"facet":{"enum":["consumption"]},"outcome":{"enum":["done","safe_to_retry"]},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"facet":{"enum":["consumption"]},"outcome":{"enum":["done","safe_to_retry"]},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."}},"required":["delivery","facet","outcome","evidence"],"additionalProperties":false,"dependentRequired":{"effect_key":["evidence"],"reference":["evidence"]}},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.message.reconcile.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"work.assign","name":"work_assign","description":"Assign work to a session. This opens an obligation that stays open until work_finish, or a work_cancel that closes it.","inputSchema":{"type":"object","properties":{"assignee":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"subject":{"$ref":"urn:agent-bus:contract:common:1#/$defs/subject_text"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"work_ref":{"type":"string","minLength":1,"maxLength":200},"allow_not_wake_ready":{"type":"boolean","description":"When true, the wake-readiness reasons (wake_not_ready, wake_stale, wake_unknown) do not make the assignee ineligible. Every other check still applies. Absent means false."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"assignee":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"subject":{"$ref":"urn:agent-bus:contract:common:1#/$defs/subject_text"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"work_ref":{"type":"string","minLength":1,"maxLength":200},"allow_not_wake_ready":{"type":"boolean","description":"When true, the wake-readiness reasons (wake_not_ready, wake_stale, wake_unknown) do not make the assignee ineligible. Every other check still applies. Absent means false."}},"required":["assignee","subject","body"],"additionalProperties":false},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.work.assign.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"work.begin","name":"work_begin","description":"Begin assigned work: take the execution claim on its delivery. The obligation stays open until work_finish or a cancellation closes it.","inputSchema":{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."}},"required":["delivery"],"additionalProperties":false,"dependentRequired":{"effect_key":["evidence"],"reference":["evidence"]}},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.work.begin.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"work.defer","name":"work_defer","description":"Defer begun work you hold: declare that no external effect started, and the work returns to waiting for a later begin. The obligation stays open.","inputSchema":{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"no_external_effect":{"const":true,"description":"Declares that no external effect of the work started."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"no_external_effect":{"const":true,"description":"Declares that no external effect of the work started."}},"required":["delivery","no_external_effect"],"additionalProperties":false},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.work.defer.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"work.finish","name":"work_finish","description":"Finish work you hold. This closes the obligation and replies to the requester with the outcome; use outcome cancelled only after a cancellation was requested.","inputSchema":{"type":"object","properties":{"request":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"outcome":{"enum":["completed","failed","cancelled"]},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"request":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"outcome":{"enum":["completed","failed","cancelled"]},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."}},"required":["request","outcome","body"],"additionalProperties":false,"dependentRequired":{"effect_key":["evidence"],"reference":["evidence"]}},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.work.finish.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"work.cancel","name":"work_cancel","description":"Cancel a work request as its requester or lead. Without force, pending work closes and begun work gets a cooperative cancellation request and stays open until the assignee finishes it; use force only when the assignee is away or gone, or the delivery is stalled.","inputSchema":{"type":"object","properties":{"request":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"force":{"type":"boolean","description":"Absent or false asks cooperatively. True closes never-begun pending work at once; after a begin it requires the assignee to be away, gone, left or retired, or the delivery to be stalled, and records the external effect as unknown."},"reason":{"type":"string","minLength":1,"maxLength":2000},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"request":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"force":{"type":"boolean","description":"Absent or false asks cooperatively. True closes never-begun pending work at once; after a begin it requires the assignee to be away, gone, left or retired, or the delivery to be stalled, and records the external effect as unknown."},"reason":{"type":"string","minLength":1,"maxLength":2000}},"required":["request"],"additionalProperties":false},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.work.cancel.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"work.read","name":"work_read","description":"Read requested or assigned work, with any cancellation request, last defer and stall. Reading never begins or closes work.","inputSchema":{"type":"object","properties":{"view":{"enum":["requested","assigned"]}},"required":["view"],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.work.read.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"project.roster","name":"project_roster","description":"Read the current project roster for a role.","inputSchema":{"type":"object","properties":{"role":{"type":"string","pattern":"^[a-z][a-z0-9-]{0,47}$"},"machine":{"type":"string","pattern":"^[a-z][a-z0-9-]{0,47}$"},"provider":{"enum":["claude_code","codex"]},"capability":{"type":"string","pattern":"^[a-z][a-z0-9-]{0,47}$"}},"required":["role"],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.project.roster.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"session.status","name":"session_status","description":"Read session status.","inputSchema":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"session":{"type":"string","pattern":"^s-[0-9a-z]{26}$"},"include_departed":{"type":"boolean"}},"required":["project"],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.session.status.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"governance.acknowledge","name":"governance_acknowledge","description":"Acknowledge the enrollment instructions presented on this channel.","inputSchema":{"type":"object","properties":{"intent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/intent_id"},"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"channel_nonce":{"type":"string","pattern":"^[A-Za-z0-9_-]{43}$"}},"required":["intent","digest","channel_nonce"],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.governance.acknowledge.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"governance.inspect","name":"governance_inspect","description":"Inspect effective governance.","inputSchema":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"scope":{"$ref":"urn:agent-bus:contract:common:1#/$defs/acknowledgement_scope"}},"required":[],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.governance.inspect.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"governance.status","name":"governance_status","description":"Read governance status.","inputSchema":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"}},"required":[],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.governance.status.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"program.status","name":"program_status","description":"Read program status.","inputSchema":{"type":"object","properties":{"program":{"$ref":"urn:agent-bus:contract:common:1#/$defs/program_id"}},"required":["program"],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.program.status.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"wake.configure","name":"wake_configure","description":"Declare wake preferences for the bound session.","inputSchema":{"type":"object","properties":{"conduct":{"enum":["silent","headlines","commentary"]},"wake":{"enum":["on","off"]},"wake_group_progress":{"type":"boolean"},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"conduct":{"enum":["silent","headlines","commentary"]},"wake":{"enum":["on","off"]},"wake_group_progress":{"type":"boolean"}},"required":[],"additionalProperties":false,"minProperties":1},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.wake.configure.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"wake.status","name":"wake_status","description":"Read wake preferences, presence and readiness.","inputSchema":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"include_departed":{"type":"boolean"}},"required":[],"additionalProperties":false},"outputSchema":{"type":"object","anyOf":[{"$ref":"urn:agent-bus:contract:cli.wake.status.response:1"},{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal"}]}},
{"operation":"join.form","name":"join_form","title":"Agent bus join form","description":"Shows the operator a form to choose this session's project and role, then joins the chosen pair. Call it only when the operator invokes agent-bus. The operator answers the form; you cannot. Relay the result.","inputSchema":{"type":"object","properties":{},"required":[],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"join.form"},"code":{"enum":["ok","state_conflict","choice_required","not_found","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","session_expired","not_member","internal_error","retry_key_reused","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","acknowledgement_required","unsupported","conversation_held","join_form_unavailable","join_cancelled","join_declined","join_not_accepting","join_choice_invalid","join_choice_stale","join_choice_conflict","join_form_busy","join_already_joined","seat_name_too_long"]}}},{"if":{"properties":{"code":{"enum":["ok","acknowledgement_required"]}},"required":["code"]},"then":{"properties":{"data":{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/enroll_data"}}},"else":{"if":{"properties":{"code":{"const":"join_not_accepting"}},"required":["code"]},"then":{"properties":{"data":{"type":"object","properties":{"pairs":{"type":"array","items":{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/join_pair"}}},"required":["pairs"],"additionalProperties":false}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}}]},"annotations":{"readOnlyHint":false,"destructiveHint":false,"idempotentHint":false,"openWorldHint":false}},
{"operation":"join.acknowledge","name":"join_acknowledge","title":"Acknowledge the join instructions","description":"Acknowledges the instructions join_form presented, after you have read them. Pass the digest the join_form result names.","inputSchema":{"type":"object","properties":{"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"}},"required":["digest"],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"join.acknowledge"},"code":{"enum":["ok","state_conflict","choice_required","not_found","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","session_expired","not_member","internal_error","retry_key_reused","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","acknowledgement_required","unsupported","conversation_held","join_form_unavailable","join_acknowledge_unexpected","seat_name_too_long"]}}},{"if":{"properties":{"code":{"enum":["ok","acknowledgement_required"]}},"required":["code"]},"then":{"properties":{"data":{"$ref":"urn:agent-bus:contract:local.mcp-tools:1#/$defs/enroll_data"}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]},"annotations":{"readOnlyHint":false,"destructiveHint":false,"idempotentHint":false,"openWorldHint":false}}
]`

var toolSchemaDefinitions = map[string]string{
	"urn:agent-bus:contract:cli.governance.acknowledge.response:1": `{"title":"agent-bus CLI result for governance.acknowledge, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"code":{"enum":["ok","choice_required","state_conflict","not_found","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","session_expired","not_member","internal_error","retry_key_reused","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","seat_name_too_long","location_not_writable"]},"operation":{"const":"governance.acknowledge"}}},{"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data","dependentRequired":{"limit":["occupancy","source"],"occupancy":["limit","source"],"source":["limit","occupancy"]}}}},"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"additionalProperties":false,"properties":{"acknowledgement":{"additionalProperties":false,"properties":{"acknowledged_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"state":{"const":"current"}},"required":["digest","state","acknowledged_at"],"type":"object"},"intent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/intent_view"},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_view"}},"required":["intent","session","acknowledgement"],"type":"object"},{"additionalProperties":false,"properties":{"acknowledged_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"scope":{"$ref":"urn:agent-bus:contract:common:1#/$defs/acknowledgement_scope"},"state":{"const":"current"}},"required":["scope","digest","state","acknowledged_at"],"type":"object"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}}},{"description":"An acknowledgement returns its intent to the available menu only when the role has no room, so the refusal states the comparison.","if":{"properties":{"code":{"const":"choice_required"},"data":{"properties":{"intent":{"properties":{"state":{"const":"available"}},"required":["state"],"type":"object"}},"required":["intent"],"type":"object"}},"required":["code","data"]},"then":{"properties":{"data":{"required":["limit","occupancy","source"]}}}},{"else":{"properties":{"data":{"not":{"required":["full_roles"],"type":"object"}}}},"if":{"properties":{"data":{"properties":{"intent":{"properties":{"state":{"const":"available"}},"required":["state"],"type":"object"}},"required":["intent"],"type":"object"}},"required":["data"]}}]}`,
	"urn:agent-bus:contract:cli.governance.inspect.response:1":     `{"title":"governance.inspect result envelope, version 1","description":"Read effective policy for the authenticated session or the scope selected by the operator.","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"governance.inspect"},"code":{"enum":["ok","not_found","not_member","session_expired","request_invalid","request_too_large","method_not_allowed","unauthenticated","forbidden","busy","internal_error","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"scope":{"$ref":"urn:agent-bus:contract:common:1#/$defs/acknowledgement_scope"},"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"directives":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"}},"grants":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/grant"}},"repos":{"$ref":"urn:agent-bus:contract:common:1#/$defs/repos"},"acknowledge_command":{"type":"string","maxLength":400}},"required":["project","role","scope","digest","directives","grants"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.governance.status.response:1":      `{"title":"governance.status result envelope, version 1","description":"Read the published revision and acknowledgement standing for a project.","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"governance.status"},"code":{"enum":["ok","not_found","not_member","session_expired","request_invalid","request_too_large","method_not_allowed","unauthenticated","forbidden","busy","internal_error","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"revision":{"type":"integer","minimum":1},"project_digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"sessions":{"type":"array","items":{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"standing":{"enum":["none","current","stale"]}},"required":["session","standing"],"additionalProperties":false}}},"required":["project","revision","project_digest","sessions"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.ack.response:1":            `{"title":"agent-bus CLI result for message.ack, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.ack"},"code":{"enum":["ok","unchanged","state_conflict","not_found","session_expired","not_member","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","location_not_writable","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"effects":{"type":"array","items":{"allOf":[{"$ref":"urn:agent-bus:contract:common:1#/$defs/effect"},{"properties":{"kind":{"const":"delivery"},"target":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"result":{"enum":["applied","kept"]}}}]}},"cursor":{"type":"integer","minimum":0}},"required":["effects","cursor"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.delivery.response:1":       `{"title":"agent-bus CLI result for message.delivery, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.delivery"},"code":{"enum":["ok","not_found","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"message":{"oneOf":[{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_header"}]},"deliveries":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_detail"}}},"required":["message","deliveries"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.plan.response:1":           `{"title":"agent-bus CLI result for message.plan, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.plan"},"code":{"enum":["ok","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"intent":{"enum":["assign_work","finish_work","ask","report_progress","report_blocker","reply_discussion"]},"kind":{"$ref":"urn:agent-bus:contract:common:1#/$defs/kind"},"command":{"type":"string","maxLength":300},"scope_kind":{"const":"project"}},"required":["intent","kind","command","scope_kind"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.read.response:1":           `{"title":"agent-bus CLI result for message.read, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.read"},"code":{"enum":["ok","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"cursor":{"type":"integer","minimum":0},"items":{"type":"array","items":{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_view"},"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"}},"required":["delivery","message"],"additionalProperties":false}},"more":{"type":"boolean"}},"required":["cursor","items","more"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.reconcile.response:1":      `{"title":"agent-bus CLI result for message.reconcile, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.reconcile"},"code":{"enum":["ok","state_conflict","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","location_not_writable","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_detail"}},"required":["delivery"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.reply.response:1":          `{"title":"agent-bus CLI result for message.reply, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.reply"},"code":{"enum":["ok","reply_target_invalid","session_expired","not_member","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","location_not_writable","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","acknowledgement_required"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},"deliveries":{"type":"array","items":{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"recipient":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}},"required":["id","recipient"],"additionalProperties":false}}},"required":["message","deliveries"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.send.response:1":           `{"title":"agent-bus CLI result for message.send, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.send"},"code":{"enum":["ok","choice_required","recipient_unknown","not_found","role_vacant","state_conflict","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","location_not_writable","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","acknowledgement_required","not_found"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},"deliveries":{"type":"array","items":{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"recipient":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}},"required":["id","recipient"],"additionalProperties":false}},"progress_recorded_for":{"$ref":"urn:agent-bus:contract:common:1#/$defs/relates_to","description":"The request whose inactivity clock, or the commitment whose progress clock, this send recorded progress for. Omitted when the send recorded none, never null."}},"required":["message","deliveries"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.program.status.response:1":         `{"title":"program.status result envelope, version 1","description":"Read the program and its member sessions’ acknowledgement standing.","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"program.status"},"code":{"enum":["ok","not_found","not_member","session_expired","request_invalid","request_too_large","method_not_allowed","unauthenticated","forbidden","busy","internal_error","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"program":{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/program_id"},"projects":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"minItems":1,"uniqueItems":true},"directives":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"}},"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"revision":{"type":"integer","minimum":1},"role_filter":{"$ref":"urn:agent-bus:contract:common:1#/$defs/role_filter"}},"required":["id","projects","directives","digest","revision"],"additionalProperties":false},"sessions":{"type":"array","items":{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"standing":{"enum":["none","current","stale"]}},"required":["session","standing"],"additionalProperties":false}}},"required":["program","sessions"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.project.roster.response:1":         `{"title":"agent-bus CLI result for project.roster, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"project.roster"},"code":{"enum":["ok","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"observed_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"revision":{"type":"integer","minimum":1},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"eligible":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/candidate"}},"excluded":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/exclusion"}},"available":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/available_agent","description":"Each waiting entry reports the selection handle accepted by session.offer."}}},"required":["observed_at","revision","role","eligible","excluded","available"],"additionalProperties":false},{"type":"object","properties":{"observed_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"revision":{"type":"integer","minimum":1},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"available":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/operator_waiting_agent","description":"Each waiting entry reports the selection handle accepted by session.offer."}},"away":{"type":"array","description":"The role's away sessions. An away session holds its slot and is not an eligible candidate.","items":{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"since":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"held_until":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["session","since","held_until"],"additionalProperties":false}}},"required":["observed_at","revision","role","available"],"additionalProperties":false}]},"scope":{"required":["origin","project"]}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.session.status.response:1":         `{"title":"agent-bus CLI result for session.status, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"session.status"},"code":{"enum":["ok","not_found","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"sessions":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_status_item"}},"stale_acknowledgements":{"type":"array","items":{"type":"object","properties":{"scope":{"$ref":"urn:agent-bus:contract:common:1#/$defs/acknowledgement_scope"},"next_step":{"type":"string","minLength":1,"maxLength":300,"description":"The exact agent-bus governance inspect command for this scope and the caller's conversation."}},"required":["scope","next_step"],"additionalProperties":false},"description":"Present only for a session caller with at least one stale acknowledgement scope: each of the caller's own scopes whose standing is stale, ordered with project first, then programs by id. Omitted when every scope is current or never acknowledged, and for the operator (D99).","minItems":1}},"required":["sessions"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.wake.configure.response:1":         `{"title":"wake.configure CLI result envelope, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"wake.configure"},"code":{"enum":["ok","unchanged","version_unsupported","retry_key_reused","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","busy","usage_invalid","credential_missing","insecure_endpoint","root_not_found","unsafe_location","interrupted","bus_unreachable","outcome_unknown"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/configure_result"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.wake.status.response:1":            `{"title":"wake.status CLI result envelope, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"wake.status"},"code":{"enum":["ok","not_found","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","busy","usage_invalid","credential_missing","insecure_endpoint","root_not_found","unsafe_location","interrupted","bus_unreachable","response_invalid","redirect_refused","response_too_large","acknowledgement_unsettled","record_corrupt"]},"attempt":false,"checks":false,"replayed":false}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/status_result"}},"required":["scope"]},"else":{"if":{"properties":{"code":{"const":"acknowledgement_unsettled"}},"required":["code"]},"then":{"description":"The local answer while attach waits on an unfinished acknowledgement (D113). Nothing is sent to the bus.","properties":{"data":{"type":"object","properties":{"conversation_ref":{"$ref":"urn:agent-bus:contract:common:1#/$defs/conversation_ref"},"state":{"enum":["saving","needs_action"]},"deadline":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["conversation_ref","state","deadline"],"additionalProperties":false},"next_step":{"type":"object"}},"if":{"properties":{"data":{"properties":{"state":{"const":"needs_action"}},"required":["state"]}}},"then":{"properties":{"next_step":{"properties":{"command":{"type":"string","pattern":"^agent-bus governance acknowledge --attempt [a-z0-9]{6,16}$"}}}}},"else":{"properties":{"next_step":{"properties":{"command":{"type":"string","pattern":"^agent-bus wake status --conversation [A-Za-z0-9._:-]{1,128}$"}}}}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}}]}`,
	"urn:agent-bus:contract:cli.work.assign.response:1":            `{"title":"agent-bus CLI result for work.assign, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.assign"},"code":{"enum":["ok","state_conflict","recipient_unknown","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","location_not_writable","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},"delivery":{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"recipient":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}},"required":["id","recipient"],"additionalProperties":false},"obligation":{"$ref":"urn:agent-bus:contract:common:1#/$defs/obligation_view"},"effects":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/effect"}}},"required":["message","delivery","obligation","effects"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.begin.response:1":             `{"title":"agent-bus CLI result for work.begin, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.begin"},"code":{"enum":["ok","unchanged","state_conflict","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","location_not_writable","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_detail"},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_view"},"current":{"oneOf":[{"type":"null"},{"type":"object","properties":{"consumption":{"$ref":"urn:agent-bus:contract:common:1#/$defs/consumption"},"claim_epoch":{"$ref":"urn:agent-bus:contract:common:1#/$defs/epoch"},"holder":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}]}},"required":["consumption","claim_epoch","holder"],"additionalProperties":false}]}},"required":["delivery","session","current"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.cancel.response:1":            `{"title":"agent-bus CLI result for work.cancel, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.cancel"},"code":{"enum":["ok","unchanged","state_conflict","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","location_not_writable","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"obligation":{"$ref":"urn:agent-bus:contract:common:1#/$defs/obligation_view"},"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_detail"},"cancellation_requested":{"const":true},"effects":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/effect"}}},"required":["obligation","delivery","effects"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.defer.response:1":             `{"title":"agent-bus CLI result for work.defer, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.defer"},"code":{"enum":["ok","state_conflict","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","location_not_writable","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"state":{"const":"pending"}},"required":["delivery","state"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.finish.response:1":            `{"title":"agent-bus CLI result for work.finish, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.finish"},"code":{"enum":["ok","state_conflict","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","location_not_writable","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"reply":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},"obligation":{"$ref":"urn:agent-bus:contract:common:1#/$defs/obligation_view"},"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_view"}},"required":["reply","obligation","delivery"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.read.response:1":              `{"title":"agent-bus CLI result for work.read, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.read"},"code":{"enum":["ok","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"obligations":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/obligation_view"}}},"required":["obligations"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:envelope:1":                            `{"title":"Result envelope, version 1","type":"object","required":["schema_version","operation","status","code","message","data","next_step","warnings","exclusions"],"properties":{"schema_version":{"const":1},"operation":{"type":"string","pattern":"^[a-z][a-z0-9_]*(\\.[a-z][a-z0-9_]*)+$"},"status":{"enum":["ok","refused","uncertain"]},"code":{"enum":["ok","unchanged","restart_required","usage_invalid","request_invalid","request_too_large","version_unsupported","method_not_allowed","unsupported","confirmation_required","interrupted","credential_missing","insecure_endpoint","re_pair_required","unauthenticated","session_expired","forbidden","not_member","root_not_found","not_found","state_conflict","retry_key_reused","busy","recipient_unknown","role_vacant","reply_target_invalid","approval_required","approval_stale","acknowledgement_required","prerequisite_missing","unsafe_location","disabled","record_corrupt","migration_required","downgrade_refused","no_previous_release","previous_release_incomplete","protected_path_unsafe","release_invalid","release_untrusted","staging_failed","staging_io_failed","update_incomplete","post_switch_check_failed","rollback_unverified","service_unavailable","service_unverified","controller_unmanaged","source_unreachable","choice_required","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","lease_not_held","operator_stopped","channel_not_ready","conversation_held","handshake_timeout","channel_answer_stale","channel_answer_not_consumed","acknowledgement_unsettled","workspace_unknown","workspace_missing","internal_error","workspace_mismatch","workspace_exists","repo_unknown","session_live","admin_settings_invalid","admin_settings_missing","admin_setting_in_export","role_owner_ambiguous","join_form_unavailable","join_cancelled","join_declined","join_not_accepting","join_choice_invalid","join_choice_stale","join_choice_conflict","join_form_busy","join_already_joined","join_acknowledge_unexpected","seat_name_too_long","location_not_writable"]},"message":{"type":"string","maxLength":300},"data":{"type":["object","null"]},"next_step":{"oneOf":[{"type":"null"},{"type":"object","properties":{"text":{"type":"string","maxLength":300},"command":{"type":["string","null"],"maxLength":300}},"required":["text","command"],"additionalProperties":false}]},"warnings":{"type":"array","items":{"type":"object","properties":{"code":{"enum":["kind_synonym","acknowledgement_stale","no_eligible_candidate","scope_not_found","seat_state_changed","wake_not_observed","workspace_unverified"]},"message":{"type":"string","maxLength":300},"command":{"type":"string","minLength":1,"maxLength":300}},"required":["code","message"],"additionalProperties":false,"allOf":[{"if":{"properties":{"code":{"const":"scope_not_found"}}},"then":{"properties":{"message":{"const":"The requested project or role is not available; choose from the listed choices."}}}},{"if":{"properties":{"code":{"const":"kind_synonym"}}},"then":{"properties":{"message":{"const":"The kind was given as a synonym and was recorded under its canonical name."}}}},{"if":{"properties":{"code":{"const":"wake_not_observed"}}},"then":{"properties":{"message":{"const":"No wake readiness has been observed for this session yet. Check project.roster for wake readiness before assigning wake-dependent work."}}}},{"if":{"properties":{"code":{"const":"seat_state_changed"}}},"then":{"properties":{"message":{"const":"The seat's current state differs from the original result."}}}},{"if":{"properties":{"code":{"const":"no_eligible_candidate"}}},"then":{"properties":{"message":{"const":"No candidate is eligible; refresh the roster, recruit, or defer the work."}}}},{"if":{"properties":{"code":{"const":"workspace_unverified"}}},"then":{"properties":{"message":{"const":"The bus could not be asked for this seat's workspace; the workspace recorded in the wake configuration was used unverified."}}}}]}},"exclusions":{"type":"array","maxItems":0},"checks":{"type":"array","items":{"type":"object","properties":{"name":{"type":"string"},"result":{"enum":["true","false","could_not_check"]},"code":{"type":["string","null"]}},"required":["name","result","code"],"additionalProperties":false}},"scope":{"type":"object","properties":{"origin":{"$ref":"urn:agent-bus:contract:common:1#/$defs/origin"},"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"seat":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"root_sha256":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256","description":"The SHA-256 of the --root path as given: an unverified path is never echoed (WP17 XV-21)."}},"required":[],"additionalProperties":false},"replayed":{"const":true},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"},"retry_after_seconds":{"type":"integer","minimum":1}},"additionalProperties":false,"allOf":[{"if":{"properties":{"code":{"const":"lease_not_held"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The caller does not hold the current lease on this delivery."},"data":{"type":"null"},"next_step":{"type":"object","properties":{"text":{"const":"Claim again; reconcile any external effect before repeating it."},"command":{"type":"null"}}}}}},{"if":{"properties":{"code":{"const":"ok"}},"required":["code"]},"then":{"properties":{"status":{"const":"ok"},"message":{"const":"The operation completed."},"next_step":{"type":"null"}}}},{"if":{"properties":{"code":{"const":"unchanged"}},"required":["code"]},"then":{"properties":{"status":{"const":"ok"},"message":{"const":"Already in the requested state; nothing changed."},"next_step":{"type":"null"}}}},{"if":{"properties":{"code":{"const":"usage_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The command line is not valid for this command."},"next_step":{"type":"object","properties":{"text":{"const":"agent-bus <command> --help for a resolved command path; agent-bus --help when the command is unresolved."}}}}}},{"if":{"properties":{"code":{"const":"request_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The request does not match its schema."},"next_step":{"type":"object","properties":{"text":{"const":"Correct the member named by data.pointer, then send again."}}}}}},{"if":{"properties":{"code":{"const":"request_too_large"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The request exceeds the size limit."},"next_step":{"type":"object","properties":{"text":{"const":"Reduce the request below data.limit_bytes."}}}}}},{"if":{"properties":{"code":{"const":"version_unsupported"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The contract or record version is not supported here."},"next_step":{"type":"object","properties":{"text":{"const":"Update the older of client and server to the same release."}}}}}},{"if":{"properties":{"code":{"const":"method_not_allowed"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The route does not accept this method."},"next_step":{"type":"object","properties":{"text":{"const":"Use a method listed in the Allow header."}}}}}},{"if":{"properties":{"code":{"const":"unsupported"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"This build does not support the requested option, platform or provider."},"next_step":{"type":"object","properties":{"text":{"const":"Choose a supported value from data.supported."}}}}}},{"if":{"properties":{"code":{"const":"confirmation_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"This change needs confirmation, and none could be asked for."},"next_step":{"type":"object","properties":{"text":{"const":"Review the preview with --dry-run, then re-run with --confirm."}}}}}},{"if":{"properties":{"code":{"const":"interrupted"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"Interrupted before any request was sent; nothing changed."},"next_step":{"type":"object","properties":{"text":{"const":"Run the command again."}}}}}},{"if":{"properties":{"code":{"const":"credential_missing"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"No credential is provisioned for this bus."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the operator to provision a credential, then run setup."}}}}}},{"if":{"properties":{"code":{"const":"insecure_endpoint"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The bus origin failed TLS, trust-root or name checks; no credential was sent."},"next_step":{"type":"object","properties":{"text":{"const":"Check the configured origin and trust root with the operator."}}}}}},{"if":{"properties":{"code":{"const":"re_pair_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The T3 pairing is missing or no longer valid."},"next_step":{"type":"object","properties":{"text":{"const":"Re-pair with T3."}}}}}},{"if":{"properties":{"code":{"const":"unauthenticated"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The credential is not valid for this bus."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the operator for a current credential."}}}}}},{"if":{"properties":{"code":{"const":"session_expired"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The session's lease has ended."},"next_step":{"type":"object","properties":{"text":{"const":"Join again."}}}}}},{"if":{"properties":{"code":{"const":"forbidden"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The credential does not allow this action on this resource."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the operator or lead for the capability in data.capability."}}}}}},{"if":{"properties":{"code":{"const":"not_member"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The session is not a member of this conversation."},"next_step":{"type":"object","properties":{"text":{"const":"Run next_step.command when one is given; otherwise stop and report it to the project lead."}}}}}},{"if":{"properties":{"code":{"const":"root_not_found"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"No bus root exists at the path examined."},"next_step":{"type":"object","properties":{"text":{"const":"Check --root against scope.root_sha256, the SHA-256 of the path given; initialise a new root with setup."}}}}}},{"if":{"properties":{"code":{"const":"not_found"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The named object does not exist in the scope examined."},"next_step":{"type":"object","properties":{"text":{"const":"List the scope with the matching read command and check the id."}}}}}},{"if":{"properties":{"code":{"const":"state_conflict"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The object's current state does not allow this change."},"next_step":{"type":"object","properties":{"text":{"const":"Read the current state, decide, and send a new request."}}}}}},{"if":{"properties":{"code":{"const":"retry_key_reused"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"This retry key was already used for a different request."},"next_step":{"type":"object","properties":{"text":{"const":"Send the new request with a new retry key."}}}}}},{"if":{"properties":{"code":{"const":"busy"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"Another operation holds this resource."},"next_step":{"type":"object","properties":{"text":{"const":"Retry after retry_after_seconds."}}}}}},{"if":{"properties":{"code":{"const":"recipient_unknown"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A recipient is not known in this conversation."},"next_step":{"type":"object","properties":{"text":{"const":"List the conversation's members and correct the recipient."}}}}}},{"if":{"properties":{"code":{"const":"role_vacant"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"No session currently holds the addressed role."},"next_step":{"type":"object","properties":{"text":{"const":"Address the lead, or wait for the role to be assigned."}}}}}},{"if":{"properties":{"code":{"const":"reply_target_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The reply refers to a request that is unknown, closed or not addressed to the caller."},"next_step":{"type":"object","properties":{"text":{"const":"Read the conversation and reply to an open request."}}}}}},{"if":{"properties":{"code":{"const":"approval_stale"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The approval does not match the current plan."},"next_step":{"type":"object","properties":{"text":{"const":"Plan again and ask for a fresh approval."}}}}}},{"if":{"properties":{"code":{"const":"acknowledgement_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The current instructions must be acknowledged before this operation."},"next_step":{"type":"object","properties":{"text":{"const":"Inspect the current instructions with agent-bus governance inspect, then acknowledge them."}}}}}},{"if":{"properties":{"code":{"const":"prerequisite_missing"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A required program is missing or below its minimum version."}},"oneOf":[{"properties":{"next_step":{"type":"object","properties":{"text":{"const":"Install data.program at version data.minimum or later."}}},"data":{"type":"object","required":["program","minimum"]}}},{"properties":{"next_step":{"type":"object","properties":{"text":{"const":"Set the hosted model for the seat provider."},"command":{"pattern":"^agent-bus hosted pair --model (claude_code|codex)=<model>$","type":"string"}}},"data":{"type":"null"}}}]}},{"if":{"properties":{"code":{"const":"disabled"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The feature is turned off by configuration."},"data":{"type":"null"},"next_step":{"type":"object","properties":{"text":{"const":"Enable it with the command in ` + "`" + `next_step.command` + "`" + `, if the operator agrees."},"command":{"type":"string","minLength":1}}}}}},{"if":{"properties":{"code":{"const":"unsafe_location"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A path is not safe to use: ownership, permissions, link or location."},"next_step":{"type":"object","properties":{"text":{"const":"Repair or move data.path, then re-run."}}}}}},{"if":{"properties":{"code":{"const":"record_corrupt"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A stored record failed validation at its own version."},"next_step":{"type":"object","properties":{"text":{"const":"Stop writing; inspect, then restore the record from backup."}}}}}},{"if":{"properties":{"code":{"const":"migration_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"Stored records are at another version."},"next_step":{"type":"object","properties":{"text":{"const":"Run the migration for data.from_version."}}}}}},{"if":{"properties":{"code":{"const":"choice_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A decision is needed before this can go ahead; no session or launch was created."}},"oneOf":[{"properties":{"next_step":{"type":"object","properties":{"text":{"const":"Re-run with one of the commands in data.choices."}}}}},{"properties":{"next_step":{"type":"object","properties":{"text":{"pattern":"^Create or select a T3 project for /.*[.]$"},"command":{"type":"null"}}},"data":{"type":"null"}}}]}},{"if":{"properties":{"code":{"const":"outcome_unknown"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"The request was sent and its outcome is not known."},"next_step":{"type":"object","properties":{"text":{"const":"Re-run the same command with --attempt <attempt>."}}}}}},{"if":{"properties":{"code":{"const":"bus_unreachable"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"The bus could not be reached; nothing was checked."},"next_step":{"type":"object","properties":{"text":{"const":"Check the bus is running at the configured origin, then retry."}}}}}},{"if":{"properties":{"code":{"const":"response_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"The bus's reply was not a valid envelope."},"next_step":{"type":"object","properties":{"text":{"const":"Check that client and server are the same release; report if they are."}}}}}},{"if":{"properties":{"code":{"const":"redirect_refused"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The bus answered a read with a redirect, which the client never follows."},"next_step":{"type":"object","properties":{"text":{"const":"Check the configured origin."}}}}}},{"if":{"properties":{"code":{"const":"response_too_large"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The reply exceeds the client's read limit."},"next_step":{"type":"object","properties":{"text":{"const":"Narrow the read with --limit."}}}}}},{"if":{"properties":{"code":{"const":"could_not_check"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"A check this result depends on could not run."},"next_step":{"type":"object","properties":{"text":{"const":"Run the inspect command in next_step.command, then retry."}}}}}},{"if":{"properties":{"code":{"const":"internal_error"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"An internal fault interrupted the operation; its outcome is unverified."},"next_step":{"type":"object","properties":{"text":{"const":"Inspect state before retrying any write; report with the operation."}}}}}},{"if":{"properties":{"code":{"const":"restart_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"ok"},"message":{"const":"Applied and verified; it takes effect after a restart."},"next_step":{"type":"object"}},"oneOf":[{"properties":{"next_step":{"properties":{"text":{"const":"Run the restart command in next_step.command."},"command":{"type":"string","minLength":1}}}}},{"properties":{"next_step":{"properties":{"text":{"const":"Run the restart command in data.restart.command."},"command":{"type":"null"}}},"data":{"type":"object","required":["restart"],"properties":{"restart":{"type":"object","required":["command"],"properties":{"command":{"type":"string","minLength":301}}}}}}},{"properties":{"operation":{"const":"install.apply"},"next_step":{"properties":{"text":{"const":"Run the restart commands in data.restart.units."},"command":{"type":"null"}}},"data":{"type":"object","required":["restart"],"properties":{"restart":{"type":"object","required":["units"],"properties":{"units":{"type":"array","minItems":2,"items":{"type":"object","required":["command"],"properties":{"command":{"type":"string","minLength":1}}}}}}}}}}]}},{"if":{"properties":{"code":{"const":"approval_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"This plan needs operator approval."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the operator to approve the plan digest in data.plan."}}}}}},{"if":{"properties":{"code":{"const":"downgrade_refused"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The target is older than the current release or its rollback floor."},"next_step":{"type":"object","properties":{"text":{"const":"Choose a release at or above data.floor."}}}}}},{"if":{"properties":{"code":{"const":"no_previous_release"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"There is no previous release to roll back to."},"next_step":{"type":"object","properties":{"text":{"const":"none needed; the current release stays active."}}}}}},{"if":{"properties":{"code":{"const":"previous_release_incomplete"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The previous release is incomplete and cannot be restored."},"next_step":{"type":"object","properties":{"text":{"const":"Update to a complete release instead of rolling back."}}}}}},{"if":{"properties":{"code":{"const":"protected_path_unsafe"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A path in the install root tree or credential store lacks owner-only protection."},"next_step":{"type":"object","properties":{"text":{"const":"Repair ownership and owner-only permissions of data.path, then re-run."}}}}}},{"if":{"properties":{"code":{"const":"release_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The release package failed verification."},"next_step":{"type":"object","properties":{"text":{"const":"Fetch the release again from its source; do not bypass verification."}}}}}},{"if":{"properties":{"code":{"const":"release_untrusted"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The release's digest does not match the operator's pin."},"next_step":{"type":"object","properties":{"text":{"const":"Check the pin with the release's publisher out of band; do not bypass it."}}}}}},{"if":{"properties":{"code":{"const":"staging_failed"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The staged release failed verification; the current release is untouched."},"next_step":{"type":"object","properties":{"text":{"const":"Report it; the incomplete release is kept aside for inspection."}}}}}},{"if":{"properties":{"code":{"const":"staging_io_failed"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The new release could not be written while staging; the current release is untouched."},"next_step":{"type":"object","properties":{"text":{"const":"Fix the cause in data.reason, then update again."}}}}}},{"if":{"properties":{"code":{"const":"update_incomplete"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"Part of the update was applied and the operation stopped."},"next_step":{"type":"object","properties":{"text":{"const":"Re-run the identical command; it resumes the operation in data.operation_id."}}}}}},{"if":{"properties":{"code":{"const":"post_switch_check_failed"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The new release failed its check; the state before the update was restored and verified."},"next_step":{"type":"object","properties":{"text":{"const":"Report it; the failed release is kept aside for inspection."}}}}}},{"if":{"properties":{"code":{"const":"rollback_unverified"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"A rollback ran but did not finish or could not be verified."},"next_step":{"type":"object","properties":{"text":{"const":"Inspect the active release. If data.reason is interrupted or store_busy, re-run the identical command to finish the rollback. If it is snapshot_unusable, repair the snapshot, then re-run. If it is store_written, apply a forward fix."}}}}}},{"if":{"properties":{"code":{"const":"service_unavailable"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The user's service manager could not be reached; nothing was registered or stopped."},"next_step":{"type":"object","properties":{"text":{"const":"Fix the cause in data.reason (on Linux, a user session or linger), then run the command again."}}}}}},{"if":{"properties":{"code":{"const":"service_unverified"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"The service manager accepted the request, but the controller's state was not confirmed."}},"oneOf":[{"properties":{"next_step":{"type":"object","properties":{"text":{"const":"Read data.observed and the log in data.log, then run the command again."}}}}},{"properties":{"operation":{"enum":["install.apply","install.rollback"]},"next_step":{"type":"object","properties":{"text":{"const":"Read data.observed and the log in data.log, then run the recovery command in data.command."},"command":{"type":"null"}}},"data":{"type":"object","required":["command"],"properties":{"command":{"type":"string","minLength":301}}}}}]}},{"if":{"properties":{"code":{"const":"controller_unmanaged"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A controller for this bus root runs outside install's service unit; nothing was stopped or started."},"next_step":{"type":"object","properties":{"text":{"const":"Stop that controller where it was started, then run the command again."}}}}}},{"if":{"properties":{"code":{"const":"source_unreachable"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"The release source could not be checked."},"next_step":{"type":"object","properties":{"text":{"const":"Check the source is reachable, then run the check again."}}}}}},{"if":{"properties":{"code":{"const":"workspace_unknown"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"No workspace is recorded for this seat, and the current directory is never used."},"next_step":{"type":"object","properties":{"text":{"const":"Re-run with --workspace naming the seat's workspace directory."}}}}}},{"if":{"properties":{"code":{"const":"workspace_missing"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The seat's workspace is not an existing directory."},"next_step":{"type":"object","properties":{"text":{"const":"Restore the directory at data.path, or re-run with --workspace naming the seat's workspace."}}}}}},{"if":{"properties":{"code":{"const":"acknowledgement_unsettled"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The acknowledgement for this conversation is not finished on this machine."},"next_step":{"type":"object","properties":{"text":{"const":"Run the command if one is given. Otherwise wait. attach continues by itself."}}}}}},{"if":{"properties":{"code":{"const":"busy"}},"required":["code"]},"then":{"required":["retry_after_seconds"]}},{"if":{"required":["retry_after_seconds"]},"then":{"required":["code"],"properties":{"code":{"const":"busy"}}}},{"if":{"properties":{"data":{"type":"object","required":["fresh_conversation"]}},"required":["data"]},"then":{"required":["code"],"properties":{"code":{"const":"not_member"},"data":{"required":["reason"],"properties":{"reason":{"const":"session_retired"}}}}}},{"if":{"properties":{"code":{"const":"workspace_mismatch"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The given workspace differs from the recorded seat workspace."},"next_step":{"type":"object","properties":{"text":{"const":"Run from the seat workspace, or drop --workspace."}}}}}},{"if":{"properties":{"code":{"const":"workspace_exists"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The target directory already exists."},"next_step":{"type":"object","properties":{"text":{"const":"Pass --workspace to use that directory, or remove it and rerun."}}}}}},{"if":{"properties":{"code":{"const":"repo_unknown"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The project lists no repos and no --workspace was given, or --repo names an unlisted repo."},"next_step":{"type":"object","properties":{"text":{"const":"Publish the repo, select a listed repo with --repo, or use --workspace instead."}}}}}},{"if":{"properties":{"code":{"const":"session_live"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"This conversation still has a live provider."},"next_step":{"type":"object","properties":{"text":{"const":"Close the provider and rerun the start command once the session is away."}}}}}},{"if":{"properties":{"code":{"const":"admin_settings_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The bus settings file is not valid."},"next_step":{"type":"object","properties":{"text":{"const":"Correct each entry in data.failures, then run next_step.command."}}}}}},{"if":{"properties":{"code":{"const":"admin_settings_missing"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The bus settings file does not exist."},"next_step":{"type":"object","properties":{"text":{"const":"Run next_step.command."}}}}}},{"if":{"properties":{"code":{"const":"admin_setting_in_export"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The request carries members that only the bus administrator sets."},"next_step":{"type":"object","properties":{"text":{"const":"Remove each member in data.members, then send again; run next_step.command when one is given."}}}}}},{"if":{"properties":{"code":{"const":"role_owner_ambiguous"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A role can own a commitment only while it allows one holder and has at most one."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the bus administrator to allow one holder for the role, or wait until the role has one holder, as data shows; run next_step.command when one is given."}}}}}},{"if":{"properties":{"code":{"const":"location_not_writable"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A client directory could not be written: the file system is read-only or write access is denied."},"data":{"type":"object","properties":{"role":{"enum":["config","bearer_store","attempts"]}},"required":["role"],"additionalProperties":false},"next_step":{"type":"object","properties":{"text":{"const":"From a sandboxed agent such as Codex, use the agent-bus MCP tools; otherwise ask the operator to make the client config or state directory writable (data.role names the part that failed), then re-run."}}}}}}],"$defs":{"hosted_backend":{"type":"object","properties":{"setting":{"enum":["on","off","unknown"]},"source":{"enum":["default","feature_record"]},"health":{"enum":["ok","unsafe","unreadable","corrupt"]}},"required":["setting","source","health"],"additionalProperties":false,"oneOf":[{"properties":{"setting":{"const":"off"},"source":{"const":"default"},"health":{"const":"ok"}}},{"properties":{"setting":{"enum":["on","off"]},"source":{"const":"feature_record"},"health":{"const":"ok"}}},{"properties":{"setting":{"const":"unknown"},"source":{"const":"feature_record"},"health":{"enum":["unsafe","unreadable","corrupt"]}}}]}}}`,
	"urn:agent-bus:contract:event.alert:1":                         `{"title":"Alert event carried by a message of kind alert, version 1","description":"Delivery rules require delivery. The commitment ladder rules require commitment, lead_absent requires project, and session_away requires session and away; all three have request null. Only the commitment ladder rules carry recipient_role, command, owner_unreachable (quiet and unresponsive) and cause (abandoned); each is omitted when it has no value, never null, and alerts published before D108 lack them. seat_unready (D110) requires seat, launch_id, cause and since, and has no delivery, request or episode. cause is rule-specific: join_deadline or absence_exhausted on seat_unready, no_progress or away_limit on commitment_abandoned. external_signal requires signal and episode, has request null and carries no delivery; its episode is the signal's episode.","type":"object","properties":{"rule":{"enum":["delivery_stalled","handover_uncertain","not_begun","inactive","assignee_gone","commitment_quiet","commitment_unresponsive","commitment_abandoned","lead_absent","session_away","seat_unready","external_signal"],"description":"handover_uncertain is reserved for the deferred handover facet and is never raised in slice 1."},"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"request":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"}]},"episode":{"type":"integer","minimum":1,"description":"Positive rule-specific episode: inactive and assignee_gone use the delivery episode_seq; existing rules keep their claim-epoch semantics; the commitment rules use the commitment episode, lead_absent the absence episode and session_away the session's away_episode, and external_signal the signal's episode."},"commitment":{"$ref":"urn:agent-bus:contract:common:1#/$defs/commitment_id"},"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"owner_unreachable":{"const":true,"description":"Present on the lead's commitment_quiet and commitment_unresponsive alerts when the owner had no live session to prompt at quiet."},"recipient_role":{"enum":["owner","lead"],"description":"Whether this copy was sent to the commitment's owner or to the project lead. A lead that also owns the commitment gets the lead copy only."},"command":{"$ref":"urn:agent-bus:contract:common:1#/$defs/command_line","description":"The recipient's exact agent-bus commitment read command for this commitment."},"cause":{"enum":["no_progress","away_limit","join_deadline","absence_exhausted"],"description":"commitment_abandoned: why the commitment was abandoned (no_progress, or away_limit when a pause or a wait spell passed the away limit). seat_unready: why the seat is not ready (join_deadline or absence_exhausted). The rule fixes which values are allowed."},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id","description":"The session that went away (session_away only)."},"away":{"description":"The away session's detail as captured at the lapse (session_away only). held_until is since plus the away hold.","type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"seat":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"}]},"since":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"held_until":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["project","role","seat","since","held_until"],"additionalProperties":false},"seat":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"launch_id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/launch_id"},"since":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"signal":{"$ref":"urn:agent-bus:contract:common:1#/$defs/alert_signal","description":"The signal this message reports (external_signal only)."}},"required":["rule"],"additionalProperties":false,"if":{"properties":{"rule":{"const":"seat_unready"}},"required":["rule"]},"then":{"required":["rule","seat","launch_id","cause","since"],"properties":{"delivery":false,"request":false,"episode":false,"commitment":false,"project":false,"owner_unreachable":false,"session":false,"away":false,"recipient_role":false,"command":false,"cause":{"enum":["join_deadline","absence_exhausted"]},"signal":false}},"else":{"required":["rule","request","episode"],"if":{"properties":{"rule":{"enum":["delivery_stalled","handover_uncertain","not_begun","inactive","assignee_gone"]}}},"then":{"required":["delivery"],"properties":{"commitment":false,"project":false,"owner_unreachable":false,"recipient_role":false,"command":false,"cause":false,"session":false,"away":false,"signal":false}},"else":{"properties":{"delivery":false,"request":{"type":"null"}},"if":{"properties":{"rule":{"const":"session_away"}}},"then":{"required":["session","away"],"properties":{"commitment":false,"project":false,"owner_unreachable":false,"recipient_role":false,"command":false,"cause":false,"signal":false}},"else":{"properties":{"session":false,"away":false},"if":{"properties":{"rule":{"const":"external_signal"}}},"then":{"required":["signal"],"properties":{"commitment":false,"project":false,"owner_unreachable":false,"recipient_role":false,"command":false,"cause":false}},"else":{"properties":{"signal":false},"if":{"properties":{"rule":{"const":"lead_absent"}}},"then":{"required":["project"],"properties":{"commitment":false,"owner_unreachable":false,"recipient_role":false,"command":false,"cause":false}},"else":{"required":["commitment"],"properties":{"project":false},"if":{"properties":{"rule":{"const":"commitment_abandoned"}}},"then":{"properties":{"owner_unreachable":false,"cause":{"enum":["no_progress","away_limit"]}}},"else":{"properties":{"cause":false}}}}}},"properties":{"seat":false,"launch_id":false,"since":false}}}`,
	"urn:agent-bus:contract:local.wake:1#/$defs/configure_result":  `{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"preferences":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/preferences"},"wakes_for":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/wakes_for"}},"required":["session","preferences","wakes_for"],"additionalProperties":false}`,
	"urn:agent-bus:contract:local.wake:1#/$defs/preferences":       `{"type":"object","properties":{"conduct":{"enum":["silent","headlines","commentary"]},"wake":{"enum":["on","off"]},"wake_group_progress":{"type":"boolean"}},"required":["conduct","wake","wake_group_progress"],"additionalProperties":false}`,
	"urn:agent-bus:contract:local.wake:1#/$defs/status_result":     `{"type":"object","properties":{"sessions":{"type":"array","items":{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"state":{"enum":["idle","working","away","gone","left","retired"]},"presence":{"enum":["idle","working"]},"preferences":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/preferences"},"wakes_for":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/wakes_for"},"readiness":{"oneOf":[{"$ref":"urn:agent-bus:contract:common:1#/$defs/readiness_view"},{"type":"null"}]},"last_notified_at":{"oneOf":[{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},{"type":"null"}]}},"required":["session","role","state","presence","preferences","wakes_for","readiness","last_notified_at"],"additionalProperties":false}}},"required":["sessions"],"additionalProperties":false}`,
	"urn:agent-bus:contract:local.wake:1#/$defs/wakes_for":         `{"type":"object","properties":{"wake":{"enum":["on","off"]},"direct":{"enum":["every kind",[]]},"group":{"enum":[[],["blocker","question","request"],["blocker","progress","question","request"]]},"source":{"enum":["membership","default"]},"summary":{"type":"string","minLength":1}},"required":["wake","direct","group","source","summary"],"additionalProperties":false,"if":{"properties":{"wake":{"const":"off"}}},"then":{"properties":{"direct":{"const":[]},"group":{"const":[]}}},"else":{"properties":{"direct":{"const":"every kind"},"group":{"enum":[["blocker","question","request"],["blocker","progress","question","request"]]}}}}`,

	// The refusal a Codex-mode server gives a bound tool's call at admission (D134).
	"urn:agent-bus:contract:local.mcp-tools:1#/$defs/admission_refusal": `{"description":"The refusal of a call at a Codex-mode server's admission, before the operation runs (D134): the call names another thread than the server's (state_conflict), or another server holds the thread's conversation (conversation_held). Every tool that needs a session admits it beside its operation's own result; the operation's CLI contract is unchanged.","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"status":{"const":"refused"},"code":{"enum":["state_conflict","conversation_held"]},"data":{"type":"null"}}}]}`,

	// The join tools' result data (D134), copies of the slice-1 shapes.
	"urn:agent-bus:contract:local.mcp-tools:1#/$defs/enroll_data": `{"description":"The data of an enroll advance result. A copy of the data member of cli.enroll.advance.response (slice 1), kept equal to it by a Go contract test.","type":"object","properties":{"conversation_ref":{"$ref":"urn:agent-bus:contract:common:1#/$defs/conversation_ref"},"boundary":{"enum":["project","role","workspace","approval","acknowledgement","restart","channel","ready","hand_polling","awaiting_prompt"]},"actor":{"enum":["agent","operator","none"]},"intent":{"oneOf":[{"type":"null"},{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/intent_id"},"state":{"type":"string"},"scope":{"oneOf":[{"type":"null"},{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"}},"required":["project","role"],"additionalProperties":false}]}},"required":["id","state","scope"],"additionalProperties":false}]},"session":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}]},"seat":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"}],"description":"The agent's name, when the session is bound to a seat (D135). Optional."},"choices":{"type":"array","items":{"type":"object","properties":{"label":{"type":"string"},"command":{"type":["string","null"]},"approver":{"enum":["agent","operator"]}},"required":["label","command","approver"],"additionalProperties":false},"description":"The entries the caller can run: each has a command (D134). A status entry without a command is in waits. Until every producer follows D134, a reader also accepts an entry whose command is null."},"waits":{"type":"array","description":"Status entries that carry no command, such as the server's wait entry, moved out of choices in this projection only (D134). They are shown as status lines and are never numbered. Absent when there is none.","items":{"type":"object","properties":{"message":{"type":"string"}},"required":["message"],"additionalProperties":false}},"full_roles":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/full_role"},"description":"Only at the project and role boundaries: the server's full roles, limited to the requested project and role when they were given. Possibly empty."},"instructions":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"digest":{"type":"string","pattern":"^[0-9a-f]{64}$"},"quoted":{"type":"string"}},"required":["project","role","digest","quoted"],"additionalProperties":false},"waited_seconds":{"type":"integer","minimum":0,"maximum":30},"next_command":{"type":["string","null"]}},"required":["conversation_ref","boundary","actor","intent","session","choices","waited_seconds","next_command"],"additionalProperties":false,"if":{"properties":{"boundary":{"enum":["hand_polling","awaiting_prompt"]}},"required":["boundary"]},"then":{"properties":{"next_command":{"type":"null"},"choices":{"maxItems":0}}}}`,
	"urn:agent-bus:contract:local.mcp-tools:1#/$defs/join_pair":   `{"description":"One project and role of a join.choices result. A copy of the pairs item of op.join.choices.response (slice 1), kept equal to it by a Go contract test.","type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"accepting":{"type":"boolean","description":"From the admission occupancy: holders and live reservations against the role's limit, which is reduced for a role with active commitments, and the project's seat maximum, and whether the agent's name would fit in 48 characters (D135)."},"reason":{"enum":["lead_taken","role_full","project_full","name_too_long","not_open"],"description":"Present exactly when accepting is false. not_open is reserved: no policy state produces it yet."}},"required":["project","role","accepting"],"if":{"properties":{"accepting":{"const":false}},"required":["accepting"]},"then":{"required":["reason"]},"else":{"properties":{"reason":false}},"additionalProperties":false}`,
}
