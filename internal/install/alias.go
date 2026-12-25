package install

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const aliasOpen, aliasClose = "# >>> agent-bus claude alias >>>", "# <<< agent-bus claude alias <<<"

// claudeAlias is the alias the installer offers and, under --alias, the new
// bytes of the rc file. The states are offered, applied, unchanged and unavailable.
type claudeAlias struct {
	state, line, rcFile string
	old, content        []byte // the rc file as read, and its new bytes: nil unless it is to be written
	absent              bool   // the rc file did not exist when it was read
	mode                os.FileMode
}

// aliasLine quotes in two steps, so a path with spaces or quotes stays one
// word: the executable and `claude` as shell words, then that text as the alias value.
func aliasLine(executable string) string {
	words := cli.ShellCommand(executable, []string{"claude"}, false)
	return "alias claude='" + strings.ReplaceAll(words, "'", `'\''`) + "'"
}

// rcFile is the startup file of the operator's shell, by the base name of
// SHELL. Another shell has none.
func rcFile(home string) string {
	switch filepath.Base(os.Getenv("SHELL")) {
	case "zsh":
		if dir := os.Getenv("ZDOTDIR"); dir != "" {
			home = dir
		}
		return filepath.Join(home, ".zshrc")
	case "bash":
		return filepath.Join(home, ".bashrc")
	}
	return ""
}

// planAlias settles the alias without writing. The rc file is read only under --alias.
func planAlias(executable, home string, apply bool) (claudeAlias, error) {
	usage := contract.Refuse(contract.CodeUsageInvalid)
	if runtime.GOOS == "windows" {
		if apply {
			return claudeAlias{}, usage
		}
		return claudeAlias{state: "unavailable"}, nil
	}
	a := claudeAlias{state: "offered", line: aliasLine(executable), rcFile: rcFile(home), mode: 0600}
	if !filepath.IsAbs(a.rcFile) {
		a.rcFile = ""
	}
	if !apply {
		return a, nil
	}
	if a.rcFile == "" {
		return a, usage
	}
	if err := a.read(); err != nil {
		return a, err
	}
	a.state = "unchanged"
	if updated := withAliasBlock(string(a.old), a.line); a.absent || updated != string(a.old) {
		a.state, a.content = "applied", []byte(updated)
	}
	return a, nil
}

// read takes the rc file's bytes and mode. A link, or anything else that is
// not a regular file, is refused: the installer never replaces one.
func (a *claudeAlias) read() error {
	a.old, a.absent = nil, false
	info, err := os.Lstat(a.rcFile)
	if err == nil && info.Mode().IsRegular() {
		a.mode = info.Mode().Perm()
		a.old, err = os.ReadFile(a.rcFile)
	} else if err == nil {
		err = os.ErrInvalid
	}
	if a.absent = errors.Is(err, os.ErrNotExist); err != nil && !a.absent {
		return unsafeLocation("rc_file")
	}
	return nil
}

// withAliasBlock puts the one marked block in an rc file's text: it replaces
// the block that is there, or adds one at the end. No other byte changes.
func withAliasBlock(old, line string) string {
	block := aliasOpen + "\n" + line + "\n" + aliasClose + "\n"
	start := strings.Index("\n"+old, "\n"+aliasOpen+"\n")
	if start < 0 {
		if old != "" && !strings.HasSuffix(old, "\n") {
			old += "\n"
		}
		return old + block
	}
	// An open marker with no close marker is replaced alone.
	end := start + len(aliasOpen) + 1
	if at := strings.Index(old[start:], "\n"+aliasClose); at >= 0 {
		end = start + at + 1 + len(aliasClose)
		if strings.HasPrefix(old[end:], "\n") {
			end++
		}
	}
	return old[:start] + block + old[end:]
}

// apply writes the rc file when the plan says so, and returns the response member.
func (a claudeAlias) apply() (map[string]string, error) {
	if a.content != nil {
		// The registration ran since the file was read. An rc file edited in
		// that time is not replaced; the operator runs the command again.
		if was := a; a.read() != nil || a.absent != was.absent || !bytes.Equal(a.old, was.old) {
			return nil, unsafeLocation("rc_file")
		}
		err := makeParents(filepath.Dir(a.rcFile))
		if err == nil {
			err = platform.WriteAtomic(a.rcFile, a.content, a.mode)
		}
		if err != nil {
			return nil, unsafeLocation("rc_file")
		}
	}
	member := map[string]string{"state": a.state}
	if a.line != "" {
		member["line"] = a.line
	}
	if a.rcFile != "" {
		member["rc_file"] = platform.ToContractPath(a.rcFile)
	}
	return member, nil
}
