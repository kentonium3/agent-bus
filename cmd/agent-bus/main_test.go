package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	for _, test := range []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{"version", []string{"version"}, 0, `{"ok":true,"data":{"version":"0.0.0-dev"}}` + "\n", ""},
		{"missing", nil, 2, "", "usage: agent-bus version\n"},
		{"unknown", []string{"help"}, 2, "", "usage: agent-bus version\n"},
		{"extra", []string{"version", "extra"}, 2, "", "usage: agent-bus version\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(test.args, &stdout, &stderr)
			if code != test.code || stdout.String() != test.stdout || stderr.String() != test.stderr {
				t.Fatalf("run = (%d, %q, %q), want (%d, %q, %q)", code, &stdout, &stderr, test.code, test.stdout, test.stderr)
			}
		})
	}
}
