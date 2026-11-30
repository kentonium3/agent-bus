package main

import (
	"context"
	"io"
	"reflect"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/install"
)

var _ = install.ControllerRestore(api.Families(), api.Reset)

func TestRestoreResetInput(t *testing.T) {
	if reflect.TypeOf(api.ResetInput{}) != reflect.TypeOf(install.ResetInput{}) {
		t.Fatal("restore and API reset input types differ")
	}
}

func TestLocalDispatchUsesGrammar(t *testing.T) {
	calls, compactCalls := 0, 0
	entry := dispatch(cli.LocalHandlers(nil, func(_ context.Context, root string) error {
		calls++
		if root != "example" {
			t.Errorf("runner got unexpected root %q", root)
		}
		return nil
	}, nil, nil, func(context.Context, map[string]string, io.Reader) (contract.Result, error) {
		t.Fatal("restore handler reached without required flags")
		return contract.Result{}, nil
	}, func(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		compactCalls++
		if opts["root"] != "example" {
			t.Errorf("compact got unexpected root %q", opts["root"])
		}
		return contract.Result{Code: contract.CodeOK}, nil
	}))
	wake := func(args []string, _ io.Reader, _, _ io.Writer) int {
		if !slices.Equal(args, []string{"attach", "--conversation", "example"}) {
			t.Error(args)
		}
		return 7
	}
	for _, tc := range []struct {
		args                      []string
		exit, calls, compactCalls int
	}{
		{[]string{"controller", "run", "--json"}, 2, 0, 0},
		{[]string{"controller", "run", "--help"}, 0, 0, 0},
		{[]string{"attach", "--conversation", "example"}, 7, 0, 0},
		{[]string{"controller", "restore", "--json"}, 2, 0, 0},
		{[]string{"controller", "run", "--root", "example"}, 0, 1, 0},
		{[]string{"controller", "compact", "--root", "example"}, 0, 1, 1},
	} {
		if exit := run(tc.args, nil, io.Discard, io.Discard, entry, wake); exit != tc.exit ||
			calls != tc.calls || compactCalls != tc.compactCalls {
			t.Fatalf("dispatch %v: exit %d, run calls %d, compact calls %d", tc.args, exit, calls, compactCalls)
		}
	}
}
