package schemacheck

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func contractsPath(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		} else if !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate go.mod")
		}
		dir = parent
	}
	return filepath.Join(dir, "docs", "design", "slice-1-contracts")
}

func TestContracts(t *testing.T) {
	if err := Check(contractsPath(t)); err != nil {
		t.Fatal(err)
	}
}

func TestSlice6Schemas(t *testing.T) {
	base, _, problems := loadDocuments(contractsPath(t))
	extension, schemas, extensionProblems := loadDocuments(filepath.Join(filepath.Dir(contractsPath(t)), "slice-6-contracts"))
	if err := errors.Join(append(problems, extensionProblems...)...); err != nil {
		t.Fatal(err)
	}
	if len(schemas) != 20 {
		t.Fatalf("found %d slice-6 schemas, want 20", len(schemas))
	}
	for address, document := range extension {
		base[address] = document
	}
	compiler := newCompiler(base)
	for _, schema := range schemas {
		t.Run(filepath.Base(schema.file), func(t *testing.T) {
			compileSchema(t, compiler, schema.address)
		})
	}

	const releaseManifest = contractID + "local.release-manifest:1"
	checkInstances(t, compileSchema(t, compiler, releaseManifest+"#/$defs/file"), []instanceCase{
		{"platform binary", `"agent-bus-windows-arm64.exe"`, true},
		{"device with extension", `"cOm1.exe"`, false},
		{"trailing dot", `"agent-bus."`, false},
		{"path separator", `"release/agent-bus"`, false},
	})
	checkInstances(t, compileSchema(t, compiler, releaseManifest+"#/$defs/version"), []instanceCase{
		{"pre-release", `"0.6.0-rc.1"`, true},
		{"overlong version component", `"1234567.0.0"`, false},
	})

	const migration = `{"pre_stamp":{"format":2,"generation":1,"hat":"example","bus_origin":"https://example.invalid"},
		"target_format":3,"intent_generation":1,"evidence":`
	const ceiling = `,"snapshot":"store-f2-g1-example","snapshot_sha256":"` +
		"0000000000000000000000000000000000000000000000000000000000000001" + `","generation_after":2`
	checkInstances(t, compileSchema(t, compiler, contractID+"local.install-pointer:1#/$defs/migration"), []instanceCase{
		{"chain with frozen ceiling", migration + `"chain"` + ceiling + `}`, true},
		{"chain without ceiling", migration + `"chain"}`, false},
		{"ambiguous evidence", migration + `"ambiguous"}`, true},
		{"ambiguous evidence with trusted ceiling", migration + `"ambiguous"` + ceiling + `}`, false},
	})
	checkManagedUpdateJournal(t, compiler)
	checkInstallServiceResponses(t, compiler)
	checkMachineInstallContracts(t, compiler)
}

