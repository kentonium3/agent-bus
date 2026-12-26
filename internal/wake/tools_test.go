package wake

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestToolDescriptors(t *testing.T) {
	raw, err := os.ReadFile("../../docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json")
	must(t, err)
	var frozen struct {
		Properties struct {
			Tools struct {
				Const json.RawMessage
			}
		}
	}
	must(t, json.Unmarshal(raw, &frozen))
	var want, got bytes.Buffer
	must(t, json.Compact(&want, frozen.Properties.Tools.Const))
	must(t, json.Compact(&got, []byte(frozenToolDescriptors)))
	if !bytes.Equal(want.Bytes(), got.Bytes()) {
		t.Fatal("embedded descriptors differ from the frozen tool table")
	}
	if len(advertisedTools) != 24 {
		t.Fatalf("advertised %d tool descriptors", len(advertisedTools))
	}
	// Risk: an existing tool gains a title or annotations, or a join tool
	// loses its own, and the advertised descriptors change unnoticed (D134).
	for _, tool := range advertisedTools {
		join := tool.Name == "join_form" || tool.Name == "join_acknowledge"
		if (tool.Title != "") != join || (len(tool.Annotations) != 0) != join {
			t.Errorf("%s: title %q, annotations %s", tool.Name, tool.Title, tool.Annotations)
		}
	}
	for _, tool := range advertisedTools {
		t.Run(tool.Name, func(t *testing.T) {
			for _, raw := range []json.RawMessage{tool.InputSchema, tool.OutputSchema} {
				compileStandaloneToolSchema(t, raw)
			}
		})
	}
}

func TestToolSchemaBundles(t *testing.T) {
	raw, err := os.ReadFile("testdata/tool-schema-bundles.json")
	must(t, err)
	var baseline map[string]map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	must(t, decoder.Decode(&baseline))

	if len(advertisedTools) != len(baseline) {
		t.Fatalf("advertised %d tool descriptors, want %d", len(advertisedTools), len(baseline))
	}
	for _, tool := range advertisedTools {
		t.Run(tool.Name, func(t *testing.T) {
			want, ok := baseline[tool.Name]
			if !ok {
				t.Fatal("no baseline for advertised tool")
			}
			delete(baseline, tool.Name)
			if len(want) != 2 {
				t.Fatal("baseline must have both schema directions")
			}
			for direction, raw := range map[string]json.RawMessage{
				"input": tool.InputSchema, "output": tool.OutputSchema,
			} {
				t.Run(direction, func(t *testing.T) {
					decoder := json.NewDecoder(bytes.NewReader(raw))
					decoder.UseNumber()
					var got any
					must(t, decoder.Decode(&got))
					if expected, ok := want[direction]; !ok || !reflect.DeepEqual(got, expected) {
						t.Fatal("advertised bundle differs from baseline")
					}
				})
			}
		})
	}
}

// A client with the new tool schema can receive an inspect reply from either
// server during rollout. Both warning wordings must validate.
func TestInspectToolAcceptsOldAndNewStaleReplies(t *testing.T) {
	index := slices.IndexFunc(advertisedTools, func(tool toolDescriptor) bool { return tool.Name == "governance_inspect" })
	if index < 0 {
		t.Fatal("governance_inspect tool missing")
	}
	schema := compileStandaloneToolSchema(t, advertisedTools[index].OutputSchema)
	const oldMessage = "Some of your instructions changed. Run agent-bus session status to see which to inspect and acknowledge."
	const newMessage = "Some of your instructions changed. Run the command to read them, then acknowledge the digest it shows."
	for _, tc := range []struct {
		name, message string
		commands      bool
	}{
		{"old server", oldMessage, false},
		{"new server", newMessage, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := map[string]any{"project": "example", "role": "worker", "scope": "project", "digest": digest,
				"directives": []string{"Example."}, "grants": []string{}}
			warning := map[string]any{"code": "acknowledgement_stale", "message": tc.message}
			if tc.commands {
				warning["command"] = "agent-bus governance inspect --conversation " + conversation
				data["acknowledge_command"] = "agent-bus governance acknowledge --conversation " + conversation + " --scope project --digest " + digest
			}
			reply := map[string]any{"schema_version": 1, "operation": "governance.inspect", "status": "ok",
				"code": "ok", "message": contract.Message(contract.CodeOK), "data": data, "scope": map[string]any{"project": "example", "session": sessionID},
				"next_step": nil, "exclusions": []any{}, "warnings": []any{warning}}
			raw, err := json.Marshal(reply)
			must(t, err)
			instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			must(t, err)
			must(t, schema.Validate(instance))
		})
	}
}

func TestToolSchemaDefinitionsMatchContracts(t *testing.T) {
	type sourceSchema struct {
		path string
		doc  map[string]any
	}
	sources := make(map[string]sourceSchema)
	for _, root := range []string{
		"../../docs/design/slice-1-contracts/schemas",
		"../../docs/design/slice-4a-contracts/schemas",
	} {
		must(t, filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.Type().IsRegular() || !strings.HasSuffix(path, ".schema.json") {
				return nil
			}
			raw, err := os.ReadFile(path)
			must(t, err)
			value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			must(t, err)
			doc, _ := value.(map[string]any)
			id, _ := doc["$id"].(string)
			if id == "" {
				t.Fatalf("%s has no schema ID", path)
			}
			if previous, exists := sources[id]; exists {
				t.Fatalf("duplicate schema ID %s in %s and %s", id, previous.path, path)
			}
			sources[id] = sourceSchema{path, doc}
			return nil
		}))
	}

	common := sources[strings.TrimSuffix(commonToolRef, "#/$defs/")]
	frozenDefs, _ := common.doc["$defs"].(map[string]any)
	if len(frozenDefs) != 93 || len(commonToolDefinitions) != len(frozenDefs) {
		t.Fatalf("common schema has %d embedded definitions and %d frozen definitions, want 93 each",
			len(commonToolDefinitions), len(frozenDefs))
	}
	keys := make([]string, 0, len(frozenDefs)+len(toolSchemaDefinitions))
	for name := range frozenDefs {
		keys = append(keys, commonToolRef+name)
	}
	for key := range toolSchemaDefinitions {
		if strings.HasPrefix(key, commonToolRef) {
			t.Fatalf("common schema %s is duplicated in wake", key)
		}
		keys = append(keys, key)
	}
	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			id, name, isDefinition := strings.Cut(key, "#/$defs/")
			source, ok := sources[id]
			if !ok {
				t.Fatalf("no contract schema with ID %s", id)
			}
			projection := "whole document without root $id and $schema"
			var want any
			if isDefinition {
				projection = "$defs/" + name
				defs, _ := source.doc["$defs"].(map[string]any)
				want, ok = defs[name]
				if !ok {
					t.Fatalf("%s has no %s", source.path, projection)
				}
			} else {
				doc := maps.Clone(source.doc)
				delete(doc, "$id")
				delete(doc, "$schema")
				want = doc
			}
			got, err := jsonschema.UnmarshalJSON(bytes.NewReader(toolSchemaDefinition(key)))
			must(t, err)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("embedded schema differs from %s (%s)", source.path, projection)
			}
		})
	}
}

