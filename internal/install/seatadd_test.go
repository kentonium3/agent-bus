package install

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// seatBus is a scratch bus for seat add: the project's repo list, the seat
// read and the keyed seat write, with every request recorded.
type seatBus struct {
	t               *testing.T
	local           *cli.Local
	cfg             cli.Config
	home            string // the operator's home; the seats root lives under it
	remotes         string // local Git fixtures, reached through the clone URL
	terminal, store string
	mu              sync.Mutex
	repos           []map[string]string
	seat            map[string]any // the stored seat, nil until configured
	menu            []string       // the ids the full seat list shows
	reads           []string
	writes          []seatWrite
	onWrite         func(n int, body map[string]any)
}

type seatWrite struct {
	key  string
	body map[string]any
}

type seatAddReply struct {
	Code     contract.Code
	Data     map[string]any
	NextStep struct{ Command *string } `json:"next_step"`
}

func seatAddFixture(t *testing.T, repos ...string) *seatBus {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("seat add clones with git")
	}
	opts, _ := installOptions(t)
	bus := &seatBus{t: t, remotes: t.TempDir()}
	// The profile homes are printed in every next-step command, so they stay short.
	root := shortTempDir(t)
	bus.home = filepath.Join(root, "home")
	for name, dir := range map[string]string{"HOME": bus.home, "XDG_CONFIG_HOME": filepath.Join(root, "config"), "XDG_STATE_HOME": filepath.Join(root, "state")} {
		maintenanceOK(t, os.Mkdir(dir, 0700))
		t.Setenv(name, dir)
	}
	var err error
	t.Setenv("USERPROFILE", bus.home)
	if runtime.GOOS == "windows" {
		t.Skip("seat add needs the terminal backend")
	}
	bus.terminal = filepath.Join(t.TempDir(), "terminal")
	writeTestFile(t, bus.terminal, "#!/bin/sh\n", 0700)
	opts["terminal-program"] = bus.terminal
	runConfigure(t, opts, contract.CodeOK)
	bus.local, err = cli.DefaultLocal()
	maintenanceOK(t, err)
	bus.cfg, err = bus.local.ReadConfig()
	maintenanceOK(t, err)

	// The clone URL is a constant; Git's own rewrite points it at the fixtures.
	gitConfig := filepath.Join(t.TempDir(), "gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", gitConfig)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	bus.git("", "config", "--file", gitConfig, "url."+filepath.ToSlash(bus.remotes)+"/.insteadOf", cloneURLBase)
	bus.git("", "config", "--file", gitConfig, "user.name", "Example")
	bus.git("", "config", "--file", gitConfig, "user.email", "example@example.invalid")
	for _, repo := range repos {
		bus.repos = append(bus.repos, map[string]string{"repo": repo, "agents_md": "AGENTS.md"})
		bus.remote(repo)
	}

	server := httptest.NewUnstartedServer(http.HandlerFunc(bus.serve))
	ca, cert, key, err := certificates(bus.cfg.Hat, bus.cfg.Origin)
	maintenanceOK(t, err)
	pair, err := tls.X509KeyPair(cert, key)
	maintenanceOK(t, err)
	server.TLS = &tls.Config{Certificates: []tls.Certificate{pair}}
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	t.Cleanup(server.Close)
	maintenanceOK(t, os.WriteFile(bus.cfg.TrustRootFile, ca, 0600))
	address := server.Listener.Addr().String()
	bus.cfg.Connect, bus.cfg.ResponseTimeoutSeconds = &address, 5
	maintenanceOK(t, bus.local.WriteConfig(bus.cfg, nil))
	sum := sha256.Sum256(ca)
	_, err = bus.local.InstallOperator(cli.ProvisioningTuple{Origin: bus.cfg.Origin, Hat: bus.cfg.Hat, TrustRootSHA256: hex.EncodeToString(sum[:])}, "example-operator-bearer")
	maintenanceOK(t, err)
	// A realistic profile: the base credential the seat's first join needs.
	bus.store = filepath.Join(filepath.Dir(bus.local.ConfigFile()), "bearers.json")
	bus.editStore(func(store map[string]any) {
		store["base"] = map[string]string{"id": "c-00000000000000000000000001", "agent": "a-00000000000000000000000001", "bearer": "example-base"}
	})
	return bus
}

// shortTempDir is a physical scratch directory whose path stays short wherever
// TMPDIR points: a next-step command that carries it must fit the frozen
// 300-character cap, and a macOS temporary directory alone is over 80.
func shortTempDir(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		return t.TempDir()
	}
	dir, err := os.MkdirTemp("/tmp", "ab-seat-")
	maintenanceOK(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	dir, err = filepath.EvalSymlinks(dir)
	maintenanceOK(t, err)
	return dir
}

