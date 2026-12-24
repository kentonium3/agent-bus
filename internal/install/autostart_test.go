package install

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

type autostartReply struct {
	Code contract.Code `json:"code"`
	Data struct {
		Unit    *service.Record  `json:"unit"`
		Profile *json.RawMessage `json:"profile"`
		Reason  string           `json:"reason"`
	} `json:"data"`
	NextStep *struct {
		Command *string `json:"command"`
	} `json:"next_step"`
}

// autostartFixture is a scratch profile and install root. The service calls
// are fakes: no test reaches a real service manager or the account's linger state.
type autostartFixture struct {
	t                *testing.T
	root, exe        string
	env              service.Environment
	enables          int
	registered       *service.Record
	enableErr        error
	notice           bytes.Buffer
	withoutOperator  bool
	withoutInstalled bool
}

func (f *autostartFixture) start() {
	t := f.t
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("autostart units are Linux and macOS only")
	}
	opts, _ := installOptions(t)
	f.env = service.Environment{ConfigHome: os.Getenv("XDG_CONFIG_HOME"), StateHome: os.Getenv("XDG_STATE_HOME")}
	t.Setenv("HOME", t.TempDir())
	if !f.withoutOperator {
		runConfigure(t, opts, contract.CodeOK)
		local, err := cli.DefaultLocal()
		maintenanceOK(t, err)
		sum := sha256.Sum256([]byte("example trust root"))
		_, err = local.InstallOperator(cli.ProvisioningTuple{Origin: opts["origin"], Hat: opts["hat"], TrustRootSHA256: hex.EncodeToString(sum[:])}, "example-operator-bearer")
		maintenanceOK(t, err)
	}
	f.root = tempInstallRoot(t)
	f.exe = filepath.Join(f.root, currentPointer, installedBinaryName())
	if !f.withoutInstalled {
		maintenanceOK(t, os.Mkdir(filepath.Dir(f.exe), 0700))
		writeTestFile(t, f.exe, "#!/bin/sh\n", 0700)
	}
	priorEnable, priorDisable, priorNotice, priorManager := autostartEnable, autostartDisable, autostartNotice, controllerManager
	t.Cleanup(func() {
		autostartEnable, autostartDisable, autostartNotice, controllerManager = priorEnable, priorDisable, priorNotice, priorManager
	})
	autostartNotice = &f.notice
	controllerManager = func(string, service.Runner) (service.Manager, error) {
		return service.ForOS("linux", func(context.Context, string, []string, []string) ([]byte, int, error) {
			t.Error("the command called a service manager")
			return nil, 1, nil
		})
	}
	autostartEnable = func(_ context.Context, m service.Manager, root, exe string, env service.Environment) (*service.Record, bool, error) {
		f.enables++
		if f.enableErr != nil {
			return nil, false, f.enableErr
		}
		changed := f.registered == nil
		if changed {
			f.registered = &service.Record{SchemaVersion: 1, Unit: "agent-bus-autostart-0123456789ab", Manager: m.Name(),
				BusRoot: platform.ToContractPath(env.ConfigHome), InstallRoot: platform.ToContractPath(root),
				File: filepath.Join(root, "example.service"), Exec: exe, ContentSHA256: strings.Repeat("0", 64),
				RegisteredAt: contract.FormatTime(time.Now()), Kind: service.KindAutostart,
				Argv: [3]string{exe, "autostart", "run"}, Environment: env}
		}
		return f.registered, changed, nil
	}
	autostartDisable = func(_ context.Context, _ service.Manager, root string, env service.Environment) (*service.Record, error) {
		removed := f.registered
		f.registered = nil
		return removed, nil
	}
}