type noSchemaLoader struct{}

func (noSchemaLoader) Load(string) (any, error) {
	return nil, errors.New("an advertised schema must resolve without external documents")
}

func compileStandaloneToolSchema(t *testing.T, raw []byte) *jsonschema.Schema {
	t.Helper()
	const id = "urn:agent-bus:test:standalone-tool"
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.UseLoader(noSchemaLoader{})
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	must(t, err)
	must(t, c.AddResource(id, doc))
	schema, err := c.Compile(id)
	must(t, err)
	return schema
}

func TestToolArguments(t *testing.T) {
	for _, tc := range []struct {
		tool, args string
		valid      bool
	}{
		{"message_send", `{"kind":"question","to":["role:lead"],"body":"hello"}`, true},
		{"message_reply", `{"reply_to":"m-` + zeroID + `","body":"hello"}`, true},
		{"message_delivery", `{"message":"m-` + zeroID + `"}`, true},
		{"message_read", `{"limit":1.0,"wait_seconds":6e0,"after":9007199254740993}`, true},
		{"message_read", `{"limit":1.1}`, false},
		{"message_read", `{"wait_seconds":61}`, false},
		{"message_read", `{"limit":"2"}`, false},
		{"message_plan", `{"intent":"example"}`, true},
		{"message_send", `{"kind":"unknown","to":["role:lead"],"body":"hello"}`, false},
		{"message_send", `{"kind":"question","to":["role:lead","role:lead"],"body":"hello"}`, false},
		{"message_send", `{"kind":"question","to":["role:lead"],"body_file":"example"}`, false},
		{"message_send", `{"kind":"progress","attempt":"example"}`, false},
		{"message_send", `{"attempt":"example"}`, true},
		// Related discussion over MCP: relates_to stands in for to, and one of them is required.
		{"message_send", `{"kind":"progress","relates_to":"m-` + zeroID + `","body":"hello"}`, true},
		// Risk: MCP drops or misroutes a commitment tag. A cm- id validates and maps to --relates-to.
		{"message_send", `{"kind":"progress","relates_to":"cm-` + zeroID + `","body":"hello"}`, true},
		{"message_send", `{"kind":"progress","body":"hello"}`, false},
		{"message_reconcile", `{"delivery":"` + deliveryID + `","facet":"consumption","outcome":"done","evidence":"provider_received"}`, true},
		{"message_ack", `{}`, false},
		{"message_ack", `{"deliveries":[]}`, false},
		{"message_ack", `{"deliveries":[],"cursor":0}`, true},
		{"message_ack", `{"deliveries":["` + deliveryID + `"]}`, true},
		{"work_assign", `{"assignee":"` + sessionID + `","subject":"example","body":"hello","allow_not_wake_ready":false}`, true},
		{"work_begin", `{"delivery":"` + deliveryID + `","reference":"example"}`, false},
		{"work_begin", `{"delivery":"` + deliveryID + `","evidence":"provider_received","reference":"example"}`, true},
		{"work_finish", `{"request":"m-` + zeroID + `","outcome":"completed","body":"hello"}`, true},
		{"work_finish", `{"request":"m-` + zeroID + `","outcome":"cancelled","body":"hello"}`, true},
		// Defer must declare no external effect, as a bare CLI flag.
		{"work_defer", `{"delivery":"` + deliveryID + `","no_external_effect":true}`, true},
		{"work_defer", `{"delivery":"` + deliveryID + `"}`, false},
		// Cooperative cancel (force false or absent, with a reason); old force:true callers still validate.
		{"work_cancel", `{"request":"m-` + zeroID + `","force":false}`, true},
		{"work_cancel", `{"request":"m-` + zeroID + `","reason":"no longer needed"}`, true},
		{"work_cancel", `{"request":"m-` + zeroID + `","reason":""}`, false},
		{"work_cancel", `{"request":"m-` + zeroID + `","force":{}}`, false},
		{"work_cancel", `{"request":"m-` + zeroID + `","force":true}`, true},
		{"work_read", `{"view":"assigned"}`, true},
		{"project_roster", `{"role":"worker","machine":"example","provider":"codex","capability":"observe"}`, true},
		{"session_status", `{"project":"example","include_departed":true}`, true},
		{"governance_inspect", `{"project":"example","role":"worker","scope":"program:example"}`, true},
		{"governance_status", `{"project":"example"}`, true},
		{"program_status", `{"program":"example"}`, true},
		{"wake_configure", `{"wake_group_progress":false}`, true},
		{"wake_configure", `{}`, false},
		{"wake_status", `{"conversation":"elsewhere"}`, false},
		{"wake_status", `{"root":"elsewhere"}`, false},
		{"wake_status", `{"include_departed":false}`, true},
	} {
		t.Run(tc.tool+"/"+tc.args, func(t *testing.T) {
			value, err := jsonschema.UnmarshalJSON(strings.NewReader(tc.args))
			must(t, err)
			args := value.(map[string]any)
			for _, tool := range advertisedTools {
				if tool.Name != tc.tool {
					continue
				}
				schema := compileStandaloneToolSchema(t, tool.InputSchema)
				if got := schema.Validate(args) == nil; got != tc.valid {
					t.Errorf("published schema accepts args = %t, want %t", got, tc.valid)
				}
			}
			p := mcpPeer{}
			reply := invokeTool(t.Context(), p, tc.tool, args)
			if (reply.Error == nil) != tc.valid {
				t.Fatalf("tools/call schema decision = %v, want valid=%t", reply.Error, tc.valid)
			}
			if !tc.valid {
				if reply.Error.Code != -32602 {
					t.Fatalf("schema refusal code %d, want -32602", reply.Error.Code)
				}
				return
			}
			if _, replay := args["attempt"]; !replay {
				argv, stdin := toolArgv(toolsByName[tc.tool], conversation, args)
				_, err := cli.ToolRequest(argv, stdin)
				must(t, err)
			}
			assertToolResult(t, reply, contract.CodeNotMember)
		})
	}
	for _, params := range []any{nil, object{"name": "unknown"}, object{"name": "wake_status", "arguments": []any{}}} {
		reply := (mcpPeer{}).respond(t.Context(), rpcMessage{Method: "tools/call", Params: params})
		if reply.Error == nil || reply.Error.Code != -32602 {
			t.Error("invalid tools/call params were accepted")
		}
	}
}

