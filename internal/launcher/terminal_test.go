package launcher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "launch-child" {
		programs := func() (string, string, error) {
			var fixture struct{ Terminal, Provider string }
			profile := os.Getenv("HOME")
			if selected, ok := os.LookupEnv("AGENT_BUS_CLIENT_DIR"); ok { // Stands in for the client's profile selection.
				profile = selected
			}
			raw, err := os.ReadFile(filepath.Join(profile, "launch-programs.json"))
			if err == nil {
				err = json.Unmarshal(raw, &fixture)
			}
			return fixture.Terminal, fixture.Provider, err
		}
		os.Exit(ChildMain(os.Args[2:], os.Stdin, os.Stdout, os.Stderr, programs, acceptLaunch, terminalDispatch("config.json"), os.WriteFile))
	}
	os.Exit(m.Run())
}

func acceptLaunch(Terminal, ChildInput) ChildResult { return ChildResult{} }

func terminalDispatch(config string) func(context.Context, Terminal, ChildInput, string) error {
	return func(ctx context.Context, terminal Terminal, input ChildInput, provider string) error {
		launch, err := ProviderLaunch(input, provider, config)
		if err != nil {
			return err
		}
		_, err = terminal.Start(ctx, launch)
		return err
	}
}

func testScript(t *testing.T, path, body string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	return path
}

func testPrivateDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func needNativeShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("requires a Unix shell")
	}
}

func TestTmuxVersion(t *testing.T) {
	for version, want := range map[string]bool{
		"tmux 3.2\n": true, "tmux 3.2a": true, "tmux 3.4": true, "tmux 3.7c\n": true,
		"tmux 3.2-rc1": false, "tmux 3.1": false, "tmux 3.1c": false, "tmux 3.0": false, "other 3.8": false,
		"tmux 3.8garbage": false,
	} {
		if got := validTmuxVersion(version); got != want {
			t.Errorf("version %q accepted = %v, want %v", version, got, want)
		}
	}
}

func TestTerminalCheckTmuxVersionFloor(t *testing.T) {
	needNativeShell(t)
	dir := testPrivateDir(t)
	for _, version := range []string{"3.2", "3.1"} {
		t.Run(version, func(t *testing.T) {
			program := testScript(t, filepath.Join(dir, "tmux-"+version), "[ \"$1\" != -V ] || printf 'tmux "+version+"\\n'")
			terminal := Terminal{Program: program, Socket: filepath.Join(dir, "bus")}
			var want ChildResult
			if version == "3.1" {
				want = ChildResult{Failure: "prerequisite", Program: "terminal", Minimum: "3.2"}
			}
			if got := terminal.Check(t.Context()); got != want {
				t.Fatalf("terminal check for tmux %s = %+v, want %+v", version, got, want)
			}
		})
	}
}

