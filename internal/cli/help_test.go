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

// Risk: an operator discards an attempt whose request the bus accepted, and
// loses the only copy of the new credential without having been told (AD-10).
func TestDiscardWarningInCredentialHelp(t *testing.T) {
	// Risk (agent-bus#273, D117): the help of governance acknowledge promises a
	// discard that is refused, and doesn't say what to run instead.
	const refused = "\nFor an acknowledgement that can still recover a session, --discard is refused. Run agent-bus enroll advance --conversation C to recover the session or continue the join, or agent-bus session cancel --intent J to give up the join.\n"
	const warning = "--discard gives up the attempt named by --attempt and sends nothing. If the bus already accepted the request, this can delete the only copy of the new credential. To try to recover it, run --attempt without --discard first."
	for command, want := range map[string]bool{
		"identity issue": true, "identity register": true, "identity renew": true, "session join": true,
		"governance acknowledge": true, "message read": false,
	} {
		var stdout bytes.Buffer
		if exit := Main(append(strings.Fields(command), "--help"), nil, &stdout, io.Discard); exit != 0 {
			t.Fatalf("%s help exit = %d", command, exit)
		}
		help := stdout.String()
		options := strings.LastIndex(help, "\n  --")
		if got := strings.Index(help, warning); (got >= 0) != want || want && (got < options || strings.Count(help, warning) != 1) {
			t.Errorf("%s help: the discard warning after the options is %t, want %t", command, got > options, want)
		}
		if got := strings.HasSuffix(help, warning+"\n"+refused); got != (command == "governance acknowledge") || !got && strings.Contains(help, "refused") {
			t.Errorf("%s help: it ends with the refused discard and its ways out: %t", command, got)
		}
	}
}