func invokeTool(ctx context.Context, p mcpPeer, name string, args object) rpcMessage {
	return p.respond(ctx, rpcMessage{Method: "tools/call", Params: object{"name": name, "arguments": args}})
}

type toolTestEnvelope struct {
	Operation string
	Status    string
	Code      contract.Code
	Attempt   string
	Replayed  bool
	NextStep  struct{ Command string } `json:"next_step"`
}

func assertToolResult(t *testing.T, reply rpcMessage, want contract.Code) toolTestEnvelope {
	t.Helper()
	if reply.Error != nil {
		t.Fatalf("unexpected RPC error %v", reply.Error)
	}
	raw, err := json.Marshal(reply.Result)
	must(t, err)
	var result struct {
		Content           []struct{ Type, Text string }
		StructuredContent json.RawMessage
		IsError           *bool
	}
	if serialized, ok := reply.Result.(json.RawMessage); ok {
		raw = serialized
	}
	must(t, json.Unmarshal(raw, &result))
	if result.IsError == nil || *result.IsError != (contract.Status(want) != "ok") ||
		len(result.Content) != 1 || result.Content[0].Type != "text" {
		t.Fatal("tool result has an incorrect content or isError")
	}
	var text, structured any
	must(t, json.Unmarshal([]byte(result.Content[0].Text), &text))
	must(t, json.Unmarshal(result.StructuredContent, &structured))
	if !reflect.DeepEqual(text, structured) {
		t.Fatal("text and structured tool envelopes differ")
	}
	var envelope toolTestEnvelope
	must(t, json.Unmarshal(result.StructuredContent, &envelope))
	if envelope.Code != want || envelope.Status != contract.Status(want) {
		t.Fatalf("tool result code %s and status %s, want %s", envelope.Code, envelope.Status, want)
	}
	return envelope
}

func TestToolEnvelopeStatus(t *testing.T) {
	const op = "wake.configure"
	raw := json.RawMessage(contract.Envelope(op, contract.Result{Code: contract.CodeUnchanged}))
	unchanged := cli.Reply{Raw: raw, Code: contract.CodeUnchanged, Status: "ok"}
	assertToolResult(t, rpcMessage{Result: toolResult(op, unchanged, nil)}, contract.CodeUnchanged)
}

type acknowledgeRecorder struct {
	toolClient
	entered chan string
	release chan struct{}
	count   atomic.Int32
	code    contract.Code
}

func (r *acknowledgeRecorder) Acknowledge(ctx context.Context, c, id, d string, nonce *string) (cli.Reply, error) {
	r.count.Add(1)
	select {
	case r.entered <- strings.Join([]string{c, id, d, *nonce}, " "):
	case <-ctx.Done():
		return cli.Reply{}, ctx.Err()
	}
	select {
	case <-r.release:
	case <-ctx.Done():
		return cli.Reply{}, ctx.Err()
	}
	return cli.Reply{Code: r.code, Status: contract.Status(r.code),
		Raw: contract.Envelope("governance.acknowledge", contract.Result{Code: r.code})}, nil
}

