package service

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Unit describes a controller service before registration.
type Unit struct {
	Name        string // from UnitName
	Exe         string // native path to the current executable
	BusRoot     string // native physical bus root
	InstallRoot string // native install root
	Log         string // native log path on macOS
	SID         string // current user's SID on Windows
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
	for _, path := range []string{u.Exe, u.BusRoot, u.InstallRoot, u.Log} {
		if strings.ContainsFunc(path, func(r rune) bool { return r < ' ' || r == '\x7f' }) {
			return &ErrUnrepresentable{Reason: "control_character"}
		}
		// Task Scheduler expands environment references in paths.
		if goos == "windows" && strings.Contains(path, "%") {
			return &ErrUnrepresentable{Reason: "unrepresentable_path"}
		}
	}
	if u.Name == "" || u.Exe == "" || u.BusRoot == "" {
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
