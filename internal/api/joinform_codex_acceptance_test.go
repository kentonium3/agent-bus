package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// End-to-end rehearsal of the operator join form on the Codex path (D134):
// the built agent-bus installs its server entry in a scratch Codex home, and
// the server that entry names is started the way Codex starts it, with a
// filtered environment, against the real server handlers. The identity table
// is owned by internal/wake; this file proves the whole path once.

// codexRehearsal is the scratch install the Codex cases share.
type codexRehearsal struct {
	f       *attachAcceptance
	home    string      // HOME of the install and of every server
	path    string      // an empty directory: the PATH of every child, so no codex is ever found
	command string      // the entry's command
	args    []string    // the entry's args
	env     [][2]string // the entry's env table, in file order
	calls   int
}

// buildRehearsalBus builds the agent-bus executable from this tree.
func buildRehearsalBus(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "agent-bus")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-buildvcs=false", "-o", bin, "github.com/kentonium3/agent-bus/cmd/agent-bus")
	build.Dir = waitModuleRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building agent-bus: %v\n%s", err, out)
	}
	return bin
}

// child is a command with exactly the given variables, PATH and HOME. Nothing
// else of the test process's environment reaches it. Windows cannot start a
// process without SystemRoot.
func (r *codexRehearsal) child(ctx context.Context, dir, program string, args []string, env ...[2]string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + r.path, "HOME=" + r.home}
	if root := os.Getenv("SystemRoot"); runtime.GOOS == "windows" && root != "" {
		cmd.Env = append(cmd.Env, "SystemRoot="+root)
	}
	for _, variable := range env {
		cmd.Env = append(cmd.Env, variable[0]+"="+variable[1])
	}
	return cmd
}

// tomlBasic reads the TOML basic string the installer writes.
func tomlBasic(t *testing.T, value string) string {
	t.Helper()
	text, err := strconv.Unquote(strings.TrimSpace(value))
	if err != nil {
		t.Fatal("the entry holds a value that is not a one-line basic string")
	}
	return text
}

// readEntry takes command, args and the env table from the
// [mcp_servers.agent-bus] entry of the scratch config.toml.
func (r *codexRehearsal) readEntry(file string) {
	t := r.f.t
	t.Helper()
	raw, err := os.ReadFile(file)
	attachMust(t, err)
	table := ""
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		key, value, pair := strings.Cut(line, " = ")
		switch {
		case strings.HasPrefix(line, "["):
			table = line
		case !pair:
		case table == "[mcp_servers.agent-bus]" && key == "command":
			r.command = tomlBasic(t, value)
		case table == "[mcp_servers.agent-bus]" && key == "args":
			attachMust(t, json.Unmarshal([]byte(value), &r.args))
		case table == "[mcp_servers.agent-bus.env]":
			r.env = append(r.env, [2]string{key, tomlBasic(t, value)})
		}
	}
}

// codexServer is one server process with its scripted client.
type codexServer struct {
	*formServer
	r      *codexRehearsal
	thread string
	stderr *bytes.Buffer
	close  func() // ends the process as Codex does, by closing its input
}

// start runs the entry's command in dir with the given env table.
func (r *codexRehearsal) start(t *testing.T, dir, thread, initialize string, env [][2]string) *codexServer {
	t.Helper()
	ctx, cancel := context.WithCancel(context.WithoutCancel(t.Context()))
	cmd := r.child(ctx, dir, r.command, r.args, env...)
	stdin, err := cmd.StdinPipe()
	attachMust(t, err)
	stdout, err := cmd.StdoutPipe()
	attachMust(t, err)
	stderr := new(bytes.Buffer)
	cmd.Stderr = stderr
	attachMust(t, cmd.Start())
	// A real process: the first call includes its start and the TLS dial.
	s := &formServer{t: t, f: r.f, input: stdin, budget: 2 * r.f.transportBudget(), changed: make(chan struct{}, 1)}
	read := s.read(stdout)
	server := &codexServer{formServer: s, r: r, thread: thread, stderr: stderr}
	server.close = sync.OnceFunc(func() {
		_ = stdin.Close()
		select {
		case <-read:
		case <-time.After(s.budget):
			_ = cmd.Process.Kill() // this child only
			<-read
		}
		_ = cmd.Wait()
		cancel()
	})
	t.Cleanup(server.close)
	s.initialize(initialize)
	return server
}

// call sends a tool call as Codex does: the thread id rides in params._meta.
func (s *codexServer) call(name, arguments string) int {
	s.t.Helper()
	s.r.calls++
	s.formServer.call(s.r.calls, name, arguments, fmt.Sprintf(`{"threadId":%q,"x-codex-turn-metadata":{"thread_id":%q}}`, s.thread, s.thread))
	return s.r.calls
}