func TestEnrollmentToolPresentation(t *testing.T) {
	for _, result := range []contract.Code{contract.CodeOK, contract.CodeOutcomeUnknown} {
		t.Run(string(result), func(t *testing.T) {
			ctx, cancel := testContext(t, t.Context())
			defer cancel()
			recorder := &acknowledgeRecorder{entered: make(chan string, 8), release: make(chan struct{}), code: result}
			p := mcpPeer{tools: &channelTools{client: recorder, conversation: conversation}}
			other := mcpPeer{tools: &channelTools{client: recorder, conversation: conversation}}
			nonce, old := strings.Repeat("a", 43), strings.Repeat("b", 43)
			different := strings.Repeat("b", 64)
			other.tools.present(scopedIntent, digest, old)(true)
			p.tools.present(scopedIntent, different, nonce)(true)
			complete := p.tools.present(scopedIntent, digest, nonce)
			args := object{"intent": scopedIntent, "digest": digest, "channel_nonce": nonce}

			for _, tc := range []struct {
				name string
				peer mcpPeer
				args object
			}{
				{"other channel", other, args},
				{"stale digest", p, object{"intent": scopedIntent, "digest": different, "channel_nonce": nonce}},
				{"continuity digest", p, object{"intent": scopedIntent, "digest": strings.Repeat("c", 64), "channel_nonce": nonce}},
				{"other intent", p, object{"intent": intentID, "digest": digest, "channel_nonce": nonce}},
				{"wrong nonce", p, object{"intent": scopedIntent, "digest": digest, "channel_nonce": old}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					assertToolResult(t, invokeTool(ctx, tc.peer, acknowledgeTool, tc.args), contract.CodeForbidden)
				})
			}
			for _, tc := range []struct {
				name string
				args object
			}{
				{acknowledgeTool, object{"digest": digest, "channel_nonce": nonce}},
				{acknowledgeTool, object{"intent": scopedIntent, "digest": digest}},
				{acknowledgeTool, object{"intent": scopedIntent, "channel_nonce": nonce}},
				{"governance_inspect", args},
				{acknowledgeTool, object{"attempt": "example"}},
			} {
				reply := invokeTool(ctx, p, tc.name, tc.args)
				if reply.Error == nil || reply.Error.Code != -32602 {
					t.Fatal("schema mismatch was accepted")
				}
			}
			if recorder.count.Load() != 0 {
				t.Fatal("negative calls reached the write path")
			}

			replied := make(chan rpcMessage, 1)
			go func() { replied <- invokeTool(ctx, p, acknowledgeTool, args) }()
			complete(true)
			select {
			case write := <-recorder.entered:
				if write != strings.Join([]string{conversation, scopedIntent, digest, nonce}, " ") {
					t.Fatal("acknowledgement did not use the echoed presentation")
				}
			case <-ctx.Done():
				t.Fatal("the immediate echo did not reach the write path")
			}
			assertToolResult(t, invokeTool(ctx, p, acknowledgeTool, args), contract.CodeForbidden)
			p.tools.clearPresentation()
			p.tools.present(scopedIntent, different, old)(true)
			republished := object{"intent": scopedIntent, "digest": different, "channel_nonce": old}
			duplicate := make(chan rpcMessage, 1)
			go func() { duplicate <- invokeTool(ctx, p, acknowledgeTool, republished) }()
			select {
			case <-recorder.entered:
				t.Fatal("republished digest sent a second acknowledgement while the first reply was held")
			case reply := <-duplicate:
				assertToolResult(t, reply, contract.CodeForbidden)
			case <-ctx.Done():
				t.Fatal("republished acknowledgement did not return")
			}
			close(recorder.release)
			select {
			case reply := <-replied:
				assertToolResult(t, reply, result)
			case <-ctx.Done():
				t.Fatal("the accepted acknowledgement did not return")
			}
			if result == contract.CodeOutcomeUnknown {
				assertToolResult(t, invokeTool(ctx, p, acknowledgeTool, republished), contract.CodeForbidden)
			}
			if recorder.count.Load() != 1 {
				t.Fatal("duplicate acknowledgement reached the write path")
			}
			if result == contract.CodeOK {
				assertToolResult(t, invokeTool(ctx, p, acknowledgeTool, republished), contract.CodeOK)
				if recorder.count.Load() != 2 {
					t.Fatal("republished acknowledgement did not reach the write path after acceptance")
				}
			}
		})
	}
}

type failedNotification struct{ bytes.Buffer }

func (w *failedNotification) Write(b []byte) (int, error) {
	_, _ = w.Buffer.Write(b)
	return 0, io.ErrClosedPipe
}

func TestEnrollmentToolFailedOutput(t *testing.T) {
	ctx, cancel := testContext(t, t.Context())
	defer cancel()
	release := make(chan struct{})
	close(release)
	recorder := &acknowledgeRecorder{entered: make(chan string, 1), release: release, code: contract.CodeOK}
	p := mcpPeer{out: make(chan outputLine), tools: &channelTools{client: recorder, conversation: conversation}}
	out := &failedNotification{}
	go p.write(ctx, out, func(int) { cancel() })
	s := supervisor{peer: p, conversation: conversation}
	var view joinResult
	must(t, json.Unmarshal(fmt.Appendf(nil, `{"intent":{"id":%q},"policy":{"digest":%q}}`, scopedIntent, digest), &view))
	if nonce := s.instructions(ctx, view); nonce != "" {
		t.Fatal("failed output returned a confirmation nonce")
	}
	var notification peerMessage
	must(t, json.Unmarshal(out.Bytes(), &notification))
	assertToolResult(t, invokeTool(t.Context(), p, acknowledgeTool, notification.Params.Meta), contract.CodeForbidden)
	if recorder.count.Load() != 0 {
		t.Fatal("an unprinted presentation reached the write path")
	}
}

