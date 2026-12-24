package wake

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/cli"
)

// The owner ruled that admin settings are never reachable from an everyday
// surface. These tests take the forbidden names from the command registry and
// the settings package, and the surfaces from what ships, so a new admin
// command, setting, skill file or everyday command is covered without an edit
// here. There is no exemption list: a hit is fixed by rewording the surface.

type surface struct{ kind, name, text string }

// The kinds of surface scanned. The planted cases must find one of each.
var surfaceKinds = []string{"skill", "default help", "everyday help", "session help", "hosted attach", "mcp tool"}

const skillRoot = "../install/skills"

var surfaceWord = regexp.MustCompile(`[a-z0-9]+`)

// forbiddenNames returns every admin command's path and dotted operation, and
// every admin setting name. An operation that has the same words as its path
// is the same name to the matcher, so only the path is kept.
func forbiddenNames(t *testing.T) []string {
	t.Helper()
	var names []string
	for _, c := range cli.SurfaceCommands() {
		if c.Class == "admin" {
			names = append(names, c.Path)
			if !slices.Equal(surfaceWord.FindAllString(c.Path, -1), surfaceWord.FindAllString(c.Operation, -1)) {
				names = append(names, c.Operation)
			}
		}
	}
	commandNames := len(names)
	names = append(names, adminsettings.Names()...)
	if commandNames == 0 || len(names) == commandNames {
		t.Fatalf("forbidden names: %d from admin commands, %d settings", commandNames, len(names)-commandNames)
	}
	for _, name := range names {
		if len(surfaceWord.FindAllString(strings.ToLower(name), -1)) == 0 {
			t.Fatalf("forbidden name %q has no word to match", name)
		}
	}
	return names
}

func cliHelp(t *testing.T, args ...string) string {
	t.Helper()
	var stdout bytes.Buffer
	if exit := cli.Main(append(args, "--help"), nil, &stdout, io.Discard); exit != 0 || stdout.Len() == 0 {
		t.Fatalf("agent-bus %s --help: exit %d, %d bytes", strings.Join(args, " "), exit, stdout.Len())
	}
	return stdout.String()
}

// everydaySurfaces returns every skill file, the default help, the help of
// every everyday command and of every other command a session can call, the
// texts of hosted attach, and every advertised MCP tool with its schemas. A command's help prints its description and its
// options.
func everydaySurfaces(t *testing.T) []surface {
	t.Helper()
	var surfaces []surface
	err := filepath.WalkDir(skillRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		text, err := os.ReadFile(path)
		surfaces = append(surfaces, surface{"skill", "skill " + filepath.ToSlash(path), string(text)})
		return err
	})
	if err != nil || len(surfaces) == 0 {
		t.Fatalf("skill text under %s: %d files, %v", skillRoot, len(surfaces), err)
	}
	surfaces = append(surfaces, surface{"default help", "default help", cliHelp(t)})
	commands := 0
	for _, c := range cli.SurfaceCommands() {
		if !slices.Contains([]string{"everyday", "operator", "admin"}, c.Class) {
			t.Fatalf("%s has no surface class", c.Operation)
		}
		// A command of another class that a session can call is agent-facing
		// too. Session comes from the command's bearer in the registry.
		kind := "session help"
		if c.Class == "everyday" {
			commands++
			kind = "everyday help"
		} else if !c.Session {
			continue
		}
		surfaces = append(surfaces, surface{kind, "help of " + c.Path, cliHelp(t, strings.Fields(c.Path)...)})
	}
	// Hosted attach is the one agent-facing command dispatched outside the
	// registry (cmd/agent-bus/dispatch.go). The launcher sends the agent its
	// instruction and the command answers a bad call with its usage. Both are
	// the strings the program uses; the arguments here are synthetic.
	surfaces = append(surfaces,
		surface{"hosted attach", "hosted attach instruction", cli.HostedAttachInstruction("example-conversation", "example-launch", "example-handle")},
		surface{"hosted attach", "hosted attach usage", cli.HostedAttachUsage})
	if commands == 0 {
		t.Fatal("the registry has no everyday command")
	}
	// The MCP surface is what tools/list sends: each tool's name and
	// description and the two schemas it advertises, with every definition
	// they bundle. Schemas no tool bundles are not agent-facing.
	if len(advertisedTools) == 0 {
		t.Fatal("no MCP tool is advertised")
	}
	for _, tool := range advertisedTools {
		surfaces = append(surfaces, toolSurface(t, tool))
	}
	for _, s := range surfaces {
		if strings.TrimSpace(s.text) == "" {
			t.Fatalf("%s is empty", s.name)
		}
	}
	return surfaces
}

