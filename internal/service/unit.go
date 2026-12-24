package service

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Kind is the closed set of service kinds. The empty kind is the controller.
type Kind string

const (
	KindController Kind = "controller"
	KindAutostart  Kind = "autostart"
)

// ParseKind rejects every kind outside the closed set.
func ParseKind(s string) (Kind, error) {
	switch Kind(s) {
	case "", KindController:
		return KindController, nil
	case KindAutostart:
		return KindAutostart, nil
	}
	return "", errors.New("unknown service unit kind")
}

// Environment selects the client profile an autostart unit runs with.
type Environment struct {
	ConfigHome string `json:"XDG_CONFIG_HOME"`
	StateHome  string `json:"XDG_STATE_HOME"`
}

// absolute requires POSIX paths: autostart has no Windows form.
func (e Environment) absolute() bool {
	return strings.HasPrefix(e.ConfigHome, "/") && strings.HasPrefix(e.StateHome, "/")
}

// key identifies the profile in the autostart unit name.
func (e Environment) key() string { return e.ConfigHome + "\n" + e.StateHome }

// Unit describes a service before registration.
type Unit struct {
	Name        string // from UnitName
	Exe         string // native path to the current executable
	BusRoot     string // native physical bus root
	InstallRoot string // native install root
	Log         string // native log path on macOS
	SID         string // current user's SID on Windows

	// An autostart unit runs Exe with "autostart run" under Environment and
	// has no bus root.
	Kind        Kind
	Environment Environment
}

// ErrUnrepresentable carries a path refusal reason for the caller's response.
type ErrUnrepresentable struct {
	Reason string
}

func (e *ErrUnrepresentable) Error() string {
	return "unrepresentable service unit path: " + e.Reason
}

// Check validates the required fields and the target manager's path limits.
func (u Unit) Check(goos string) error {
	if goos == "linux" && !validSystemdExecutable(u.Exe) {
		return &ErrUnrepresentable{Reason: "unrepresentable_path"}
	}
	for _, path := range []string{u.Exe, u.BusRoot, u.InstallRoot, u.Log, u.Environment.ConfigHome, u.Environment.StateHome} {
		if strings.ContainsFunc(path, func(r rune) bool { return r < ' ' || r == '\x7f' }) {
			return &ErrUnrepresentable{Reason: "control_character"}
		}
		// Task Scheduler expands environment references in paths.
		if goos == "windows" && strings.Contains(path, "%") {
			return &ErrUnrepresentable{Reason: "unrepresentable_path"}
		}
	}
	autostart := u.Kind == KindAutostart
	if autostart && !u.Environment.absolute() {
		return errors.New("an autostart unit requires both profile homes")
	}
	if u.Name == "" || u.Exe == "" || u.BusRoot == "" && !autostart {
		return errors.New("unit name, executable and bus root are required")
	}
	return nil
}

func validSystemdExecutable(exe string) bool {
	// Unit.Exe is an absolute path. systemd validates the decoded path and
	// applies the Linux byte limits for the path and its components.
	if !strings.HasPrefix(exe, "/") || len(exe) >= 4096 || !utf8.ValidString(exe) ||
		strings.ContainsAny(exe, "\\\"'*?[") || strings.HasSuffix(exe, "/") {
		return false
	}
	if strings.ContainsFunc(exe, func(r rune) bool {
		return r < ' ' || r == '\x7f' || (r >= 0xfdd0 && r <= 0xfdef) || r&0xfffe == 0xfffe
	}) {
		return false
	}
	for component := range strings.SplitSeq(exe, "/") {
		if len(component) > 255 {
			return false
		}
	}
	return !strings.HasSuffix(exe, "/.") && !strings.HasSuffix(exe, "/..")
}
