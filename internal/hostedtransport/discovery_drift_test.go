//go:build hostedintegration && (linux || darwin)

package hostedtransport

import (
	"os"
	"path/filepath"
	"testing"
)

// Keep these precedence cases in sync with cmd/agent-bus's TestHostedLiveGuardHomesPrecedence.
func TestDiscoveryBasePrecedence(t *testing.T) {
	worktree, home, configured := t.TempDir(), t.TempDir(), t.TempDir()
	cwd := filepath.Join(worktree, "nested")
	if err := os.Mkdir(cwd, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("T3CODE_HOME", "")
	if got, want := discoveryBase("", cwd), filepath.Join(home, ".t3"); got != want {
		t.Fatalf("default home: got %q, want %q", got, want)
	}
	t.Setenv("T3CODE_HOME", configured)
	if got := discoveryBase("", cwd); got != configured {
		t.Fatalf("configured home: got %q, want %q", got, configured)
	}
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: /fixture/worktrees/linked"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, want := discoveryBase("", cwd), filepath.Join(worktree, ".t3"); got != want {
		t.Fatalf("linked worktree: got %q, want %q", got, want)
	}
}
