package run

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/fakeprovider"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	providerConversation = "example-conversation"
	providerIntent       = "j-fixture0000000000000000000"
	providerDigest       = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	providerSentinel     = "SENTINELnonce0123456789AAAAAAAAAAAAAAAAAAAA"
)

type providerStep = map[string]any

func providerHarness(action string, args providerStep) providerStep {
	return providerStep{"harness": providerStep{"action": action, "args": args}}
}

func providerCLI(exit int, body string, args ...string) providerStep {
	return providerStep{
		"cli":    providerStep{"actor": "worker", "argv": append([]string{"agent-bus"}, args...)},
		"expect": providerStep{"exit": exit, "body": body},
	}
}

func providerSubst(step providerStep, substitutions map[string]string) providerStep {
	step["subst"] = substitutions
	return step
}

func providerBehavior(t *testing.T, behavior providerStep) providerStep {
	t.Helper()
	raw, err := json.Marshal(behavior)
	if err != nil {
		t.Fatal(err)
	}
	return providerHarness("write_file", providerStep{
		"path": filepath.Join("actors", "worker", "home", "behavior"), "content": string(raw),
	})
}

func providerConfigure(conversation string, wrong bool) providerStep {
	args := []string{"install", "configure", "--wake-config", "path", "--conversation", conversation}
	subst := map[string]string{"/cli/argv/4": "template:" + filepath.Join("{workspace.dir}", conversation+".json")}
	if wrong {
		args = append(args, "--command", "other")
		subst["/cli/argv/8"] = "other.program"
	}
	return providerSubst(providerCLI(0, "ok", args...), subst)
}

func providerStart(conversation, into, mode string) providerStep {
	step := providerHarness("fake_provider", providerStep{
		"actor": "worker", "wake_config": "path", "into": into, "channel": mode,
	})
	return providerSubst(step, map[string]string{
		"/harness/args/wake_config": "template:" + filepath.Join("{workspace.dir}", conversation+".json"),
	})
}

func providerCheck(nonce string) providerStep {
	return providerSubst(providerCLI(0, "ok", "check", "--conversation", "conv", "--intent", "intent",
		"--digest", "digest", "--channel-nonce", "nonce", "--expect-conversation", providerConversation),
		map[string]string{"/cli/argv/3": "wake.conv", "/cli/argv/5": "wake.intent", "/cli/argv/7": "wake.digest", "/cli/argv/9": nonce})
}

func providerAssert(args providerStep) providerStep {
	return providerHarness("fake_provider_assert", args)
}

func providerWakeArgs(conversation string) []string {
	return []string{"attach", "--conversation", conversation}
}

func providerJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func providerPackage() string {
	return filepath.Join("testdata", "providerpkg", "pkg")
}

func frozenProviderPackage() string {
	return filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts")
}

func providerLoad(t *testing.T, path string) *model.Package {
	t.Helper()
	pkg, findings := load.Load(path)
	if len(findings) != 0 {
		t.Fatalf("cannot load provider package: %+v", findings)
	}
	return pkg
}

type providerBinaries struct {
	runner, cli string
}

func buildContractTest(t *testing.T) providerBinaries {
	t.Helper()
	dir := t.TempDir()
	bins := providerBinaries{runner: filepath.Join(dir, "contract-test"), cli: filepath.Join(dir, "agent-bus")}
	targets := []struct{ binary, source string }{
		{bins.runner, filepath.Join("..", "..", "..", "cmd", "contract-test")},
		{bins.cli, filepath.Join(".", "testdata", "providerpkg", "cli")},
	}
	for _, target := range targets {
		source := "." + string(filepath.Separator) + target.source
		if output, err := exec.Command("go", "build", "-o", target.binary, source).CombinedOutput(); err != nil {
			t.Fatalf("cannot build provider test binary: %v\n%s", err, output)
		}
	}
	return bins
}

func TestProvider(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("slice 1 supports Linux only")
	}
	t.Setenv("TMPDIR", t.TempDir())
	bins := buildContractTest(t)
	old := providerLauncher
	providerLauncher = func() (string, error) { return bins.runner, nil }
	t.Cleanup(func() { providerLauncher = old })
	for _, test := range []struct {
		name string
		run  func(*testing.T, providerBinaries)
	}{
		{"TestHiddenProviderEntry", testHiddenProviderEntry},
		{"TestProviderVersionThroughCLI", testProviderVersion},
		{"TestFakeProviderConsented", testProviderConsented},
		{"TestFakeProviderEmptyInitialize", testProviderEmptyInitialize},
		{"TestFakeProviderMissingMenuCommand", testProviderMenu},
		{"TestFakeProviderAssertMostRecent", testProviderMostRecent},
		{"TestFakeProviderDeclined", testProviderDeclined},
		{"TestFakeProviderWrongNonce", testProviderWrongNonce},
		{"TestSilentAttachWithExistingBindings", testSilentAttachWithExistingBindings},
		{"TestConsentPendingReturnsAtConfiguration", testConsentPending},
		{"TestModeOnlySetupReturnsImmediately", testModeOnlySetup},
		{"TestInstructionsValidatedBeforeNonce", testInstructionsValidation},
		{"TestWakeCommandIdentity", testWakeCommandIdentity},
		{"TestAttachRestart", testProviderRestart},
		{"TestWakeArgsAgainstIndependentConversation", testWakeArgsAgainstIndependentConversation},
		{"TestProviderReusesConversationBinding", testProviderReusesConversationBinding},
		{"TestReadAttemptChannelNonce", testAttemptNonce},
		{"TestChannelCandidateReplayOrder", testCandidateReplayOrder},
		{"TestChannelCandidateNegative", testCandidateNegative},
		{"TestProviderSentinelNonce", testProviderSentinel},
		{"TestProviderPrograms", testProviderPrograms},
	} {
		t.Run(test.name, func(t *testing.T) { test.run(t, bins) })
	}
}

func testHiddenProviderEntry(t *testing.T, bins providerBinaries) {
	program := filepath.Join(t.TempDir(), providerProgramName(runtime.GOOS))
	if err := installProvider(program); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"1.0.0", "0.9.0"} {
		if expected == "0.9.0" {
			data := providerJSON(t, fakeprovider.State{Version: expected})
			if err := os.WriteFile(fakeprovider.StatePath(program), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		out, err := exec.Command(program, "--version").Output()
		if string(out) != expected+"\n" || err != nil {
			t.Fatalf("provider version did not return %s (%v)", expected, err)
		}
	}
	out, err := exec.Command(bins.runner).CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 2 || !strings.Contains(string(out), "usage: contract-test {") ||
		strings.Contains(string(out), "provider") {
		t.Fatal("hidden entry changed the runner usage")
	}
}

func TestInstallProviderPrivateCopy(t *testing.T) {
	dir := t.TempDir()
	x := &executor{tmp: dir}
	source, installed := filepath.Join(dir, "runner"), x.providerPath()
	x.vars.seed(map[string]match.Value{"provider.program": {V: filepath.Join(dir, "provider")}})
	if err := os.WriteFile(source, []byte("synthetic launcher"), 0700); err != nil {
		t.Fatal(err)
	}
	old := providerLauncher
	providerLauncher = func() (string, error) { return source, nil }
	t.Cleanup(func() { providerLauncher = old })
	if err := x.provider().install(); err != nil {
		t.Fatal(err)
	}
	if program := x.vars.storedString("provider.program"); program != installed {
		t.Fatal("provider program binding does not point to the installed launcher")
	}
	if err := os.Chmod(installed, 0400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(installed, 0700) })
	original, sourceErr := os.Stat(source)
	copied, copyErr := os.Stat(installed)
	if sourceErr != nil || copyErr != nil || os.SameFile(original, copied) {
		t.Fatal("installed launcher does not have a separate file identity")
	}
	if runtime.GOOS != "windows" && original.Mode().Perm() != 0700 {
		t.Fatal("changing installed launcher permissions changed the source")
	}
}

func TestProviderProgramName(t *testing.T) {
	if providerProgramName("windows") != "provider.exe" || providerProgramName("linux") != "provider" {
		t.Fatal("unexpected platform launcher name")
	}
}

