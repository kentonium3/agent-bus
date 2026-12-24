package launcher

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

type Observation string

const (
	Alive   Observation = "alive"
	Absent  Observation = "absent"
	Unknown Observation = "unknown"
	// tmux CHANGES (3.1c to 3.2) adds new-session -e for per-launch env.
	// Private sockets (-S), config isolation (-f), direct argv and exact
	// session targets (has-session and kill-session -t =name) predate it.
	TmuxVersionFloor = "3.2"
)

var tmuxVersion = regexp.MustCompile(`^tmux ([0-9]+\.[0-9]+(?:\.[0-9]+)*)([a-z]?)(-rc[0-9]+)?$`)
var errDispatchUnconfirmed = errors.New("terminal dispatch did not return a result")

func validTmuxVersion(output string) bool {
	match := tmuxVersion.FindStringSubmatch(strings.TrimSpace(output))
	if match == nil {
		return false
	}
	floor := tmuxVersion.FindStringSubmatch("tmux " + TmuxVersionFloor)
	cmp := compareVersion(match[1], floor[1])
	return cmp > 0 || cmp == 0 && (match[2] > floor[2] || match[2] == floor[2] && match[3] == "")
}

type Terminal struct {
	Program, Socket string
	Environment     []string
}

func (t Terminal) checkEndpoint() error {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		return contract.Refuse(contract.CodeUnsupported)
	}
	if !filepath.IsAbs(t.Socket) || filepath.Clean(t.Socket) != t.Socket ||
		!ownedDirectory(filepath.Dir(t.Socket)) {
		return errors.New("unsafe terminal endpoint")
	}
	info, err := os.Lstat(t.Socket)
	if !errors.Is(err, os.ErrNotExist) && (err != nil || info.Mode()&os.ModeSocket == 0) {
		return errors.New("unsafe terminal socket")
	}
	return nil
}

func (t Terminal) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, t.Program, args...)
	cmd.Env = t.Environment
	if cmd.Env == nil {
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C"}
	}
	cmd.WaitDelay = time.Second
	return cmd
}

func (t Terminal) Check(ctx context.Context) ChildResult {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := t.command(ctx, "-V").Output()
	if err != nil {
		return ChildResult{Failure: "prerequisite", Program: "terminal"}
	}
	if !validTmuxVersion(string(out)) {
		return ChildResult{Failure: "prerequisite", Program: "terminal", Minimum: TmuxVersionFloor}
	}
	if t.Probe(ctx, Process{ID: "l-00000000000000000000000000"}) == Unknown {
		return ChildResult{Failure: "prerequisite", Program: "terminal"}
	}
	return ChildResult{}
}

func MissingProgram(name, minimum string) *contract.Refusal {
	data := map[string]any{"program": name, "minimum": nil}
	if minimum != "" {
		data["minimum"] = minimum
	}
	return contract.Refuse(contract.CodePrerequisiteMissing).WithData(data)
}

// SkippedProgramRefusal refuses a program that was found at path but not
// trusted. A command, when there is one, configures that path.
func SkippedProgramRefusal(name, path, command string) *contract.Refusal {
	return contract.Refuse(contract.CodePrerequisiteMissing).WithData(map[string]any{"program": name, "minimum": nil, "path": path}).WithCommand(command)
}

func (t Terminal) Start(ctx context.Context, launch Launch) (Process, error) {
	if err := t.checkEndpoint(); err != nil {
		return Process{}, err
	}
	if !contract.ValidLaunchID(launch.ID) || !filepath.IsAbs(launch.Program) || !filepath.IsAbs(launch.Directory) {
		return Process{}, errors.New("invalid terminal launch")
	}
	// Tmux expands formats in -c, even though it receives separate argv.
	dir := strings.ReplaceAll(launch.Directory, "#", "##")
	args := []string{"-S", t.Socket, "-f", "/dev/null", "new-session", "-d", "-s", "ab-" + launch.ID,
		"-c", dir, "-n", launch.Title}
	for _, assignment := range launch.Environment {
		args = append(args, "-e", assignment)
	}
	args = append(args, "--", launch.Program)
	args = append(args, launch.Args...)
	cmd := t.command(ctx, args...)
	if err := cmd.Start(); err != nil {
		return Process{}, err
	}
	if err := cmd.Wait(); err != nil {
		// If the client was interrupted, the terminal server may still act
		// on its request. An ordinary exit means it reported a final result.
		if ctx.Err() != nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() < 0 {
			err = errors.Join(errDispatchUnconfirmed, err)
		}
		return Process{}, err
	}
	return Process{ID: launch.ID}, nil
}

func (t Terminal) ControlArgs(mode string, process Process) []string {
	return []string{"-S", t.Socket, mode, "-t", "=ab-" + process.ID}
}

func (t Terminal) Probe(ctx context.Context, process Process) Observation {
	if !contract.ValidLaunchID(process.ID) || t.checkEndpoint() != nil {
		return Unknown
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := t.command(ctx, t.ControlArgs("has-session", process)...).CombinedOutput()
	if ctx.Err() != nil {
		return Unknown
	}
	if err == nil {
		return Alive
	}
	var failure *exec.ExitError
	if errors.As(err, &failure) {
		return classifyProbe(failure.ExitCode(), string(out), t.Socket, "ab-"+process.ID)
	}
	return Unknown
}

func classifyProbe(exit int, diagnostic, socket, target string) Observation {
	if exit == 1 {
		switch strings.TrimSpace(diagnostic) {
		case "can't find session: " + target, "can't find session: =" + target,
			"no server running on " + socket,
			"error connecting to " + socket + " (No such file or directory)":
			return Absent
		}
	}
	return Unknown
}

func (t Terminal) Stop(ctx context.Context, process Process) error {
	if err := t.checkEndpoint(); err != nil {
		return err
	}
	if !contract.ValidLaunchID(process.ID) {
		return errors.New("invalid terminal target")
	}
	return t.command(ctx, t.ControlArgs("kill-session", process)...).Run()
}

func ShellCommand(program string, args ...string) string {
	words := append([]string{program}, args...)
	for i, word := range words {
		if word == "" || strings.ContainsAny(word, " \t\r\n'\"$&;|<>*?()[]{}!#`\\~") {
			words[i] = "'" + strings.ReplaceAll(word, "'", "'\"'\"'") + "'"
		}
	}
	return strings.Join(words, " ")
}

func TerminalEnvironment(home, config, state string) []string {
	result := []string{"HOME=" + home, "XDG_CONFIG_HOME=" + config, "XDG_STATE_HOME=" + state, "LANG=C", "SHELL=/bin/sh"}
	for _, name := range []string{"PATH", "TMPDIR", "TERM", "USER", "LOGNAME"} {
		if value, ok := os.LookupEnv(name); ok {
			result = append(result, name+"="+value)
		}
	}
	return result
}
