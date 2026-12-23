package install

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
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
				workspace := []string{"--workspace", t.TempDir()}
				var expectedCommand string
				if name == "new" {
					args = append(args, workspace...)
				} else {
					// Later runs read the recorded workspace past the planted bearer store.
					data := launchData(t, append(args, workspace...)...)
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

// Risk: launch print binds the directory it runs from as the seat's workspace
// (#231 defect 5), or, without a record, silently picks another default.
func TestLaunchPrintNeverUsesCurrentDirectory(t *testing.T) {
	launchFixture(t)
	recorded := t.TempDir()
	wake := filepath.Join(tempInstallRoot(t), "wake.json")
	launchData(t, "--wake-config", wake, "--workspace", recorded)
	t.Chdir(t.TempDir())
	if got := launchData(t, "--wake-config", wake, "--resume")["workspace"]; got != platform.ToContractPath(recorded) {
		t.Fatalf("resume from an unrelated directory used workspace %v, want the recorded %q", got, recorded)
	}
	fresh := filepath.Join(tempInstallRoot(t), "fresh.json")
	exit, out, _ := launchCLI("--wake-config", fresh, "--json")
	var envelope struct {
		Code contract.Code
		Data any
	}
	maintenanceOK(t, json.Unmarshal(out, &envelope))
	if exit == 0 || envelope.Code != contract.CodeWorkspaceUnknown || envelope.Data != nil {
		t.Fatalf("no workspace source was not refused: exit %d: %s", exit, out)
	}
	requireMissing(t, fresh)
}

// Risk: the D101 source order is wrong for a resumed conversation (a bus seat
// workspace is ignored, a refused lookup reads as "no seat", the unverified
// warning is lost or follows the pasteable line, a stale record is replaced),
// or the lookup uses authority beyond the conversation's session bearer: after
// a refusal with a lost rotation pending, an unbound client replays session.join
// (with the base bearer) and promotes a credential (WP09 review r1).
// cl-launch-workspace-source covers the no-credential path through the binary.
func TestLaunchPrintWorkspaceSource(t *testing.T) {
	const session, conversationProject = "s-00000000000000000000000001", "project"
	for _, tc := range []struct {
		name      string
		reply     string // session.status: "seat", "no-seat" or "refused"
		noRecord  bool
		explicit  bool
		removeRec bool
		want      contract.Code
		wantSeat  bool
		warn      bool
	}{
		{name: "bus-seat-workspace-wins", reply: "seat", want: contract.CodeUnchanged, wantSeat: true},
		{name: "confirmed-no-seat-uses-record", reply: "no-seat", want: contract.CodeUnchanged},
		{name: "refused-uses-record-unverified-without-replay", reply: "refused", want: contract.CodeUnchanged, warn: true},
		{name: "refused-without-record-refuses", reply: "refused", noRecord: true, want: contract.CodeWorkspaceUnknown},
		{name: "removed-record-refuses", reply: "no-seat", removeRec: true, want: contract.CodeWorkspaceMissing},
		{name: "explicit-file-refuses", explicit: true, want: contract.CodeWorkspaceMissing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			launchFixture(t)
			local, err := cli.DefaultLocal()
			maintenanceOK(t, err)
			cfg, err := local.ReadConfig()
			maintenanceOK(t, err)
			seatDir := t.TempDir()
			var mu sync.Mutex
			var seen []string // "<path> <bearer>"
			var ref string
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				seen = append(seen, r.URL.Path+" "+bearer)
				scope := &contract.Scope{Origin: cfg.Origin, Project: conversationProject, Session: session}
				switch {
				case r.URL.Path == "/v1/session/join" && len(seen) == 1:
					// Lose the reply so a rotation stays pending in the bearer store.
					if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
						conn.Close()
					}
				case r.URL.Path == "/v1/session/status" && tc.reply == "refused":
					w.WriteHeader(http.StatusUnauthorized)
					w.Write(contract.RefusalEnvelope("session.status", contract.Refuse(contract.CodeUnauthenticated)))
				case r.URL.Path == "/v1/session/status":
					var seat any
					if tc.reply == "seat" {
						seat = "desk"
					}
					w.Write(contract.Envelope("session.status", contract.Result{Code: contract.CodeOK, Scope: scope, Data: map[string]any{
						"sessions": []map[string]any{{"id": session, "agent": "a-00000000000000000000000001", "conversation_ref": ref,
							"project": conversationProject, "role": "worker", "state": "idle", "presence": "idle", "lease_deadline": "2000-01-01T00:00:00.000Z",
							"retire_deadline": nil, "incarnation": 1, "seat": seat, "last_notified_at": nil}}}}))
				case r.URL.Path == "/v1/seat/status":
					w.Write(contract.Envelope("seat.status", contract.Result{Code: contract.CodeOK, Scope: scope, Data: map[string]any{
						"seat": map[string]any{"id": "desk", "state": "vacant", "hold_epoch": 0, "workspace": seatDir}}})) // native, as seat.configure stored it
				default:
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			ca, cert, key, err := certificates(cfg.Hat, cfg.Origin)
			maintenanceOK(t, err)
			pair, err := tls.X509KeyPair(cert, key)
			maintenanceOK(t, err)
			server.TLS = &tls.Config{Certificates: []tls.Certificate{pair}}
			server.Config.ErrorLog = log.New(io.Discard, "", 0)
			server.StartTLS()
			t.Cleanup(server.Close)
			maintenanceOK(t, os.WriteFile(cfg.TrustRootFile, ca, 0600))
			address := server.Listener.Addr().String()
			cfg.Connect, cfg.ResponseTimeoutSeconds = &address, 2
			maintenanceOK(t, local.WriteConfig(cfg, nil))

			record := filepath.Join(t.TempDir(), "record")
			maintenanceOK(t, os.Mkdir(record, 0700))
			wake := filepath.Join(tempInstallRoot(t), "wake.json")
			if tc.noRecord {
				publication, err := prepareWake(wake)
				maintenanceOK(t, err)
				maintenanceOK(t, publication.publish(wake))
				mu.Lock()
				ref = publication.ref
				mu.Unlock()
			} else {
				conversation := launchData(t, "--wake-config", wake, "--workspace", record)["conversation_ref"].(string)
				mu.Lock()
				ref = conversation
				mu.Unlock()
			}
			mu.Lock()
			conversation := ref
			mu.Unlock()
			sum := sha256.Sum256(ca)
			store, err := json.Marshal(map[string]any{"schema_version": 1, "origin": cfg.Origin, "hat": cfg.Hat, "trust_root_sha256": hex.EncodeToString(sum[:]),
				"operator": nil, "base": map[string]string{"id": "c-00000000000000000000000001", "agent": "a-00000000000000000000000001", "bearer": "example-base"},
				"sessions": []map[string]string{{"conversation_ref": conversation, "session": session, "project": conversationProject, "role": "worker", "bearer": "example-session"}},
				"pending":  []any{}})
			maintenanceOK(t, err)
			maintenanceOK(t, platform.WriteAtomic(filepath.Join(filepath.Dir(local.ConfigFile()), "bearers.json"), store, 0600))
			if reply, err := cli.NewClient(local, nil).Join(t.Context(), conversation, nil); err != nil || reply.Code != contract.CodeOutcomeUnknown {
				t.Fatalf("lost rotation fixture: %s, %v", reply.Code, err)
			}
			storeBefore, err := os.ReadFile(filepath.Join(filepath.Dir(local.ConfigFile()), "bearers.json"))
			maintenanceOK(t, err)
			mu.Lock()
			seen = nil
			mu.Unlock()
			if tc.removeRec {
				maintenanceOK(t, os.Remove(record))
			}
			args := []string{"--wake-config", wake, "--resume"}
			if tc.explicit {
				notDir := filepath.Join(t.TempDir(), "file")
				writeTestFile(t, notDir, "x", 0600)
				args = append(args, "--workspace", notDir)
			}
			wakeBefore, _ := os.ReadFile(wake)
			checkRequests := func() {
				t.Helper()
				mu.Lock()
				defer mu.Unlock()
				want := []string{}
				switch tc.reply {
				case "seat":
					want = []string{"/v1/session/status example-session", "/v1/seat/status example-session"}
				case "no-seat", "refused":
					want = []string{"/v1/session/status example-session"}
				}
				if tc.explicit { // An explicit path is checked against the seat too (#238).
					want = []string{"/v1/session/status example-session"}
				}
				if !slices.Equal(seen, want) {
					t.Errorf("bus requests %q, want %q", seen, want)
				}
				if storeAfter, _ := os.ReadFile(filepath.Join(filepath.Dir(local.ConfigFile()), "bearers.json")); !bytes.Equal(storeBefore, storeAfter) {
					t.Error("launch print changed the bearer store")
				}
			}
			if tc.want != contract.CodeUnchanged {
				exit, out, _ := launchCLI(append(args, "--json")...)
				var envelope struct {
					Code contract.Code
					Data map[string]string
				}
				maintenanceOK(t, json.Unmarshal(out, &envelope))
				if exit == 0 || envelope.Code != tc.want || tc.want == contract.CodeWorkspaceMissing && envelope.Data["path"] == "" {
					t.Fatalf("got exit %d: %s", exit, out)
				}
				if after, _ := os.ReadFile(wake); !bytes.Equal(wakeBefore, after) {
					t.Fatal("a refusal changed the wake file")
				}
				checkRequests()
				return
			}
			// One writer for both streams proves the warning precedes the line.
			var combined bytes.Buffer
			exit := cli.MainWithHandlers(append([]string{"launch", "print"}, args...), nil, &combined, &combined, Handlers())
			want := record
			if tc.wantSeat {
				want = seatDir
			}
			lines := strings.Split(strings.TrimSuffix(combined.String(), "\n"), "\n")
			warned := len(lines) == 2 && strings.HasPrefix(lines[0], "agent-bus: workspace_unverified: ")
			if exit != 0 || !strings.Contains(lines[len(lines)-1], strings.TrimPrefix(cli.ShellCommand(want, nil, runtime.GOOS == "windows"), "& ")) ||
				warned != tc.warn || !tc.warn && len(lines) != 1 {
				t.Fatalf("exit %d, output %q, want workspace %q, warning %t", exit, combined.String(), want, tc.warn)
			}
			checkRequests()
		})
	}
}