func TestProviderProgramSeed(t *testing.T) {
	x := providerTestExecutor(t, providerBinaries{})
	closeRelay, err := x.setupTarget(Options{Server: "https://127.0.0.1:1", ListenHost: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeRelay)
	// Risk: Windows executable contract paths must match the native provider seed.
	if !x.pathVars["provider.program"] {
		t.Fatal("provider.program is not classified as a path variable")
	}
	// Risk: Windows wake paths need native separators and an absent parent so
	// the product creates that parent owner-only instead of inheriting temp ACLs.
	if got, want := x.vars.storedString("launch.wakefile"), filepath.Join(x.tmp, "launch", "wake.json"); got != want || !x.pathVars["launch.wakefile"] {
		t.Fatalf("launch.wakefile = %q (path: %t), want %q", got, x.pathVars["launch.wakefile"], want)
	}
	if _, err := os.Stat(filepath.Join(x.tmp, "launch")); !os.IsNotExist(err) {
		t.Fatalf("launch parent must not exist: %v", err)
	}
	if got, want := x.vars.storedString("provider.program"), x.providerPath(); got != want {
		t.Fatalf("initial provider.program = %q, want %q", got, want)
	}
}

func providerRun(t *testing.T, bins providerBinaries, preset map[string]match.Value, steps []providerStep, want string) {
	t.Helper()
	pkg := providerLoad(t, providerPackage())
	const id = "provider-scenario"
	suite := &model.Suite{File: "vectors/provider.json", Vectors: []model.Vector{{
		ID: id, Pointer: "/vectors/0", Steps: testSteps(t, string(providerJSON(t, steps))),
	}}}
	pkg.Suites = []*model.Suite{suite}
	report := Run(t.Context(), pkg, Options{CLI: bins.cli, ListenHost: "127.0.0.1", Only: []string{id}, Preset: preset})
	outcome := "failed"
	if want == "" {
		outcome = "passed"
	}
	assertResults(t, report, map[string]string{id: outcome})
	if reason := report.Results[0].Reason; !strings.Contains(reason, want) {
		t.Fatalf("wanted reason %q, got %q", want, reason)
	}
	if want != "" {
		t.Log(report.Results[0].Reason)
	}
}

func testProviderVersion(t *testing.T, bins providerBinaries) {
	for _, expected := range []string{"0.9.0", "1.0.0"} {
		var want string
		if expected != "0.9.0" {
			want = "/vectors/0/steps/1:"
		}
		providerRun(t, bins, nil, []providerStep{
			providerHarness("fake_provider", providerStep{"version": "0.9.0"}),
			providerSubst(providerCLI(0, expected, "version", "path"), map[string]string{"/cli/argv/2": "provider.program"}),
		}, want)
	}
}

func providerBase(t *testing.T, behavior providerStep, mode string) []providerStep {
	t.Helper()
	return []providerStep{
		providerConfigure(providerConversation, false), providerBehavior(t, behavior),
		providerStart(providerConversation, "wake", mode),
	}
}

func testProviderConsented(t *testing.T, bins providerBinaries) {
	log := filepath.Join(t.TempDir(), "attach")
	steps := providerBase(t, providerStep{"log": log}, "consented")
	steps = append(steps, providerAssert(providerStep{
		"mcp_initialized": true, "wake_config_args": providerWakeArgs(providerConversation),
	}), providerCheck("wake.nonce"))
	providerRun(t, bins, nil, steps, "")
	checkProviderProcesses(t, log, false)

	steps[3] = providerAssert(providerStep{"wake_config_args": providerWakeArgs("wrong")})
	providerRun(t, bins, nil, steps, "fake_provider_assert: wake_config_args differs")
	steps[3] = providerAssert(providerStep{"mcp_initialized": false})
	providerRun(t, bins, nil, steps, "fake_provider_assert: mcp_initialized differs")
}

func testProviderMenu(t *testing.T, bins providerBinaries) {
	choice := "agent-bus session join --conversation " + providerConversation +
		" --project fixture --role worker --from-intent " + providerIntent
	for _, tc := range []struct{ name, menu, command string }{
		{"matching", "", choice},
		{"missing command", "", "agent-bus session join"},
		{"null intent", "null", choice},
		{"unrelated intent", "unrelated", choice},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps := append(providerBase(t, providerStep{"menu": tc.menu}, "consented"), providerCheck("wake.nonce"),
				providerAssert(providerStep{"notification_menu_choice": tc.command}))
			want := ""
			if tc.name != "matching" {
				want = "/vectors/0/steps/4: fake_provider_assert: notification_menu_choice not found"
			}
			providerRun(t, bins, nil, steps, want)
		})
	}
}

func testProviderEmptyInitialize(t *testing.T, bins providerBinaries) {
	steps := append(providerBase(t, providerStep{"initialize": "empty"}, "consented"),
		providerAssert(providerStep{"mcp_initialized": true}))
	providerRun(t, bins, nil, steps, "/vectors/0/steps/2: "+errHandshake.Error())
}

func testProviderMostRecent(t *testing.T, bins providerBinaries) {
	for _, conversation := range []string{"p2", "p1"} {
		steps := []providerStep{
			providerConfigure("p1", false), providerStart("p1", "one", "consent_pending"),
			providerConfigure("p2", false), providerStart("p2", "two", "consent_pending"),
			providerAssert(providerStep{"wake_config_args": providerWakeArgs(conversation)}),
		}
		want := ""
		if conversation == "p1" {
			want = "fake_provider_assert: wake_config_args differs"
		}
		providerRun(t, bins, nil, steps, want)
	}
}

func testProviderWrongNonce(t *testing.T, bins providerBinaries) {
	for _, name := range []string{"wake.nonce", "wrong.nonce"} {
		preset := map[string]match.Value{"wrong.nonce": {V: "wrong-synthetic-nonce", Secret: true}}
		want := ""
		if name == "wrong.nonce" {
			want = "/vectors/0/steps/3: CLI exit code differs"
		}
		providerRun(t, bins, preset, append(providerBase(t, providerStep{}, "consented"), providerCheck(name)), want)
	}
}

func testSilentAttachWithExistingBindings(t *testing.T, bins providerBinaries) {
	preset := map[string]match.Value{"wake.intent": {V: providerIntent}}
	check := providerSubst(providerCLI(0, "ok", "check", "--intent", "intent",
		"--digest", providerDigest,
		"--channel-nonce", providerSentinel), map[string]string{"/cli/argv/3": "wake.intent"})
	providerRun(t, bins, preset, append(providerBase(t, providerStep{}, "consented"), check), "")
	providerRun(t, bins, preset, append(providerBase(t, providerStep{"instructions": "silent"}, "consented"), check),
		"/vectors/0/steps/3: no instructions notification")
}

func testConsentPending(t *testing.T, bins providerBinaries) {
	log := filepath.Join(t.TempDir(), "attach")
	steps := append(providerBase(t, providerStep{"log": log}, "consent_pending"),
		providerAssert(providerStep{"wake_config_args": providerWakeArgs(providerConversation), "mcp_initialized": false}),
		providerSubst(providerCLI(0, providerConversation, "conversation", "--conversation", "conv"),
			map[string]string{"/cli/argv/3": "wake.conv"}))
	start := time.Now()
	providerRun(t, bins, nil, steps, "")
	if time.Since(start) > 2*time.Second {
		t.Fatal("consent-pending startup took more than two seconds")
	}
	checkProviderProcesses(t, log, true)

	steps[2] = providerStart(providerConversation, "wake", "consented")
	providerRun(t, bins, nil, steps, "fake_provider_assert: mcp_initialized differs")
	checkProviderProcesses(t, log, false)
}