// TestReplyToBus guards against forged, unregistered or undelivered decision ids
// publishing and verifies that a delivered id replies once to the author.
func TestReplyToBus(t *testing.T) {
	const message = "m-00000000000000000000000001"
	const decision = "program:example-program:" + message
	const operation = "message.reply"
	sum := sha256.Sum256([]byte("reply_to_bus\x00" + sessionID + "\x00" + decision))
	wantKey := base64.RawURLEncoding.EncodeToString(sum[:])[:43]

	type callResult struct {
		body     string
		code     contract.Code
		replayed bool
	}
	for _, tc := range []struct {
		name, id, command string
		register, written bool
		rebind, expired   bool
		server            []callResult
		want              contract.Code
	}{
		{name: "delivered and retried", id: decision, register: true, written: true, server: []callResult{
			{"answer", contract.CodeOK, false},
			{"answer", contract.CodeOK, true},
			{"changed answer", contract.CodeRetryKeyReused, false},
		}},
		{name: "failed output", id: decision, register: true, want: contract.CodeReplyTargetInvalid},
		{name: "project event", id: deliveryID, want: contract.CodeReplyTargetInvalid,
			command: "agent-bus message reply --conversation " + conversation + " --reply-to '<message>' --body-file -"},
		{name: "unregistered", id: decision, want: contract.CodeReplyTargetInvalid},
		{name: "rebound", id: decision, register: true, written: true, rebind: true, want: contract.CodeReplyTargetInvalid},
		{name: "expired binding", id: decision, register: true, written: true, expired: true, want: contract.CodeNotMember},
		{name: "server refusal", id: decision, register: true, written: true, server: []callResult{
			{"answer", contract.CodeNotMember, false},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				bound, endBinding := context.WithCancel(t.Context())
				defer endBinding()
				var requests []cli.Request
				client := wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
					if ctx != bound {
						t.Error("reply request used the wrong binding")
					}
					index := len(requests)
					requests = append(requests, req)
					if index >= len(tc.server) {
						t.Error("unexpected reply request")
						return cli.Reply{}, contract.Refuse(contract.CodeInternalError)
					}
					outcome := tc.server[index]
					raw := contract.Envelope(operation, contract.Result{Code: outcome.code, Replayed: outcome.replayed})
					return cli.Reply{Raw: raw, Code: outcome.code, Status: contract.Status(outcome.code), Replayed: outcome.replayed}, nil
				}}
				p := mcpPeer{tools: &channelTools{client: client, conversation: conversation}}
				p.tools.bind(bound)
				var finish func(bool)
				if tc.register {
					finish = p.tools.registerReply(decision, message, sessionID)
				}
				if tc.rebind {
					finish(true)
					finish = nil
					p.tools.bind(t.Context())
				}
				if tc.expired {
					endBinding()
				}

				calls := tc.server
				if len(calls) == 0 {
					calls = []callResult{{"answer", tc.want, false}}
				}
				for i, call := range calls {
					args := object{"decision_id": tc.id, "body": call.body}
					replies := make(chan rpcMessage, 1)
					ctx, cancel := context.WithTimeout(t.Context(), time.Second)
					go func() { replies <- invokeTool(ctx, p, replyToBusTool, args) }()
					if i == 0 && finish != nil {
						synctest.Wait()
						if len(replies) != 0 || len(requests) != 0 {
							t.Error("a tool call finished before the output result")
						}
						finish(tc.written)
					}
					reply := awaitEvent(t, ctx, replies, "MCP reply")
					cancel()
					got := assertToolResult(t, reply, call.code)
					if got.Operation != operation || got.Replayed != call.replayed || got.NextStep.Command != tc.command {
						t.Fatal("unexpected reply result fields")
					}
					raw, err := json.Marshal(reply.Result)
					must(t, err)
					if bytes.Contains(raw, []byte(wantKey)) {
						t.Fatal("the reply result exposed the retry key")
					}
					// Risk: a refusal that echoes the caller's id sends caller text to a shell.
					if tc.want == contract.CodeReplyTargetInvalid && bytes.Contains(raw, []byte(tc.id)) {
						t.Fatal("the refusal repeated the id that was passed in")
					}
				}

				if len(requests) != len(tc.server) {
					t.Fatalf("got %d requests, want %d", len(requests), len(tc.server))
				}
				for i, req := range requests {
					var body object
					must(t, json.Unmarshal(req.Body, &body))
					want := object{"schema_version": float64(1), "reply_to": message, "body": tc.server[i].body}
					if req.Operation != operation || req.Conversation != conversation || req.RetryKey != wantKey || !reflect.DeepEqual(body, want) {
						t.Fatalf("reply request %d did not use the expected scope, body and retry key", i+1)
					}
				}
			})
		})
	}
}

type toolWireRequest struct {
	method, path, authorization, body, key string
}

const otherToolConversation = "example-other-conversation"
const otherToolSession = "s-00000000000000000000000002"

func recordToolWire(t *testing.T, serve func(http.ResponseWriter, *http.Request)) (*cli.Local, func(string)) {
	t.Helper()
	loopbackAvailable(t)
	local, configDir, _ := startLocal(t)
	root, cert := testCertificate(t)
	server := httptest.NewUnstartedServer(http.HandlerFunc(serve))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	server.StartTLS()
	t.Cleanup(server.Close)
	address := server.Listener.Addr().String()
	_, port, err := net.SplitHostPort(address)
	must(t, err)
	ca := filepath.Join(t.TempDir(), "test-ca.pem")
	must(t, os.WriteFile(ca, root, 0600))
	cfg := cli.Config{SchemaVersion: 1, Origin: "https://bus.example.test:" + port, Hat: "example", Machine: "example",
		Connect: &address, TrustRootFile: ca, ProviderProgram: "claude", ResponseTimeoutSeconds: defaultBusResponseTimeoutSeconds}
	must(t, local.WriteConfig(cfg, root))
	provision := func(session string) {
		bearers := object{"schema_version": 1, "origin": cfg.Origin, "hat": cfg.Hat,
			"trust_root_sha256": fmt.Sprintf("%x", sha256.Sum256(root)), "operator": nil, "base": nil, "pending": []object{},
			"sessions": []object{
				{"conversation_ref": conversation, "session": session, "project": "example", "role": "worker", "bearer": sessionBearer},
				{"conversation_ref": otherToolConversation, "session": otherToolSession, "project": "example", "role": "worker", "bearer": "example-other-bearer"},
			}}
		raw, err := json.Marshal(bearers)
		must(t, err)
		must(t, platform.WriteAtomic(filepath.Join(configDir, "bearers.json"), raw, 0600))
	}
	provision(sessionID)
	return local, provision
}

func loseToolReply(t *testing.T, w http.ResponseWriter) {
	t.Helper()
	conn, _, err := w.(http.Hijacker).Hijack()
	if err != nil {
		t.Errorf("could not drop the fixture reply: %v", err)
		return
	}
	_ = conn.Close()
}

func toolCallJSON(t *testing.T, id int, name string, args any) string {
	t.Helper()
	raw, err := json.Marshal(object{"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": object{"name": name, "arguments": args}})
	must(t, err)
	return string(raw)
}

func readToolCall(t *testing.T, p mcpPeer, name string, args any) rpcMessage {
	t.Helper()
	ctx, cancel := testContext(t, t.Context())
	defer cancel()
	p.out, p.calls = make(chan outputLine, 1), new(toolCalls)
	line := toolCallJSON(t, 1, name, args)
	p.read(ctx, strings.NewReader(line+"\n"), func(int) {})
	return awaitEvent(t, ctx, p.out, "MCP tools/call reply").message
}

