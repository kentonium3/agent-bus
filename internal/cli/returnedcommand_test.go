package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// operatorPlaceholders are the gaps the contract already leaves for the
// operator. They are not agent judgment, so they stay out of
// contract.Placeholders (C-005).
var operatorPlaceholders = map[string]string{
	"ROOT":                  "/example/root",
	"<workspace>":           "/example/workspace",
	"<absolute-t3-program>": "/example/t3",
	"<absolute-t3-home>":    "/example/t3-home",
	"<root>":                "/example/root",
	"<provider>":            "claude_code",
	"<model>":               "example-model",
}

// agentPlaceholderValues gives each contract.Placeholders entry a value the
// grammar accepts.
var agentPlaceholderValues = map[string]string{
	"<outcome>":  "completed",
	"<assignee>": "s-example0000000000000000023",
	"<subject>":  "example",
	"<message>":  "m-example0000000000000000001",
}

// bareSessionJoin is the one exemption: mission B (seat-lifecycle-resume)
// owns the session_expired next step.
const bareSessionJoin = "agent-bus session join"

var (
	anglePlaceholder = regexp.MustCompile(`<[^<>]*>`)
	templateVariable = regexp.MustCompile(`\{[A-Za-z0-9_.]+\}`)
)

// returnedCommandArgs splits a returned command as a POSIX shell would for
// plain words and single quotes, and replaces declared placeholders. It fails
// the test, naming the command, on anything else.
func returnedCommandArgs(t *testing.T, command string) []string {
	t.Helper()
	if strings.ContainsAny(command, "\"\\$`|;&\t\n") {
		t.Fatalf("returned command %q uses shell syntax beyond plain words and single quotes", command)
	}
	var args []string
	for rest := strings.TrimLeft(command, " "); rest != ""; rest = strings.TrimLeft(rest, " ") {
		var word string
		for rest != "" && rest[0] != ' ' {
			part, quoted := rest, false
			if rest[0] == '\'' {
				end := strings.IndexByte(rest[1:], '\'')
				if end < 0 {
					t.Fatalf("returned command %q has an unclosed single quote", command)
				}
				part, rest, quoted = rest[1:end+1], rest[end+2:], true
			} else {
				end := strings.IndexAny(rest, " '")
				if end < 0 {
					end = len(rest)
				}
				part, rest = rest[:end], rest[end:]
			}
			for _, name := range contract.Placeholders {
				if strings.Contains(part, name) {
					if !quoted {
						t.Fatalf("returned command %q has %s outside single quotes, which a shell reads as a redirection", command, name)
					}
					part = strings.ReplaceAll(part, name, agentPlaceholderValues[name])
				}
			}
			for name, value := range operatorPlaceholders {
				if name == "ROOT" {
					if part == name {
						part = value
					}
					continue
				}
				part = strings.ReplaceAll(part, name, value)
			}
			if undeclared := anglePlaceholder.FindString(part); undeclared != "" {
				t.Fatalf("returned command %q has the undeclared placeholder %s", command, undeclared)
			}
			word += part
		}
		args = append(args, word)
	}
	if len(args) == 0 || args[0] != "agent-bus" {
		t.Fatalf("returned command %q does not start with agent-bus", command)
	}
	return args[1:]
}

// parseReturnedCommand parses a command the bus returned with the real CLI
// grammar, after replacing declared placeholders with valid values.
func parseReturnedCommand(t *testing.T, command string) (operation string, refusal *contract.Refusal) {
	t.Helper()
	inv, refusal := parseArgs(returnedCommandArgs(t, command))
	return inv.operation, refusal
}

