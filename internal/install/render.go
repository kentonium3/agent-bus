package install

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func restartCommand(installRoot, busRoot string, windows bool) string {
	if busRoot == "" {
		return ""
	}
	executable := filepath.Join(installRoot, currentPointer, installedBinaryNameFor(windows))
	if !windows {
		executable = filepath.ToSlash(executable)
	}
	return shellCommand(executable, []string{"controller", "run", "--root", busRoot}, windows)
}

type resumeCommand struct {
	Executable string   `json:"executable"`
	Argv       []string `json:"argv"`
	Command    string   `json:"command"`
}

func newResumeCommand(executable string, argv []string) resumeCommand {
	return resumeCommand{
		Executable: platform.ToContractPath(executable),
		Argv:       slices.Clone(argv),
		Command:    shellCommand(executable, argv, runtime.GOOS == "windows"),
	}
}

func (r resumeCommand) nextStepCommand() string { return nextStepCommand(r.Command) }

func nextStepCommand(command string) string {
	if utf8.RuneCountInString(command) > 300 {
		return ""
	}
	return command
}

func incompleteUpdate(operation string, effects []string, resume resumeCommand) *contract.Refusal {
	return contract.Refuse(contract.CodeUpdateIncomplete).WithData(struct {
		OperationID string        `json:"operation_id"`
		Effects     []string      `json:"effects"`
		Resume      resumeCommand `json:"resume"`
	}{operation, append([]string{}, effects...), resume}).WithCommand(resume.nextStepCommand())
}

func shellCommand(executable string, argv []string, powershell bool) string {
	var out strings.Builder
	escape := `'\''`
	if powershell {
		out.WriteString("& ")
		escape = "''"
	}
	for i, arg := range slices.Concat([]string{executable}, argv) {
		if i != 0 {
			out.WriteByte(' ')
		}
		out.WriteByte('\'')
		if powershell {
			// PowerShell recognizes smart single quotes as delimiters too.
			arg = strings.NewReplacer("'", escape, "‘", "‘‘", "’", "’’", "‚", "‚‚", "‛", "‛‛").Replace(arg)
		} else {
			arg = strings.ReplaceAll(arg, "'", escape)
		}
		out.WriteString(arg)
		out.WriteByte('\'')
	}
	return out.String()
}
