package run

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

const (
	hostedBaseEnv = "AGENT_BUS_4C_BASE_BIN"
	// hostedBaseProject is the project fixture whose export states its
	// timers, limits and capacities, as binaries before the settings file read it.
	hostedBaseProject = "format4-project"
	hostedRecord      = "root/hosted-feature.json"
)

func init() {
	for _, entry := range []registration{
		{"hosted_base_seed", withProviderArgs(handleHostedBaseSeed), managedOnly},
		{"hosted_reopen", withProviderArgs(handleHostedReopen), managedOnly},
		{"hosted_workspace_approve", withProviderArgs(handleHostedWorkspace), managedOnly},
		{"hosted_fixture", withProviderArgs(handleHostedFixture), managedOnly},
		{"hosted_store", withProviderArgs(handleHostedStore), managedOnly},
		{"hosted_lock", withProviderArgs(handleHostedLock), managedOnly},
		{"hosted_status_assert", withProviderArgs(handleHostedStatus), managedOnly},
		{"hosted_create_check", handleHostedCreateCheck, hostedCreateSupport},
	} {
		register(entry)
	}
}

type hostedFixtureState struct {
	base             atomic.Pointer[string]
	switchedDigests  map[string][]byte
	deliveryDigest   []byte
	continuityDigest []byte
	otherSuiteDigest []byte
}

func (x *executor) hostedState() *hostedFixtureState {
	return x.state("hosted.fixture", func() any { return new(hostedFixtureState) }).(*hostedFixtureState)
}

func hostedReopenID(id string) bool {
	return id == "hc-seat-configure-reopen" || id == "hc-status-reopen"
}

func (x *executor) hostedBinary(path string) string {
	if path == x.cli && hostedReopenID(x.vectorID) {
		if base := x.hostedState().base.Load(); base != nil {
			return *base
		}
	}
	return path
}

func hostedBasePath(candidate, input string) (string, error) {
	if input == "" {
		return "", errors.New("hosted base fixture requires " + hostedBaseEnv)
	}
	base, err := filepath.Abs(input)
	if err != nil {
		return "", errors.New("cannot resolve hosted base fixture binary")
	}
	info, err := os.Stat(base)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return "", errors.New("hosted base fixture binary must be an executable regular file")
	}
	current, err := os.Stat(candidate)
	if err != nil || os.SameFile(info, current) {
		return "", errors.New("hosted base fixture requires a distinct candidate executable")
	}
	return base, nil
}

func handleHostedBaseSeed(ctx context.Context, x *executor, _ struct{}) error {
	if !hostedReopenID(x.vectorID) {
		return errors.New("hosted base fixture is reserved for the reopen vectors")
	}
	base, err := hostedBasePath(x.cli, os.Getenv(hostedBaseEnv))
	if err != nil {
		return err
	}
	if format, err := probeCurrentFormat(ctx, base, os.RemoveAll); err != nil || format != 3 {
		return errors.New("hosted base fixture requires a genuine format-3 executable")
	}
	pkg, findings := load.Load(x.pkgRoot)
	if len(findings) != 0 {
		return errors.New("cannot load hosted base fixture package")
	}
	chain, err := FixtureChain(pkg, "team_cli")
	if err != nil {
		return errors.New("cannot load hosted base team's fixtures")
	}
	// The base binary reads the policy export as it was before the settings
	// file, so it gets the project fixture written for a historical binary.
	for i, fixture := range chain {
		if fixture.Name == "project" {
			if chain[i] = pkg.Fixtures[hostedBaseProject]; chain[i] == nil {
				return errors.New("cannot load hosted base project fixture")
			}
		}
	}
	if !x.hostedState().base.CompareAndSwap(nil, &base) {
		return errors.New("hosted base fixture already selected")
	}
	for _, fixture := range chain {
		if err := x.runFixture(ctx, fixture); err != nil {
			return fmt.Errorf("hosted base setup: %w", err)
		}
	}
	return nil
}

func handleHostedReopen(ctx context.Context, x *executor, _ struct{}) error {
	if !hostedReopenID(x.vectorID) {
		return errors.New("hosted reopen fixture requires a reopen vector")
	}
	if err := x.stopServer(); err != nil {
		return err
	}
	base := &x.hostedState().base
	seeded := base.Load() != nil
	if seeded && x.clock.wire != "" {
		// Begin logical time at the wall-time handoff and reschedule the
		// base fixture's heartbeats on the candidate clock.
		if err := x.resumeHostedClock(); err != nil {
			return err
		}
	}
	base.Store(nil)
	if seeded {
		// The format-3 base store needs the candidate's offline cutover first.
		cmd, err := x.command(ctx, "operator", []string{"controller", "migrate", "--root", x.vars.storedString("root"), "--json"}, nil)
		if err != nil {
			return err
		}
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("hosted reopen migration: %w", err)
		}
	}
	x.closeHTTP()
	return x.startServer(ctx)
}

func (x *executor) resumeHostedClock() error {
	x.heartbeatMu.Lock()
	defer x.heartbeatMu.Unlock()
	at := time.Now().UTC().Truncate(time.Millisecond)
	if err := x.clock.move(at); err != nil {
		return err
	}
	for actor, h := range x.heartbeats {
		x.stopHeartbeatLocked(actor)
		x.heartbeats[actor] = heartbeat{args: h.args, every: h.every, next: at.Add(h.every)}
	}
	return nil
}

