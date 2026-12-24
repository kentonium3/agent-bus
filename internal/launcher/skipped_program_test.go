package launcher

import (
	"os"
	"path/filepath"
	"testing"
)

// Risk (agent-bus#329): a terminal program found only where others can write
// is refused as if it weren't installed. The check names the program it
// skipped and never runs it. The name is made up, so a system tmux can't answer.
func TestCheckNamesSkippedTerminalProgram(t *testing.T) {
	needNativeShell(t)
	const name = "agent-bus-test-tmux"
	for _, tc := range []struct {
		name     string
		bin      os.FileMode // $HOME/bin
		cellar   os.FileMode // nonzero: bin holds a link into this directory
		nameable bool
	}{
		{name: "group-writable directory", bin: 0775, nameable: true},
		{name: "link into a group-writable directory", bin: 0755, cellar: 0775, nameable: true},
		{name: "world-writable directory", bin: 0777},
		{name: "link into a world-writable directory", bin: 0755, cellar: 0777},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := testPrivateDir(t)
			t.Setenv("HOME", home)
			marker := filepath.Join(home, "ran")
			bin, dir := filepath.Join(home, "bin"), filepath.Join(home, "bin")
			if tc.cellar != 0 {
				dir = filepath.Join(home, "Cellar", "1.0", "bin")
			}
			for _, path := range []string{bin, dir} {
				if err := os.MkdirAll(path, 0755); err != nil {
					t.Fatal(err)
				}
			}
			program := testScript(t, filepath.Join(dir, name), ": >"+marker+"; printf 'tmux 3.7c\\n'")
			if tc.cellar != 0 {
				if err := os.Symlink(program, filepath.Join(bin, name)); err != nil {
					t.Fatal(err)
				}
				// The umask can't be relied on, so the modes are set here.
				if err := os.Chmod(dir, tc.cellar); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Chmod(bin, tc.bin); err != nil {
				t.Fatal(err)
			}
			result := callChild(t, "--check", ChildInput{}, func() (string, string, error) { return name, "", nil }, "")
			want := ChildResult{Failure: "prerequisite", Program: "terminal", Path: filepath.Join(bin, name), PathNameable: tc.nameable}
			if result != want {
				t.Errorf("child result = %+v, want %+v", result, want)
			}
			if _, err := os.Lstat(marker); !os.IsNotExist(err) {
				t.Errorf("the skipped program was run: %v", err)
			}
		})
	}
}

func TestCheckPrefersTrustedTerminalProgram(t *testing.T) {
	needNativeShell(t)
	const name = "agent-bus-test-tmux"
	home := testPrivateDir(t)
	t.Setenv("HOME", home)
	// $HOME/.local/bin comes first and is skipped; $HOME/bin is trusted.
	skipped, trusted := filepath.Join(home, ".local", "bin"), filepath.Join(home, "bin")
	for _, dir := range []string{skipped, trusted} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	testScript(t, filepath.Join(skipped, name), "exit 1")
	testScript(t, filepath.Join(trusted, name), "printf 'tmux 3.1c\\n'")
	for dir, mode := range map[string]os.FileMode{skipped: 0775, trusted: 0755} {
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
	}
	result := callChild(t, "--check", ChildInput{}, func() (string, string, error) { return name, "", nil }, "")
	// The trusted program answered with a version below the floor.
	if want := (ChildResult{Failure: "prerequisite", Program: "terminal", Minimum: TmuxVersionFloor}); result != want {
		t.Errorf("child result = %+v, want %+v", result, want)
	}
}

func TestCheckKeepsRefusalForAbsentTerminalProgram(t *testing.T) {
	needNativeShell(t)
	home := testPrivateDir(t)
	t.Setenv("HOME", home)
	result := callChild(t, "--check", ChildInput{}, func() (string, string, error) { return "agent-bus-test-tmux", "", nil }, "")
	if want := (ChildResult{Failure: "prerequisite", Program: "terminal"}); result != want {
		t.Errorf("child result = %+v, want %+v", result, want)
	}
}