func testWakeCommandIdentity(t *testing.T, bins providerBinaries) {
	program := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(program, []byte("different executable"), 0700); err != nil {
		t.Fatal(err)
	}
	preset := map[string]match.Value{"other.program": {V: program}}
	for _, mode := range []string{"consented", "consent_pending"} {
		for _, wrong := range []bool{false, true} {
			log := filepath.Join(t.TempDir(), "attach")
			steps := []providerStep{
				providerConfigure(providerConversation, wrong), providerBehavior(t, providerStep{"log": log}),
				providerStart(providerConversation, "wake", mode),
			}
			want := ""
			if wrong {
				want = "/vectors/0/steps/2: wake configuration command is not the CLI under test"
			}
			providerRun(t, bins, preset, steps, want)
			checkProviderProcesses(t, log, wrong || mode == "consent_pending")
		}
	}

	for _, tc := range []struct{ command, conversation, reason string }{
		{program, providerConversation, "wake configuration command is not the CLI under test"},
		{bins.cli, "different-conversation", "attach restart wake configuration arguments differ"},
	} {
		log := filepath.Join(t.TempDir(), "attach")
		raw := providerJSON(t, providerStep{"mcpServers": providerStep{"agent-bus": providerStep{
			"command": tc.command, "args": providerWakeArgs(tc.conversation), "env": providerStep{},
		}}})
		rewrite := providerSubst(providerHarness("write_file", providerStep{"path": "wake", "content": string(raw)}),
			map[string]string{"/harness/args/path": "template:" + filepath.Join("{workspace.dir}", providerConversation+".json")})
		steps := append(providerBase(t, providerStep{"log": log}, "consented"),
			rewrite, providerHarness("attach_restart", providerStep{"actor": "worker", "down_seconds": 0}))
		providerRun(t, bins, nil, steps, "/vectors/0/steps/4: "+tc.reason)
		checkProviderProcesses(t, log, false)
	}
}

func testProviderRestart(t *testing.T, bins providerBinaries) {
	log := filepath.Join(t.TempDir(), "attach")
	steps := append(providerBase(t, providerStep{"log": log}, "consented"),
		providerHarness("attach_restart", providerStep{"actor": "worker", "down_seconds": 0}),
		providerAssert(providerStep{"mcp_initialized": true}))
	providerRun(t, bins, nil, steps, "")
	rows := checkProviderProcesses(t, log, false)
	if len(rows) != 4 || rows[0][0] != "start" || rows[1][0] != "exit" || rows[2][0] != "start" || rows[3][0] != "exit" ||
		rows[0][1] != rows[2][1] || rows[0][2] != rows[1][2] || rows[0][2] == rows[2][2] || rows[2][2] != rows[3][2] {
		t.Fatalf("attach did not restart in order: %v", rows)
	}

	steps[4] = providerAssert(providerStep{"mcp_initialized": false})
	providerRun(t, bins, nil, steps, "fake_provider_assert: mcp_initialized differs")
}

func testWakeArgsAgainstIndependentConversation(t *testing.T, bins providerBinaries) {
	const different = "different-conversation"
	rewrite := providerSubst(providerHarness("write_file", providerStep{
		"path": "wake", "content": string(providerJSON(t, providerStep{"mcpServers": providerStep{"agent-bus": providerStep{
			"command": bins.cli, "args": providerWakeArgs(different), "env": providerStep{},
		}}})),
	}), map[string]string{"/harness/args/path": "template:" + filepath.Join("{workspace.dir}", providerConversation+".json")})
	assert := providerSubst(providerAssert(providerStep{"wake_config_args": providerWakeArgs("placeholder")}),
		map[string]string{"/harness/args/wake_config_args/2": "wake.conv"})
	preset := map[string]match.Value{"wake.conv": {V: providerConversation}}
	configure, start := providerConfigure(providerConversation, false), providerStart(providerConversation, "wake", "consent_pending")
	providerRun(t, bins, preset, []providerStep{configure, start, assert}, "")
	const failure = "/vectors/0/steps/3: fake_provider_assert: wake_config_args differs"
	t.Run("already wrong at startup", func(t *testing.T) {
		providerRun(t, bins, preset, []providerStep{configure, rewrite, start, assert}, failure)
	})
	t.Run("changed after startup", func(t *testing.T) {
		providerRun(t, bins, preset, []providerStep{configure, start, rewrite, assert}, failure)
	})
	t.Run("restored after startup", func(t *testing.T) {
		providerRun(t, bins, preset, []providerStep{configure, rewrite, start, configure, assert},
			"/vectors/0/steps/4: fake_provider_assert: wake_config_args differs")
	})
}

func testProviderReusesConversationBinding(t *testing.T, bins providerBinaries) {
	// The fixture's install response is "ok". Use that same value for the
	// first conversation so an independent capture only changes its source.
	const first = "ok"
	for _, tc := range []struct {
		name             string
		capture          bool
		wantConversation string
	}{
		{"provider default refreshes", false, providerConversation},
		{"install capture survives", true, first},
	} {
		t.Run(tc.name, func(t *testing.T) {
			configure := providerConfigure(providerConversation, false)
			if tc.capture {
				configure["expect"].(providerStep)["bind"] = map[string]string{"": "wake.conv"}
			}
			check := providerCheck("wake.nonce")
			check["cli"].(providerStep)["argv"].([]string)[11] = tc.wantConversation
			providerRun(t, bins, nil, []providerStep{
				providerConfigure(first, false), providerStart(first, "wake", "consent_pending"),
				configure, providerStart(providerConversation, "wake", "consented"), check,
			}, "")
		})
	}
}

func checkProviderProcesses(t *testing.T, path string, absent bool) [][]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if absent {
		if !os.IsNotExist(err) {
			t.Fatal("attach unexpectedly started")
		}
		return nil
	}
	if err != nil || len(data) == 0 {
		t.Fatal("attach process log missing")
	}
	var rows [][]string
	deadline := time.Now().Add(5 * time.Second)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 4 {
			t.Fatal("invalid attach process log")
		}
		rows = append(rows, fields)
		for _, field := range fields[1:3] {
			pid, err := strconv.Atoi(field)
			if err != nil || pid <= 1 {
				t.Fatal("invalid PID in attach process log")
			}
			process, err := os.FindProcess(pid)
			if err != nil {
				t.Fatal("cannot locate process")
			}
			for process.Signal(syscall.Signal(0)) == nil {
				if time.Now().After(deadline) {
					t.Fatalf("process %d survived provider cleanup", pid)
				}
				time.Sleep(10 * time.Millisecond)
			}
			_ = process.Release()
		}
	}
	return rows
}

func providerTestExecutor(t *testing.T, bins providerBinaries) *executor {
	t.Helper()
	tmp := t.TempDir()
	workspace, err := os.OpenRoot(tmp)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { workspace.Close() })
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	x := &executor{
		ctx: ctx, tmp: tmp, workspace: workspace, cli: bins.cli, schemas: newSchemaCheck(providerLoad(t, providerPackage())),
	}
	x.vars.seed(nil)
	x.vars.done = ctx.Done()
	t.Cleanup(func() {
		for _, cleanup := range x.takeCleanups() {
			if err := cleanup(); err != nil {
				t.Error(err)
			}
		}
	})
	return x
}

func providerTestStart(t *testing.T, x *executor, behavior providerStep, mode string) fakeProviderArgs {
	t.Helper()
	dirs, err := x.actor("worker")
	if err != nil {
		t.Fatal(err)
	}
	err = x.workspaceWrite(filepath.Join(dirs.home, "behavior"), providerJSON(t, behavior), 0600, false)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(x.tmp, "wake.json")
	if out, err := exec.Command(x.cli, "install", "configure", "--wake-config", path,
		"--conversation", providerConversation).Output(); err != nil || string(out) != "\"ok\"\n" {
		t.Fatal("configure failed")
	}
	args := fakeProviderArgs{Actor: "worker", Into: "wake", WakeConfig: path, Channel: mode}
	if err := handleFakeProvider(x.ctx, x, args); err != nil {
		t.Fatal(err)
	}
	return args
}

func waitAttachExited(t *testing.T, x *executor, cursor int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(x.ctx, 2*time.Second)
	defer cancel()
	p := x.provider().latest
	for {
		event, err := p.nextEvent(ctx, &cursor)
		if err != nil {
			t.Fatal("attach exited event not received")
		}
		if event.Kind == "attach_exited" {
			return
		}
	}
}