func (b *seatBus) editStore(edit func(map[string]any)) {
	b.t.Helper()
	raw, err := os.ReadFile(b.store)
	maintenanceOK(b.t, err)
	var store map[string]any
	maintenanceOK(b.t, json.Unmarshal(raw, &store))
	edit(store)
	raw, err = json.Marshal(store)
	maintenanceOK(b.t, err)
	maintenanceOK(b.t, platform.WriteAtomic(b.store, raw, 0600))
}

func (b *seatBus) git(dir string, args ...string) string {
	b.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		b.t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// remote creates the local Git fixture behind a listed repo and returns its HEAD.
func (b *seatBus) remote(repo string) string {
	b.t.Helper()
	dir := filepath.Join(b.remotes, filepath.FromSlash(repo)+".git")
	maintenanceOK(b.t, os.MkdirAll(dir, 0700))
	b.git(dir, "init", "-q", "-b", "main")
	maintenanceOK(b.t, os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("example\n"), 0600))
	b.git(dir, "add", "AGENTS.md")
	b.git(dir, "commit", "-q", "-m", "example")
	return b.git(dir, "rev-parse", "HEAD")
}

func (b *seatBus) serve(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer example-operator-bearer" {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write(contract.RefusalEnvelope("http.unresolved", contract.Refuse(contract.CodeUnauthenticated)))
		return
	}
	scope := &contract.Scope{Origin: b.cfg.Origin}
	view := func() map[string]any { return map[string]any{"seat": b.seat} }
	switch r.URL.Path {
	case "/v1/governance/inspect":
		b.reads = append(b.reads, "governance.inspect")
		if role := r.URL.Query().Get("role"); role != "worker" && role != "lead" {
			w.WriteHeader(http.StatusNotFound)
			w.Write(contract.RefusalEnvelope("governance.inspect", contract.Refuse(contract.CodeNotFound)))
			return
		}
		data := map[string]any{"project": r.URL.Query().Get("project"), "role": r.URL.Query().Get("role"), "scope": "project",
			"digest": strings.Repeat("0", 64), "directives": []string{"Example instructions."}, "grants": []string{}}
		if len(b.repos) != 0 {
			data["repos"] = b.repos
		}
		w.Write(contract.Envelope("governance.inspect", contract.Result{Code: contract.CodeOK, Scope: scope, Data: data}))
	case "/v1/seat/status":
		if query := r.URL.Query(); query.Get("menu") == "true" {
			b.reads = append(b.reads, "seat.list all="+query.Get("all"))
			choices := []map[string]any{}
			for i, id := range b.menu {
				choices = append(choices, map[string]any{"number": i + 1, "seat": map[string]any{"id": id, "project": "example-proj", "role": "worker",
					"machine": "example-machine", "backend": "terminal", "provider": "claude_code", "workspace": nil, "state": "vacant", "hold": false, "hold_epoch": 0,
					"reservation": nil, "bound_session": nil, "session_state": nil, "conversation_ref": nil}})
			}
			w.Write(contract.Envelope("seat.status", contract.Result{Code: contract.CodeOK, Scope: scope, Data: map[string]any{"fallback": true, "choices": choices}}))
			return
		}
		b.reads = append(b.reads, "seat.status")
		if b.seat == nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write(contract.RefusalEnvelope("seat.status", contract.Refuse(contract.CodeNotFound)))
			return
		}
		w.Write(contract.Envelope("seat.status", contract.Result{Code: contract.CodeOK, Scope: scope, Data: view()}))
	case "/v1/seat/configure":
		var body map[string]any
		maintenanceOK(b.t, json.NewDecoder(r.Body).Decode(&body))
		b.writes = append(b.writes, seatWrite{r.Header.Get("Idempotency-Key"), body})
		if b.onWrite != nil {
			b.onWrite(len(b.writes), body)
		}
		if b.seat == nil {
			b.seat = map[string]any{"id": body["seat"], "state": "vacant", "hold_epoch": 0, "session_state": nil, "workspace": nil}
		}
		if kept, _ := b.seat["workspace"].(string); kept != "" && body["workspace"] != nil && body["workspace"] != kept {
			w.WriteHeader(http.StatusConflict)
			w.Write(contract.RefusalEnvelope("seat.configure", contract.Refuse(contract.CodeStateConflict)))
			return
		}
		for _, member := range []string{"workspace", "conversation_ref", "role_approval", "operator_profile"} {
			if value, sent := body[member]; sent {
				b.seat[member] = value
			}
		}
		w.Write(contract.Envelope("seat.configure", contract.Result{Code: contract.CodeOK, Scope: scope, Data: view()}))
	default:
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func seatAddSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	compiler := jsonschema.NewCompiler()
	for _, path := range []string{
		"slice-1-contracts/schemas/common.schema.json",
		"slice-1-contracts/schemas/envelope.schema.json",
		"slice-4-contracts/schemas/cli/seat.add.response.schema.json",
	} {
		raw, err := os.ReadFile("../../docs/design/" + path)
		maintenanceOK(t, err)
		document, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		maintenanceOK(t, err)
		maintenanceOK(t, compiler.AddResource(document.(map[string]any)["$id"].(string), document))
	}
	schema, err := compiler.Compile("urn:agent-bus:contract:cli.seat.add.response:1")
	maintenanceOK(t, err)
	return schema
}

