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
