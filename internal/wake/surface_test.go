package wake

import (
	"bytes"
	"io"
	"io/fs"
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
		surfaces = append(surfaces, surface{"mcp tool", "MCP tool " + tool.Name,
			tool.Name + "\n" + tool.Operation + "\n" + tool.Description + "\n" + string(tool.InputSchema) + "\n" + string(tool.OutputSchema)})
	}
	for _, s := range surfaces {
		if strings.TrimSpace(s.text) == "" {
			t.Fatalf("%s is empty", s.name)
		}
	}
	return surfaces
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
	// A setting name inside a schema an MCP tool advertises fails as well: as
	// a property, and in the envelope every tool's output bundles.
	for _, tool := range advertisedTools {
		for _, plant := range []struct{ schema, from, to string }{
			{"input", `"properties":{`, `"properties":{"lead_absent_seconds":{"type":"integer"},`},
			{"output", `"Result envelope, version 1"`, `"Result envelope, version 1","floors":{"$ref":"#/$defs/program_floors"}`},
		} {
			schema := string(tool.InputSchema)
			if plant.schema == "output" {
				schema = string(tool.OutputSchema)
			}
			changed := strings.Replace(schema, plant.from, plant.to, 1)
			want := 1
			if changed == schema {
				// A tool with no input property has nowhere to plant one.
				if plant.schema == "output" {
					t.Errorf("MCP tool %s: the output schema does not bundle the envelope", tool.Name)
				}
				continue
			}
			if got := surfaceViolations(forbidden, []surface{{"mcp tool", "planted", changed}}); len(got) != want {
				t.Errorf("MCP tool %s: a setting planted in the %s schema reported %q", tool.Name, plant.schema, got)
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
