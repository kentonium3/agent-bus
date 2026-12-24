package launcher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/fakeprovider"
)

const consentTestID = "l-aaaaaaaaaaaaaaaaaaaaaaaaaa"

// The fake provider, run in a pane by TestConsentScreenHandshake.
func TestConsentFakeProvider(t *testing.T) {
	if mode := os.Getenv("AGENT_BUS_CONSENT_FAKE"); mode != "" {
		os.Exit(fakeprovider.Main([]string{"--fake-consent", mode, os.Getenv("AGENT_BUS_CONSENT_READY")}, os.Stdin, os.Stdout, os.Stderr))
	}
}

func consentSends(t *testing.T, log string) (commands []string, sends int) {
	t.Helper()
	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	commands = strings.Split(strings.TrimSpace(string(raw)), "\n")
	for _, command := range commands {
		if strings.Contains(command, " send-keys ") {
			sends++
		}
	}
	return commands, sends
}

// Risk: keys reach another pane or the scrollback is read (wrong target or
// flags); quoted prompt text or an unselected choice gets a key; a stuck or
// changed prompt gets a second key or a false "confirmed"; a late match is
// never verified; the wait outlives its deadline or the caller's context.
func TestConsentVisiblePaneOnly(t *testing.T) {
	needNativeShell(t)
	const (
		unselected = "  1. " + consentPrompt + "\n❯ 2. Exit"
		quoted     = "> " + consentSelected + "\nsaid \"" + consentSelected + "\""
		fast, long = time.Millisecond, time.Hour
	)
	for _, tc := range []struct {
		name, pane, before, after string
		from                      int // the capture that first shows "before"
		bound, interval, caller   time.Duration
		want                      Consent
		err                       error
		sends, captures           int // captures < 0: timing decides
	}{
		{"unselected choice", "%7", unselected, "", 1, long, fast, long, ConsentNotSeen, nil, 0, 30},
		{"quoted row", "%7", quoted, "", 1, long, fast, long, ConsentNotSeen, nil, 0, 30},
		{"match on the last poll", "%7", consentSelected, "", 30, long, fast, long, ConsentConfirmed, nil, 1, 31},
		{"never clears", "%7", consentSelected, consentSelected, 1, 300 * time.Millisecond, fast, long, "", errConsentUnconfirmed, 1, -1},
		{"selection changed after Enter", "%7", consentSelected, unselected, 1, 300 * time.Millisecond, fast, long, "", errConsentUnconfirmed, 1, -1},
		{"deadline without a screen", "%7", "", "", 1, 300 * time.Millisecond, long, long, ConsentNotSeen, nil, 0, 1},
		{"capture stalls", "%7", "", "", 1, 300 * time.Millisecond, long, long, "", context.DeadlineExceeded, 0, 1},
		{"caller cancels", "%7", "", "", 1, long, long, 300 * time.Millisecond, "", context.DeadlineExceeded, 0, 1},
		{"pane gone", "", consentSelected, "", 1, long, fast, long, "", errConsentPane, 0, 0},
		{"second pane", "%7\n%8", consentSelected, "", 1, long, fast, long, "", errConsentPane, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testPrivateDir(t)
			log, sent := ShellCommand(filepath.Join(dir, "argv")), ShellCommand(filepath.Join(dir, "sent"))
			stall := ":"
			if tc.name == "capture stalls" {
				stall = "exec sleep 5"
			}
			show := func(screen string) string { return "printf '%s\\n' " + ShellCommand(screen) }
			program := testScript(t, filepath.Join(dir, "tmux"), "printf '%s\\n' \"$*\" >>"+log+`
case "$3" in
list-panes) `+show(tc.pane)+` ;;
send-keys) : >`+sent+` ;;
capture-pane)
	`+stall+`
	if [ -e `+sent+` ]; then `+show(tc.after)+`
	elif [ "$(grep -c capture-pane `+log+`)" -ge `+strconv.Itoa(tc.from)+` ]; then `+show(tc.before)+`; fi ;;
esac`)
			terminal := Terminal{Program: program, Socket: filepath.Join(dir, "s")}
			ctx, cancel := context.WithTimeout(t.Context(), tc.caller)
			defer cancel()
			got, err := terminal.consent(ctx, Process{ID: consentTestID}, tc.bound, tc.interval)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("consent = %q, %v; want %q, %v", got, err, tc.want, tc.err)
			}
			prefix := "-S " + terminal.Socket + " "
			commands, sends := consentSends(t, filepath.Join(dir, "argv"))
			if sends != tc.sends || tc.captures >= 0 && len(commands) != 1+tc.captures+tc.sends ||
				commands[0] != prefix+"list-panes -s -t =ab-"+consentTestID+" -F #{pane_id}" {
				t.Fatalf("%d sends in commands %q", sends, commands)
			}
			for _, command := range commands[1:] {
				if command != prefix+"capture-pane -p -t %7" && command != prefix+"send-keys -t %7 Enter" {
					t.Fatalf("unexpected terminal command %q", command)
				}
			}
		})
	}
}