func checkManagedUpdateJournal(t *testing.T, compiler *jsonschema.Compiler) {
	t.Helper()
	const journal = `{
		"schema_version":1,"operation_id":"u-00000000000000000000000001",
		"operation":"install.apply","state":"closed","result":"ok","effects":[],
		"approval":{"digest":"%[1]s","approved_at":"2026-12-01T18:00:00.001Z","approver":"operator"},
		"resume":{"executable":"/install/installer","argv":["install","apply"],"command":"/install/installer install apply"},
		"plan":{"operation":"install.apply","install_root":"/install",
			"scope":{"kind":"binary+store","bus_root":"/bus"},
			"store":{"format":3,"generation":4,"hat":"example","bus_origin":"https://bus.example.test"},
			"release":{"id":"1.1.0-000000000000","version":"1.1.0","store_format":3,
				"manifest_sha256":"%[1]s","artefact_sha256":"%[1]s","source":"/release"},
			"from":{"release_id":"1.0.0-000000000000","manifest_sha256":"%[1]s"},
			"controller":{"unit":"agent-bus-controller-000000000001","manager":"systemd"},
			"target_format":3,"steps":["stage","switch","check"]},
		"steps":[
			{"name":"approved","at":"2026-12-01T18:00:00.001Z","outcome":"approved","code":null},
			{"name":"controller_stopping","at":"2026-12-01T18:00:01.001Z","outcome":"active","code":null},
			{"name":"controller_stopped","at":"2026-12-01T18:00:02.001Z","outcome":"graceful","code":null},
			{"name":"finalizing","at":"2026-12-01T18:00:03.001Z","outcome":"","code":"ok"},
			{"name":"controller_starting","at":"2026-12-01T18:00:04.001Z","outcome":"prior_run:none","code":null},
			{"name":"controller_started","at":"2026-12-01T18:00:05.001Z","outcome":"active","code":"ok"}
		]
	}`
	success := fmt.Sprintf(journal, strings.Repeat("0", 64))
	schema := compileSchema(t, compiler, contractID+"local.update-journal:1")
	machine := strings.NewReplacer(
		`"scope":{"kind":"binary+store","bus_root":"/bus"},`, `"scope":{"kind":"binary","bus_root":null},`,
		`"store":{"format":3,"generation":4,"hat":"example","bus_origin":"https://bus.example.test"},`, `"store":null,`,
		`"controller":{"unit":"agent-bus-controller-000000000001","manager":"systemd"},`,
		`"suites":[{"bus_root":"/bus","unit":"agent-bus-controller-000000000001","manager":"systemd","state":"running",
			"store":{"format":3,"hat":"example","bus_origin":"https://bus.example.test"},"store_action":null}],`,
		`["stage","switch","check"]`, `["stage","stop","switch","check","start"]`,
		`"name":"controller_stopping",`, `"name":"controller_stopping","bus_root":"/bus",`,
		`"name":"controller_stopped",`, `"name":"controller_stopped","bus_root":"/bus",`,
		`"name":"controller_starting",`, `"name":"controller_starting","bus_root":"/bus",`,
		`"name":"controller_started",`, `"name":"controller_started","bus_root":"/bus",`,
	).Replace(success)
	checkInstances(t, schema, []instanceCase{
		{"successful managed update with no terminal reason", success, true},
		{"empty stop outcome", strings.Replace(success, `"outcome":"graceful"`, `"outcome":""`, 1), false},
		{"machine service steps identify the operated suite", machine, true},
		{"machine stop missing its suite", strings.Replace(machine, `"name":"controller_stopping","bus_root":"/bus",`, `"name":"controller_stopping",`, 1), false},
		{"scoped stop with a machine key", strings.Replace(success, `"name":"controller_stopping",`, `"name":"controller_stopping","bus_root":"/bus",`, 1), false},
		{"machine decision keyed by suite", strings.Replace(machine, `"name":"finalizing",`, `"name":"finalizing","bus_root":"/bus",`, 1), false},
		{"machine migration milestone", strings.Replace(machine, `"name":"controller_stopped","bus_root":"/bus",`, `"name":"migrated",`, 1), false},
	})
}

func checkMachineInstallContracts(t *testing.T, compiler *jsonschema.Compiler) {
	t.Helper()
	const unit = `{"name":"agent-bus-controller-000000000001","manager":"systemd","file":"/units/fixture.service",
		"exec":"/install/current/agent-bus","bus_root":"/bus","install_root":"/install"}`
	start := contractID + "cli.controller.start.response:1#/$defs/unit"
	checkInstances(t, compileSchema(t, compiler, start), []instanceCase{
		{"real service manager", unit, true},
		{"record-only manager cannot start or stop", strings.Replace(unit, `"systemd"`, `"none"`, 1), false},
	})

	const suite = `{"bus_root":"/bus","unit":"agent-bus-controller-000000000001",
		"stop":"graceful","restart":"ready","command":null}`
	unverified := strings.Replace(suite, `"ready"`, `"unverified"`, 1)
	checkInstances(t, compileSchema(t, compiler, contractID+"cli.install.apply.response:1#/$defs/suite_result"), []instanceCase{
		{"ready without recovery command", suite, true},
		{"ready with recovery command", strings.Replace(suite, "null", `"agent-bus controller start"`, 1), false},
		{"unverified without recovery command", unverified, false},
		{"unverified with recovery command", strings.Replace(unverified, "null", `"agent-bus controller start"`, 1), true},
		{"unverified stop without recovery command", strings.Replace(suite, `"graceful"`, `"unverified"`, 1), false},
	})

	const target = `{"kind":"provider_wake","path":"/install/providers/wake/fixture.json"`
	digest := `,"content_sha256":"` + strings.Repeat("0", 64) + `"`
	remove := contractID + "cli.install.remove.response:1#/$defs/"
	checkInstances(t, compileSchema(t, compiler, remove+"target"), []instanceCase{
		{"provider file missing digest", target + "}", false},
		{"directory with digest", strings.Replace(target, "provider_wake", "install_metadata", 1) + digest + "}", false},
		{"protected target cannot be removed", strings.Replace(target, "provider_wake", "store", 1) + "}", false},
	})

	const pending = `{"operation":"install.remove","scope":"suite","operation_id":"u-00000000000000000000000001",
		"effects":["unit"],"removed":[]`
	const resume = `,"resume":{"executable":"/install/installer","argv":["install","remove"],"command":"/install/installer install remove"}`
	whole := strings.Replace(pending, `"suite"`, `"install"`, 1)
	checkInstances(t, compileSchema(t, compiler, remove+"pending"), []instanceCase{
		{"scoped removal includes original resume", pending + resume + "}", true},
		{"scoped removal without resume", pending + "}", false},
		{"whole removal with resume", whole + resume + "}", false},
	})
}

