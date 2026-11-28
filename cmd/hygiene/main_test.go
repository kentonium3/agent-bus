package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("AGENT_BUS_HYGIENE_PATTERNS_FILE", "extra-regexes.txt")
	t.Setenv("AGENT_BUS_HYGIENE_IDENTITIES_FILE", "")
	host := "example" + "host"
	for name, content := range map[string]string{
		"clean.txt":         "plain text\r\n",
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
		{"hit JSON", []string{"--json", "--patterns", "extra-regexes.txt", "hit.txt"}, 1, `{"ok":false,"data":{"files":1,"hits":[{"path":"hit.txt","line":1,"detector":"pattern:1"}]}}` + "\n"},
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

func TestRunIdentities(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("AGENT_BUS_HYGIENE_PATTERNS_FILE", "")
	t.Setenv("AGENT_BUS_HYGIENE_IDENTITIES_FILE", "identities.txt")
	host, user := "example"+"host", "example"+"user"
	pair := host + ":" + user
	sum := sha256.Sum256([]byte(pair))
	digest := hex.EncodeToString(sum[:6])
	secondPair := "SecondHost:SecondUser"
	secondSum := sha256.Sum256([]byte(secondPair))
	secondDigest := hex.EncodeToString(secondSum[:6])
	for name, content := range map[string]string{
		"identities.txt":           "# Test identities\r\n\r\n " + pair + " # fixture\r\n" + secondPair + "\r\n",
		"empty.txt":                "# no identities\n",
		"bad-identities.txt":       host + ":" + user + ":extra\n",
		"hit.txt":                  "[" + strings.ToUpper(digest) + "]\n" + digest + " hygiene:allow\n" + secondDigest,
		"clean.txt":                "0" + digest + " x" + digest + " " + digest + "_ " + digest + "é\n",
		digest + ".txt":            "ordinary\n",
		host + "-" + user + ".txt": digest + "\n",
	} {
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal("could not write fixture")
		}
	}
	const hits = "hit.txt:1: node_id_identity\nhit.txt:2: node_id_identity\nhit.txt:3: node_id_identity\n"
	for _, test := range []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"env", []string{"hit.txt"}, 1, hits},
		{"flag", []string{"--identities", "identities.txt", "hit.txt"}, 1, hits},
		{"override", []string{"--identities", "empty.txt", "hit.txt"}, 0, ""},
		{"boundaries", []string{"clean.txt"}, 0, ""},
		{"names", []string{digest + ".txt", host + "-" + user + ".txt"}, 1,
			"<redacted-name>:0: node_id_identity\n<redacted-name>:1: node_id_identity\n"},
		{"invalid file", []string{"--identities", "bad-identities.txt", "hit.txt"}, 2, ""},
		{"missing file", []string{"--identities", host + ".missing", "hit.txt"}, 2, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			code := run(test.args, &out, &diagnostic)
			for _, value := range []string{host, user, digest, secondDigest} {
				if strings.Contains(strings.ToLower(out.String()+diagnostic.String()), value) {
					t.Fatal("private identity data appeared in output")
				}
			}
			if code != test.code || out.String() != test.out || (diagnostic.Len() > 0) != (test.code == 2) {
				t.Errorf("exit = %d, output = %q, diagnostic = %q", code, &out, &diagnostic)
			}
		})
	}
}