// add runs the command through the CLI grammar and its local handler.
func (b *seatBus) add(want contract.Code, args ...string) seatAddReply {
	b.t.Helper()
	var out, stderr bytes.Buffer
	exit := cli.MainWithHandlers(append([]string{"seat", "add", "--json"}, args...), nil, &out, &stderr, Handlers())
	var reply seatAddReply
	maintenanceOK(b.t, json.Unmarshal(out.Bytes(), &reply))
	// Every answer, refusals included, is the frozen seat.add envelope (agent-bus#225 post-merge F14).
	envelope, err := jsonschema.UnmarshalJSON(bytes.NewReader(out.Bytes()))
	maintenanceOK(b.t, err)
	if err := seatAddSchema(b.t).Validate(envelope); err != nil {
		b.t.Errorf("seat add %v: the %s envelope is not a seat.add response: %v\n%s", args, reply.Code, err, &out)
	}
	if reply.Code != want || (exit == 0) != (contract.Status(want) == "ok") {
		b.t.Fatalf("seat add %v: exit %d, want %s: %s %s", args, exit, want, &out, &stderr)
	}
	return reply
}

func (b *seatBus) final(project, seat string) string {
	return filepath.Join(b.home, seatsRootName, project, seat)
}

func (b *seatBus) checkpoint(seat string) (seatProvision, []byte) {
	b.t.Helper()
	raw, err := os.ReadFile(filepath.Join(b.local.SeatDir(seat), "provision.json"))
	maintenanceOK(b.t, err)
	var p seatProvision
	maintenanceOK(b.t, json.Unmarshal(raw, &p))
	return p, raw
}

// requireWorkspace checks a published clone: the listed repo at its head, this
// seat's marker kept out of Git's view, and no staging left behind.
func (b *seatBus) requireWorkspace(final, repo, head, seat string) {
	b.t.Helper()
	if got := b.git(final, "rev-parse", "HEAD"); got != head {
		b.t.Errorf("clone HEAD %s, want %s", got, head)
	}
	if got := b.git(final, "config", "--get", "remote.origin.url"); got != cloneURLBase+repo+".git" {
		b.t.Errorf("clone origin %q", got)
	}
	var marker map[string]string
	raw, err := os.ReadFile(filepath.Join(final, seatMarker))
	maintenanceOK(b.t, err)
	maintenanceOK(b.t, json.Unmarshal(raw, &marker))
	if !reflect.DeepEqual(marker, map[string]string{"seat": seat, "bus": b.cfg.Origin}) {
		b.t.Errorf("workspace marker %v", marker)
	}
	if status := b.git(final, "status", "--porcelain"); status != "" {
		b.t.Errorf("the marker is not excluded from Git: %q", status)
	}
	requireMissing(b.t, filepath.Join(filepath.Dir(final), "."+seat+".staging"))
}

