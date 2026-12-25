package main

import (
	"io"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
)

func TestDispatch(t *testing.T) {
	// Risk: a command is not pre-dispatched: the registry parses the provider's
	// own args after `claude`, or the attach channel never starts.
	t.Cleanup(func() { claudeMain = cli.ClaudeMain })
	for _, tt := range []struct {
		args []string
		skip int // the leading words the entry point does not receive
		want int
	}{
		{[]string{"attach", "--conversation", "example"}, 0, 3},
		{[]string{"claude", "mcp", "list", "--help"}, 1, 5},
		{[]string{"claude"}, 1, 5},
		{[]string{"session", "status"}, 0, 4},
		{nil, 0, 4},
	} {
		called := 0
		entry := func(exit int) entryPoint {
			return func(args []string, _ io.Reader, _, _ io.Writer) int {
				called++
				if !slices.Equal(args, tt.args[tt.skip:]) {
					t.Errorf("received %v, want %v", args, tt.args[tt.skip:])
				}
				return exit
			}
		}
		claudeMain = entry(5)
		if got := run(tt.args, nil, io.Discard, io.Discard, entry(4), entry(3)); got != tt.want || called != 1 {
			t.Errorf("run(%v) = %d with %d calls, want %d and one call", tt.args, got, called, tt.want)
		}
	}
}