func handleHostedWorkspace(ctx context.Context, x *executor, args struct{ Command string }) error {
	if x.vectorID != "hc-seat-configure-reopen" {
		return errors.New("workspace approval fixture requires the hosted seat reopen vector")
	}
	// Only the exact command shape from the choice may be replayed. The vector
	// also compares the command including both saved pair operands.
	argv := strings.Fields(args.Command)
	if len(argv) != 17 || !slices.Equal(argv[:3], []string{"agent-bus", "seat", "configure"}) ||
		!slices.Equal([]string{argv[3], argv[5], argv[7], argv[9], argv[11], argv[13], argv[15]},
			[]string{"--seat", "--project", "--role", "--machine", "--backend", "--provider", "--workspace"}) ||
		argv[12] != "hosted" || (argv[14] != "claude_code" && argv[14] != "codex") ||
		argv[16] != "<workspace>" {
		return errors.New("invalid hosted workspace approval command")
	}
	argv[16] = x.vars.storedString("workspace.dir")
	result, err := x.runCLI(ctx, &model.CLIStep{Actor: "operator", Argv: append(argv, "--json")}, "")
	if err != nil || result.Exit != 0 {
		return errors.New("hosted workspace approval command failed")
	}
	if err := x.schemas("urn:agent-bus:contract:cli.seat.configure.response:1", result.Stdout); err != nil {
		return err
	}
	var output struct {
		Code string
		Data struct {
			Seat struct{ ID, Backend, Provider, Workspace string }
		}
	}
	if json.Unmarshal(result.Stdout, &output) != nil || output.Code != "ok" || output.Data.Seat.ID != argv[4] ||
		output.Data.Seat.Backend != argv[12] || output.Data.Seat.Provider != argv[14] || output.Data.Seat.Workspace != argv[16] {
		return errors.New("workspace approval failed to preserve the hosted pair")
	}
	return nil
}

type hostedFixtureArgs struct{ Kind string }

func handleHostedFixture(ctx context.Context, x *executor, args hostedFixtureArgs) error {
	if !strings.HasPrefix(x.vectorID, "hc-") {
		return errors.New("hosted fixture requires a hosted vector")
	}
	switch args.Kind {
	case "target":
		return x.makeHostedTarget()
	case "unpaired_environment":
		return x.hostedUnpairedEnvironment()
	case "legacy_readiness":
		return x.hostedLegacyReadiness(ctx)
	case "seed_other_suite", "assert_other_suite":
		return x.hostedOtherSuite(ctx, args.Kind == "seed_other_suite")
	case "distinct_launch_owner":
		if x.vectorID != "hc-switch-unsafe" {
			return errors.New("distinct launch ownership requires the unsafe hosted vector")
		}
		return x.checkHostedOwnership(ctx)
	case "interrupt_before_publication", "interrupt_after_publication":
		return x.interruptHostedPublication(ctx, args.Kind)
	case "seed_thread":
		return x.seedHostedSwitchThread(ctx)
	case "monitor_child":
		if x.vectorID != "hc-hosted-preflight" {
			return errors.New("hosted child monitor requires the closed admission vector")
		}
		return x.monitorHostedChild()
	case "assert_no_invocations":
		for _, log := range []string{"hosted-target/child-invocations", "hosted-target/invocations"} {
			if data, err := x.workspace.ReadFile(log); err != nil || len(data) != 0 {
				return errors.New("hosted admission invoked the child or T3")
			}
		}
		if x.vectorID == "hc-hosted-preflight" && x.server != nil {
			for _, line := range bytes.Split(x.server.stderr.snapshot(), []byte("\n")) {
				var entry struct{ Component, Event, Operation, Status string }
				if json.Unmarshal(line, &entry) == nil && entry.Component == "api" && entry.Event == "request" &&
					entry.Operation == "seat.start" && entry.Status == "ok" {
					return errors.New("refused hosted admission logged a successful seat.start")
				}
			}
		}
		return nil
	case "unsafe_program_mode":
		return x.workspace.Chmod("hosted-target/t3", 0777)
	case "safe_program_mode":
		return x.workspace.Chmod("hosted-target/t3", 0700)
	case "unsafe_record":
		return x.workspace.Chmod(hostedRecord, 0666)
	case "safe_record":
		return x.workspace.Chmod(hostedRecord, 0600)
	case "hide_record_contents":
		return x.workspace.Chmod(hostedRecord, 0000)
	case "corrupt_record":
		return x.workspace.WriteFile(hostedRecord, []byte("{\n"), 0600)
	case "replace_program", "replace_home", "replace_record":
		rel := map[string]string{
			"replace_program": "hosted-target/t3",
			"replace_home":    "hosted-target/home",
			"replace_record":  hostedRecord,
		}[args.Kind]
		if err := x.workspace.Rename(rel, rel+".saved"); err != nil {
			return err
		}
		return x.workspace.Symlink(filepath.Base(rel)+".saved", rel)
	case "restore_program", "restore_home", "restore_record":
		rel := map[string]string{
			"restore_program": "hosted-target/t3",
			"restore_home":    "hosted-target/home",
			"restore_record":  hostedRecord,
		}[args.Kind]
		if err := x.workspace.Remove(rel); err != nil {
			return err
		}
		return x.workspace.Rename(rel+".saved", rel)
	default:
		return errors.New("unknown hosted fixture operation")
	}
}