func TestScopedInstructionPromises(t *testing.T) {
	pkg := providerLoad(t, frozenProviderPackage())
	for _, tc := range []struct {
		id                    string
		join, launch, consume int
	}{
		{"attach-wake-hint", 8, 3, 10},
		{"attach-restart", 3, 4, 7},
		{"attach-restart-expired", 3, 4, 7},
		{"attach-wrong-nonce", 3, 4, 6},
		{"attach-muted-replacement", 3, 4, 7},
		{"attach-readiness-timing", 6, 7, 10},
		{"attach-last-notified", 3, 4, 7},
	} {
		t.Run(tc.id, func(t *testing.T) {
			vector := integrationVector(t, pkg, tc.id)
			var args fakeProviderArgs
			if err := json.Unmarshal(vector.Steps[tc.launch].Harness.Args, &args); err != nil {
				t.Fatal(err)
			}
			join, ack := vector.Steps[tc.join], vector.Steps[tc.consume]
			synctest.Test(t, func(t *testing.T) {
				var vars variables
				vars.seed(map[string]match.Value{
					"w3.conv":            {V: providerConversation},
					"menu.choice":        {V: "agent-bus session join --conversation " + providerConversation + " --project fixture --role worker"},
					"worker.digest":      {V: providerDigest},
					"rev1.worker.digest": {V: providerDigest},
				})
				start := time.Now()
				scope := instructionScope{args.Actor, providerConversation}
				launch := func() *instructionCapture {
					return vars.captureInstructions(args.Into, scope, false)
				}
				var capture *instructionCapture
				if tc.launch < tc.join {
					capture = launch()
				}
				joinDoc, err := match.Decode(join.Raw)
				if err != nil {
					t.Fatal(err)
				}
				joinDoc, err = match.Substitute(joinDoc, join.Subst, &vars)
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(providerJSON(t, joinDoc), &join); err != nil {
					t.Fatal(err)
				}
				deadline := start.Add(20 * time.Second)
				if err := vars.commitResponse(map[string]match.Value{
					join.Expect.Bind["/data/intent/id"]: {V: providerIntent},
				}, scopedJoinReply(t, providerIntent, deadline), scopedJoinKey(join.CLI)); err != nil {
					t.Fatal(err)
				}
				if capture == nil {
					capture = launch()
				}

				event := instructionsEvent(t, providerIntent)
				p := &providerInstance{changed: make(chan struct{})}
				finished := make(chan struct{})
				defer func() { <-finished }()
				go func() {
					defer close(finished)
					// The attach poll completes after the 3 s head start and
					// the former 10 s substitution timeout, before join expiry.
					time.Sleep(14 * time.Second)
					p.readEvents(strings.NewReader(string(event)), &vars, capture)
				}()
				time.Sleep(3 * time.Second)
				doc, err := match.Decode(ack.Raw)
				if err != nil {
					t.Fatal(err)
				}
				bindings := &stepBindings{vars: &vars}
				if _, err := match.Substitute(doc, ack.Subst, bindings); err != nil {
					t.Fatalf("frozen acknowledgement substitution failed at %s: %v", time.Since(start), bindings.matcherError(err))
				}
				for suffix, want := range map[string]string{
					".intent": providerIntent, ".digest": providerDigest, ".nonce": providerSentinel,
				} {
					got, err := vars.Lookup(args.Into + suffix)
					if err != nil || got.V != want {
						t.Fatalf("expected %s from the instructions event: %v", suffix, err)
					}
				}
				if elapsed := time.Since(start); elapsed != 14*time.Second {
					t.Fatalf("instructions released after %s, want 14s", elapsed)
				}
			})
		})
	}
}

func TestReconnectInstructionCaptureIgnoresScopedJoin(t *testing.T) {
	var vars variables
	vars.seed(map[string]match.Value{"wake.nonce": {V: "previous nonce", Secret: true}})
	scope := instructionScope{"worker", providerConversation}
	response := scopedJoinReply(t, providerIntent, time.Now().Add(-time.Second))
	if err := vars.commitResponse(nil, response, scope); err != nil {
		t.Fatal(err)
	}
	capture := vars.captureInstructions("wake", scope, true)
	if err := vars.commitResponse(nil, response, scope); err != nil {
		t.Fatal(err)
	}
	event := fakeprovider.Event{Kind: "notification", Params: providerJSON(t, providerStep{
		"content": "Confirm this wake channel by running: agent-bus attach --conversation " + providerConversation +
			" --channel-nonce " + providerSentinel,
		"meta": providerStep{"channel_nonce": providerSentinel},
	})}
	p := &providerInstance{changed: make(chan struct{})}
	p.readEvents(strings.NewReader(string(providerJSON(t, event))), &vars, capture)
	nonce, err := vars.Lookup("wake.nonce")
	if err != nil || nonce.V != providerSentinel || !nonce.Secret {
		t.Fatal("reconnect must bind a fresh secret nonce independently of a scoped join")
	}
	if _, err := vars.Lookup("wake.intent"); err == nil {
		t.Fatal("a reconnect notification supplied no join intent")
	}
}

func scopedJoinReply(t *testing.T, intent string, deadline time.Time) []byte {
	t.Helper()
	return providerJSON(t, providerStep{
		"operation": "session.join", "status": "ok",
		"data": providerStep{"intent": providerStep{
			"id": intent, "state": "awaiting_acknowledgement", "deadline": deadline,
			"scope": providerStep{"project": "fixture", "role": "worker"},
		}},
	})
}

func instructionsEvent(t *testing.T, intent string) []byte {
	t.Helper()
	params := providerJSON(t, providerStep{
		"content": "agent-bus governance acknowledge --conversation " + providerConversation +
			" --intent " + intent + " --digest " + providerDigest + " --channel-nonce " + providerSentinel,
		"meta": providerStep{"intent": intent, "digest": providerDigest, "channel_nonce": providerSentinel},
	})
	return providerJSON(t, fakeprovider.Event{Kind: "notification", Params: params})
}

func TestScopedInstructionPromiseStops(t *testing.T) {
	const otherIntent = "j-fixture0000000000000000001"
	const malformedInstructionEvent = `{"event":"notification","params":{"content":"agent-bus: your instructions as worker","meta":{"intent":"incomplete"}}}`
	for _, tc := range []struct {
		name string
		run  func(t *testing.T, vars *variables, capture *instructionCapture, p *providerInstance, deadline time.Time)
		want string
		wait time.Duration
	}{
		{
			name: "missing at absolute deadline",
			run: func(t *testing.T, vars *variables, _ *instructionCapture, _ *providerInstance, _ time.Time) {
				// A normal step binding cannot stand in for the event.
				if err := vars.commit(map[string]match.Value{"wake.nonce": {V: "unvalidated"}}); err != nil {
					t.Fatal(err)
				}
				time.Sleep(3 * time.Second)
			},
			want: "variable not bound in time", wait: 17 * time.Second,
		},
		{
			name: "late event",
			run: func(t *testing.T, vars *variables, capture *instructionCapture, p *providerInstance, deadline time.Time) {
				time.Sleep(time.Until(deadline) + time.Second)
				p.readEvents(strings.NewReader(string(instructionsEvent(t, providerIntent))), vars, capture)
			},
			want: "instructions notification arrived after scoped join deadline",
		},
		{
			name: "different intent",
			run: func(t *testing.T, vars *variables, capture *instructionCapture, p *providerInstance, _ time.Time) {
				p.readEvents(strings.NewReader(string(instructionsEvent(t, otherIntent))), vars, capture)
			},
			want: "instructions notification intent differs from scoped join",
		},
		{
			name: "malformed",
			run: func(_ *testing.T, vars *variables, capture *instructionCapture, p *providerInstance, _ time.Time) {
				p.readEvents(strings.NewReader(malformedInstructionEvent), vars, capture)
			},
			want: "instructions notification malformed",
		},
		{
			name: "child exit",
			run: func(_ *testing.T, vars *variables, capture *instructionCapture, p *providerInstance, _ time.Time) {
				p.readEvents(strings.NewReader(`{"event":"attach_exited"}`+"\n"+malformedInstructionEvent), vars, capture)
			},
			want: "no instructions notification",
		},
		{
			name: "cancellation",
			run: func(_ *testing.T, vars *variables, _ *instructionCapture, _ *providerInstance, _ time.Time) {
				done := make(chan struct{})
				close(done)
				vars.done = done
			},
			want: "execution canceled",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var vars variables
				vars.seed(nil)
				scope := instructionScope{"worker", providerConversation}
				deadline := time.Now().Add(20 * time.Second)
				if err := vars.commitResponse(map[string]match.Value{"wake.intent": {V: providerIntent}},
					scopedJoinReply(t, providerIntent, deadline), scope); err != nil {
					t.Fatal(err)
				}
				capture := vars.captureInstructions("wake", scope, false)
				p := &providerInstance{changed: make(chan struct{})}
				tc.run(t, &vars, capture, p, deadline)
				start := time.Now()
				value, err := vars.Lookup("wake.nonce")
				if elapsed := time.Since(start); elapsed != tc.wait || err == nil || err.Error() != tc.want || value.V != nil {
					t.Fatalf("lookup returned %v at %s, want %q at %s", err, elapsed, tc.want, tc.wait)
				}
			})
		})
	}
}