// Risk: an expired or missing session, or any refusal, is read as "no seat"
// (plan AD-8 fold), which would let a recorded value pass unverified silently.
func TestSessionSeatOnlyOkReplyIsAnAnswer(t *testing.T) {
	ok := func(data string) cli.Reply { return cli.Reply{Code: contract.CodeOK, Data: json.RawMessage(data)} }
	for _, tc := range []struct {
		name  string
		reply cli.Reply
		err   error
		seat  string
		known bool
	}{
		{"seat", ok(`{"sessions":[{"id":"s1","seat":"desk"}]}`), nil, "desk", true},
		{"no-seat", ok(`{"sessions":[{"id":"s1","seat":null}]}`), nil, "", true},
		{"session-expired", cli.Reply{Code: contract.CodeSessionExpired}, nil, "", false},
		{"unauthenticated", cli.Reply{Code: contract.CodeUnauthenticated}, nil, "", false},
		{"unreachable", cli.Reply{}, contract.Refuse(contract.CodeBusUnreachable), "", false},
		{"session-not-listed", ok(`{"sessions":[{"id":"other","seat":null}]}`), nil, "", false},
	} {
		if seat, known := sessionSeat(tc.reply, tc.err, "s1"); seat != tc.seat || known != tc.known {
			t.Errorf("%s: got (%q, %t), want (%q, %t)", tc.name, seat, known, tc.seat, tc.known)
		}
	}
}