func (x *executor) hostedUnpairedEnvironment() error {
	if x.vectorID != "hc-hosted-re-pair-required" || x.serverRunning() {
		return errors.New("unpaired environment requires the stopped re-pair vector")
	}
	const runtimeDir = "hosted-target/home/userdata"
	if err := x.workspace.Mkdir(runtimeDir, 0700); err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.New("cannot allocate hosted descriptor listener")
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/.well-known/t3/environment" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"environmentId":"example-environment"}`))
	}))
	server.Listener = listener
	server.Start()
	x.cleanup(func() error { server.Close(); return nil })
	body := fmt.Appendf(nil, `{"version":1,"pid":%d,"origin":%q}`, os.Getpid(), server.URL)
	if err := x.workspace.WriteFile(runtimeDir+"/server-runtime.json", body, 0600); err != nil {
		return err
	}
	return nil
}

func (x *executor) makeHostedTarget() error {
	for _, dir := range []string{"hosted-target", "hosted-target/home"} {
		if err := x.workspace.Mkdir(dir, 0700); err != nil {
			return errors.New("cannot create hosted target fixture")
		}
	}
	// Record every invocation, even an unsupported command.
	const program = `#!/bin/sh
set -eu
printf 'call\n' >> "${0%/*}/invocations"
exit 2
`
	if err := x.workspace.WriteFile("hosted-target/t3", []byte(program), 0700); err != nil {
		return errors.New("cannot create hosted target program")
	}
	for _, log := range []string{"hosted-target/child-invocations", "hosted-target/invocations"} {
		if err := x.workspace.WriteFile(log, nil, 0600); err != nil {
			return errors.New("cannot create hosted invocation log")
		}
	}
	if err := x.bind("hosted.program", filepath.Join(x.tmp, "hosted-target", "t3")); err != nil {
		return err
	}
	return x.bind("hosted.home", filepath.Join(x.tmp, "hosted-target", "home"))
}

// The configured adapter catches any attempt to cross the account switch.
func (x *executor) monitorHostedChild() error {
	account, err := launcher.ResolveLaunchAccount(nil, true)
	if err != nil {
		return errors.New("hosted child monitor requires a named effective user")
	}
	const switcher = `#!/bin/sh
printf 'call\n' >> "${0%/*}/child-invocations"
exit 2
`
	const path = "hosted-target/switch"
	if err := x.workspace.WriteFile(path, []byte(switcher), 0700); err != nil {
		return errors.New("cannot write hosted child monitor")
	}
	if err := x.updateClient("operator", "account_switch_program", filepath.Join(x.tmp, path)); err != nil {
		return err
	}
	return x.updateClient("operator", "launch_account", account.Username)
}

func handleHostedLock(ctx context.Context, x *executor, _ struct{}) error {
	if x.vectorID != "hc-switch-refused" {
		return errors.New("hosted lock fixture requires the switch refusal vector")
	}
	operator, err := x.actor("operator")
	if err != nil {
		return err
	}
	// Use the same provisioned suite in a test server with a target-check gate.
	if err := x.stopServer(); err != nil {
		return err
	}
	if err := x.runHostedTest(ctx, "cmd/agent-bus", "TestHostedSwitchFenceVector", x.vectorID,
		[]string{"AGENT_BUS_4C_FENCE_ROOT=" + x.vars.storedString("root"),
			"XDG_CONFIG_HOME=" + operator.config, "XDG_STATE_HOME=" + operator.state}, nil,
		"switch-holds-fence", "admission-holds-fence"); err != nil {
		return err
	}
	return x.startServer(ctx)
}

type hostedStatusArgs struct {
	Setting, Source, Health string
	Disabled                bool
}

func handleHostedStatus(ctx context.Context, x *executor, args hostedStatusArgs) error {
	if x.vectorID != "hc-status-reopen" {
		return errors.New("hosted status assertion requires the status reopen vector")
	}
	pkg, findings := load.Load(filepath.Join(x.pkgRoot, "..", "slice-5-contracts"))
	if len(findings) != 0 {
		return errors.New("cannot load Slice 5 status schemas")
	}
	check := newSchemaCheck(pkg)
	response, err := x.sendHTTP(ctx, &model.HTTPStep{Actor: "operator", Method: http.MethodGet,
		Path: "/v1/controller/status", Auth: json.RawMessage(`{"bearer":"operator.bearer"}`)}, "", false)
	if err != nil || response.Status != http.StatusOK {
		return errors.New("hosted HTTP status did not succeed")
	}
	cli, err := x.runCLI(ctx, &model.CLIStep{Actor: "operator", Argv: []string{"agent-bus", "controller", "status",
		"--root", x.vars.storedString("root"), "--json"}}, "")
	if err != nil || cli.Exit != 0 {
		return errors.New("hosted CLI status did not succeed")
	}
	for _, instance := range []struct {
		schema string
		body   []byte
	}{
		{"urn:agent-bus:contract:op.controller.status.response:1", response.Body},
		{"urn:agent-bus:contract:cli.controller.status.response:1", cli.Stdout},
	} {
		if err := check(instance.schema, instance.body); err != nil {
			return errors.New("hosted status violates its frozen response schema")
		}
		if err := checkHostedStatus(instance.body, args, x.vars.currentFormat); err != nil {
			return err
		}
	}
	if args.Disabled {
		return x.checkHostedDisabledLog(check)
	}
	return nil
}

