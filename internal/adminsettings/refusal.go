package adminsettings

import (
	"errors"
	"io/fs"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// ownerOnly is what an unsafe_mode failure expects. It names the owner
// because the mode command cannot repair a file another account owns.
const ownerOnly = "a regular file owned by the account that runs the controller, with access for that account only"

// Require loads the settings file of root for a start or a check. A missing
// or invalid file is the catalogued refusal with its exact repair command.
// requested is the root as the admin gave it, so the command can be pasted.
func Require(root, hat, requested string) (*Settings, error) {
	settings, failures, err := Load(root, hat)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, WithCommand(contract.Refuse(contract.CodeAdminSettingsMissing).WithData(map[string]any{"path": Path(root)}),
			CommandLine("agent-bus", "controller", "settings", "init", "--root", requested))
	}
	if err != nil || len(failures) == 0 {
		return settings, err
	}
	repair := CommandLine("agent-bus", "controller", "settings", "check", "--root", requested)
	for i, failure := range failures {
		if failure.Reason == ReasonUnsafeMode {
			failures[i].Data["expected"] = ownerOnly
			repair = CommandLine("chmod", "600", Path(root))
			if runtime.GOOS == "windows" {
				repair = CommandLine("icacls", Path(root), "/inheritance:r", "/grant:r") + ` "${env:USERNAME}:(F)"`
			}
		}
	}
	return nil, WithCommand(contract.Refuse(contract.CodeAdminSettingsInvalid).WithData(map[string]any{"failures": failures}), repair)
}

// WithCommand gives a refusal of a local controller command its repair
// command: in the next step, or whole in data.command when the envelope's
// 300 characters cannot hold it. The refusal's data must be a map[string]any.
func WithCommand(refusal *contract.Refusal, command string) *contract.Refusal {
	if utf8.RuneCountInString(command) <= 300 {
		return refusal.WithCommand(command)
	}
	refusal.Data.(map[string]any)["command"] = command
	return refusal
}

// CommandLine joins words for the admin's shell, POSIX or PowerShell. A word
// of plain characters stays bare, so the usual command reads as typed; any
// other is single-quoted.
func CommandLine(words ...string) string { return commandLine(runtime.GOOS == "windows", words...) }

func commandLine(windows bool, words ...string) string {
	plain := "+,-./:=@_"
	escape := strings.NewReplacer("'", `'\''`)
	if windows {
		// PowerShell takes the smart single quotes as delimiters too.
		plain, escape = plain+`\`, strings.NewReplacer("'", "''", "‘", "‘‘", "’", "’’", "‚", "‚‚", "‛", "‛‛")
	}
	out := slices.Clone(words)
	for i, word := range out {
		bare := word != "" && strings.IndexFunc(word, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(plain, r))
		}) < 0
		if !bare {
			out[i] = "'" + escape.Replace(word) + "'"
		}
	}
	return strings.Join(out, " ")
}

// MigrationRequired is the refusal of a store that is not at the format this
// binary runs, with the exact migrate command. It comes before any refusal
// about the settings file.
func MigrationRequired(from any, requested string) *contract.Refusal {
	return WithCommand(contract.Refuse(contract.CodeMigrationRequired).WithData(map[string]any{"from_version": from}),
		CommandLine("agent-bus", "controller", "migrate", "--root", requested))
}
