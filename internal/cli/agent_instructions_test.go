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
	minimum := map[string]int{"shared.md": 53, "claude.md": 1, "codex.md": 3}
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
// (answer only the newest confirmation prompt, then follow the command result) must not
// be dropped silently; the command parse check above passes without it.
func TestAgentInstructionClaudeAnswersOnlyNewestConfirmPrompt(t *testing.T) {
	doc, err := os.ReadFile("../install/skills/agent-bus/claude.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{"answer only the newest such prompt", "Skip older prompts", "Exit 0 means the channel is confirmed", "On exit 2, run the next step it prints", "channel_answer_stale", "different, newer prompt", "report it to your lead", "operator if you have no lead", "channel_answer_not_consumed", "Never answer the same prompt again, except once when the command reports `busy`"} {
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
	callerDeadline := regexp.MustCompile("\\+[0-9]+[mh]\\b")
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
			// A wait's relative deadline (+2h) is the caller's own choice, not a rule the bus decides (D108).
			line = callerDeadline.ReplaceAllString(line, "")
			if match := rule.FindString(line); match != "" {
				t.Errorf("%s:%d names a rule the bus decides (%q); point to the returned command instead", path, i+1, match)
			}
		}
	}
}

// Risk guarded: a wait command without --conversation selects the operator's
// credential and lists every project. Every wait or report command that a
// skill file or the collaboration guide names, fenced or inline and in any
// letter case or spacing, must carry the session's conversation. Only the
// operator forms listed here are exempt, and each must still be in the guide.
func TestAgentInstructionWaitCommandsAreSessionScoped(t *testing.T) {
	const guide = "../../docs/collaboration.md"
	operatorForms := []string{
		"clears it (`agent-bus wait clear`)",                            // names the command for five actors, the operator among them; no arguments
		"its renewals (`agent-bus wait renew`)",                         // names the command only; it cannot run without --wait
		"`agent-bus wait list --kind operator` is the operator's queue", // the documented operator form
	}
	verbs := regexp.MustCompile(`(?i)\b(?:wait\s+(?:list|declare|renew|clear)|event\s+report)`)
	for path, scope := range map[string]string{
		"../install/skills/agent-bus/shared.md": " --conversation <C>",
		"../install/skills/agent-bus/claude.md": " --conversation <C>",
		"../install/skills/agent-bus/codex.md":  " --conversation <C>",
		guide:                                   " --conversation C",
	} {
		doc, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text, name := string(doc), filepath.Base(path)
		if path == guide {
			for _, form := range operatorForms {
				if strings.Count(text, form) != 1 {
					t.Errorf("%s: want exactly one exempt operator form %q", name, form)
				}
				text = strings.Replace(text, form, "", 1)
			}
		}
		found := verbs.FindAllStringIndex(text, -1)
		for _, at := range found {
			if after := text[at[1]:]; !strings.HasPrefix(after, scope) {
				t.Errorf("%s names %q without%s: %q", name, text[at[0]:at[1]], scope, text[at[0]:at[1]]+after[:min(len(after), 40)])
			}
		}
		if name == "shared.md" && (len(found) < 10 || !strings.Contains(text, "\nagent-bus wait list --conversation <C> --state all\n")) {
			t.Errorf("shared.md names %d wait commands, want at least 10, one of them the ended-wait list", len(found))
		}
		if path == guide && len(found) < 2 {
			t.Errorf("%s names %d session wait commands, want at least 2", name, len(found))
		}
	}
}

// Post-merge round 2 wording. Risk guarded: the skill restates automatic
// settlement in a sentence that reads as "an external wait held on a commitment
// or request needs no report", and the contract promises quiet after a failed
// tracked step even while another hold remains.
func TestWaitWordingRound2(t *testing.T) {
	skill, err := os.ReadFile("../install/skills/agent-bus/shared.md")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(skill), "needs no report") {
		t.Error("shared.md still says a wait on a commitment or a request needs no report")
	}
	surfaces, err := os.ReadFile("../../docs/design/slice-1-contracts/surfaces.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(string(surfaces)), " "), "when this ends the last hold, is at stage `quiet`") {
		t.Error("surfaces.md does not limit quiet after a failed tracked step to the end of the last hold")
	}
}

// Risk guarded: where the bus deliberately returns no command (D111), a skill
// that does not say who acts, or that tells the agent to rebuild a program
// send itself, leaves the agent stuck or publishes a related message to the
// whole program.
func TestAgentInstructionReturnedCommands(t *testing.T) {
	doc, err := os.ReadFile("../install/skills/agent-bus/shared.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{
		"`data.actor` is `operator`", "give the operator the attempt ID", "replace it with one quoted argument",
		"`request_invalid` with `program_address`. Run the returned command. If there is none, don't send this message to the program.",
	} {
		if !strings.Contains(string(doc), phrase) {
			t.Errorf("shared.md lacks %q", phrase)
		}
	}
}

// Risk: The skill lets an agent take lead alone (FR-009, D1). The old sentence
// "A first call without `--role` defaults to worker" must not stand
// unqualified either, because the bus asks while the lead is vacant (D133).
func TestAgentInstructionsAskBeforeLead(t *testing.T) {
	shared := skillSourceText(t, "shared.md")
	for _, phrase := range []string{
		"Take lead only when the operator tells you to",
		"When lead is offered, ask the operator first",
		"Never choose it alone",
		"defaults to worker only while the lead is held",
		"While it is vacant the bus asks",
	} {
		if !strings.Contains(shared, phrase) {
			t.Errorf("shared.md lacks %q", phrase)
		}
	}
	for _, name := range []string{"shared.md", "claude.md", "codex.md"} {
		text := skillSourceText(t, name)
		if strings.Count(text, "defaults to worker") != strings.Count(text, "defaults to worker only while the lead is held") {
			t.Errorf("%s says a call defaults to worker without the held-lead condition", name)
		}
	}
}

// Risk: The skill picks for the operator, or shows the wake menu in place of
// the numbered list (D3). The six rules are those of the D133 menu contract.
func TestAgentInstructionsNumberedExchange(t *testing.T) {
	shared := skillSourceText(t, "shared.md")
	for _, phrase := range []string{
		"Run `enroll advance` and use its result, not the flat menu of the wake channel",
		"connected to the origin named in the header, as a bare agent on no project",
		"Show `data.choices` as a numbered list, in the order given",
		"Wait for the operator to pick a number",
		"Never pick for them",
		"Run the command of the picked choice exactly",
		"A choice whose command is null means wait",
		"Repeat at the next boundary",
	} {
		if !strings.Contains(shared, phrase) {
			t.Errorf("shared.md lacks %q", phrase)
		}
	}
}

// skillSourceText returns one skill source with every run of white space as
// one space, so a phrase matches across a line break.
func skillSourceText(t *testing.T, name string) string {
	t.Helper()
	doc, err := os.ReadFile(filepath.Join("../install/skills/agent-bus", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(string(doc)), " ")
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
		"<WT>", "wt-"+strings.Repeat("a", 26),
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