func checkHostedStatus(body []byte, args hostedStatusArgs, current json.Number) error {
	var doc struct {
		Data struct {
			Hosted   json.RawMessage `json:"hosted_backend"`
			Counters map[string]uint64
			Store    struct {
				Version int `json:"format"`
				Binary  int `json:"binary_format"`
			}
		}
	}
	if json.Unmarshal(body, &doc) != nil || json.Number(strconv.Itoa(doc.Data.Store.Version)) != current ||
		doc.Data.Store.Binary != doc.Data.Store.Version {
		return errors.New("hosted status did not report a current-format suite")
	}
	if args.Setting == "" {
		if len(doc.Data.Hosted) != 0 {
			return errors.New("unconfigured suite must omit hosted_backend")
		}
	} else {
		want := map[string]string{"setting": args.Setting, "source": args.Source, "health": args.Health}
		got := make(map[string]string)
		if json.Unmarshal(doc.Data.Hosted, &got) != nil || len(got) != len(want) ||
			got["setting"] != want["setting"] || got["source"] != want["source"] || got["health"] != want["health"] {
			return errors.New("hosted status projection differs")
		}
	}
	if args.Disabled && doc.Data.Counters["codes.disabled"] == 0 {
		return errors.New("hosted status did not count disabled")
	}
	return nil
}

func (x *executor) checkHostedDisabledLog(check schemaCheck) error {
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if x.server == nil {
		return errors.New("hosted status log has no managed server")
	}
	for _, line := range bytes.Split(x.server.stderr.snapshot(), []byte("\n")) {
		var event struct{ Code, Operation string }
		if json.Unmarshal(line, &event) == nil && event.Code == "disabled" && event.Operation == "seat.start" {
			if check(logLineSchema, line) != nil {
				return errors.New("disabled log violates the frozen log schema")
			}
			return nil
		}
	}
	return errors.New("disabled seat.start was absent from the server log")
}

// The callers select fixed, test-only entry points. Never run a command or
// select a package from an arbitrary vector operand.
func (x *executor) runHostedTest(ctx context.Context, pkg, test, subtest string, fixtureEnv, argv []string, controls ...string) error {
	if argv == nil {
		argv = []string{"test", "-json", "-count=1", "-run", "^" + test + "$/^" + subtest + "$", "./" + pkg}
	}
	root, err := load.FindModuleRoot(x.pkgRoot)
	if err != nil {
		return errors.New("cannot locate hosted test driver module")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		return errors.New("hosted test driver requires the local Go toolchain")
	}
	cmd := exec.CommandContext(ctx, goTool, argv...)
	cmd.Dir = root
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GOWORK=off",
		"GOTELEMETRY=off", "GOVCS=*:off", "HOME=" + x.tmp}
	cmd.Env = append(cmd.Env, fixtureEnv...)
	cache, _ := os.UserCacheDir()
	home, _ := os.UserHomeDir()
	for key, fallback := range map[string]string{"GOCACHE": filepath.Join(cache, "go-build"), "GOMODCACHE": filepath.Join(home, "go", "pkg", "mod"), "GOROOT": ""} {
		if value := os.Getenv(key); value != "" {
			cmd.Env = append(cmd.Env, key+"="+value)
		} else if filepath.IsAbs(fallback) {
			cmd.Env = append(cmd.Env, key+"="+fallback)
		}
	}
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("hosted test driver %s/%s invocation failed", test, subtest)
	}
	const module = "github.com/kentonium3/agent-bus/"
	name := strings.TrimSuffix(test+"/"+subtest, "/")
	for _, control := range append([]string{""}, controls...) {
		selected := strings.TrimSuffix(name+"/"+control, "/")
		if err := checkHostedTest(output, module+pkg, selected); err != nil {
			return err
		}
	}
	return nil
}

func checkHostedTest(output []byte, testPackage, name string) error {
	var ran, passed, packagePassed bool
	for _, line := range bytes.Split(bytes.TrimSpace(output), []byte("\n")) {
		var event struct{ Action, Test, Package string }
		if json.Unmarshal(line, &event) != nil {
			return errors.New("hosted test driver returned invalid test events")
		}
		if event.Package != testPackage {
			continue
		}
		if event.Test == "" && event.Action == "pass" {
			packagePassed = true
		}
		if event.Test != name {
			continue
		}
		switch event.Action {
		case "run":
			ran = true
		case "pass":
			passed = ran
		case "skip", "fail":
			return fmt.Errorf("hosted test driver %s did not pass", name)
		}
	}
	if !ran || !passed || !packagePassed {
		return fmt.Errorf("hosted test driver did not run and pass %s", name)
	}
	return nil
}

