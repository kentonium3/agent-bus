package cli

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/docs/design/slice-1-contracts"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
)

const contractDir = "../../docs/design/slice-1-contracts"

func TestWakeCLIResponseSchemas(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-4a-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	compiler := load.NewCompiler(pkg)
	requests := 0
	fixture := wpFake(t, func(*http.Request) (int, []byte) {
		requests++
		return 0, nil
	})
	exit, raw, _ := wpMain(t, "", "wake", "configure", "--conversation", wpConversation, "--wake", "off")
	if exit != contract.ExitCode(contract.CodeOutcomeUnknown) {
		t.Fatalf("configure setup returned exit %d", exit)
	}
	attempt := wpAttempt(t, fixture.local, raw)

	for _, tc := range []struct {
		name, command string
		args          []string
		code          contract.Code
	}{
		{"discard", "configure", []string{"--attempt", attempt.Ref, "--discard"}, contract.CodeOK},
		{"configure missing root", "configure", []string{"--root=", "--conversation", wpConversation, "--wake", "off"}, contract.CodeRootNotFound},
		{"status missing root", "status", []string{"--root="}, contract.CodeRootNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exit, raw, _ := wpMain(t, "", append([]string{"wake", tc.command}, tc.args...)...)
			var reply map[string]any
			if err := json.Unmarshal(raw, &reply); err != nil {
				t.Fatal(err)
			}
			if exit != contract.ExitCode(tc.code) || reply["code"] != string(tc.code) || requests != 1 {
				t.Fatalf("exit %d, code %v, writes %d", exit, reply["code"], requests)
			}
			schema, err := compiler.Compile("urn:agent-bus:contract:cli.wake." + tc.command + ".response:1")
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(reply); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAcknowledgeResultForms(t *testing.T) {
	const operation = "governance.acknowledge"
	pkg, findings := load.Load(contractDir)
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli." + operation + ".response:1")
	if err != nil {
		t.Fatal(err)
	}

	digest := strings.Repeat("a", 64)
	session := wpSessionView(wpSession, "idle")
	session.LeaseDeadline = continuityTime
	intent := map[string]any{
		"intent":  core.IntentView{ID: wpIntent, State: "joined", Deadline: continuityTime},
		"session": session,
		"acknowledgement": map[string]string{
			"digest": digest, "state": "current", "acknowledged_at": continuityTime,
		},
	}
	for _, tc := range []struct {
		name       string
		data       any
		valid      bool
		schemaOnly bool
	}{
		{"intent", intent, true, false},
		{"project", map[string]string{"scope": "project", "digest": digest, "state": "current", "acknowledged_at": continuityTime}, true, false},
		{"program", map[string]string{"scope": "program:p", "digest": digest, "state": "current", "acknowledged_at": continuityTime}, true, false},
		{"missing time", map[string]string{"scope": "project", "digest": digest, "state": "current"}, false, false},
		// The wire decoder checks types and required fields. The schema enforces the state value.
		{"stale", map[string]string{"scope": "project", "digest": digest, "state": "stale", "acknowledged_at": continuityTime}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.schemaOnly {
				if got := validResult(operation, jsonValue(tc.data)); got != tc.valid {
					t.Errorf("validResult = %t, want %t", got, tc.valid)
				}
			}
			var envelope any
			if err := json.Unmarshal(wpOK(operation, tc.data), &envelope); err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(envelope); (err == nil) != tc.valid {
				t.Errorf("schema validation error = %v, want valid = %t", err, tc.valid)
			}
		})
	}
}

func TestAcknowledgeResultShapeParity(t *testing.T) {
	const operation = "governance.acknowledge"
	cliSchema := readResultSchema("cli", operation)
	httpForms := resultDefs.forms(readResultSchema("http", operation), false)
	matchesHTTP := func(schema *resultSchema) bool {
		// DeepEqual compares every form and nested member. Acknowledgement shapes have
		// nil Check callbacks. A distinct shape with a non-nil callback fails this pin.
		return reflect.DeepEqual(resultDefs.forms(schema, false), httpForms)
	}
	if !matchesHTTP(cliSchema) {
		t.Error("CLI and HTTP acknowledgement result shapes differ")
	}
	t.Run("without standing", func(t *testing.T) {
		withoutStanding := *cliSchema
		withoutStanding.OneOf = slices.DeleteFunc(slices.Clone(cliSchema.OneOf), func(branch *resultSchema) bool {
			return slices.Contains(branch.Required, "scope")
		})
		if len(withoutStanding.OneOf) != len(cliSchema.OneOf)-1 {
			t.Fatal("expected to remove one standing branch")
		}
		if matchesHTTP(&withoutStanding) {
			t.Error("comparison matched despite the missing standing branch")
		}
	})
}

func TestShapesDrift(t *testing.T) {
	disk := os.DirFS(contractDir)
	const pattern = "schemas/cli/*.response.schema.json"
	paths, err := fs.Glob(slice1contracts.FS, pattern)
	if err != nil || len(paths) == 0 {
		t.Fatalf("finding CLI schemas: %v, %v", paths, err)
	}
	diskPaths, err := fs.Glob(disk, pattern)
	if err != nil || !slices.Equal(paths, diskPaths) {
		t.Fatalf("CLI schema files differ from the embedded set (%v)", err)
	}
	paths = append(paths, "schemas/common.schema.json", "schemas/events/alert.schema.json",
		"schemas/http/health.live.response.schema.json", "schemas/http/health.ready.response.schema.json",
		"schemas/http/observation.report.response.schema.json")
	for _, path := range paths {
		source, err := fs.ReadFile(disk, path)
		if err != nil {
			t.Fatal(err)
		}
		embedded, err := slice1contracts.FS.ReadFile(path)
		if err != nil || !bytes.Equal(source, embedded) {
			t.Errorf("%s differs from embedded schema (%v)", path, err)
		}
	}
}

func TestShapesVectors(t *testing.T) {
	pkg, findings := load.Load(contractDir)
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	// Risk (agent-bus#244): a member with alternative forms is checked for
	// presence only, so a malformed bus reply reaches the caller as a valid
	// result. Each row replaces one member of a valid vector result.
	malformed := []struct {
		operation, view, member string
		value                   any
		seen                    bool
	}{
		{"commitment.create", "commitment", "owner", map[string]any{}, false},
		{"commitment.create", "commitment", "created_by", 7, false},
		{"commitment.keep", "commitment", "end", map[string]any{"by": "operator"}, false},
		{"wait.declare", "wait", "subject", map[string]any{"request": "m-example"}, false},
		// A value that fits no single alternative: members of two competing forms.
		{"commitment.create", "commitment", "owner", map[string]any{"role": "example-role", "seat": "example-seat"}, false},
		{"commitment.keep", "commitment", "end", map[string]any{"by": "operator", "at": "2000-01-01T00:00:00.000Z", "evidence_ref": "x", "reason": "x"}, false},
		{"wait.declare", "wait", "subject", map[string]any{"commitment": "cm-example", "request": "m-example", "delivery": "d-example"}, false},
		// declared_by is the string "operator" or an object with a role and an optional seat.
		{"wait.declare", "wait", "declared_by", 7, false},
		{"wait.declare", "wait", "declared_by", "example-role", false},
		{"wait.declare", "wait", "declared_by", nil, false},
		{"wait.declare", "wait", "declared_by", map[string]any{"seat": "example-seat"}, false},
		{"wait.declare", "wait", "declared_by", map[string]any{"role": "example-role", "seat": 7}, false},
	}
	for _, suite := range pkg.Suites {
		if !strings.HasPrefix(suite.File, "vectors/cli") {
			continue
		}
		for _, vector := range suite.Vectors {
			for _, step := range vector.Steps {
				if step.CLI == nil || step.Expect == nil || len(step.Expect.Body) == 0 {
					continue
				}
				var reply decodedReply
				if err := json.Unmarshal(step.Expect.Body, &reply); err != nil {
					t.Fatalf("%s/%s: %v", vector.ID, step.Label, err)
				}
				if reply.Status != "ok" {
					continue
				}
				if !validVectorResult(reply, step.CLI.Argv) {
					t.Errorf("%s/%s: invalid %s result", vector.ID, step.Label, reply.Operation)
				}
				for i, row := range malformed {
					var data map[string]map[string]any
					if row.operation != reply.Operation || json.Unmarshal(reply.Data, &data) != nil || data[row.view] == nil {
						continue
					}
					data[row.view][row.member] = row.value
					if malformed[i].seen = true; validResult(reply.Operation, jsonValue(data)) {
						t.Errorf("%s/%s: %s result with a malformed %s is valid", vector.ID, step.Label, reply.Operation, row.member)
					}
				}
			}
		}
	}
	for _, row := range malformed {
		if !row.seen {
			t.Errorf("no CLI vector result exercised the malformed %s %s row", row.operation, row.member)
		}
	}
}

// Guard the hand-copied controller result rows against the slice-5 vectors.
func TestControllerResultShapesVectors(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-5-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	seen := make(map[string]int)
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			for _, step := range vector.Steps {
				if step.Expect == nil {
					continue
				}
				switch step.Expect.Schema {
				case "urn:agent-bus:contract:cli.controller.snapshot.response:1",
					"urn:agent-bus:contract:cli.controller.status.response:1":
					if step.CLI == nil {
						continue
					}
				case "urn:agent-bus:contract:op.controller.snapshot.response:1":
					// The CLI uses this HTTP result, and slice 5 ships no successful CLI snapshot vector.
					if step.HTTP == nil {
						continue
					}
				default:
					continue
				}
				var reply decodedReply
				if err := json.Unmarshal(step.Expect.Body, &reply); err != nil {
					t.Fatalf("%s%s: %v", suite.File, step.Pointer, err)
				}
				if reply.Status != "ok" {
					continue
				}
				seen[reply.Operation]++
				if _, known := controllerResultShapes[reply.Operation]; !known || !validResult(reply.Operation, reply.Data) {
					t.Errorf("%s%s: invalid %s result", suite.File, step.Pointer, reply.Operation)
				}
			}
		}
	}
	for _, operation := range []string{"controller.snapshot", "controller.status"} {
		if seen[operation] == 0 {
			t.Errorf("no successful %s vector tested", operation)
		}
	}
}

func validVectorResult(reply decodedReply, argv []string) bool {
	cmd, known := commandFor(reply.Operation)
	if !slices.Contains(argv, "--discard") && (!known || cmd.method != "") {
		return validResult(reply.Operation, reply.Data)
	}
	// Local commands and discard results never enter the bus reply decoder.
	for _, shape := range resultDefs.forms(readResultSchema("cli", reply.Operation), true) {
		if _, invalid := contract.Decode(reply.Data, shape); invalid == nil {
			return true
		}
	}
	return false
}
