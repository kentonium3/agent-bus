package gates

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

// D113 states attach's wait on an unfinished acknowledgement. The package
// validators pass without its freeze row and its vectors, so this gate pins both.

const wakeWaitRow = "D113"

type wakeWaitVector struct {
	pkg, id     string
	code, state string
	command     bool // The answer gives a replay command.
}

var wakeWaitVectors = []wakeWaitVector{
	{sliceFourA, "wake-status-ack-needs-action", "acknowledgement_unsettled", "needs_action", true},
	{sliceFourA, "wake-status-ack-record-corrupt", "record_corrupt", "", false},
	{sliceFour, "wake-status-ack-saving", "acknowledgement_unsettled", "saving", false},
}

type wakeWaitAnswer struct {
	Operation, Code string
	Data            struct{ State string }
	NextStep        *struct{ Command *string } `json:"next_step"`
}

func (want wakeWaitVector) matches(step model.Step) bool {
	var got wakeWaitAnswer
	if step.CLI == nil || step.Expect == nil || json.Unmarshal(step.Expect.Body, &got) != nil {
		return false
	}
	return got.Operation == "wake.status" && got.Code == want.code && got.Data.State == want.state &&
		got.NextStep != nil && (got.NextStep.Command != nil) == want.command
}

func checkWakeWait(freeze []byte, suites map[string][]*model.Suite) []string {
	var failures []string
	if !slices.ContainsFunc(markdownLines(freeze), func(line string) bool {
		return strings.HasPrefix(line, "| "+wakeWaitRow+" |")
	}) {
		failures = append(failures, freezeMD+": no row "+wakeWaitRow)
	}
	for _, want := range wakeWaitVectors {
		var found *model.Vector
		for _, suite := range suites[want.pkg] {
			for i := range suite.Vectors {
				if suite.Vectors[i].ID == want.id {
					found = &suite.Vectors[i]
				}
			}
		}
		switch {
		case found == nil:
			failures = append(failures, want.pkg+": no vector "+want.id)
		case !slices.Contains(found.Cites, wakeWaitRow):
			failures = append(failures, want.id+": does not cite "+wakeWaitRow)
		case found.CI == nil || !*found.CI:
			failures = append(failures, want.id+": must declare ci:true")
		case !slices.ContainsFunc(found.Steps, want.matches):
			failures = append(failures, want.id+": no wake status step expects "+want.code+" "+want.state)
		}
	}
	return failures
}

func loadWakeWait(t *testing.T) ([]byte, map[string][]*model.Suite, *jsonschema.Compiler) {
	t.Helper()
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	freeze, err := os.ReadFile(filepath.Join(root, freezeMD))
	if err != nil {
		t.Fatal(err)
	}
	suites := make(map[string][]*model.Suite)
	var compiler *jsonschema.Compiler
	for _, dir := range []string{sliceFourA, sliceFour} {
		pkg, findings := load.Load(filepath.Join(root, dir))
		if len(findings) != 0 {
			t.Fatalf("load %s: %v", dir, findings)
		}
		suites[dir] = pkg.Suites
		if dir == sliceFourA {
			compiler = load.NewCompiler(pkg)
		}
	}
	return freeze, suites, compiler
}

func TestWakeWaitRowAndVectors(t *testing.T) {
	freeze, suites, _ := loadWakeWait(t)
	if failures := checkWakeWait(freeze, suites); len(failures) != 0 {
		t.Fatalf("real tree:\n%s", strings.Join(failures, "\n"))
	}

	// The check must notice each removal.
	without := bytes.ReplaceAll(freeze, []byte("| "+wakeWaitRow+" |"), []byte("| D000 |"))
	if failures := checkWakeWait(without, suites); len(failures) != 1 || !strings.Contains(failures[0], "no row") {
		t.Errorf("freeze row removed: got %v", failures)
	}
	for _, want := range wakeWaitVectors {
		reduced := make(map[string][]*model.Suite)
		for dir, list := range suites {
			for _, suite := range list {
				kept := *suite
				kept.Vectors = slices.DeleteFunc(slices.Clone(suite.Vectors), func(vector model.Vector) bool {
					return vector.ID == want.id
				})
				reduced[dir] = append(reduced[dir], &kept)
			}
		}
		if failures := checkWakeWait(freeze, reduced); len(failures) != 1 || !strings.Contains(failures[0], "no vector "+want.id) {
			t.Errorf("vector %s removed: got %v", want.id, failures)
		}
	}
}