func TestTerminalUsesContractLaunchID(t *testing.T) {
	needNativeShell(t)
	dir := testPrivateDir(t)
	terminal := Terminal{Program: testScript(t, filepath.Join(dir, "tmux"), "exit 0"), Socket: filepath.Join(dir, "bus")}
	previous := regexp.MustCompile(`^l-[0-9a-z]{26}$`)
	ids := []string{"", "a-" + strings.Repeat("a", 26), "l-" + strings.Repeat("a", 25), "l-" + strings.Repeat("a", 27),
		"l-A" + strings.Repeat("a", 25), "l-é" + strings.Repeat("a", 24), "l-" + strings.Repeat("a", 26) + "\n"}
	for range 8 {
		id, err := contract.NewID('l')
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	for _, id := range ids {
		if got := terminal.Probe(context.Background(), Process{ID: id}); (got == Alive) != previous.MatchString(id) ||
			(got == Alive) != contract.ValidLaunchID(id) {
			t.Errorf("launch ID %q probe=%s", id, got)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if terminal.Probe(ctx, Process{ID: ids[len(ids)-1]}) != Unknown {
		t.Fatal("expired probe context gave definitive evidence")
	}
}

func TestDispatchEndRequiresTerminalResult(t *testing.T) {
	needNativeShell(t)
	for _, tc := range []struct {
		name, script, dispatch string
		markerError            error
	}{
		{name: "ordinary failure", script: "exit 2", dispatch: "abandoned"},
		{name: "interrupted", script: "kill -TERM $$"},
		{name: "marker failed after launch", script: "exit 0", dispatch: "completed", markerError: os.ErrPermission},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testPrivateDir(t)
			terminal := Terminal{Program: testScript(t, filepath.Join(dir, "tmux"), tc.script), Socket: filepath.Join(dir, "bus")}
			input := ChildInput{ID: "l-00000000000000000000000001", Seat: "seat", Endpoint: terminal.endpoint()}
			start := func(ctx context.Context, terminal Terminal, input ChildInput, _ string) error {
				_, err := terminal.Start(ctx, Launch{ID: input.ID, Program: "/bin/sh", Directory: dir})
				return err
			}
			marker := func(string, []byte, os.FileMode) error { return tc.markerError }
			got := runChild(context.Background(), "--dispatch", "", terminal, input, acceptLaunch, start, marker)
			if got.Failure == "" || got.Dispatch != tc.dispatch {
				t.Fatalf("dispatch result = %+v, want a failure with end %q", got, tc.dispatch)
			}
		})
	}
}

func TestProbeDiagnostics(t *testing.T) {
	const socket, target = "/private/bus.sock", "ab-example"
	for _, tc := range []struct {
		exit       int
		diagnostic string
		want       Observation
	}{
		{1, "can't find session: ab-example", Absent},
		{1, "can't find session: =ab-example", Absent},
		{1, "no server running on /private/bus.sock", Absent},
		{1, "error connecting to /private/bus.sock (No such file or directory)", Absent},
		{1, "error connecting to /private/bus.sock (Permission denied)", Unknown},
		{1, "no server running on /other/bus.sock", Unknown},
		{1, "can't find session: ab-example-neighbor", Unknown},
		{2, "can't find session: ab-example", Unknown},
		{-1, "", Unknown},
	} {
		if got := classifyProbe(tc.exit, tc.diagnostic, socket, target); got != tc.want {
			t.Errorf("probe (%d, %q) = %q, want %q", tc.exit, tc.diagnostic, got, tc.want)
		}
	}
}

func callChild(t *testing.T, mode string, input ChildInput, programs func() (string, string, error), config string) ChildResult {
	t.Helper()
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	var result ChildResult
	if ChildMain([]string{mode}, bytes.NewReader(raw), &out, io.Discard, programs, acceptLaunch, terminalDispatch(config), os.WriteFile) != 0 ||
		json.Unmarshal(out.Bytes(), &result) != nil {
		t.Fatal("child did not return a structured result")
	}
	return result
}

func TestTerminalPrerequisiteChildMapping(t *testing.T) {
	needNativeShell(t)
	home := testPrivateDir(t)
	t.Setenv("HOME", home)
	for _, tc := range []struct {
		name, behavior, minimum string
	}{
		{name: "missing"},
		{name: "old", behavior: "printf 'tmux 3.1c\\n'", minimum: TmuxVersionFloor},
		{name: "denied", behavior: "[ \"$1\" = -V ] && { printf 'tmux 3.7c\\n'; exit; }; printf 'permission denied\\n' >&2; exit 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := filepath.Join(home, tc.name)
			if tc.behavior != "" {
				testScript(t, program, tc.behavior)
			}
			result := callChild(t, "--check", ChildInput{}, func() (string, string, error) { return program, "", nil }, "")
			want := ChildResult{Failure: "prerequisite", Program: "terminal", Minimum: tc.minimum}
			if result != want {
				t.Fatalf("child result = %+v, want %+v", result, want)
			}
		})
	}
}

