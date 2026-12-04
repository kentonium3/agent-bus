package install

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func newRegistrationFixture(t *testing.T) *controllerFixture {
	t.Helper()
	f := newControllerFixture(t, true)
	raw, err := platform.ReadOwnerFile(filepath.Join(f.bus, "endpoint.json"))
	maintenanceOK(t, err)
	var ep endpoint
	maintenanceOK(t, decodeMachine(raw, endpointShape, &ep))
	editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) { meta.BusOrigin = ep.Origin })
	return f
}

func TestRegisterSuitePromotionAndReplay(t *testing.T) {
	f := newRegistrationFixture(t)
	register := func(code contract.Code) service.Record {
		t.Helper()
		got, err := registerSuite(t.Context(), f.opts, nil)
		maintenanceOK(t, err)
		if got.Code != code {
			t.Fatalf("register returned %s, want %s", got.Code, code)
		}
		rec := got.Data.(map[string]any)["registration"].(*service.Record)
		persisted, err := service.ReadRecord(f.root, f.name)
		maintenanceOK(t, err)
		if persisted == nil || *persisted != *rec {
			t.Fatal("returned registration differs from the persisted record")
		}
		return *rec
	}
	none := register(contract.CodeOK)
	if none.Manager != service.NoManager || none.File != "" || none.ContentSHA256 != "" || none.Exec != f.exe ||
		register(contract.CodeUnchanged) != none || len(f.mutations) != 0 {
		t.Fatal("register changed the unit or failed to replay the none record")
	}
	f.calls = 0
	stopped, err := controllerStop(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if stopped.Code != contract.CodeUnchanged || f.calls != 0 {
		t.Fatal("stop reached a manager for a none registration")
	}
	f.holdStore(t)
	_, err = controllerStop(t.Context(), f.opts, nil)
	assertReleaseRefusal(t, err, contract.CodeControllerUnmanaged)
	f.releaseStore()

	f.rejectRegistration = true
	if _, err := controllerStart(t.Context(), f.opts, nil); err == nil {
		t.Fatal("start accepted a manager registration failure")
	}
	if register(contract.CodeUnchanged) != none {
		t.Fatal("failed promotion changed the none record")
	}
	f.rejectRegistration = false
	f.start = f.startRun(t, serviceNextRun)
	started, err := controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if started.Code != contract.CodeOK || started.Data.(map[string]any)["registered"] != "new" {
		t.Fatal("promotion did not provision a new manager unit")
	}
	before := len(f.mutations)
	managed := register(contract.CodeUnchanged)
	if managed.Manager != "systemd" || managed.File == "" || managed.ContentSHA256 == "" || len(f.mutations) != before {
		t.Fatal("managed replay recreated or changed the owned unit")
	}

	// Simulate the contradictory slot from the guarded contract vector.
	maintenanceOK(t, service.WriteRecord(f.root, none))
	_, err = registerSuite(t.Context(), f.opts, nil)
	assertReleaseRefusal(t, err, contract.CodeStateConflict)
	if len(f.mutations) != before {
		t.Fatal("register mutated the contradictory service unit")
	}
}

func TestRegisterSuiteRefusals(t *testing.T) {
	for _, tc := range []struct {
		name string
		code contract.Code
	}{
		{"missing root", contract.CodeUsageInvalid},
		{"missing endpoint", contract.CodeRootNotFound},
		{"unallocated prefix", contract.CodeUsageInvalid},
		{"invalid prefix", contract.CodeUsageInvalid},
		{"missing stable lock", contract.CodeStateConflict},
		{"held store", contract.CodeBusy},
		{"foreign unit", contract.CodeStateConflict},
		{"foreign file", contract.CodeStateConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRegistrationFixture(t)
			switch tc.name {
			case "missing root":
				delete(f.opts, "root")
			case "missing endpoint":
				maintenanceOK(t, os.Remove(filepath.Join(f.bus, "endpoint.json")))
			case "unallocated prefix":
				maintenanceOK(t, os.Remove(filepath.Join(f.root, ".agent-bus-test-allocation")))
			case "invalid prefix":
				t.Setenv("AGENT_BUS_TEST_UNIT_PREFIX", service.DefaultPrefix)
			case "missing stable lock":
				maintenanceOK(t, os.Remove(filepath.Join(f.bus, platform.StoreLockFile)))
			case "held store":
				f.holdStore(t)
			case "foreign unit":
				f.registered, f.state = true, service.Active
			case "foreign file":
				file := filepath.Join(f.config, "systemd", "user", f.name+".service")
				maintenanceOK(t, os.MkdirAll(filepath.Dir(file), 0700))
				maintenanceOK(t, platform.WriteAtomic(file, []byte("foreign unit"), 0600))
			}
			_, err := registerSuite(t.Context(), f.opts, nil)
			ref := assertReleaseRefusal(t, err, tc.code)
			if ref.Data != nil || len(f.mutations) != 0 {
				t.Fatal("registration refusal had unexpected data or manager mutations")
			}
			if _, err := os.Lstat(filepath.Join(f.root, "units")); !os.IsNotExist(err) {
				t.Fatal("registration refusal created a registry")
			}
			if tc.name == "missing stable lock" {
				if _, err := os.Lstat(filepath.Join(f.bus, platform.StoreLockFile)); !os.IsNotExist(err) {
					t.Fatal("register recreated the missing store lock")
				}
			}
		})
	}
}

