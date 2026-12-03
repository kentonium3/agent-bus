package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf16"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	taskPreamble = `$ErrorActionPreference = 'Stop'; [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false); `
	taskTarget   = ` -TaskPath '\' -TaskName $env:AGENT_BUS_TASK_NAME`
	taskLookup   = `try { $t = Get-ScheduledTask` + taskTarget + ` } catch { ` +
		`if ($_.FullyQualifiedErrorId -eq 'CmdletizationQuery_NotFound,Get-ScheduledTask' -or ` +
		`$_.FullyQualifiedErrorId -like 'HRESULT 0x80070002,*') { exit 3 }; throw }; `
	taskProbe      = taskPreamble + `Get-ScheduledTask -TaskPath '\' | Out-Null`
	taskRegister   = taskPreamble + `Register-ScheduledTask` + taskTarget + ` -Xml (Get-Content -LiteralPath $env:AGENT_BUS_TASK_XML -Raw) -Force | Out-Null`
	taskStart      = taskPreamble + `Enable-ScheduledTask` + taskTarget + ` | Out-Null; Start-ScheduledTask` + taskTarget
	taskStop       = taskPreamble + `Disable-ScheduledTask` + taskTarget + ` | Out-Null; Stop-ScheduledTask` + taskTarget
	taskActive     = taskPreamble + taskLookup + `[string]$t.State`
	taskRegistered = taskPreamble + taskLookup + `if ($t.Actions.Count -ne 1) { exit 1 }; $t.Actions[0].Execute; $t.Actions[0].Arguments`
	taskRemove     = taskPreamble + taskLookup + `Unregister-ScheduledTask -InputObject $t -Confirm:$false`
	taskNotFound   = 3
)

type taskScheduler struct {
	managerExec
}

func newTaskScheduler(run Runner) *taskScheduler {
	root := os.Getenv("SystemRoot")
	if run != nil && (runtime.GOOS != "windows" || !filepath.IsAbs(root)) {
		root = "/windows"
		if runtime.GOOS == "windows" {
			root = `C:\Windows`
		}
	}
	var program string
	if filepath.IsAbs(root) && !strings.HasPrefix(filepath.ToSlash(root), "//") {
		program = platform.PowerShellPath(root)
	}
	manager := executable(program, "powershell.exe", run)
	manager.timeout = platform.PowerShellTimeout
	if run == nil && !manager.missing {
		manager.run = runTaskPowerShell
	}
	return &taskScheduler{managerExec: manager}
}

func runTaskPowerShell(ctx context.Context, program string, args, env []string) ([]byte, int, error) {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env = env
	out, err := platform.PowerShellOutput(ctx, cmd)
	if failure, ok := err.(*platform.PowerShellError); ok {
		if failure.ExitCode() == taskNotFound {
			return nil, taskNotFound, nil
		}
		return nil, failure.ExitCode(), failure
	}
	return out, 0, err
}

func (*taskScheduler) Name() string { return "task_scheduler" }

func (m *taskScheduler) command(ctx context.Context, script, name, file string) ([]byte, int, error) {
	// os/exec uses the last value for duplicate keys, case-insensitively on Windows.
	env := append(os.Environ(), "AGENT_BUS_TASK_NAME="+name, "AGENT_BUS_TASK_XML="+file)
	return m.call(ctx, env, "-NoProfile", "-NonInteractive", "-Command", script)
}

func (m *taskScheduler) action(ctx context.Context, script, name, file string) error {
	_, code, err := m.command(ctx, script, name, file)
	return m.checked(code, err)
}

func (m *taskScheduler) Available(ctx context.Context) error {
	err := m.action(ctx, taskProbe, "", "")
	if failure, ok := err.(*platform.PowerShellError); ok {
		return contract.Refuse(contract.CodeServiceUnavailable).WithData(map[string]any{
			"manager": m.Name(), "reason": "scheduler_unavailable",
			"exit_code": failure.ExitCode(), "detail": failure.Reason(),
		})
	}
	return m.available(err, m.Name(), "scheduler_unavailable")
}

