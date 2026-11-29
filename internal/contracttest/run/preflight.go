package run

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type Mode uint8

const (
	NoTarget Mode = iota
	Managed
	External
)

// Preflight finds the first unsupported step in fixture and vector order.
func Preflight(chain []*model.Fixture, v *model.Vector, mode Mode, goos string) (string, bool) {
	if mode == NoTarget {
		return "no-target", true
	}
	for _, fixture := range chain {
		if reason := pendingSteps(fixture.Steps, mode, goos); reason != "" {
			return reason, true
		}
	}
	reason := pendingSteps(v.Steps, mode, goos)
	return reason, reason != ""
}

func pendingSteps(steps []model.Step, mode Mode, goos string) string {
	for _, step := range steps {
		switch step.Kind {
		case "store", "store_write":
			return "store"
		case "cli":
			if step.CLI == nil || len(step.CLI.Signal) == 0 || string(step.CLI.Signal) == "null" {
				continue
			}
			var signal signalArgs
			_ = json.Unmarshal(step.CLI.Signal, &signal)
			if signal.On == "relay_reply" {
				return "harness:relay"
			}
			if goos == "windows" {
				return "os:windows"
			}
		case "harness":
			if step.Harness == nil {
				continue
			}
			action := step.Harness.Action
			for _, prefix := range []string{"fake_provider", "fake_terminal", "relay", "proxy_", "provider_"} {
				if strings.HasPrefix(action, prefix) {
					return "harness:" + action
				}
			}
			switch action {
			case "fault_injector", "reboot_client", "attempt_files_assert", "rule_sweep_hold", "attach_restart", "on_launch":
				return "harness:" + action
			case "server_start", "server_stop", "server_restart_after", "wait_ready", "server_log_assert":
				if mode == External {
					return "managed-only"
				}
			case "write_cli_state", "write_file", "make_dir":
				var args map[string]json.RawMessage
				_ = json.Unmarshal(step.Harness.Args, &args)
				if action == "write_cli_state" && args["programs"] != nil {
					return "harness:fake_provider"
				}
				if action != "write_cli_state" && goos == "windows" && args["mode"] != nil {
					return "os:windows"
				}
			case "loosen_config_dir":
				if goos == "windows" {
					return "os:windows"
				}
			case "background", "schedule":
				var args groupArgs
				_ = json.Unmarshal(step.Harness.Args, &args)
				if reason := pendingSteps(args.Steps, mode, goos); reason != "" {
					return reason
				}
			}
		}
	}
	return ""
}

func fixtureChain(pkg *model.Package, name string) ([]*model.Fixture, bool) {
	var chain []*model.Fixture
	seen := make(map[string]bool)
	for name != "" {
		f := pkg.Fixtures[name]
		if f == nil || seen[name] {
			return nil, false
		}
		seen[name] = true
		chain = append(chain, f)
		if f.Extends == nil {
			break
		}
		name = *f.Extends
		if name == "" {
			return nil, false
		}
	}
	slices.Reverse(chain)
	return chain, true
}