func (x *executor) checkHostedOwnership(ctx context.Context) error {
	// The test-only binding supplies the launch UID and an observed owner for
	// this fixture without chown or switching OS accounts. Keep the suite's
	// actual owner, start with the distinct launch UID as the program owner,
	// then change only the program owner to the suite UID. Each refusal must
	// prove redaction and an unchanged invocation count around that request.
	owner := os.Geteuid()
	if owner < 0 {
		return errors.New("hosted ownership fixture requires a POSIX suite owner")
	}
	return x.runHostedTest(ctx, "cmd/agent-bus", "TestHostedOwnershipVector", "hc-switch-unsafe", []string{
		"AGENT_BUS_4C_SUITE_UID=" + strconv.Itoa(owner),
		"AGENT_BUS_4C_LAUNCH_UID=" + strconv.Itoa(owner+1),
		"AGENT_BUS_4C_PROGRAM=" + x.vars.storedString("hosted.program"),
		"AGENT_BUS_4C_HOME=" + x.vars.storedString("hosted.home"),
	}, nil, "safe-control", "configure", "cli-start", "raw-http")
}

func (x *executor) interruptHostedPublication(ctx context.Context, kind string) error {
	if x.vectorID != "hc-switch-refused" {
		return errors.New("publication interruption requires the hosted switch refusal vector")
	}
	readRecord := func() (map[string]any, error) {
		info, err := x.workspace.Lstat(hostedRecord)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
			return nil, errors.New("hosted switch did not preserve a protected record")
		}
		data, err := x.workspace.ReadFile(hostedRecord)
		if err != nil || x.schemas("urn:agent-bus:contract:local.hosted-feature:1", data) != nil {
			return nil, errors.New("hosted switch did not preserve a complete record")
		}
		var record map[string]any
		if err := json.Unmarshal(data, &record); err != nil {
			return nil, errors.New("cannot decode the hosted switch record")
		}
		return record, nil
	}
	want, err := readRecord()
	if err != nil || want["enabled"] != true {
		return errors.New("publication interruption requires an enabled record")
	}
	phase := "before"
	if kind == "interrupt_after_publication" {
		phase = "after"
		want["enabled"] = false
	}
	// WP02's test-only driver attempts an off switch against this exact suite.
	// Inject interruption at the atomic publication edge and return only after
	// the attempted configure has exited and released its exclusive fence.
	if err := x.runHostedTest(ctx, "internal/install", "TestHostedSwitchPublicationVector", phase,
		[]string{"AGENT_BUS_4C_SWITCH_ROOT=" + filepath.Join(x.tmp, "root")}, nil); err != nil {
		return err
	}
	got, err := readRecord()
	if err != nil {
		return err
	}
	for key, value := range want {
		if got[key] != value {
			return errors.New("interrupted hosted switch did not leave the expected complete record")
		}
	}
	return nil
}

type hostedStoreArgs struct {
	Kind, Provider string
}

func handleHostedStore(ctx context.Context, x *executor, args hostedStoreArgs) error {
	switch args.Kind {
	case "capture_delivery", "assert_delivery":
		if x.vectorID != "hc-status-reopen" {
			return errors.New("delivery controls require the hosted status reopen vector")
		}
		return x.withStore(ctx, false, func(h storeHandle) error {
			hash := sha256.New()
			for _, family := range []string{"messages", "deliveries", "inbox"} {
				rows, err := h.scan("messaging", family)
				if err != nil || len(rows) != 1 {
					return errors.New("expected one original pending delivery and its message and inbox entry")
				}
				if err := x.schemas(storeSchema("messaging", family), rows[0].raw); err != nil {
					return err
				}
				hash.Write(rows[0].raw)
			}
			digest := hash.Sum(nil)
			if args.Kind == "capture_delivery" {
				x.hostedState().deliveryDigest = digest
			} else if !bytes.Equal(digest, x.hostedState().deliveryDigest) {
				return errors.New("pending delivery changed across hosted reopen")
			}
			return nil
		})
	case "resume_pair", "clear_blockers", "seed_blockers", "mark_pending_hosted", "mark_unredeemed", "retain_gone", "clear_live_blocker", "restore_live_blocker", "clear_dispatch_blocker":
		if x.vectorID != "hc-switch-disabled" && x.vectorID != "hc-switch-refused" && x.vectorID != "hc-hosted-preflight" {
			return errors.New("seat seeding requires a hosted admission vector")
		}
		return x.withStore(ctx, true, func(h storeHandle) error {
			return x.changeHostedFixtureSeats(h, args)
		})
	case "capture_continuity", "assert_continuity":
		if x.vectorID != "hc-hosted-preflight" {
			return errors.New("continuity checks require the closed admission vector")
		}
		return x.withStore(ctx, false, func(h storeHandle) error {
			return x.checkHostedContinuity(h, args.Kind == "capture_continuity")
		})
	case "capture_switch_data", "assert_switch_data":
		if x.vectorID != "hc-switch-refused" {
			return errors.New("switch data controls require the hosted switch refusal vector")
		}
		return x.withStore(ctx, false, func(h storeHandle) error {
			return x.checkHostedSwitchData(h, args.Kind == "capture_switch_data")
		})
	default:
		return errors.New("unknown hosted store fixture operation")
	}
}

