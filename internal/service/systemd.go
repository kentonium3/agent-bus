package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type systemd struct{ managerExec }

func newSystemd(run Runner) *systemd {
	m := executable("/usr/bin/systemctl", "systemctl", run)
	if m.missing {
		m = executable("/bin/systemctl", "systemctl", run)
	}
	return &systemd{m}
}

func (*systemd) Name() string { return "systemd" }

func (m *systemd) command(ctx context.Context, args ...string) ([]byte, int, error) {
	env := []string{}
	for _, key := range []string{"XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS"} {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return m.call(ctx, env, append([]string{"--user"}, args...)...)
}

func (m *systemd) action(ctx context.Context, args ...string) error {
	_, code, err := m.command(ctx, args...)
	return m.checked(code, err)
}

func (m *systemd) Available(ctx context.Context) error {
	return m.available(m.action(ctx, "show-environment"), m.Name(), "no_user_manager")
}

func (m *systemd) unitFile(ctx context.Context, name string) (string, error) {
	out, code, err := m.command(ctx, "show-environment")
	if err := m.checked(code, err); err != nil {
		return "", err
	}
	config, ok := systemdEnvValue(property(string(out), "XDG_CONFIG_HOME"))
	if !ok {
		return "", errors.New("systemd user unit directory unavailable")
	}
	if config == "" {
		home, ok := systemdEnvValue(property(string(out), "HOME"))
		if !ok || !filepath.IsAbs(home) {
			return "", errors.New("systemd user unit directory unavailable")
		}
		config = filepath.Join(home, ".config")
	} else if !filepath.IsAbs(config) {
		return "", errors.New("systemd user unit directory unavailable")
	}
	return filepath.Join(config, "systemd", "user", name+".service"), nil
}

// show-environment uses ANSI-C shell quoting for values that need escaping.
func systemdEnvValue(value string) (string, bool) {
	quoted, ok := strings.CutPrefix(value, "$'")
	if !ok {
		return value, !strings.ContainsRune(value, 0)
	}
	quoted, ok = strings.CutSuffix(quoted, "'")
	if !ok {
		return "", false
	}
	var decoded strings.Builder
	for quoted != "" {
		if rest, ok := strings.CutPrefix(quoted, `\"`); ok {
			decoded.WriteByte('"')
			quoted = rest
			continue
		}
		r, multibyte, rest, err := strconv.UnquoteChar(quoted, '\'')
		if err != nil || r == 0 {
			return "", false
		}
		if multibyte {
			decoded.WriteRune(r)
		} else {
			decoded.WriteByte(byte(r))
		}
		quoted = rest
	}
	return decoded.String(), true
}

func (m *systemd) Register(ctx context.Context, u Unit, content []byte) (string, error) {
	file, err := m.unitFile(ctx, u.Name)
	if err == nil {
		err = publishUnit(ctx, file, content)
	}
	if err != nil {
		return "", err
	}
	return file, m.action(ctx, "daemon-reload")
}

func (m *systemd) Start(ctx context.Context, name string) error {
	unit := name + ".service"
	if err := m.action(ctx, "enable", unit); err != nil {
		return err
	}
	return m.action(ctx, "start", unit)
}

func (m *systemd) Stop(ctx context.Context, name string) error {
	unit := name + ".service"
	if err := m.action(ctx, "disable", unit); err != nil {
		return err
	}
	return m.action(ctx, "stop", unit)
}

func (m *systemd) Active(ctx context.Context, name string) (Status, error) {
	out, code, err := m.command(ctx, "show", "-p", "LoadState,ActiveState,SubState,MainPID", name+".service")
	text := string(out)
	if err == nil && property(text, "LoadState") == "not-found" {
		return Status{State: Absent}, nil
	}
	if err := m.checked(code, err); err != nil {
		return Status{State: Unknown}, err
	}
	state := State(property(text, "ActiveState"))
	if property(text, "SubState") == "auto-restart" {
		state = Activating
	}
	switch state {
	case Active, Activating, Inactive, Failed:
	default:
		state = Unknown
	}
	return Status{State: state, PID: positivePID(property(text, "MainPID"))}, nil
}

func (m *systemd) Registered(ctx context.Context, name string) (string, []string, error) {
	return m.registered(ctx, name, "")
}

func (m *systemd) registered(ctx context.Context, name, expectedFile string) (string, []string, error) {
	out, code, err := m.command(ctx, "show", "-p", "ExecStart,FragmentPath,DropInPaths,NeedDaemonReload", name+".service")
	if err := m.checked(code, err); err != nil {
		return "", nil, err
	}
	text := string(out)
	file := property(text, "FragmentPath")
	if expectedFile != "" && (file != expectedFile || property(text, "DropInPaths") != "") {
		return "", nil, errRecord
	}
	show := property(text, "ExecStart")
	exe, rest, _ := strings.Cut(strings.TrimPrefix(show, "{ path="), " ; argv[]=")
	argv, _, found := strings.Cut(rest, " ; ")
	if !strings.HasPrefix(show, "{ path=") || !found || strings.Count(show, " ; argv[]=") != 1 {
		return "", nil, errors.New("systemd command unreadable")
	}
	if words := systemdWords(argv, false); len(words) > 0 {
		if words[0] != exe {
			return "", nil, errors.New("systemd command unreadable")
		}
		return exe, words[1:], nil
	}
	// systemctl can flatten argv into an unquoted string. Recover the word
	// boundaries only from the loaded, unmodified fragment without overrides.
	if filepath.IsAbs(file) && filepath.Base(file) == name+".service" &&
		property(text, "DropInPaths") == "" && property(text, "NeedDaemonReload") == "no" {
		data, err := os.ReadFile(file)
		if err == nil && strings.Count(string(data), "\nExecStart=") == 1 {
			line := property(string(data), "ExecStart")
			words := systemdWords(strings.TrimPrefix(line, ":"), true)
			if len(words) > 0 && words[0] == exe {
				return exe, words[1:], nil
			}
		}
	}
	return "", nil, errors.New("systemd command unreadable")
}

func (m *systemd) Remove(ctx context.Context, name, _ string) error {
	file, err := m.unitFile(ctx, name)
	if err != nil {
		return err
	}
	status, err := m.Active(ctx, name)
	if err != nil {
		return err
	}
	if status.State != Absent {
		if err := m.Stop(ctx, name); err != nil {
			return err
		}
	}
	if err := removeUnit(ctx, file); err != nil {
		return err
	}
	return m.action(ctx, "daemon-reload")
}

func property(text, key string) string {
	for line := range strings.SplitSeq(text, "\n") {
		if value, ok := strings.CutPrefix(line, key+"="); ok {
			return value
		}
	}
	return ""
}

var systemdWord = regexp.MustCompile(`^"(?:[^"\\]|\\["\\])*"`)

func systemdWords(line string, unitFile bool) []string {
	expandDollar := !strings.Contains(strings.Trim(strings.SplitN(line, `" `, 2)[0], `"`), "$")
	var words []string
	for line = strings.TrimSpace(line); line != ""; line = strings.TrimSpace(line) {
		word := systemdWord.FindString(line)
		if word == "" {
			return nil
		}
		value, err := strconv.Unquote(word)
		if err != nil {
			return nil
		}
		if unitFile {
			value = strings.ReplaceAll(value, "%%", "%")
			if expandDollar {
				value = strings.ReplaceAll(value, "$$", "$")
			}
		}
		words = append(words, value)
		line = line[len(word):]
		if line != "" && line[0] != ' ' && line[0] != '\t' {
			return nil
		}
	}
	return words
}