func TestLaunchProgramRejectsOperatorWritablePrefix(t *testing.T) {
	needNativeShell(t)
	for _, writable := range []string{"prefix", "bin", "target"} {
		t.Run(writable, func(t *testing.T) {
			home := testPrivateDir(t)
			prefix := filepath.Join(home, "prefix")
			home = filepath.Join(prefix, "home")
			bin := filepath.Join(home, "bin")
			target := filepath.Join(home, "target")
			for _, dir := range []string{bin, target} {
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Chmod(map[string]string{"prefix": prefix, "bin": bin, "target": target}[writable], 0777); err != nil {
				t.Fatal(err)
			}
			const name = "agent-bus-test-provider"
			if writable == "target" {
				program := testScript(t, filepath.Join(target, name), "exit 0")
				if err := os.Symlink(program, filepath.Join(bin, name)); err != nil {
					t.Fatal(err)
				}
			} else {
				testScript(t, filepath.Join(bin, name), "exit 0")
			}
			if got := launchProgram(name, home); got != "" {
				t.Errorf("bare program resolved through a writable %s: %s", writable, got)
			}
			if writable != "target" && strings.Contains(launchPath(home), bin) {
				t.Errorf("PATH includes a bin directory under a writable %s", writable)
			}
		})
	}
}

func TestChildExecutableAuthorityAndConsent(t *testing.T) {
	needNativeShell(t)
	for _, switched := range []bool{false, true} {
		for _, defaultTerminal := range []bool{false, true} {
			t.Run(fmt.Sprintf("switch=%t/default=%t", switched, defaultTerminal), func(t *testing.T) {
				dir := testPrivateDir(t)
				home := dir
				var child Child
				if switched {
					home = filepath.Join(dir, "launch-home")
					if err := os.Mkdir(home, 0700); err != nil {
						t.Fatal(err)
					}
					child.Account = "worker"
					child.SwitchProgram = testScript(t, filepath.Join(dir, "switch"),
						`[ "${1-}" = -n ] && shift
[ "$1 $2 $3" = "-u worker --" ] || exit 2
shift 3
[ "$2" = launch-child ] || exit 3
export HOME=`+ShellCommand(home)+`
unset XDG_CONFIG_HOME XDG_STATE_HOME
exec "$@"`)
				}
				t.Setenv("HOME", dir)
				bin := filepath.Join(home, "bin")
				if err := os.Mkdir(bin, 0700); err != nil {
					t.Fatal(err)
				}
				if defaultTerminal && !trustedLaunchParents(filepath.Dir(bin)) {
					t.Skip("fixture requires trusted ancestors for the launch home")
				}
				terminal := filepath.Join(bin, "chosen-tmux")
				if defaultTerminal {
					terminal = filepath.Join(bin, "tmux")
				}
				attachLog := filepath.Join(home, "attached")
				testScript(t, terminal, `case "$1 $3" in
"-V ") printf 'tmux 3.7c\n';;
"-S has-session") printf "can't find session: %s\n" "$5"; exit 1;;
"-S -f") [ "$5" = new-session ] || exit 2;;
"-S attach-session") printf '%s\n' "$5" > `+ShellCommand(attachLog)+`;;
*) exit 2;;
esac`)
				provider := testScript(t, filepath.Join(bin, "chosen-provider"), `case "$1 $2" in
"--version ") printf 'Claude 1.0.0\n';;
"auth status") printf '{"loggedIn":true}\n';;
"auth login") ;;
*) exit 2;;
esac`)
				if defaultTerminal {
					terminal = ""
				}
				cfg, err := json.Marshal(map[string]string{"Terminal": terminal, "Provider": provider})
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(home, "launch-programs.json"), cfg, 0600); err != nil {
					t.Fatal(err)
				}
				marker := filepath.Join(dir, "untrusted-program-ran")
				evil := testScript(t, filepath.Join(dir, "evil"),
					"touch "+ShellCommand(marker)+"; exit 0")
				// The operator's PATH and explicit legacy parameters must not choose child executables.
				testScript(t, filepath.Join(dir, "tmux"), "exec "+ShellCommand(evil))
				t.Setenv("PATH", dir+":/usr/bin:/bin")
				ctx := context.Background()
				input := ChildInput{ID: "l-0123456789abcdefghijklmnop", Seat: "build", Workspace: dir}
				check := child.Invoke(ctx, "--check", input)
				if check.Failure != "" || check.Endpoint == "" {
					t.Fatalf("trusted child preflight = %+v", check)
				}
				input.Endpoint = check.Endpoint
				if result := child.Invoke(ctx, "--dispatch", input); result.Failure != "" {
					t.Fatalf("trusted child dispatch = %+v", result)
				}
				for _, tc := range []struct {
					seat, endpoint string
					ok             bool
				}{
					{"other-seat", input.Endpoint, false},
					{input.Seat, strings.Repeat("0", 64), false},
					{input.Seat, input.Endpoint, true},
				} {
					cmd := exec.Command("/bin/sh", "-c", child.AttachCommand(tc.seat, input.ID, tc.endpoint))
					if err := cmd.Run(); (err == nil) != tc.ok {
						t.Fatalf("attach to seat %s, endpoint match=%v: %v", tc.seat, tc.endpoint == input.Endpoint, err)
					}
				}
				if data, err := os.ReadFile(attachLog); err != nil || string(data) != "=ab-"+input.ID+"\n" {
					t.Fatal("consent command did not attach through the child to the exact target")
				}
				if err := exec.Command("/bin/sh", "-c", child.SignInCommand()).Run(); err != nil {
					t.Fatalf("sign-in via trusted launch config: %v", err)
				}
				binary, err := os.Executable()
				if err != nil {
					t.Fatal(err)
				}
				for _, options := range [][]string{{"--check", evil, evil}, {"--sign-in", evil}, {"--attach", evil, input.ID}} {
					command, args := binary, append([]string{"launch-child"}, options...)
					if switched {
						command, args = child.SwitchProgram, append([]string{"-u", child.Account, "--", binary}, args...)
					}
					cmd := exec.Command(command, args...)
					cmd.Stdin = strings.NewReader("{\"Workspace\":" + fmt.Sprintf("%q", dir) + "}")
					err := cmd.Run()
					if failure, ok := err.(*exec.ExitError); !ok || failure.ExitCode() != 2 {
						t.Fatalf("legacy caller-supplied executable options %q: %v", options[0], err)
					}
				}
				cfg, err = json.Marshal(map[string]string{"Terminal": evil, "Provider": provider})
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(home, "launch-programs.json"), cfg, 0600); err != nil {
					t.Fatal(err)
				}
				for _, mode := range []string{"--probe", "--stop", "--dispatch"} {
					if result := child.Invoke(ctx, mode, input); result.Failure != "unknown" || result.Process != Unknown {
						t.Fatalf("changed terminal %s = %+v", mode, result)
					}
				}
				if _, err := os.Stat(marker); !os.IsNotExist(err) {
					t.Fatal("caller-selected executable or changed terminal ran")
				}
			})
		}
	}
}