// run sends one command through the CLI grammar and its handler and checks
// the answer against the frozen response schema.
func (f *autostartFixture) run(verb string, want contract.Code, wantExit int) autostartReply {
	f.t.Helper()
	var out bytes.Buffer
	exit := cli.MainWithHandlers([]string{"autostart", verb, "--json", "--install-root", f.root}, nil, &out, &out, Handlers())
	pkg, findings := load.Load("../../docs/design/slice-6-contracts")
	if len(findings) != 0 {
		f.t.Fatal("could not load the frozen autostart schemas")
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli.autostart." + verb + ".response:1")
	maintenanceOK(f.t, err)
	doc, err := match.Decode(out.Bytes())
	maintenanceOK(f.t, err)
	if err := schema.Validate(doc); err != nil {
		f.t.Errorf("autostart %s: not the frozen response: %v\n%s", verb, err, &out)
	}
	var reply autostartReply
	maintenanceOK(f.t, json.Unmarshal(out.Bytes(), &reply))
	if reply.Code != want || exit != wantExit {
		f.t.Fatalf("autostart %s = %s with exit %d, want %s with exit %d\n%s", verb, reply.Code, exit, want, wantExit, &out)
	}
	return reply
}

// Risk: the unit names a release directory, or another profile's homes, so a
// later update leaves it running a stale binary or reconciling the wrong
// profile. Also guards the repeat answers: a second enable or disable must say
// unchanged, and disable must answer with no unit once none is registered.
func TestAutostartEnableDisable(t *testing.T) {
	f := &autostartFixture{t: t}
	f.start()
	unit := f.run("enable", contract.CodeOK, 0).Data.Unit
	if unit == nil || unit.Exec != filepath.Join(f.root, "current", installedBinaryName()) || unit.Argv[0] != unit.Exec || unit.Environment != f.env {
		t.Fatalf("enable registered %+v, want the current pointer binary and the profile %+v", unit, f.env)
	}
	if again := f.run("enable", contract.CodeUnchanged, 0).Data.Unit; again == nil || again.Unit != unit.Unit {
		t.Errorf("a repeated enable answered unit %+v, want the registered unit", again)
	}
	if removed := f.run("disable", contract.CodeOK, 0).Data.Unit; removed == nil || removed.Unit != unit.Unit {
		t.Errorf("disable answered unit %+v, want the removed unit", removed)
	}
	if none := f.run("disable", contract.CodeUnchanged, 0).Data.Unit; none != nil {
		t.Errorf("a repeated disable answered unit %+v, want none", none)
	}
}

// Risk: on Windows the commands change a file or hide where the work is
// tracked. Both must refuse unsupported, name agent-bus#254 and touch nothing.
func TestAutostartWindowsRefusal(t *testing.T) {
	f := &autostartFixture{t: t, withoutOperator: true}
	f.start()
	autostartEnable, autostartDisable = service.EnableAutostart, service.DisableAutostart
	controllerManager = func(string, service.Runner) (service.Manager, error) {
		return service.ForOS("windows", func(context.Context, string, []string, []string) ([]byte, int, error) {
			t.Error("the refusal called the service manager")
			return nil, 1, nil
		})
	}
	f.root = filepath.Join(filepath.Dir(f.root), "absent")
	for _, verb := range []string{"enable", "disable"} {
		f.notice.Reset()
		f.run(verb, contract.CodeUnsupported, 2)
		if !strings.Contains(f.notice.String(), "agent-bus#254") {
			t.Errorf("autostart %s notice %q does not name agent-bus#254", verb, &f.notice)
		}
	}
	requireMissing(t, f.root)
}

// Risk: enable registers a unit that can never do its work, or drops the
// remedy of a refusal it passes through.
func TestAutostartEnableRefusals(t *testing.T) {
	linger := contract.Refuse(contract.CodeServiceUnavailable).
		WithData(map[string]string{"manager": "systemd", "reason": "linger"}).WithCommand("loginctl enable-linger example")
	for name, tc := range map[string]struct {
		fixture autostartFixture
		code    contract.Code
		command string
		enables int
	}{
		"linger-off":  {autostartFixture{enableErr: linger}, contract.CodeServiceUnavailable, "loginctl enable-linger example", 1},
		"no-operator": {autostartFixture{withoutOperator: true}, contract.CodeCredentialMissing, "agent-bus autostart enable", 0},
		"no-install":  {autostartFixture{withoutInstalled: true}, contract.CodeUnsafeLocation, "", 0},
	} {
		t.Run(name, func(t *testing.T) {
			f := &tc.fixture
			f.t = t
			f.start()
			reply := f.run("enable", tc.code, 2)
			if got := reply.NextStep.Command; tc.command != "" && (got == nil || !strings.HasSuffix(*got, tc.command)) {
				t.Errorf("next step command %v, want %q", got, tc.command)
			}
			if f.enables != tc.enables || (name == "linger-off") != (reply.Data.Reason == "linger") || (name == "no-operator") != (reply.Data.Profile != nil) {
				t.Errorf("enable ran %d times with data %+v", f.enables, reply.Data)
			}
		})
	}
}
