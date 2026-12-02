package fakeprovider

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

// Launch records the synthetic terminal invocation and conversation identity.
type Launch struct {
	Actor        string   `json:"actor"`
	ID           string   `json:"id"`
	Conversation string   `json:"conversation"`
	WakeConfig   string   `json:"wake_config"`
	Args         []string `json:"args"`
	Socket       string
	Workspace    string
	Title        string
	Command      []string
	ServerEnv    []string
	Env          []string
}

type TerminalControl struct {
	Mode  string `json:"mode"`
	Actor string `json:"actor"`
}

func terminal(args, env []string, stdout, stderr io.Writer) int {
	if len(args) < 3 {
		return 2
	}
	dir, actor, args := args[0], args[1], args[2:]
	if len(args) == 1 && args[0] == "-V" {
		fmt.Fprintln(stdout, "tmux 3.7c")
		return 0
	}
	if slices.Contains(args, "new-session") {
		// Count every invocation before validation, the barrier, or session creation.
		attempt, err := os.CreateTemp(dir, "dispatch-attempt-")
		if err != nil || attempt.Close() != nil {
			return 2
		}
	}
	socket, config := "", ""
	for len(args) >= 2 && (args[0] == "-S" || args[0] == "-f") {
		if args[0] == "-S" && socket == "" {
			socket = args[1]
		} else if args[0] == "-f" && config == "" && args[1] == "/dev/null" {
			config = args[1]
		} else {
			return 2
		}
		args = args[2:]
	}
	if len(args) == 0 {
		return 2
	}
	if !privateSocket(dir, socket) {
		return 2
	}
	if args[0] == "new-session" {
		if config != "/dev/null" {
			return 2
		}
		if err := terminalDispatch(dir, actor, socket, args, env); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return 0
	}
	if len(args) != 3 || args[1] != "-t" || !strings.HasPrefix(args[2], "=") {
		return 2
	}
	target := strings.TrimPrefix(args[2], "=")
	if !validTarget(target) {
		return 2
	}
	if terminalControl(dir, "control.json").Mode == "probe_denied" {
		fmt.Fprintln(stderr, "synthetic probe denied")
		return 2
	}
	active := filepath.Join(dir, target+".active")
	if _, err := os.Stat(active); errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stderr, "can't find session: "+target)
		return 1
	} else if err != nil {
		return 2
	}
	switch args[0] {
	case "has-session", "attach-session", "attach":
		return 0
	case "kill-session":
		if err := awaitTerminalRelease(dir, "stop", "stop-hold", target); err != nil {
			return 2
		}
		if err := os.Remove(active); err == nil {
			return 0
		}
	}
	return 2
}

// Pin the first private socket, including an absent-session preflight probe.
func privateSocket(dir, socket string) bool {
	parent := filepath.Dir(socket)
	workspace := filepath.Dir(dir)
	relative, err := filepath.Rel(workspace, parent)
	if !filepath.IsAbs(socket) || filepath.Clean(socket) != socket || err != nil || !filepath.IsLocal(relative) {
		return false
	}
	parent, err = filepath.EvalSymlinks(parent)
	if err != nil {
		return false
	}
	workspace, err = filepath.EvalSymlinks(workspace)
	if err != nil || parent != filepath.Join(workspace, relative) {
		return false
	}
	info, err := os.Stat(parent)
	if err != nil || !info.IsDir() || platform.CheckOwnerOnly(parent) != nil {
		return false
	}
	if info, err := os.Lstat(socket); err == nil && info.Mode()&os.ModeSocket == 0 || err != nil && !errors.Is(err, os.ErrNotExist) {
		return false
	}
	pin := filepath.Join(dir, "socket.pin")
	if got, err := os.ReadFile(pin); err == nil {
		return string(got) == socket
	}
	file, err := os.CreateTemp(dir, "socket-pin-")
	if err != nil {
		return false
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(socket)
	if errors.Join(err, file.Close()) != nil {
		return false
	}
	if err := os.Link(file.Name(), pin); err != nil && !errors.Is(err, os.ErrExist) {
		return false
	}
	got, err := os.ReadFile(pin)
	return err == nil && string(got) == socket
}

func validTarget(target string) bool {
	return strings.HasPrefix(target, "ab-") && filepath.IsLocal(target) && !strings.ContainsAny(target, "/\\:")
}

func terminalControl(dir, name string) TerminalControl {
	var control TerminalControl
	if raw, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
		_ = json.Unmarshal(raw, &control)
	}
	return control
}

