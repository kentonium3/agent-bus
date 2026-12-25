package cli

import (
	"bytes"
	"encoding/json"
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
	"time"

	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	claudeHelperEnv = "AGENT_BUS_TEST_CLAUDE_HELPER" // "terminal" or "pipe": what the helper tells the planner
	fakeRecordEnv   = "AGENT_BUS_TEST_FAKE_RECORD"   // the file the fake provider writes
	fakeExitEnv     = "AGENT_BUS_TEST_FAKE_EXIT"     // the exit code the fake provider returns
)

// fakeRecord is all the fake provider keeps: its argv and the one variable.
type fakeRecord struct {
	Argv  []string `json:"argv"`
	Set   bool     `json:"set"`
	Value string   `json:"value"`
}

// TestMain turns this test binary into the fake provider when it is started
// under the name `claude`, which is how the launcher finds it on the path.
func TestMain(m *testing.M) {
	if strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") == "claude" {
		record := fakeRecord{Argv: os.Args[1:]}
		record.Value, record.Set = os.LookupEnv(launcher.ConversationEnv)
		data, _ := json.Marshal(record)
		if err := os.WriteFile(os.Getenv(fakeRecordEnv), data, 0600); err != nil {
			os.Exit(99)
		}
		exit, _ := strconv.Atoi(os.Getenv(fakeExitEnv))
		os.Exit(exit)
	}
	os.Exit(m.Run())
}

// TestClaudeHelperProcess is the launcher entry in its own process, because a
// process replacement cannot run inside the test process.
func TestClaudeHelperProcess(t *testing.T) {
	mode := os.Getenv(claudeHelperEnv)
	if mode == "" {
		t.Skip("helper process for TestClaudeStart")
	}
	claudeTerminal = func() bool { return mode == "terminal" }
	os.Exit(ClaudeMain(os.Args[slices.Index(os.Args, "--")+1:], os.Stdin, os.Stdout, os.Stderr))
}

type claudeRun struct {
	exit           int
	stdout, stderr string
	record         *fakeRecord // nil when the fake provider never started
}

type claudeBench struct {
	t          *testing.T
	entry      string // the launcher as invoked: a link to the test binary where links exist
	fakeDir    string
	recordFile string
}

func plantProgram(t *testing.T, path string) {
	t.Helper()
	if os.Symlink(os.Args[0], path) == nil {
		return
	}
	data, err := os.ReadFile(os.Args[0])
	if err == nil {
		err = os.WriteFile(path, data, 0700)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func newClaudeBench(t *testing.T) *claudeBench {
	t.Helper()
	scratch := t.TempDir()
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	b := &claudeBench{t: t, entry: filepath.Join(scratch, "bin", "agent-bus"+suffix),
		fakeDir: filepath.Join(scratch, "provider"), recordFile: filepath.Join(scratch, "record.json")}
	for _, dir := range []string{filepath.Dir(b.entry), b.fakeDir, filepath.Join(scratch, "home"), filepath.Join(scratch, "claude-config")} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	plantProgram(t, b.entry)
	plantProgram(t, filepath.Join(b.fakeDir, "claude"+suffix))
	t.Setenv("HOME", filepath.Join(scratch, "home"))
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(scratch, "claude-config"))
	t.Setenv("PATH", b.fakeDir)
	t.Setenv(launcher.ConversationEnv, "outer-conversation") // an outer session's value must never be kept
	t.Setenv(fakeRecordEnv, b.recordFile)
	t.Setenv(fakeExitEnv, "7")
	return b
}

// run starts the launcher against one client profile and reports what it and the fake did.
func (b *claudeBench) run(profile string, terminal bool, args ...string) claudeRun {
	b.t.Helper()
	if err := os.Remove(b.recordFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		b.t.Fatal(err)
	}
	mode := "pipe"
	if terminal {
		mode = "terminal"
	}
	cmd := exec.Command(b.entry, append([]string{"-test.run=^TestClaudeHelperProcess$", "--"}, args...)...)
	cmd.Env = append(os.Environ(), "AGENT_BUS_CLIENT_DIR="+profile, claudeHelperEnv+"="+mode)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if exit := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exit) {
		b.t.Fatal(err)
	}
	run := claudeRun{exit: cmd.ProcessState.ExitCode(), stdout: stdout.String(), stderr: stderr.String()}
	if data, err := os.ReadFile(b.recordFile); err == nil {
		run.record = new(fakeRecord)
		if err := json.Unmarshal(data, run.record); err != nil {
			b.t.Fatal(err)
		}
	}
	return run
}