func checkInstallServiceResponses(t *testing.T, compiler *jsonschema.Compiler) {
	t.Helper()
	const restart = `{"schema_version":1,"operation":"install.apply","status":"ok","code":"restart_required",
		"message":"Applied and verified; it takes effect after a restart.","warnings":[],"exclusions":[],
		"next_step":{"text":"Run the restart commands in data.restart.units.","command":null},
		"data":{"restart":{"units":[
			{"unit":"agent-bus-controller-000000000001","bus_root":"/bus1","command":"/install/installer controller start --root /bus1 --restart"},
			{"unit":"agent-bus-controller-000000000002","bus_root":"/bus2","command":"/install/installer controller start --root /bus2 --restart"}
		]}}}`
	const incomplete = `{"schema_version":1,"operation":"install.apply","status":"refused","code":"previous_release_incomplete",
		"message":"The previous release is incomplete and cannot be restored.","warnings":[],"exclusions":[],
		"next_step":{"text":"Update to a complete release instead of rolling back.","command":null},
		"data":{"controller":{"code":"ok","command":"/install/installer controller start --root /bus"}}}`
	checkInstances(t, compileSchema(t, compiler, contractID+"cli.install.apply.response:1"), []instanceCase{
		{"two active units with separate restart commands", restart, true},
		{"two active units with an inline restart command", strings.Replace(restart,
			`"text":"Run the restart commands in data.restart.units.","command":null`,
			`"text":"Run the restart command in next_step.command.","command":"agent-bus controller start"`, 1), false},
		{"missing second restart command", strings.Replace(restart, `,"command":"/install/installer controller start --root /bus2 --restart"`, "", 1), false},
		{"incomplete previous release with restart evidence", incomplete, true},
	})

	const unverified = `{"schema_version":1,"operation":%q,"status":"uncertain","code":"service_unverified",
		"message":"The service manager accepted the request, but the controller's state was not confirmed.",
		"warnings":[],"exclusions":[],"next_step":{"text":%q,"command":%s},
		"data":{"unit":{"name":"agent-bus-controller-000000000001","manager":"systemd","file":"/units/fixture.service",
			"exec":"/install/current/agent-bus","bus_root":"/bus","install_root":"/install"},
			"action":"start","observed":"unknown","waited_seconds":30,"log":null%s}}`
	const recoveryText = "Read data.observed and the log in data.log, then run the recovery command in data.command."
	const ordinaryText = "Read data.observed and the log in data.log, then run the command again."
	const commandPrefix = "/install/"
	const commandSuffix = " controller start --root /bus --install-root /install"
	executable := strings.Repeat("x", 300-len(commandPrefix)-len(commandSuffix))
	limit := commandPrefix + executable + commandSuffix
	long := commandPrefix + executable + "x" + commandSuffix
	for _, op := range []string{"install.apply", "install.rollback"} {
		t.Run(op, func(t *testing.T) {
			schema := compileSchema(t, compiler, contractID+"cli."+op+".response:1")
			checkInstances(t, schema, []instanceCase{
				{"command at 300 characters", fmt.Sprintf(unverified, op, ordinaryText, fmt.Sprintf("%q", limit), ""), true},
				{"full recovery command over 300 characters", fmt.Sprintf(unverified, op, recoveryText, "null", fmt.Sprintf(`,"command":%q`, long)), true},
				{"long command in next_step", fmt.Sprintf(unverified, op, ordinaryText, fmt.Sprintf("%q", long), ""), false},
				{"missing full command", fmt.Sprintf(unverified, op, recoveryText, "null", ""), false},
				{"short command in fallback", fmt.Sprintf(unverified, op, recoveryText, "null", fmt.Sprintf(`,"command":%q`, limit)), false},
				{"null command with ordinary text", fmt.Sprintf(unverified, op, ordinaryText, "null", ""), false},
			})
		})
	}
}