func bindToolPeer(t *testing.T, client *cli.Client, conversation, session string) mcpPeer {
	t.Helper()
	ctx, err := client.BindSession(t.Context(), conversation, session)
	must(t, err)
	p := mcpPeer{tools: &channelTools{client: client, conversation: conversation}}
	p.tools.bind(ctx)
	return p
}

func cliToolWire(t *testing.T, stdin string, want contract.Code, args ...string) toolTestEnvelope {
	t.Helper()
	var out, stderr bytes.Buffer
	exit := cli.Main(append(args, "--json"), strings.NewReader(stdin), &out, &stderr)
	var envelope toolTestEnvelope
	must(t, json.Unmarshal(out.Bytes(), &envelope))
	if exit != contract.ExitCode(want) || envelope.Code != want {
		t.Fatalf("CLI returned exit %d and code %s, want %s", exit, envelope.Code, want)
	}
	return envelope
}

func TestToolWireIdentityAndBoundReplay(t *testing.T) {
	traffic := make(chan toolWireRequest, 32)
	var writes atomic.Int32
	local, provision := recordToolWire(t, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error("could not read wire body")
			return
		}
		traffic <- toolWireRequest{r.Method, r.URL.RequestURI(), r.Header.Get("Authorization"), string(body), r.Header.Get("Idempotency-Key")}
		var raw []byte
		status := http.StatusOK
		switch r.URL.Path {
		case "/v1/message/read":
			raw = contract.Envelope("message.read", contract.Result{Code: contract.CodeOK,
				Data: object{"cursor": 0, "items": []object{}, "more": false}})
		case "/v1/wake/configure":
			if writes.Add(1) <= 3 {
				loseToolReply(t, w)
				return
			}
			raw = contract.Envelope("wake.configure", contract.Result{Code: contract.CodeUnchanged, Replayed: true, Data: object{
				"session": sessionID, "preferences": object{"conduct": "headlines", "wake": "on", "wake_group_progress": false},
				"wakes_for": object{"wake": "on", "direct": "every kind", "group": []string{"blocker", "question", "request"},
					"source": "membership", "summary": "Example wake summary."},
			}})
		case "/v1/work/assign":
			status = http.StatusForbidden
			raw = contract.RefusalEnvelope("work.assign", contract.Refuse(contract.CodeForbidden).WithData(object{"capability": "lead"}))
		default:
			t.Error("unexpected tool wire operation")
			status = http.StatusBadRequest
		}
		w.WriteHeader(status)
		_, _ = w.Write(raw)
	})
	take := func() toolWireRequest {
		t.Helper()
		select {
		case req := <-traffic:
			return req
		default:
			t.Fatal("tool sent no request to the recording server")
			return toolWireRequest{}
		}
	}
	empty := func() {
		t.Helper()
		select {
		case got := <-traffic:
			t.Fatalf("a local refusal sent %s %s", got.method, got.path)
		default:
		}
	}
	equal := func(label string, got, want toolWireRequest) {
		t.Helper()
		if got != want {
			t.Fatalf("%s wire fields differ (method %t, path/query %t, authorization %t, body %t, key %t)",
				label, got.method == want.method, got.path == want.path, got.authorization == want.authorization,
				got.body == want.body, got.key == want.key)
		}
	}
	client := cli.NewClient(local, nil)
	peer := bindToolPeer(t, client, conversation, sessionID)

	assertToolResult(t, readToolCall(t, peer, "message_read", object{"kind": "question", "limit": 2, "after": json.Number("9007199254740993"), "wait_seconds": 1}), contract.CodeOK)
	get := take()
	cliToolWire(t, "", contract.CodeOK, "message", "read", "--conversation", conversation, "--kind", "question",
		"--limit", "2", "--after", "9007199254740993", "--wait", "1")
	equal("GET", take(), get)
	if get.key != "" || get.body != "" || get.authorization == "" {
		t.Fatal("GET used an unexpected body, key or authorization")
	}

	mcpAttempt := assertToolResult(t, readToolCall(t, peer, "wake_configure", object{"wake_group_progress": false}), contract.CodeOutcomeUnknown)
	write := take()
	if mcpAttempt.Attempt == "" || write.key == "" {
		t.Fatal("MCP write did not return a durable attempt or use a key")
	}
	cliAttempt := cliToolWire(t, write.key+"\n", contract.CodeOutcomeUnknown, "wake", "configure", "--conversation", conversation,
		"--wake-group-progress", "false", "--retry-key-file", "-")
	equal("uncertain write", take(), write)

	assertToolResult(t, readToolCall(t, peer, "work_cancel", object{"attempt": mcpAttempt.Attempt}), contract.CodeUsageInvalid)
	other := bindToolPeer(t, client, otherToolConversation, otherToolSession)
	assertToolResult(t, readToolCall(t, other, "wake_configure", object{"attempt": mcpAttempt.Attempt}), contract.CodeNotMember)
	empty()

	// Drop the first replay too so the retained body and key can be checked
	// against both paths before either journal settles.
	assertToolResult(t, readToolCall(t, peer, "wake_configure", object{"attempt": mcpAttempt.Attempt}), contract.CodeOutcomeUnknown)
	equal("MCP replay", take(), write)
	cliToolWire(t, "", contract.CodeUnchanged, "wake", "configure", "--attempt", cliAttempt.Attempt)
	equal("CLI replay", take(), write)
	assertToolResult(t, readToolCall(t, peer, "wake_configure", object{"attempt": mcpAttempt.Attempt}), contract.CodeUnchanged)
	equal("MCP settlement", take(), write)

	const inline = "Example inline instructions.\n--root is literal text."
	assertToolResult(t, readToolCall(t, peer, "work_assign", object{"assignee": otherToolSession, "subject": "example",
		"body": inline, "allow_not_wake_ready": true}), contract.CodeForbidden)
	grant := take()
	keyFile := filepath.Join(t.TempDir(), "example-key")
	// platform.WriteAtomic gives Windows the owner-only DACL the CLI requires of a retry-key file.
	must(t, platform.WriteAtomic(keyFile, []byte(grant.key+"\n"), 0600))
	cliToolWire(t, inline, contract.CodeForbidden, "work", "assign", "--conversation", conversation, "--assignee", otherToolSession,
		"--subject", "example", "--body-file", "-", "--allow-not-wake-ready", "--retry-key-file", keyFile)
	equal("refused grant", take(), grant)

	// Create a separate genuine journal so settlement above cannot mask a
	// membership substitution.
	writes.Store(0)
	old := assertToolResult(t, readToolCall(t, peer, "wake_configure", object{"wake": "off"}), contract.CodeOutcomeUnknown)
	_ = take()
	replacement := "s-00000000000000000000000003"
	provision(replacement)
	rebound := bindToolPeer(t, client, conversation, replacement)
	for _, channel := range []mcpPeer{peer, rebound} {
		refusal := assertToolResult(t, readToolCall(t, channel, "wake_configure", object{"attempt": old.Attempt}), contract.CodeNotMember)
		if refusal.Attempt != "" {
			t.Fatal("tool replay reached reconciliation for the replaced membership")
		}
	}
	empty()
}

