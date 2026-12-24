package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// Risk: the autostart commands leak onto an agent surface (C-006, P18), or an
// operator cannot find them: they must be local operator commands that no
// session can call, listed in the default help and absent from the admin list.
func TestAutostartCommandsAreOperatorOnly(t *testing.T) {
	var everydayHelp, adminHelp bytes.Buffer
	Main([]string{"--help"}, nil, &everydayHelp, io.Discard)
	printHelp(&adminHelp, command{class: admin})
	for _, path := range []string{"autostart enable", "autostart disable"} {
		c, ok := commandFor(strings.ReplaceAll(path, " ", "."))
		if !ok || c.class != operator || c.method != "" || c.bearer != noBearer {
			t.Fatalf("%s is %+v, want a local operator command", path, c)
		}
		for _, surface := range SurfaceCommands() {
			if surface.Path == path && surface.Session {
				t.Errorf("%s is callable by a session", path)
			}
		}
		if !strings.Contains(everydayHelp.String(), "  "+path+"\n") || strings.Contains(adminHelp.String(), path) {
			t.Errorf("%s is not listed for operators only", path)
		}
		var help bytes.Buffer
		if exit := Main(append(strings.Fields(path), "--help"), nil, &help, io.Discard); exit != 0 || !strings.Contains(help.String(), commandDescriptions[c.operation]) || commandDescriptions[c.operation] == "" {
			t.Errorf("%s --help = %d: %s", path, exit, &help)
		}
	}
}
