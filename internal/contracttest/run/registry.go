package run

import (
	"context"
	"encoding/json"
	"io/fs"
	"iter"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const (
	storeKey      = "store"
	storeWriteKey = "store_write"
	// The CLI relay-reply handler receives the substituted CLI step, the
	// original step JSON and the step's report pointer.
	cliRelayReplyKey = "cli:relay_reply"
	programsKey      = "write_cli_state:programs"
)

type handlerFunc func(ctx context.Context, x *executor, step model.Step, original []byte, pointer string) error

type registration struct {
	name      string
	handler   handlerFunc
	supported func(step model.Step, mode Mode, goos string) string
}

type registry struct {
	byName map[string]registration
}

func (r *registry) lookup(key string) (registration, bool) {
	entry, ok := r.byName[key]
	return entry, ok
}

func (r *registry) add(entry registration) {
	if _, exists := r.lookup(entry.name); exists {
		panic("duplicate harness registration: " + entry.name)
	}
	r.byName[entry.name] = entry
}

func defaultReason(key string) string {
	switch key {
	case storeKey, storeWriteKey:
		return "store"
	case cliRelayReplyKey:
		return "harness:relay"
	case programsKey:
		return "harness:fake_provider"
	default:
		return "harness:" + strings.TrimPrefix(key, "cli:")
	}
}

func (r *registry) reason(key string, step model.Step, mode Mode, goos string) string {
	entry, ok := r.lookup(key)
	if !ok {
		return defaultReason(key)
	}
	if entry.supported != nil {
		return entry.supported(step, mode, goos)
	}
	return ""
}

func builtinRegistry() *registry {
	r := &registry{byName: make(map[string]registration)}
	programsSupport := func(step model.Step, mode Mode, goos string) string {
		if hasHarnessArg(step, "programs") {
			return r.reason(programsKey, step, mode, goos)
		}
		return ""
	}
	for _, entry := range []registration{
		{"unit_inspect", handleUnitInspect, managedOnly},
		{"server_start", withHarnessArgs(handleServerStart), managedOnly},
		{"server_stop", withHarnessArgs(handleServerStop), managedOnly},
		{"load_store_fixture", handleLoadStoreFixture, managedOnly},
		{"server_restart_after", withHarnessArgs(handleServerRestartAfter), managedOnly},
		{"wait_ready", withHarnessArgs(handleWaitReady), managedOnly},
		{"server_log_assert", withHarnessArgs(handleServerLogAssert), managedOnly},
		{"wait", withHarnessArgs(handleWait), nil},
		{"set_time", withHarnessArgs(handleSetTime), nil},
		{"read_file", withHarnessArgs(handleReadFile), nil},
		{"write_file", withHarnessArgs(handleChangeFile), fileModeSupport},
		{"make_dir", withHarnessArgs(handleChangeFile), fileModeSupport},
		{"loosen_config_dir", withHarnessArgs(handleChangeFile), fileModeSupport},
		{"set_cli_connect", withHarnessArgs(handleSetCLIConnect), nil},
		{"replace_trust_root", withHarnessArgs(handleReplaceTrustRoot), nil},
		{"write_cli_state", withHarnessArgs(handleWriteCLIState), programsSupport},
		{"read_attempt", withHarnessArgs(handleReadAttempt), nil},
		{"stderr_assert", withHarnessArgs(handleStderrAssert), nil},
		{"heartbeat", withHarnessArgs(handleHeartbeat), nil},
		{"heartbeat_stop", withHarnessArgs(handleHeartbeatStop), nil},
		{"join_background", withHarnessArgs(handleJoinBackground), nil},
		{"background", handleGroup, nil},
		{"schedule", handleGroup, nil},
	} {
		r.add(entry)
	}
	return r
}

// Extensions register during package initialization, before any run starts.
var extensions []registration

func register(entry registration) {
	r := defaultRegistry()
	r.add(entry)
	extensions = append(extensions, entry)
}

func defaultRegistry() *registry {
	r := builtinRegistry()
	for _, entry := range extensions {
		r.add(entry)
	}
	return r
}

func managedOnly(_ model.Step, mode Mode, _ string) string {
	if mode == External {
		return "managed-only"
	}
	return ""
}

func nonWindows(_ model.Step, _ Mode, goos string) string {
	if goos == "windows" {
		return "os:windows"
	}
	return ""
}

func fileModeSupport(step model.Step, _ Mode, goos string) string {
	if goos != "windows" {
		return ""
	}
	bits, err := fileFixtureMode(step)
	if err == nil && bits != 0640 && supportedWindowsFileMode(step.Harness.Action, bits) {
		return ""
	}
	return "os:windows"
}

func fileFixtureMode(step model.Step) (fs.FileMode, error) {
	var args struct{ Mode string }
	if len(step.Harness.Args) != 0 {
		if err := json.Unmarshal(step.Harness.Args, &args); err != nil {
			return 0, err
		}
	}
	return harnessFileMode(step.Harness.Action, args.Mode)
}

func supportedWindowsFileMode(action string, mode fs.FileMode) bool {
	switch action {
	case "write_file":
		return mode == 0600 || mode == 0640
	case "make_dir":
		return mode == 0700 || mode == 0775
	case "loosen_config_dir":
		return mode == 0775
	}
	return false
}

func hasHarnessArg(step model.Step, name string) bool {
	var args map[string]json.RawMessage
	_ = json.Unmarshal(step.Harness.Args, &args)
	return args[name] != nil
}

// ServiceCIOnly is the vector step's CI service-manager requirement.
const ServiceCIOnly = "service:ci-only"

// RequiresService includes inherited fixtures and nested steps.
func RequiresService(chain []*model.Fixture, vector *model.Vector) bool {
	for _, fixture := range chain {
		for step := range serviceSteps(fixture.Steps) {
			if stepSupport(step) == ServiceCIOnly {
				return true
			}
		}
	}
	for step := range serviceSteps(vector.Steps) {
		if stepSupport(step) == ServiceCIOnly {
			return true
		}
	}
	return false
}

func serviceSteps(steps []model.Step) iter.Seq[model.Step] {
	return func(yield func(model.Step) bool) {
		for _, step := range steps {
			if !yield(step) {
				return
			}
			if step.Harness == nil {
				continue
			}
			switch step.Harness.Action {
			case "background", "schedule", "on_launch":
				var args groupArgs
				_ = json.Unmarshal(step.Harness.Args, &args)
				for child := range serviceSteps(args.Steps) {
					if !yield(child) {
						return
					}
				}
			}
		}
	}
}

func stepSupport(step model.Step) string {
	var doc struct{ Supported string }
	_ = json.Unmarshal(step.Raw, &doc)
	return doc.Supported
}