func TestWakeWaitSchemas(t *testing.T) {
	_, _, compiler := loadWakeWait(t)
	const (
		answer = `{"schema_version":1,"operation":"wake.status","status":"refused","code":"acknowledgement_unsettled",
			"message":"The acknowledgement for this conversation is not finished on this machine.","warnings":[],"exclusions":[],`
		text    = `"next_step":{"text":"Run the command if one is given. Otherwise wait. attach continues by itself.","command":`
		replay  = `"agent-bus governance acknowledge --attempt exampleatt"}`
		data    = `"data":{"conversation_ref":"example-conv","deadline":"2026-12-21T23:30:00.000Z","state":`
		waiting = `{"schema_version":1,"conversation_ref":"example-conv","intent":"j-example0000000000000000022",
			"attempt":"exampleatt","deadline":"2026-12-21T23:30:00.000Z","waiting":true`
	)
	for _, group := range []struct {
		schema string
		cases  []struct {
			name, instance string
			valid          bool
		}
	}{
		{"urn:agent-bus:contract:cli.wake.status.response:1", []struct {
			name, instance string
			valid          bool
		}{
			{"needs action", answer + data + `"needs_action"},` + text + replay + `}`, true},
			{"saving", answer + data + `"saving"},` + text + `null}}`, true},
			{"command on saving", answer + data + `"saving"},` + text + replay + `}`, false},
			{"no command on needs action", answer + data + `"needs_action"},` + text + `null}}`, false},
			{"another command", answer + data + `"needs_action"},` + text + `"agent-bus enroll advance"}}`, false},
			{"extra field", answer + data + `"saving","attempt":"exampleatt"},` + text + `null}}`, false},
			{"missing deadline", answer + `"data":{"conversation_ref":"example-conv","state":"saving"},` + text + `null}}`, false},
			{"missing state", answer + `"data":{"conversation_ref":"example-conv","deadline":"2026-12-21T23:30:00.000Z"},` + text + `null}}`, false},
			{"unknown state", answer + data + `"none"},` + text + `null}}`, false},
			{"null data", answer + `"data":null,` + text + `null}}`, false},
			{"no next step", answer + data + `"saving"},"next_step":null}`, false},
			{"corrupt wait file", `{"schema_version":1,"operation":"wake.status","status":"refused","code":"record_corrupt",
				"message":"A stored record failed validation at its own version.","warnings":[],"exclusions":[],"data":{"role":"attach"},
				"next_step":{"text":"Stop writing; inspect, then restore the record from backup.","command":null}}`, true},
			{"wait data on another refusal", `{"schema_version":1,"operation":"wake.status","status":"refused","code":"credential_missing",
				"message":"No credential is provisioned for this bus.","warnings":[],"exclusions":[],` + data + `"saving"},` + text + `null}}`, false},
		}},
		{"urn:agent-bus:contract:local.attach-wait:1", []struct {
			name, instance string
			valid          bool
		}{
			{"waiting", waiting + `}`, true},
			{"not waiting", strings.Replace(waiting, `"waiting":true`, `"waiting":false`, 1) + `}`, true},
			{"extra field", waiting + `,"state":"saving"}`, false},
			{"missing intent", strings.Replace(waiting, `"intent":"j-example0000000000000000022",`, "", 1) + `}`, false},
			{"missing attempt", strings.Replace(waiting, `"attempt":"exampleatt",`, "", 1) + `}`, false},
			{"missing deadline", strings.Replace(waiting, `"deadline":"2026-12-21T23:30:00.000Z",`, "", 1) + `}`, false},
			{"missing waiting", strings.Replace(waiting, `,"waiting":true`, "", 1) + `}`, false},
			{"missing conversation", strings.Replace(waiting, `"conversation_ref":"example-conv",`, "", 1) + `}`, false},
			{"missing version", strings.Replace(waiting, `"schema_version":1,`, "", 1) + `}`, false},
			{"waiting is not a boolean", strings.Replace(waiting, `"waiting":true`, `"waiting":"yes"`, 1) + `}`, false},
		}},
	} {
		schema, err := compiler.Compile(group.schema)
		if err != nil {
			t.Errorf("compile %s: %v", group.schema, err)
			continue
		}
		for _, item := range group.cases {
			instance, err := jsonschema.UnmarshalJSON(strings.NewReader(item.instance))
			if err != nil {
				t.Fatalf("%s: %v", item.name, err)
			}
			if err := schema.Validate(instance); (err == nil) != item.valid {
				t.Errorf("%s, %s: valid = %v, want %v", group.schema, item.name, err == nil, item.valid)
			}
		}
	}
}
