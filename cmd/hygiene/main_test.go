package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("AGENT_BUS_HYGIENE_PATTERNS_FILE", "extra-regexes.txt")
	host := "example" + "host"
	for name, content := range map[string]string{
		"clean.txt":         "plain text\r\n",
		"advisory.txt":      "/home/" + "sampleperson/file\n",
		"hit.txt":           host + "\r\n",
		"bad.txt":           "\xff",
		"extra-regexes.txt": `\bexamplehost\b`,
		"invalid-regex.txt": "[" + host,
	} {
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	for _, test := range []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"clean", []string{"clean.txt"}, 0, ""},
		{"clean JSON", []string{"--json", "clean.txt"}, 0, `{"ok":true,"data":{"files":1,"hits":[]}}` + "\n"},
		{"hit", []string{"hit.txt"}, 1, "hit.txt:1: pattern:1\n"},
		{"hit JSON", []string{"--json", "--patterns", "extra-regexes.txt", "hit.txt"}, 1, `{"ok":false,"data":{"files":1,"hits":[{"path":"hit.txt","line":1,"detector":"pattern:1","blocking":true}]}}` + "\n"},
		{"advisory hidden", []string{"advisory.txt"}, 0, ""},
		{"advisory shown", []string{"--advisory", "advisory.txt"}, 0, "advisory: advisory.txt:1: home_path\n"},
		{"advisory JSON", []string{"--json", "advisory.txt"}, 0, `{"ok":true,"data":{"files":1,"hits":[{"path":"advisory.txt","line":1,"detector":"home_path","blocking":false}]}}` + "\n"},
		{"advisory and blocking", []string{"--advisory", "hit.txt", "advisory.txt"}, 1, "advisory: advisory.txt:1: home_path\nhit.txt:1: pattern:1\n"},
		{"range and path", []string{"--range", "main..HEAD", "clean.txt"}, 2, ""},
		{"empty range", []string{"--range="}, 2, ""},
		{"override env", []string{"--patterns=", "hit.txt"}, 0, ""},
		{"usage", []string{"--unknown"}, 2, ""},
		{"missing", []string{"missing.txt"}, 2, ""},
		{"invalid UTF-8", []string{"bad.txt"}, 2, ""},
		{"invalid pattern", []string{"--patterns", "invalid-regex.txt", "clean.txt"}, 2, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			if code := run(test.args, &out, &diagnostic); code != test.code || out.String() != test.out {
				t.Fatalf("run = (%d, %q, %q), want (%d, %q)", code, &out, &diagnostic, test.code, test.out)
			}
			if (diagnostic.Len() > 0) != (test.code == 2) || strings.Contains(diagnostic.String(), host) {
				t.Fatalf("unexpected diagnostic: %q", &diagnostic)
			}
		})
	}
}
