package cli

import (
	"bytes"
	"io"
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