// Quickstart 7 and vector entry-consent: a real dispatch through the launch
// child against a private tmux server. The result's consent is the value the
// caller journals.
// Risk: the launch child never runs the consent exchange after it starts the
// terminal, or fails a started seat over it; the detector misses the real pane
// rendering, types into a pane that shows no prompt or only a scrolled-off
// one, or reports confirmed while the provider is still blocked.
// shortPrivateDir is a private home whose terminal socket fits the Unix
// socket path limit (104 bytes on macOS). The child puts the socket at
// <home>/.ab-tmux/bus, and t.TempDir under the subtest names is too long
// on macOS, where tmux then refuses the socket and the dispatch is abandoned.
func shortPrivateDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "ab")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestConsentScreenHandshake(t *testing.T) {
	needNativeShell(t)
	tmux := os.Getenv("AGENT_BUS_NATIVE_TMUX")
	if tmux == "" {
		var err error
		if tmux, err = exec.LookPath("tmux"); err != nil {
			t.Skip("requires tmux")
		}
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	interval := consentInterval
	consentInterval = 250 * time.Millisecond
	t.Cleanup(func() { consentInterval = interval })
	for _, tc := range []struct {
		name, mode string
		want       Consent
		sends      int
	}{
		{"visible", "visible", ConsentConfirmed, 1}, {"none", "none", ConsentNotSeen, 0}, {"scrollback", "scrollback", ConsentNotSeen, 0},
		// The operator splits the window once the pane is identified: the
		// key must still reach the provider, not the newly active pane.
		{"switched", "visible", ConsentConfirmed, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := shortPrivateDir(t)
			t.Setenv("HOME", home)
			log, ready := filepath.Join(home, "argv"), filepath.Join(home, "ready")
			split := ""
			if tc.name == "switched" {
				flag := ShellCommand(filepath.Join(home, "split"))
				// Consent captures by pane ID; the fixture's own captures do not.
				split = "\n[ \"$3\" != capture-pane ] || [ \"${6#%}\" = \"$6\" ] || [ -e " + flag + " ] || { : >" + flag + "; " + ShellCommand(tmux) +
					" -S \"$2\" split-window -t =ab-" + consentTestID + ": cat; }"
			}
			program := testScript(t, filepath.Join(home, "tmux"), "unset TMUX TMUX_PANE\nprintf '%s\\n' \"$*\" >>"+
				ShellCommand(log)+split+"\nexec "+ShellCommand(tmux)+` "$@"`)
			// The child derives this same private terminal from the fixture home.
			terminal, err := TerminalForAccount(program)
			if err != nil {
				t.Fatal(err)
			}
			process := Process{ID: consentTestID}
			t.Cleanup(func() { _ = terminal.Stop(context.Background(), process) })
			start := func(ctx context.Context, terminal Terminal, input ChildInput, _ string) error {
				_, err := terminal.Start(ctx, Launch{ID: input.ID, Program: self, Directory: home, Title: input.Title,
					Args:        []string{"-test.run=^TestConsentFakeProvider$"},
					Environment: []string{"AGENT_BUS_CONSENT_FAKE=" + tc.mode, "AGENT_BUS_CONSENT_READY=" + ready}})
				return err
			}
			raw, err := json.Marshal(ChildInput{ID: consentTestID, Seat: "seat", Title: "seat", Endpoint: terminal.endpoint()})
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			var result ChildResult
			exit := ChildMain([]string{"--dispatch"}, bytes.NewReader(raw), &out, io.Discard,
				func() (string, string, error) { return program, "", nil }, acceptLaunch, start, os.WriteFile)
			if exit != 0 || json.Unmarshal(out.Bytes(), &result) != nil || result != (ChildResult{Dispatch: "completed", Consent: tc.want}) {
				t.Fatalf("launch child exit %d, result %s; want a completed dispatch with consent %q", exit, out.Bytes(), tc.want)
			}
			if _, sends := consentSends(t, log); sends != tc.sends {
				t.Fatalf("%d keys sent, want %d", sends, tc.sends)
			}
			capture := func(history ...string) string {
				args := append([]string{"-S", terminal.Socket, "capture-pane", "-p", "-t", "=ab-" + consentTestID + ":0.0"}, history...)
				out, err := terminal.command(t.Context(), args...).Output()
				if err != nil {
					t.Fatal(err)
				}
				return string(out)
			}
			// The provider continues only once nothing blocks it.
			for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
				if _, err := os.Stat(ready); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("provider did not continue; pane:\n%s", capture())
				}
			}
			if tc.mode == "scrollback" && (strings.Contains(capture(), consentPrompt) || !strings.Contains(capture("-S", "-"), consentSelected)) {
				t.Fatal("the fixture's prompt was not in the scrollback only")
			}
			if tc.name == "switched" {
				active, err := terminal.command(t.Context(), "-S", terminal.Socket, "display-message", "-p", "-t",
					"=ab-"+consentTestID+":", "#{pane_index}").Output()
				if err != nil || strings.TrimSpace(string(active)) != "1" {
					t.Fatalf("the split pane was not active: %q, %v", active, err)
				}
			}
		})
	}
}
