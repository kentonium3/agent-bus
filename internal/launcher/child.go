package launcher

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

type Child struct {
	Account, SwitchProgram string
}

type ChildInput struct {
	ID, Seat, Conversation, Title, Workspace, Machine, Mode, Proof string
	Origin, Hat, TrustRootSHA256, Endpoint                         string
	// Agents, when set, are the only agents the launch account's base may
	// be for (D121): a check of any other fails with "identity".
	Agents []string `json:",omitempty"`
}

// SeatTitle names a terminal seat and identifies its persistent profile.
func SeatTitle(project, role, machine, seat string) string {
	return fmt.Sprintf("%s %s @%s · %s", project, role, machine, seat)
}

type ChildResult struct {
	Process                             Observation
	Endpoint, Program, Minimum, Failure string
	Dispatch                            string `json:",omitempty"`
	// Consent is the detached prompt's outcome after a completed dispatch.
	Consent Consent `json:",omitempty"`
	// Path is a terminal program the check found but did not trust or run.
	// PathNameable says that group write is all that keeps it untrusted.
	Path         string `json:",omitempty"`
	PathNameable bool   `json:",omitempty"`
}

func (c Child) Invoke(ctx context.Context, mode string, input ChildInput) ChildResult {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		return ChildResult{Failure: "unsupported"}
	}
	binary, err := os.Executable()
	if err != nil {
		return ChildResult{Failure: "unknown"}
	}
	program := binary
	args := []string{"launch-child", mode}
	if c.Account != "" {
		program = c.switchProgram()
		args = append([]string{"-n", "-u", c.Account, "--", binary}, args...)
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return ChildResult{Failure: "unknown"}
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env = []string{"LANG=C"}
	if c.Account == "" {
		cmd.Env = TerminalEnvironment(os.Getenv("HOME"), os.Getenv("XDG_CONFIG_HOME"), os.Getenv("XDG_STATE_HOME"))
		// The child reads the profile this client was selected by (platform.ClientDirVariable).
		if dir, selected := os.LookupEnv("AGENT_BUS_CLIENT_DIR"); selected {
			cmd.Env = append(cmd.Env, "AGENT_BUS_CLIENT_DIR="+dir)
		}
	}
	cmd.Stdin = bytes.NewReader(raw)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	var result ChildResult
	if err != nil || json.Unmarshal(out, &result) != nil {
		if c.Account != "" && mode == "--check" {
			return ChildResult{Failure: "prerequisite", Program: "account_switch"}
		}
		return ChildResult{Failure: "unknown", Process: Unknown}
	}
	return result
}

func (c Child) switchProgram() string {
	if c.SwitchProgram != "" {
		return c.SwitchProgram
	}
	return "sudo"
}

func (c Child) SignInCommand() string {
	return c.interactiveCommand("--sign-in")
}

func (c Child) AttachCommand(seat, id, endpoint string) string {
	return c.interactiveCommand("--attach", seat, id, endpoint)
}

// AttachArgv is the program and arguments AttachCommand prints (D126).
func (c Child) AttachArgv(seat, id, endpoint string) (string, []string) {
	return c.interactiveArgv("--attach", seat, id, endpoint)
}

func (c Child) interactiveCommand(args ...string) string {
	program, argv := c.interactiveArgv(args...)
	return ShellCommand(program, argv...)
}

func (c Child) interactiveArgv(args ...string) (string, []string) {
	binary, _ := os.Executable()
	if c.Account != "" {
		return c.switchProgram(), append([]string{"-u", c.Account, "--", binary, "launch-child"}, args...)
	}
	return binary, append([]string{"launch-child"}, args...)
}

// PrivateTerminalDir locates the launch account's terminal directory.
func PrivateTerminalDir(home string) string {
	return filepath.Join(home, ".ab-tmux")
}

// TerminalProfileDir locates the persistent profile for a seat title and bus.
func TerminalProfileDir(terminalDir, origin, hat, title string) string {
	key := sha256.Sum256([]byte(origin + "\x00" + hat + "\x00" + title))
	return filepath.Join(terminalDir, fmt.Sprintf("agent-%x", key[:8]), "agent-bus")
}

