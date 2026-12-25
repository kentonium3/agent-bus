package install

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Risk: two blocks, a changed rc file outside the block, or an alias that
// splits the executable's path (FR-005).
func TestAliasBlock(t *testing.T) {
	const spaced = "/opt/agent bus/agent-bus"
	if got, want := aliasLine(spaced), `alias claude=''\''/opt/agent bus/agent-bus'\'' '\''claude'\'''`; got != want {
		t.Errorf("line for a spaced path = %s, want %s", got, want)
	}
	if got, want := aliasLine("/opt/agent-bus"), `alias claude=''\''/opt/agent-bus'\'' '\''claude'\'''`; got != want {
		t.Errorf("line for a plain path = %s, want %s", got, want)
	}

	line, other := aliasLine(spaced), aliasLine("/opt/agent-bus")
	block := aliasOpen + "\n" + line + "\n" + aliasClose + "\n"
	const head, tail = "export EXAMPLE=1\n", "# after the block\nalias ll='ls -l'\n"
	for name, c := range map[string]struct{ old, want string }{
		"an empty file gains the block":       {"", block},
		"the block goes at the end":           {head, head + block},
		"a last line with no newline is kept": {"export EXAMPLE=1", head + block},
		"the same block is left alone":        {head + block + tail, head + block + tail},
		"another line is replaced in place":   {head + aliasOpen + "\n" + other + "\n" + aliasClose + "\n" + tail, head + block + tail},
		"a marker in a comment is no block":   {"echo " + aliasOpen + "\n", "echo " + aliasOpen + "\n" + block},
	} {
		got := withAliasBlock(c.old, line)
		if got != c.want || strings.Count(got, aliasOpen+"\n") != strings.Count(c.want, aliasOpen+"\n") {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
		if again := withAliasBlock(got, line); again != got {
			t.Errorf("%s: a second pass changed the text to %q", name, again)
		}
	}
}

// Risk: the written block does not survive a real shell: the alias splits a
// spaced path, or the shell reads another word as the command (FR-005).
func TestAliasBlockInShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the alias is not offered on Windows")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ZDOTDIR", home)
	shell, flags := "", []string{"-ic"}
	for _, name := range []string{"zsh", "bash"} {
		if found, err := exec.LookPath(name); err == nil {
			shell = found
			break
		}
	}
	if shell == "" {
		t.Skip("no zsh or bash on this machine")
	}
	t.Setenv("SHELL", shell)
	// A launcher at a spaced path that prints the words it was given.
	launcher := filepath.Join(home, "agent bus", "agent-bus")
	maintenanceOK(t, os.Mkdir(filepath.Dir(launcher), 0700))
	writeTestFile(t, launcher, "#!/bin/sh\nprintf 'word:%s\\n' \"$@\"\n", 0700)
	alias, err := planAlias(launcher, home, true)
	maintenanceOK(t, err)
	if _, err := alias.apply(); err != nil || alias.state != "applied" {
		t.Fatalf("alias = %s, %v, want applied", alias.state, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, shell, append(flags, "claude --example 'two words'")...)
	command.Dir = home
	out, err := command.Output()
	if want := "word:claude\nword:--example\nword:two words\n"; err != nil || string(out) != want {
		t.Fatalf("%s ran the alias as %q, %v, want %q", filepath.Base(shell), out, err, want)
	}
}
