package install

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func fakeProvider(t *testing.T, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX provider script")
	}
	path := filepath.Join(t.TempDir(), "provider")
	writeTestFile(t, path, "#!/bin/sh\n"+script+"\n", 0700)
	return path
}

func TestInstallProviderFloor(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		ok           bool
	}{
		{"below", "echo 0.9.0", false},
		{"at", "echo 1.0.0", true},
		{"above", "echo '1.1.0 (Claude Code)'", true},
		{"empty", "exit 0", false},
		{"failed", "echo 1.0.0; exit 1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, dir := installOptions(t)
			opts["provider-program"] = fakeProvider(t, tc.script)
			opts["wake-config"] = filepath.Join(t.TempDir(), "wake.json")
			if tc.ok {
				runConfigure(t, opts, contract.CodeOK)
				return
			}
			_, err := Configure(context.Background(), opts, nil)
			requireRefusal(t, err, contract.CodePrerequisiteMissing, map[string]string{"program": "provider", "minimum": "1.0.0"})
			requireMissing(t, dir)
			requireMissing(t, opts["wake-config"])
		})
	}
}

func TestInstallWakeReferences(t *testing.T) {
	opts, _ := installOptions(t)
	opts["provider-program"] = fakeProvider(t, "echo 1.0.0")
	firstPath := filepath.Join(t.TempDir(), "first.json")
	secondPath := filepath.Join(filepath.Dir(firstPath), "second.json")
	opts["wake-config"] = firstPath
	first := runConfigure(t, opts, contract.CodeOK)["conversation_ref"]
	requireOwners(t, firstPath)
	before := snapshot(t, firstPath)
	var cfg wakeConfig
	if err := decodeMachine(before.data, wakeShape, &cfg); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Servers.AgentBus.Args != [3]string{"attach", "--conversation", first} || cfg.Servers.AgentBus.Command != exe {
		t.Fatal("incorrect wake file content")
	}

	opts["wake-config"] = secondPath
	delete(opts, "provider-program") // Use the saved provider program.
	second := runConfigure(t, opts, contract.CodeOK)["conversation_ref"]
	if !uuidV4.MatchString(first) || !uuidV4.MatchString(second) || first == second {
		t.Fatal("expected distinct UUID v4 conversation references")
	}
	opts["wake-config"] = firstPath
	if got := runConfigure(t, opts, contract.CodeUnchanged)["conversation_ref"]; got != first {
		t.Fatal("repeating install changed its conversation reference")
	}
	requireUnchanged(t, firstPath, before)
}

func TestInstallRejectsInvalidWakeBeforeWriting(t *testing.T) {
	for name, invalid := range map[string]string{
		"extra argument": `{"mcpServers":{"agent-bus":{"command":"/example/bus","args":["attach","--conversation","example-ref","extra"],"env":{}}}}`,
		"environment":    `{"mcpServers":{"agent-bus":{"command":"/example/bus","args":["attach","--conversation","example-ref"],"env":{"EXAMPLE":"value"}}}}`,
		"malformed":      `not JSON`,
	} {
		t.Run(name, func(t *testing.T) {
			opts, dir := installOptions(t)
			path := filepath.Join(t.TempDir(), "wake.json")
			writeTestFile(t, path, invalid, 0600)
			before := snapshot(t, path)
			opts["wake-config"] = path
			opts["provider-program"] = fakeProvider(t, "echo 0.9.0")
			_, err := Configure(context.Background(), opts, nil)
			requireRefusal(t, err, contract.CodePrerequisiteMissing, map[string]string{"program": "provider", "minimum": "1.0.0"})
			opts["provider-program"] = fakeProvider(t, "echo 1.0.0")
			_, err = Configure(context.Background(), opts, nil)
			requireRefusal(t, err, contract.CodeStateConflict, nil)
			requireUnchanged(t, path, before)
			requireMissing(t, dir)
		})
	}
}

func TestWakePublicationKeepsFirstReference(t *testing.T) {
	checkPublication := func(t *testing.T, path string, first, second wakePublication) {
		t.Helper()
		if !first.fresh || !second.fresh || first.ref == second.ref {
			t.Fatal("expected two fresh publications with distinct references")
		}
		if err := first.publish(path); err != nil {
			t.Fatal(err)
		}
		requireRefusal(t, second.publish(path), contract.CodeStateConflict, nil)
		raw, err := readOwnerFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var current wakeConfig
		if err := decodeMachine(raw, wakeShape, &current); err != nil {
			t.Fatal(err)
		}
		if got := current.Servers.AgentBus.Args[2]; got != first.ref {
			t.Fatalf("published reference = %q, want %q", got, first.ref)
		}
	}
	t.Run("publish", func(t *testing.T) {
		fresh := func(ref string) wakePublication {
			content := fmt.Appendf(nil, `{"mcpServers":{"agent-bus":{"command":"/example/bus","args":["attach","--conversation",%q],"env":{}}}}`, ref)
			return wakePublication{ref: ref, content: content, fresh: true}
		}
		path := filepath.Join(t.TempDir(), "wake.json")
		checkPublication(t, path, fresh("first-ref"), fresh("second-ref"))
	})
	t.Run("prepare", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("prepareWake's native Windows executable path fails the slash-rooted schema (kentonium3/agent-bus#21)")
		}
		path := filepath.Join(t.TempDir(), "wake.json")
		first, err := prepareWake(path)
		if err != nil {
			t.Fatal(err)
		}
		second, err := prepareWake(path)
		if err != nil {
			t.Fatal(err)
		}
		checkPublication(t, path, first, second)
		current, err := prepareWake(path)
		if err != nil || current.ref != first.ref || current.content != nil {
			t.Fatalf("prepareWake did not reuse the first reference unchanged: %v", err)
		}
	})
}

func TestWakeDestinationCannotReplaceClientFiles(t *testing.T) {
	opts, dir := installOptions(t)
	opts["provider-program"] = fakeProvider(t, "echo 1.0.0")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"client.json", "bearers.json", "bearers.json.lock"} {
		opts["wake-config"] = filepath.Join(dir, name)
		_, err := Configure(context.Background(), opts, nil)
		requireRefusal(t, err, contract.CodeStateConflict, nil)
		requireMissing(t, opts["wake-config"])
	}
}

func TestWakePublicationCreatesOwnerOnlyParent(t *testing.T) {
	opts, _ := installOptions(t)
	opts["provider-program"] = fakeProvider(t, "echo 1.0.0")
	parent := filepath.Join(t.TempDir(), "missing", "conv")
	opts["wake-config"] = filepath.Join(parent, "wake.json")
	runConfigure(t, opts, contract.CodeOK)
	if runtime.GOOS != "windows" {
		info, err := os.Stat(parent)
		if err != nil || info.Mode().Perm() != 0700 {
			t.Fatal("parent directory is not owner-only")
		}
	}
	requireOwners(t, opts["wake-config"])
}