func TerminalForAccount(program string) (Terminal, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) || !trustedHome(home) {
		return Terminal{}, errors.New("launch home unavailable")
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil {
		return Terminal{}, errors.New("launch home unavailable")
	}
	dir := PrivateTerminalDir(home)
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) || !ownedDirectory(dir) {
		return Terminal{}, errors.New("private terminal directory unavailable")
	}
	if program == "" {
		program = "tmux"
	}
	program = launchProgram(program, home)
	for _, sub := range []string{"config", "state"} {
		path := filepath.Join(dir, sub)
		if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) || !ownedDirectory(path) {
			return Terminal{}, errors.New("private terminal context unavailable")
		}
	}
	// A private server never inherits the launch account's tmux/agent state.
	env := append(TerminalEnvironment(dir, filepath.Join(dir, "config"), filepath.Join(dir, "state")), "PATH="+launchPath(home))
	return Terminal{Program: program, Socket: filepath.Join(dir, "bus"), Environment: env}, nil
}

func launchCandidates(home string) []string {
	candidates := []string{"/usr/bin", "/bin", "/usr/local/bin", "/opt/homebrew/bin", "/home/linuxbrew/.linuxbrew/bin"}
	if filepath.IsAbs(home) {
		candidates = append([]string{filepath.Join(home, ".local", "bin"), filepath.Join(home, "bin")}, candidates...)
	}
	return candidates
}

func launchPath(home string) string {
	var dirs []string
	for _, dir := range launchCandidates(home) {
		if path := trustedLaunchPath(dir, true); path != "" && !strings.ContainsRune(path, os.PathListSeparator) {
			dirs = append(dirs, path)
		}
	}
	if len(dirs) == 0 {
		// An empty PATH entry would search the working directory.
		return "/dev/null"
	}
	return strings.Join(dirs, string(os.PathListSeparator))
}

func trustedLaunchPath(path string, directory bool) string {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || !trustedLaunchParents(filepath.Dir(resolved)) || !trustedLaunchEntry(resolved, directory, false) {
		return ""
	}
	return resolved
}

func trustedLaunchParents(path string) bool { return launchParents(path, 0022) }

func launchParents(path string, writers os.FileMode) bool {
	parent := filepath.Dir(path)
	return (parent == path || launchParents(parent, writers)) && launchEntry(path, true, true, writers)
}

// A helper invoked through the account switch must not resolve a name with
// the caller's PATH or a relative path from the caller's working directory.
func launchProgram(program, home string) string {
	if filepath.IsAbs(program) {
		return program
	}
	if program == "" || filepath.Base(program) != program {
		return ""
	}
	for _, dir := range filepath.SplitList(launchPath(home)) {
		if path := trustedLaunchPath(filepath.Join(dir, program), false); path != "" {
			if executable, err := exec.LookPath(path); err == nil {
				return executable
			}
		}
	}
	return ""
}

// LaunchProgram resolves a configured program as the launch child does.
func LaunchProgram(program, home string) string { return launchProgram(program, home) }

// SkippedProgram finds a bare program name that LaunchProgram did not resolve
// (agent-bus#329). It looks in every candidate directory, since a trusted one
// can hold a link into one that is not, names the entry there and never runs
// it. It also reports whether group write is all that keeps it untrusted.
func SkippedProgram(program, home string) (path string, groupWriteOnly bool) {
	if program == "" || filepath.Base(program) != program {
		return "", false
	}
	for _, dir := range launchCandidates(home) {
		path := filepath.Join(dir, program)
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			continue
		}
		// A configured path is followed again at every run, so it may hold one
		// link at most, the entry itself: a hop in between is not checked. An
		// unclean link can hide one behind "..", so it does not count either.
		link, err := os.Lstat(path)
		target := path
		if to, linkErr := os.Readlink(path); linkErr == nil {
			if target = to; !filepath.IsAbs(to) {
				target = filepath.Join(dir, to)
			}
			if to != filepath.Clean(to) {
				target = ""
			}
		}
		directory, directoryErr := filepath.EvalSymlinks(dir)
		final, finalErr := filepath.EvalSymlinks(path)
		holds := func(dir string) bool {
			return launchParents(filepath.Dir(dir), 0002) && launchEntry(dir, true, false, 0002)
		}
		return path, err == nil && directoryErr == nil && finalErr == nil && directory == dir && final == target && launchOwner(link) &&
			holds(dir) && holds(filepath.Dir(target)) && launchEntry(target, false, false, 0002)
	}
	return "", false
}

