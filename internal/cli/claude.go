package cli

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// claudeTerminal says whether standard output is a terminal. Tests replace it.
var claudeTerminal = func() bool { return launcher.Interactive(os.Stdout) }

// ClaudeMain is `agent-bus claude [args...]` (contracts/launcher-argv.md):
// args is everything after `claude`. Only an attached start reads a required
// client config, writes a file or adds flags; every other start gives the
// provider exactly args. It never reads a bearer and prints nothing itself on
// a pass-through start.
func ClaudeMain(args []string, _ io.Reader, _, stderr io.Writer) int {
	plan := launcher.PlanPlain(args, claudeTerminal())
	program, ref, mcpFile := "claude", plan.Ref, ""
	local, err := DefaultLocal()
	if err == nil {
		var cfg Config
		cfg, err = local.ReadConfig()
		program = cmp.Or(cfg.ProviderProgram, program)
	}
	switch plan.Mode {
	case launcher.Attached:
		// A client that was never configured is refused: no fall-back to plain claude.
		if err == nil {
			if plan.Mint {
				ref = contract.NewConversationRef()
			}
			mcpFile, err = local.writeClaudeConfig(ref)
		}
		if err != nil {
			return render(stderr, "claude", Reply{}, err, false)
		}
	case launcher.Unattached:
		fmt.Fprintln(stderr, launcher.UnattachedNotice)
	}
	if runtime.GOOS == "windows" {
		// Windows waits for the provider, and Ctrl+C reaches both processes:
		// taking the signal keeps this one alive until the provider exits.
		signal.Notify(make(chan os.Signal, 1), os.Interrupt)
	}
	exit, err := launcher.StartPlain(program, plan.Argv(args, ref, mcpFile), launcher.PlainEnv(os.Environ(), plan.Mode, ref))
	if err != nil {
		fmt.Fprintln(stderr, "agent-bus: claude is not on the path.")
		return 1
	}
	return exit
}

// InvokedExecutable is this program as it was invoked, made absolute without
// resolving links: the path entry when it was found on the path. An installed
// suite runs through a `current` link, and a resolved path would name the old
// release after the next update (research.md R8).
func InvokedExecutable() (string, error) {
	invoked := os.Args[0]
	if filepath.Base(invoked) == invoked {
		found, err := exec.LookPath(invoked)
		if err != nil {
			if found, err = os.Executable(); err != nil {
				return "", err
			}
		}
		invoked = found
	}
	return filepath.Abs(invoked)
}

var claudeConfigName = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}\.json$`)

// writeClaudeConfig writes the per-run MCP config of one attached start, in
// the form `install configure --wake-config` writes, and prunes old ones. It
// holds the executable, the conversation and nothing else: no credential.
func (l *Local) writeClaudeConfig(ref string) (string, error) {
	path, err := l.stateFile("claude", ref, ".json", true)
	if err != nil {
		return "", err
	}
	var cfg struct {
		Servers struct {
			AgentBus struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
				Env     struct{} `json:"env"`
			} `json:"agent-bus"`
		} `json:"mcpServers"`
	}
	entry := &cfg.Servers.AgentBus
	if entry.Command, err = InvokedExecutable(); err != nil {
		return "", err
	}
	entry.Args = []string{"attach", "--conversation", ref}
	if err := platform.WriteAtomic(path, append(jsonValue(cfg), '\n'), 0600); err != nil {
		return "", err
	}
	pruneClaudeConfigs(filepath.Dir(path), time.Now())
	return path, nil
}

// pruneClaudeConfigs removes the launcher's MCP configs older than 30 days.
// Nothing replaces the provider's process to clean up at exit, so each
// attached start does it. It removes only regular files named <uuid>.json,
// and only from a real, owner-only directory.
func pruneClaudeConfigs(dir string, now time.Time) {
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() || platform.CheckOwnerOnly(dir) != nil {
		return
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		info, err := entry.Info()
		if err == nil && info.Mode().IsRegular() && claudeConfigName.MatchString(entry.Name()) && now.Sub(info.ModTime()) > 30*24*time.Hour {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
}