// started fails unless the fake ran with the launcher printing exactly stderr and nothing on stdout.
func (b *claudeBench) started(label string, run claudeRun, stderr string) fakeRecord {
	b.t.Helper()
	if run.record == nil {
		b.t.Fatalf("%s: the provider never started (exit %d, stderr %q)", label, run.exit, run.stderr)
	}
	if run.exit != 7 || run.stdout != "" || run.stderr != stderr {
		b.t.Errorf("%s: exit %d, stdout %q, stderr %q; want the provider's 7, no stdout, stderr %q", label, run.exit, run.stdout, run.stderr, stderr)
	}
	return *run.record
}

func TestClaudeStart(t *testing.T) {
	// Risk: the session starts without the channel, the provider's exit code is
	// lost, a child that is not attached keeps an outer conversation, a
	// credential reaches a file or output of the launcher, the per-run MCP
	// config is readable by others, or the prune removes a file that is not the
	// launcher's.
	// Risk: the launcher's MCP config starts an attach that joins or offers a
	// role before the operator runs /agent-bus (agent-bus#428).
	b := newClaudeBench(t)
	sentinels := map[string]string{
		"operator bearer":     "example-bearer-7f3a91c2e5",
		"base credential":     "example-base-2d6c40e9b7",
		"trust root":          "example-trust-root-4b8d06af13",
		"registration secret": "example-registration-9c2e75d0b4",
	}
	// A profile holds the secrets; the launcher has no reason to put any of
	// them anywhere. "bare" was never configured. "configured" is what install
	// configure leaves without a registration secret: the client config and the
	// operator's entry, no base credential. "registered" also holds the agent's.
	profile := func(state string) string {
		// Owner-only as the product makes them: on Windows a plain os.Mkdir
		// keeps the inherited DACL, which the bearer-store check refuses.
		dir := filepath.Join(t.TempDir(), "profile")
		if err := platform.CreateOwnerOnlyDir(dir); err != nil {
			t.Fatal(err)
		}
		for name, secret := range map[string]string{"trust-root.crt": "trust root", "registration.secret": "registration secret"} {
			f, err := platform.CreateOwnerOnly(filepath.Join(dir, name))
			if err == nil {
				_, err = f.WriteString(sentinels[secret] + "\n")
				err = errors.Join(err, f.Close())
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if state == "bare" {
			return dir
		}
		local, cfg := NewLocal(dir, dir), configFixture()
		cfg.TrustRootFile, cfg.ProviderProgram = filepath.Join(dir, "trust-root.crt"), "claude"
		err := local.WriteConfig(cfg, nil)
		if err == nil {
			_, err = local.InstallOperator(ProvisioningTuple{Origin: cfg.Origin, Hat: cfg.Hat, TrustRootSHA256: strings.Repeat("0", 64)}, sentinels["operator bearer"])
		}
		if err == nil && state == "registered" {
			err = local.mutateBearers(func(st *bearerStore) (bool, error) {
				st.Base = &baseEntry{wpBase, wpAgent, sentinels["base credential"]}
				return true, nil
			})
		}
		if registered, readErr := local.HasBaseCredential(); err != nil || readErr != nil || registered != (state == "registered") {
			t.Fatalf("%s profile: base credential %t (%v, %v)", state, registered, err, readErr)
		}
		return dir
	}
	// Must-cover: no credential in any written file or output.
	noSecret := func(label string, run claudeRun, files ...string) {
		t.Helper()
		texts := map[string]string{"stdout": run.stdout, "stderr": run.stderr}
		if run.record != nil {
			texts["provider argv"] = strings.Join(run.record.Argv, "\x00")
		}
		for _, file := range files {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("%s: the secret scan cannot read the MCP config: %v", label, err)
			}
			texts[file] = string(data)
		}
		for where, text := range texts {
			for name, sentinel := range sentinels {
				if strings.Contains(text, sentinel) {
					t.Errorf("%s: the %s is in %s", label, name, where)
				}
			}
		}
	}
	const channel = "--dangerously-load-development-channels"
	configured, bare, unregistered := profile("registered"), profile("bare"), profile("configured")
	mcpDir := filepath.Join(configured, "claude")

	// Attached, new ref.
	run := b.run(configured, true)
	got := b.started("attached", run, "")
	if len(got.Argv) != 6 || !slices.Equal(got.Argv, []string{"--session-id", got.Argv[1], "--mcp-config", filepath.Join(mcpDir, got.Argv[1]+".json"), channel, "server:agent-bus"}) ||
		!claudeConfigName.MatchString(got.Argv[1]+".json") {
		t.Fatalf("attached argv = %q", got.Argv)
	}
	ref := got.Argv[1]
	if !got.Set || got.Value != ref {
		t.Errorf("attached: %s set=%t value=%q, want the new ref %q", launcher.ConversationEnv, got.Set, got.Value, ref)
	}
	mcpFile := filepath.Join(mcpDir, ref+".json")
	noSecret("attached", run, mcpFile)
	// Must-cover: owner-only modes.
	if err := ownerOnlyMode(mcpFile, 0600); err != nil {
		t.Errorf("the MCP config is not owner-only: %v", err)
	}
	if err := ownerOnlyMode(mcpDir, 0700); err != nil {
		t.Errorf("the MCP config directory is not owner-only: %v", err)
	}
	// The command is the launcher as invoked: the link, never the file it points to (research.md R8).
	command, _ := json.Marshal(b.entry)
	want := fmt.Sprintf(`{"mcpServers":{"agent-bus":{"command":%s,"args":["attach","--conversation","%s","--wait-for-join"],"env":{}}}}`+"\n", command, ref)
	if data, _ := os.ReadFile(mcpFile); string(data) != want {
		t.Errorf("MCP config = %q, want %q", data, want)
	}

	// Attached, a conversation the operator named: twice, to see the same bytes.
	const named = "0f8fad5b-d9cb-469f-a165-70867728950e"
	namedFile := filepath.Join(mcpDir, named+".json")
	var first []byte
	for range 2 {
		run = b.run(configured, true, "--resume", named)
		got = b.started("resume", run, "")
		if !slices.Equal(got.Argv, []string{"--resume", named, "--mcp-config", namedFile, channel, "server:agent-bus"}) || !got.Set || got.Value != named {
			t.Errorf("resume: argv %q, variable set=%t value=%q", got.Argv, got.Set, got.Value)
		}
		data, err := os.ReadFile(namedFile)
		if err != nil || first != nil && !bytes.Equal(first, data) {
			t.Errorf("resume: MCP config %q after %q (%v)", data, first, err)
		}
		first = data
	}

	// Without the channel: the args unchanged, the one line, the outer value removed.
	got = b.started("unattached", b.run(configured, true, "--continue"), launcher.UnattachedNotice+"\n")
	if !slices.Equal(got.Argv, []string{"--continue"}) || got.Set {
		t.Errorf("unattached: argv %q, variable set=%t", got.Argv, got.Set)
	}

	// Pass-through needs no client config, prints nothing and writes nothing.
	for _, args := range [][]string{{"mcp", "list"}, {"-p", "x"}} {
		run = b.run(bare, true, args...)
		got = b.started("pass-through", run, "")
		if !slices.Equal(got.Argv, args) || got.Set {
			t.Errorf("pass-through %q: argv %q, variable set=%t", args, got.Argv, got.Set)
		}
		noSecret("pass-through", run)
	}
	if _, err := os.Lstat(filepath.Join(bare, "claude")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a pass-through start wrote in the profile: %v", err)
	}

	// A bus fault never stops the operator starting claude (lead ruling, 2026-12-24).
	// A client that was never configured: plain claude, one line saying why, nothing written.
	run = b.run(bare, true, "--model", "opus")
	got = b.started("unconfigured", run, "agent-bus: bus not connected (credential_missing); starting claude without it.\n")
	if !slices.Equal(got.Argv, []string{"--model", "opus"}) || got.Set {
		t.Errorf("unconfigured: argv %q, variable set=%t", got.Argv, got.Set)
	}
	if _, err := os.Lstat(filepath.Join(bare, "claude")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an unconfigured start wrote in the profile: %v", err)
	}
	noSecret("unconfigured", run)

	// Configured, no base credential (install configure --agents without a
	// registration secret): the same plain start, before any MCP file exists.
	run = b.run(unregistered, true, "--model", "opus")
	got = b.started("no credential", run, "agent-bus: bus not connected (credential_missing); starting claude without it.\n")
	if !slices.Equal(got.Argv, []string{"--model", "opus"}) || got.Set {
		t.Errorf("no credential: argv %q, variable set=%t", got.Argv, got.Set)
	}
	if _, err := os.Lstat(filepath.Join(unregistered, "claude")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a start with no credential wrote in the profile: %v", err)
	}
	noSecret("no credential", run)

	// The provider is not on the path.
	t.Setenv("PATH", t.TempDir())
	if run = b.run(configured, true, "mcp", "list"); run.record != nil || run.exit == 0 || run.stderr != "agent-bus: claude is not on the path.\n" {
		t.Errorf("no provider: exit %d, started=%t, stderr %q", run.exit, run.record != nil, run.stderr)
	}
	t.Setenv("PATH", b.fakeDir)

	// Prune: only the launcher's own old files go, and only from its own directory.
	const (
		oldRef   = "11111111-1111-4111-8111-111111111111"
		freshRef = "22222222-2222-4222-8222-222222222222"
		dirRef   = "33333333-3333-4333-8333-333333333333"
		linkRef  = "44444444-4444-4444-8444-444444444444"
	)
	old := time.Now().Add(-31 * 24 * time.Hour)
	plant := func(dir string) []string {
		t.Helper()
		kept := []string{freshRef + ".json", "notes.json", dirRef + ".json", "elsewhere.txt"}
		for _, name := range []string{oldRef + ".json", freshRef + ".json", "notes.json", "elsewhere.txt"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("{}\n"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Mkdir(filepath.Join(dir, dirRef+".json"), 0700); err != nil {
			t.Fatal(err)
		}
		if os.Symlink(filepath.Join(dir, "elsewhere.txt"), filepath.Join(dir, linkRef+".json")) == nil {
			kept = append(kept, linkRef+".json")
		}
		for _, name := range append(slices.Clone(kept), oldRef+".json") {
			if name != freshRef+".json" && name != linkRef+".json" {
				if err := os.Chtimes(filepath.Join(dir, name), old, old); err != nil {
					t.Fatal(err)
				}
			}
		}
		return kept
	}
	present := func(dir string, names ...string) (missing []string) {
		for _, name := range names {
			if _, err := os.Lstat(filepath.Join(dir, name)); err != nil {
				missing = append(missing, name)
			}
		}
		return missing
	}
	kept := plant(mcpDir)
	b.started("prune", b.run(configured, true, "--resume", named), "")
	if missing := present(mcpDir, append(kept, ref+".json", named+".json")...); len(missing) != 0 {
		t.Errorf("the prune removed %q, which is not an old MCP config of the launcher", missing)
	}
	if missing := present(mcpDir, oldRef+".json"); len(missing) == 0 {
		t.Errorf("the prune kept the launcher's 31-day-old MCP config")
	}

	if runtime.GOOS == "windows" {
		return // The rest needs POSIX modes and links.
	}
	// A directory that is not verifiably the launcher's: nothing is removed, and no start writes there.
	open := filepath.Join(t.TempDir(), "open")
	if err := os.Mkdir(open, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(open, 0755); err != nil {
		t.Fatal(err)
	}
	everything := append(plant(open), oldRef+".json")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(mcpDir, link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mcpDir, oldRef+".json"), []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(mcpDir, oldRef+".json"), old, old); err != nil {
		t.Fatal(err)
	}
	pruneClaudeConfigs(open, time.Now())
	pruneClaudeConfigs(link, time.Now())
	if missing := append(present(open, everything...), present(mcpDir, oldRef+".json")...); len(missing) != 0 {
		t.Errorf("the prune removed %q from a directory that is a link or is not owner-only", missing)
	}
	if err := os.Chmod(mcpDir, 0755); err != nil {
		t.Fatal(err)
	}
	names := func() (list []string) {
		entries, _ := os.ReadDir(mcpDir)
		for _, entry := range entries {
			list = append(list, entry.Name())
		}
		return list
	}
	before := names()
	run = b.run(configured, true, "--resume", dirRef)
	got = b.started("readable MCP directory", run, "agent-bus: bus not connected (unsafe_location); starting claude without it.\n")
	if !slices.Equal(got.Argv, []string{"--resume", dirRef}) || got.Set {
		t.Errorf("readable MCP directory: argv %q, variable set=%t", got.Argv, got.Set)
	}
	noSecret("readable MCP directory", run)
	if after := names(); !slices.Contains(before, oldRef+".json") || !slices.Equal(before, after) {
		t.Errorf("a start without the bus changed the MCP directory: %q, then %q", before, after)
	}
}