func (t Terminal) endpoint() string {
	program, _ := filepath.EvalSymlinks(t.Program)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%d\x00%s\x00%s", os.Geteuid(), t.Socket, program))))
}

func (t Terminal) seatMarker(id string) string {
	return filepath.Join(filepath.Dir(t.Socket), "state", "seat-"+id)
}

func (t Terminal) Attach(ctx context.Context, id string, stdin io.Reader, stdout, stderr io.Writer) error {
	if !contract.ValidLaunchID(id) || t.checkEndpoint() != nil {
		return errors.New("invalid attach target")
	}
	cmd := t.command(ctx, t.ControlArgs("attach-session", Process{ID: id})...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	return cmd.Run()
}

func CheckWorkspace(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	// An actual entry and private file round trip check traversal and writing.
	root, err := os.OpenRoot(path)
	if err != nil {
		return false
	}
	defer root.Close()
	entries, err := root.Open(".")
	if err != nil {
		return false
	}
	_, err = entries.Readdirnames(1)
	entries.Close()
	if err != nil && !errors.Is(err, io.EOF) {
		return false
	}
	test, err := os.CreateTemp(path, ".ab-check-")
	if err != nil {
		return false
	}
	return errors.Join(test.Close(), os.Remove(test.Name())) == nil
}

func CheckProvider(ctx context.Context, program string) ChildResult {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if out, err := providerCommand(ctx, program, "--version").Output(); err != nil || !meetsFloor(string(out), ClaudeVersionFloor) {
		minimum := ""
		if _, err := exec.LookPath(program); err == nil {
			minimum = ClaudeVersionFloor
		}
		return ChildResult{Failure: "prerequisite", Program: "provider", Minimum: minimum}
	}
	out, err := providerCommand(ctx, program, "auth", "status").Output()
	var status struct{ LoggedIn *bool }
	if json.Unmarshal(out, &status) == nil && status.LoggedIn != nil {
		if err == nil && *status.LoggedIn {
			return ChildResult{}
		}
		return ChildResult{Failure: "signin"}
	}
	// The login-status seam is used by older provider adapters.
	out, err = providerCommand(ctx, program, "login-status").Output()
	if err == nil && strings.TrimSpace(string(out)) == "signed in" {
		return ChildResult{}
	}
	return ChildResult{Failure: "signin"}
}

func providerCommand(ctx context.Context, program string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, program, args...)
	home, _ := os.UserHomeDir()
	cmd.Env = append(TerminalEnvironment(home, os.Getenv("XDG_CONFIG_HOME"), os.Getenv("XDG_STATE_HOME")), "PATH="+launchPath(home))
	cmd.WaitDelay = time.Second
	return cmd
}

func ProviderSignIn(ctx context.Context, program string, stdin io.Reader, stdout, stderr io.Writer) error {
	cmd := providerCommand(ctx, program, "auth", "login")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	return cmd.Run()
}

func ProviderLaunch(input ChildInput, program, config string) (Launch, error) {
	path, err := exec.LookPath(program)
	if err != nil {
		return Launch{}, err
	}
	return Launch{ID: input.ID, Program: path, Directory: input.Workspace, Title: input.Title, Args: ProviderArgs(input.Mode, input.Conversation, config)}, nil
}

// ProviderArgs is the shared attended and managed Claude launch argument vector.
func ProviderArgs(mode, conversation, config string) []string {
	selector := "--session-id"
	if mode == "resume" {
		selector = "--resume"
	}
	return []string{selector, conversation, "--strict-mcp-config", "--mcp-config", config,
		"--dangerously-load-development-channels", "server:agent-bus"}
}