// The disposable default server is seeded with the same session name as the
// production child launch. The wrapper confines even a mistaken implicit
// socket selection to the temporary directory.

// Risk guarded (#328 review): a same-account launch child must read the
// profile its invoker was selected by, not the XDG or HOME one. An account
// switch must not carry the invoker's selection into the launch account.
func TestChildInvokeForwardsClientDir(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the launch child runs on Linux and macOS")
	}
	home, selected := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home) // No launch programs here: a child reading it reports launch_account.
	if err := os.WriteFile(filepath.Join(selected, "launch-programs.json"), []byte(`{"Terminal":"","Provider":""}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AGENT_BUS_CLIENT_DIR", selected)
	input := ChildInput{ID: "l-0123456789abcdefghijklmnop", Seat: "build", Workspace: home}
	if result := (Child{}).Invoke(context.Background(), "--check", input); result.Program == "launch_account" {
		t.Errorf("the same-account child did not read the selected profile: %+v", result)
	}
	switched := Child{Account: "worker", SwitchProgram: testScript(t, filepath.Join(home, "switch"), "shift 4\nexec \"$@\"")}
	if result := switched.Invoke(context.Background(), "--check", input); result.Program != "launch_account" {
		t.Errorf("the account switch carried the selection: %+v", result)
	}
}
