package service

import (
	"context"
	"encoding/xml"
	"errors"
	"os"
	"os/user"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

type launchd struct {
	managerExec
	home, domain string
}

func newLaunchd(run Runner) *launchd {
	m := &launchd{managerExec: executable("/bin/launchctl", "launchctl", run)}
	if account, err := user.Current(); err == nil && account.Uid != "" && filepath.IsAbs(account.HomeDir) {
		m.home, m.domain = account.HomeDir, "gui/"+account.Uid
	}
	return m
}

func (*launchd) Name() string { return "launchd" }

func (m *launchd) action(ctx context.Context, verb, target string, args ...string) error {
	if m.domain == "" {
		return managerFailure(m.base, -1)
	}
	_, code, err := m.call(ctx, nil, append([]string{verb, target}, args...)...)
	if verb == "bootout" && err == nil {
		switch code {
		case 113, 3:
			return nil
		case 5:
			// A generic I/O error leaves the job state ambiguous. Require a
			// fresh query confirming the label is gone.
			_, printCode, printErr := m.call(ctx, nil, "print", target)
			if printErr == nil && (printCode == 113 || printCode == 3) {
				return nil
			}
		}
	}
	return m.checked(code, err)
}

func (m *launchd) Available(ctx context.Context) error {
	return m.available(m.action(ctx, "print", m.domain), m.Name(), "no_gui_domain")
}

func (m *launchd) file(name string) string {
	return filepath.Join(m.home, "Library", "LaunchAgents", name+".plist")
}

func (m *launchd) Register(ctx context.Context, u Unit, content []byte) (string, error) {
	out, loaded, err := m.printJob(ctx, u.Name)
	if err != nil {
		return "", err
	}
	if loaded {
		exe, args, err := launchdCommand(out)
		if err != nil {
			return "", err
		}
		if !SameCommand(exe, args, u.Exe, u.BusRoot) {
			return "", errors.New("launchd command does not match unit")
		}
		if err := m.action(ctx, "bootout", m.domain+"/"+u.Name); err != nil {
			return "", err
		}
	}
	if err := os.MkdirAll(filepath.Join(u.InstallRoot, "logs"), 0700); err != nil {
		return "", errors.New("could not create service log directory")
	}
	file := m.file(u.Name)
	return file, publishUnit(ctx, file, content)
}

func (m *launchd) Start(ctx context.Context, name string) error {
	target := m.domain + "/" + name
	if err := m.action(ctx, "enable", target); err != nil {
		return err
	}
	status, err := m.Active(ctx, name)
	if err != nil {
		return err
	}
	switch status.State {
	case Absent:
		return m.action(ctx, "bootstrap", m.domain, m.file(name))
	case Inactive, Activating:
		return m.action(ctx, "kickstart", target)
	case Active:
		return nil
	default:
		return errors.New("launchd state unreadable")
	}
}

func (m *launchd) Stop(ctx context.Context, name string) error {
	target := m.domain + "/" + name
	if err := m.action(ctx, "disable", target); err != nil {
		return err
	}
	return m.action(ctx, "bootout", target)
}

func (m *launchd) Active(ctx context.Context, name string) (Status, error) {
	out, loaded, err := m.printJob(ctx, name)
	if err != nil {
		return Status{State: Unknown}, err
	}
	if !loaded {
		return Status{State: Absent}, nil
	}
	return launchdStatus(out), nil
}

func (m *launchd) printJob(ctx context.Context, name string) (string, bool, error) {
	if m.domain == "" {
		return "", false, managerFailure(m.base, -1)
	}
	out, code, err := m.call(ctx, nil, "print", m.domain+"/"+name)
	if err == nil && (code == 113 || code == 3) {
		return "", false, nil
	}
	if err := m.checked(code, err); err != nil {
		return "", false, err
	}
	return string(out), true, nil
}

func (m *launchd) Registered(ctx context.Context, name string) (string, []string, error) {
	out, loaded, err := m.printJob(ctx, name)
	if err != nil {
		return "", nil, err
	}
	if loaded {
		return launchdCommand(out)
	}
	var plist struct {
		Dict struct {
			Entries []struct {
				XMLName xml.Name
				Key     string   `xml:",chardata"`
				Args    []string `xml:"string"`
			} `xml:",any"`
		} `xml:"dict"`
	}
	data, err := os.ReadFile(m.file(name))
	if m.home == "" || err != nil || xml.Unmarshal(data, &plist) != nil {
		return "", nil, errors.New("launchd command unreadable")
	}
	var args []string
	for i, entry := range plist.Dict.Entries {
		if entry.XMLName.Local != "key" {
			continue
		}
		switch entry.Key {
		case "Program":
			return "", nil, errors.New("launchd command unreadable")
		case "ProgramArguments":
			if args != nil || i+1 == len(plist.Dict.Entries) || plist.Dict.Entries[i+1].XMLName.Local != "array" {
				return "", nil, errors.New("launchd command unreadable")
			}
			args = plist.Dict.Entries[i+1].Args
		}
	}
	if len(args) == 0 {
		return "", nil, errors.New("launchd command unreadable")
	}
	return args[0], args[1:], nil
}

func launchdCommand(out string) (string, []string, error) {
	unreadable := errors.New("launchd command unreadable")
	var exe string
	var argv []string
	inArgs, complete := false, false
	for line := range strings.SplitSeq(out, "\n") {
		if inArgs {
			if arg, ok := strings.CutPrefix(line, "\t\t"); ok {
				argv = append(argv, arg)
				continue
			}
			if line != "\t}" {
				return "", nil, unreadable
			}
			inArgs, complete = false, true
		}
		if line == "\targuments = {" {
			if complete {
				return "", nil, unreadable
			}
			inArgs = true
		}
		key, value, _ := strings.Cut(line, " = ")
		if key == "\tprogram" || key == "\tdefault program" {
			if exe != "" || !path.IsAbs(value) {
				return "", nil, unreadable
			}
			exe = value
		}
	}
	if !complete || exe == "" || len(argv) == 0 || exe != argv[0] {
		return "", nil, unreadable
	}
	return exe, argv[1:], nil
}

func (m *launchd) Remove(ctx context.Context, name, _ string) error {
	if err := m.action(ctx, "bootout", m.domain+"/"+name); err != nil {
		return err
	}
	return removeUnit(ctx, m.file(name))
}

func launchdStatus(out string) Status {
	var state, pid, lastExit string
	for line := range strings.SplitSeq(out, "\n") {
		key, value, _ := strings.Cut(strings.TrimPrefix(line, "\t"), " = ")
		switch key {
		case "state":
			state = value
		case "pid":
			pid = value
		case "last exit code":
			lastExit = value
		}
	}
	n := positivePID(pid)
	switch {
	case state == "running" && n > 0:
		return Status{State: Active, PID: n}
	case state == "" || state == "running" || pid != "":
		return Status{State: Unknown, PID: n}
	case lastExit == "(never exited)" || lastExit == "0":
		return Status{State: Inactive}
	default:
		if code, err := strconv.Atoi(lastExit); err == nil && code != 0 {
			return Status{State: Activating}
		}
		return Status{State: Unknown}
	}
}