func ChildMain(args []string, stdin io.Reader, stdout, stderr io.Writer,
	programs func() (string, string, error), checkAuthority func(Terminal, ChildInput) ChildResult,
	start func(context.Context, Terminal, ChildInput, string) error,
	writeMarker func(string, []byte, os.FileMode) error) int {
	ctx := context.Background()
	if len(args) == 0 || args[0] == "--attach" && len(args) != 4 || args[0] != "--attach" && len(args) != 1 {
		return 2
	}
	terminalProgram, provider, configErr := programs()
	home, homeErr := os.UserHomeDir()
	provider = launchProgram(provider, home)
	if args[0] == "--sign-in" {
		if configErr == nil && homeErr == nil && filepath.IsAbs(home) && trustedHome(home) &&
			ProviderSignIn(ctx, provider, stdin, stdout, stderr) == nil {
			return 0
		}
		return 1
	}
	terminal, err := TerminalForAccount(terminalProgram)
	if args[0] == "--attach" {
		if configErr != nil || err != nil || !contract.ValidLaunchID(args[2]) || terminal.endpoint() != args[3] {
			return 1
		}
		seat, err := os.ReadFile(terminal.seatMarker(args[2]))
		if err == nil && string(seat) == args[1] && terminal.Attach(ctx, args[2], stdin, stdout, stderr) == nil {
			return 0
		}
		return 1
	}
	var input ChildInput
	if json.NewDecoder(io.LimitReader(stdin, 65536)).Decode(&input) != nil {
		return 2
	}
	result := ChildResult{Failure: "prerequisite", Program: "terminal", Process: Unknown}
	if configErr != nil {
		result.Program = "launch_account"
	} else if err == nil {
		result = runChild(ctx, args[0], provider, terminal, input, checkAuthority, start, writeMarker)
	}
	if args[0] == "--check" && configErr == nil && err == nil && terminal.Program == "" {
		result.Path, result.PathNameable = SkippedProgram(cmp.Or(terminalProgram, "tmux"), home)
	}
	if json.NewEncoder(stdout).Encode(result) != nil {
		return 1
	}
	return 0
}

func runChild(ctx context.Context, mode, provider string, terminal Terminal, input ChildInput,
	checkAuthority func(Terminal, ChildInput) ChildResult, start func(context.Context, Terminal, ChildInput, string) error,
	writeMarker func(string, []byte, os.FileMode) error) ChildResult {
	endpoint := terminal.endpoint()
	switch mode {
	case "--dispatch", "--probe", "--stop":
		if input.Endpoint != endpoint || !contract.ValidLaunchID(input.ID) {
			return ChildResult{Failure: "unknown", Process: Unknown}
		}
		if mode != "--dispatch" && checkAuthority(terminal, input).Failure != "" {
			return ChildResult{Failure: "unknown", Process: Unknown}
		}
	}
	process := Process{ID: input.ID}
	switch mode {
	case "--check":
		if result := terminal.Check(ctx); result.Failure != "" {
			return result
		}
		if !CheckWorkspace(input.Workspace) {
			return ChildResult{Failure: "workspace"}
		}
		if result := CheckProvider(ctx, provider); result.Failure != "" {
			return result
		}
		if result := checkAuthority(terminal, input); result.Failure != "" {
			return result
		}
		return ChildResult{Endpoint: endpoint}
	case "--stop":
		_ = terminal.Stop(ctx, process)
		return ChildResult{Process: terminal.Probe(ctx, process)}
	case "--probe":
		return ChildResult{Process: terminal.Probe(ctx, process)}
	case "--dispatch":
		if input.Seat == "" {
			break
		}
		if err := start(ctx, terminal, input, provider); err != nil {
			if errors.Is(err, errDispatchUnconfirmed) {
				break
			}
			return ChildResult{Failure: "unknown", Dispatch: "abandoned"}
		}
		if err := writeMarker(terminal.seatMarker(input.ID), []byte(input.Seat), 0600); err != nil {
			return ChildResult{Failure: "unknown", Dispatch: "completed"}
		}
		// The seat has started: a consent error is journaled as not seen and
		// never fails the dispatch.
		consent, err := terminal.Consent(ctx, process)
		if err != nil {
			consent = ConsentNotSeen
		}
		return ChildResult{Dispatch: "completed", Consent: consent}
	}
	return ChildResult{Failure: "unknown"}
}
