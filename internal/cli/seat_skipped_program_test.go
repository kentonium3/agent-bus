package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

// Risk (agent-bus#329): the terminal program is installed where others can
// write, the start refuses it as if it were absent, and the operator has no
// way to learn which program was found or how to configure it.
func TestStartNamesSkippedTerminalProgram(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the terminal backend needs Linux or macOS")
	}
	const found = "/opt/example/bin/tmux"
	address, account := "127.0.0.1:8443", "worker"
	// The profile homes are printed in the command, so they stay short.
	root, err := os.MkdirTemp("/tmp", "ab-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	t.Setenv("HOME", filepath.Join(root, "h"))
	local := NewLocal(filepath.Join(root, "c", "agent-bus"), filepath.Join(root, "s", "agent-bus"))
	prefix := "XDG_CONFIG_HOME=" + root + "/c XDG_STATE_HOME=" + root + "/s agent-bus install configure --origin https://bus.example.test --hat example --machine example"
	suffix := " --trust-root-file " + root + "/ca --terminal-program " + found
	for _, tc := range []struct {
		name    string
		result  launcher.ChildResult
		connect *string
		account *string
		path    string
		command string
	}{
		{name: "group write only", result: launcher.ChildResult{Path: found, PathNameable: true}, path: found, command: prefix + suffix},
		{name: "connect address kept", result: launcher.ChildResult{Path: found, PathNameable: true}, connect: &address,
			path: found, command: prefix + " --connect " + address + suffix},
		{name: "others can write", result: launcher.ChildResult{Path: found}, path: found},
		{name: "launch account", result: launcher.ChildResult{Path: found, PathNameable: true}, account: &account, path: found},
		{name: "command too long", result: launcher.ChildResult{Path: "/" + strings.Repeat("d", 200), PathNameable: true}, path: "/" + strings.Repeat("d", 200)},
		{name: "not found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := configFixture()
			cfg.TrustRootFile, cfg.Connect, cfg.LaunchAccount = filepath.Join(root, "ca"), tc.connect, tc.account
			if err := local.WriteConfig(cfg, nil); err != nil {
				t.Fatal(err)
			}
			previous := invokeSeatChild
			invokeSeatChild = func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
				tc.result.Failure, tc.result.Program = "prerequisite", "terminal"
				return tc.result
			}
			t.Cleanup(func() { invokeSeatChild = previous })
			_, err := checkStart(t.Context(), local, seatChild(cfg), launcher.ChildInput{Seat: "seat"})
			var reply struct {
				Code     contract.Code
				Data     map[string]any
				NextStep struct{ Command *string } `json:"next_step"`
			}
			refusal, ok := err.(*contract.Refusal)
			if !ok || json.Unmarshal(contract.RefusalEnvelope("seat.start", refusal), &reply) != nil {
				t.Fatalf("start check = %v, want a refusal", err)
			}
			data := map[string]any{"program": "terminal", "minimum": nil}
			if tc.path != "" {
				data["path"] = tc.path
			}
			var command string
			if reply.NextStep.Command != nil {
				command = *reply.NextStep.Command
			}
			if reply.Code != contract.CodePrerequisiteMissing || !reflect.DeepEqual(reply.Data, data) || command != tc.command {
				t.Errorf("refusal %s, data %v, command %q; want data %v, command %q", reply.Code, reply.Data, command, data, tc.command)
			}
		})
	}
}