// Risk (Quickstart 1, FR-001, SC-001): one command does not leave a complete
// seat: a field of the requested seat is missing, the workspace is approved
// before the clone is verified, the wake config is missing or readable by
// others, more than one line is printed, or a repeat run makes a second seat,
// conversation, clone or pair of retry keys.
func TestSeatAddLocalRepoAndRetry(t *testing.T) {
	bus := seatAddFixture(t, "owner/name")
	head := bus.git(filepath.Join(bus.remotes, "owner", "name.git"), "rev-parse", "HEAD")
	final := bus.final("sample", "desk")
	bus.onWrite = func(n int, _ map[string]any) {
		if _, err := os.Lstat(final); (err == nil) != (n == 2) {
			t.Errorf("at seat write %d the workspace exists: %t", n, err == nil)
		}
	}
	profile := bus.local.OperatorProfile()
	line := cli.OperatorCommand(profile, "agent-bus start --seat desk")
	if profile == nil || !strings.HasSuffix(line, " agent-bus start --seat desk") {
		t.Fatalf("the fixture profile is not the default one, so the line carries its prefix: %q", line)
	}
	args := []string{"--project", "sample", "--role", "worker", "--seat", "desk"}
	first := bus.add(contract.CodeOK, args...)
	want := map[string]any{"seat": "desk", "workspace": final, "backend": "terminal", "autostart": false,
		"launch_line": line, "conversation": first.Data["conversation"], "machine": "example-machine"}
	if !reflect.DeepEqual(first.Data, want) || !conversationShape.Pattern.MatchString(first.Data["conversation"].(string)) {
		t.Fatalf("seat add data %v, want %v", first.Data, want)
	}
	// The first write claims the seat and carries no authority; the approval carries all of it with the workspace.
	requested := map[string]any{"schema_version": 1.0, "seat": "desk", "project": "sample", "role": "worker", "machine": "example-machine",
		"backend": "terminal", "provider": "claude_code", "autostart": false}
	if len(bus.writes) != 2 || !reflect.DeepEqual(bus.writes[0].body, requested) {
		t.Fatalf("the requested seat: %+v, want one write of %v before the workspace", bus.writes, requested)
	}
	requested["workspace"], requested["role_approval"], requested["conversation_ref"] = final, true, first.Data["conversation"]
	requested["operator_profile"] = map[string]any{"config_home": profile.ConfigHome, "state_home": profile.StateHome}
	if !reflect.DeepEqual(bus.writes[1].body, requested) || bus.writes[0].key == bus.writes[1].key {
		t.Errorf("the workspace approval: %+v", bus.writes[1])
	}
	bus.requireWorkspace(final, "owner/name", head, "desk")
	saved, _ := bus.checkpoint("desk")
	if saved.Step != "approved" || saved.RetryKeys != [2]string{bus.writes[0].key, bus.writes[1].key} || saved.Repo != "owner/name" || saved.Workspace != "" {
		t.Errorf("checkpoint %+v", saved)
	}
	wake := filepath.Join(bus.local.SeatDir("desk"), "wake.json")
	raw, err := platform.ReadOwnerFile(wake) // refuses a file others can read
	maintenanceOK(t, err)
	var cfg wakeConfig
	maintenanceOK(t, json.Unmarshal(raw, &cfg))
	if !reflect.DeepEqual(cfg.Servers.AgentBus.Args, []string{"attach", "--conversation", saved.Conversation}) {
		t.Errorf("wake config %s", raw)
	}

	// The security property: seat add records only the terminal backend, whose
	// launch profile holds the base credential alone, and nothing it writes for
	// the seat carries the operator bearer.
	for _, root := range []string{final, bus.local.SeatDir("desk")} {
		maintenanceOK(t, filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if raw, _ := os.ReadFile(path); err == nil && !entry.IsDir() && bytes.Contains(raw, []byte("example-operator-bearer")) {
				t.Errorf("%s carries the operator bearer", path)
			}
			return err
		}))
	}

	// The identical command resumes the finished checkpoint and asks the bus nothing.
	reads, again := len(bus.reads), bus.add(contract.CodeUnchanged, args...)
	if !reflect.DeepEqual(again.Data, first.Data) || len(bus.writes) != 2 || len(bus.reads) != reads {
		t.Errorf("repeat run: %v after %d writes and %d reads", again.Data, len(bus.writes), len(bus.reads)-reads)
	}
	// A finished add repeats its answer even after the workspace was cleaned of ignored files.
	maintenanceOK(t, os.Remove(filepath.Join(final, seatMarker)))
	var out, stderr bytes.Buffer
	if exit := cli.MainWithHandlers(append([]string{"seat", "add"}, args...), nil, &out, &stderr, Handlers()); exit != 0 || out.String() != line+"\n" || stderr.Len() != 0 {
		t.Errorf("plain output: exit %d, %q, %q; want the one launch line", exit, &out, &stderr)
	}
}

func withLaunchAccount(b *seatBus) string {
	account := "example-account"
	b.cfg.LaunchAccount = &account
	maintenanceOK(b.t, b.local.WriteConfig(b.cfg, nil))
	return ""
}

