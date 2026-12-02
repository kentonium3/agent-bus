package wake

import (
	"bytes"
	"context"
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

type toolDescriptor struct {
	Operation    string          `json:"operation"`
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	InputSchema  json.RawMessage `json:"inputSchema"`
	OutputSchema json.RawMessage `json:"outputSchema"`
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

var advertisedTools, toolsByName, toolInputs, inputDefinitions = loadTools()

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
		tool.InputSchema = bundleSchema(tool.InputSchema, func(ref string, raw string) {
			var definition *toolInput
			decodeToolSchema([]byte(raw), &definition)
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
func bundleSchema(raw json.RawMessage, visit func(string, string)) json.RawMessage {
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
				pointer := strings.NewReplacer("~", "~0", "/", "~1").Replace(ref)
				node[key] = (&url.URL{Fragment: "/$defs/" + pointer}).String()
				if _, exists := defs[ref]; !exists {
					definition, ok := toolSchemaDefinitions[ref]
					if !ok {
						panic("missing tool schema: " + ref)
					}
					if visit != nil {
						visit(ref, definition)
					}
					var nested any
					decodeToolSchema([]byte(definition), &nested)
					defs[ref] = nested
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

type channelTools struct {
	client       toolClient
	conversation string

	mu           sync.Mutex
	live         context.Context
	presentation *presentedPolicy
	blocked      map[string]bool // In-flight or uncertain acknowledgements by intent.
}

func (t *channelTools) bind(ctx context.Context) {
	if t != nil {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.live = ctx
		t.presentation = nil
	}
}

func (t *channelTools) clearPresentation() {
	if t != nil {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.presentation = nil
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
	if name == acknowledgeTool && t != nil {
		reply, err = t.acknowledge(ctx, args)
	} else {
		reply, err = t.callBound(op, args)
	}
	return toolResult(op, reply, err), nil
}

func (t *channelTools) callBound(op string, args map[string]any) (cli.Reply, error) {
	if t == nil {
		return cli.Reply{}, contract.Refuse(contract.CodeNotMember)
	}
	t.mu.Lock()
	ctx := t.live
	t.mu.Unlock()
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
		case "force", "include_departed", "allow_not_wake_ready":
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
{"operation":"message.send","name":"message_send","description":"Send a message.","inputSchema":{"type":"object","properties":{"kind":{"enum":["question","progress","blocker","blocked","request","reply","response","note","proposal","decision","alert","instruction_changed"]},"to":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/address"},"minItems":1,"maxItems":32,"uniqueItems":true},"subject":{"$ref":"urn:agent-bus:contract:common:1#/$defs/subject_text"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"kind":{"enum":["question","progress","blocker","blocked","request","reply","response","note","proposal","decision","alert","instruction_changed"]},"to":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/address"},"minItems":1,"maxItems":32,"uniqueItems":true},"subject":{"$ref":"urn:agent-bus:contract:common:1#/$defs/subject_text"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"}},"required":["kind","to","body"],"additionalProperties":false},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.message.send.response:1"}]}},
{"operation":"message.reply","name":"message_reply","description":"Reply to a message.","inputSchema":{"type":"object","properties":{"reply_to":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"reply_to":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"}},"required":["reply_to","body"],"additionalProperties":false},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.message.reply.response:1"}]}},
{"operation":"message.read","name":"message_read","description":"Read the session inbox.","inputSchema":{"type":"object","properties":{"kind":{"enum":["request","question","progress","blocker","reply","note","proposal","decision","alert","instruction_changed"]},"limit":{"type":"integer","minimum":1,"maximum":200},"wait_seconds":{"type":"integer","minimum":0,"maximum":60},"after":{"type":"integer","minimum":0}},"required":[],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.message.read.response:1"}]}},
{"operation":"message.ack","name":"message_ack","description":"Acknowledge deliveries or advance the read cursor.","inputSchema":{"type":"object","properties":{"deliveries":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"maxItems":200,"uniqueItems":true},"cursor":{"type":"integer","minimum":0},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"deliveries":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"maxItems":200,"uniqueItems":true},"cursor":{"type":"integer","minimum":0}},"required":[],"additionalProperties":false,"anyOf":[{"required":["deliveries"],"properties":{"deliveries":{"minItems":1}}},{"required":["cursor"]}]},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.message.ack.response:1"}]}},
{"operation":"message.plan","name":"message_plan","description":"Read the message plan for an intent.","inputSchema":{"type":"object","properties":{"intent":{"type":"string","maxLength":64}},"required":["intent"],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.message.plan.response:1"}]}},
{"operation":"message.delivery","name":"message_delivery","description":"Read delivery state for a message.","inputSchema":{"type":"object","properties":{"message":{"type":"string","pattern":"^m-[0-9a-z]{26}$"}},"required":["message"],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.message.delivery.response:1"}]}},
{"operation":"message.reconcile","name":"message_reconcile","description":"Reconcile a delivery.","inputSchema":{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"facet":{"enum":["consumption"]},"outcome":{"enum":["done","safe_to_retry"]},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"facet":{"enum":["consumption"]},"outcome":{"enum":["done","safe_to_retry"]},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."}},"required":["delivery","facet","outcome","evidence"],"additionalProperties":false,"dependentRequired":{"effect_key":["evidence"],"reference":["evidence"]}},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.message.reconcile.response:1"}]}},
{"operation":"work.assign","name":"work_assign","description":"Assign work.","inputSchema":{"type":"object","properties":{"assignee":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"subject":{"$ref":"urn:agent-bus:contract:common:1#/$defs/subject_text"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"work_ref":{"type":"string","minLength":1,"maxLength":200},"allow_not_wake_ready":{"type":"boolean","description":"When true, the wake-readiness reasons (wake_not_ready, wake_stale, wake_unknown) do not make the assignee ineligible. Every other check still applies. Absent means false."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"assignee":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"subject":{"$ref":"urn:agent-bus:contract:common:1#/$defs/subject_text"},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"work_ref":{"type":"string","minLength":1,"maxLength":200},"allow_not_wake_ready":{"type":"boolean","description":"When true, the wake-readiness reasons (wake_not_ready, wake_stale, wake_unknown) do not make the assignee ineligible. Every other check still applies. Absent means false."}},"required":["assignee","subject","body"],"additionalProperties":false},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.work.assign.response:1"}]}},
{"operation":"work.begin","name":"work_begin","description":"Begin assigned work.","inputSchema":{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."}},"required":["delivery"],"additionalProperties":false,"dependentRequired":{"effect_key":["evidence"],"reference":["evidence"]}},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.work.begin.response:1"}]}},
{"operation":"work.finish","name":"work_finish","description":"Finish assigned work.","inputSchema":{"type":"object","properties":{"request":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"outcome":{"enum":["completed","failed"]},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"request":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"outcome":{"enum":["completed","failed"]},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"evidence":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."}},"required":["request","outcome","body"],"additionalProperties":false,"dependentRequired":{"effect_key":["evidence"],"reference":["evidence"]}},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.work.finish.response:1"}]}},
{"operation":"work.cancel","name":"work_cancel","description":"Cancel a work request.","inputSchema":{"type":"object","properties":{"request":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"force":{"const":true,"description":"Required unless the delivery is pending and was never begun (claim_epoch 0)."},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"request":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"force":{"const":true,"description":"Required unless the delivery is pending and was never begun (claim_epoch 0)."}},"required":["request"],"additionalProperties":false},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.work.cancel.response:1"}]}},
{"operation":"work.read","name":"work_read","description":"Read requested or assigned work.","inputSchema":{"type":"object","properties":{"view":{"enum":["requested","assigned"]}},"required":["view"],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.work.read.response:1"}]}},
{"operation":"project.roster","name":"project_roster","description":"Read the current project roster for a role.","inputSchema":{"type":"object","properties":{"role":{"type":"string","pattern":"^[a-z][a-z0-9-]{0,47}$"},"machine":{"type":"string","pattern":"^[a-z][a-z0-9-]{0,47}$"},"provider":{"enum":["claude_code","codex"]},"capability":{"type":"string","pattern":"^[a-z][a-z0-9-]{0,47}$"}},"required":["role"],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.project.roster.response:1"}]}},
{"operation":"session.status","name":"session_status","description":"Read session status.","inputSchema":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"session":{"type":"string","pattern":"^s-[0-9a-z]{26}$"},"include_departed":{"type":"boolean"}},"required":["project"],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.session.status.response:1"}]}},
{"operation":"governance.acknowledge","name":"governance_acknowledge","description":"Acknowledge the enrollment instructions presented on this channel.","inputSchema":{"type":"object","properties":{"intent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/intent_id"},"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"channel_nonce":{"type":"string","pattern":"^[A-Za-z0-9_-]{43}$"}},"required":["intent","digest","channel_nonce"],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.governance.acknowledge.response:1"}]}},
{"operation":"governance.inspect","name":"governance_inspect","description":"Inspect effective governance.","inputSchema":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"scope":{"$ref":"urn:agent-bus:contract:common:1#/$defs/acknowledgement_scope"}},"required":[],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.governance.inspect.response:1"}]}},
{"operation":"governance.status","name":"governance_status","description":"Read governance status.","inputSchema":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"}},"required":[],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.governance.status.response:1"}]}},
{"operation":"program.status","name":"program_status","description":"Read program status.","inputSchema":{"type":"object","properties":{"program":{"$ref":"urn:agent-bus:contract:common:1#/$defs/program_id"}},"required":["program"],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.program.status.response:1"}]}},
{"operation":"wake.configure","name":"wake_configure","description":"Declare wake preferences for the bound session.","inputSchema":{"type":"object","properties":{"conduct":{"enum":["silent","headlines","commentary"]},"wake":{"enum":["on","off"]},"wake_group_progress":{"type":"boolean"},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":[],"additionalProperties":false,"oneOf":[{"type":"object","properties":{"conduct":{"enum":["silent","headlines","commentary"]},"wake":{"enum":["on","off"]},"wake_group_progress":{"type":"boolean"}},"required":[],"additionalProperties":false,"minProperties":1},{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"}},"required":["attempt"],"additionalProperties":false}]},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.wake.configure.response:1"}]}},
{"operation":"wake.status","name":"wake_status","description":"Read wake preferences, presence and readiness.","inputSchema":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"include_departed":{"type":"boolean"}},"required":[],"additionalProperties":false},"outputSchema":{"type":"object","allOf":[{"$ref":"urn:agent-bus:contract:cli.wake.status.response:1"}]}}
]`

var toolSchemaDefinitions = map[string]string{
	"urn:agent-bus:contract:cli.governance.acknowledge.response:1":  `{"title":"agent-bus CLI result for governance.acknowledge, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"governance.acknowledge"},"code":{"enum":["ok","choice_required","state_conflict","not_found","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","session_expired","not_member","internal_error","retry_key_reused","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"intent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/intent_view"},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_view"},"acknowledgement":{"type":"object","properties":{"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"state":{"const":"current"},"acknowledged_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["digest","state","acknowledged_at"],"additionalProperties":false}},"required":["intent","session","acknowledgement"],"additionalProperties":false},{"type":"object","properties":{"scope":{"$ref":"urn:agent-bus:contract:common:1#/$defs/acknowledgement_scope"},"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"state":{"const":"current"},"acknowledged_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["scope","digest","state","acknowledged_at"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.governance.inspect.response:1":      `{"title":"governance.inspect result envelope, version 1","description":"Read effective policy for the authenticated session or the scope selected by the operator.","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"governance.inspect"},"code":{"enum":["ok","not_found","not_member","session_expired","request_invalid","request_too_large","method_not_allowed","unauthenticated","forbidden","busy","internal_error","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"scope":{"$ref":"urn:agent-bus:contract:common:1#/$defs/acknowledgement_scope"},"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"directives":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"}},"grants":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/grant"}}},"required":["project","role","scope","digest","directives","grants"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.governance.status.response:1":       `{"title":"governance.status result envelope, version 1","description":"Read the published revision and acknowledgement standing for a project.","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"governance.status"},"code":{"enum":["ok","not_found","not_member","session_expired","request_invalid","request_too_large","method_not_allowed","unauthenticated","forbidden","busy","internal_error","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"revision":{"type":"integer","minimum":1},"project_digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"sessions":{"type":"array","items":{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"standing":{"enum":["none","current","stale"]}},"required":["session","standing"],"additionalProperties":false}}},"required":["project","revision","project_digest","sessions"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.ack.response:1":             `{"title":"agent-bus CLI result for message.ack, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.ack"},"code":{"enum":["ok","unchanged","state_conflict","not_found","session_expired","not_member","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"effects":{"type":"array","items":{"allOf":[{"$ref":"urn:agent-bus:contract:common:1#/$defs/effect"},{"properties":{"kind":{"const":"delivery"},"target":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"result":{"enum":["applied","kept"]}}}]}},"cursor":{"type":"integer","minimum":0}},"required":["effects","cursor"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.delivery.response:1":        `{"title":"agent-bus CLI result for message.delivery, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.delivery"},"code":{"enum":["ok","not_found","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"message":{"oneOf":[{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_header"}]},"deliveries":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_detail"}}},"required":["message","deliveries"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.plan.response:1":            `{"title":"agent-bus CLI result for message.plan, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.plan"},"code":{"enum":["ok","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"intent":{"enum":["assign_work","finish_work","ask","report_progress","report_blocker","reply_discussion"]},"kind":{"$ref":"urn:agent-bus:contract:common:1#/$defs/kind"},"command":{"type":"string","maxLength":300},"scope_kind":{"const":"project"}},"required":["intent","kind","command","scope_kind"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.read.response:1":            `{"title":"agent-bus CLI result for message.read, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.read"},"code":{"enum":["ok","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"cursor":{"type":"integer","minimum":0},"items":{"type":"array","items":{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_view"},"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"}},"required":["delivery","message"],"additionalProperties":false}},"more":{"type":"boolean"}},"required":["cursor","items","more"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.reconcile.response:1":       `{"title":"agent-bus CLI result for message.reconcile, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.reconcile"},"code":{"enum":["ok","state_conflict","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_detail"}},"required":["delivery"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.reply.response:1":           `{"title":"agent-bus CLI result for message.reply, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.reply"},"code":{"enum":["ok","reply_target_invalid","session_expired","not_member","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","acknowledgement_required"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},"deliveries":{"type":"array","items":{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"recipient":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}},"required":["id","recipient"],"additionalProperties":false}}},"required":["message","deliveries"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.message.send.response:1":            `{"title":"agent-bus CLI result for message.send, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"message.send"},"code":{"enum":["ok","choice_required","recipient_unknown","role_vacant","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","acknowledgement_required"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},"deliveries":{"type":"array","items":{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"recipient":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}},"required":["id","recipient"],"additionalProperties":false}}},"required":["message","deliveries"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.program.status.response:1":          `{"title":"program.status result envelope, version 1","description":"Read the program and its member sessions’ acknowledgement standing.","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"program.status"},"code":{"enum":["ok","not_found","not_member","session_expired","request_invalid","request_too_large","method_not_allowed","unauthenticated","forbidden","busy","internal_error","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"program":{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/program_id"},"projects":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"minItems":1,"uniqueItems":true},"directives":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"}},"digest":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"revision":{"type":"integer","minimum":1}},"required":["id","projects","directives","digest","revision"],"additionalProperties":false},"sessions":{"type":"array","items":{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"standing":{"enum":["none","current","stale"]}},"required":["session","standing"],"additionalProperties":false}}},"required":["program","sessions"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.project.roster.response:1":          `{"title":"agent-bus CLI result for project.roster, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"project.roster"},"code":{"enum":["ok","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"observed_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"revision":{"type":"integer","minimum":1},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"eligible":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/candidate"}},"excluded":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/exclusion"}},"available":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/available_agent","description":"Each waiting entry reports the selection handle accepted by session.offer."}}},"required":["observed_at","revision","role","eligible","excluded","available"],"additionalProperties":false},{"type":"object","properties":{"observed_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"revision":{"type":"integer","minimum":1},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"available":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/operator_waiting_agent","description":"Each waiting entry reports the selection handle accepted by session.offer."}}},"required":["observed_at","revision","role","available"],"additionalProperties":false}]},"scope":{"required":["origin","project"]}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.session.status.response:1":          `{"title":"agent-bus CLI result for session.status, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"session.status"},"code":{"enum":["ok","not_found","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"sessions":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_status_item"}}},"required":["sessions"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.wake.configure.response:1":          `{"title":"wake.configure CLI result envelope, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"wake.configure"},"code":{"enum":["ok","unchanged","version_unsupported","retry_key_reused","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","busy","usage_invalid","credential_missing","insecure_endpoint","root_not_found","unsafe_location","interrupted","bus_unreachable","outcome_unknown"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/configure_result"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.wake.status.response:1":             `{"title":"wake.status CLI result envelope, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"wake.status"},"code":{"enum":["ok","not_found","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","busy","usage_invalid","credential_missing","insecure_endpoint","root_not_found","unsafe_location","interrupted","bus_unreachable","response_invalid","redirect_refused","response_too_large"]},"attempt":false,"checks":false,"replayed":false}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/status_result"}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.assign.response:1":             `{"title":"agent-bus CLI result for work.assign, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.assign"},"code":{"enum":["ok","state_conflict","recipient_unknown","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","acknowledgement_required"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},"delivery":{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"recipient":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}},"required":["id","recipient"],"additionalProperties":false},"obligation":{"$ref":"urn:agent-bus:contract:common:1#/$defs/obligation_view"},"effects":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/effect"}}},"required":["message","delivery","obligation","effects"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.begin.response:1":              `{"title":"agent-bus CLI result for work.begin, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.begin"},"code":{"enum":["ok","unchanged","state_conflict","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","acknowledgement_required"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_detail"},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_view"},"current":{"oneOf":[{"type":"null"},{"type":"object","properties":{"consumption":{"$ref":"urn:agent-bus:contract:common:1#/$defs/consumption"},"claim_epoch":{"$ref":"urn:agent-bus:contract:common:1#/$defs/epoch"},"holder":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}]}},"required":["consumption","claim_epoch","holder"],"additionalProperties":false}]}},"required":["delivery","session","current"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.cancel.response:1":             `{"title":"agent-bus CLI result for work.cancel, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.cancel"},"code":{"enum":["ok","state_conflict","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"obligation":{"$ref":"urn:agent-bus:contract:common:1#/$defs/obligation_view"},"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_detail"},"effects":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/effect"}}},"required":["obligation","delivery","effects"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.finish.response:1":             `{"title":"agent-bus CLI result for work.finish, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.finish"},"code":{"enum":["ok","state_conflict","not_found","session_expired","not_member","forbidden","request_invalid","request_too_large","version_unsupported","method_not_allowed","unauthenticated","internal_error","retry_key_reused","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy","acknowledgement_required"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"oneOf":[{"type":"object","properties":{"reply":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_view"},"obligation":{"$ref":"urn:agent-bus:contract:common:1#/$defs/obligation_view"},"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_view"}},"required":["reply","obligation","delivery"],"additionalProperties":false},{"$ref":"urn:agent-bus:contract:common:1#/$defs/discard_result"}]}}},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:cli.work.read.response:1":               `{"title":"agent-bus CLI result for work.read, version 1","allOf":[{"$ref":"urn:agent-bus:contract:envelope:1"},{"properties":{"operation":{"const":"work.read"},"code":{"enum":["ok","session_expired","not_member","request_invalid","request_too_large","method_not_allowed","unauthenticated","internal_error","forbidden","usage_invalid","confirmation_required","interrupted","credential_missing","insecure_endpoint","root_not_found","unsafe_location","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","prerequisite_missing","busy"]}}},{"if":{"properties":{"status":{"const":"ok"}},"required":["status"]},"then":{"properties":{"data":{"type":"object","properties":{"obligations":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/obligation_view"}}},"required":["obligations"],"additionalProperties":false}},"required":["scope"]},"else":{"properties":{"data":{"$ref":"urn:agent-bus:contract:common:1#/$defs/refusal_data"}}}}]}`,
	"urn:agent-bus:contract:common:1#/$defs/abs_path":               `{"type":"string","maxLength":4096,"pattern":"^/[^\\r\\n  ]*$"}`,
	"urn:agent-bus:contract:common:1#/$defs/acknowledgement_scope":  `{"type":"string","pattern":"^(project|program:[a-z0-9][a-z0-9-]{0,63})$"}`,
	"urn:agent-bus:contract:common:1#/$defs/address":                `{"type":"string","pattern":"^(s-[0-9a-z]{26}|role:[a-z][a-z0-9-]{0,47})$"}`,
	"urn:agent-bus:contract:common:1#/$defs/agent_id":               `{"type":"string","pattern":"^a-[0-9a-z]{26}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/agent_view":             `{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/agent_id"},"machine":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"provider":{"$ref":"urn:agent-bus:contract:common:1#/$defs/provider"},"model":{"type":"string","pattern":"^[A-Za-z0-9._-]{1,64}$"},"capabilities_declared":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/capability_declared"},"maxItems":16,"uniqueItems":true},"registered_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["id","machine","provider","model","capabilities_declared","registered_at"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/attempt_ref":            `{"type":"string","pattern":"^[a-z0-9]{6,16}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/available_agent":        `{"type":"object","properties":{"agent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/agent_view"},"waiting_since":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"selection":{"$ref":"urn:agent-bus:contract:common:1#/$defs/roster_selection"}},"required":["agent","waiting_since"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/backend":                `{"enum":["terminal","hosted"]}`,
	"urn:agent-bus:contract:common:1#/$defs/candidate":              `{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"agent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/agent_view"},"state":{"enum":["idle","working"]},"lease_deadline":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"open_work":{"type":"integer","minimum":0},"capacity_available":{"type":"integer","minimum":0},"idle_since":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}]},"readiness":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/readiness_view"}]},"seat":{"oneOf":[{"type":"null"},{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"state":{"enum":["vacant","starting","ready","paused","uncertain"]}},"required":["id","state"],"additionalProperties":false}]}},"required":["session","agent","state","lease_deadline","open_work","capacity_available","idle_since","readiness","seat"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/capability_declared":    `{"type":"string","pattern":"^[a-z][a-z0-9-]{0,47}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/choice":                 `{"type":"object","properties":{"number":{"type":"integer","minimum":1},"label":{"type":"string","maxLength":200},"command":{"type":["string","null"],"maxLength":400},"approver":{"enum":["agent","operator"]}},"required":["number","label","command","approver"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/consumption":            `{"enum":["pending","leased","stalled","acknowledged","withdrawn"]}`,
	"urn:agent-bus:contract:common:1#/$defs/conversation_ref":       `{"type":"string","pattern":"^[A-Za-z0-9._:-]{1,128}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/delivery_detail":        `{"oneOf":[{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"recipient":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"consumption":{"$ref":"urn:agent-bus:contract:common:1#/$defs/consumption"},"handover":{"$ref":"urn:agent-bus:contract:common:1#/$defs/handover"},"claim_epoch":{"$ref":"urn:agent-bus:contract:common:1#/$defs/epoch"},"handover_epoch":{"$ref":"urn:agent-bus:contract:common:1#/$defs/epoch"},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"evidence":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/evidence"}},"external_effect":{"oneOf":[{"type":"null"},{"const":"unknown"}]},"updated_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["id","message","recipient","consumption","handover","claim_epoch","handover_epoch","effect_key","evidence","external_effect","updated_at"],"additionalProperties":false},{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"message":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"recipient":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"consumption":{"$ref":"urn:agent-bus:contract:common:1#/$defs/consumption"},"handover":{"$ref":"urn:agent-bus:contract:common:1#/$defs/handover"},"claim_epoch":{"$ref":"urn:agent-bus:contract:common:1#/$defs/epoch"},"handover_epoch":{"$ref":"urn:agent-bus:contract:common:1#/$defs/epoch"},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"external_effect":{"oneOf":[{"type":"null"},{"const":"unknown"}]},"updated_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["id","message","recipient","consumption","handover","claim_epoch","handover_epoch","effect_key","external_effect","updated_at"],"additionalProperties":false,"description":"Receipt metadata only: the view a caller who is not a party to the delivery gets (R-36)."}]}`,
	"urn:agent-bus:contract:common:1#/$defs/delivery_id":            `{"type":"string","pattern":"^d-[0-9a-z]{26}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/delivery_view":          `{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"consumption":{"$ref":"urn:agent-bus:contract:common:1#/$defs/consumption"},"handover":{"$ref":"urn:agent-bus:contract:common:1#/$defs/handover"}},"required":["id","consumption","handover"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/discard_result":         `{"type":"object","properties":{"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"},"effects":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/effect"},"minItems":1,"maxItems":1}},"required":["attempt","effects"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/effect":                 `{"type":"object","properties":{"kind":{"enum":["session_record","access","addressed_mail","work_claim","attempt","credential","message","delivery","obligation","registration_key"]},"target":{"type":"string","minLength":1},"result":{"enum":["will_apply","will_keep","applied","kept","not_attempted","unknown"]}},"required":["kind","target","result"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/epoch":                  `{"type":"integer","minimum":0}`,
	"urn:agent-bus:contract:common:1#/$defs/evidence":               `{"type":"object","properties":{"kind":{"enum":["provider_received","provider_rejected","provider_idempotent","holder_no_effect","destination_absent","destination_idempotent","recovered_result"]},"effect_key":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256"},"note":{"type":"string","maxLength":2000},"reference":{"type":"string","minLength":1,"maxLength":200,"description":"The destination's own record under this effect key: its receipt or job id. Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose outcome is failed, the destination's failure receipt (R-11)."}},"required":["kind"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/exclusion":              `{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"reasons":{"type":"array","items":{"enum":["lease_expired","wake_not_ready","wake_stale","wake_unknown","seat_paused","no_capacity","requirement_unmet","acknowledgement_not_current"]},"minItems":1}},"required":["session","reasons"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/grant":                  `{"enum":["send","respond","assign","roster","remove","work","observe","wake","reconcile"]}`,
	"urn:agent-bus:contract:common:1#/$defs/handover":               `{"enum":["not_handed","handing","handed","handover_uncertain"]}`,
	"urn:agent-bus:contract:common:1#/$defs/intent_id":              `{"type":"string","pattern":"^j-[0-9a-z]{26}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/intent_view":            `{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/intent_id"},"state":{"enum":["available","offered","choosing_workspace","awaiting_approval","awaiting_acknowledgement","joined","cancelled","expired","superseded"]},"scope":{"oneOf":[{"type":"null"},{"type":"object","properties":{"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"}},"required":["project","role"],"additionalProperties":false}]},"deadline":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"launch_id":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/launch_id"}]}},"required":["id","state","scope","deadline","launch_id"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/kind":                   `{"enum":["request","question","progress","blocker","reply","note","proposal","decision","alert","instruction_changed"]}`,
	"urn:agent-bus:contract:common:1#/$defs/launch_id":              `{"type":"string","pattern":"^l-[0-9a-z]{26}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/message_header":         `{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"sequence":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sequence"},"conversation":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"kind":{"$ref":"urn:agent-bus:contract:common:1#/$defs/kind"},"sender":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sender"},"to":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/address"}},"reply_to":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"}]},"outcome":{"oneOf":[{"type":"null"},{"enum":["completed","failed","cancelled"]}]},"work_ref":{"oneOf":[{"type":"null"},{"type":"string","maxLength":200}]},"alert":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:event.alert:1"}]},"created_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["id","sequence","conversation","kind","sender","to","reply_to","outcome","work_ref","alert","created_at"],"additionalProperties":false,"description":"A message without its subject and body: what a non-party (the operator, or a roster reader that is neither sender nor recipient) sees in message.delivery (XV-07, ARCH-02)."}`,
	"urn:agent-bus:contract:common:1#/$defs/message_id":             `{"type":"string","pattern":"^m-[0-9a-z]{26}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/message_view":           `{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"sequence":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sequence"},"conversation":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"kind":{"$ref":"urn:agent-bus:contract:common:1#/$defs/kind"},"sender":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sender"},"to":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/address"}},"subject":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/subject_text"}]},"body":{"$ref":"urn:agent-bus:contract:common:1#/$defs/text"},"reply_to":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"}]},"outcome":{"oneOf":[{"type":"null"},{"enum":["completed","failed","cancelled"]}]},"work_ref":{"oneOf":[{"type":"null"},{"type":"string","maxLength":200}]},"alert":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:event.alert:1"}]},"created_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}},"required":["id","sequence","conversation","kind","sender","to","subject","body","reply_to","outcome","work_ref","alert","created_at"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/obligation_view":        `{"type":"object","properties":{"request":{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"},"assignee":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"requester":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"state":{"enum":["open","completed","failed","cancelled"]},"reply":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"}]},"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_view"}},"required":["request","assignee","requester","state","reply","delivery"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/operator_waiting_agent": `{"type":"object","properties":{"agent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/agent_view"},"waiting_since":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"selection":{"$ref":"urn:agent-bus:contract:common:1#/$defs/roster_selection"}},"required":["agent","waiting_since","selection"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/origin":                 `{"type":"string","pattern":"^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$"}`,
	"urn:agent-bus:contract:common:1#/$defs/program_id":             `{"type":"string","pattern":"^[a-z0-9][a-z0-9-]{0,63}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/provider":               `{"enum":["claude_code","codex"]}`,
	"urn:agent-bus:contract:common:1#/$defs/readiness_view":         `{"type":"object","properties":{"value":{"enum":["ready","not_ready"]},"observed_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"received_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"fresh":{"type":"boolean"}},"required":["value","observed_at","received_at","fresh"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/refusal_data":           `{"oneOf":[{"type":"null"},{"type":"object","properties":{"pointer":{"type":"string","maxLength":200},"header":{"enum":["Idempotency-Key","Content-Type","Authorization"]},"reason":{"enum":["missing","type","format","unknown_member","duplicate_member","case_folded","not_json","not_allowed","kind_not_allowed","unknown_intent","self_address","membership_changed","duplicate_item","content_type"]},"limit_bytes":{"type":"integer","minimum":1},"supported":{"type":"array","items":{"type":"string"}},"choices":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/choice"}},"intent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/intent_view"},"reasons":{"type":"array","items":{"enum":["lease_expired","wake_not_ready","wake_stale","wake_unknown","seat_paused","no_capacity","requirement_unmet","acknowledgement_not_current"]}},"valid_kinds":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/kind"}},"valid_intents":{"type":"array","items":{"type":"string"}},"capability":{"enum":["send","respond","assign","roster","remove","work","observe","wake","reconcile","operator","session","base","lead"]},"minimum":{"type":["string","null"],"maxLength":64,"description":"The lowest accepted version of data.program; null when the program is absent."},"path":{"type":"string","maxLength":4096},"role":{"enum":["root","store","attempts","retry_key_file","config","bearer_store","output_file","launch_account","workspace"]},"seat":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"bucket":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"family":{"type":"string","pattern":"^[a-z][a-z_]{0,47}$"},"from_version":{"type":"integer","minimum":0},"program":{"type":"string","maxLength":200},"effects":{"type":"array","items":{"$ref":"urn:agent-bus:contract:common:1#/$defs/effect"}},"current":{"$ref":"urn:agent-bus:contract:common:1#/$defs/seat_view"},"launch":{"$ref":"urn:agent-bus:contract:common:1#/$defs/reservation_view"},"own_reservation":{"type":"boolean"}},"required":[],"additionalProperties":false}]}`,
	"urn:agent-bus:contract:common:1#/$defs/reservation_view":       `{"type":"object","properties":{"launch_id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/launch_id"},"conversation_ref":{"$ref":"urn:agent-bus:contract:common:1#/$defs/conversation_ref"},"mode":{"enum":["new","resume"]},"reserved_at":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"join_deadline":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"dispatch":{"enum":["outstanding","completed","abandoned","unknown"]},"process":{"enum":["alive","absent","unknown"]}},"required":["launch_id","conversation_ref","mode","reserved_at","join_deadline","dispatch","process"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/roster_selection":       `{"type":"string","minLength":1,"maxLength":128,"pattern":"^[A-Za-z0-9_-]+$","description":"Opaque selection handle for a waiting intent returned by project.roster."}`,
	"urn:agent-bus:contract:common:1#/$defs/seat_view":              `{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"machine":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"backend":{"$ref":"urn:agent-bus:contract:common:1#/$defs/backend"},"provider":{"$ref":"urn:agent-bus:contract:common:1#/$defs/provider"},"workspace":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/abs_path"}]},"state":{"enum":["vacant","starting","ready","paused","uncertain","retired"]},"hold":{"type":"boolean"},"hold_epoch":{"$ref":"urn:agent-bus:contract:common:1#/$defs/epoch"},"reservation":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/reservation_view"}]},"bound_session":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"}]},"readiness":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/readiness_view"}]}},"required":["id","project","role","machine","backend","provider","workspace","state","hold","hold_epoch","reservation","bound_session","readiness"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/sender":                 `{"oneOf":[{"type":"object","properties":{"kind":{"const":"session"},"agent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/agent_id"},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"}},"required":["kind","agent","session","role"],"additionalProperties":false},{"type":"object","properties":{"kind":{"const":"system"},"component":{"enum":["manager","governance"]}},"required":["kind","component"],"additionalProperties":false}]}`,
	"urn:agent-bus:contract:common:1#/$defs/sequence":               `{"type":"integer","minimum":1}`,
	"urn:agent-bus:contract:common:1#/$defs/session_id":             `{"type":"string","pattern":"^s-[0-9a-z]{26}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/session_status_item":    `{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"agent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/agent_id"},"conversation_ref":{"$ref":"urn:agent-bus:contract:common:1#/$defs/conversation_ref"},"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"state":{"enum":["idle","working","gone","left","retired"]},"presence":{"enum":["idle","working"]},"lease_deadline":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"retire_deadline":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}]},"incarnation":{"type":"integer","minimum":1},"seat":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"}]},"last_notified_at":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}]},"readiness":{"oneOf":[{"$ref":"urn:agent-bus:contract:common:1#/$defs/readiness_view"},{"type":"object","properties":{"value":{"type":"null"},"observed_at":{"type":"null"},"received_at":{"type":"null"},"fresh":{"const":false}},"required":["value","observed_at","received_at","fresh"],"additionalProperties":false}],"description":"Present only for the authenticated session itself."}},"required":["id","agent","conversation_ref","project","role","state","presence","lease_deadline","retire_deadline","incarnation","seat","last_notified_at"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/session_view":           `{"type":"object","properties":{"id":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"agent":{"$ref":"urn:agent-bus:contract:common:1#/$defs/agent_id"},"conversation_ref":{"$ref":"urn:agent-bus:contract:common:1#/$defs/conversation_ref"},"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"state":{"enum":["idle","working","gone","left","retired"]},"presence":{"enum":["idle","working"]},"lease_deadline":{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},"retire_deadline":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}]},"incarnation":{"type":"integer","minimum":1},"seat":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"}]},"last_notified_at":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"}]}},"required":["id","agent","conversation_ref","project","role","state","presence","lease_deadline","retire_deadline","incarnation","seat","last_notified_at"],"additionalProperties":false}`,
	"urn:agent-bus:contract:common:1#/$defs/sha256":                 `{"type":"string","pattern":"^[0-9a-f]{64}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/slug":                   `{"type":"string","pattern":"^[a-z][a-z0-9-]{0,47}$"}`,
	"urn:agent-bus:contract:common:1#/$defs/subject_text":           `{"type":"string","minLength":1,"maxLength":200}`,
	"urn:agent-bus:contract:common:1#/$defs/text":                   `{"type":"string","minLength":1,"maxLength":65536}`,
	"urn:agent-bus:contract:common:1#/$defs/time":                   `{"type":"string","pattern":"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\\.[0-9]{3}Z$"}`,
	"urn:agent-bus:contract:envelope:1":                             `{"title":"Result envelope, version 1","type":"object","required":["schema_version","operation","status","code","message","data","next_step","warnings","exclusions"],"properties":{"schema_version":{"const":1},"operation":{"type":"string","pattern":"^[a-z][a-z0-9_]*(\\.[a-z][a-z0-9_]*)+$"},"status":{"enum":["ok","refused","uncertain"]},"code":{"enum":["ok","unchanged","restart_required","usage_invalid","request_invalid","request_too_large","version_unsupported","method_not_allowed","unsupported","confirmation_required","interrupted","credential_missing","insecure_endpoint","unauthenticated","session_expired","forbidden","not_member","root_not_found","not_found","state_conflict","retry_key_reused","busy","recipient_unknown","role_vacant","reply_target_invalid","approval_required","approval_stale","acknowledgement_required","prerequisite_missing","unsafe_location","record_corrupt","migration_required","downgrade_refused","no_previous_release","previous_release_incomplete","release_invalid","release_untrusted","staging_failed","staging_io_failed","update_incomplete","post_switch_check_failed","rollback_unverified","source_unreachable","choice_required","outcome_unknown","bus_unreachable","response_invalid","redirect_refused","response_too_large","could_not_check","operator_stopped","channel_not_ready","internal_error"]},"message":{"type":"string","maxLength":300},"data":{"type":["object","null"]},"next_step":{"oneOf":[{"type":"null"},{"type":"object","properties":{"text":{"type":"string","maxLength":300},"command":{"type":["string","null"],"maxLength":300}},"required":["text","command"],"additionalProperties":false}]},"warnings":{"type":"array","items":{"type":"object","properties":{"code":{"enum":["kind_synonym","no_eligible_candidate","scope_not_found","seat_state_changed","wake_not_observed"]},"message":{"type":"string","maxLength":300}},"required":["code","message"],"additionalProperties":false,"allOf":[{"if":{"properties":{"code":{"const":"scope_not_found"}}},"then":{"properties":{"message":{"const":"The requested project or role is not available; choose from the listed choices."}}}},{"if":{"properties":{"code":{"const":"kind_synonym"}}},"then":{"properties":{"message":{"const":"The kind was given as a synonym and was recorded under its canonical name."}}}},{"if":{"properties":{"code":{"const":"wake_not_observed"}}},"then":{"properties":{"message":{"const":"No wake readiness has been observed for this session yet. Check project.roster for wake readiness before assigning wake-dependent work."}}}},{"if":{"properties":{"code":{"const":"seat_state_changed"}}},"then":{"properties":{"message":{"const":"The seat's current state differs from the original result."}}}},{"if":{"properties":{"code":{"const":"no_eligible_candidate"}}},"then":{"properties":{"message":{"const":"No candidate is eligible; refresh the roster, recruit, or defer the work."}}}}]}},"exclusions":{"type":"array","maxItems":0},"checks":{"type":"array","items":{"type":"object","properties":{"name":{"type":"string"},"result":{"enum":["true","false","could_not_check"]},"code":{"type":["string","null"]}},"required":["name","result","code"],"additionalProperties":false}},"scope":{"type":"object","properties":{"origin":{"$ref":"urn:agent-bus:contract:common:1#/$defs/origin"},"project":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"seat":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"root_sha256":{"$ref":"urn:agent-bus:contract:common:1#/$defs/sha256","description":"The SHA-256 of the --root path as given: an unverified path is never echoed (WP17 XV-21)."}},"required":[],"additionalProperties":false},"replayed":{"const":true},"attempt":{"$ref":"urn:agent-bus:contract:common:1#/$defs/attempt_ref"},"retry_after_seconds":{"type":"integer","minimum":1}},"additionalProperties":false,"allOf":[{"if":{"properties":{"code":{"const":"ok"}},"required":["code"]},"then":{"properties":{"status":{"const":"ok"},"message":{"const":"The operation completed."},"next_step":{"type":"null"}}}},{"if":{"properties":{"code":{"const":"unchanged"}},"required":["code"]},"then":{"properties":{"status":{"const":"ok"},"message":{"const":"Already in the requested state; nothing changed."},"next_step":{"type":"null"}}}},{"if":{"properties":{"code":{"const":"usage_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The command line is not valid for this command."},"next_step":{"type":"object","properties":{"text":{"const":"agent-bus <command> --help for a resolved command path; agent-bus --help when the command is unresolved."}}}}}},{"if":{"properties":{"code":{"const":"request_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The request does not match its schema."},"next_step":{"type":"object","properties":{"text":{"const":"Correct the member named by data.pointer, then send again."}}}}}},{"if":{"properties":{"code":{"const":"request_too_large"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The request exceeds the size limit."},"next_step":{"type":"object","properties":{"text":{"const":"Reduce the request below data.limit_bytes."}}}}}},{"if":{"properties":{"code":{"const":"version_unsupported"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The contract or record version is not supported here."},"next_step":{"type":"object","properties":{"text":{"const":"Update the older of client and server to the same release."}}}}}},{"if":{"properties":{"code":{"const":"method_not_allowed"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The route does not accept this method."},"next_step":{"type":"object","properties":{"text":{"const":"Use a method listed in the Allow header."}}}}}},{"if":{"properties":{"code":{"const":"unsupported"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"This build does not support the requested option, platform or provider."},"next_step":{"type":"object","properties":{"text":{"const":"Choose a supported value from data.supported."}}}}}},{"if":{"properties":{"code":{"const":"confirmation_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"This change needs confirmation, and none could be asked for."},"next_step":{"type":"object","properties":{"text":{"const":"Review the preview with --dry-run, then re-run with --confirm."}}}}}},{"if":{"properties":{"code":{"const":"interrupted"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"Interrupted before any request was sent; nothing changed."},"next_step":{"type":"object","properties":{"text":{"const":"Run the command again."}}}}}},{"if":{"properties":{"code":{"const":"credential_missing"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"No credential is provisioned for this bus."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the operator to provision a credential, then run setup."}}}}}},{"if":{"properties":{"code":{"const":"insecure_endpoint"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The bus origin failed TLS, trust-root or name checks; no credential was sent."},"next_step":{"type":"object","properties":{"text":{"const":"Check the configured origin and trust root with the operator."}}}}}},{"if":{"properties":{"code":{"const":"unauthenticated"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The credential is not valid for this bus."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the operator for a current credential."}}}}}},{"if":{"properties":{"code":{"const":"session_expired"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The session's lease has ended."},"next_step":{"type":"object","properties":{"text":{"const":"Join again."}}}}}},{"if":{"properties":{"code":{"const":"forbidden"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The credential does not allow this action on this resource."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the operator or lead for the capability in data.capability."}}}}}},{"if":{"properties":{"code":{"const":"not_member"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The session is not a member of this conversation."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the project lead to add this session, then send again."}}}}}},{"if":{"properties":{"code":{"const":"root_not_found"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"No bus root exists at the path examined."},"next_step":{"type":"object","properties":{"text":{"const":"Check --root against scope.root_sha256, the SHA-256 of the path given; initialise a new root with setup."}}}}}},{"if":{"properties":{"code":{"const":"not_found"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The named object does not exist in the scope examined."},"next_step":{"type":"object","properties":{"text":{"const":"List the scope with the matching read command and check the id."}}}}}},{"if":{"properties":{"code":{"const":"state_conflict"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The object's current state does not allow this change."},"next_step":{"type":"object","properties":{"text":{"const":"Read the current state, decide, and send a new request."}}}}}},{"if":{"properties":{"code":{"const":"retry_key_reused"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"This retry key was already used for a different request."},"next_step":{"type":"object","properties":{"text":{"const":"Send the new request with a new retry key."}}}}}},{"if":{"properties":{"code":{"const":"busy"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"Another operation holds this resource."},"next_step":{"type":"object","properties":{"text":{"const":"Retry after retry_after_seconds."}}}}}},{"if":{"properties":{"code":{"const":"recipient_unknown"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A recipient is not known in this conversation."},"next_step":{"type":"object","properties":{"text":{"const":"List the conversation's members and correct the recipient."}}}}}},{"if":{"properties":{"code":{"const":"role_vacant"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"No session currently holds the addressed role."},"next_step":{"type":"object","properties":{"text":{"const":"Address the lead, or wait for the role to be assigned."}}}}}},{"if":{"properties":{"code":{"const":"reply_target_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The reply refers to a request that is unknown, closed or not addressed to the caller."},"next_step":{"type":"object","properties":{"text":{"const":"Read the conversation and reply to an open request."}}}}}},{"if":{"properties":{"code":{"const":"approval_stale"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The approval does not match the current plan."},"next_step":{"type":"object","properties":{"text":{"const":"Plan again and ask for a fresh approval."}}}}}},{"if":{"properties":{"code":{"const":"acknowledgement_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The current instructions must be acknowledged before this write."},"next_step":{"type":"object","properties":{"text":{"const":"Inspect the current instructions with agent-bus governance inspect, then acknowledge them."}}}}}},{"if":{"properties":{"code":{"const":"prerequisite_missing"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A required program is missing or below its minimum version."},"next_step":{"type":"object","properties":{"text":{"const":"Install data.program at version data.minimum or later."}}},"data":{"type":"object","required":["program","minimum"]}}}},{"if":{"properties":{"code":{"const":"unsafe_location"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A path is not safe to use: ownership, permissions, link or location."},"next_step":{"type":"object","properties":{"text":{"const":"Repair or move data.path, then re-run."}}}}}},{"if":{"properties":{"code":{"const":"record_corrupt"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A stored record failed validation at its own version."},"next_step":{"type":"object","properties":{"text":{"const":"Stop writing; inspect, then restore the record from backup."}}}}}},{"if":{"properties":{"code":{"const":"migration_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"Stored records are at another version."},"next_step":{"type":"object","properties":{"text":{"const":"Run the migration for data.from_version."}}}}}},{"if":{"properties":{"code":{"const":"choice_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"A decision is needed before this can go ahead; no session or launch was created."},"next_step":{"type":"object","properties":{"text":{"const":"Re-run with one of the commands in data.choices."}}}}}},{"if":{"properties":{"code":{"const":"outcome_unknown"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"The request was sent and its outcome is not known."},"next_step":{"type":"object","properties":{"text":{"const":"Re-run the same command with --attempt <attempt>."}}}}}},{"if":{"properties":{"code":{"const":"bus_unreachable"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"The bus could not be reached; nothing was checked."},"next_step":{"type":"object","properties":{"text":{"const":"Check the bus is running at the configured origin, then retry."}}}}}},{"if":{"properties":{"code":{"const":"response_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"The bus's reply was not a valid envelope."},"next_step":{"type":"object","properties":{"text":{"const":"Check that client and server are the same release; report if they are."}}}}}},{"if":{"properties":{"code":{"const":"redirect_refused"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The bus answered a read with a redirect, which the client never follows."},"next_step":{"type":"object","properties":{"text":{"const":"Check the configured origin."}}}}}},{"if":{"properties":{"code":{"const":"response_too_large"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The reply exceeds the client's read limit."},"next_step":{"type":"object","properties":{"text":{"const":"Narrow the read with --limit."}}}}}},{"if":{"properties":{"code":{"const":"could_not_check"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"A check this result depends on could not run."},"next_step":{"type":"object","properties":{"text":{"const":"Run the inspect command in next_step.command, then retry."}}}}}},{"if":{"properties":{"code":{"const":"internal_error"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"An internal fault interrupted the operation; its outcome is unverified."},"next_step":{"type":"object","properties":{"text":{"const":"Inspect state before retrying any write; report with the operation."}}}}}},{"if":{"properties":{"code":{"const":"restart_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"ok"},"message":{"const":"Applied and verified; it takes effect after a restart."},"next_step":{"type":"object"}},"oneOf":[{"properties":{"next_step":{"properties":{"text":{"const":"Run the restart command in next_step.command."},"command":{"type":"string","minLength":1}}}}},{"properties":{"next_step":{"properties":{"text":{"const":"Run the restart command in data.restart.command."},"command":{"type":"null"}}},"data":{"type":"object","required":["restart"],"properties":{"restart":{"type":"object","required":["command"],"properties":{"command":{"type":"string","minLength":301}}}}}}}]}},{"if":{"properties":{"code":{"const":"approval_required"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"This plan needs operator approval."},"next_step":{"type":"object","properties":{"text":{"const":"Ask the operator to approve the plan digest in data.plan."}}}}}},{"if":{"properties":{"code":{"const":"downgrade_refused"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The target is older than the current release or its rollback floor."},"next_step":{"type":"object","properties":{"text":{"const":"Choose a release at or above data.floor."}}}}}},{"if":{"properties":{"code":{"const":"no_previous_release"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"There is no previous release to roll back to."},"next_step":{"type":"object","properties":{"text":{"const":"none needed; the current release stays active."}}}}}},{"if":{"properties":{"code":{"const":"previous_release_incomplete"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The previous release is incomplete and cannot be restored."},"next_step":{"type":"object","properties":{"text":{"const":"Update to a complete release instead of rolling back."}}}}}},{"if":{"properties":{"code":{"const":"release_invalid"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The release package failed verification."},"next_step":{"type":"object","properties":{"text":{"const":"Fetch the release again from its source; do not bypass verification."}}}}}},{"if":{"properties":{"code":{"const":"release_untrusted"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The release's digest does not match the operator's pin."},"next_step":{"type":"object","properties":{"text":{"const":"Check the pin with the release's publisher out of band; do not bypass it."}}}}}},{"if":{"properties":{"code":{"const":"staging_failed"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The staged release failed verification; the current release is untouched."},"next_step":{"type":"object","properties":{"text":{"const":"Report it; the incomplete release is kept aside for inspection."}}}}}},{"if":{"properties":{"code":{"const":"staging_io_failed"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The new release could not be written while staging; the current release is untouched."},"next_step":{"type":"object","properties":{"text":{"const":"Fix the cause in data.reason, then update again."}}}}}},{"if":{"properties":{"code":{"const":"update_incomplete"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"Part of the update was applied and the operation stopped."},"next_step":{"type":"object","properties":{"text":{"const":"Re-run the identical command; it resumes the operation in data.operation_id."}}}}}},{"if":{"properties":{"code":{"const":"post_switch_check_failed"}},"required":["code"]},"then":{"properties":{"status":{"const":"refused"},"message":{"const":"The new release failed its check; the state before the update was restored and verified."},"next_step":{"type":"object","properties":{"text":{"const":"Report it; the failed release is kept aside for inspection."}}}}}},{"if":{"properties":{"code":{"const":"rollback_unverified"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"A rollback ran but did not finish or could not be verified."},"next_step":{"type":"object","properties":{"text":{"const":"Inspect the active release. If data.reason is interrupted or store_busy, re-run the identical command to finish the rollback. If it is snapshot_unusable, repair the snapshot, then re-run. If it is store_written, apply a forward fix."}}}}}},{"if":{"properties":{"code":{"const":"source_unreachable"}},"required":["code"]},"then":{"properties":{"status":{"const":"uncertain"},"message":{"const":"The release source could not be checked."},"next_step":{"type":"object","properties":{"text":{"const":"Check the source is reachable, then run the check again."}}}}}},{"if":{"properties":{"code":{"const":"busy"}},"required":["code"]},"then":{"required":["retry_after_seconds"]}},{"if":{"required":["retry_after_seconds"]},"then":{"required":["code"],"properties":{"code":{"const":"busy"}}}}]}`,
	"urn:agent-bus:contract:event.alert:1":                          `{"title":"Alert event carried by a message of kind alert, version 1","type":"object","properties":{"rule":{"enum":["delivery_stalled","handover_uncertain","not_begun"],"description":"handover_uncertain is reserved for the deferred handover facet and is never raised in slice 1."},"delivery":{"$ref":"urn:agent-bus:contract:common:1#/$defs/delivery_id"},"request":{"oneOf":[{"type":"null"},{"$ref":"urn:agent-bus:contract:common:1#/$defs/message_id"}]},"episode":{"type":"integer","minimum":1,"description":"1 for the first episode of a rule and delivery; the next episode is the previous plus 1."}},"required":["rule","delivery","request","episode"],"additionalProperties":false}`,
	"urn:agent-bus:contract:local.wake:1#/$defs/configure_result":   `{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"preferences":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/preferences"},"wakes_for":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/wakes_for"}},"required":["session","preferences","wakes_for"],"additionalProperties":false}`,
	"urn:agent-bus:contract:local.wake:1#/$defs/preferences":        `{"type":"object","properties":{"conduct":{"enum":["silent","headlines","commentary"]},"wake":{"enum":["on","off"]},"wake_group_progress":{"type":"boolean"}},"required":["conduct","wake","wake_group_progress"],"additionalProperties":false}`,
	"urn:agent-bus:contract:local.wake:1#/$defs/status_result":      `{"type":"object","properties":{"sessions":{"type":"array","items":{"type":"object","properties":{"session":{"$ref":"urn:agent-bus:contract:common:1#/$defs/session_id"},"role":{"$ref":"urn:agent-bus:contract:common:1#/$defs/slug"},"state":{"enum":["idle","working","gone","left","retired"]},"presence":{"enum":["idle","working"]},"preferences":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/preferences"},"wakes_for":{"$ref":"urn:agent-bus:contract:local.wake:1#/$defs/wakes_for"},"readiness":{"oneOf":[{"$ref":"urn:agent-bus:contract:common:1#/$defs/readiness_view"},{"type":"null"}]},"last_notified_at":{"oneOf":[{"$ref":"urn:agent-bus:contract:common:1#/$defs/time"},{"type":"null"}]}},"required":["session","role","state","presence","preferences","wakes_for","readiness","last_notified_at"],"additionalProperties":false}}},"required":["sessions"],"additionalProperties":false}`,
	"urn:agent-bus:contract:local.wake:1#/$defs/wakes_for":          `{"type":"object","properties":{"wake":{"enum":["on","off"]},"direct":{"enum":["every kind",[]]},"group":{"enum":[[],["blocker","question","request"],["blocker","progress","question","request"]]},"source":{"enum":["membership","default"]},"summary":{"type":"string","minLength":1}},"required":["wake","direct","group","source","summary"],"additionalProperties":false,"if":{"properties":{"wake":{"const":"off"}}},"then":{"properties":{"direct":{"const":[]},"group":{"const":[]}}},"else":{"properties":{"direct":{"const":"every kind"},"group":{"enum":[["blocker","question","request"],["blocker","progress","question","request"]]}}}}`,
}
