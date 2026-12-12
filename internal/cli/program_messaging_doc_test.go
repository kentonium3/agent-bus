package cli

import (
	"os"
	"strings"
	"testing"
)

// TestProgramMessagingDocCommandsParse guards against cutover failures when an
// agent instruction names a command or option the Go CLI refuses.
func TestProgramMessagingDocCommandsParse(t *testing.T) {
	const path = "../../docs/agents/program-messaging.md"
	doc, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	values := strings.NewReplacer(
		"<C>", "example-conversation",
		"<P>", "example-program",
		"<D>", strings.Repeat("a", 64),
		"<M>", "m-"+strings.Repeat("a", 26),
		"<F>", "-",
		"<K>", "example.txt", // The body file already uses stdin.
		"<SEQ>", "1",
		"<N>", "10",
		"<S>", "30",
		"<project>", "example-project",
		"<S-ID>", "s-"+strings.Repeat("a", 26),
	)
	const inspect = "agent-bus governance inspect --conversation <C> --scope program:<P>"
	const acknowledge = "agent-bus governance acknowledge --conversation <C> --scope program:<P> --digest <D>"
	var fenced, sawInspect, sawAcknowledge bool
	count := 0
	for i, line := range strings.Split(string(doc), "\n") {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		args, command := strings.CutPrefix(line, "agent-bus ")
		if !fenced || !command {
			continue
		}
		count++
		args = values.Replace(args)
		if strings.ContainsAny(args, "<>") {
			t.Errorf("%s:%d: unknown placeholder in %q", path, i+1, line)
			continue
		}
		inv, refusal := parseArgs(strings.Fields(args))
		if refusal != nil {
			t.Errorf("%s:%d: cannot parse %q: %s", path, i+1, line, refusal.Code)
			continue
		}
		if inv.operation == "" {
			t.Errorf("%s:%d: no operation for %q", path, i+1, line)
			continue
		}
		sawInspect = sawInspect || strings.HasPrefix(line, inspect)
		sawAcknowledge = sawAcknowledge || strings.HasPrefix(line, acknowledge)
	}
	if count < 10 {
		t.Errorf("%s: found %d commands, want at least 10", path, count)
	}
	if !sawInspect || !sawAcknowledge {
		t.Errorf("%s: expected both program notice commands (inspect: %t, acknowledge: %t)", path, sawInspect, sawAcknowledge)
	}
}
