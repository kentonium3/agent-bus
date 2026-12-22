package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// An agent instruction that names a command or option the Go CLI refuses fails
// participation at cutover (C-012).
func TestAgentInstructionCommandsParse(t *testing.T) {
	paths, err := filepath.Glob("../install/skills/agent-bus/*.md")
	if err != nil {
		t.Fatal(err)
	}
	minimum := map[string]int{"shared.md": 43, "claude.md": 1, "codex.md": 3}
	for _, path := range paths {
		name := filepath.Base(path)
		want := max(1, minimum[name])
		delete(minimum, name)
		t.Run(name, func(t *testing.T) {
			doc, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if count := checkInstructionCommands(t, path, doc); count < want {
				t.Errorf("%s: found %d commands, want at least %d", path, count, want)
			}
			if name == "shared.md" {
				for _, command := range []string{
					"agent-bus governance inspect --conversation <C> --scope program:<P>",
					"agent-bus governance acknowledge --conversation <C> --scope program:<P> --digest <D>",
				} {
					if !strings.Contains(string(doc), "\n"+command+"\n") {
						t.Errorf("%s: missing program notice command %q", path, command)
					}
				}
			}
		})
	}
	for name := range minimum {
		t.Errorf("missing skill source %s", name)
	}

	t.Run("positive control", func(t *testing.T) {
		const bad = "```sh\nagent-bus work defer --conversation <C>\nagent-bus message read --conversation <C> --bogus 1\n```\n"
		recording := &instructionDiagnostics{TB: t}
		count := checkInstructionCommands(recording, "planted.md", []byte(bad))
		if count != 2 || len(recording.errors) != 2 {
			t.Fatalf("want both planted commands reported, got count %d and errors %v", count, recording.errors)
		}
		for i, want := range []string{"planted.md:2: cannot parse", "planted.md:3: cannot parse"} {
			if !strings.HasPrefix(recording.errors[i], want) {
				t.Errorf("diagnostic %q must start with %q", recording.errors[i], want)
			}
		}
	})
}

// Risk guarded: the skill rule that stops the agent-bus#192 prompt loop
// (answer only the newest confirmation prompt, then check wake status) must not
// be dropped silently; the command parse check above passes without it.
func TestAgentInstructionClaudeAnswersOnlyNewestConfirmPrompt(t *testing.T) {
	doc, err := os.ReadFile("../install/skills/agent-bus/claude.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{"answer only the newest such prompt", "Skip older prompts", "check wake status", "answer the newest prompt once more", "stop and tell the operator"} {
		if !strings.Contains(string(doc), phrase) {
			t.Errorf("claude.md lacks %q", phrase)
		}
	}
}

// Risk guarded: the skill text states a rule the bus decides, such as the
// away hold (72 hours), the resume window (7 days) or a condition for resuming
// with no duration ("only if the role slot is free"), so an agent acts on its
// own copy of the rule instead of the command the bus returns (C-004, NFR-001;
// seat-lifecycle-resume D-6).
func TestAgentInstructionsNameNoAwayRule(t *testing.T) {
	rule := regexp.MustCompile(`(?i)\b\d+\s*-?\s*(h|hrs?|hours?|d|days?)\b|\b(seventy-two|seven)\s+(hours?|days?)\b|AwayHold|ResumeWindow|away[ _]hold|resume[ _]window|held_until|retire_deadline|returned_at` +
		// A condition on resuming or enrolling, or the facts the bus judges it by.
		`|\b(resum|rejoin|enrol)\w*\b[^.]*\b(only (if|when|while)|unless|provided|as long as)\b|\b(role'?s? slot|slot (is|are) (free|taken)|conversation (is|are) (free|taken))\b`)
	// The check itself must catch a decision stated without a duration
	// (WP10 review round 1, Codex 5).
	for _, line := range []string{"Resume only if the role slot and conversation are free.", "You can rejoin unless the window has passed."} {
		if !rule.MatchString(line) {
			t.Errorf("the rule check accepts %q", line)
		}
	}
	paths, err := filepath.Glob("../install/skills/agent-bus/*.md")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no skill sources: %v", err)
	}
	for _, path := range paths {
		doc, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(doc), "\n") {
			if match := rule.FindString(line); match != "" {
				t.Errorf("%s:%d names a rule the bus decides (%q); point to the returned command instead", path, i+1, match)
			}
		}
	}
}

func checkInstructionCommands(t testing.TB, name string, doc []byte) (count int) {
	t.Helper()
	values := strings.NewReplacer(
		"<C>", "example-conversation",
		"<project>", "example-project",
		"<R>", "worker",
		"<S-ID>", "s-"+strings.Repeat("a", 26),
		"<P>", "example-program",
		"<D>", strings.Repeat("a", 64),
		"<M>", "m-"+strings.Repeat("a", 26),
		"<REQ>", "m-"+strings.Repeat("b", 26),
		"<DEL>", "d-"+strings.Repeat("a", 26),
		"<T>", "Follow-up",
		"<F>", "body.txt",
		"<K>", "retry-key.txt",
		"<ATTEMPT>", "example-attempt",
		"<O>", "completed",
		"<SEQ>", "1",
		"<N>", "10",
		"<S>", "30",
		"<WAKE>", "wake.json", "<DIR>", "/work",
		"<CM>", "cm-"+strings.Repeat("a", 26),
		"<SEAT>", "example-seat",
		"<REF>", "example-ref",
	)
	var fenced bool
	for i, raw := range strings.Split(string(doc), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		prefix, args, _ := strings.Cut(line, " ")
		if !fenced || prefix != "agent-bus" {
			continue
		}
		count++
		args = values.Replace(args)
		if strings.ContainsAny(args, "<>") {
			t.Errorf("%s:%d: unknown placeholder in %q", name, i+1, line)
			continue
		}
		inv, refusal := parseArgs(strings.Fields(args))
		if refusal != nil {
			t.Errorf("%s:%d: cannot parse %q: %s", name, i+1, line, refusal.Code)
			continue
		}
		if inv.operation == "" {
			t.Errorf("%s:%d: no operation for %q", name, i+1, line)
		}
	}
	return count
}

type instructionDiagnostics struct {
	testing.TB
	errors []string
}

func (r *instructionDiagnostics) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}