func TestCheckLocalReferencesAndErrors(t *testing.T) {
	dir := t.TempDir()
	write := func(name, contents string) {
		t.Helper()
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("catalogue.json", `{}`)
	write("vectors/group/example.json", `{}`)
	write("schemas/root.schema.json", `{"$ref":"parts/value.schema.json"}`)
	write("schemas/parts/value.schema.json", `{"type":"integer"}`)
	if err := Check(dir); err != nil {
		t.Fatal(err)
	}

	write("schemas/remote.schema.json", `{"$ref":"https://example.invalid/schema"}`)
	write("schemas/broken.schema.json", `{"type":"not-a-type"}`)
	write("vectors/group/example.json", `{} {}`)
	write("catalogue.json", `{`)
	err := Check(dir)
	if err == nil {
		t.Fatal("expected failures")
	}
	for _, name := range []string{"remote.schema.json", "broken.schema.json", "example.json", "catalogue.json"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("missing error for %s in %v", name, err)
		}
	}
}

const commonDef = "urn:agent-bus:contract:common:1#/$defs/"
const contractID = "urn:agent-bus:contract:"

func contractCompiler(t *testing.T) *jsonschema.Compiler {
	t.Helper()
	documents, _, problems := loadDocuments(contractsPath(t))
	if err := errors.Join(problems...); err != nil {
		t.Fatal(err)
	}
	return newCompiler(documents)
}

func compileSchema(t *testing.T, compiler *jsonschema.Compiler, address string) *jsonschema.Schema {
	t.Helper()
	schema, err := compiler.Compile(address)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func decodeInstance(t *testing.T, source string) any {
	t.Helper()
	value, err := jsonschema.UnmarshalJSON(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	return value
}

type instanceCase struct {
	name, json string
	valid      bool
}

func checkInstances(t *testing.T, schema *jsonschema.Schema, cases []instanceCase) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			err := schema.Validate(decodeInstance(t, test.json))
			if (err == nil) != test.valid {
				t.Errorf("want valid=%t, got %v", test.valid, err)
			}
		})
	}
}

func TestAbsPathSchema(t *testing.T) {
	schema := compileSchema(t, contractCompiler(t), commonDef+"abs_path")
	for _, test := range []struct {
		name, path string
		valid      bool
	}{
		{"root", "/", true},
		{"4096 ASCII code points", "/" + strings.Repeat("x", 4095), true},
		{"4096 Unicode code points", "/" + strings.Repeat("\u00e9", 4095), true},
		{"4097 code points", "/" + strings.Repeat("x", 4096), false},
		{"relative", "relative", false},
		{"line feed", "/a\nb", false},
		{"carriage return", "/a\rb", false},
		{"line separator", "/a\u2028b", false},
		{"paragraph separator", "/a\u2029b", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := schema.Validate(test.path)
			if (err == nil) != test.valid {
				t.Errorf("want valid=%t, got %v", test.valid, err)
			}
		})
	}
}