// Risk (Quickstart 3): a prerequisite refusal leaves a checkpoint or a seat
// behind, so the prescribed retry with --repo or --workspace is refused as a
// changed recipe; a foreign directory is adopted or deleted; or an explicit
// workspace is cloned over.
func TestSeatAddResolveRefusals(t *testing.T) {
	base := []string{"--project", "sample", "--role", "worker", "--seat", "desk"}
	for _, tc := range []struct {
		name  string
		repos []string
		args  []string
		setup func(*seatBus) string // returns the path the refusal must name
		want  contract.Code
	}{
		{name: "no-repos", want: contract.CodeRepoUnknown},
		{name: "unlisted-repo", repos: []string{"owner/name"}, args: []string{"--repo", "owner/other"}, want: contract.CodeRepoUnknown},
		{name: "two-repos", repos: []string{"owner/a", "owner/b"}, want: contract.CodeChoiceRequired},
		{name: "foreign-directory", repos: []string{"owner/name"}, want: contract.CodeWorkspaceExists, setup: func(b *seatBus) string {
			maintenanceOK(t, os.MkdirAll(b.final("sample", "desk"), 0700))
			return b.final("sample", "desk")
		}},
		{name: "foreign-staging", repos: []string{"owner/name"}, want: contract.CodeWorkspaceExists, setup: func(b *seatBus) string {
			staging := filepath.Join(filepath.Dir(b.final("sample", "desk")), ".desk.staging")
			maintenanceOK(t, os.MkdirAll(filepath.Join(staging, "keep"), 0700))
			return staging
		}},
		{name: "launch-account", repos: []string{"owner/name"}, want: contract.CodeUnsupported, setup: withLaunchAccount},
		{name: "launch-account-workspace", args: []string{"--workspace", t.TempDir()}, want: contract.CodeUnsupported, setup: withLaunchAccount},
		{name: "joined-seat", repos: []string{"owner/name"}, want: contract.CodeStateConflict, setup: func(b *seatBus) string {
			b.seat = map[string]any{"id": "desk", "state": "vacant", "hold_epoch": 0, "session_state": "away", "conversation_ref": "00000000-0000-4000-8000-000000000001"}
			return ""
		}},
		{name: "repo-and-workspace", repos: []string{"owner/name"}, args: []string{"--repo", "owner/name", "--workspace", t.TempDir()}, want: contract.CodeUsageInvalid},
		{name: "missing-workspace", args: []string{"--workspace", filepath.Join(t.TempDir(), "absent")}, want: contract.CodeUnsafeLocation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := seatAddFixture(t, tc.repos...)
			var path string
			if tc.setup != nil {
				path = tc.setup(bus)
			}
			reply := bus.add(tc.want, append(base, tc.args...)...)
			requireMissing(t, filepath.Join(bus.local.SeatDir("desk"), "provision.json"))
			if len(bus.writes) != 0 {
				t.Errorf("a refusal wrote the seat: %+v", bus.writes)
			}
			if path != "" {
				if reply.Data["path"] != platform.ToContractPath(path) {
					t.Errorf("refusal data %v, want path %s", reply.Data, path)
				}
				if _, err := os.Stat(path); err != nil {
					t.Errorf("the foreign directory was removed: %v", err)
				}
			}
			switch tc.name {
			case "two-repos":
				choices, _ := reply.Data["choices"].([]any)
				if len(choices) != 2 {
					t.Fatalf("choices %v, want two", reply.Data)
				}
				second := choices[1].(map[string]any)
				command, _ := second["command"].(string)
				if second["number"] != 2.0 || second["label"] != "owner/b" || second["approver"] != "operator" ||
					!strings.HasSuffix(command, "agent-bus seat add --project sample --role worker --seat desk --repo owner/b") {
					t.Errorf("second choice %v", second)
				}
				// Running the second numbered choice is a fresh run that clones the named repo.
				bus.add(contract.CodeOK, append(base, "--repo", "owner/b")...)
				if saved, _ := bus.checkpoint("desk"); saved.Repo != "owner/b" {
					t.Errorf("checkpoint repo %q", saved.Repo)
				}
			case "launch-account", "launch-account-workspace":
				// Start would run under the other account, whose credential and terminal add cannot check.
				if reply.Data["role"] != "launch_account" || reply.NextStep.Command != nil || len(bus.reads) != 0 {
					t.Errorf("data %v, next step %v, %d bus reads; want a bare refusal before anything is asked", reply.Data, reply.NextStep.Command, len(bus.reads))
				}
				requireMissing(t, bus.local.SeatDir("desk"))
			}
		})
	}

	// The positive control: an explicit existing workspace is used as it is.
	bus := seatAddFixture(t)
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	reply := bus.add(contract.CodeOK, append(base, "--workspace", workspace)...)
	entries, err := os.ReadDir(workspace)
	maintenanceOK(t, err)
	if reply.Data["workspace"] != workspace || len(bus.writes) != 2 || bus.writes[1].body["workspace"] != workspace || len(entries) != 0 {
		t.Errorf("explicit workspace: data %v, writes %+v, %d entries", reply.Data, bus.writes, len(entries))
	}
	requireMissing(t, filepath.Join(bus.home, seatsRootName))
	if strings.Join(bus.reads, " ") != "seat.status governance.inspect" {
		t.Errorf("an explicit workspace still checks the project and role: read %v", bus.reads)
	}
}

// Risk (lead ruling on FR-014): without a terminal program seat add falls back
// to an attended seat, whose provider would start inside the operator's profile.
func TestSeatAddTerminalOnly(t *testing.T) {
	bus := seatAddFixture(t, "owner/name")
	maintenanceOK(t, os.Remove(bus.terminal))
	reply := bus.add(contract.CodePrerequisiteMissing, seatDesk...)
	want := cli.OperatorCommand(bus.local.OperatorProfile(), "agent-bus seat add --project sample --role worker --seat desk --repo owner/name")
	if reply.Data["program"] != bus.terminal || reply.NextStep.Command == nil || *reply.NextStep.Command != want {
		t.Errorf("data %v, next step %v, want the same command %q", reply.Data, reply.NextStep.Command, want)
	}
	requireMissing(t, filepath.Join(bus.local.SeatDir("desk"), "provision.json"))
	// A workspace path with a space stays one argument of the command to run again.
	workspace := filepath.Join(shortTempDir(t), "My Projects")
	maintenanceOK(t, os.Mkdir(workspace, 0700))
	reply = bus.add(contract.CodePrerequisiteMissing, "--project", "sample", "--role", "worker", "--seat", "side", "--workspace", workspace)
	if reply.NextStep.Command == nil || !strings.HasSuffix(*reply.NextStep.Command, " --seat side --workspace '"+workspace+"'") {
		t.Errorf("next step %v, want the workspace as one quoted argument", reply.NextStep.Command)
	}
	if len(bus.writes) != 0 {
		t.Errorf("a seat was recorded without the terminal backend: %+v", bus.writes)
	}
}