func awaitTerminalRelease(dir, kind, mode, target string) error {
	if terminalControl(dir, "control.json").Mode != mode {
		return nil
	}
	if err := os.WriteFile(filepath.Join(dir, kind+".waiting"), []byte(target), 0600); err != nil {
		return errors.New("cannot publish terminal barrier")
	}
	defer os.Remove(filepath.Join(dir, kind+".waiting"))
	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		if err := os.Remove(filepath.Join(dir, kind+".release")); err == nil {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return errors.New("synthetic terminal barrier timed out")
}

func terminalDispatch(dir, actor, socket string, args, env []string) (err error) {
	record, err := launchCommand(args, env)
	if err != nil {
		return err
	}
	target := "ab-" + record.ID
	conf := terminalControl(dir, "control.json")
	if !validTarget(target) || (conf.Actor != "" && actor != conf.Actor) {
		return errors.New("invalid synthetic terminal launch or account")
	}
	if conf.Mode == "hold" || conf.Mode == "hold_fail" {
		if err := awaitTerminalRelease(dir, "dispatch", conf.Mode, target); err != nil {
			return err
		}
		if conf.Mode == "hold_fail" {
			return errors.New("synthetic dispatch failed before spawn")
		}
	}
	record.Actor, record.Socket = actor, socket
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, target)
	f, err := os.OpenFile(path+".active", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return errors.New("synthetic terminal failed to create session")
	}
	defer func() {
		if err != nil {
			_ = os.Remove(path + ".active")
		}
	}()
	if err := f.Close(); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "launch-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(raw)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path+"-"+filepath.Base(file.Name())+".json")
}

func launchCommand(args, env []string) (Launch, error) {
	record := Launch{Args: args, ServerEnv: env}
	var target string
	var detached bool
	var paneEnv []string
	for tail := args[1:]; len(tail) != 0; {
		switch tail[0] {
		case "-d":
			detached = true
			tail = tail[1:]
		case "-s", "-c", "-n", "-e":
			if len(tail) < 2 {
				return Launch{}, errors.New("missing synthetic tmux option value")
			}
			switch tail[0] {
			case "-s":
				target = tail[1]
			case "-c":
				record.Workspace = tail[1]
			case "-n":
				record.Title = tail[1]
			case "-e":
				paneEnv = append(paneEnv, tail[1])
			}
			tail = tail[2:]
		default:
			if tail[0] == "--" {
				tail = tail[1:]
			}
			record.Command = tail
			tail = nil
		}
	}
	if !detached || !validTarget(target) || len(record.Command) == 0 || record.Workspace == "" {
		return Launch{}, errors.New("invalid synthetic terminal launch")
	}
	options, ok := terminalProviderOptions(record.Command[1:])
	if !ok {
		return Launch{}, errors.New("invalid synthetic provider arguments")
	}
	record.ID = strings.TrimPrefix(target, "ab-")
	record.WakeConfig, record.Conversation = options.config, options.conversation
	// Keep the startup environment separately so pane overrides cannot mask it.
	// Only record the harness's launch context and standard terminal settings.
	record.Env = slices.Concat(env, paneEnv)
	for _, assignment := range record.Env {
		name, _, found := strings.Cut(assignment, "=")
		if !found {
			return Launch{}, errors.New("invalid synthetic terminal environment")
		}
		switch name {
		case "HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "PATH", "TMPDIR",
			"TERM", "LANG", "LC_ALL", "USER", "LOGNAME", "SHELL", "SHLVL", "PWD", "OLDPWD", "_":
		default:
			return Launch{}, errors.New("unexpected synthetic terminal environment variable")
		}
	}
	return record, nil
}

type providerOptions struct {
	config, conversation string
}

func terminalProviderOptions(args []string) (providerOptions, bool) {
	var options providerOptions
	var busChannel bool
	for len(args) > 0 {
		switch args[0] {
		case "--strict-mcp-config":
			args = args[1:]
		case "--mcp-config", "--session-id", "--resume", "--dangerously-load-development-channels", "--channels":
			if len(args) < 2 || args[1] == "" || strings.HasPrefix(args[1], "-") {
				return options, false
			}
			switch args[0] {
			case "--mcp-config":
				if options.config != "" {
					return options, false
				}
				options.config = args[1]
			case "--session-id", "--resume":
				if options.conversation != "" {
					return options, false
				}
				options.conversation = args[1]
			case "--dangerously-load-development-channels", "--channels":
				if args[1] != "server:agent-bus" {
					return options, false
				}
				busChannel = true
			}
			args = args[2:]
		default:
			return options, false
		}
	}
	return options, options.config != "" && options.conversation != "" && busChannel
}

// MatchesResume requires exactly one conversation selector and checks its value.
func MatchesResume(command []string, conversation string) bool {
	if len(command) == 0 {
		return false
	}
	options, ok := terminalProviderOptions(command[1:])
	return ok && options.conversation == conversation && slices.Contains(command[1:], "--resume")
}
