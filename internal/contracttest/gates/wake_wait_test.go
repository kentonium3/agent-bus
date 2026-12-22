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
	command     string // What the answer's command starts with; empty for none.
}

var wakeWaitVectors = []wakeWaitVector{
	{sliceFourA, "wake-status-ack-needs-action", "acknowledgement_unsettled", "needs_action", "agent-bus governance acknowledge --attempt "},
	{sliceFourA, "wake-status-ack-record-corrupt", "record_corrupt", "", ""},
	{sliceFour, "wake-status-ack-saving", "acknowledgement_unsettled", "saving", "agent-bus wake status --conversation "},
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
	if got.Operation != "wake.status" || got.Code != want.code || got.Data.State != want.state || got.NextStep == nil {
		return false
	}
	if command := got.NextStep.Command; want.command == "" || command == nil {
		return want.command == "" && command == nil
	}
	return strings.HasPrefix(*got.NextStep.Command, want.command)
}

func harnessStep(step model.Step, action, args string) bool {
	var compact bytes.Buffer
	return step.Harness != nil && step.Harness.Action == action &&
		json.Compact(&compact, step.Harness.Args) == nil && compact.String() == args
}

// shape checks what a passing run cannot show by itself: the notification
// stream is marked once the instructions have arrived and before the
// acknowledgement is sent, and the status read is counted for bus requests.
func (want wakeWaitVector) shape(steps []model.Step) string {
	if want.state == "" {
		return ""
	}
	mark := slices.IndexFunc(steps, func(step model.Step) bool {
		return harnessStep(step, "fake_provider_assert", `{"notifications_mark":true}`)
	})
	sent := slices.IndexFunc(steps, func(step model.Step) bool {
		return step.CLI != nil && len(step.CLI.Argv) > 3 && step.CLI.Argv[1] == "governance" &&
			step.CLI.Argv[2] == "acknowledge" && step.CLI.Argv[3] != "--attempt"
	})
	read := slices.IndexFunc(steps, want.matches)
	switch {
	case mark < 0 || sent < mark || !strings.Contains(steps[mark].Subst["/note"], "{w3.intent}"):
		return "the stream must be marked after the instructions arrive and before the acknowledgement is sent"
	case read < 1 || read+1 >= len(steps) || !harnessStep(steps[read-1], "relay_reset_count", "{}") ||
		!harnessStep(steps[read+1], "relay_assert", `{"requests":0}`):
		return "the status read must be counted for bus requests"
	}
	return ""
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
		case want.shape(found.Steps) != "":
			failures = append(failures, want.id+": "+want.shape(found.Steps))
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

	// A changed step order or a dropped count must be noticed too.
	for name, change := range map[string]func([]model.Step) []model.Step{
		"marked after the acknowledgement is sent": func(steps []model.Step) []model.Step {
			steps[7], steps[8] = steps[8], steps[7]
			return steps
		},
		"marked without waiting for the instructions": func(steps []model.Step) []model.Step {
			steps[7].Subst = nil
			return steps
		},
		"must be counted": func(steps []model.Step) []model.Step { return steps[:len(steps)-1] },
	} {
		kept := *suites[sliceFourA][0]
		for _, suite := range suites[sliceFourA] {
			if slices.ContainsFunc(suite.Vectors, func(v model.Vector) bool { return v.ID == wakeWaitVectors[0].id }) {
				kept = *suite
			}
		}
		kept.Vectors = slices.Clone(kept.Vectors)
		for i := range kept.Vectors {
			if kept.Vectors[i].ID == wakeWaitVectors[0].id {
				kept.Vectors[i].Steps = change(slices.Clone(kept.Vectors[i].Steps))
			}
		}
		changed := map[string][]*model.Suite{sliceFourA: {&kept}, sliceFour: suites[sliceFour]}
		want := "marked after the instructions"
		if name == "must be counted" {
			want = name
		}
		if failures := checkWakeWait(freeze, changed); len(failures) != 1 || !strings.Contains(failures[0], want) {
			t.Errorf("%s: got %v", name, failures)
		}
	}
}

