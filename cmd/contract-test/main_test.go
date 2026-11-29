package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestDispatchUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"nosuch"}} {
		var stdout, stderr bytes.Buffer
		if code := dispatch(args, &stdout, &stderr); code != 2 || stdout.Len() != 0 ||
			!strings.Contains(stderr.String(), "usage: contract-test") || !strings.Contains(stderr.String(), "validate") {
			t.Fatalf("unexpected dispatch result: code %d, stdout %q, stderr %q", code, &stdout, &stderr)
		}
	}
}

func TestDispatchRegisteredCommand(t *testing.T) {
	const name = "example"
	register(name, command{Run: func(args []string, stdout, stderr io.Writer) int {
		fmt.Fprintln(stdout, strings.Join(args, " "))
		return 4
	}})
	t.Cleanup(func() { delete(commands, name) })
	var stdout, stderr bytes.Buffer
	if code := dispatch([]string{name, "argument"}, &stdout, &stderr); code != 4 || stdout.String() != "argument\n" || stderr.Len() != 0 {
		t.Fatalf("unexpected dispatch result: code %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}
