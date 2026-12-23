package adminsettings

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// ownerOnly is what an unsafe_mode failure expects. It names the owner
// because the mode command cannot repair a file another account owns.
const ownerOnly = "a regular file owned by the account that runs the controller, with access for that account only"

// Require loads the settings file of root for a start or a check. A missing
// or invalid file is the catalogued refusal with its exact repair command.
// requested is the root as the admin gave it; the command names it by its
// absolute path, so it can be pasted in any folder.
func Require(root, hat, requested string) (*Settings, error) {
	settings, failures, err := Load(root, hat)
	requested = Absolute(requested)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, WithCommand(contract.Refuse(contract.CodeAdminSettingsMissing).WithData(map[string]any{"path": platform.ToContractPath(Path(root))}),
			CommandLine("agent-bus", "controller", "settings", "init", "--root", requested))
	}
	if err != nil || len(failures) == 0 {
		return settings, err
	}
	repair := CommandLine("agent-bus", "controller", "settings", "check", "--root", requested)
	for i, failure := range failures {
		if failure.Reason == ReasonUnsafeMode {
			failures[i].Data["expected"] = ownerOnly
			path := Absolute(Path(root))
			repair = modeRepair(runtime.GOOS == "windows", path)
			if !ownedByCaller(path) {
				// chmod cannot repair a file another account owns. The owner
				// must be the account that runs this, by its number.
				repair = sequence(false, commandLine(false, "sudo", "chown", strconv.Itoa(os.Getuid()), path), repair)
			}
		}
	}
	return nil, WithCommand(contract.Refuse(contract.CodeAdminSettingsInvalid).WithData(map[string]any{"failures": failures}), repair)
}

var ownedByCaller = platform.OwnedByCaller

// Absolute is the path a printed command names, so the command works from
// any folder. A path that already does, absolute or starting with a
// separator, stays exactly as typed. No symlink is resolved, and a relative
// path stays as typed too when the working folder is unknown.
func Absolute(path string) string {
	if path == "" || filepath.IsAbs(path) || os.IsPathSeparator(path[0]) {
		return path
	}
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// modeRepair is the command that makes the file at path owner-only again.
// On Windows the reset comes first: cutting inheritance alone leaves another
// account's explicit grant in place. The Windows text is pinned by a test
// and has not been run on Windows.
func modeRepair(windows bool, path string) string {
	if !windows {
		return commandLine(false, "chmod", "600", path)
	}
	return commandLine(true, "icacls", path, "/reset") + "; " +
		commandLine(true, "icacls", path, "/inheritance:r", "/grant:r") + ` "${env:USERNAME}:(F)"`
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

// Sequence joins commands into one line for the admin's shell, POSIX or
// PowerShell. A later command runs only when the one before it succeeded.
func Sequence(commands ...string) string { return sequence(runtime.GOOS == "windows", commands...) }

func sequence(windows bool, commands ...string) string {
	if !windows {
		return strings.Join(commands, " && ")
	}
	// Windows PowerShell has no &&.
	line := commands[len(commands)-1]
	for i := len(commands) - 2; i >= 0; i-- {
		line = commands[i] + "; if ($?) { " + line + " }"
	}
	return line
}

// StoreFormat refuses a store that is not at current, the format this binary
// runs. It comes before any refusal about the settings file, and every start
// path decides here. The migrate command is named only for a format that
// command accepts, 1 up to current; nothing this binary runs helps a store
// with no format or a newer one. format is as the store reports it.
func StoreFormat(format any, current int, requested string) error {
	number, isInt := format.(int)
	if isInt && number == current {
		return nil
	}
	refusal := contract.Refuse(contract.CodeMigrationRequired).WithData(map[string]any{"from_version": format})
	if !isInt || number < 1 || number > current {
		return refusal
	}
	return WithCommand(refusal, CommandLine("agent-bus", "controller", "migrate", "--root", Absolute(requested)))
}

// RestorePending is the refusal of a command that an unfinished restore
// blocks. record is the root's restore record and requested the root as the
// admin named it. The command runs that same restore again.
func RestorePending(record []byte, requested string) error {
	value, refusal := contract.Decode(record, contract.RestorePendingShape)
	if refusal != nil {
		// Nothing is read from a record that is not exactly its shape.
		return contract.Refuse(contract.CodeInternalError)
	}
	snapshot, _ := value.(*contract.Object).Get("snapshot")
	name, _ := snapshot.(*contract.Object).Get("name")
	return WithCommand(contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"pending": "restore"}),
		CommandLine("agent-bus", "controller", "restore", "--root", Absolute(requested), "--snapshot", name.(string)))
}
