package cli

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestServiceHelp(t *testing.T) {
	for _, tc := range []struct {
		verb, description string
	}{
		{"start", "Start the bus controller as a supervised service for --root (the bus service; to start an agent, use agent-bus start)."},
		{"stop", "Stop the bus controller service for --root and wait until its store is free."},
	} {
		t.Run(tc.verb, func(t *testing.T) {
			var stdout bytes.Buffer
			if exit := Main([]string{"controller", tc.verb, "--help"}, nil, &stdout, io.Discard); exit != 0 {
				t.Fatalf("controller %s help exit = %d", tc.verb, exit)
			}
			lines := strings.Split(stdout.String(), "\n")
			for _, line := range []string{"Usage: agent-bus controller " + tc.verb + " [options]", tc.description,
				"  --root P (required)", "  --install-root P", "  --wait-seconds N", "  --json", "  --help"} {
				if !slices.Contains(lines, line) {
					t.Errorf("help omits %q", line)
				}
			}
			if slices.Contains(lines, "  --restart") != (tc.verb == "start") {
				t.Errorf("unexpected --restart visibility in controller %s help", tc.verb)
			}
			stdout.Reset()
			args := []string{"controller", tc.verb, "--root", t.TempDir(), "--wait-seconds", "1", "--json"}
			if exit := Main(args, nil, &stdout, io.Discard); exit != contract.ExitCode(contract.CodeInternalError) ||
				!bytes.Contains(stdout.Bytes(), []byte(`"code":"internal_error"`)) {
				t.Fatalf("controller %s without a handler: exit %d, output %s", tc.verb, exit, stdout.Bytes())
			}
		})
	}
	var stdout bytes.Buffer
	if exit := Main([]string{"--help", "admin"}, nil, &stdout, io.Discard); exit != 0 {
		t.Fatalf("admin help exit = %d", exit)
	}
	lines := strings.Split(stdout.String(), "\n")
	for _, path := range []string{"  controller start", "  controller stop"} {
		if !slices.Contains(lines, path) {
			t.Errorf("admin help omits %q", path)
		}
	}
}