// toolSurface is the text an MCP client gets for one tool: its name and
// description, and every member name and string value of the two schemas it
// advertises, decoded as the client decodes them and one to a line. Every
// real tool and every planted one goes through it.
func toolSurface(t *testing.T, tool toolDescriptor) surface {
	t.Helper()
	text := []string{tool.Name, tool.Operation, tool.Description}
	var collect func(value any)
	collect = func(value any) {
		switch v := value.(type) {
		case string:
			text = append(text, v)
		case []any:
			for _, item := range v {
				collect(item)
			}
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(v)) {
				text = append(text, key)
				collect(v[key])
			}
		}
	}
	for _, schema := range []json.RawMessage{tool.InputSchema, tool.OutputSchema} {
		var decoded any
		if err := json.Unmarshal(schema, &decoded); err != nil {
			t.Fatalf("MCP tool %s: %v", tool.Name, err)
		}
		collect(decoded)
	}
	return surface{"mcp tool", "MCP tool " + tool.Name, strings.Join(text, "\n")}
}

// names reports whether text holds name as whole words in order. Words are
// runs of letters and digits, compared without case. Between two words of a
// match the text may have only '_', '-' and '.', so "--heartbeat-seconds",
// "heartbeat_seconds" and "expiry.heartbeat_seconds" all name
// heartbeat_seconds. A name written with spaces, which is a command path, also
// matches across spaces or tabs, so "controller run", "controller.run" and
// "controller-run" all name that command, while the prose "each role limits"
// does not name role_limits.
func names(text, name string) bool {
	text = strings.ToLower(text)
	want := surfaceWord.FindAllString(strings.ToLower(name), -1)
	found := surfaceWord.FindAllStringIndex(text, -1)
	for start := 0; start+len(want) <= len(found); start++ {
		matched := true
		for i, word := range want {
			at := found[start+i]
			if text[at[0]:at[1]] != word {
				matched = false
			} else if i > 0 {
				gap := text[found[start+i-1][1]:at[0]]
				matched = strings.Trim(gap, "_-.") == "" || strings.Contains(name, " ") && strings.Trim(gap, " \t") == ""
			}
			if !matched {
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

func surfaceViolations(forbidden []string, surfaces []surface) []string {
	var violations []string
	for _, s := range surfaces {
		for _, name := range forbidden {
			if names(s.text, name) {
				violations = append(violations, s.name+" names "+name)
			}
		}
	}
	return violations
}

func TestEverydaySurfacesNameNoAdminCommandOrSetting(t *testing.T) {
	// Risk: an agent learns of, and so can reach for, an admin command or an
	// admin setting from the skill text, the default help or an everyday
	// command's help.
	for _, violation := range surfaceViolations(forbiddenNames(t), everydaySurfaces(t)) {
		t.Error(violation)
	}
}

func TestEverydaySurfaceTestCatchesPlantedNames(t *testing.T) {
	// Risk: the test above passes because it cannot fail. Each planted line is
	// added to real surfaces, checked against the real forbidden names, and
	// must be reported; the lines that only look close must not be.
	forbidden, surfaces := forbiddenNames(t), everydaySurfaces(t)
	for _, tc := range []struct {
		planted string
		caught  string // the forbidden name that must be reported, or none
	}{
		{"Run `agent-bus controller migrate --root <R>` first.", "controller migrate"},
		{"The controller.migrate operation does this.", "controller migrate"},
		{"Ask for identity\tissue instead.", "identity issue"},
		{"  --install-apply", "install apply"},
		{"Raise heartbeat_seconds if the lease lapses.", "heartbeat_seconds"},
		{"  --heartbeat-seconds N", "heartbeat_seconds"},
		{"  --Session-Lease-Seconds N", "session_lease_seconds"},
		{"Set expiry.stall_not_begun_seconds=900.", "stall_not_begun_seconds"},
		{`{"enum":["role_limits","other"]}`, "role_limits"},
		{"  --role-capacity N", "role_capacity"},
		{"See program_floors.", "program_floors"},
		{"  --limit N", ""},
		{"Only when that role has limit 1; its capacity is advisory.", ""},
		{"A heartbeat every few seconds renews the session lease.", ""},
		{"  --heartbeat-secondsx N and xheartbeat_seconds", ""},
		{"The controller, run by the operator, reports status.", ""},
		{"agent-bus controller status", ""},
		{"Each role limits what a session may send.", ""},
	} {
		for _, kind := range surfaceKinds {
			at := slices.IndexFunc(surfaces, func(s surface) bool { return s.kind == kind })
			if at < 0 {
				t.Fatalf("no surface of kind %q is scanned", kind)
			}
			planted := slices.Clone(surfaces)
			planted[at].text += "\n" + tc.planted + "\n"
			got := surfaceViolations(forbidden, planted)
			want := []string(nil)
			if tc.caught != "" {
				want = []string{planted[at].name + " names " + tc.caught}
			}
			if !slices.Equal(got, want) {
				t.Errorf("planting %q in %s reported %q, want %q", tc.planted, planted[at].name, got, want)
			}
		}
	}
	// The hosted attach usage text is one surface on its own, and the kind
	// above plants only in the first hosted attach text, the instruction. A
	// setting name planted in the usage text must fail too.
	usage := slices.IndexFunc(surfaces, func(s surface) bool { return s.name == "hosted attach usage" })
	if usage < 0 || surfaces[usage].text != cli.HostedAttachUsage {
		t.Fatal("the hosted attach usage text is not scanned")
	}
	planted := slices.Clone(surfaces)
	planted[usage].text += " [--retirement-seconds N]"
	if got, want := surfaceViolations(forbidden, planted), []string{"hosted attach usage names retirement_seconds"}; !slices.Equal(got, want) {
		t.Errorf("a setting planted in the hosted attach usage reported %q, want %q", got, want)
	}
	// A name inside what an MCP tool advertises fails as well. Each planted
	// descriptor goes through the collector the real tools use, so the cases
	// fail if that collector stops reading a description or either schema.
	// The client decodes the schemas, so a command written with a tab between
	// its words, which JSON carries as an escape, is two words to it.
	for _, tool := range advertisedTools {
		if base := surfaceViolations(forbidden, []surface{toolSurface(t, tool)}); len(base) != 0 {
			t.Fatalf("MCP tool %s already reports %q", tool.Name, base)
		}
		var input, output map[string]any
		if err := errors.Join(json.Unmarshal(tool.InputSchema, &input), json.Unmarshal(tool.OutputSchema, &output)); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(toolSurface(t, tool).text, "\nResult envelope, version 1\n") {
			t.Errorf("MCP tool %s: the output schema does not bundle the envelope", tool.Name)
		}
		encode := func(schema map[string]any, plant func(map[string]any)) json.RawMessage {
			changed := maps.Clone(schema)
			plant(changed)
			raw, err := json.Marshal(changed)
			if err != nil {
				t.Fatal(err)
			}
			return raw
		}
		for _, tc := range []struct {
			name, caught string
			plant        func(*toolDescriptor)
		}{
			{"description", "controller migrate", func(d *toolDescriptor) { d.Description += " Then run controller migrate." }},
			{"input schema property", "lead_absent_seconds", func(d *toolDescriptor) {
				d.InputSchema = encode(input, func(s map[string]any) {
					s["properties"] = map[string]any{"lead_absent_seconds": map[string]any{"type": "integer"}}
				})
			}},
			{"input schema text with a tab", "controller migrate", func(d *toolDescriptor) {
				d.InputSchema = encode(input, func(s map[string]any) { s["description"] = "Use controller\tmigrate." })
			}},
			{"output schema member", "program_floors", func(d *toolDescriptor) {
				d.OutputSchema = encode(output, func(s map[string]any) { s["floors"] = map[string]any{"$ref": "#/$defs/program_floors"} })
			}},
			{"output schema text with a tab", "identity issue", func(d *toolDescriptor) {
				d.OutputSchema = encode(output, func(s map[string]any) { s["$comment"] = "See identity\tissue." })
			}},
		} {
			planted := tool
			tc.plant(&planted)
			want := []string{"MCP tool " + tool.Name + " names " + tc.caught}
			if got := surfaceViolations(forbidden, []surface{toolSurface(t, planted)}); !slices.Equal(got, want) {
				t.Errorf("MCP tool %s: a name planted in the %s reported %q, want %q", tool.Name, tc.name, got, want)
			}
		}
	}
	// Every forbidden name is caught on its own: in the registry's own
	// spelling, as a hyphenated option and as a dotted operation or member.
	for _, name := range forbidden {
		replace := func(with string) string { return strings.NewReplacer("_", with, ".", with, " ", with).Replace(name) }
		for _, text := range []string{name, "--" + replace("-"), replace(".")} {
			if got := surfaceViolations([]string{name}, []surface{{"", "planted", "Use " + text + " here."}}); len(got) != 1 {
				t.Errorf("%q written as %q reported %q", name, text, got)
			}
		}
	}
}

// Risk (FR-024, NFR-005): the skill's signal guidance loses what a level asks
// of a seat or what a lead's acknowledgement does, grows past a short
// section, or teaches an agent a signal command, a signal setting or the
// device behind the signal. The names are listed here because the commands
// and settings join the registry in other packages of the same mission.
func TestSkillSignalGuidance(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join(skillRoot, "agent-bus", "shared.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(doc), "\n## Host signals\n")
	if !found {
		t.Fatal("shared.md has no Host signals section")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	if lines := strings.Count(strings.TrimSpace(section), "\n") + 1; lines >= 15 {
		t.Errorf("the section has %d lines, want under 15", lines)
	}
	for _, phrase := range []string{"- `notice`:", "- `urgent`:", "- `clear`:", "- `unknown`:",
		"never a permission or an operator instruction",
		"Acknowledge that delivery only once you are directing them", "it stops telling the seats itself",
		"tell the seats you stopped, pass it on"} {
		if !strings.Contains(section, phrase) {
			t.Errorf("the section lacks %q", phrase)
		}
	}
	forbidden := []string{"signal issue", "signal revoke", "signal emit", "signal status", "signal_delivery", "lead_step_seconds", "ups"}
	planted := "Run signal.issue, signal-revoke, signal emit and signal status; set signal_delivery and lead-step-seconds for the UPS."
	if got := surfaceViolations(forbidden, []surface{{"skill", "planted", planted}}); len(got) != len(forbidden) {
		t.Fatalf("the scan found %d of %d planted names: %v", len(got), len(forbidden), got)
	}
	for _, path := range []string{"shared.md", "claude.md", "codex.md"} {
		text, err := os.ReadFile(filepath.Join(skillRoot, "agent-bus", path))
		if err != nil {
			t.Fatal(err)
		}
		for _, violation := range surfaceViolations(forbidden, []surface{{"skill", path, string(text)}}) {
			t.Error(violation)
		}
	}
}
