package launcher

import (
	"os"
	"slices"
	"testing"
)

// Risk guarded (D126, S3; research R-8): seat attach runs an argv while the
// reach prints shell text. If the two were built apart, the printed command
// and the one run could name different programs or targets.
func TestAttachArgvMatchesCommand(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for name, row := range map[string]struct {
		child   Child
		program string
		argv    []string
	}{
		"own account": {Child{}, binary, []string{"launch-child", "--attach", "desk", "l-1", "end point"}},
		"launch account": {Child{Account: "example-account", SwitchProgram: "/example/switch"}, "/example/switch",
			[]string{"-u", "example-account", "--", binary, "launch-child", "--attach", "desk", "l-1", "end point"}},
		"default switch": {Child{Account: "example-account"}, "sudo",
			[]string{"-u", "example-account", "--", binary, "launch-child", "--attach", "desk", "l-1", "end point"}},
	} {
		program, argv := row.child.AttachArgv("desk", "l-1", "end point")
		if program != row.program || !slices.Equal(argv, row.argv) {
			t.Errorf("%s: argv = %q %q, want %q %q", name, program, argv, row.program, row.argv)
		}
		if got, want := row.child.AttachCommand("desk", "l-1", "end point"), ShellCommand(program, argv...); got != want {
			t.Errorf("%s: command = %q, want the argv's rendering %q", name, got, want)
		}
	}
}
