package main

import (
	"context"
	"io"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
)

func TestLocalDispatchUsesGrammar(t *testing.T) {
	calls := 0
	entry := dispatch(cli.LocalHandlers(nil, func(_ context.Context, root string) error {
		calls++
		if root != "example" {
			t.Errorf("runner got unexpected root %q", root)
		}
		return nil
	}, nil, nil))
	wake := func(args []string, _ io.Reader, _, _ io.Writer) int {
		if !slices.Equal(args, []string{"attach", "--conversation", "example"}) {
			t.Error(args)
		}
		return 7
	}
	for _, tc := range []struct {
		args        []string
		exit, calls int
	}{
		{[]string{"controller", "run", "--json"}, 2, 0},
		{[]string{"controller", "run", "--help"}, 0, 0},
		{[]string{"attach", "--conversation", "example"}, 7, 0},
		{[]string{"controller", "run", "--root", "example"}, 0, 1},
	} {
		if exit := run(tc.args, nil, io.Discard, io.Discard, entry, wake); exit != tc.exit || calls != tc.calls {
			t.Fatalf("dispatch %v: exit %d, calls %d", tc.args, exit, calls)
		}
	}
}
