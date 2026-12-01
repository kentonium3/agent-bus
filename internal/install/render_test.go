package install

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestRenderResumeViaHostShell(t *testing.T) {
	windows := runtime.GOOS == "windows"
	executable := filepath.Join(t.TempDir(), "installer space & ' quote")
	body := "#!/bin/sh\nprintf '%s' \"$1\"\n"
	if windows {
		executable += ".ps1"
		body = "[Console]::Write($args[0])\n"
	}
	if err := os.WriteFile(executable, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	working := t.TempDir()
	for _, limit := range []int{300, 301} {
		arg := "space ' & ; $()"
		initial := newResumeCommand(executable, []string{arg})
		padding := limit - utf8.RuneCountInString(initial.Command)
		if padding < 0 {
			t.Fatalf("test path too long for %d-character command", limit)
		}
		arg += strings.Repeat("x", padding)
		resume := newResumeCommand(executable, []string{arg})
		if got := utf8.RuneCountInString(resume.Command); got != limit {
			t.Fatalf("command length = %d, want %d", got, limit)
		}
		cmd := exec.CommandContext(t.Context(), "sh", "-c", resume.Command)
		if windows {
			cmd = exec.CommandContext(t.Context(), "powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", resume.Command)
		}
		cmd.Dir = working
		got, err := cmd.CombinedOutput()
		if err != nil || string(got) != arg {
			t.Fatalf("shell at %d = %q, %v, want %q", limit, got, err, arg)
		}

		refusal := incompleteUpdate(stageTestOperation(t), nil, resume)
		var data struct {
			Data     struct{ Resume resumeCommand }
			NextStep struct {
				Command *string `json:"command"`
			} `json:"next_step"`
		}
		if err := json.Unmarshal(contract.RefusalEnvelope("install.status", refusal), &data); err != nil {
			t.Fatal(err)
		}
		if exit := contract.ExitCode(refusal.Code); exit != 3 || data.Data.Resume.Command != resume.Command ||
			data.Data.Resume.Executable != resume.Executable {
			t.Fatalf("unexpected resume data at %d: %+v, exit %d", limit, data, exit)
		}
		if cmd := data.NextStep.Command; (limit == 300 && (cmd == nil || *cmd != resume.Command)) ||
			(limit == 301 && cmd != nil) {
			t.Fatalf("unexpected next_step.command at %d: %v", limit, cmd)
		}
	}
}

func TestPowerShellCallOperatorAndSingleQuotes(t *testing.T) {
	got := shellCommand("C:\\install root\\agent-bus.exe", []string{"it's literal", "$() & ;"}, true)
	if want := `& 'C:\install root\agent-bus.exe' 'it''s literal' '$() & ;'`; got != want {
		t.Fatalf("PowerShell command = %q, want %q", got, want)
	}
}