// Risk: a builder drops an option. Parsing catches a required one; `must`
// catches an optional one whose absence changes the target or the credential.
func TestNextCommandBuildersParse(t *testing.T) {
	const c, s = "example-conv-worker", "s-example0000000000000000023"
	for _, tc := range []struct {
		name, got, want, operation string
		must                       []string
	}{
		{
			"begin work", contract.BeginWorkCommand(c, "d-example0000000000000000001"),
			"agent-bus work begin --conversation example-conv-worker --delivery d-example0000000000000000001",
			"work.begin", []string{"conversation", "delivery"},
		},
		{
			"finish work", contract.FinishWorkCommand(c, "m-example0000000000000000001"),
			"agent-bus work finish --conversation example-conv-worker --request m-example0000000000000000001 --outcome '<outcome>' --body-file -",
			"work.finish", []string{"conversation", "request", "outcome", "body-file"},
		},
		{
			"reply", contract.ReplyCommand(c),
			"agent-bus message reply --conversation example-conv-worker --reply-to '<message>' --body-file -",
			"message.reply", []string{"conversation", "reply-to", "body-file"},
		},
		{
			"assign work to a known session", contract.AssignWorkCommand(c, s),
			"agent-bus work assign --conversation example-conv-worker --assignee s-example0000000000000000023 --subject '<subject>' --body-file -",
			"work.assign", []string{"conversation", "assignee", "subject", "body-file"},
		},
		{
			"assign work, assignee unknown", contract.AssignWorkCommand(c, ""),
			"agent-bus work assign --conversation example-conv-worker --assignee '<assignee>' --subject '<subject>' --body-file -",
			"work.assign", []string{"conversation", "assignee", "subject", "body-file"},
		},
		{
			"send to a program", contract.ProgramSendCommand(c, "example-program", "question"),
			"agent-bus message send --conversation example-conv-worker --program example-program --kind question --body-file -",
			"message.send", []string{"conversation", "program", "kind", "body-file"},
		},
		{
			"read messages", contract.ReadMessagesCommand(c),
			"agent-bus message read --conversation example-conv-worker",
			"message.read", []string{"conversation"},
		},
		{
			"inspect instructions", contract.InspectInstructionsCommand(c),
			"agent-bus governance inspect --conversation example-conv-worker",
			"governance.inspect", []string{"conversation"},
		},
		{
			"preview a removal as a session", contract.RemovalPreviewCommand(c, s),
			"agent-bus session remove --conversation example-conv-worker --session s-example0000000000000000023 --dry-run",
			"session.remove", []string{"conversation", "session", "dry-run"},
		},
		{
			"preview a removal as the operator", contract.RemovalPreviewCommand("", s),
			"agent-bus session remove --session s-example0000000000000000023 --dry-run",
			"session.remove", []string{"session", "dry-run"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("command = %q, want %q", tc.got, tc.want)
			}
			if strings.Contains(tc.got, "--discard") {
				t.Errorf("command %q offers --discard", tc.got)
			}
			args := returnedCommandArgs(t, tc.got)
			for _, name := range tc.must {
				if !slices.Contains(args, "--"+name) {
					t.Errorf("command %q is missing --%s", tc.got, name)
				}
			}
			if operation, refusal := parseReturnedCommand(t, tc.got); refusal != nil || operation != tc.operation {
				t.Errorf("command %q parsed as operation %q with refusal %v, want %q accepted", tc.got, operation, refusal, tc.operation)
			}
		})
	}
	if len(contract.Placeholders) > 5 {
		t.Errorf("contract.Placeholders has %d entries, want at most 5 (NFR-003)", len(contract.Placeholders))
	}
	for _, name := range contract.Placeholders {
		if agentPlaceholderValues[name] == "" {
			t.Errorf("contract.Placeholders entry %s has no test value", name)
		}
	}
}

// Risk: the usage refusal of `hosted pair` names something that cannot be run.
func TestHostedPairUsageCommandParses(t *testing.T) {
	var out bytes.Buffer
	HostedPairMain([]string{"hosted", "pair", "--json"}, nil, &out, nil)
	var reply struct {
		NextStep struct{ Command string } `json:"next_step"`
	}
	if err := json.Unmarshal(out.Bytes(), &reply); err != nil {
		t.Fatalf("hosted pair output %q: %v", out.String(), err)
	}
	command := reply.NextStep.Command
	if operation, refusal := parseReturnedCommand(t, command); refusal != nil || operation != "hosted.pair" {
		t.Errorf("command %q parsed as operation %q with refusal %v", command, operation, refusal)
	}
}

// vectorNextStepCommands collects every next_step.command under value. A
// vector body's templates and ignore are pointers relative to that body.
type vectorCommands struct {
	commands              []string
	fromTemplate, ignored int
}