// Risk (FR-006, SC-001, SC-002, R2-5): the Codex path does not reach a bound
// session from the installed entry; the server opens another profile than the
// one that was installed; a cancelled, declined or impossible form joins
// something or blocks the next form; or an unmapped directory is joined.
func TestJoinFormCodexRehearsal(t *testing.T) {
	bin := buildRehearsalBus(t) // before HOME moves, so the build uses its own caches
	root := pinProfile(t, false)
	// The fixture sets HOME and a split profile: config and state apart.
	f := newAttachAcceptance(t)
	// Call id 1 is initialize.
	r := &codexRehearsal{f: f, home: os.Getenv("HOME"), path: filepath.Join(root, "empty-path"), calls: 1}
	attachMust(t, os.Mkdir(r.path, 0700))
	codexHome := filepath.Join(root, "codex-home")
	t.Setenv("CODEX_HOME", codexHome)
	// Before anything runs: every home lies under the test's own directories.
	scratch := filepath.Dir(root) + string(filepath.Separator)
	config, state := os.Getenv("XDG_CONFIG_HOME"), os.Getenv("XDG_STATE_HOME")
	for name, dir := range map[string]string{"HOME": r.home, "CODEX_HOME": codexHome, "XDG_CONFIG_HOME": config, "XDG_STATE_HOME": state} {
		if !strings.HasPrefix(dir, scratch) {
			t.Fatalf("%s is not under the test's temporary directory", name)
		}
	}
	if config == state || !strings.HasPrefix(config, r.home) || !strings.HasPrefix(state, r.home) {
		t.Fatal("the fixture profile is not split into two directories")
	}
	// A different default profile under HOME: the same bus, but no agent. A
	// server that ignores the entry's env opens this one and cannot join.
	client, err := os.ReadFile(f.local.ConfigFile())
	attachMust(t, err)
	decoy := filepath.Join(r.home, ".config", "agent-bus")
	// Owner-only as the product makes it: with a plain MkdirAll's inherited
	// access Windows refuses the profile as unsafe_location before it is read.
	attachMust(t, os.MkdirAll(filepath.Dir(decoy), 0700))
	attachMust(t, platform.CreateOwnerOnlyDir(decoy))
	attachMust(t, platform.WriteAtomic(filepath.Join(decoy, filepath.Base(f.local.ConfigFile())), client, 0600))

	f.mapWorkspace()
	digest := f.publishRole(1, false)
	workspace, err := os.Getwd()
	attachMust(t, err)

	// The installer writes the entry (D7). No codex is on the child's PATH.
	cfg, err := f.local.ReadConfig()
	attachMust(t, err)
	install := r.child(t.Context(), workspace, bin, []string{"install", "configure", "--origin", cfg.Origin, "--hat", cfg.Hat,
		"--machine", cfg.Machine, "--trust-root-file", cfg.TrustRootFile, "--connect", *cfg.Connect, "--agents", "codex", "--json"},
		[2]string{"XDG_CONFIG_HOME", config}, [2]string{"XDG_STATE_HOME", state}, [2]string{"CODEX_HOME", codexHome})
	out, err := install.Output()
	f.noSecret("the install output", out)
	var installed struct {
		Code contract.Code
		Data struct {
			Registration string
			Entry        struct{ File, Case, Readback string } `json:"codex_config"`
		}
	}
	if json.Unmarshal(out, &installed) != nil || err != nil || installed.Code != contract.CodeOK {
		t.Fatalf("install configure --agents codex ended with %q (%v)", installed.Code, err)
	}
	file := filepath.Join(codexHome, "config.toml")
	if got := installed.Data.Entry; got.File != platform.ToContractPath(file) || got.Case != "created" || got.Readback != "could_not_check" || installed.Data.Registration != "present" {
		t.Fatalf("the install reported case %q, readback %q and registration %q for its entry", got.Case, got.Readback, installed.Data.Registration)
	}
	r.readEntry(file)
	wantEnv := [][2]string{{"XDG_CONFIG_HOME", config}, {"XDG_STATE_HOME", state}}
	if !filepath.IsAbs(r.command) || !slices.Equal(r.args, []string{"attach", "--provider", "codex"}) || !slices.Equal(r.env, wantEnv) {
		t.Fatalf("the entry runs %d args with %d env variables, want attach --provider codex with the two profile directories", len(r.args), len(r.env))
	}
	pair := wiringProject + "/" + attachRole + "=" + wiringProject + " · " + attachRole
	// open requires the form with the one pair on a join_form call.
	open := func(s *codexServer, n int) (call int, form string) {
		s.t.Helper()
		call = s.call("join_form", `{}`)
		form, message, options := s.form(n)
		if !slices.Equal(options, []string{pair}) || message != formQuestion {
			s.t.Fatalf("the form lists %q and says %q", options, message)
		}
		return call, form
	}
	// quiet requires that a server's output shows no secret and none of the
	// entry's env values.
	quiet := func(s *codexServer) {
		s.t.Helper()
		s.close()
		s.mu.Lock()
		lines, _ := json.Marshal(s.lines)
		s.mu.Unlock()
		f.noSecret("the server output", lines, s.stderr.Bytes())
		for _, variable := range r.env {
			if bytes.Contains(lines, []byte(variable[1])) || bytes.Contains(s.stderr.Bytes(), []byte(variable[1])) {
				s.t.Fatalf("the server output shows the value of %s", variable[0])
			}
		}
	}

	t.Run("the installed entry joins, acknowledges and reads as the bound session", func(t *testing.T) {
		const thread = "0198c0de-0000-7000-8000-0example0001"
		s := r.start(t, workspace, thread, formInitialize, r.env)
		from := requestCount(f)
		call, form := open(s, 1)
		f.nothingJoined("while the form is open", thread, from)
		s.answer(form, acceptPair(wiringProject, attachRole))
		presented := s.wantCode(call, contract.CodeAcknowledgementRequired)
		if presented.Data.Boundary != "acknowledgement" || presented.Data.Instructions.Digest != digest || presented.Data.Session != nil {
			t.Fatalf("the accepted join stopped at %q, want the worker instructions presented", presented.Data.Boundary)
		}
		joined := s.wantCode(s.call("join_acknowledge", fmt.Sprintf(`{"digest":%q}`, digest)), contract.CodeOK)
		if joined.Data.Boundary != "hand_polling" || joined.Data.Session == nil || joined.Data.Next != nil || len(joined.Data.Choices) != 0 {
			t.Fatalf("the acknowledgement stopped at %q, want hand_polling with a session and no command", joined.Data.Boundary)
		}
		state, err := f.local.ReadConversation(thread)
		attachMust(t, err)
		if state.Session != *joined.Data.Session || state.Project != wiringProject || state.Role != attachRole {
			t.Fatalf("the session is saved for %s as %s, want %s as %s", state.Project, state.Role, wiringProject, attachRole)
		}
		// One bound tool, through the server, as that session.
		before := requestCount(f)
		s.wantCode(s.call("message_read", `{}`), contract.CodeOK)
		bearer := f.sessionBearerHash(thread)
		if !slices.ContainsFunc(requestWindow(f, before), func(r attachRequest) bool { return r.path == "/v1/message/read" && r.bearerHash == bearer }) {
			t.Fatal("message_read did not reach the bus as the joined session")
		}
		quiet(s)
	})

	// R2-5 seen from the other side: without the entry's env the server opens
	// the default profile under HOME, which has no agent, and joins nothing.
	t.Run("without the entry's env the server opens the default profile", func(t *testing.T) {
		const thread = "0198c0de-0000-7000-8000-0example0002"
		s := r.start(t, workspace, thread, formInitialize, nil)
		from := requestCount(f)
		if out := s.outcome(s.call("join_form", `{}`)); out.Code != string(contract.CodeCredentialMissing) || s.forms() != 0 {
			t.Fatalf("a server on the default profile ended join_form with %s and %d forms, want credential_missing and no form", out.Code, s.forms())
		}
		f.nothingJoined("on the default profile", thread, from)
	})

	for name, row := range map[string]struct {
		initialize, answer string
		code               contract.Code
	}{
		"cancel":             {formInitialize, `{"action":"cancel"}`, contract.CodeJoinCancelled},
		"decline":            {formInitialize, `{"action":"decline"}`, contract.CodeJoinDeclined},
		"no form capability": {plainInitialize, "", contract.CodeJoinFormUnavailable},
	} {
		t.Run(name+" joins nothing, and the next form opens", func(t *testing.T) {
			thread := "0198c0de-0000-7000-8000-0example-" + strings.ReplaceAll(name, " ", "-")
			s := r.start(t, workspace, thread, row.initialize, r.env)
			from, forms := requestCount(f), 0
			if row.answer == "" {
				s.wantCode(s.call("join_form", `{}`), row.code)
				// Only a client that can show a form gets one: Codex restarts the server.
				quiet(s)
				s = r.start(t, workspace, thread, formInitialize, r.env)
			} else {
				call, form := open(s, 1)
				s.answer(form, row.answer)
				s.wantCode(call, row.code)
				forms = 1
			}
			f.nothingJoined("after "+name, thread, from)
			s.wantCode(s.call("message_read", `{}`), contract.CodeNotMember) // still unbound
			call, form := open(s, forms+1)
			s.answer(form, `{"action":"cancel"}`)
			s.wantCode(call, contract.CodeJoinCancelled)
			f.nothingJoined("after the next form", thread, from)
			quiet(s)
		})
	}

	// T-10: enrolment takes the workspace from the server's own working
	// directory. One that is not mapped is the operator's work: nothing is
	// joined and the server stays unbound.
	t.Run("an unmapped working directory is operator work", func(t *testing.T) {
		const thread = "0198c0de-0000-7000-8000-0example0003"
		s := r.start(t, physicalTempDir(t), thread, formInitialize, r.env)
		call, form := open(s, 1)
		s.answer(form, acceptPair(wiringProject, attachRole))
		out := s.outcome(call)
		if out.Data.Boundary != "workspace" || out.Data.Actor != "operator" || out.Data.Session != nil {
			t.Fatalf("the join from an unmapped directory ended with %s at %q for %q, want the workspace boundary for the operator", out.Code, out.Data.Boundary, out.Data.Actor)
		}
		s.wantCode(s.call("message_read", `{}`), contract.CodeNotMember)
		if state, err := f.local.ReadConversation(thread); err != nil || state.Session != "" {
			t.Fatal("a session was saved from an unmapped directory")
		}
		quiet(s)
	})
}
