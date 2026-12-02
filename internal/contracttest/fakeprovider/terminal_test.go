package fakeprovider

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func privateTerminalDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "terminal")
	if err := platform.CreateOwnerOnlyDir(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestTerminalDispatchBarrierAndExactStop(t *testing.T) {
	dir := privateTerminalDir(t)
	control, err := json.Marshal(TerminalControl{Mode: "hold", Actor: "worker"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "control.json"), control, 0600); err != nil {
		t.Fatal(err)
	}
	invoke := func(actor string, args ...string) int {
		return terminal(append([]string{dir, actor, "-S", filepath.Join(dir, "socket"), "-f", "/dev/null"}, args...), nil, io.Discard, io.Discard)
	}
	args := []string{"new-session", "-d", "-s", "ab-original", "-c", "work dir", "--", "provider", "--session-id", "conversation", "--mcp-config", "wake config", "--dangerously-load-development-channels", "server:agent-bus"}
	if got := invoke("operator", args...); got != 2 {
		t.Fatalf("wrong account exited %d", got)
	}
	outcome := make(chan int, 1)
	go func() { outcome <- invoke("worker", args...) }()
	for deadline := time.Now().Add(2 * time.Second); ; {
		if _, err := os.Stat(filepath.Join(dir, "dispatch.waiting")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("dispatch did not reach the barrier")
		}
		time.Sleep(5 * time.Millisecond)
	}
	attempts, err := filepath.Glob(filepath.Join(dir, "dispatch-attempt-*"))
	if err != nil || len(attempts) != 2 {
		t.Fatal("expected both the rejected and held dispatch attempts")
	}
	if got := invoke("worker", "has-session", "-t", "=ab-original"); got != 1 {
		t.Fatalf("held dispatch probe exited %d", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "dispatch.release"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-outcome:
		if got != 0 {
			t.Fatalf("released dispatch exited %d", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("dispatch did not finish")
	}
	if got := invoke("worker", "has-session", "-t", "=ab-original"); got != 0 {
		t.Fatalf("released dispatch probe exited %d", got)
	}
	if err := os.Remove(filepath.Join(dir, "control.json")); err != nil {
		t.Fatal(err)
	}
	if got := invoke("worker", args...); got != 2 {
		t.Fatalf("duplicate dispatch exited %d", got)
	}
	attempts, err = filepath.Glob(filepath.Join(dir, "dispatch-attempt-*"))
	if err != nil || len(attempts) != 3 {
		t.Fatal("a duplicate dispatch must count even when session creation fails")
	}
	records, err := filepath.Glob(filepath.Join(dir, "ab-original-launch-*.json"))
	if err != nil || len(records) != 1 {
		t.Fatal("expected one published dispatch record")
	}
	raw, err := os.ReadFile(records[0])
	var result Launch
	if err != nil || json.Unmarshal(raw, &result) != nil || result.Conversation != "conversation" || result.Actor != "worker" {
		t.Fatal("launch record did not preserve the dispatch identity")
	}
	if err := os.WriteFile(filepath.Join(dir, "ab-original-neighbor.active"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if got := invoke("worker", "kill-session", "-t", "=ab-original"); got != 0 {
		t.Fatalf("stop exited %d", got)
	}
	if got := invoke("worker", "has-session", "-t", "=ab-original-neighbor"); got != 0 {
		t.Fatalf("neighbor probe exited %d", got)
	}
}

func TestTerminalPrivateSocketAndResume(t *testing.T) {
	dir := privateTerminalDir(t)
	socket := filepath.Join(dir, "socket")
	other := filepath.Join(dir, "other")
	const conversation = "00000000-0000-4000-8000-000000000033"
	dispatch := []string{"new-session", "-d", "-s", "ab-resumed", "-c", dir, "--", "provider",
		"--mcp-config", "wake.json", "--resume", conversation, "--channels", "server:agent-bus"}
	invoke := func(args ...string) int {
		return terminal(append([]string{dir, "worker"}, args...), nil, io.Discard, io.Discard)
	}
	if got := invoke("-S", socket, "has-session", "-t", "=ab-resumed"); got != 1 {
		t.Fatalf("private cold probe exited %d", got)
	}
	for _, options := range [][]string{
		nil, {"-L", "default", "-f", "/dev/null"}, {"-S", socket},
		{"-S", socket, "-f", "user.conf"}, {"-S", other, "-f", "/dev/null"},
	} {
		if got := invoke(append(options, dispatch...)...); got != 2 {
			t.Fatalf("invalid dispatch exited %d", got)
		}
	}
	if got := invoke(append([]string{"-S", socket, "-f", "/dev/null"}, dispatch...)...); got != 0 {
		t.Fatalf("private resume exited %d", got)
	}
	for _, command := range []string{"has-session", "attach-session", "kill-session"} {
		if got := invoke("-S", other, command, "-t", "=ab-resumed"); got != 2 {
			t.Fatalf("%s accepted another socket", command)
		}
		if got := invoke("-S", socket, command, "-t", "=ab-resumed"); got != 0 {
			t.Fatalf("%s rejected the pinned socket", command)
		}
	}
	for _, command := range [][]string{
		{"provider", "--mcp-config", "wake.json", "--channels", "server:agent-bus", "--session-id", conversation},
		{"provider", "--mcp-config", "wake.json", "--channels", "server:agent-bus", "--resume", conversation, "--session-id", conversation},
		{"provider", "--mcp-config", "wake.json", "--channels", "server:agent-bus", "--resume", "different"},
	} {
		if MatchesResume(command, conversation) {
			t.Fatal("accepted incorrect resume invocation")
		}
	}
	if !MatchesResume(dispatch[7:], conversation) {
		t.Fatal("rejected the saved resume invocation")
	}
}

func TestTerminalRequiresBusChannel(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options []string
	}{
		{"new missing channel", []string{"--session-id", "conversation"}},
		{"resume missing channel", []string{"--resume", "conversation"}},
		{"missing target", []string{"--resume", "conversation", "--channels"}},
		{"wrong development target", []string{"--session-id", "conversation", "--dangerously-load-development-channels", "server:other"}},
		{"wrong channel target", []string{"--resume", "conversation", "--channels", "server:other"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := privateTerminalDir(t)
			args := []string{dir, "worker", "-S", filepath.Join(dir, "socket"), "-f", "/dev/null",
				"new-session", "-d", "-s", "ab-test", "-c", dir, "--", "provider", "--mcp-config", "wake.json"}
			if got := terminal(append(args, tc.options...), nil, io.Discard, io.Discard); got != 2 {
				t.Fatalf("invalid channel launch exited %d", got)
			}
		})
	}
}
