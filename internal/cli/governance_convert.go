package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// ConvertedExport is a governance export converted to version 3: its bytes,
// the pointer of each member dropped, and, when Checked, the pointers whose
// dropped value differs from the settings file of the root compared.
type ConvertedExport struct {
	Export           []byte
	Dropped, Differs []string
	Checked          bool
}

// GovernanceConvert is the local convert command. The conversion is injected,
// because this package cannot import the one that owns the export. The
// command sends nothing, and it creates the output only when no file of that
// name exists, so it never replaces an export or any other file.
func GovernanceConvert(convert func(export []byte, root string) (ConvertedExport, error)) Handlers {
	return Handlers{"governance.convert": func(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		export, err := platform.ReadFile(opts["export-file"])
		if errors.Is(err, fs.ErrNotExist) {
			return contract.Result{}, contract.Refuse(contract.CodeNotFound)
		} else if err != nil {
			return contract.Result{}, contract.Refuse(contract.CodeUnsafeLocation)
		}
		converted, err := convert(export, opts["root"])
		if err != nil {
			return contract.Result{}, err
		}
		out, err := platform.CreateOwnerOnly(opts["out"])
		if errors.Is(err, fs.ErrExist) {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		} else if err != nil {
			return contract.Result{}, contract.Refuse(contract.CodeUnsafeLocation)
		}
		_, err = out.Write(converted.Export)
		if err = errors.Join(err, out.Close()); err != nil {
			// Only the file this call created is removed.
			return contract.Result{}, errors.Join(err, os.Remove(opts["out"]))
		}
		comparison := "unchecked"
		if converted.Checked {
			comparison = "checked"
		}
		return contract.Result{Code: contract.CodeOK, Data: map[string]any{
			"dropped": append([]string{}, converted.Dropped...), "out": opts["out"],
			"comparison": comparison, "differs": append([]string{}, converted.Differs...),
		}}, nil
	}}
}

// exportRepair adds the command that repairs a refused export. The server
// receives the export's bytes, not its file name, so only the CLI can write
// the command. An export with admin settings in it gets the convert command;
// one whose approval no longer matches gets the plan command. A retry by
// --attempt has no file name, so it gets the convert command without a path.
// A command too long for next_step.command goes whole in data.command.
// Paths are quoted for the shell of the operating system the CLI runs on.
func (inv invocation) exportRepair(reply Reply, powershell bool) Reply {
	file, root := inv.values["export-file"], inv.values["root"]
	// The command name is a plain word, so only its values are quoted.
	shellQuote := func(word string) string { return strings.TrimPrefix(ShellCommand(word, nil, powershell), "& ") }
	var command string
	switch {
	case reply.Code == contract.CodeAdminSettingInExport && (inv.operation == "governance.plan" || inv.operation == "governance.publish"):
		command = "agent-bus governance convert"
		if file != nil {
			command += " --export-file " + shellQuote(file[0]) + " --out " + shellQuote(strings.TrimSuffix(file[0], filepath.Ext(file[0]))+".v3.json")
		}
	case reply.Code == contract.CodeApprovalStale && inv.operation == "governance.publish" && file != nil:
		command = "agent-bus governance plan --export-file " + shellQuote(file[0])
	default:
		return reply
	}
	if root != nil && file != nil {
		command += " --root " + shellQuote(root[0])
	}
	var envelope map[string]json.RawMessage
	if json.Unmarshal(reply.Raw, &envelope) != nil {
		return reply
	}
	next := map[string]any{"text": contract.NextStepText(reply.Code), "command": command}
	if utf8.RuneCountInString(command) > 300 {
		var data map[string]json.RawMessage
		if json.Unmarshal(envelope["data"], &data) != nil || data == nil {
			data = map[string]json.RawMessage{}
		}
		data["command"], next["command"] = jsonValue(command), nil
		envelope["data"] = jsonValue(data)
		reply.Data = envelope["data"]
	} else {
		reply.Command = command
	}
	envelope["next_step"] = jsonValue(next)
	reply.Raw = jsonValue(envelope)
	return reply
}

// ShellCommand writes a command line that the operator's shell reads as
// exactly these words: PowerShell on Windows, a POSIX shell elsewhere. Every
// word is quoted, and PowerShell gets the call operator.
func ShellCommand(executable string, argv []string, powershell bool) string {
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