func TestInstallLifecycleHandlers(t *testing.T) {
	beforeRemove, beforeRepair := removeHandler, repairHandler
	t.Cleanup(func() { removeHandler, repairHandler = beforeRemove, beforeRepair })
	handlers := Handlers()
	called := ""
	removeHandler = func(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		called = "remove:" + opts["root"]
		return contract.Result{Code: contract.CodeOK}, nil
	}
	repairHandler = func(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		called = "repair:" + opts["install-root"]
		return contract.Result{Code: contract.CodeOK}, nil
	}
	digest := strings.Repeat("a", 64)
	for _, tc := range []struct {
		args   string
		called string
		code   contract.Code
	}{
		{"remove", "", contract.CodeUsageInvalid},
		{"remove --root suite", "remove:suite", contract.CodeOK},
		{"remove --root suite --approve " + digest + " --yes", "remove:suite", contract.CodeOK},
		{"remove --root suite --yes", "", contract.CodeUsageInvalid},
		{"remove --root suite --approve " + digest, "", contract.CodeUsageInvalid},
		{"remove --root suite --approve malformed --yes", "", contract.CodeUsageInvalid},
		{"repair --install-root install", "repair:install", contract.CodeOK},
	} {
		t.Run(tc.args, func(t *testing.T) {
			called = ""
			var out bytes.Buffer
			exit := cli.MainWithHandlers(strings.Fields("install "+tc.args+" --json"), nil, &out, io.Discard, handlers)
			if exit != contract.ExitCode(tc.code) || called != tc.called {
				t.Fatal("unexpected exit or handler dispatch")
			}
		})
	}
}

func TestInstallLifecycleApprovalAndHelp(t *testing.T) {
	options, plan := approvedApply(t, "")
	root := options["install-root"]
	useApplyChild(t, applyFixtureChild)
	priorLinger := readStatusLinger
	readStatusLinger = func() (*service.LingerInfo, error) { return nil, nil }
	t.Cleanup(func() { readStatusLinger = priorLinger })
	handlers := Handlers()
	beforeRemove, beforeRepair := removeHandler, repairHandler
	t.Cleanup(func() { removeHandler, repairHandler = beforeRemove, beforeRepair })
	var calls []string
	removeHandler = func(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		calls = append(calls, opts["root"])
		return contract.Result{Code: contract.CodeOK}, nil
	}
	repairHandler = func(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		calls = append(calls, opts["install-root"])
		return contract.Result{Code: contract.CodeOK}, nil
	}
	run := func(command string, want contract.Code, flags ...string) []byte {
		t.Helper()
		args := append([]string{"install", command, "--install-root", root, "--json"}, flags...)
		var out bytes.Buffer
		exit := cli.MainWithHandlers(args, nil, &out, io.Discard, handlers)
		var reply struct {
			Code contract.Code
		}
		maintenanceOK(t, json.Unmarshal(out.Bytes(), &reply))
		if exit != contract.ExitCode(want) || reply.Code != want {
			t.Fatalf("%s returned exit %d and code %s, want %s", command, exit, reply.Code, want)
		}
		return out.Bytes()
	}
	source := []string{"--source", options["source"], "--sha256", options["sha256"]}
	run("verify", contract.CodeReleaseInvalid)
	run("apply", contract.CodeApprovalRequired, source...)
	assertApplyPointer(t, root, "")
	run("apply", contract.CodeOK, append(source, "--approve", options["approve"], "--yes")...)
	for _, command := range []string{"status", "verify"} {
		if raw := run(command, contract.CodeOK); !bytes.Contains(raw, []byte(`"release_id":"`+plan.Release.ID+`"`)) {
			t.Fatalf("%s did not report the installed release", command)
		}
	}
	run("rollback", contract.CodeNoPreviousRelease)
	for _, flags := range [][]string{
		{"--yes"}, {"--approve", options["approve"]}, {"--approve", "malformed", "--yes"},
	} {
		raw := run("remove", contract.CodeUsageInvalid, append([]string{"--root", root}, flags...)...)
		var reply struct {
			NextStep struct {
				Command string
			} `json:"next_step"`
		}
		maintenanceOK(t, json.Unmarshal(raw, &reply))
		if reply.NextStep.Command != "agent-bus install remove --help" || len(calls) != 0 {
			t.Fatal("invalid remove approval did not return help before dispatch")
		}
	}
	run("remove", contract.CodeOK, "--root", root, "--approve", options["approve"], "--yes")
	run("repair", contract.CodeOK)
	if len(calls) != 2 || calls[0] != root || calls[1] != root {
		t.Fatal("remove and repair did not use the call-time handlers")
	}
}