func waitToolReply(t *testing.T, p *testPeer, id string) rpcMessage {
	t.Helper()
	ctx, cancel := p.outputContext(1, 0)
	defer cancel()
	for {
		reply := p.nextEvent(ctx, "MCP tool reply "+id)
		if string(reply.ID) == id {
			return rpcMessage{ID: reply.ID, Result: reply.Result, Error: reply.Error}
		}
	}
}

func TestEnrollmentToolWire(t *testing.T) {
	for _, result := range []contract.Code{contract.CodeOK, contract.CodeOutcomeUnknown} {
		t.Run(string(result), func(t *testing.T) {
			f, _ := joinBus(t)
			client := cli.NewClient(f.local, nil)
			reply, err := client.Join(t.Context(), conversation, &cli.JoinScope{Project: "example", Role: "worker"})
			must(t, err)
			if reply.Code != contract.CodeOK {
				t.Fatalf("enrollment setup returned %s", reply.Code)
			}
			f.mu.Lock()
			next := f.handler
			f.mu.Unlock()
			release := make(chan struct{})
			var releaseOnce sync.Once
			unblock := func() { releaseOnce.Do(func() { close(release) }) }
			defer unblock()
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				if req.Operation == "governance.acknowledge" {
					select {
					case <-release:
					case <-r.Context().Done():
						return
					}
					if result == contract.CodeOutcomeUnknown {
						loseToolReply(t, w)
						return
					}
				}
				next(w, r, req)
			})
			peer := f.startPeer(t, 45*time.Millisecond)
			peer.handshake()
			meta := peer.next().Params.Meta
			nonce, _ := meta["channel_nonce"].(string)
			if !nonceForm.MatchString(nonce) || meta["intent"] != scopedIntent || meta["digest"] != digest {
				t.Fatal("the channel did not output an enrollment presentation")
			}

			peer.send(toolCallJSON(t, 5, "wake_configure", object{"wake": "off"}))
			assertToolResult(t, waitToolReply(t, peer, "5"), contract.CodeNotMember)
			if len(f.requestsFor("wake.configure", "")) != 0 {
				t.Fatal("a tool write reached the bus before enrollment")
			}

			// A second channel for this conversation and profile cannot start
			// while this one holds it (D92), so it can never present this
			// channel's nonce. The wrong-nonce rows below keep nonce binding.
			other := f.startPeer(t, 45*time.Millisecond)
			other.finish(2, f)
			assertHeldRefusal(t, other)

			for _, tc := range []struct {
				tool string
				args object
				rpc  bool
			}{
				{"governance_inspect", meta, true},
				{acknowledgeTool, object{"digest": digest, "channel_nonce": nonce}, true},
				{acknowledgeTool, object{"intent": scopedIntent, "digest": digest}, true},
				{acknowledgeTool, object{"intent": intentID, "digest": digest, "channel_nonce": nonce}, false},
				{acknowledgeTool, object{"intent": scopedIntent, "digest": strings.Repeat("b", 64), "channel_nonce": nonce}, false},
				{acknowledgeTool, object{"intent": scopedIntent, "digest": digest, "channel_nonce": strings.Repeat("b", 43)}, false},
			} {
				peer.send(toolCallJSON(t, 5, tc.tool, tc.args))
				refusal := waitToolReply(t, peer, "5")
				if tc.rpc {
					if refusal.Error == nil || refusal.Error.Code != -32602 {
						t.Fatal("schema-invalid enrollment call did not return -32602")
					}
				} else {
					assertToolResult(t, refusal, contract.CodeForbidden)
				}
			}
			continuity := mcpPeer{out: make(chan outputLine), tools: &channelTools{client: client, conversation: conversation}}
			var notifications bytes.Buffer
			continuityCtx, cancel := context.WithCancel(t.Context())
			writerDone := make(chan struct{})
			go func() {
				defer close(writerDone)
				continuity.write(continuityCtx, &notifications, func(int) { cancel() })
			}()
			supervisor := supervisor{peer: continuity, conversation: conversation, log: &diagnostic{out: io.Discard}}
			var continuityData object
			must(t, json.Unmarshal(reply.Data, &continuityData))
			continuityData["policy"].(map[string]any)["digest"] = strings.Repeat("c", 64)
			continuityReply := reply
			continuityReply.Data, err = json.Marshal(continuityData)
			must(t, err)
			code := supervisor.continuityWait(continuityCtx, continuityReply)
			cancel()
			ctx, cancel := testContext(t, t.Context())
			defer cancel()
			awaitEvent(t, ctx, writerDone, "MCP writer completion")
			if code != contract.CodeAcknowledgementRequired {
				t.Fatalf("continuity did not present CLI instructions: %s", code)
			}
			var continuityNotice peerMessage
			must(t, json.Unmarshal(notifications.Bytes(), &continuityNotice))
			continuityArgs := continuityNotice.Params.Meta
			if _, exists := continuityArgs["channel_nonce"]; exists || continuityArgs["digest"] == nil {
				t.Fatal("expected a continuity presentation with a digest and no nonce")
			}
			continuityArgs["channel_nonce"] = nonce
			assertToolResult(t, readToolCall(t, continuity, acknowledgeTool, continuityArgs), contract.CodeForbidden)
			if count := len(f.requestsFor("governance.acknowledge", "")); count != 0 {
				t.Fatalf("local enrollment refusals made %d acknowledge requests", count)
			}

			peer.send(toolCallJSON(t, 2, acknowledgeTool, meta))
			request := f.await("governance.acknowledge", "", 1)[0]
			if request.Body["intent"] != scopedIntent || request.Body["digest"] != digest ||
				request.Body["channel_nonce"] != nil || request.Bearer != baseBearer || request.Key == "" {
				t.Fatal("enrollment did not use the CLI acknowledge path")
			}
			peer.send(toolCallJSON(t, 3, acknowledgeTool, meta))
			assertToolResult(t, waitToolReply(t, peer, "3"), contract.CodeForbidden)
			unblock()
			done := assertToolResult(t, waitToolReply(t, peer, "2"), result)
			if result == contract.CodeOutcomeUnknown && (done.Attempt == "" ||
				done.NextStep.Command != "agent-bus governance acknowledge --attempt "+done.Attempt) {
				t.Fatal("uncertain enrollment did not return the manual CLI replay command")
			}
			peer.send(toolCallJSON(t, 4, acknowledgeTool, meta))
			assertToolResult(t, waitToolReply(t, peer, "4"), contract.CodeForbidden)
			if count := len(f.requestsFor("governance.acknowledge", "")); count != 1 {
				t.Fatalf("duplicates made %d acknowledge requests", count)
			}
			if result == contract.CodeOK {
				f.await("observation.report", "wake_readiness", 1)
			}
			peer.input.Close()
			peer.finish(0, f)
		})
	}
}

