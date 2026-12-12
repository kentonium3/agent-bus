//go:build hostedintegration && (linux || darwin)

package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var wantClaudePreallowRules = []string{
	"Bash(agent-bus hosted attach:*)",
	"Bash(agent-bus session refresh:*)",
	"Bash(agent-bus message read:*)",
	"Bash(agent-bus message ack:*)",
	"Bash(agent-bus message send:*)",
	"Bash(agent-bus message reply:*)",
	"Bash(agent-bus work finish:*)",
}

var claudeRulePlants = []struct {
	name  string
	rules func([]string) []string
}{
	{"extra", func(rules []string) []string { return append(rules, "Bash(agent-bus session join:*)") }},
	{"missing", func(rules []string) []string { return rules[1:] }},
	{"any-shell", func(rules []string) []string { rules[0] = "Bash(*)"; return rules }},
	{"any-bus-command", func(rules []string) []string { rules[0] = "Bash(agent-bus:*)"; return rules }},
	// Guard against steering through shell wrappers, env, alternate binaries, or broader bus commands.
	{"sh-wrapper", func(rules []string) []string { return append(rules, "Bash(sh -c:*)") }},
	{"bash-wrapper", func(rules []string) []string { return append(rules, "Bash(bash -lc:*)") }},
	{"env-wrapper", func(rules []string) []string { return append(rules, "Bash(env:*)") }},
	{"absolute-bus-path", func(rules []string) []string {
		return append(rules, "Bash(/opt/agent-bus/bin/agent-bus message read:*)")
	}},
	{"relative-bus-path", func(rules []string) []string { return append(rules, "Bash(./agent-bus message read:*)") }},
	{"broader-bus-prefix", func(rules []string) []string { return append(rules, "Bash(agent-bus message:*)") }},
}

func plantClaudeRules(t *testing.T, path string, rules []string) {
	t.Helper()
	data, err := json.Marshal(map[string]map[string][]string{"permissions": {"allow": rules}})
	if err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestHostedPreallowExactFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "config")
	path, err := writeClaudePreallow(NewLocal(dir, ""))
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]os.FileMode{path: 0600, dir: 0700} {
		info, err := os.Stat(file)
		if err != nil || info.Mode().Perm() != want {
			t.Fatalf("settings location must have mode %04o, stat error %v", want, err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]map[string][]string
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	got := file["permissions"]["allow"]
	if len(file) != 1 || len(file["permissions"]) != 1 || !slices.Equal(got, wantClaudePreallowRules) {
		t.Fatalf("unexpected settings: %s", raw)
	}
	if err := checkClaudePreallow(path); err != nil {
		t.Fatal(err)
	}
	for _, plant := range claudeRulePlants {
		t.Run(plant.name, func(t *testing.T) {
			plantClaudeRules(t, path, plant.rules(slices.Clone(got)))
			var refusal *contract.Refusal
			if err := checkClaudePreallow(path); !errors.As(err, &refusal) || refusal.Code != contract.CodeResponseInvalid {
				t.Fatalf("expected response_invalid, got %v", err)
			}
		})
	}
}

func TestHostedPreallowSelection(t *testing.T) {
	// Prevent a provider or mismatched launch argument from bypassing Claude pre-allow.
	type selectionCase struct {
		name, provider, instance string
		wrongArgs                bool
		rules                    func([]string) []string
		code                     contract.Code
	}
	cases := []selectionCase{
		{name: "dedicated", provider: "claude", instance: claudePreallowInstance, code: contract.CodeOK},
		{name: "missing-instance", provider: "claude", code: contract.CodeNotFound},
		{name: "rules-on-wrong-instance", provider: "claude", instance: "other-claude", code: contract.CodeNotFound},
		{name: "wrong-args", provider: "claude", instance: claudePreallowInstance, wrongArgs: true, code: contract.CodeResponseInvalid},
		{name: "codex", provider: "codex", instance: claudePreallowInstance, wrongArgs: true, code: contract.CodeOK},
	}
	for _, plant := range claudeRulePlants {
		cases = append(cases, selectionCase{name: plant.name, provider: "claude", instance: claudePreallowInstance, rules: plant.rules, code: contract.CodeResponseInvalid})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newHostedFixture(t, tc.provider, "fresh")
			old := hostedPreallow
			t.Cleanup(func() { hostedPreallow = old })
			InstallHostedPreallow()
			InstallHostedAttach()
			path := filepath.Join(f.local.configDir, "claude-hosted-settings.json")
			args := `--settings "` + path + `"`
			if tc.wrongArgs {
				args += " --debug"
			}
			if tc.instance != "" {
				f.SetClaudeInstance(tc.instance, args)
			}
			if tc.rules != nil {
				crashPoint = func(point string) {
					if point == "dispatching" {
						plantClaudeRules(t, path, tc.rules(slices.Clone(wantClaudePreallowRules)))
					}
				}
			}
			if tc.code != contract.CodeOK {
				f.expect(false, tc.code, t3double.Counts{})
				n := f.Counts()
				if n.Config == 0 || n.Launch != 0 || n.Threads != 0 || n.Dispatch != 0 || n.Turns != 0 {
					t.Fatalf("expected a config read and zero T3 writes, got %+v", n)
				}
				if tc.name != "wrong-args" {
					return
				}
				f.SetClaudeInstance(tc.instance, `--settings "`+path+`"`)
				f.receipt = "" // The same start attempt still owns its pending reservation.
				reply, err := f.start(t.Context(), true)
				if err != nil || reply.Code != contract.CodeOK || !sameEffects(f.Counts(), hostedCreated) {
					t.Fatal("matching launch arguments did not let the same start proceed once")
				}
			} else {
				f.expect(false, contract.CodeOK, hostedCreated)
			}
			j := f.saved(true)
			instance := claudePreallowInstance
			if tc.provider == "codex" {
				instance = "codex-instance"
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("Codex settings path must be absent, stat error %v", err)
				}
			}
			wire, err := t3.EncodeCreate(t3.CreateInput{
				CommandID: j.Hosted.Command, ThreadID: j.Hosted.Thread, ProjectID: "project",
				Title:          "project worker @machine · seat",
				ModelSelection: t3.ModelSelection{InstanceID: instance, Model: tc.provider + "-model"},
			})
			n := f.Counts()
			if err != nil || !f.LastLaunchMatches(wire) || n.Dispatch != 1 || n.Turns != 1 {
				t.Fatalf("expected a create for %s and one attach dispatch, got %+v", instance, n)
			}
		})
	}
}

// The pinned T3 tokenizer (59651c17, packages/shared/src/cliArgs.ts) preserves
// the quoted newline and decodes the escaped backslash and double quote.
func TestHostedPreallowSettingsQuoting(t *testing.T) {
	// Guard against passing T3 a different settings path for a legal filename.
	const settings = "/example/$dollar`tick\n\\$escaped\"quote"
	const want = "--settings \"/example/$dollar`tick\n\\\\$escaped\\\"quote\""
	if got := claudePreallowArgs(settings); got != want {
		t.Error("launch arguments differ from the pinned T3 tokenizer vector")
	}
}