// Risk: a shipped skill variant tells an assignee to send progress without
// --relates-to, so the progress never restarts the inactivity timer and the
// lead is alerted about live work (K-10, FR-009).
func TestSkillProgressOnAssignedWorkRelatesToRequest(t *testing.T) {
	related := 0
	for _, name := range []string{"shared.md", "claude.md", "codex.md"} {
		raw, err := os.ReadFile(filepath.Join("skills", "agent-bus", name))
		maintenanceOK(t, err)
		doc := string(raw)
		if strings.Contains(doc, "request ID in the body") {
			t.Errorf("%s still puts the request ID only in the body", name)
		}
		for _, line := range strings.Split(doc, "\n") {
			if strings.Contains(line, "--kind progress") && !strings.Contains(line, "--program") {
				// Commitment progress (agent-bus#114 part 1) relates to <CM> instead, also with no --to.
				if !strings.Contains(line, "--relates-to <REQ>") && !strings.Contains(line, "--relates-to <CM>") || strings.Contains(line, "--to ") {
					t.Errorf("%s: progress example without --relates-to <REQ> or <CM> alone: %q", name, line)
				}
				related++
			}
		}
	}
	if related == 0 {
		t.Fatal("no progress example found; the check is vacuous")
	}
}

// Risk: recording a workspace in an existing wake file (one install configure
// wrote) reports "ok", which the result table reserves for a new reference or a
// replaced command; an existing file is "unchanged" (WP09 review r1).
func TestLaunchPrintRecordingWorkspaceKeepsUnchanged(t *testing.T) {
	launchFixture(t)
	wake := filepath.Join(tempInstallRoot(t), "wake.json")
	publication, err := prepareWake(wake)
	maintenanceOK(t, err)
	maintenanceOK(t, publication.publish(wake))
	workspace := t.TempDir()
	exit, out, _ := launchCLI("--wake-config", wake, "--resume", "--workspace", workspace, "--json")
	var envelope struct{ Code contract.Code }
	maintenanceOK(t, json.Unmarshal(out, &envelope))
	raw, err := platform.ReadOwnerFile(wake)
	maintenanceOK(t, err)
	var cfg wakeConfig
	maintenanceOK(t, json.Unmarshal(raw, &cfg))
	if exit != 0 || envelope.Code != contract.CodeUnchanged || cfg.Workspace != workspace {
		t.Fatalf("exit %d, recorded %q: %s", exit, cfg.Workspace, out)
	}
}

