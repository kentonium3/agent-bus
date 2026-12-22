package cli

import (
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/core"
)

// Risk: seat add records the wrong profile on the seat, so the launch line it
// prints (and every later operator command for that seat) looks for the operator
// credential in a profile that does not hold it; or the default profile gets a
// prefix that pins a home path into every command.
func TestLocalOperatorProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	local, err := DefaultLocal()
	if err != nil {
		t.Fatal(err)
	}
	if profile := local.OperatorProfile(); profile != nil {
		t.Errorf("the default profile: got %+v, want none", profile)
	}
	if got, want := local.SeatDir("desk"), filepath.Join(home, ".local", "state", "agent-bus", "seats", "desk"); got != want {
		t.Errorf("seat directory %q, want %q", got, want)
	}
	config, state := filepath.Join(home, "team config"), filepath.Join(home, "team state")
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_STATE_HOME", state)
	if local, err = DefaultLocal(); err != nil {
		t.Fatal(err)
	}
	if profile := local.OperatorProfile(); profile == nil || *profile != (core.OperatorProfile{ConfigHome: config, StateHome: state}) {
		t.Errorf("a separate profile: got %+v", profile)
	}
	// Only the state home moved: both homes are still named, so the prefix selects one exact profile.
	t.Setenv("XDG_CONFIG_HOME", "")
	if local, err = DefaultLocal(); err != nil {
		t.Fatal(err)
	}
	if profile := local.OperatorProfile(); profile == nil || *profile != (core.OperatorProfile{ConfigHome: filepath.Join(home, ".config"), StateHome: state}) {
		t.Errorf("a moved state home: got %+v", profile)
	}
}
