package cli

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

// nativeConsentScreen is the fake provider's consent screen, copied: importing
// fakeprovider here closes an import cycle through wake in a contractclock build.
const nativeConsentScreen = "fake provider: loading development channels\n\n" +
	"❯ 1. I am using this for local development\n  2. Exit\n"

func TestNativeTerminalSmoke(t *testing.T) {
	// Windows terminal launch is a separate follow-up.
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("requires a supported native terminal")
	}
	program := os.Getenv("AGENT_BUS_NATIVE_TMUX")
	if program == "" {
		t.Skip("set AGENT_BUS_NATIVE_TMUX to the native tmux executable")
	}
	if !filepath.IsAbs(program) {
		t.Fatal("AGENT_BUS_NATIVE_TMUX must name an absolute executable")
	}
	// Keep Unix socket paths short and physical on both hosts.
	dir, err := os.MkdirTemp("/tmp", "ab-smoke-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	// The stop from another HOME below talks to this in-memory bus. It is set
	// up first, because the fixture points the environment at its own profile.
	var bus func(*http.Request) (int, []byte)
	wpFake(t, func(req *http.Request) (int, []byte) { return bus(req) })
	previousRead, previousInvoke := readDial, invokeSeatChild
	readDial = writeDial
	t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "account-config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "account-state"))
	t.Setenv("AB_OPERATOR_ONLY", "disposable")
	shell := launcher.ShellCommand
	writeScript := func(name, script string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	wrapper := writeScript("tmux", "unset TMUX TMUX_PANE\nexport TMUX_TMPDIR="+shell(dir)+
		"\nexec "+shell(program)+` "$@"`)
	private := launcher.PrivateTerminalDir(dir)
	socket := filepath.Join(private, "bus")
	original := "l-0123456789abcdefghijklmnop"
	neighbor := "l-0123456789abcdefghijklmnoq"
	sentinelEnv := append(launcher.TerminalEnvironment(dir, dir, dir), "AB_NATIVE_SENTINEL=disposable")
	tmux := func(args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, wrapper, args...)
		cmd.Env = sentinelEnv
		cmd.WaitDelay = time.Second
		return cmd.CombinedOutput()
	}

	workspace := filepath.Join(dir, "workspace ' # $ ( )")
	if err := os.Mkdir(workspace, 0700); err != nil {
		t.Fatal(err)
	}
	cfg := configFixture()
	local, err := DefaultLocal()
	if err != nil {
		t.Fatal(err)
	}
	ca, _ := testCertificates(t)
	cfg.TrustRootFile = filepath.Join(dir, "trust.crt")
	if err := os.WriteFile(cfg.TrustRootFile, ca, 0600); err != nil {
		t.Fatal(err)
	}
	store := bearerStore{Origin: cfg.Origin, Hat: cfg.Hat, TrustRootSHA256: sha256Hex(ca),
		Base: &baseEntry{wpBase, wpAgent, strings.Repeat("B", 43)}}
	profile := filepath.Dir(launcher.TerminalProfileDir(private, cfg.Origin, cfg.Hat, authTestTitle))
	output := filepath.Join(dir, "provider-report")
	cfg.TerminalProgram = wrapper
	cfg.ProviderProgram = writeScript("stub provider", `case "$1 $2" in
"--version ") printf 'Claude 1.0.0\n'; exit;;
"auth status") printf '{"loggedIn":true}\n'; exit;;
esac
[ -z "${AB_NATIVE_SENTINEL+x}${AB_OPERATOR_ONLY+x}" ] || exit 10
[ "$HOME" = `+shell(dir)+` ] || exit 11
[ "$XDG_CONFIG_HOME" = `+shell(profile)+` ] || exit 12
[ "$XDG_STATE_HOME" = `+shell(profile)+` ] || exit 13
printf '%s' `+shell(nativeConsentScreen)+`; read -r _; printf '\033[2J\033[H'
printf '%s\n' "$PWD" "$@" > `+shell(output)+`
exec /bin/sleep 60`)
	if err := local.WriteConfig(cfg, ca); err != nil {
		t.Fatal(err)
	}
	if err := local.updateBearers(func(st *bearerStore) error { *st = store; return nil }); err != nil {
		t.Fatal(err)
	}
	defer tmux("kill-server")
	defer tmux("-S", socket, "kill-server")
	if out, err := tmux("-f", "/dev/null", "new-session", "-d", "-s", "ab-"+original, "/bin/sleep", "60"); err != nil {
		t.Fatalf("seed fixture's isolated default server: %v %s", err, out)
	}
	if out, err := tmux("show-environment", "-g", "AB_NATIVE_SENTINEL"); err != nil ||
		strings.TrimSpace(string(out)) != "AB_NATIVE_SENTINEL=disposable" {
		t.Fatal("sentinel was not loaded into the fixture's default server")
	}

	input := launcher.ChildInput{ID: original, Seat: "seat", Title: authTestTitle, Workspace: workspace,
		Conversation: wpConversation, Mode: "new", Machine: cfg.Machine, Origin: cfg.Origin, Hat: cfg.Hat,
		TrustRootSHA256: store.TrustRootSHA256, Proof: strings.Repeat("P", 43)}
	check := runLaunchChildFixture(t, "--check", input)
	if check.Failure != "" || check.Endpoint == "" {
		t.Fatalf("native preflight (tmux floor %s) = %+v", launcher.TmuxVersionFloor, check)
	}
	input.Endpoint = check.Endpoint
	control := input
	control.Mode, control.Proof = "", ""
	assertProcess := func(mode string, want launcher.Observation) {
		t.Helper()
		if result := runLaunchChildFixture(t, mode, control); result.Process != want {
			t.Fatalf("native %s on %s = %+v, want %s", mode, control.ID, result, want)
		}
	}
	assertProcess("--probe", launcher.Absent)
	for _, target := range []string{original, neighbor} {
		input.ID, control.ID = target, target
		// Risk: the production launch child starts the seat but leaves the
		// provider blocked at its consent prompt (the stub reports only after Enter).
		if result := runLaunchChildFixture(t, "--dispatch", input); result.Failure != "" || result.Dispatch != "completed" ||
			result.Consent != launcher.ConsentConfirmed {
			t.Fatalf("native dispatch = %+v", result)
		}
		mcp := filepath.Join(profile, "agent-bus", "launches", target, "mcp.json")
		want := strings.Join([]string{workspace, "--session-id", input.Conversation,
			"--strict-mcp-config", "--mcp-config", mcp, "--dangerously-load-development-channels", "server:agent-bus", ""}, "\n")
		deadline := time.Now().Add(5 * time.Second)
		for {
			if data, _ := os.ReadFile(output); string(data) == want {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("stub did not observe the exact working directory, arguments, launch HOME and per-seat XDG")
			}
			time.Sleep(10 * time.Millisecond)
		}
		assertProcess("--probe", launcher.Alive)
	}
	if info, err := os.Lstat(socket); err != nil || info.Mode()&os.ModeSocket == 0 {
		t.Fatal("child did not launch on its private socket")
	}
	control.ID = original
	// A stop run with another HOME than start used reaches no provider, so it
	// must not answer ok; the same stop with start's HOME ends it (#331).
	released := false
	bus = func(req *http.Request) (int, []byte) {
		reserved := map[string]any{"launch_id": original, "conversation_ref": wpConversation,
			"join_deadline": contract.FormatTime(time.Now().Add(time.Minute)), "dispatch": "completed"}
		view := map[string]any{"id": "seat", "state": "vacant", "hold_epoch": 0, "machine": cfg.Machine}
		var body map[string]json.RawMessage
		if req.Method != http.MethodGet {
			if req.URL.Path != "/v1/session/stop" || json.NewDecoder(req.Body).Decode(&body) != nil {
				t.Errorf("unexpected write %s", req.URL.Path)
			}
			released = released || fieldString(body, "process") == "absent"
		}
		if !released {
			view["state"], view["reservation"] = "uncertain", reserved
		}
		if req.Method == http.MethodGet {
			return 200, wpOK("seat.status", map[string]any{"seat": view})
		}
		return 200, wpOK("session.stop", map[string]any{"seat": view, "launch": reserved, "current": nil})
	}
	invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
		return runLaunchChildFixture(t, mode, input)
	}
	operator := NewLocal(filepath.Join(dir, "operator-config"), filepath.Join(dir, "operator-state"))
	if err := operator.WriteConfig(cfg, ca); err != nil {
		t.Fatal(err)
	}
	if err := operator.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = cfg.Origin, cfg.Hat, store.TrustRootSHA256
		st.Operator = &operatorEntry{Bearer: "example-operator"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	client := NewClient(operator, nil)
	seedLaunchJournal(t, client, launchJournal{Version: 1, ID: original, Attempt: evidenceAttempt, Epoch: 0,
		Target: &launchTarget{Endpoint: check.Endpoint}, End: &dispatchEnd{"completed", contract.FormatTime(time.Now())}})
	stop := func() (Reply, error) {
		return client.seatWrite(t.Context(), writeCommand{Request: Request{Operation: "session.stop"}, Options: map[string]string{"seat": "seat"}})
	}
	otherHome := filepath.Join(dir, "other-home")
	if err := os.Mkdir(otherHome, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", otherHome)
	reply, err := stop()
	if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeCouldNotCheck {
		t.Fatalf("stop from another HOME = %s, %v, want could_not_check", reply.Code, err)
	}
	t.Setenv("HOME", dir)
	assertProcess("--probe", launcher.Alive)
	if reply, err := stop(); err != nil || reply.Code != contract.CodeOK {
		t.Fatalf("stop from start's HOME = %s, %v", reply.Code, err)
	}
	assertProcess("--probe", launcher.Absent)
	assertProcess("--stop", launcher.Absent)
	if _, err := tmux("has-session", "-t", "=ab-"+original); err != nil {
		t.Fatal("fixture's default-server sentinel was affected")
	}
	control.ID = neighbor
	assertProcess("--probe", launcher.Alive)
	assertProcess("--stop", launcher.Absent)
}