// Risk: the text of a new code names an admin command or a setting. Every
// caller reads catalogue text, so it would teach an agent the admin surface.
// The exact command belongs in next_step.command, which the sender fills.
func TestAdminSettingsCodesNameNoAdminCommandOrSetting(t *testing.T) {
	var texts []surface
	for _, code := range []contract.Code{
		contract.CodeAdminSettingsInvalid, contract.CodeAdminSettingsMissing,
		contract.CodeAdminSettingInExport, contract.CodeRoleOwnerAmbiguous,
	} {
		message, step := contract.Message(code), contract.NextStepText(code)
		if message == "" || step == "" {
			t.Fatalf("%s has no catalogue text", code)
		}
		texts = append(texts, surface{"catalogue", string(code) + " message", message}, surface{"catalogue", string(code) + " next step", step})
	}
	for _, violation := range surfaceViolations(forbiddenNames(t), texts) {
		t.Error(violation)
	}
}

// Risk: on a server with no join tools wired, a call to either join tool
// falls through to a bound CLI command or reads as "not a member". Both must
// answer join_form_unavailable (D134).
func TestJoinToolsNotWiredAreUnavailable(t *testing.T) {
	for name, args := range map[string]string{"join_form": `{}`, "join_acknowledge": `{"digest":"` + digest + `"}`} {
		t.Run(name, func(t *testing.T) {
			index := slices.IndexFunc(advertisedTools, func(tool toolDescriptor) bool { return tool.Name == name })
			if index < 0 {
				t.Fatal("tool is not advertised")
			}
			var arguments map[string]any
			must(t, json.Unmarshal([]byte(args), &arguments))
			for _, tools := range []*channelTools{nil, {conversation: conversation}} {
				result, rpcErr := tools.call(t.Context(), map[string]any{"name": name, "arguments": arguments})
				if rpcErr != nil {
					t.Fatalf("call error = %+v", rpcErr)
				}
				raw, err := json.Marshal(result)
				must(t, err)
				var got struct {
					StructuredContent json.RawMessage
					IsError           bool
				}
				must(t, json.Unmarshal(raw, &got))
				var envelope struct{ Operation, Code string }
				must(t, json.Unmarshal(got.StructuredContent, &envelope))
				if !got.IsError || envelope.Code != string(contract.CodeJoinFormUnavailable) || envelope.Operation != toolsByName[name] {
					t.Fatalf("result = %s", raw)
				}
				instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(got.StructuredContent))
				must(t, err)
				must(t, compileStandaloneToolSchema(t, advertisedTools[index].OutputSchema).Validate(instance))
			}
		})
	}
}

// Risk: the join tools advertise enrol data or a join pair that has drifted
// from the slice-1 schema it copies, so a valid result fails the tool's own
// output schema, or an invalid one passes (D134).
func TestJoinToolDataCopiesMatchSliceOne(t *testing.T) {
	read := func(path string, pointer ...any) any {
		raw, err := os.ReadFile("../../docs/design/" + path)
		must(t, err)
		value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		must(t, err)
		for _, step := range pointer {
			if index, ok := step.(int); ok {
				value = value.([]any)[index]
			} else {
				value = value.(map[string]any)[step.(string)]
			}
		}
		if value == nil {
			t.Fatalf("%s has no %v", path, pointer)
		}
		return value
	}
	const tools = "slice-4a-contracts/schemas/local/mcp-tools.schema.json"
	withoutDescription := func(name string) any {
		copied := maps.Clone(read(tools, "$defs", name).(map[string]any))
		delete(copied, "description")
		return copied
	}
	data := []any{"allOf", 2, "then", "properties", "data"}
	if !reflect.DeepEqual(withoutDescription("enroll_data"), read("slice-1-contracts/schemas/cli/enroll.advance.response.schema.json", data...)) {
		t.Error("enroll_data differs from the data of cli.enroll.advance.response")
	}
	for _, surface := range []string{"http", "cli"} {
		source := read("slice-1-contracts/schemas/"+surface+"/join.choices.response.schema.json", append(data, "properties", "pairs", "items")...)
		if !reflect.DeepEqual(withoutDescription("join_pair"), source) {
			t.Errorf("join_pair differs from the pairs item of the %s join.choices response", surface)
		}
	}
}
