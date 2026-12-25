package install

import (
	"bytes"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Risk: Wrong section order, or bytes that differ between runs (FR-001,
// NFR-002). Wording is owned by the tests in internal/cli; this test checks
// only how the parts are put together.
func TestSkillRender(t *testing.T) {
	const hat, origin, executable = "HAT-MARK", "https://origin-mark.invalid:8443", "/opt/exe-mark/current/agent-bus"
	read := func(name string) string {
		t.Helper()
		doc, err := os.ReadFile("skills/agent-bus/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(doc)
	}
	shared := strings.TrimSpace(read("shared.md"))
	for _, provider := range []string{"claude", "codex"} {
		t.Run(provider, func(t *testing.T) {
			got, err := renderSkill(provider, hat, origin, executable)
			if err != nil {
				t.Fatal(err)
			}
			again, err := renderSkill(provider, hat, origin, executable)
			if err != nil || !bytes.Equal(got, again) {
				t.Fatalf("two renders differ (error %v)", err)
			}

			// The four parts, in D91's order, one blank line apart, with one
			// trailing newline. Built here from the files on disk, so the
			// bytes hold the four inputs and the sources and nothing else.
			source := read(provider + ".md")
			end := strings.Index(source, "\n---\n")
			if !strings.HasPrefix(source, "---\nname: agent-bus\n") || end < 0 {
				t.Fatalf("%s.md has no frontmatter", provider)
			}
			frontmatter, section := source[:end+len("\n---")], strings.TrimSpace(source[end+len("\n---\n"):])
			header := "# agent-bus\n\nHat: `" + hat + "`. Origin: `" + origin + "`. Executable: `" + executable + "`."
			want := strings.Join([]string{frontmatter, header, shared, section}, "\n\n") + "\n"
			if string(got) != want {
				t.Fatalf("render differs from frontmatter, header, shared text, provider section:\n%s", firstDifference(string(got), want))
			}
			if !strings.HasPrefix(section, "## ") || strings.Contains(section, "\n---\n") {
				t.Errorf("the %s section still holds frontmatter", provider)
			}

			// Each input reaches the header line and no other line.
			for i, changed := range [][3]string{{"OTHER-HAT", origin, executable}, {hat, "https://other.invalid", executable}, {hat, origin, "/other/agent-bus"}} {
				other, err := renderSkill(provider, changed[0], changed[1], changed[2])
				if err != nil {
					t.Fatal(err)
				}
				a, b := strings.Split(string(got), "\n"), strings.Split(string(other), "\n")
				if len(a) != len(b) {
					t.Fatalf("input %d changes the number of lines", i)
				}
				for n := range a {
					if (a[n] != b[n]) != strings.HasPrefix(a[n], "Hat: `") {
						t.Errorf("input %d: line %d differs=%v: %q", i, n+1, a[n] != b[n], a[n])
					}
				}
			}
		})
	}
	if got, err := renderSkill("gemini", hat, origin, executable); err == nil || got != nil {
		t.Errorf("unknown provider: got %d bytes and error %v", len(got), err)
	}
}

func firstDifference(got, want string) string {
	a, b := strings.Split(got, "\n"), strings.Split(want, "\n")
	for n := 0; n < len(a) && n < len(b); n++ {
		if a[n] != b[n] {
			return "line " + strconv.Itoa(n+1) + ": got " + a[n] + "\nwant " + b[n]
		}
	}
	return "lengths differ"
}
