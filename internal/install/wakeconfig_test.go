package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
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
	if !slices.Equal(cfg.Servers.AgentBus.Args, []string{"attach", "--conversation", first}) || cfg.Servers.AgentBus.Command != exe {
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
		raw, err := platform.ReadOwnerFile(path)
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
		path := filepath.Join(tempInstallRoot(t), "wake.json")
		checkPublication(t, path, fresh("first-ref"), fresh("second-ref"))
	})
	t.Run("prepare", func(t *testing.T) {
		path := filepath.Join(tempInstallRoot(t), "wake.json")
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

// versionProvider is a provider program that prints a version meeting the
// floor and runs on every CI OS, unlike fakeProvider's POSIX script.
func versionProvider(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		path := filepath.Join(t.TempDir(), "provider.cmd")
		writeTestFile(t, path, "@echo 1.0.0\r\n", 0700)
		return path
	}
	path := filepath.Join(t.TempDir(), "provider")
	writeTestFile(t, path, "#!/bin/sh\necho 1.0.0\n", 0700)
	return path
}

// TestInstallFreshWakeWritesNativeCommand reproduces kentonium3/agent-bus#21:
// a fresh install configure --wake-config must publish the native executable
// path, which the provider launches, on every OS.
func TestInstallFreshWakeWritesNativeCommand(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if executable, err = filepath.Abs(executable); err != nil {
		t.Fatal(err)
	}
	long := filepath.Join(t.TempDir(), strings.Repeat("d", 60), strings.Repeat("e", 60), strings.Repeat("f", 60), strings.Repeat("g", 60))
	for _, tc := range []struct{ name, path string }{
		{"existing parent", filepath.Join(tempInstallRoot(t), "wake.json")},
		{"missing parent", filepath.Join(t.TempDir(), "missing", "conv", "wake.json")},
		{"long path", filepath.Join(long, "wake.json")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "long path" && len(tc.path) < 260 {
				t.Fatalf("long path is only %d characters", len(tc.path))
			}
			opts, _ := installOptions(t)
			opts["provider-program"] = versionProvider(t)
			opts["wake-config"] = tc.path
			data := runConfigure(t, opts, contract.CodeOK)
			ref := data["conversation_ref"]
			if got := data["wake_config_file"]; got != platform.ToContractPath(tc.path) || !pathShape.Pattern.MatchString(got) {
				t.Fatalf("wake_config_file = %q, want the contract path of %q", got, tc.path)
			}
			raw, err := platform.ReadOwnerFile(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			var cfg wakeConfig
			if err := decodeMachine(raw, wakeShape, &cfg); err != nil {
				t.Fatal(err)
			}
			entry := cfg.Servers.AgentBus
			if entry.Command != executable || entry.Args[2] != ref {
				t.Fatalf("wake command/ref = %q/%q, want %q/%q", entry.Command, entry.Args[2], executable, ref)
			}
			if runtime.GOOS == "windows" && strings.HasPrefix(entry.Command, "/") {
				t.Fatalf("wake command %q uses the contract encoding, not a native path", entry.Command)
			}
		})
	}
}

func TestNativePathShapeMatchesSchema(t *testing.T) {
	raw, err := os.ReadFile("../../docs/design/slice-1-contracts/schemas/common.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Defs map[string]struct {
			Pattern   string `json:"pattern"`
			MaxLength int64  `json:"maxLength"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for name, shape := range map[string]*contract.Shape{"abs_path": pathShape, "native_abs_path": nativePathShape} {
		def := doc.Defs[name]
		// Go spells U+2028 and U+2029 as \x{...}; the schema holds the characters.
		goPattern := strings.NewReplacer(`\x{2028}`, "\u2028", `\x{2029}`, "\u2029").Replace(shape.Pattern.String())
		if def.Pattern != goPattern || def.MaxLength != shape.MaxLen {
			t.Errorf("%s: Go shape %q/%d differs from schema %q/%d", name, goPattern, shape.MaxLen, def.Pattern, def.MaxLength)
		}
	}
	wake, err := os.ReadFile("../../docs/design/slice-1-contracts/schemas/local/wake-config.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(wake), `"$ref": "urn:agent-bus:contract:common:1#/$defs/native_abs_path"`) {
		t.Error("wake-config command does not reference native_abs_path")
	}
}

// TestWakeShapeAcceptsNativeCommands proves on any OS that the wake command
// admits the native forms a Windows executable path takes (#21).
func TestWakeShapeAcceptsNativeCommands(t *testing.T) {
	for _, tc := range []struct {
		command string
		valid   bool
	}{
		{`/usr/local/bin/agent-bus`, true},
		{`C:\Users\example\agent-bus.exe`, true},
		{`d:/tools/agent-bus.exe`, true},
		{`\\server\share\agent-bus.exe`, true},
		{`agent-bus.exe`, false},
		{`C:agent-bus.exe`, false},
		{`\agent-bus.exe`, false},
		{`.\agent-bus.exe`, false},
		{"C:\\a\nb.exe", false},
	} {
		raw, err := json.Marshal(map[string]any{"mcpServers": map[string]any{"agent-bus": map[string]any{
			"command": tc.command, "args": []string{"attach", "--conversation", "00000000-0000-4000-8000-000000000001"}, "env": map[string]any{},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, refusal := contract.Decode(raw, wakeShape); (refusal == nil) != tc.valid {
			t.Errorf("command %q: valid=%t, refusal %v", tc.command, tc.valid, refusal)
		}
	}
}

func TestRepairWakePublicationStagesOwnerOnly(t *testing.T) {
	path := filepath.Join(tempInstallRoot(t), "wake.json")
	publication, err := prepareWake(path)
	maintenanceOK(t, err)
	saved := linkWakeConfig
	t.Cleanup(func() { linkWakeConfig = saved })
	var staged string
	linkWakeConfig = func(source, target string) error {
		staged = filepath.Dir(source)
		requireOwners(t, staged)
		requireOwners(t, source)
		return saved(source, target)
	}
	maintenanceOK(t, publication.publish(path))
	if staged == "" {
		t.Fatal("fresh wake config bypassed private staging")
	}
	requireMissing(t, staged)
	requireOwners(t, path)
}

// Risk: a re-run of seat add, or a stale file at the seat's wake path, swaps the
// conversation a seat's wake config attaches to.
func TestPublishSeatWakeKeepsConversation(t *testing.T) {
	const first, other = "00000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000002"
	wake := filepath.Join(tempInstallRoot(t), "seats", "desk", "wake.json")
	maintenanceOK(t, publishSeatWake(wake, first))
	before, err := platform.ReadOwnerFile(wake)
	maintenanceOK(t, err)
	maintenanceOK(t, publishSeatWake(wake, first))
	err = publishSeatWake(wake, other)
	after, readErr := platform.ReadOwnerFile(wake)
	maintenanceOK(t, readErr)
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeStateConflict || !bytes.Equal(before, after) || !bytes.Contains(after, []byte(first)) {
		t.Fatalf("another conversation: %v; file %s", err, after)
	}
}