// Risk (agent-bus#329): seat add finds the terminal program on the operator's
// PATH and succeeds, and the start then refuses the same program because others
// can write to its directory. Seat add resolves it as the start does and names
// the program and the command that configures it, before it records anything.
func TestSeatAddNamesSkippedTerminalProgram(t *testing.T) {
	bus := seatAddFixture(t, "owner/name")
	// A made-up name, so a system tmux can't answer. It is never run.
	const name = "ab-test-tmux"
	bin, marker := filepath.Join(bus.home, "bin"), filepath.Join(bus.home, "ran")
	maintenanceOK(t, os.Mkdir(bin, 0700))
	writeTestFile(t, filepath.Join(bin, name), "#!/bin/sh\n: >"+marker+"\n", 0700)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	// The command that configures the program must fit 300 characters. So this is
	// the default profile, whose commands carry no prefix, and the trust root
	// moves beside the home.
	root := filepath.Dir(bus.home)
	maintenanceOK(t, os.Rename(filepath.Join(root, "config"), filepath.Join(bus.home, ".config")))
	maintenanceOK(t, os.Mkdir(filepath.Join(bus.home, ".local"), 0700))
	maintenanceOK(t, os.Rename(filepath.Join(root, "state"), filepath.Join(bus.home, ".local", "state")))
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	var err error
	bus.local, err = cli.DefaultLocal()
	maintenanceOK(t, err)
	ca, err := os.ReadFile(bus.cfg.TrustRootFile)
	maintenanceOK(t, err)
	bus.cfg.TrustRootFile, bus.cfg.TerminalProgram = filepath.Join(root, "ca"), name
	maintenanceOK(t, os.WriteFile(bus.cfg.TrustRootFile, ca, 0600))
	maintenanceOK(t, bus.local.WriteConfig(bus.cfg, nil))
	configure := "agent-bus install configure --origin " + bus.cfg.Origin + " --hat " + bus.cfg.Hat + " --machine " + bus.cfg.Machine +
		" --connect " + *bus.cfg.Connect + " --trust-root-file " + bus.cfg.TrustRootFile + " --terminal-program " + filepath.Join(bin, name)
	const rerun = "agent-bus seat add --project sample --role worker --seat desk --repo owner/name"
	for _, tc := range []struct {
		mode os.FileMode
		want string
	}{{0775, configure}, {0777, rerun}} { // Group write only; then anyone can write, so no command names the program.
		maintenanceOK(t, os.Chmod(bin, tc.mode))
		reply := bus.add(contract.CodePrerequisiteMissing, seatDesk...)
		if reply.Data["program"] != name || reply.Data["path"] != filepath.Join(bin, name) || reply.NextStep.Command == nil || *reply.NextStep.Command != tc.want {
			t.Errorf("mode %o: data %v, next step %v, want the path and %q", tc.mode, reply.Data, reply.NextStep.Command, tc.want)
		}
		requireMissing(t, filepath.Join(bus.local.SeatDir("desk"), "provision.json"))
		requireMissing(t, marker)
	}
	if len(bus.writes) != 0 {
		t.Errorf("a seat was recorded with a terminal program the start refuses: %+v", bus.writes)
	}
}

// Risk: the printed line cannot join, because the profile it runs in has the
// operator credential but not the base credential a first join needs.
func TestSeatAddNeedsBaseCredential(t *testing.T) {
	bus := seatAddFixture(t, "owner/name")
	bus.editStore(func(store map[string]any) { store["base"] = nil })
	reply := bus.add(contract.CodeCredentialMissing, seatDesk...)
	searched, _ := reply.Data["profile"].(map[string]any)
	if searched["config_home"] != bus.local.OperatorProfile().ConfigHome || !reflect.DeepEqual(reply.Data["seat_operator_profile"], reply.Data["profile"]) ||
		reply.NextStep.Command == nil || !strings.Contains(*reply.NextStep.Command, "agent-bus identity register --registration-secret-file ") {
		t.Errorf("data %v, next step %v, want the profile searched and the registration command", reply.Data, reply.NextStep.Command)
	}
	requireMissing(t, filepath.Join(bus.local.SeatDir("desk"), "provision.json"))
	if len(bus.writes) != 0 {
		t.Errorf("a seat was recorded that cannot join: %+v", bus.writes)
	}
}