func TestAttachRestartWaitsForDelivery(t *testing.T) {
	pkg := providerLoad(t, frozenProviderPackage())
	for _, id := range []string{"attach-restart", "attach-restart-expired"} {
		t.Run(id, func(t *testing.T) {
			vector := integrationVector(t, pkg, id)
			testDelayedRestartDelivery(t, vector.Steps[10:12], vector.Pointer)
		})
	}
}

func testDelayedRestartDelivery(t *testing.T, steps []model.Step, pointer string) {
	t.Helper()
	const delivery = "d-synthetic00000000000000001"
	synctest.Test(t, func(t *testing.T) {
		x := &executor{}
		x.vars.seed(map[string]match.Value{"d.w": {V: delivery}})
		commands, control := io.Pipe()
		defer commands.Close()
		defer control.Close()
		p := &providerInstance{control: json.NewEncoder(control), changed: make(chan struct{})}
		x.provider().latest = p
		input, output := io.Pipe()
		defer input.Close()
		go p.readEvents(input, &x.vars, nil)
		finished := make(chan struct{})
		defer close(finished)
		wakeArgs := providerWakeArgs(providerConversation)
		go func() {
			defer output.Close()
			var command fakeprovider.Control
			if err := json.NewDecoder(commands).Decode(&command); err != nil || command.Op != "restart" {
				t.Errorf("expected restart control, got %q (%v)", command.Op, err)
				return
			}
			wire := json.NewEncoder(output)
			_ = wire.Encode(fakeprovider.Event{Kind: "attach_exited"})
			_ = wire.Encode(fakeprovider.Event{Kind: "config_read", Args: wakeArgs})
			_ = wire.Encode(fakeprovider.Event{Kind: "handshake_done"})
			time.Sleep(3500 * time.Millisecond)
			_ = wire.Encode(fakeprovider.Event{Kind: "notification", Params: json.RawMessage(
				`{"meta":{"deliveries":["d-other00000000000000000001"]}}`)})
			time.Sleep(500 * time.Millisecond)
			_ = wire.Encode(fakeprovider.Event{Kind: "notification", Params: json.RawMessage(
				`{"meta":{"deliveries":["` + delivery + `"]}}`)})
			<-finished
		}()
		if err := p.start(t.Context(), x, fakeprovider.Control{Op: "restart", Mode: "consented", Args: wakeArgs}); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		err := x.runSteps(t.Context(), steps, nil, pointer)
		elapsed := time.Since(start)
		t.Logf("matching provider event scheduled at 4s, assertion returned at %s", elapsed)
		if err != nil {
			t.Fatal(err)
		}
		if elapsed != 4*time.Second {
			t.Fatalf("assertion should return when the matching event arrives, got %s", elapsed)
		}
		missing := "d-missing00000000000000001"
		start = time.Now()
		err = handleFakeProviderAssert(t.Context(), x, providerAssertArgs{Include: &missing})
		if elapsed := time.Since(start); !errors.Is(err, errDeliveryNotFound) || elapsed != 0 {
			t.Fatalf("second inclusion returned %v after %s, want missing delivery immediately", err, elapsed)
		}
	})
}

func TestCachedWakeDeliveryMustArriveDuringFault(t *testing.T) {
	pkg := providerLoad(t, filepath.Join("..", "..", "..", "docs", "design", "slice-4a-contracts"))
	vector := integrationVector(t, pkg, "wake-notify-cached-on")
	const delivery = "d-synthetic00000000000000001"
	synctest.Test(t, func(t *testing.T) {
		x := &executor{}
		x.vars.seed(map[string]match.Value{
			"d.fault-direct":   {V: delivery},
			"d.unhinted-group": {V: "d-other00000000000000000001"},
		})
		p := &providerInstance{changed: make(chan struct{})}
		x.provider().latest = p
		lateEvent := providerJSON(t, fakeprovider.Event{Kind: "notification", Params: json.RawMessage(
			`{"meta":{"deliveries":["` + delivery + `"]}}`)})
		finished := make(chan struct{})
		defer func() { <-finished }()
		go func() {
			defer close(finished)
			// Model a product that emits the direct hint only after recovery.
			time.Sleep(5 * time.Second)
			p.readEvents(strings.NewReader(string(lateEvent)), &x.vars, nil)
		}()
		start := time.Now()
		err := x.runSteps(t.Context(), vector.Steps[7:9], nil, vector.Pointer)
		elapsed := time.Since(start)
		if !errors.Is(err, errDeliveryNotFound) || elapsed != 4*time.Second {
			t.Fatalf("fault-window assertion returned %v at %s, want missing delivery at 4s", err, elapsed)
		}
	})
}

func TestFakeProviderAssertDeliveryWaitBounds(t *testing.T) {
	delivery := "d-synthetic00000000000000001"
	for _, tc := range []struct {
		name    string
		args    providerAssertArgs
		events  []fakeprovider.Event
		elapsed time.Duration
		want    string
	}{
		{
			name: "missing delivery", args: providerAssertArgs{Include: &delivery},
			elapsed: promiseWait, want: "fake_provider_assert: notification_deliveries_include not found",
		},
		{
			name: "attach exited", args: providerAssertArgs{Include: &delivery},
			events: []fakeprovider.Event{{Kind: "attach_exited"}},
			want:   "fake_provider_assert: notification_deliveries_include not found",
		},
		{
			name: "exclude checks immediately", args: providerAssertArgs{Exclude: &delivery},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				x := &executor{}
				x.provider().latest = &providerInstance{
					changed: make(chan struct{}), events: tc.events, restartDeliveryPending: true,
				}
				start := time.Now()
				err := handleFakeProviderAssert(t.Context(), x, tc.args)
				if elapsed := time.Since(start); elapsed != tc.elapsed {
					t.Fatalf("assertion waited %s, want %s", elapsed, tc.elapsed)
				}
				got := ""
				if err != nil {
					got = err.Error()
				}
				if got != tc.want {
					t.Fatalf("assertion got %q, want %q", got, tc.want)
				}
			})
		})
	}
}

func testProviderDeclined(t *testing.T, bins providerBinaries) {
	for _, mode := range []string{"declined", "consented"} {
		t.Run(mode, func(t *testing.T) {
			x := providerTestExecutor(t, bins)
			providerTestStart(t, x, providerStep{
				"deliveries": []string{"sample-delivery"}, "exit_after_notifications": true,
			}, mode)
			waitAttachExited(t, x, 0)
			initialized, delivery := true, "sample-delivery"
			assert := func(args providerAssertArgs, want string) {
				t.Helper()
				err := handleFakeProviderAssert(x.ctx, x, args)
				got := ""
				if err != nil {
					got = err.Error()
				}
				if got != want {
					t.Fatalf("assertion got %q, want %q", got, want)
				}
			}
			assert(providerAssertArgs{Initialized: &initialized}, "")
			if mode == "declined" {
				assert(providerAssertArgs{Include: &delivery}, "fake_provider_assert: notification_deliveries_include not found")
				assert(providerAssertArgs{Exclude: &delivery}, "")
			} else {
				assert(providerAssertArgs{Include: &delivery}, "")
				assert(providerAssertArgs{Exclude: &delivery}, "fake_provider_assert: notification_deliveries_exclude found")
			}
		})
	}
}