func TestNativeAbsPathSchema(t *testing.T) {
	schema := compileSchema(t, contractCompiler(t), commonDef+"native_abs_path")
	for _, test := range []struct {
		name, path string
		valid      bool
	}{
		{"posix root", "/", true},
		{"posix", "/usr/bin/agent-bus", true},
		{"drive backslash", `C:\Users\example\agent-bus.exe`, true},
		{"drive slash", "d:/tools/agent-bus.exe", true},
		{"unc", `\\server\share\agent-bus.exe`, true},
		{"4096 code points", "/" + strings.Repeat("x", 4095), true},
		{"4097 code points", "/" + strings.Repeat("x", 4096), false},
		{"relative", "agent-bus.exe", false},
		{"drive relative", "C:agent-bus.exe", false},
		{"rooted without drive", `\agent-bus.exe`, false},
		{"dot relative", `.\agent-bus.exe`, false},
		{"unc without server", `\\\share`, false},
		{"line feed", "C:\\a\nb", false},
		{"carriage return", "/a\rb", false},
		{"line separator", "/a\u2028b", false},
		{"paragraph separator", "/a\u2029b", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := schema.Validate(test.path)
			if (err == nil) != test.valid {
				t.Errorf("want valid=%t, got %v", test.valid, err)
			}
		})
	}
}

func TestSharedDefs(t *testing.T) {
	compiler := contractCompiler(t)
	expiry := compileSchema(t, compiler, commonDef+"expiry")
	const expiryJSON = `{"session_lease_seconds":6,"heartbeat_seconds":3600,"retirement_seconds":12,
		"observation_interval_seconds":3600,"handover_lease_seconds":4,"join_intent_seconds":120,
		"launch_join_seconds":4,"stall_not_begun_seconds":8}`
	// The old bounds accepted both 3601 cases. The 3600 case pins both inclusive limits.
	checkInstances(t, expiry, []instanceCase{
		{"both at the cap", expiryJSON, true},
		{"heartbeat over cap", strings.Replace(expiryJSON, `"heartbeat_seconds":3600`, `"heartbeat_seconds":3601`, 1), false},
		{"observation over cap", strings.Replace(expiryJSON, `"observation_interval_seconds":3600`, `"observation_interval_seconds":3601`, 1), false},
	})

	// The old reason enum rejected these two reasons. Minimum was already allowed.
	checkInstances(t, compileSchema(t, compiler, commonDef+"refusal_data"), []instanceCase{
		{"duplicate item", `{"reason":"duplicate_item","pointer":"/to/1"}`, true},
		{"content type", `{"reason":"content_type","header":"Content-Type"}`, true},
		{"provider floor", `{"minimum":"1.0.0","program":"provider"}`, true},
	})

	const detail = `{"id":"d-example0000000000000000001","message":"m-example0000000000000000001",
		"recipient":"s-example0000000000000000001","consumption":"acknowledged","handover":"handed",
		"claim_epoch":1,"handover_epoch":1,"external_effect":null,"updated_at":"2000-01-01T00:00:00.000Z"`
	const effect = `,"effect_key":"0000000000000000000000000000000000000000000000000000000000000001"`
	const evidence = `,"evidence":[{"kind":"recovered_result","reference":"example-receipt","note":"Failure recorded"}]`
	// The old detail required evidence, so it rejected the metadata-only view.
	// The party and missing-effect-key cases preserve existing constraints.
	checkInstances(t, compileSchema(t, compiler, commonDef+"delivery_detail"), []instanceCase{
		{"party", detail + effect + evidence + "}", true},
		{"nonparty", detail + effect + "}", true},
		{"evidence without effect key", detail + evidence + "}", false},
	})
}