// Risk: an operator with a second state directory adds a seat that already has
// a conversation, and the fresh checkpoint replaces it on the bus.
func TestSeatAddSecondProfileKeepsConversation(t *testing.T) {
	bus := seatAddFixture(t)
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	args := append(slices.Clone(seatDesk), "--workspace", workspace)
	first := bus.add(contract.CodeOK, args...)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	reply := bus.add(contract.CodeStateConflict, args...)
	if bus.seat["conversation_ref"] != first.Data["conversation"] || len(bus.writes) != 2 || reply.Data["seat"] != "desk" {
		t.Errorf("the seat's conversation is %v after %d writes, was %v", bus.seat["conversation_ref"], len(bus.writes), first.Data["conversation"])
	}
}

// Risk: a mistyped role saves a checkpoint, so the corrected command is refused
// as a changed recipe for the same seat name.
func TestSeatAddMistypedRole(t *testing.T) {
	bus := seatAddFixture(t)
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	bus.add(contract.CodeNotFound, "--project", "sample", "--role", "wrker", "--seat", "desk", "--workspace", workspace)
	requireMissing(t, filepath.Join(bus.local.SeatDir("desk"), "provision.json"))
	bus.add(contract.CodeOK, append(slices.Clone(seatDesk), "--workspace", workspace)...)
}

// Risk: the repo already tracks a file with the marker's name, and publishing
// the workspace overwrites it or the file a link there points to.
func TestSeatAddMarkerCollision(t *testing.T) {
	bus := seatAddFixture(t, "owner/name")
	remote := filepath.Join(bus.remotes, "owner", "name.git")
	maintenanceOK(t, os.WriteFile(filepath.Join(remote, seatMarker), []byte("tracked\n"), 0600))
	bus.git(remote, "add", seatMarker)
	bus.git(remote, "commit", "-q", "-m", "example")
	bus.add(contract.CodeUnsafeLocation, seatDesk...)
	requireMissing(t, bus.final("sample", "desk"))
	kept, err := os.ReadFile(filepath.Join(filepath.Dir(bus.final("sample", "desk")), ".desk.staging", "repo", seatMarker))
	if err != nil || string(kept) != "tracked\n" || len(bus.writes) != 1 {
		t.Errorf("the tracked file: %q, %v, after %d seat writes", kept, err, len(bus.writes))
	}
}

// Risk (agent-bus#225 post-merge F2): an add without a checkpoint reaches a
// seat that already has another workspace, as every seat upgraded from format
// 5 does. The first write records a conversation and a role approval, the
// workspace write is refused, and the clone is left behind for good.
func TestSeatAddKeepsExistingWorkspace(t *testing.T) {
	for _, explicit := range []bool{true, false} {
		bus := seatAddFixture(t, "owner/name")
		bus.seat = map[string]any{"id": "desk", "state": "vacant", "hold_epoch": 0, "session_state": nil, "workspace": "/old",
			"conversation_ref": nil, "role_approval": nil}
		args := slices.Clone(seatDesk)
		if explicit {
			workspace, err := filepath.EvalSymlinks(t.TempDir())
			maintenanceOK(t, err)
			args = append(args, "--workspace", workspace)
		}
		reply := bus.add(contract.CodeStateConflict, args...)
		if reply.Data["seat"] != "desk" || reply.NextStep.Command == nil || !strings.HasSuffix(*reply.NextStep.Command, "agent-bus seat status --seat desk") {
			t.Errorf("explicit %t: data %v, next step %v, want the seat and its status command", explicit, reply.Data, reply.NextStep.Command)
		}
		if len(bus.writes) != 0 || bus.seat["conversation_ref"] != nil || bus.seat["role_approval"] != nil || bus.seat["workspace"] != "/old" {
			t.Errorf("explicit %t: a failed add wrote the seat %d times: %v", explicit, len(bus.writes), bus.seat)
		}
		requireMissing(t, filepath.Join(bus.local.SeatDir("desk"), "provision.json"))
		requireMissing(t, filepath.Join(bus.home, seatsRootName))
	}
}

// Risk (agent-bus#225 post-merge F14): a profile that is not set up answers
// seat add with the bare client refusal, which is not a seat.add response: no
// profile, no command, or a code outside its list. bus.add validates each.
func TestSeatAddUnprovisionedProfile(t *testing.T) {
	for name, tc := range map[string]struct {
		code contract.Code
		undo func(*seatBus)
	}{
		"no-client-config": {contract.CodeCredentialMissing, func(b *seatBus) { maintenanceOK(t, os.Remove(b.local.ConfigFile())) }},
		"no-operator":      {contract.CodeCredentialMissing, func(b *seatBus) { b.editStore(func(store map[string]any) { store["operator"] = nil }) }},
		"no-trust-root":    {contract.CodeInsecureEndpoint, func(b *seatBus) { maintenanceOK(t, os.Remove(b.cfg.TrustRootFile)) }},
	} {
		t.Run(name, func(t *testing.T) {
			bus := seatAddFixture(t, "owner/name")
			tc.undo(bus)
			reply := bus.add(tc.code, seatDesk...)
			if tc.code == contract.CodeCredentialMissing && (reply.NextStep.Command == nil || !strings.Contains(*reply.NextStep.Command, "agent-bus install configure ")) {
				t.Errorf("next step %v, want the install configure command", reply.NextStep.Command)
			}
			requireMissing(t, filepath.Join(bus.local.SeatDir("desk"), "provision.json"))
			if len(bus.writes) != 0 {
				t.Errorf("an unprovisioned profile wrote the seat: %+v", bus.writes)
			}
		})
	}
}