func (x *executor) checkHostedSwitchData(h storeHandle, capture bool) error {
	digests := x.hostedState().switchedDigests
	if capture {
		digests = make(map[string][]byte)
		x.hostedState().switchedDigests = digests
	}
	for _, fixture := range []struct{ bucket, family string }{
		{"messaging", "messages"}, {"messaging", "message_ids"},
		{"messaging", "deliveries"}, {"messaging", "inbox"},
		{"governance", "roles"}, {"membership", "agents"}, {"membership", "sessions"},
	} {
		hash := sha256.New()
		encoder := json.NewEncoder(hash)
		rows, err := h.scan(fixture.bucket, fixture.family)
		if err != nil || len(rows) == 0 || fixture.bucket == "messaging" && len(rows) != 2 {
			return fmt.Errorf("missing seeded hosted switch data in %s/%s", fixture.bucket, fixture.family)
		}
		for _, row := range rows {
			if err := x.schemas(storeSchema(fixture.bucket, fixture.family), row.raw); err != nil {
				return err
			}
			if err := encoder.Encode(row.key); err != nil {
				return errors.New("cannot compare hosted switch data keys")
			}
			if fixture.bucket == "membership" && fixture.family == "sessions" {
				// Fixture heartbeats and the controller's restart lease floor
				// update these fields while the original roster stays in place.
				var session map[string]any
				decoder := json.NewDecoder(bytes.NewReader(row.raw))
				decoder.UseNumber()
				if err := decoder.Decode(&session); err != nil {
					return errors.New("cannot decode seeded hosted switch session")
				}
				for _, field := range []string{"lease_deadline", "revision", "generation", "updated_at", "last_change"} {
					delete(session, field)
				}
				if err := encoder.Encode(session); err != nil {
					return errors.New("cannot compare seeded hosted switch session")
				}
			} else {
				hash.Write(row.raw)
			}
		}
		family := fixture.bucket + "/" + fixture.family
		digest := hash.Sum(nil)
		if capture {
			digests[family] = digest
		} else if !bytes.Equal(digest, digests[family]) {
			return fmt.Errorf("hosted switch changed seeded data in %s", family)
		}
	}
	return nil
}

func (x *executor) seedHostedSwitchThread(ctx context.Context) error {
	if x.vectorID != "hc-switch-refused" {
		return errors.New("thread seeding requires the hosted switch refusal vector")
	}
	question := x.vars.storedString("hosted.switch.question")
	body, err := json.Marshal(map[string]any{"schema_version": 1, "reply_to": question, "body": "Example reply."})
	if err != nil || question == "" {
		return errors.New("cannot encode the hosted switch thread reply")
	}
	key := "example-key-4c-switch-reply"
	response, err := x.sendHTTP(ctx, &model.HTTPStep{Actor: "worker", Method: http.MethodPost,
		Path: "/v1/message/reply", Auth: json.RawMessage(`{"bearer":"worker.session_bearer"}`),
		IdempotencyKey: &key, Body: body}, "", false)
	if err != nil || response.Status != http.StatusCreated {
		return errors.New("cannot seed the hosted switch thread reply")
	}
	if err := x.schemas("urn:agent-bus:contract:op.message.reply.response:1", response.Body); err != nil {
		return err
	}
	var result struct {
		Data struct {
			Message struct {
				ReplyTo string `json:"reply_to"`
			}
		}
	}
	if json.Unmarshal(response.Body, &result) != nil || result.Data.Message.ReplyTo != question {
		return errors.New("hosted switch fixture reply does not belong to the seeded thread")
	}
	return nil
}

func fixtureHostedRow(h storeHandle, family, id string) (map[string]any, error) {
	rows, err := h.scan("membership", family)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if len(row.key) == 1 && row.key[0] == id {
			var value map[string]any
			decoder := json.NewDecoder(bytes.NewReader(row.raw))
			decoder.UseNumber()
			if decoder.Decode(&value) == nil && value != nil {
				return value, nil
			}
		}
	}
	return nil, errors.New("hosted store fixture row not found")
}

func (x *executor) putHostedFixtureRow(h storeHandle, family, id string, row map[string]any) error {
	raw, err := json.Marshal(row)
	if err != nil {
		return errors.New("cannot encode hosted store fixture row")
	}
	if err := x.schemas(storeSchema("membership", family), raw); err != nil {
		return err
	}
	return h.put("membership", family, []any{id}, raw)
}