func testModeOnlySetup(t *testing.T, bins providerBinaries) {
	x := providerTestExecutor(t, bins)
	start := time.Now()
	if err := handleFakeProvider(x.ctx, x, fakeProviderArgs{Channel: "declined"}); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 500*time.Millisecond || x.provider().latest != nil {
		t.Fatal("mode-only setup did not return promptly without launching")
	}
	providerTestStart(t, x, providerStep{
		"deliveries": []string{"sample-delivery"}, "exit_after_notifications": true,
	}, "consented")
	waitAttachExited(t, x, 0)
	p := x.provider().latest
	p.mu.Lock()
	cursor := len(p.events)
	p.mu.Unlock()
	if err := handleFakeProvider(x.ctx, x, fakeProviderArgs{Channel: "declined"}); err != nil {
		t.Fatal(err)
	}
	if x.provider().latest != p {
		t.Fatal("mode-only change replaced the running provider")
	}
	if err := handleAttachRestart(x.ctx, x, attachRestartArgs{Actor: "worker"}); err != nil {
		t.Fatal(err)
	}
	waitAttachExited(t, x, cursor)
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, event := range p.events[cursor:] {
		if event.Kind == "notification" {
			t.Fatal("restart did not honor declined mode")
		}
	}
}

func testInstructionsValidation(t *testing.T, bins providerBinaries) {
	for _, kind := range []string{"malformed", "missing-digest", "none", "bad-intent", "bad-digest",
		"example-intent", "example-nonce", "short-nonce", "padded-nonce", "noncanonical-nonce"} {
		t.Run(kind, func(t *testing.T) {
			reason := "instructions notification malformed"
			if kind == "none" {
				reason = "no instructions notification"
			}
			behavior := providerStep{"instructions": kind, "exit_after_notifications": true}
			steps := append(providerBase(t, behavior, "consented"),
				providerAssert(providerStep{"mcp_initialized": true}), providerCheck("wake.nonce"))
			providerRun(t, bins, nil, steps, "/vectors/0/steps/4: "+reason)
			x := providerTestExecutor(t, bins)
			providerTestStart(t, x, behavior, "consented")
			for _, suffix := range []string{".nonce", ".intent", ".digest"} {
				value, err := x.vars.Lookup("wake" + suffix)
				if value.V != nil || err == nil || err.Error() != reason {
					t.Fatalf("invalid instructions released %s", suffix)
				}
			}
		})
	}

	x := providerTestExecutor(t, bins)
	providerTestStart(t, x, providerStep{}, "consented")
	value, err := x.vars.Lookup("wake.nonce")
	if err != nil || value.V != providerSentinel || !value.Secret || x.vars.redact(providerSentinel) != "<secret>" {
		t.Fatal("captured nonce is not stored and redacted as a secret")
	}
}

func attemptSequence(t *testing.T, behavior string, readNonce string) []providerStep {
	return attemptSequenceWithBehavior(t, providerStep{"candidate": behavior}, readNonce)
}

func attemptSequenceWithBehavior(t *testing.T, behavior providerStep, readNonce string) []providerStep {
	return []providerStep{
		providerCLI(0, providerConversation, "conversation", "--conversation", providerConversation),
		providerBehavior(t, behavior),
		providerSubst(providerCLI(3, "unknown", "governance", "acknowledge", "--conversation", providerConversation,
			"--channel-nonce", "nonce"), map[string]string{"/cli/argv/6": "fixture.channel_proof"}),
		providerHarness("read_attempt", providerStep{
			"actor": "worker", "into": "attempt", "expect_state": "unknown", "channel_nonce": readNonce,
		}),
	}
}

func providerReplay() providerStep {
	return providerSubst(providerCLI(0, "ok", "governance", "acknowledge", "--attempt", "id"),
		map[string]string{"/cli/argv/4": "attempt"})
}

func providerCandidate(args providerStep) providerStep {
	args["actor"], args["conversation"] = "worker", providerConversation
	return providerHarness("channel_candidate_assert", args)
}

func testAttemptNonce(t *testing.T, bins providerBinaries) {
	const reason = "/vectors/0/steps/3: attempt channel nonce differs"
	providerRun(t, bins, nil, attemptSequence(t, "", "fixture.channel_proof"), "")
	preset := map[string]match.Value{"different.nonce": {V: "wrong-synthetic-nonce", Secret: true}}
	providerRun(t, bins, preset, attemptSequence(t, "", "different.nonce"), reason)
	for _, condition := range []string{"dropped", "changed"} {
		t.Run(condition, func(t *testing.T) {
			steps := attemptSequenceWithBehavior(t, providerStep{"attempt_nonce": condition}, "fixture.channel_proof")
			providerRun(t, bins, nil, steps, reason)
		})
	}
}

func testCandidateReplayOrder(t *testing.T, bins providerBinaries) {
	for _, condition := range []string{"", "early"} {
		steps := append(attemptSequence(t, condition, "fixture.channel_proof"),
			providerCandidate(providerStep{"absent": true}), providerReplay(),
			providerCandidate(providerStep{"nonce": "fixture.channel_proof"}))
		want := ""
		if condition == "early" {
			want = "/vectors/0/steps/4: candidate file present"
		}
		providerRun(t, bins, nil, steps, want)
	}
}

func testCandidateNegative(t *testing.T, bins providerBinaries) {
	for _, tc := range []struct{ behavior, reason string }{
		{"missing", "channel candidate file missing"},
		{"wrong", "channel candidate nonce differs"},
		{"loose", "channel candidate file is not owner-only"},
	} {
		steps := append(attemptSequence(t, tc.behavior, "fixture.channel_proof"), providerReplay(),
			providerCandidate(providerStep{"nonce": "fixture.channel_proof"}))
		providerRun(t, bins, nil, steps, "/vectors/0/steps/5: "+tc.reason)
	}
}

func testProviderSentinel(t *testing.T, bins providerBinaries) {
	for id, reason := range map[string]string{
		"provider-sentinel-valid":     "fake_provider_assert: notification_menu_choice not found",
		"provider-sentinel-malformed": "instructions notification malformed",
	} {
		for _, jsonReport := range []bool{false, true} {
			args := []string{"run", "--cli", bins.cli, "--listen-host", "127.0.0.1", "--only", id}
			if jsonReport {
				args = append(args, "--json")
			}
			args = append(args, providerPackage())
			cmd := exec.CommandContext(t.Context(), bins.runner, args...)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if strings.Contains(string(out), providerSentinel) || strings.Contains(stderr.String(), providerSentinel) {
				t.Fatal("provider report exposed a nonce")
			}
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 ||
				!strings.Contains(string(out), reason) {
				t.Fatalf("provider report did not fail as expected: %s %s", out, stderr.String())
			}
			if jsonReport {
				var report Report
				if err := json.Unmarshal(out, &report); err != nil {
					t.Fatal(err)
				}
				assertResults(t, report, map[string]string{id: "failed"})
			} else if !strings.Contains(string(out), "failed "+id) {
				t.Fatal("text report did not mark the selected vector failed")
			}
		}
	}
}

func testProviderPrograms(t *testing.T, bins providerBinaries) {
	ca := filepath.Join(t.TempDir(), "sample-ca")
	if err := os.WriteFile(ca, []byte("synthetic trust root"), 0600); err != nil {
		t.Fatal(err)
	}
	preset := map[string]match.Value{"trust_root_file": {V: ca}}
	for _, tc := range []struct {
		mode, output string
		exit         int
	}{
		{"fake", "signed in", 0},
		{"logged_out", "signed out", 1},
	} {
		steps := []providerStep{
			providerHarness("write_cli_state", providerStep{
				"actor": "worker", "include": []string{}, "programs": tc.mode,
			}),
			providerCLI(tc.exit, tc.output, "login"),
		}
		providerRun(t, bins, preset, steps, "")
		steps[1] = providerCLI(1-tc.exit, tc.output, "login")
		providerRun(t, bins, preset, steps, "/vectors/0/steps/1: CLI exit code differs")
	}
}