// forget clears the scratch bus's one stored seat, so the next add is a new seat.
func (b *seatBus) forget() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.seat = nil
}

// Risk (FR-011): an add with no --seat takes a default name outside the agent
// name pattern, or a number a join, a retired seat or another machine's seat of
// the pair already has; or an explicit --seat stops being taken as given.
func TestSeatAddNumberedDefault(t *testing.T) {
	bus := seatAddFixture(t, "owner/name")
	bus.menu = []string{"example-machine-example-proj-worker-2", "example-machine-example-proj-worker-5", "example-n-example-proj-worker-6",
		"example-proj-worker-example-machine", "example-machine-example-proj-worker-09", "example-proj-worker-11", "example-machine-example-proj-lead-12"}
	args := []string{"--project", "example-proj", "--role", "worker"}
	if got := bus.add(contract.CodeOK, append(args, "--seat", "example-desk")...); got.Data["seat"] != "example-desk" || len(bus.reads) != 2 {
		t.Fatalf("an explicit seat: %v after reads %v, want example-desk and no list read", got.Data["seat"], bus.reads)
	}
	bus.forget()
	const want = "example-machine-example-proj-worker-7"
	got := bus.add(contract.CodeOK, args...)
	if got.Data["seat"] != want || len(bus.writes) != 4 || bus.writes[2].body["seat"] != want || bus.writes[3].body["seat"] != want {
		t.Errorf("the default seat: %v, configured as %v; want %s", got.Data["seat"], bus.writes[2:], want)
	}
	// The number is read from the full list, which alone shows retired and join seats.
	if !slices.Contains(bus.reads, "seat.list all=true") || slices.Contains(bus.reads, "seat.list all=") {
		t.Errorf("reads %v, want the full seat list", bus.reads)
	}
	// A default name over the 48-character seat id limit is a usage refusal; nothing is written.
	long := bus.add(contract.CodeUsageInvalid, "--project", "example-project-with-a-long-name", "--role", "worker")
	if !reflect.DeepEqual(long.Data, map[string]any{"pointer": "/seat", "reason": "format"}) || len(bus.writes) != 4 {
		t.Errorf("a name over the limit: data %v and writes %v, want the /seat format refusal and no write", long.Data, bus.writes[4:])
	}
}

// Risk (post-plan r1 finding 11): the rerun of an interrupted add with no
// --seat takes a new number, which strands the first number's clone,
// conversation and checkpoint; or a finished add or another recipe is resumed.
func TestSeatAddResumesCheckpoint(t *testing.T) {
	bus := seatAddFixture(t, "owner/name", "owner/other")
	bus.menu = []string{"example-machine-example-proj-worker-2"}
	args := []string{"--project", "example-proj", "--role", "worker", "--repo", "owner/name"}
	const third = "example-machine-example-proj-worker-3"
	provisionFault = func(string) error { return os.ErrInvalid }
	t.Cleanup(func() { provisionFault = func(string) error { return nil } })
	bus.add(contract.CodeUnsafeLocation, args...)
	interrupted, _ := bus.checkpoint(third)
	if interrupted.Step != "requested" {
		t.Fatalf("the interrupted checkpoint is at %q", interrupted.Step)
	}
	// The list now shows the interrupted seat, so numbering would move on to 4.
	bus.menu = append(bus.menu, third)
	// Another recipe does not resume it: the lead's add gets the lead's own first number.
	other := bus.add(contract.CodeChoiceRequired, "--project", "example-proj", "--role", "lead")
	if other.Data["seat"] != "example-machine-example-proj-lead-1" {
		t.Errorf("another recipe was named %v", other.Data["seat"])
	}
	provisionFault = func(string) error { return nil }
	reads := len(bus.reads)
	done := bus.add(contract.CodeOK, args...)
	saved, _ := bus.checkpoint(third)
	if done.Data["seat"] != third || done.Data["conversation"] != interrupted.Conversation || saved.RetryKeys != interrupted.RetryKeys || saved.Step != "approved" ||
		len(bus.reads) != reads {
		t.Errorf("the rerun: seat %v, conversation %v, keys %v after reads %v; want %s resumed with %s and %v and no read",
			done.Data["seat"], done.Data["conversation"], saved.RetryKeys, bus.reads[reads:], third, interrupted.Conversation, interrupted.RetryKeys)
	}
	// A finished checkpoint is not resumed: the same command adds the next seat.
	bus.forget()
	if next := bus.add(contract.CodeOK, args...); next.Data["seat"] != "example-machine-example-proj-worker-4" {
		t.Errorf("after a finished add the next seat is %v", next.Data["seat"])
	}
}