// TestLaunchPrintRelativeRecordRefuses pins FR-007's "never the current
// directory": a recorded workspace that is not absolute under this OS (C:/work
// on Unix) is refused even when a same-named directory exists under the cwd.
func TestLaunchPrintRelativeRecordRefuses(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("C:/work is absolute on Windows")
	}
	launchFixture(t)
	local, err := cli.DefaultLocal()
	maintenanceOK(t, err)
	cwd := t.TempDir()
	maintenanceOK(t, os.MkdirAll(filepath.Join(cwd, "C:", "work"), 0o700))
	t.Chdir(cwd)
	p := wakePublication{ref: "00000000-0000-4000-8000-000000000999", cfg: wakeConfig{Workspace: "C:/work"}}
	_, _, err = chooseWorkspace(context.Background(), local, p, "")
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeWorkspaceMissing {
		t.Fatalf("recorded relative workspace: got %v, want %s", err, contract.CodeWorkspaceMissing)
	}
}

// Risk: an explicit --workspace launches a seated conversation outside the
// seat's recorded workspace (#238, FR-011), or the check refuses the seat's own
// path when it is spelled through a link (the positive control).
func TestLaunchPrintSeatWorkspaceMismatch(t *testing.T) {
	seat, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	other := t.TempDir()
	asked := 0
	lookupSeatWorkspace = func(context.Context, *cli.Local, string) (string, bool) { asked++; return seat, true }
	t.Cleanup(func() { lookupSeatWorkspace = busSeatWorkspace })
	joined := wakePublication{ref: "00000000-0000-4000-8000-000000000999"}

	_, _, err = chooseWorkspace(t.Context(), nil, joined, other)
	var refusal *contract.Refusal
	want := map[string]string{"path": platform.ToContractPath(other), "seat_workspace": platform.ToContractPath(seat)}
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeWorkspaceMismatch || !reflect.DeepEqual(refusal.Data, want) {
		t.Fatalf("a different explicit workspace: got %v (%v), want workspace_mismatch %v", err, refusal, want)
	}
	link := filepath.Join(t.TempDir(), "link")
	spellings := []string{seat, seat + string(filepath.Separator)}
	if os.Symlink(seat, link) == nil {
		spellings = append(spellings, link)
	}
	for _, same := range spellings {
		if got, warnings, err := chooseWorkspace(t.Context(), nil, joined, same); err != nil || got != same || len(warnings) != 0 {
			t.Errorf("the seat's own workspace %q: got %q, %v, %v", same, got, warnings, err)
		}
	}
	asked = 0
	if got, _, err := chooseWorkspace(t.Context(), nil, wakePublication{fresh: true}, other); err != nil || got != other || asked != 0 {
		t.Errorf("a new conversation has no seat to ask: got %q, %v after %d lookups", got, err, asked)
	}
}

// Risk: on Windows a seat's native workspace (C:\\work) fails the legacy
// contract-path decoding, the lookup reads as unknown, and launch print
// accepts a different explicit workspace.
func TestSeatWorkspaceNativeWindowsPath(t *testing.T) {
	for _, native := range []string{`C:\work\desk`, `c:/work/desk`, `\\host\share\desk`} { // as an added seat stores it
		if got, ok := seatWorkspacePath(native, true); got != native || !ok {
			t.Errorf("%q on Windows: %q, %t; want it unchanged", native, got, ok)
		}
	}
	// The product passes windows=false only off Windows, where a contract path decodes.
	if runtime.GOOS != "windows" {
		if got, ok := seatWorkspacePath("/work/desk", false); got != "/work/desk" || !ok {
			t.Errorf("POSIX path: %q, %t", got, ok)
		}
	}
}
