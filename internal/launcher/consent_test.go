package launcher

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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

// Risk: keys reach another session or the scrollback is read (wrong target or
// flags); an unselected or stuck prompt gets a second key or a false
// "confirmed"; the wait is unbounded.
func TestConsentVisiblePaneOnly(t *testing.T) {
	needNativeShell(t)
	const unselected = "  1. " + consentPrompt + "\n❯ 2. Exit"
	for _, tc := range []struct {
		name, screen string
		want         Consent
		err          error
		sends        int
	}{
		{"no screen", unselected, ConsentNotSeen, nil, 0},
		{"screen never clears", consentSelected, "", errConsentUnconfirmed, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testPrivateDir(t)
			log := filepath.Join(dir, "argv")
			program := testScript(t, filepath.Join(dir, "tmux"), "printf '%s\\n' \"$*\" >>"+ShellCommand(log)+
				"\n[ \"$3\" != capture-pane ] || printf '%s\\n' "+ShellCommand(tc.screen))
			terminal := Terminal{Program: program, Socket: filepath.Join(dir, "s")}
			got, err := terminal.consent(t.Context(), Process{ID: consentTestID}, func(context.Context) error { return nil })
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("consent = %q, %v; want %q, %v", got, err, tc.want, tc.err)
			}
			prefix := "-S " + terminal.Socket + " "
			commands, sends := consentSends(t, log)
			if sends != tc.sends || len(commands) != consentPolls+tc.sends {
				t.Fatalf("%d sends in %d commands", sends, len(commands))
			}
			for _, command := range commands {
				if command != prefix+"capture-pane -p -t =ab-"+consentTestID+":" &&
					command != prefix+"send-keys -t =ab-"+consentTestID+": Enter" {
					t.Fatalf("unexpected terminal command %q", command)
				}
			}
		})
	}
}

// Quickstart 7 and vector entry-consent, against a private tmux server.
// Risk: the detector misses the real pane rendering, types into a pane that
// shows no prompt or only a scrolled-off one, or reports confirmed while the
// provider is still blocked.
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
	for _, tc := range []struct {
		name  string
		want  Consent
		sends int
	}{{"visible", ConsentConfirmed, 1}, {"none", ConsentNotSeen, 0}, {"scrollback", ConsentNotSeen, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testPrivateDir(t)
			log, ready := filepath.Join(dir, "argv"), filepath.Join(dir, "ready")
			program := testScript(t, filepath.Join(dir, "tmux"), "unset TMUX TMUX_PANE\nprintf '%s\\n' \"$*\" >>"+
				ShellCommand(log)+"\nexec "+ShellCommand(tmux)+` "$@"`)
			terminal := Terminal{Program: program, Socket: filepath.Join(dir, "s"), Environment: TerminalEnvironment(dir, dir, dir)}
			process, err := terminal.Start(t.Context(), Launch{ID: consentTestID, Program: self, Directory: dir, Title: "seat",
				Args:        []string{"-test.run=^TestConsentFakeProvider$"},
				Environment: []string{"AGENT_BUS_CONSENT_FAKE=" + tc.name, "AGENT_BUS_CONSENT_READY=" + ready}})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = terminal.Stop(context.Background(), process) })
			capture := func(history ...string) string {
				args := append([]string{"-S", terminal.Socket, "capture-pane", "-p", "-t", "=ab-" + consentTestID + ":"}, history...)
				out, err := terminal.command(t.Context(), args...).Output()
				if err != nil {
					t.Fatal(err)
				}
				return string(out)
			}
			isReady := func() bool { _, err := os.Stat(ready); return err == nil }
			settled := func() bool {
				switch visible := capture(); tc.name {
				case "visible":
					return strings.Contains(visible, consentSelected)
				case "scrollback":
					return isReady() && !strings.Contains(visible, consentPrompt) && strings.Contains(capture("-S", "-"), consentSelected)
				default:
					return isReady() && strings.Contains(visible, "ready")
				}
			}
			for deadline := time.Now().Add(20 * time.Second); !settled(); time.Sleep(20 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("fixture did not settle; pane:\n%s", capture())
				}
			}
			if tc.name == "visible" && isReady() {
				t.Fatal("provider ready before the confirmation")
			}
			got, err := terminal.consent(t.Context(), process, func(context.Context) error {
				time.Sleep(100 * time.Millisecond)
				return nil
			})
			if _, sends := consentSends(t, log); got != tc.want || err != nil || sends != tc.sends {
				t.Fatalf("consent = %q, %v with %d sends; want %q with %d", got, err, sends, tc.want, tc.sends)
			}
			for deadline := time.Now().Add(20 * time.Second); !isReady(); time.Sleep(20 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatal("provider did not consume the confirmation")
				}
			}
		})
	}
}
