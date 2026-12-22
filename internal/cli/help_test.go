package cli

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestHelpIsHumanText(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"message", "read", "--json", "--unknown", "--help"}} {
		var stdout bytes.Buffer
		if got := Main(args, nil, &stdout, io.Discard); got != 0 ||
			!strings.HasPrefix(stdout.String(), "Usage:") || strings.Contains(stdout.String(), "--unknown") {
			t.Fatalf("exit = %d with output %q", got, stdout.String())
		}
		for _, term := range []string{"message read", "Options"} {
			if term == "Options" && len(args) == 1 {
				continue
			}
			if !strings.Contains(stdout.String(), term) {
				t.Errorf("help omits %s", term)
			}
		}
	}
	// Work help must distinguish discussion and hand-back from terminal actions.
	for _, tc := range []struct {
		command string
		terms   []string
	}{
		{"work defer", []string{"holder", "--no-external-effect", "obligation stays open"}},
		{"work cancel", []string{"cooperative", "--force", "--reason", "gone", "stalled"}},
		{"work finish", []string{"cancelled", "cancellation request", "completed", "failed"}},
		{"message send", []string{"--relates-to", "question", "progress", "blocker", "never closes"}},
		// #186 F7: the top-level cursor is easily mistaken for an item sequence.
		{"message read", []string{"--after", "sequence", "cursor", "message ack --cursor", "program read"}},
	} {
		t.Run(tc.command, func(t *testing.T) {
			var stdout bytes.Buffer
			if exit := Main(append(strings.Fields(tc.command), "--help"), nil, &stdout, io.Discard); exit != 0 {
				t.Fatalf("help exit = %d", exit)
			}
			for _, term := range tc.terms {
				if !strings.Contains(stdout.String(), term) {
					t.Errorf("help omits %q: %s", term, stdout.String())
				}
			}
		})
	}
}

// #186 F9: --provider help must name the accepted values, taken from the frozen
// contract's provider enum so the help cannot drift from what the server accepts.
func TestProviderHelpNamesContractValues(t *testing.T) {
	values := resultDefs["provider"].Enum
	if len(values) == 0 {
		t.Fatal("contract defines no provider values")
	}
	want := "--provider " + strings.Join(values, "|")
	for _, command := range []string{"identity register", "project roster", "seat configure"} {
		var stdout bytes.Buffer
		if exit := Main(append(strings.Fields(command), "--help"), nil, &stdout, io.Discard); exit != 0 {
			t.Fatalf("%s help exit = %d", command, exit)
		}
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("%s help omits %q: %s", command, want, stdout.String())
		}
	}
}

func helpLines(t *testing.T, args ...string) []string {
	t.Helper()
	var stdout bytes.Buffer
	if exit := Main(args, nil, &stdout, io.Discard); exit != 0 {
		t.Fatalf("%v exit = %d", args, exit)
	}
	return strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
}

func TestHelpListsByClass(t *testing.T) {
	// Risk: an admin command is listed on the default help, an everyday surface,
	// or drops out of both lists.
	// A command without a class is planted for the length of the test: neither
	// list may show it.
	registered := commands
	commands = append(slices.Clone(commands), define("example.unclassed", "", noBearer, 0, false, "", ""))
	t.Cleanup(func() { commands = registered })
	var everydayPaths, adminPaths []string
	for _, c := range commands {
		if c.class == everyday || c.class == operator {
			everydayPaths = append(everydayPaths, "  "+c.path())
		}
		if c.class == admin || c.operation == "controller.status" {
			adminPaths = append(adminPaths, "  "+c.path())
		}
	}
	for _, tc := range []struct {
		args            []string
		title           string
		paths           []string
		listed, omitted []string
	}{
		{[]string{"--help"}, "Commands", everydayPaths,
			[]string{"  controller status", "  message read", "  start", "  governance publish"},
			[]string{"  controller start", "  controller migrate", "  install apply", "  identity issue", "  hosted pair", "  example unclassed"}},
		{[]string{"--help", "admin"}, "Admin commands", adminPaths,
			[]string{"  controller status", "  controller start", "  controller migrate", "  install apply", "  identity issue", "  hosted pair"},
			[]string{"  message read", "  start", "  governance publish", "  example unclassed"}},
	} {
		lines := helpLines(t, tc.args...)
		want := append([]string{"Usage: agent-bus <command> [options]", "", tc.title}, tc.paths...)
		if !slices.Equal(lines, want) {
			t.Errorf("%v printed %q, want %q", tc.args, lines, want)
		}
		for _, path := range tc.listed {
			if !slices.Contains(lines, path) {
				t.Errorf("%v omits %q", tc.args, path)
			}
		}
		for _, path := range tc.omitted {
			if slices.Contains(lines, path) {
				t.Errorf("%v lists %q", tc.args, path)
			}
		}
	}
	// A direct --help still works for an admin command.
	if lines := helpLines(t, "controller", "migrate", "--help"); lines[0] != "Usage: agent-bus controller migrate [options]" ||
		!slices.Contains(lines, "  --root P (required)") {
		t.Errorf("controller migrate --help printed %q", lines)
	}
}

func TestCapacityHelpNamesNoSettingsSource(t *testing.T) {
	// Risk: capacity help sends an agent to project policy, which no longer
	// holds capacity, or to the admin's file.
	for _, command := range []string{"capacity request", "capacity read"} {
		text := strings.ToLower(strings.Join(helpLines(t, append(strings.Fields(command), "--help")...), "\n"))
		for _, term := range []string{"policy", "configuration authority", "admin", "settings", ".json"} {
			if strings.Contains(text, term) {
				t.Errorf("%s help names %q: %s", command, term, text)
			}
		}
		if !strings.Contains(text, "advisory") {
			t.Errorf("%s help no longer says proposals are advisory: %s", command, text)
		}
	}
}
