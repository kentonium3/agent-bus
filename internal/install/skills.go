package install

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed skills/agent-bus/shared.md skills/agent-bus/claude.md skills/agent-bus/codex.md
var skillSources embed.FS

// renderSkill returns the SKILL.md bytes for one provider (D91's order): the
// provider file's frontmatter, the header, the shared text, the provider
// section. The four arguments and the embedded sources are everything the
// bytes hold. The executable is written as given: the caller passes the path
// as invoked, and it is not resolved here.
//
// Stable bytes: each part loses its leading and trailing white space, the
// parts are joined by one blank line, and the result ends with one newline.
func renderSkill(provider, hat, origin, executable string) ([]byte, error) {
	if provider != "claude" && provider != "codex" {
		return nil, fmt.Errorf("unknown skill provider %q", provider)
	}
	source, err := skillSources.ReadFile("skills/agent-bus/" + provider + ".md")
	if err != nil {
		return nil, err
	}
	shared, err := skillSources.ReadFile("skills/agent-bus/shared.md")
	if err != nil {
		return nil, err
	}
	const open, end = "---\n", "\n---\n"
	text := string(source)
	at := strings.Index(text, end)
	if !strings.HasPrefix(text, open) || at < 0 {
		return nil, fmt.Errorf("skill source %s.md has no frontmatter", provider)
	}
	parts := []string{
		text[:at+len(end)],
		"# agent-bus\n\nHat: `" + hat + "`. Origin: `" + origin + "`. Executable: `" + executable + "`.",
		string(shared),
		text[at+len(end):],
	}
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}
	return []byte(strings.Join(parts, "\n\n") + "\n"), nil
}