func TestProviderPreflight(t *testing.T) {
	pkg := providerLoad(t, frozenProviderPackage())
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			setup := suite.Setup
			if vector.Setup != nil {
				setup = *vector.Setup
			}
			chain, ok := fixtureChain(pkg, setup)
			if !ok {
				t.Fatalf("unresolved fixtures for %s", vector.ID)
			}
			reason, _ := Preflight(chain, &vector, Managed, "linux")
			switch reason {
			case "harness:fake_provider", "harness:fake_provider_assert", "harness:attach_restart", "harness:channel_candidate_assert":
				t.Errorf("%s still pending for %s", vector.ID, reason)
			}
		}
	}
	candidate := func(args providerStep) *model.Vector {
		return &model.Vector{Steps: testSteps(t, string(providerJSON(t, []providerStep{providerCandidate(args)})))}
	}
	for _, args := range []providerStep{
		{"nonce": "n"},
		{"absent": true},
	} {
		if reason, pending := Preflight(nil, candidate(args), Managed, "windows"); reason != "" || pending {
			t.Fatalf("Windows candidate preflight: %q, %t", reason, pending)
		}
	}
	reg := builtinRegistry()
	if reason, pending := preflightWith(reg, nil, candidate(providerStep{"absent": true}), Managed, "linux"); !pending ||
		reason != "harness:channel_candidate_assert" {
		t.Fatal("missing registration control was not pending")
	}
}

func TestRecAckNonceLostWiring(t *testing.T) {
	pkg := providerLoad(t, frozenProviderPackage())
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if vector.ID != "rec-ack-nonce-lost" {
				continue
			}
			for i, step := range vector.Steps {
				if step.Label != "ack-replay" {
					continue
				}
				if i < 2 || i+1 >= len(vector.Steps) {
					t.Fatal("replay requires an attempt check and surrounding candidate checks")
				}
				assertArgs := func(step model.Step, action string, expected providerStep) {
					t.Helper()
					if step.Harness == nil || step.Harness.Action != action {
						t.Fatalf("%s must be next to replay", action)
					}
					var args providerStep
					if err := json.Unmarshal(step.Harness.Args, &args); err != nil {
						t.Fatal(err)
					}
					for key, value := range expected {
						if args[key] != value {
							t.Fatalf("%s has wrong %s", action, key)
						}
					}
				}
				assertArgs(vector.Steps[i-2], "read_attempt", providerStep{
					"actor": "worker3", "into": "ackatt", "expect_state": "unknown", "channel_nonce": "worker3.channel_proof",
				})
				assertArgs(vector.Steps[i-1], "channel_candidate_assert", providerStep{
					"actor": "worker3", "conversation": "example-conv-worker3", "absent": true,
				})
				assertArgs(vector.Steps[i+1], "channel_candidate_assert", providerStep{
					"actor": "worker3", "conversation": "example-conv-worker3", "nonce": "worker3.channel_proof",
				})
				return
			}
		}
	}
	t.Fatal("missing rec-ack-nonce-lost replay")
}

