package service

import (
	"bytes"
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	autostartExe         = "/fixture/current/agent-bus"
	autostartFixtureName = "agent-bus-autostart-2106b3b9b5c9"
	autostartFixtureRoot = "/example/install root"

	systemdAutostartGolden = `# Managed by agent-bus autostart enable. Changes are replaced by autostart enable.
[Unit]
Description=agent-bus seat autostart 2106b3b9b5c9
After=network-online.target

[Service]
Type=oneshot
RemainAfterExit=yes
KillMode=process
Environment="XDG_CONFIG_HOME=/example/profile/config"
Environment="XDG_STATE_HOME=/example/profile/state"
ExecStart="/fixture/current/agent-bus" "autostart" "run"
UMask=0077

[Install]
WantedBy=default.target
`
	launchdAutostartGolden = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>agent-bus-autostart-2106b3b9b5c9</string>
	<key>ProgramArguments</key>
	<array><string>/fixture/current/agent-bus</string><string>autostart</string><string>run</string></array>
	<key>EnvironmentVariables</key>
	<dict><key>XDG_CONFIG_HOME</key><string>/example/profile/config</string><key>XDG_STATE_HOME</key><string>/example/profile/state</string></dict>
	<key>RunAtLoad</key><true/>
	<key>AbandonProcessGroup</key><true/>
	<key>Umask</key><integer>63</integer>
	<key>StandardOutPath</key><string>/example/install root/logs/agent-bus-autostart-2106b3b9b5c9.log</string>
	<key>StandardErrorPath</key><string>/example/install root/logs/agent-bus-autostart-2106b3b9b5c9.log</string>
</dict>
</plist>
`
)

var autostartEnv = Environment{ConfigHome: "/example/profile/config", StateHome: "/example/profile/state"}

// lingerFixture points the linger check at a scratch account file.
func lingerFixture(t *testing.T, enabled bool) {
	t.Helper()
	setLingerFixture(t, "fixture-account:x:"+strconv.Itoa(os.Getuid())+":1000::/:/bin/sh\n")
	if enabled {
		writeServiceFixture(t, filepath.Join(lingerDir, "fixture-account"), nil)
	}
}

// autostartManager scripts exactly one enable, one repeated enable and one
// disable. Any stop, start, bootout or kickstart call fails the test.
func autostartManager(t *testing.T, goos string) (Manager, string) {
	t.Helper()
	// The unit file check refuses a linked path, and macOS links its
	// temporary folder, so the fixture home is the resolved path.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if goos == "darwin" {
		target := "gui/123/" + autostartFixtureName
		domain, enable := runnerStep{args: []string{"print", "gui/123"}}, runnerStep{args: []string{"enable", target}}
		m := fakeManager(t, goos, domain, runnerStep{[]string{"print", target}, "", 113}, enable,
			domain, enable, runnerStep{args: []string{"disable", target}})
		m.(*launchd).home = dir
		return m, m.(*launchd).file(autostartFixtureName)
	}
	config, unit := dir, autostartFixtureName+".service"
	probe := systemdStep("show-environment")
	probe.out = "XDG_CONFIG_HOME=" + config
	m := fakeManager(t, goos, probe, probe, systemdStep("daemon-reload"), systemdStep("enable", unit),
		probe, systemdStep("enable", unit), systemdStep("disable", unit), systemdStep("daemon-reload"))
	return m, filepath.Join(config, "systemd", "user", unit)
}

// autostartCycle enables twice and disables twice, and calls enabled while
// the unit is registered.
func autostartCycle(t *testing.T, goos, root string, enabled func(r Record, unit []byte)) {
	t.Helper()
	lingerFixture(t, true)
	m, file := autostartManager(t, goos)
	prepareUnitFileParent(t, file)
	ctx := context.Background()
	r, changed, err := EnableAutostart(ctx, m, root, autostartExe, autostartEnv)
	if err != nil || !changed || r.Unit != autostartFixtureName || r.File != file || r.Manager != m.Name() {
		t.Fatalf("first enable did not register the unit: %v", err)
	}
	unit, err := os.ReadFile(file)
	if err != nil {
		t.Fatal("enable did not publish the unit file")
	}
	again, changed, err := EnableAutostart(ctx, m, root, autostartExe, autostartEnv)
	if err != nil || changed || *again != *r {
		t.Fatalf("second enable was not unchanged: %v", err)
	}
	if got, err := LookupAutostart(root, autostartEnv); err != nil || got == nil || *got != *r {
		t.Fatal("the profile's autostart record was not found")
	}
	enabled(*r, unit)
	removed, err := DisableAutostart(ctx, m, root, autostartEnv)
	if err != nil || removed == nil || *removed != *r {
		t.Fatalf("disable did not return the removed record: %v", err)
	}
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Fatal("disable left the unit file")
	}
	if got, err := LookupAutostart(root, autostartEnv); err != nil || got != nil {
		t.Fatal("disable left the record")
	}
	// The fake manager fails on any further call.
	if removed, err := DisableAutostart(ctx, m, root, autostartEnv); err != nil || removed != nil {
		t.Fatal("second disable was not unchanged")
	}
}

// assertAutostartUnsupported checks the Windows refusal. The manager's runner
// fails the test on any call.
func assertAutostartUnsupported(t *testing.T, root string) {
	t.Helper()
	m := testManager(t, "windows", func(context.Context, string, []string, []string) ([]byte, int, error) {
		t.Fatal("a refused autostart command called the manager")
		return nil, 0, nil
	})
	_, changed, enableErr := EnableAutostart(context.Background(), m, root, autostartExe, autostartEnv)
	removed, disableErr := DisableAutostart(context.Background(), m, root, autostartEnv)
	_, renderErr := Render("windows", Unit{Kind: KindAutostart, Name: autostartFixtureName, Exe: autostartExe, Environment: autostartEnv})
	for _, err := range []error{enableErr, disableErr, renderErr} {
		assertManagerRefusal(t, err, contract.CodeUnsupported, nil)
		if !strings.Contains(err.Error(), "agent-bus#254") {
			t.Fatal("the Windows refusal does not name agent-bus#254")
		}
	}
	if changed || removed != nil {
		t.Fatal("a refused autostart command reported a change")
	}
}

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("read fixture file")
	}
	return raw
}

// TestAutostartUnitRendering guards the frozen entry-autostart-unit vector
// (FR-001..FR-003). The risk is a unit that kills the seats it started when
// the one-shot exits (KillMode, AbandonProcessGroup), that starts another
// profile, or that is written where autostart cannot work (no lingering, Windows).
func TestAutostartUnitRendering(t *testing.T) {
	unsetTestPrefix(t)
	for name, tc := range map[string]struct{ goos, golden string }{
		"systemd": {"linux", systemdAutostartGolden},
		"launchd": {"darwin", launchdAutostartGolden},
	} {
		t.Run(name, func(t *testing.T) {
			u := Unit{Kind: KindAutostart, Name: autostartFixtureName, Exe: autostartExe, InstallRoot: autostartFixtureRoot, Environment: autostartEnv}
			if tc.goos == "darwin" {
				u.Log = autostartFixtureRoot + "/logs/" + autostartFixtureName + ".log"
			}
			if got := renderForTest(t, tc.goos, u); string(got) != tc.golden {
				t.Fatalf("autostart unit differs from its golden:\n%s", got)
			}
			if !u.sameCommand(autostartExe, []string{"autostart", "run"}) || u.sameCommand(autostartExe, []string{"controller", "run", "--root", "/example/bus"}) {
				t.Fatal("an autostart unit must be compared on its own argv")
			}
			if runtime.GOOS == "windows" {
				// A native Windows record cannot hold a POSIX executable, and
				// Windows hosts only refuse (case "windows").
				return
			}
			root := serviceRoot(t)
			autostartCycle(t, tc.goos, root, func(r Record, unit []byte) {
				if want := strings.ReplaceAll(tc.golden, autostartFixtureRoot, root); string(unit) != want {
					t.Fatalf("published unit differs from the golden:\n%s", unit)
				}
				var wire map[string]any
				if err := json.Unmarshal(readFixture(t, filepath.Join(root, "units", r.Unit+".json")), &wire); err != nil {
					t.Fatal("autostart record is not JSON")
				}
				argv, _ := wire["argv"].([]any)
				env, _ := wire["environment"].(map[string]any)
				if wire["kind"] != "autostart" || !slices.Equal(argv, []any{autostartExe, "autostart", "run"}) || len(env) != 2 ||
					env["XDG_CONFIG_HOME"] != autostartEnv.ConfigHome || env["XDG_STATE_HOME"] != autostartEnv.StateHome {
					t.Fatalf("autostart record lacks its kind, argv or environment: %v", wire)
				}
			})
		})
	}
	t.Run("linger", func(t *testing.T) {
		lingerFixture(t, false)
		root := serviceRoot(t)
		// No manager step is scripted: the refusal comes before any call.
		_, changed, err := EnableAutostart(context.Background(), fakeManager(t, "linux"), root, autostartExe, autostartEnv)
		assertManagerRefusal(t, err, contract.CodeServiceUnavailable, map[string]string{"manager": "systemd", "reason": "linger"})
		if refusal := err.(*contract.Refusal); changed || refusal.Command != "loginctl enable-linger fixture-account" {
			t.Fatal("the lingering refusal does not carry its remedy")
		}
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Fatal("the lingering refusal wrote into the install root")
		}
	})
	t.Run("windows", func(t *testing.T) {
		root := serviceRoot(t)
		assertAutostartUnsupported(t, root)
		// The frozen refusal message is catalogue text with no member for the
		// issue, so the vector reads agent-bus#254 from the candidate's stderr
		// (D125). Only a candidate on Windows refuses; elsewhere it would act.
		if candidate := os.Getenv("AGENT_BUS_SEAT_CANDIDATE"); candidate != "" && runtime.GOOS == "windows" {
			for _, verb := range []string{"enable", "disable"} {
				var stdout, stderr bytes.Buffer
				cmd := exec.Command(candidate, "autostart", verb, "--json", "--install-root", filepath.Join(root, "absent"))
				cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+filepath.Join(root, "absent-config"), "XDG_STATE_HOME="+filepath.Join(root, "absent-state"))
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				exit, _ := errors.AsType[*exec.ExitError](cmd.Run())
				if exit == nil || exit.ExitCode() != 2 || !strings.Contains(stdout.String(), `"code":"unsupported"`) || !strings.Contains(stderr.String(), "agent-bus#254") {
					t.Fatalf("autostart %s: stdout %s, stderr %s; want unsupported, exit 2 and agent-bus#254 on stderr", verb, &stdout, &stderr)
				}
			}
		}
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Fatal("the Windows refusal created a file")
		}
	})
	t.Run("controller", func(t *testing.T) {
		root := serviceRoot(t)
		bus := filepath.Join(root, "bus")
		controller := unitRecord(t, root, bus)
		writeServiceFixture(t, controller.File, []byte("controller unit fixture"))
		if err := WriteRecord(root, controller); err != nil {
			t.Fatal("write controller record")
		}
		recordFile := filepath.Join(root, "units", controller.Unit+".json")
		record, unit := readFixture(t, recordFile), readFixture(t, controller.File)
		check := func() {
			t.Helper()
			if !bytes.Equal(readFixture(t, recordFile), record) || !bytes.Equal(readFixture(t, controller.File), unit) {
				t.Fatal("autostart changed the controller record or unit file")
			}
			if got, err := Lookup(root, bus); err != nil || got == nil || *got != controller {
				t.Fatal("autostart changed the controller lookup")
			}
			if got, err := List(root); err != nil || !slices.Equal(got, []Record{controller}) {
				t.Fatal("the controller listing must hold exactly the controller")
			}
			if !SameCommand(controller.Exec, []string{"controller", "run", "--root", bus}, controller.Exec, bus) {
				t.Fatal("autostart changed the controller ownership comparison")
			}
		}
		if runtime.GOOS == "windows" {
			assertAutostartUnsupported(t, root)
		} else {
			autostartCycle(t, "linux", root, func(Record, []byte) { check() })
		}
		check()
	})
}

// TestAutostartKindControllerRatchet guards FR-004. The risk is that the new
// kind changes a controller name, unit, record or ownership comparison, or
// makes an existing controller record unreadable after an update, which would
// lose the controller's registration.
func TestAutostartKindControllerRatchet(t *testing.T) {
	unsetTestPrefix(t)
	const busPath, unitName = "/example/bus root", "agent-bus-controller-02f6032c5e2f"
	if name, err := UnitName(DefaultPrefix, busPath); err != nil || name != unitName {
		t.Fatalf("controller name changed: %q", name)
	}
	if _, err := ParseKind("seat"); err == nil {
		t.Fatal("an unknown kind was accepted")
	}
	module, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	golden := readFixture(t, filepath.Join(module, "docs", "design", "slice-6-contracts", "units", "systemd.service"))
	u := Unit{Name: unitName, Exe: "/example/install root/current/agent-bus", BusRoot: busPath, InstallRoot: "/example/install root"}
	for _, kind := range []Kind{"", KindController} {
		u.Kind = kind
		if got := renderForTest(t, "linux", u); !bytes.Equal(got, golden) {
			t.Fatalf("controller unit of kind %q differs from the frozen golden", kind)
		}
	}
	u.Kind = "seat"
	if _, err := Render("linux", u); err == nil {
		t.Fatal("a unit of an unknown kind was rendered")
	}
	if !SameCommand("/exe", []string{"controller", "run", "--root", busPath}, "/exe", busPath) ||
		SameCommand("/exe", []string{"autostart", "run"}, "/exe", busPath) {
		t.Fatal("controller ownership comparison changed")
	}

	// A record as written before the kind existed: this member order, no kind.
	root := serviceRoot(t)
	bus := filepath.Join(root, "bus")
	record := unitRecord(t, root, bus)
	old := fmt.Sprintf(`{"schema_version":1,"unit":%q,"manager":"systemd","bus_root":%q,"install_root":%q,"exec":%q,"registered_at":%q,"file":%q,"content_sha256":%q}`,
		record.Unit, record.BusRoot, record.InstallRoot, record.Exec, record.RegisteredAt, record.File, record.ContentSHA256)
	dir, err := PrepareRecordDir(root)
	if err != nil {
		t.Fatal("create units directory")
	}
	dir.Close()
	recordFile := filepath.Join(root, "units", record.Unit+".json")
	member := func(extra string) string { return strings.TrimSuffix(old, "}") + "," + extra + "}" }
	for _, tc := range []struct {
		name, raw string
		valid     bool
	}{
		{"no kind", old, true},
		{"explicit controller kind", member(`"kind":"controller"`), true},
		{"unknown kind", member(`"kind":"seat"`), false},
		{"autostart kind under a controller name", member(`"kind":"autostart"`), false},
		{"controller with argv", member(fmt.Sprintf(`"argv":[%q,"autostart","run"]`, record.Exec)), false},
		{"controller with environment", member(`"environment":{"XDG_CONFIG_HOME":"/example/a","XDG_STATE_HOME":"/example/b"}`), false},
	} {
		writeServiceFixture(t, recordFile, []byte(tc.raw))
		got, err := ReadRecord(root, record.Unit)
		if valid := err == nil && got != nil; valid != tc.valid {
			t.Fatalf("%s: record validity is %v", tc.name, valid)
		}
	}
	writeServiceFixture(t, recordFile, []byte(old))
	got, err := ReadRecord(root, record.Unit)
	if err != nil || got == nil || *got != record {
		t.Fatal("a controller record without a kind no longer reads back")
	}
	if raw, err := json.Marshal(*got); err != nil || string(raw) != old {
		t.Fatalf("controller record bytes changed: %s", raw)
	}

	// Controller listings validate an autostart record and then skip it.
	autostart := Record{
		SchemaVersion: 1, Unit: autostartFixtureName, Manager: "systemd", BusRoot: platform.ToContractPath(root),
		InstallRoot: platform.ToContractPath(root), File: filepath.Join(root, "autostart.unit"), Exec: record.Exec,
		ContentSHA256: strings.Repeat("b", 64), RegisteredAt: fixtureTimestamp, Kind: KindAutostart,
		Argv: [3]string{record.Exec, "autostart", "run"}, Environment: autostartEnv,
	}
	if err := WriteRecord(root, autostart); err != nil {
		t.Fatal("write autostart record")
	}
	var untrusted []string
	inventory := func() ([]Record, error, []string) {
		t.Helper()
		untrusted = nil
		records, listErr := List(root)
		roots, err := RegisteredBusRoots(root, func(path string) { untrusted = append(untrusted, path) })
		if err != nil {
			t.Fatal("read the registered bus roots")
		}
		return records, listErr, roots
	}
	if records, err, roots := inventory(); err != nil || !slices.Equal(records, []Record{record}) || !slices.Equal(roots, []string{bus}) || untrusted != nil {
		t.Fatal("controller listings must hold exactly the controller")
	}
	// A corrupt autostart record is still reported, not skipped.
	autostartFile := filepath.Join(root, "units", autostartFixtureName+".json")
	writeServiceFixture(t, autostartFile, []byte(`{"schema_version":1,"kind":"autostart"}`))
	if _, err, roots := inventory(); err == nil || !slices.Equal(roots, []string{bus}) || !slices.Equal(untrusted, []string{autostartFile}) {
		t.Fatal("a corrupt autostart record was not reported")
	}
}