func TestWakeWaitSchemas(t *testing.T) {
	_, _, compiler := loadWakeWait(t)
	// Each invalid case below is a valid control with one thing changed.
	const (
		head   = `{"schema_version":1,"operation":"wake.status","status":"refused","code":"acknowledgement_unsettled",`
		words  = `"message":"The acknowledgement for this conversation is not finished on this machine.",`
		answer = head + words + `"warnings":[],"exclusions":[],`
		text   = `"next_step":{"text":"Run the command if one is given. Otherwise wait. attach continues by itself.","command":`
		replay = `"agent-bus governance acknowledge --attempt exampleatt"}`
		data   = `"data":{"conversation_ref":"example-conv","deadline":"2026-12-21T23:30:00.000Z","state":`
		again  = `"agent-bus wake status --conversation example-conv"}`
		saving = answer + data + `"saving"},` + text + again + `}`
		other  = `{"schema_version":1,"operation":"wake.status","status":"refused","code":"credential_missing",
			"message":"No credential is provisioned for this bus.","warnings":[],"exclusions":[],"data":null,
			"next_step":{"text":"Ask the operator to provision a credential, then run setup.","command":null}}`
		waiting = `{"schema_version":1,"conversation_ref":"example-conv","intent":"j-example0000000000000000022",
			"attempt":"exampleatt","deadline":"2026-12-21T23:30:00.000Z","waiting":true`
	)
	change := func(control, old, new string) string {
		t.Helper()
		if strings.Count(control, old) != 1 {
			t.Fatalf("%q is not in the control exactly once", old)
		}
		return strings.Replace(control, old, new, 1)
	}
	// The envelope binds the code to its status and catalogue text. Without that
	// a wait answer could say "ok" and skip the wait rules.
	bound := []struct {
		name, instance string
		valid          bool
	}{
		{"saving", saving, true},
		{"status uncertain", change(saving, `"status":"refused"`, `"status":"uncertain"`), false},
		{"status ok", change(saving, `"status":"refused"`, `"status":"ok"`), false},
		{"another message", change(saving, `is not finished on this machine.`, `is not finished.`), false},
		{"another next step text", change(saving, `attach continues by itself.`, `attach continues.`), false},
	}
	for _, group := range []struct {
		schema string
		cases  []struct {
			name, instance string
			valid          bool
		}
	}{
		{"urn:agent-bus:contract:envelope:1", append(bound[:len(bound):len(bound)], struct {
			name, instance string
			valid          bool
		}{"the envelope leaves the command free", change(saving, again, replay), true})},
		{"urn:agent-bus:contract:cli.wake.status.response:1", append(bound[:len(bound):len(bound)], []struct {
			name, instance string
			valid          bool
		}{
			{"needs action", answer + data + `"needs_action"},` + text + replay + `}`, true},
			{"replay command on saving", change(saving, again, replay), false},
			{"no command on saving", change(saving, again, `null}`), false},
			{"another command on saving", change(saving, again, `"agent-bus enroll advance --conversation example-conv"}`), false},
			{"saving command without a conversation", change(saving, again, `"agent-bus wake status"}`), false},
			{"saving command with more options", change(saving, again, `"agent-bus wake status --conversation example-conv --json"}`), false},
			{"no command on needs action", answer + data + `"needs_action"},` + text + `null}}`, false},
			{"another command", answer + data + `"needs_action"},` + text + `"agent-bus enroll advance"}}`, false},
			{"status command on needs action", answer + data + `"needs_action"},` + text + again + `}`, false},
			{"extra field", change(saving, `"saving"}`, `"saving","attempt":"exampleatt"}`), false},
			{"missing deadline", change(saving, `"deadline":"2026-12-21T23:30:00.000Z",`, ``), false},
			{"missing conversation", change(saving, `"conversation_ref":"example-conv",`, ``), false},
			{"missing state", change(saving, `,"state":"saving"`, ``), false},
			{"unknown state", change(saving, `"saving"`, `"none"`), false},
			{"null data", change(saving, data+`"saving"}`, `"data":null`), false},
			{"no next step", answer + data + `"saving"},"next_step":null}`, false},
			{"corrupt wait file", `{"schema_version":1,"operation":"wake.status","status":"refused","code":"record_corrupt",
				"message":"A stored record failed validation at its own version.","warnings":[],"exclusions":[],"data":{"role":"attach"},
				"next_step":{"text":"Stop writing; inspect, then restore the record from backup.","command":null}}`, true},
			{"another refusal", other, true},
			{"wait data on another refusal", change(other, `"data":null`, data+`"saving"}`), false},
		}...)},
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
			{"another version", change(waiting, `"schema_version":1`, `"schema_version":2`) + `}`, false},
			{"conversation is not a reference", change(waiting, `"example-conv"`, `"example conv"`) + `}`, false},
			{"intent is not an intent id", change(waiting, `"j-example0000000000000000022"`, `"example-intent"`) + `}`, false},
			{"attempt is not a reference", change(waiting, `"exampleatt"`, `"Example-Att"`) + `}`, false},
			{"deadline is not a time", change(waiting, `"2026-12-21T23:30:00.000Z"`, `"2026-12-21"`) + `}`, false},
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