func (m *taskScheduler) Register(ctx context.Context, u Unit, content []byte) (string, error) {
	if err := u.Check("windows"); err != nil {
		return "", err
	}
	root, err := filepath.Abs(u.InstallRoot)
	if err != nil || u.InstallRoot == "" || strings.Contains(root, "%") ||
		strings.HasPrefix(filepath.ToSlash(root), "//") {
		return "", &ErrUnrepresentable{Reason: "unrepresentable_path"}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	dir, err := PrepareRecordDir(root)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	file := filepath.Join(dir.Name(), u.Name+".xml")
	if err := publishUnit(ctx, file, EncodeTaskFile(content)); err != nil {
		return "", err
	}
	return file, m.action(ctx, taskRegister, u.Name, file)
}

func (m *taskScheduler) Start(ctx context.Context, name string) error {
	return m.action(ctx, taskStart, name, "")
}

func (m *taskScheduler) Stop(ctx context.Context, name string) error {
	return m.action(ctx, taskStop, name, "")
}

func (m *taskScheduler) Active(ctx context.Context, name string) (Status, error) {
	out, code, err := m.command(ctx, taskActive, name, "")
	if err == nil && code == taskNotFound {
		return Status{State: Absent}, nil
	}
	if err := m.checked(code, err); err != nil {
		return Status{State: Unknown}, err
	}
	switch strings.TrimSpace(string(out)) {
	case "Running":
		return Status{State: Active}, nil
	case "Queued":
		return Status{State: Activating}, nil
	case "Ready", "Disabled":
		return Status{State: Inactive}, nil
	}
	return Status{State: Unknown}, nil
}

func (m *taskScheduler) Registered(ctx context.Context, name string) (string, []string, error) {
	out, code, err := m.command(ctx, taskRegistered, name, "")
	if err := m.checked(code, err); err != nil {
		return "", nil, err
	}
	exe, line, found := strings.Cut(strings.TrimRight(string(out), "\r\n"), "\n")
	if !found || exe == "" || strings.ContainsAny(line, "\r\n") {
		return "", nil, errors.New("task command unreadable")
	}
	return strings.TrimSuffix(exe, "\r"), splitWindowsArgs(line), nil
}

func (m *taskScheduler) Remove(ctx context.Context, name, file string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	file = filepath.Clean(file)
	if !filepath.IsAbs(file) || strings.HasPrefix(filepath.ToSlash(file), "//") ||
		filepath.Base(filepath.Dir(file)) != "units" || filepath.Base(file) != name+".xml" {
		return errors.New("invalid task XML copy path")
	}
	if err := m.unregister(ctx, name); err != nil {
		return err
	}
	return removeUnit(ctx, file)
}

func (m *taskScheduler) unregister(ctx context.Context, name string) error {
	_, code, err := m.command(ctx, taskRemove, name, "")
	if err != nil || code != taskNotFound {
		if err := m.checked(code, err); err != nil {
			return err
		}
	}
	return nil
}

// splitWindowsArgs reverses quoteWindowsArg without depending on the host OS.
func splitWindowsArgs(line string) []string {
	var args []string
	for line = strings.TrimLeft(line, " \t"); line != ""; line = strings.TrimLeft(line, " \t") {
		var arg strings.Builder
		quoted := false
		for len(line) > 0 && (quoted || (line[0] != ' ' && line[0] != '\t')) {
			rest := strings.TrimLeft(line, `\`)
			slashes := len(line) - len(rest)
			line = rest
			if strings.HasPrefix(line, `"`) {
				arg.WriteString(strings.Repeat(`\`, slashes/2))
				if slashes%2 == 1 {
					arg.WriteByte('"')
				} else {
					quoted = !quoted
				}
				line = line[1:]
			} else if slashes != 0 {
				arg.WriteString(strings.Repeat(`\`, slashes))
			} else {
				arg.WriteByte(line[0])
				line = line[1:]
			}
		}
		args = append(args, arg.String())
	}
	return args
}

// Existing records hash the UTF-8 render rather than the UTF-16LE XML copy.
func taskFileContent(raw []byte) []byte {
	if len(raw) < 2 || len(raw)%2 != 0 || binary.LittleEndian.Uint16(raw) != 0xfeff {
		return nil
	}
	words := make([]uint16, (len(raw)-2)/2)
	if _, err := binary.Decode(raw[2:], binary.LittleEndian, words); err != nil {
		return nil
	}
	text := []byte(string(utf16.Decode(words)))
	if !bytes.Equal(EncodeTaskFile(text), raw) {
		return nil
	}
	return text
}
