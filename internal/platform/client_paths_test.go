package platform

import (
	"path/filepath"
	"testing"
)

// Risk guarded (#328): a seat's client must resolve only the profile it was
// given, and a relative value must refuse instead of falling back to the
// operator's profile.
func TestClientDirVariable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg-config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "xdg-state"))
	dirs := func() (string, string, error) {
		config, err := ClientConfigDir()
		if err != nil {
			return "", "", err
		}
		state, err := ClientStateDir()
		return config, state, err
	}
	profile := filepath.Join(home, "profile")
	t.Setenv("AGENT_BUS_CLIENT_DIR", profile)
	if config, state, err := dirs(); err != nil || config != profile || state != profile {
		t.Errorf("absolute: config %q, state %q, %v", config, state, err)
	}
	t.Setenv("AGENT_BUS_CLIENT_DIR", filepath.Join("relative", "profile"))
	if config, err := ClientConfigDir(); err == nil {
		t.Errorf("relative: config resolved to %q", config)
	}
	if state, err := ClientStateDir(); err == nil {
		t.Errorf("relative: state resolved to %q", state)
	}
	t.Setenv("AGENT_BUS_CLIENT_DIR", "")
	config, state, err := dirs()
	if err != nil || config != filepath.Join(home, "xdg-config", "agent-bus") || state != filepath.Join(home, "xdg-state", "agent-bus") {
		t.Fatalf("unset: config %q, state %q, %v", config, state, err)
	}
}
