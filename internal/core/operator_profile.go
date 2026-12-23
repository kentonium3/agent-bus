package core

import (
	"regexp"
	"strings"
)

// OperatorProfile names the client profile that holds a seat's operator
// credential. It carries paths only, never a secret.
type OperatorProfile struct {
	ConfigHome string `json:"config_home"`
	StateHome  string `json:"state_home"`
}

var bareShellWord = regexp.MustCompile(`^[A-Za-z0-9_./:@%+=,-]+$`)

// OperatorCommand renders an operator command for the shell of the seat's
// machine, prefixed with the profile that holds the operator credential (C-6).
// A nil profile is the default one and has no prefix.
func OperatorCommand(profile *OperatorProfile, powershell bool, command string) string {
	if profile == nil {
		return command
	}
	if powershell {
		return "$env:XDG_CONFIG_HOME=" + ShellWord(true, profile.ConfigHome) + "; $env:XDG_STATE_HOME=" + ShellWord(true, profile.StateHome) + "; " + command
	}
	return "XDG_CONFIG_HOME=" + ShellWord(false, profile.ConfigHome) + " XDG_STATE_HOME=" + ShellWord(false, profile.StateHome) + " " + command
}

// ShellWord renders a value as one argument of an operator command.
func ShellWord(powershell bool, value string) string {
	switch {
	case powershell:
		// PowerShell reads smart single quotes as delimiters too.
		return "'" + strings.NewReplacer("'", "''", "‘", "‘‘", "’", "’’", "‚", "‚‚", "‛", "‛‛").Replace(value) + "'"
	case bareShellWord.MatchString(value):
		return value
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