func (x *executor) changeHostedFixtureSeats(h storeHandle, args hostedStoreArgs) error {
	const seatID, dispatchID = "example-seat", "example-seat-dispatch"
	if args.Kind == "mark_pending_hosted" {
		const pendingID = "example-hosted-pending"
		pending, err := fixtureHostedRow(h, "seats", pendingID)
		if err != nil {
			return err
		}
		if pending["reservation"] == nil || pending["state"] != "starting" {
			return errors.New("expected an outstanding launch before converting the pending receipt fixture")
		}
		pending["backend"] = "hosted"
		return x.putHostedFixtureRow(h, "seats", pendingID, pending)
	}
	seat, err := fixtureHostedRow(h, "seats", seatID)
	if err != nil {
		return err
	}
	switch args.Kind {
	case "resume_pair":
		if args.Provider != "claude_code" && args.Provider != "codex" && args.Provider != "terminal" {
			return errors.New("unknown hosted continuity pair")
		}
		agentID := x.vars.storedString("worker2.agent")
		agent, err := fixtureHostedRow(h, "agents", agentID)
		if err != nil {
			return err
		}
		seat["backend"], seat["provider"] = "hosted", args.Provider
		if args.Provider == "terminal" {
			seat["backend"], seat["provider"] = "terminal", "claude_code"
			if x.vectorID == "hc-hosted-preflight" {
				launch, ok := seat["reservation"].(map[string]any)
				proof := x.vars.storedString("launch.1.proof")
				if !ok || proof == "" {
					return errors.New("terminal continuity requires the original launch proof")
				}
				launch["launch_proof_sha256"] = fmt.Sprintf("%x", sha256.Sum256([]byte(proof)))
			}
		}
		agent["provider"] = seat["provider"]
		if err := x.putHostedFixtureRow(h, "agents", agentID, agent); err != nil {
			return err
		}
	case "mark_unredeemed":
		launch, ok := seat["reservation"].(map[string]any)
		if x.vectorID != "hc-hosted-preflight" || seat["backend"] != "hosted" || seat["bound_session"] == nil || !ok {
			return errors.New("unredeemed continuity control requires the bound hosted fixture")
		}
		launch["launch_proof_sha256"] = fmt.Sprintf("%x", sha256.Sum256(nil))
	case "retain_gone":
		sessionID := x.vars.storedString("worker2.session")
		session, err := fixtureHostedRow(h, "sessions", sessionID)
		if err != nil {
			return err
		}
		if seat["bound_session"] != sessionID || seat["reservation"] == nil {
			return errors.New("hosted continuity requires an original bound reservation")
		}
		now := x.clock.now()
		session["state"], session["lease_deadline"] = "gone", contract.FormatTime(now.Add(-time.Second))
		session["retire_deadline"] = contract.FormatTime(now.Add(5 * time.Minute))
		return x.putHostedFixtureRow(h, "sessions", sessionID, session)
	case "seed_blockers":
		reservation, bound := seat["reservation"], seat["bound_session"]
		if reservation == nil || bound == nil {
			return errors.New("hosted blockers require the ready seated fixture")
		}
		dispatch := make(map[string]any, len(seat))
		for key, value := range seat {
			dispatch[key] = value
		}
		dispatch["id"], dispatch["backend"], dispatch["state"] = dispatchID, "hosted", "uncertain"
		dispatch["bound_session"] = nil
		if err := x.putHostedFixtureRow(h, "seats", dispatchID, dispatch); err != nil {
			return err
		}
		seat["backend"], seat["reservation"] = "hosted", nil
	case "clear_live_blocker":
		seat["state"], seat["bound_session"] = "vacant", nil
	case "restore_live_blocker":
		seat["state"], seat["bound_session"] = "ready", x.vars.storedString("worker2.session")
	case "clear_blockers", "clear_dispatch_blocker":
		dispatch, err := fixtureHostedRow(h, "seats", dispatchID)
		if err != nil {
			return err
		}
		dispatch["state"], dispatch["reservation"] = "vacant", nil
		if err := x.putHostedFixtureRow(h, "seats", dispatchID, dispatch); err != nil {
			return err
		}
		if args.Kind == "clear_blockers" {
			seat["state"], seat["bound_session"] = "vacant", nil
		}
	}
	return x.putHostedFixtureRow(h, "seats", seatID, seat)
}

func (x *executor) hostedLegacyReadiness(ctx context.Context) error {
	if x.vectorID != "hc-hosted-preflight" {
		return errors.New("legacy readiness control requires the closed admission vector")
	}
	const bearer = "worker2.session_bearer"
	body, err := json.Marshal(map[string]any{"schema_version": 1, "observation_id": observationID(),
		"subject": "wake_readiness", "value": "ready", "observed_at": x.clock.stamp(0), "interval_seconds": 2})
	if err != nil {
		return errors.New("cannot encode legacy readiness fixture")
	}
	query, err := x.fixtureLaunchReadinessQuery(bearer, "ready", body)
	if err != nil || query == "" {
		return errors.New("legacy readiness fixture lacks signed launch evidence")
	}
	response, err := x.sendHTTP(ctx, &model.HTTPStep{
		Actor: "worker2", Method: http.MethodPost, Path: "/v1/observation/report",
		Auth: json.RawMessage(`{"bearer":"worker2.session_bearer"}`), Body: body,
	}, query, false)
	if err != nil || response.Status != http.StatusOK {
		return errors.New("legacy readiness report did not return the inherited verdict")
	}
	if err := x.schemas("urn:agent-bus:contract:op.observation.report.response:1", response.Body); err != nil {
		return err
	}
	var result struct {
		Data struct {
			Observation struct{ Applied bool }
		}
	}
	if json.Unmarshal(response.Body, &result) != nil || result.Data.Observation.Applied {
		return errors.New("legacy readiness report applied to a closed hosted launch")
	}
	return nil
}

