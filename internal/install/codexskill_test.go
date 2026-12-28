package install

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// renderedCodexSkill returns the Codex skill as install writes it, with every
// run of white space as one space so a phrase matches across a line break.
func renderedCodexSkill(t *testing.T) string {
	t.Helper()
	skill, err := renderSkill("codex", "example-hat", "https://bus.example.invalid:8443", "agent-bus")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(string(skill)), " ")
}

// Risk: a Codex seat is told to take the shell route, which fails in Codex's
// sandbox, or is left without a rule when a command has no tool (FR-012,
// SC-004). The shipped bytes are checked, not the source alone.
func TestCodexSkillNamesTheMCPRoute(t *testing.T) {
	skill := renderedCodexSkill(t)
	for _, phrase := range []string{
		"do all bus work with the agent-bus MCP tools",
		"Never run the `agent-bus` shell CLI",
		"`location_not_writable`",
		"The tools take no conversation argument",
		"tell the operator which one and stop",
	} {
		if !strings.Contains(skill, phrase) {
			t.Errorf("the rendered Codex skill lacks %q", phrase)
		}
	}
}

// Risk: the shell route comes back into the Codex part of the skill as a
// command to copy or as the thread variable a shell command needs (FR-012).
func TestCodexSkillSourceHasNoShellCommand(t *testing.T) {
	raw, err := os.ReadFile("skills/agent-bus/codex.md")
	if err != nil {
		t.Fatal(err)
	}
	source := string(raw)
	if strings.Contains(source, "CODEX_THREAD_ID") {
		t.Error("codex.md names CODEX_THREAD_ID")
	}
	var fenced bool
	for i, line := range strings.Split(source, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if fenced && strings.Contains(line, "agent-bus") {
			t.Errorf("codex.md:%d has an agent-bus command in a fenced block: %q", i+1, line)
		}
	}
	if fenced {
		t.Error("codex.md ends inside a fenced block")
	}
}

// Risk: the skill or the operator page publishes where the bus credentials
// are: a store, attempt or lock file name, or a path under a home directory
// (NFR-003, charter public-repo hygiene).
func TestCodexSkillAndOperatorPageNameNoCredentialLocation(t *testing.T) {
	page, err := os.ReadFile("../../docs/operator/codex.md")
	if err != nil {
		t.Fatal(err)
	}
	location := regexp.MustCompile(`(?i)bearers\.json|client\.json|\.lock\b|attempt-locks|attempts[/\\]|[a-z0-9>_-]\.json\b` +
		`|~[/\\]|\$\{?HOME\b|%USERPROFILE%|%APPDATA%|\$\{?XDG_|/home/|/Users/|[A-Z]:\\|\.local/|\.config/|AGENT_BUS_[A-Z_]+`)
	for _, planted := range []string{"the store bearers.json", "attempts/<A>.json", "bearers.json.lock", "~/.codex/rules", "$HOME/x", "/home/op/x", `C:\Users\op`, "$XDG_STATE_HOME/agent-bus", "AGENT_BUS_CLIENT_DIR"} {
		if !location.MatchString(planted) {
			t.Fatalf("the scan accepts %q", planted)
		}
	}
	for name, text := range map[string]string{"the rendered Codex skill": renderedCodexSkill(t), "docs/operator/codex.md": string(page)} {
		for _, match := range location.FindAllString(text, -1) {
			t.Errorf("%s names a credential location: %q", name, match)
		}
	}
}