func TestCatalogueEnvelope(t *testing.T) {
	root := contractsPath(t)
	catalogue, err := readJSON(filepath.Join(root, "catalogue.json"))
	if err != nil {
		t.Fatal(err)
	}
	var catalogueCodes []string
	for _, item := range catalogue.(map[string]any)["codes"].([]any) {
		catalogueCodes = append(catalogueCodes, item.(map[string]any)["code"].(string))
	}
	if !slices.Contains(catalogueCodes, "lease_not_held") {
		t.Error("catalogue is missing lease_not_held")
	}
	if len(catalogueCodes) != 87 { // 75, the ten join outcome codes (D134), seat_name_too_long (D135) + location_not_writable (D136).
		t.Errorf("expected 87 catalogue codes, got %d", len(catalogueCodes))
	}
	for _, code := range []string{"acknowledgement_required", "protected_path_unsafe", "operator_stopped", "channel_not_ready", "conversation_held", "handshake_timeout", "channel_answer_stale", "channel_answer_not_consumed", "acknowledgement_unsettled", "service_unavailable", "service_unverified", "controller_unmanaged"} {
		if !slices.Contains(catalogueCodes, code) {
			t.Errorf("catalogue is missing %q", code)
		}
	}

	envelope, err := readJSON(filepath.Join(root, "schemas", "envelope.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	enum := envelope.(map[string]any)["properties"].(map[string]any)["code"].(map[string]any)["enum"].([]any)
	var envelopeCodes []string
	for _, code := range enum {
		envelopeCodes = append(envelopeCodes, code.(string))
	}
	slices.Sort(envelopeCodes)
	slices.Sort(catalogueCodes)
	if !slices.Equal(envelopeCodes, catalogueCodes) {
		t.Errorf("envelope codes = %v, catalogue codes = %v", envelopeCodes, catalogueCodes)
	}

	const refusal = `{"schema_version":1,"operation":"install.configure","status":"refused",
		"code":"prerequisite_missing","message":"A required program is missing or below its minimum version.",
		"next_step":{"text":"Install data.program at version data.minimum or later.","command":null},
		"warnings":[],"exclusions":[],"data":`
	checkInstances(t, compileSchema(t, contractCompiler(t), contractID+"envelope:1"), []instanceCase{
		{"provider below floor", refusal + `{"program":"provider","minimum":"2.0.0"}}`, true},
		{"provider absent", refusal + `{"program":"provider","minimum":null}}`, true},
		{"missing minimum", refusal + `{"program":"provider"}}`, false},
		{"missing program", refusal + `{"minimum":"2.0.0"}}`, false},
		{"null data", refusal + `null}`, false},
	})
}

func TestLocalSchemas(t *testing.T) {
	compiler := contractCompiler(t)
	const wake = `{"mcpServers":{"agent-bus":{"command":"/usr/local/bin/agent-bus","env":{},"args":`
	const conversation = `"00000000-0000-4000-8000-000000000012"`
	const launch = `"l-example0000000000000000123"`
	checkInstances(t, compileSchema(t, compiler, contractID+"local.wake-config:1"), []instanceCase{
		{"conversation only", wake + `["attach","--conversation",` + conversation + `]}}}`, true},
		{"launch and conversation", wake + `["attach","--launch-id",` + launch + `,"--conversation",` + conversation + `]}}}`, true},
		{"launch only", wake + `["attach","--launch-id",` + launch + `]}}}`, false},
		{"invalid launch id", wake + `["attach","--launch-id","invalid","--conversation",` + conversation + `]}}}`, false},
		{"extra launch arg", wake + `["attach","--launch-id",` + launch + `,"--conversation",` + conversation + `,"extra"]}}}`, false},
	})

	const client = `{"schema_version":1,"origin":"https://bus.example.test:8443","hat":"example-hat",
		"machine":"example-machine","connect":null,"trust_root_file":"/example/path",
		"terminal_program":"tmux","provider_program":"claude","launch_account":null,"account_switch_program":"sudo"`
	checkInstances(t, compileSchema(t, compiler, contractID+"local.client-config:1"), []instanceCase{
		{"absent", client + "}", true},
		{"30 seconds", client + `,"response_timeout_seconds":30}`, true},
		{"too short", client + `,"response_timeout_seconds":0}`, false},
		{"too long", client + `,"response_timeout_seconds":3601}`, false},
	})
}

func TestRequestSchemas(t *testing.T) {
	compiler := contractCompiler(t)
	const session = `"s-example0000000000000000001"`
	const message = `{"schema_version":1,"kind":"note","to":["role:worker"],"body":"Example"`
	checkInstances(t, compileSchema(t, compiler, contractID+"op.message.send.request:1"), []instanceCase{
		{"missing membership", message + "}", false},
		{"missing session", message + `,"project":"example-project"}`, false},
		{"missing project", message + `,"session":` + session + "}", false},
		{"membership", message + `,"session":` + session + `,"project":"example-project"}`, true},
	})

	const removal = `{"schema_version":1,"session":` + session + `,"dry_run":`
	const previewDigest = `,"expected_effects_sha256":"0000000000000000000000000000000000000000000000000000000000000001"`
	checkInstances(t, compileSchema(t, compiler, contractID+"op.session.remove.request:1"), []instanceCase{
		{"apply without digest", removal + "false}", false},
		{"apply with digest", removal + "false" + previewDigest + "}", true},
		{"preview without digest", removal + "true}", true},
		{"preview with digest", removal + "true" + previewDigest + "}", false},
	})
}

func TestHarnessSchema(t *testing.T) {
	schema := compileSchema(t, contractCompiler(t), contractID+"vector:1")
	for _, fixture := range []string{"root", "project", "team", "team_cli"} {
		t.Run(fixture, func(t *testing.T) {
			instance, err := readJSON(filepath.Join(contractsPath(t), "vectors", "fixtures", fixture+".json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(instance); err != nil {
				t.Fatal(err)
			}
		})
	}

	const suite = `{"schema_version":1,"suite":"example","title":"Harness example","surface":"rehearsal",
		"setup":"root","vectors":[{"id":"example","title":"Example steps","cites":["example"],"steps":[`
	checkInstances(t, schema, []instanceCase{
		{"new harness format", suite + `
			{"cli":{"actor":"worker","argv":["example","--json"]},"label":"send.1","expect":{"killed":true}},
			{"harness":{"action":"stderr_assert","args":{"step":"send.1","not_contains_vars":["attempt.retry_key"]}}},
			{"cli":{"actor":"worker","argv":["placeholder","--json"]},"subst":{"/cli/argv/0":"argv:choice"},"expect":{"killed":true}},
			{"http":{"actor":"worker","method":"POST","path":"/v1/example","auth":null,"idempotency_key":null,"body":{"time":0}},
				"omit_content_type":true,"subst":{"/http/body/time":"unix_ms:now"},
				"expect":{"schema":"urn:agent-bus:contract:envelope:1","status":400,"body":{}}},
			{"harness":{"action":"relay","args":{"mode":"partial_write","match":{"method":"POST","path":"/v1/example"},"times":1,"after_bytes":2}}},
			{"harness":{"action":"provider_handover","args":{"effect_key":"0000000000000000000000000000000000000000000000000000000000000001","expect":"accepted","dedup":false,"result":"failed","into":"handover"}}},
			{"harness":{"action":"fake_provider","args":{"version":"2.0.0","actor":"worker","wake_config":"/example/path","into":"wake"}}}
			]}]}`, true},
		{"on_launch", suite + `{"harness":{"action":"on_launch","args":{}}}]}]}`, false},
		{"fake_terminal", suite + `{"harness":{"action":"fake_terminal","args":{}}}]}]}`, false},
		{"launch_account", suite + `{"harness":{"action":"write_cli_state","args":{"actor":"worker","conversation":null,"launch_account":"worker"}}}]}]}`, false},
		{"stderr assertion without step", suite + `{"harness":{"action":"stderr_assert","args":{"not_contains_vars":["secret"]}}}]}]}`, false},
	})
}

func TestCheckVectorLabels(t *testing.T) {
	dir := t.TempDir()
	for _, subdir := range []string{"schemas", "vectors"} {
		if err := os.Mkdir(filepath.Join(dir, subdir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "catalogue.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "vectors", "example.json")
	const cli = `{"cli":{},"label":"known"}`
	const assertion = `{"harness":{"action":"stderr_assert","args":{"step":"known"}}}`
	const suite = `{"vectors":[{"id":"example","steps":[`
	for _, test := range []struct{ name, steps, wantError string }{
		{"nested earlier label", `{"harness":{"action":"background","args":{"steps":[` + cli + `]}}},` + assertion, ""},
		{"duplicate nested label", cli + `,{"harness":{"action":"schedule","args":{"steps":[` + cli + `]}}}`, `duplicate CLI step label "known"`},
		{"forward reference", assertion + "," + cli, `stderr_assert.step "known" must name an earlier CLI step`},
		{"unknown label", assertion, `stderr_assert.step "known" must name an earlier CLI step`},
		{"other vector label", cli + `]},{"id":"other","steps":[` + assertion, `stderr_assert.step "known" must name an earlier CLI step`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.WriteFile(file, []byte(suite+test.steps+`]}]}`), 0o600); err != nil {
				t.Fatal(err)
			}
			err := Check(dir)
			if test.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), file+": vector ") || !strings.Contains(err.Error(), test.wantError) {
				t.Errorf("want vector error %q, got %v", test.wantError, err)
			}
		})
	}
}