func (v *vectorCommands) walk(value any, owner map[string]any, pointer string) {
	switch value := value.(type) {
	case []any:
		for i, item := range value {
			v.walk(item, owner, pointer+"/"+strconv.Itoa(i))
		}
	case map[string]any:
		for key, member := range value {
			if key == "body" && owner == nil {
				v.walk(member, value, "")
				continue
			}
			v.walk(member, owner, pointer+"/"+key)
		}
		field := pointer + "/next_step/command"
		step, _ := value["next_step"].(map[string]any)
		command, literal := step["command"].(string)
		templates, _ := owner["templates"].(map[string]any)
		template, templated := templates[field].(string)
		if !literal && !templated {
			return
		}
		ignore, _ := owner["ignore"].([]any)
		if slices.ContainsFunc(ignore, func(p any) bool {
			prefix, _ := p.(string)
			return field == prefix || strings.HasPrefix(field, prefix+"/")
		}) {
			v.ignored++
			return
		}
		if templated {
			command = templateVariable.ReplaceAllString(template, "example")
			v.fromTemplate++
		}
		v.commands = append(v.commands, command)
	}
}

// Risk: the walk misses a command that only a template states, or a template
// or ignore entry under an array index, so an incomplete command passes.
func TestVectorWalkReadsTemplates(t *testing.T) {
	const incomplete = "agent-bus work begin --conversation example-conv-worker"
	for name, vector := range map[string]string{
		"null literal": `{"expect": {"body": {"next_step": {"text": "x", "command": null}},
			"templates": {"/next_step/command": "` + incomplete + `"}}}`,
		"under an array index": `{"expect": {"body": {"items": [{"body": {"next_step": {"command": "agent-bus --help"}}}]},
			"templates": {"/items/0/body/next_step/command": "` + incomplete + `"}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			var value any
			if err := json.Unmarshal([]byte(vector), &value); err != nil {
				t.Fatal(err)
			}
			var found vectorCommands
			found.walk(value, nil, "")
			if !slices.Equal(found.commands, []string{incomplete}) {
				t.Fatalf("walk found %q, want the template %q", found.commands, incomplete)
			}
			if _, refusal := parseReturnedCommand(t, incomplete); refusal == nil {
				t.Errorf("command %q without --delivery was accepted", incomplete)
			}
		})
	}
	var value any
	if err := json.Unmarshal([]byte(`{"expect": {"body": {"items": [{"next_step": {"command": "x"}}]}, "ignore": ["/items/0/next_step"]}}`), &value); err != nil {
		t.Fatal(err)
	}
	var found vectorCommands
	if found.walk(value, nil, ""); found.ignored != 1 || len(found.commands) != 0 {
		t.Errorf("indexed ignore: walk found %q and ignored %d, want none and 1", found.commands, found.ignored)
	}
}

// Risk: the contract vectors, which CI runs against the built binary, record
// a next-step command that the CLI itself would refuse.
func TestVectorNextStepCommandsParse(t *testing.T) {
	files, err := filepath.Glob("../../docs/design/*/vectors/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no vector files: %v", err)
	}
	var parsed, fromTemplate, ignored, exempt int
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var vector any
		if err := json.Unmarshal(raw, &vector); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		var found vectorCommands
		found.walk(vector, nil, "")
		fromTemplate, ignored = fromTemplate+found.fromTemplate, ignored+found.ignored
		for _, command := range found.commands {
			if command == bareSessionJoin {
				exempt++
				continue
			}
			parsed++
			if strings.Contains(command, "--discard") {
				t.Errorf("%s: command %q offers --discard", file, command)
			}
			if operation, refusal := parseReturnedCommand(t, command); refusal != nil {
				t.Errorf("%s: command %q (operation %q) is refused by the CLI grammar: %v", file, command, operation, refusal)
			}
		}
	}
	t.Logf("parsed %d commands (%d from templates), skipped %d ignored and %d exempt", parsed, fromTemplate, ignored, exempt)
	// The walk must not pass by finding nothing: 101 commands were parsed, 45
	// of them from templates, and 28 ignored on 2026-12-21.
	if parsed < 80 || fromTemplate < 20 || ignored < 10 {
		t.Errorf("walk parsed %d commands (%d from templates) and skipped %d ignored ones; want at least 80, 20 and 10", parsed, fromTemplate, ignored)
	}
	if exempt == 0 {
		t.Errorf("no vector returns the bare %q any more: delete the exemption", bareSessionJoin)
	}
}