func TestChannelCandidateAssertsOwnerAndNonce(t *testing.T) {
	x := workspaceExecutor(t, t.TempDir())
	x.vars.seed(map[string]match.Value{"worker.nonce": {V: providerSentinel, Secret: true}})
	dirs, err := x.actor("worker")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(dirs.state, "agent-bus", "channel")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, providerConversation+".nonce")
	args := candidateArgs{Actor: "worker", Conversation: providerConversation, Nonce: new("worker.nonce")}
	check := func(want string) {
		t.Helper()
		err := handleChannelCandidateAssert(t.Context(), x, args)
		if (err == nil && want != "") || (err != nil && err.Error() != want) {
			t.Fatalf("candidate assertion = %v, want %q", err, want)
		}
	}
	check("channel candidate file missing")
	if err := x.changeFile("write_file", "", path, providerSentinel+"\n", "0640"); err != nil {
		t.Fatal(err)
	}
	check("channel candidate file is not owner-only")
	if err := platform.WriteAtomic(path, []byte("different\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check("channel candidate nonce differs")
	if err := platform.WriteAtomic(path, []byte(providerSentinel+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check("")
	args.Nonce, args.Absent = nil, new(true)
	check("candidate file present")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	check("")
}

func TestProviderCandidateSchema(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(frozenProviderPackage())); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "vectors", "cli-recovery.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	marker := []byte(`"conversation": "example-conv-worker3",
              "absent": true`)
	mutated := []byte(strings.Replace(string(raw), string(marker), string(marker)+`,"nonce":"worker3.channel_proof"`, 1))
	if string(mutated) == string(raw) {
		t.Fatal("candidate schema control did not change a step")
	}
	if err := os.WriteFile(path, mutated, 0600); err != nil {
		t.Fatal(err)
	}
	pkg := providerLoad(t, dir)
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:vector:1#/$defs/harness_step")
	if err != nil {
		t.Fatal(err)
	}
	var selected model.Step
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if vector.ID != "rec-ack-nonce-lost" {
				continue
			}
			for _, step := range vector.Steps {
				if step.Harness != nil && step.Harness.Action == "channel_candidate_assert" && hasHarnessArg(step, "absent") {
					selected = step
				}
			}
		}
	}
	if selected.Harness == nil {
		t.Fatal("candidate schema control step missing")
	}
	var step providerStep
	if err := json.Unmarshal(selected.Raw, &step); err != nil {
		t.Fatal(err)
	}
	failure, ok := schema.Validate(step).(*jsonschema.ValidationError)
	if !ok {
		t.Fatal("expected harness schema rejection")
	}
	for len(failure.Causes) == 1 {
		failure = failure.Causes[0]
	}
	if len(failure.Causes) != 0 || strings.Join(failure.InstanceLocation, "/") != "harness/args" {
		t.Fatalf("want a single harness schema finding at the candidate arguments, got %v", failure)
	}
	args := step["harness"].(map[string]any)["args"].(map[string]any)
	delete(args, "nonce")
	if err := schema.Validate(step); err != nil {
		t.Fatalf("absent-only assertion rejected: %v", err)
	}
	args["nonce"] = "worker3.channel_proof"
	delete(args, "absent")
	if err := schema.Validate(step); err != nil {
		t.Fatalf("nonce-only assertion rejected: %v", err)
	}
}

// TestReceiverHandoverTrace uses the same controller and the same local journal
// for both receiver processes. Only the first confirm reply is suppressed.
func TestReceiverHandoverTrace(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "agent-bus")
	if output, err := exec.Command("go", "build", "-tags", "contractclock", "-o", bin, "../../../cmd/agent-bus").CombinedOutput(); err != nil {
		t.Fatalf("build tagged receiver: %v\n%s", err, output)
	}
	for _, name := range []string{"committed_reply_loss", "zero_byte_first_send"} {
		t.Run(name, func(t *testing.T) {
			pkg := providerLoad(t, filepath.Join("..", "..", "..", "docs", "design", "slice-4-contracts"))
			vector := integrationVector(t, pkg, "sr-claim-paused")
			vector.Steps = append(vector.Steps[:1:1], testSteps(t, `[{"harness":{"action":"receiver_trace","args":{}}}]`)...)
			pkg.Suites = []*model.Suite{{File: "vectors/seat-ready.json", Setup: "seated", Vectors: []model.Vector{vector}}}
			reg := defaultRegistry()
			reg.add(registration{name: "receiver_trace", handler: func(ctx context.Context, x *executor, _ model.Step, _ []byte, _ string) error {
				return receiverTrace(t, ctx, x, name == "zero_byte_first_send")
			}})
			report := runWithRegistry(t.Context(), pkg, Options{CLI: bin, ListenHost: "127.0.0.1", LogicalTime: true}, reg)
			if len(report.Results) == 1 && report.Results[0].Outcome == "pending" && report.Results[0].Reason == "os:"+runtime.GOOS {
				t.Skip(report.Results[0].Reason)
			}
			if report.Passed != 1 {
				t.Fatalf("receiver trace: %+v", report)
			}
		})
	}
}

func receiverTrace(t *testing.T, ctx context.Context, x *executor, firstSend bool) error {
	conv, delivery := x.vars.storedString("launch.1.conv"), x.vars.storedString("d.q")
	if err := x.writeCLIState(providerJSON(t, cliStateArgs{Actor: "worker2", Conversation: &conv})); err != nil {
		return err
	}
	type event struct {
		operation, key, result string
		epoch                  uint64
	}
	events := make(chan event, 8)
	interrupted := make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var call struct {
			Delivery, Key string
			Epoch         uint64
		}
		if json.NewDecoder(r.Body).Decode(&call) != nil || call.Delivery != delivery {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		answer, reference, _ := providerLedger(x).handover(call.Key, true, false)
		if firstSend {
			if err := x.handoverProof(reference, "provider_received", call.Key, 0); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			relay := x.relayState()
			witness := sync.OnceFunc(func() { close(interrupted) })
			relay.mu.Lock()
			relay.beforeTLS = func() error {
				if receiverJournalResult(x, "", delivery, 1) == "/journaled" {
					witness()
				}
				return errors.New("fixture TLS interruption")
			}
			relay.mu.Unlock()
		}
		events <- event{"provider", call.Key, answer, call.Epoch}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer provider.Close()
	arm := func(operation, mode string) {
		rule := relayRule{Mode: mode, Times: 1, inspect: func(req *http.Request, reply *http.Response) {
			var envelope struct {
				Code     string
				Replayed bool
				Data     struct {
					Delivery struct {
						EffectKey string `json:"effect_key"`
						Epoch     uint64 `json:"handover_epoch"`
					}
				}
			}
			raw, _ := io.ReadAll(reply.Body)
			_ = reply.Body.Close()
			reply.Body = io.NopCloser(bytes.NewReader(raw))
			_ = json.Unmarshal(raw, &envelope)
			result := envelope.Code
			if envelope.Replayed {
				result += "/replayed"
			}
			if operation == "confirm" {
				result += receiverJournalResult(x, req.Header.Get("Idempotency-Key"), delivery, envelope.Data.Delivery.Epoch)
			}
			key := req.Header.Get("Idempotency-Key")
			if operation == "claim" {
				key = envelope.Data.Delivery.EffectKey
			}
			events <- event{operation, key, result, envelope.Data.Delivery.Epoch}
		}}
		rule.Match.Method, rule.Match.Path = http.MethodPost, "/v1/wake/handover-"+operation
		relay := x.relayState()
		relay.mu.Lock()
		relay.rules = append(relay.rules, rule)
		relay.mu.Unlock()
	}
	start := func() (func(), error) {
		child, err := x.command(ctx, "worker2", []string{"attach", "--conversation", conv}, nil)
		if err != nil {
			return nil, err
		}
		child.Env = append(child.Env, "AGENT_BUS_CONTRACT_HANDOVER="+provider.URL)
		input, err := child.StdinPipe()
		if err != nil {
			return nil, err
		}
		if err := child.Start(); err != nil {
			return nil, err
		}
		stop := sync.OnceFunc(func() {
			_ = input.Close()
			if err := child.Wait(); err != nil {
				t.Logf("receiver exit: %v", err)
			}
		})
		_, err = io.WriteString(input, "{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}\n")
		return stop, err
	}
	next := func() event {
		select {
		case observed := <-events:
			t.Logf("%s %s epoch=%d", observed.operation, observed.result, observed.epoch)
			return observed
		case <-time.After(promiseWait):
			return event{result: "missing"}
		case <-ctx.Done():
			return event{result: "canceled"}
		}
	}
	arm("claim", "")
	if !firstSend {
		arm("confirm", "drop_reply")
	}
	dropped := x.relayState().replyGeneration()
	stop, err := start()
	if err != nil {
		return err
	}
	defer stop()
	claim := next()
	wantKey := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf(`["handover",%q]`, delivery))))
	if claim != (event{"claim", wantKey, "ok", 1}) {
		return fmt.Errorf("expected a fresh committed H1 before dispatch, got %s %s epoch %d", claim.operation, claim.result, claim.epoch)
	}
	if got := next(); got != (event{"provider", wantKey, "accepted", 1}) {
		return fmt.Errorf("expected explicit acceptance for original key and epoch, got %s %s", got.operation, got.result)
	}
	if firstSend {
		check, cancel := context.WithTimeout(ctx, promiseWait)
		defer cancel()
		select {
		case <-interrupted:
		case <-check.Done():
			return errors.New("TLS interruption did not observe the H2 journal")
		}
		for receiverJournalResult(x, "", delivery, 1) != "/no-journal" {
			if pause(check, 10*time.Millisecond) != nil {
				return errors.New("zero-byte H2 did not settle")
			}
		}
		stop()
		if err := x.waitLogical(ctx, 5*time.Second); err != nil {
			return err
		}
		step := model.HTTPStep{Method: "POST", Path: "/v1/message/reconcile",
			Auth: json.RawMessage(`{"bearer":"worker2.session_bearer"}`), IdempotencyKey: new("wp04-zero-byte-reconcile"),
			Body: fmt.Appendf(nil, `{"schema_version":1,"delivery":%q,"facet":"handover","outcome":"done","evidence":{"kind":"provider_received","reference":"example-job-1","effect_key":%q}}`, delivery, wantKey)}
		reply, err := x.sendHTTP(ctx, &step, "", false)
		if err != nil || reply.Status != 200 || !bytes.Contains(reply.Body, []byte(`"handover":"handed"`)) ||
			providerLedger(x).calls(wantKey) != 1 || providerLedger(x).effects(wantKey) != 1 {
			return errors.New("expiry and provider receipt did not recover the sole applied effect")
		}
		return nil
	}
	confirm := next()
	if confirm.operation != "confirm" || confirm.key == "" || confirm.result != "ok/journaled" || confirm.epoch != 1 {
		return fmt.Errorf("expected persisted committed H2, got %s %s", confirm.operation, confirm.result)
	}
	select {
	case <-dropped:
	case <-time.After(promiseWait):
		return errors.New("committed H2 reply was not dropped")
	}
	if !slices.ContainsFunc(x.relayState().droppedReplies(), func(drop relayDrop) bool { return drop.Path == "/v1/wake/handover-confirm" }) {
		return errors.New("committed H2 reply was not dropped")
	}
	stop()
	arm("confirm", "")
	restart, err := start()
	if err != nil {
		return err
	}
	defer restart()
	if got := next(); got != (event{"confirm", confirm.key, "ok/replayed/journaled", 1}) {
		return fmt.Errorf("expected receiver-only H2 replay under original key and epoch, got %s %s", got.operation, got.result)
	}
	ledger := providerLedger(x)
	if calls, effects := ledger.calls(wantKey), ledger.effects(wantKey); calls != 1 || effects != 1 || len(events) != 0 {
		return fmt.Errorf("expected one dispatch and one effect, got %d calls, %d effects and %d extra events", calls, effects, len(events))
	}
	return nil
}

func receiverJournalResult(x *executor, key, delivery string, epoch uint64) string {
	dirs, err := x.actor("worker2")
	if err != nil {
		return "/no-journal"
	}
	dir := filepath.Join(dirs.state, "agent-bus", "attempts")
	files, _ := os.ReadDir(dir)
	for _, file := range files {
		raw, _ := x.workspaceRead(filepath.Join(dir, file.Name()))
		var attempt struct {
			Operation string
			Key       string `json:"retry_key"`
			Intent    struct {
				Body struct {
					Delivery string
					Epoch    uint64 `json:"handover_epoch"`
				}
			}
		}
		if json.Unmarshal(raw, &attempt) == nil && attempt.Operation == "wake.handover_confirm" &&
			(key == "" || attempt.Key == key) && attempt.Intent.Body.Delivery == delivery && attempt.Intent.Body.Epoch == epoch {
			return "/journaled"
		}
	}
	return "/no-journal"
}
