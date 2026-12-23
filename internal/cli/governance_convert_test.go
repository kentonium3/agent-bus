package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// cliResponseSchema compiles the published schema of a command's CLI result.
func cliResponseSchema(t *testing.T, operation string) *jsonschema.Schema {
	t.Helper()
	root := filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas")
	compiler := jsonschema.NewCompiler()
	for _, path := range []string{"common.schema.json", "envelope.schema.json", filepath.Join("cli", operation+".response.schema.json")} {
		f, err := os.Open(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(doc.(map[string]any)["$id"].(string), doc); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile("urn:agent-bus:contract:cli." + operation + ".response:1")
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func convertStub(result ConvertedExport, err error, seen *[]string) Handlers {
	return GovernanceConvert(func(export []byte, root string) (ConvertedExport, error) {
		if seen != nil {
			*seen = append(*seen, string(export), root)
		}
		return result, err
	})
}

func runConvert(t *testing.T, handlers Handlers, args ...string) (int, map[string]any) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := MainWithHandlers(append([]string{"governance", "convert", "--json"}, args...), nil, &stdout, &stderr, handlers)
	var envelope map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("output is not one envelope: %v: %s", err, stdout.Bytes())
	}
	return exit, envelope
}

// Risk: the converter replaces a file the operator still needs, leaves a
// partial output behind a refusal, or reports a comparison that did not run.
func TestGovernanceConvertWritesOnlyANewFile(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "export.json"), filepath.Join(dir, "export.v3.json")
	if err := os.WriteFile(in, []byte(`{"example":"input"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	converted := ConvertedExport{Export: []byte("{\"example\": \"output\"}\n"), Dropped: []string{"/export/expiry"}}
	var seen []string
	exit, envelope := runConvert(t, convertStub(converted, nil, &seen), "--export-file", in, "--out", out)
	want := map[string]any{"dropped": []any{"/export/expiry"}, "out": out, "comparison": "unchecked", "differs": []any{}}
	if exit != 0 || envelope["operation"] != "governance.convert" || envelope["code"] != "ok" || !reflect.DeepEqual(envelope["data"], want) {
		t.Fatalf("exit %d, envelope %v, want data %v", exit, envelope, want)
	}
	if !reflect.DeepEqual(seen, []string{`{"example":"input"}`, ""}) {
		t.Fatalf("the conversion saw %q", seen)
	}
	written, err := os.ReadFile(out)
	// The export holds the team's rules, so only its owner may read it. The
	// platform check holds on Windows too, where mode bits say nothing.
	if ownerErr := platform.CheckOwnerOnly(out); err != nil || ownerErr != nil || string(written) != string(converted.Export) {
		t.Fatalf("output %q, %v, %v", written, err, ownerErr)
	}
	if input, _ := os.ReadFile(in); string(input) != `{"example":"input"}` {
		t.Fatalf("the input changed: %s", input)
	}

	// A second run finds the output and changes nothing.
	exit, envelope = runConvert(t, convertStub(ConvertedExport{Export: []byte("other\n")}, nil, nil), "--export-file", in, "--out", out)
	if after, _ := os.ReadFile(out); exit == 0 || envelope["code"] != "state_conflict" || string(after) != string(converted.Export) {
		t.Fatalf("existing output: exit %d, code %v, file %q", exit, envelope["code"], after)
	}
	// Neither does converting onto the input itself.
	if exit, envelope = runConvert(t, convertStub(converted, nil, nil), "--export-file", in, "--out", in); exit == 0 || envelope["code"] != "state_conflict" {
		t.Fatalf("output over the input: exit %d, code %v", exit, envelope["code"])
	}

	// With a root, the comparison the conversion made is reported.
	checked := ConvertedExport{Export: []byte("{}\n"), Dropped: []string{"/export/roles/0/limit"}, Differs: []string{"/export/roles/0/limit"}, Checked: true}
	other := filepath.Join(dir, "checked.json")
	seen = nil
	exit, envelope = runConvert(t, convertStub(checked, nil, &seen), "--export-file", in, "--out", other, "--root", "/example/root")
	data, _ := envelope["data"].(map[string]any)
	if exit != 0 || data["comparison"] != "checked" || !reflect.DeepEqual(data["differs"], []any{"/export/roles/0/limit"}) || seen[1] != "/example/root" {
		t.Fatalf("exit %d, data %v, root %q", exit, data, seen)
	}

	// A refused input writes nothing and names the member at fault.
	refused := contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{"pointer": "/export/roles/0/grants/0", "reason": "format"})
	unwritten := filepath.Join(dir, "unwritten.json")
	exit, envelope = runConvert(t, convertStub(ConvertedExport{}, refused, nil), "--export-file", in, "--out", unwritten)
	data, _ = envelope["data"].(map[string]any)
	if _, err := os.Stat(unwritten); exit == 0 || envelope["code"] != "request_invalid" || data["pointer"] != "/export/roles/0/grants/0" || !os.IsNotExist(err) {
		t.Fatalf("refused input: exit %d, envelope %v, stat %v", exit, envelope, err)
	}
	for name, args := range map[string][]string{
		"missing input":           {"--export-file", filepath.Join(dir, "absent.json"), "--out", unwritten},
		"missing out":             {"--export-file", in},
		"missing input option":    {"--out", unwritten},
		"output directory absent": {"--export-file", in, "--out", filepath.Join(dir, "absent", "out.json")},
	} {
		exit, envelope = runConvert(t, convertStub(converted, nil, nil), args...)
		wantCode := map[string]string{"missing input": "not_found", "output directory absent": "unsafe_location"}[name]
		if wantCode == "" {
			wantCode = "usage_invalid"
		}
		if _, err := os.Stat(unwritten); exit == 0 || envelope["code"] != wantCode || !os.IsNotExist(err) {
			t.Errorf("%s: exit %d, code %v, want %s", name, exit, envelope["code"], wantCode)
		}
	}
	cmd, _ := commandFor("governance.convert")
	if cmd.class != operator || cmd.method != "" || cmd.bearer != noBearer || cmd.keyed {
		t.Fatalf("governance convert must be a local operator command: %+v", cmd)
	}
}

// Risk: a refused export leaves the operator without the command that repairs
// it, or with one a shell reads differently from the path they gave (FR-024).
func TestRefusedExportNamesItsRepairCommand(t *testing.T) {
	refused := func(operation string, refusal *contract.Refusal) Reply {
		return Reply{Code: refusal.Code, Raw: contract.RefusalEnvelope(operation, refusal)}
	}
	obsolete := contract.Refuse(contract.CodeAdminSettingInExport).WithData(map[string]any{"members": []string{"/export/expiry"}, "required_version": 3})
	long := "/example/" + strings.Repeat("long-directory/", 20) + "export.json"
	publishLong := []string{"governance", "publish", "--export-file", long, "--digest", strings.Repeat("0", 64), "--expected-revision", "0"}
	for _, tc := range []struct {
		name    string
		args    []string
		refusal *contract.Refusal
		command any // next_step.command
		data    any // data.command, when the command is too long for the next step
		windows bool
	}{
		{"plan", []string{"governance", "plan", "--export-file", "/work/export.json"}, obsolete,
			"agent-bus governance convert --export-file '/work/export.json' --out '/work/export.v3.json'", nil, false},
		{"publish, quoted path", []string{"governance", "publish", "--export-file", "/work/it's here/export v2.json", "--digest", strings.Repeat("0", 64), "--expected-revision", "0"}, obsolete,
			`agent-bus governance convert --export-file '/work/it'\''s here/export v2.json' --out '/work/it'\''s here/export v2.v3.json'`, nil, false},
		// PowerShell doubles a quote and also reads the typographic quotes as
		// delimiters, so a path that holds one must not end the word.
		{"plan on Windows", []string{"governance", "plan", "--export-file", `C:\work\it's ‘here’\export.json`, "--root", `C:\bus root`}, obsolete,
			`agent-bus governance convert --export-file 'C:\work\it''s ‘‘here’’\export.json' --out 'C:\work\it''s ‘‘here’’\export.v3.json' --root 'C:\bus root'`, nil, true},
		{"stale approval on Windows", []string{"governance", "publish", "--export-file", `C:\work\it's.json`, "--digest", strings.Repeat("0", 64), "--expected-revision", "0"},
			contract.Refuse(contract.CodeApprovalStale), `agent-bus governance plan --export-file 'C:\work\it''s.json'`, nil, true},
		{"path that looks like an option", []string{"governance", "plan", "--export-file=-export"}, obsolete,
			"agent-bus governance convert --export-file '-export' --out '-export.v3.json'", nil, false},
		{"no extension, with the root", []string{"governance", "plan", "--export-file", "export", "--root", "/example/bus root"}, obsolete,
			"agent-bus governance convert --export-file 'export' --out 'export.v3.json' --root '/example/bus root'", nil, false},
		{"long path", []string{"governance", "plan", "--export-file", long}, obsolete, nil,
			"agent-bus governance convert --export-file '" + long + "' --out '" + strings.TrimSuffix(long, ".json") + ".v3.json'", false},
		{"retry by attempt", []string{"governance", "publish", "--attempt", "example1"}, obsolete, "agent-bus governance convert", nil, false},
		{"stale approval", []string{"governance", "publish", "--export-file", "/work/export.v3.json", "--digest", strings.Repeat("0", 64), "--expected-revision", "0"},
			contract.Refuse(contract.CodeApprovalStale), "agent-bus governance plan --export-file '/work/export.v3.json'", nil, false},
		// Review round 1, item 4: a plan command too long for the next step.
		{"stale approval, long path", publishLong, contract.Refuse(contract.CodeApprovalStale), nil, "agent-bus governance plan --export-file '" + long + "'", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv, refusal := parseArgs(tc.args)
			if refusal != nil {
				t.Fatal(refusal)
			}
			reply := inv.exportRepair(refused(inv.operation, tc.refusal), tc.windows)
			// What the CLI prints is a result its published schema allows.
			var instance any
			if err := json.Unmarshal(reply.Raw, &instance); err != nil {
				t.Fatal(err)
			}
			if err := cliResponseSchema(t, inv.operation).Validate(instance); err != nil {
				t.Fatalf("the reply does not match the command's schema: %v", err)
			}
			var envelope struct {
				Data     map[string]any `json:"data"`
				NextStep struct {
					Text    string `json:"text"`
					Command any    `json:"command"`
				} `json:"next_step"`
			}
			if err := json.Unmarshal(reply.Raw, &envelope); err != nil {
				t.Fatal(err)
			}
			if envelope.NextStep.Command != tc.command || envelope.Data["command"] != tc.data || envelope.NextStep.Text != contract.NextStepText(tc.refusal.Code) {
				t.Fatalf("next step %+v, data.command %v; want %v and %v", envelope.NextStep, envelope.Data["command"], tc.command, tc.data)
			}
			if tc.refusal == obsolete && (!reflect.DeepEqual(envelope.Data["members"], []any{"/export/expiry"}) || envelope.Data["required_version"] != 3.0) {
				t.Fatalf("the server's data was lost: %v", envelope.Data)
			}
			// The same reply is what both output forms print.
			var human bytes.Buffer
			render(&human, inv.operation, reply, nil, false)
			shown := tc.command
			if shown == nil {
				shown = tc.data
			}
			if !strings.Contains(human.String(), shown.(string)) {
				t.Fatalf("plain output lacks the command: %s", human.String())
			}
		})
	}
	// Other refusals and other operations are left as the server sent them.
	for _, tc := range []struct {
		args    []string
		refusal *contract.Refusal
	}{
		{[]string{"governance", "plan", "--export-file", "/work/export.json"}, contract.Refuse(contract.CodeRequestInvalid)},
		{[]string{"program", "configure", "--export-file", "/work/program.json"}, contract.Refuse(contract.CodeAdminSettingInExport).WithData(map[string]any{"members": []string{"/floors"}})},
		{[]string{"governance", "publish", "--attempt", "example1"}, contract.Refuse(contract.CodeApprovalStale)},
	} {
		inv, _ := parseArgs(tc.args)
		before := refused(inv.operation, tc.refusal)
		if after := inv.exportRepair(before, false); !bytes.Equal(after.Raw, before.Raw) || after.Command != "" {
			t.Errorf("%v with %s was changed: %s", tc.args, tc.refusal.Code, after.Raw)
		}
	}
}
