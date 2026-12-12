package install

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// The copied test executable exercises native argument passing, including on Windows.
func init() {
	if path := os.Getenv("AB_LAUNCH_PRINT_RECORD"); path != "" {
		if len(os.Args) == 2 && os.Args[1] == "--version" {
			fmt.Println("99.0.0 (Claude Code)")
			os.Exit(0)
		}
		cwd, _ := os.Getwd()
		raw, _ := json.Marshal(struct {
			Args      []string
			Directory string
		}{os.Args[1:], cwd})
		if os.WriteFile(path, raw, 0600) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
}

func launchFixture(t *testing.T) (program, record string) {
	t.Helper()
	opts, _ := installOptions(t)
	binary, err := os.Executable()
	maintenanceOK(t, err)
	raw, err := os.ReadFile(binary)
	maintenanceOK(t, err)
	program = filepath.Join(t.TempDir(), "provider's ’ binary")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	maintenanceOK(t, os.WriteFile(program, raw, 0700))
	record = filepath.Join(t.TempDir(), "argv.json")
	t.Setenv("AB_LAUNCH_PRINT_RECORD", record)
	opts["provider-program"] = program
	runConfigure(t, opts, contract.CodeOK)
	return program, record
}

func launchCLI(args ...string) (int, []byte, []byte) {
	var out, stderr bytes.Buffer
	exit := cli.MainWithHandlers(append([]string{"launch", "print"}, args...), nil, &out, &stderr, Handlers())
	return exit, out.Bytes(), stderr.Bytes()
}

func launchData(t *testing.T, args ...string) map[string]any {
	t.Helper()
	exit, out, stderr := launchCLI(append(args, "--json")...)
	if exit != 0 || len(stderr) != 0 {
		t.Fatalf("launch print: exit %d: %s %s", exit, out, stderr)
	}
	var envelope struct{ Data map[string]any }
	maintenanceOK(t, json.Unmarshal(out, &envelope))
	return envelope.Data
}

func TestLaunchPrintViaHostShell(t *testing.T) {
	program, record := launchFixture(t)
	wantWindows := "if (Set-Location -LiteralPath 'workspace' -PassThru -ErrorAction SilentlyContinue) { & 'provider' } else { Write-Error 'Cannot enter workspace: workspace' }"
	if got := launchShellCommand("workspace", "provider", nil, true); got != wantWindows {
		t.Errorf("Windows failure diagnostic: %q", got)
	}
	for _, name := range []string{"new-reference", "resume-selector", "existing-new-selector", "workspace-literal", "wake-space", "wake-injection-canary", "relative-provider", "removed-workspace", "replacement-command-is-published"} {
		t.Run(name, func(t *testing.T) {
			workspace := filepath.Join(t.TempDir(), "workspace")
			if name == "workspace-literal" {
				workspace += " $ ' ’ space"
			}
			maintenanceOK(t, os.Mkdir(workspace, 0700))
			wake := filepath.Join(tempInstallRoot(t), "wake.json")
			if name == "wake-space" {
				wake = filepath.Join(filepath.Dir(wake), "wake space.json")
			}
			canary := filepath.Join(workspace, "CANARY")
			injection := "wake$`'; touch CANARY; 'file.json"
			if runtime.GOOS == "windows" {
				injection = "wake$`'; New-Item CANARY; 'file.json"
			}
			if name == "wake-injection-canary" {
				wake = filepath.Join(filepath.Dir(wake), injection)
			}
			if name == "relative-provider" {
				// Guard resolution against the process cwd before the shell enters the workspace.
				// Keep cwd and provider on the same volume (Windows CI checks out on D:
				// while its provider fixture lives in C: temp).
				t.Chdir(t.TempDir())
				cwd, err := os.Getwd()
				maintenanceOK(t, err)
				relative, err := filepath.Rel(cwd, program)
				maintenanceOK(t, err)
				local, err := cli.DefaultLocal()
				maintenanceOK(t, err)
				cfg, err := local.ReadConfig()
				maintenanceOK(t, err)
				cfg.ProviderProgram = relative
				maintenanceOK(t, local.WriteConfig(cfg, []byte("example trust root")))
				defer func() {
					cfg.ProviderProgram = program
					maintenanceOK(t, local.WriteConfig(cfg, []byte("example trust root")))
				}()
			}
			args := []string{"--wake-config", wake, "--workspace", workspace}
			selector := "--session-id"
			if name == "resume-selector" || name == "existing-new-selector" {
				first := launchData(t, args...)
				if name == "resume-selector" {
					args = append(args, "--resume")
					selector = "--resume"
				}
				second := launchData(t, args...)
				if first["conversation_ref"] != second["conversation_ref"] {
					t.Fatal("existing reference changed")
				}
			}
			if name == "replacement-command-is-published" {
				first := launchData(t, args...)
				raw, err := platform.ReadOwnerFile(wake)
				maintenanceOK(t, err)
				var cfg wakeConfig
				maintenanceOK(t, json.Unmarshal(raw, &cfg))
				cfg.Servers.AgentBus.Command = filepath.Join(filepath.Dir(wake), "other-bus")
				raw, err = json.Marshal(cfg)
				maintenanceOK(t, err)
				maintenanceOK(t, platform.WriteAtomic(wake, raw, 0600))
				exit, out, _ := launchCLI(append(args, "--json")...)
				var reply struct{ Code contract.Code }
				maintenanceOK(t, json.Unmarshal(out, &reply))
				if exit != 0 || reply.Code != contract.CodeOK {
					t.Fatal("replacement was not reported as changed")
				}
				raw, err = platform.ReadOwnerFile(wake)
				maintenanceOK(t, err)
				maintenanceOK(t, json.Unmarshal(raw, &cfg))
				executable, err := os.Executable()
				maintenanceOK(t, err)
				if cfg.Servers.AgentBus.Command != executable || cfg.Servers.AgentBus.Args[2] != first["conversation_ref"] {
					t.Fatal("replacement lost the executable or conversation reference")
				}
				maintenanceOK(t, platform.CheckOwnerOnly(wake))
			}
			data := launchData(t, args...)
			command := data["command"].(string)
			if data["executable"] != platform.ToContractPath(program) {
				t.Fatal("provider was not resolved absolute")
			}
			maintenanceOK(t, os.RemoveAll(record))
			if name == "removed-workspace" {
				maintenanceOK(t, os.Remove(workspace))
			}
			shell, shellArgs := "sh", []string{"-c", command}
			if runtime.GOOS == "windows" {
				shell, shellArgs = "powershell", []string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", command}
			}
			out, err := exec.CommandContext(t.Context(), shell, shellArgs...).CombinedOutput()
			if name == "removed-workspace" {
				requireMissing(t, record)
				if err == nil || !bytes.Contains(out, []byte(workspace)) {
					t.Fatal("failed workspace change did not report the workspace")
				}
				return
			}
			if err != nil {
				t.Fatalf("printed command failed: %v: %s", err, out)
			}
			raw, err := os.ReadFile(record)
			maintenanceOK(t, err)
			var got struct {
				Args      []string
				Directory string
			}
			maintenanceOK(t, json.Unmarshal(raw, &got))
			want := []string{selector, data["conversation_ref"].(string), "--strict-mcp-config", "--mcp-config", wake, "--dangerously-load-development-channels", "server:agent-bus"}
			physicalWorkspace, err := filepath.EvalSymlinks(workspace)
			maintenanceOK(t, err)
			// os.Getwd may preserve the shell's logical PWD (macOS /var aliases
			// /private/var). Resolve both sides so a wrong directory still fails.
			physicalDirectory, err := filepath.EvalSymlinks(got.Directory)
			maintenanceOK(t, err)
			if !reflect.DeepEqual(got.Args, want) || physicalDirectory != physicalWorkspace {
				t.Fatalf("provider args %v in resolved directory %q, want %v in %q", got.Args, physicalDirectory, want, physicalWorkspace)
			}
			requireMissing(t, canary)
		})
	}
	// Reject line separators before any shell command or wake file can be produced.
	for _, separator := range []string{"\r", "\n", "\u2028", "\u2029"} {
		t.Run(fmt.Sprintf("workspace-line-break-%U", []rune(separator)[0]), func(t *testing.T) {
			wake := filepath.Join(tempInstallRoot(t), "wake.json")
			_, out, _ := launchCLI("--wake-config", wake, "--workspace", t.TempDir()+separator, "--json")
			var envelope struct {
				Code string
				Data any
			}
			maintenanceOK(t, json.Unmarshal(out, &envelope))
			if envelope.Code != "usage_invalid" || envelope.Data != nil {
				t.Fatalf("line break accepted: %s", out)
			}
			requireMissing(t, wake)
		})
	}
}

func TestLaunchPrintOutputHasNoSecrets(t *testing.T) {
	launchFixture(t)
	local, err := cli.DefaultLocal()
	maintenanceOK(t, err)
	secrets := []string{"planted-bearer-unique-marker", "planted-registration-unique-marker", "planted-proof-unique-marker"}
	dir := filepath.Dir(local.ConfigFile())
	for i, name := range []string{"bearers.json", "registration-secret", "launch-proof"} {
		writeTestFile(t, filepath.Join(dir, name), secrets[i], 0600)
	}
	containsSecret := func(raw []byte) bool {
		for _, secret := range secrets {
			if bytes.Contains(raw, []byte(secret)) {
				return true
			}
		}
		return false
	}
	positive, err := os.ReadFile(filepath.Join(dir, "bearers.json"))
	maintenanceOK(t, err)
	if !containsSecret(positive) {
		t.Fatal("secret scanner positive control failed")
	}
	for _, name := range []string{"new", "resume", "unsafe-refusal"} {
		for _, asJSON := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-json-%t-secret-leak", name, asJSON), func(t *testing.T) {
				wake := filepath.Join(tempInstallRoot(t), "wake.json")
				args := []string{"--wake-config", wake}
				var expectedCommand string
				if name != "new" {
					data := launchData(t, args...)
					expectedCommand = data["command"].(string)
				}
				if name == "resume" {
					args = append(args, "--resume")
				}
				if name == "unsafe-refusal" {
					if runtime.GOOS == "windows" {
						maintenanceOK(t, os.Remove(wake))
						maintenanceOK(t, os.Mkdir(wake, 0700))
					} else {
						maintenanceOK(t, os.Chmod(wake, 0644))
					}
				}
				if asJSON {
					args = append(args, "--json")
				}
				exit, out, stderr := launchCLI(args...)
				if name != "unsafe-refusal" && exit != 0 {
					t.Fatalf("launch failed: exit %d: %s %s", exit, out, stderr)
				}
				raw, err := os.ReadFile(wake)
				if name != "unsafe-refusal" {
					maintenanceOK(t, err)
				}
				if containsSecret(out) || containsSecret(stderr) || containsSecret(raw) {
					t.Fatal("planted secret leaked")
				}
				if name == "unsafe-refusal" {
					if exit == 0 {
						t.Fatal("unsafe fixture accepted")
					}
				}
				if asJSON {
					dec := json.NewDecoder(bytes.NewReader(out))
					var value any
					maintenanceOK(t, dec.Decode(&value))
					if err := dec.Decode(&value); err != io.EOF {
						t.Fatal("stdout is not exactly one JSON document")
					}
				} else if name != "unsafe-refusal" {
					// Text output is pasteable as-is, without a status or data preamble.
					if name == "new" {
						expectedCommand = launchData(t, args...)["command"].(string)
					}
					if name == "resume" {
						expectedCommand = strings.Replace(expectedCommand, "'--session-id'", "'--resume'", 1)
					}
					if expectedCommand != "" && string(out) != expectedCommand+"\n" {
						t.Fatal("text output contains more than the command")
					}
					if bytes.Count(out, []byte{'\n'}) != 1 {
						t.Fatal("text output is not one line")
					}
				}
			})
		}
	}
}