func (x *executor) checkHostedContinuity(h storeHandle, capture bool) error {
	sessionID := x.vars.storedString("worker2.session")
	agentID := x.vars.storedString("worker2.agent")
	// Use the same bearer the seated fixture submitted for the original join.
	bearer := x.vars.storedString("worker2.session_bearer")
	if sessionID == "" || agentID == "" || bearer == "" {
		return errors.New("hosted continuity fixture lacks original session identity")
	}
	subject := agentID + "/" + sessionID
	bearerHash := fmt.Sprintf("%x", sha256.Sum256([]byte(bearer)))
	session, err := fixtureHostedRow(h, "sessions", sessionID)
	if err != nil {
		return err
	}
	seat, err := fixtureHostedRow(h, "seats", "example-seat")
	if err != nil {
		return err
	}
	credentials, err := h.scan("identity", "credentials")
	if err != nil {
		return err
	}
	hash := sha256.New()
	encoder := json.NewEncoder(hash)
	if err := encoder.Encode([]any{session["incarnation"], session["lease_deadline"], seat["reservation"], seat["bound_session"]}); err != nil {
		return errors.New("cannot compare hosted continuity evidence")
	}
	original := false
	for _, row := range credentials {
		var record struct {
			Kind, Subject, Hash string
			RevokedAt           *string `json:"revoked_at"`
		}
		if err := json.Unmarshal(row.raw, &record); err != nil {
			return errors.New("cannot decode hosted continuity credential")
		}
		if record.Kind == "session" && record.Subject == subject {
			hash.Write(row.raw)
			original = original || record.Hash == bearerHash && record.RevokedAt == nil
		}
	}
	if !original {
		return errors.New("hosted continuity fixture lacks original session credential")
	}
	digest := hash.Sum(nil)
	if capture {
		x.hostedState().continuityDigest = digest
	} else if !bytes.Equal(digest, x.hostedState().continuityDigest) {
		return errors.New("hosted rejoin changed the credential, incarnation, lease or binding")
	}
	return nil
}

func (x *executor) hostedOtherSuite(ctx context.Context, seed bool) error {
	if x.vectorID != "hc-switch-refused" {
		return errors.New("second suite control requires switch refusals")
	}
	root := filepath.Join(x.tmp, "hosted-other")
	if seed {
		for _, opts := range [][]string{
			{"--hat", "example-other", "--origin", "https://other.example.test:8443", "--listen", x.vars.storedString("other.listen")},
			{"--hosted-backend", "on", "--hosted-program", x.vars.storedString("hosted.program"), "--hosted-home", x.vars.storedString("hosted.home")},
		} {
			argv := append([]string{"agent-bus", "controller", "configure", "--root", root, "--json"}, opts...)
			result, err := x.runCLI(ctx, &model.CLIStep{Actor: "operator", Argv: argv}, "")
			if err != nil || result.Exit != 0 {
				return errors.New("cannot provision isolated second suite")
			}
		}
	}
	hash := sha256.New()
	for _, rel := range []string{"store.db", "hosted-feature.json"} {
		raw, err := x.workspace.ReadFile(filepath.Join("hosted-other", rel))
		if err != nil {
			return errors.New("cannot read isolated second suite")
		}
		hash.Write(raw)
	}
	if seed {
		x.hostedState().otherSuiteDigest = hash.Sum(nil)
	} else if !bytes.Equal(hash.Sum(nil), x.hostedState().otherSuiteDigest) {
		return errors.New("switch in one suite changed the isolated second suite")
	}
	return nil
}

func hostedCreateSupport(_ model.Step, mode Mode, goos string) string {
	if mode != Managed || goos != "linux" && goos != "darwin" {
		return "harness:hosted_create_check"
	}
	return ""
}

func handleHostedCreateCheck(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	var args map[string]json.RawMessage
	if step.Harness == nil || json.Unmarshal(step.Harness.Args, &args) != nil || args == nil || len(args)+len(step.Subst) != 0 {
		return errors.New("invalid hosted_create_check arguments")
	}
	switch x.vectorID {
	case "hc-hosted-transport-pairing", "hc-hosted-pairing-restore", "hc-launch-lost-reply", "hc-launch-lookup-reopen", "hc-hosted-create-closed-control",
		"hc-hosted-create-open-control", "hc-hosted-origin-mismatch":
	default:
		return errors.New("unsupported hosted_create_check vector")
	}
	testBin, release := os.Getenv("AGENT_BUS_4D_TEST_BIN"), os.Getenv("AGENT_BUS_4D_PRODUCT_BIN")
	if !filepath.IsAbs(testBin) || !filepath.IsAbs(release) {
		return errors.New("hosted create requires absolute helper paths")
	}
	const pkg, test = "cmd/agent-bus", "TestHostedCreateVector"
	fixtureEnv := []string{"AGENT_BUS_4D_CANDIDATE_BIN=" + x.cli, "AGENT_BUS_4D_PRODUCT_BIN=" + release}
	controls := []string{"claude", "codex"}
	if x.vectorID == "hc-hosted-create-closed-control" {
		controls = []string{"codex"}
	}
	if x.vectorID == "hc-hosted-create-open-control" {
		tagged := os.Getenv("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN")
		if !filepath.IsAbs(tagged) {
			return errors.New("hosted open control requires an absolute tagged candidate path")
		}
		fixtureEnv = append(fixtureEnv, "AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN="+tagged)
	}
	return x.runHostedTest(ctx, pkg, test, x.vectorID, fixtureEnv,
		[]string{"tool", "test2json", "-p", "github.com/kentonium3/agent-bus/" + pkg, testBin, "-test.v=test2json", "-test.timeout=4m",
			"-test.run=^" + test + "$/^" + x.vectorID + "$"}, controls...)
}
