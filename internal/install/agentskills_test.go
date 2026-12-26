package install

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// agentsProfile is a scratch profile for install configure --agents. Every
// directory the command can reach is under one temporary home.
type agentsProfile struct {
	home, client, tree, rc string
	codexHome              string // CODEX_HOME: not <home>/.codex, so a fall back to HOME shows
	opts                   map[string]string
	duringRegistration     func() // runs while the bus answers identity.register
	registered             []byte // the last identity.register request body
}

const claudeRegisterCommand = "agent-bus identity register --registration-secret-file <FILE> --provider claude_code --model <MODEL>"

type agentsOut struct {
	Executable   string `json:"executable"`
	Registration string `json:"registration"`
	Command      string `json:"registration_command"`
	Tree         string `json:"claude_config_dir"`
	Skills       []struct {
		Provider string `json:"provider"`
		File     string `json:"file"`
		Result   string `json:"result"`
		Backup   string `json:"backup"`
	} `json:"skills"`
	Alias *struct {
		State string `json:"state"`
		Line  string `json:"line"`
		RC    string `json:"rc_file"`
	} `json:"alias"`
}

func agentsFixture(t *testing.T) *agentsProfile {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	p := &agentsProfile{home: home, client: filepath.Join(home, "client"), tree: filepath.Join(home, "claude-tree"),
		rc: filepath.Join(home, "zdot", ".zshrc"), codexHome: filepath.Join(home, "codex-home")}
	agentsFixtureEnv(t, p)
	for _, dir := range []string{"inputs", "zdot", "bin"} {
		maintenanceOK(t, os.Mkdir(filepath.Join(home, dir), 0700))
	}
	trust := p.input("trust-root.crt")
	writeTestFile(t, trust, "example trust root", 0600)
	p.opts = map[string]string{"origin": testOrigin, "hat": "example-hat", "machine": "example-machine",
		"trust-root-file": trust, "agents": "claude,codex"}
	return p
}

// agentsFixtureEnv points every directory variable the command reads at the profile.
func agentsFixtureEnv(t *testing.T, p *agentsProfile) {
	t.Helper()
	for name, value := range map[string]string{
		"HOME": p.home, "USERPROFILE": p.home, platform.ClientDirVariable: p.client,
		"XDG_CONFIG_HOME": filepath.Join(p.home, "xdg-config"), "XDG_STATE_HOME": filepath.Join(p.home, "xdg-state"),
		"CODEX_HOME":        p.codexHome, // with HOME: no test reaches a real Codex home (R2-new1)
		"CLAUDE_CONFIG_DIR": p.tree, "ZDOTDIR": filepath.Dir(p.rc), "SHELL": "/bin/zsh",
		"PATH": filepath.Join(p.home, "bin"), // the readback finds no codex but one a test puts here
	} {
		t.Setenv(name, value)
	}
}

func (p *agentsProfile) input(name string) string { return filepath.Join(p.home, "inputs", name) }

func (p *agentsProfile) skill(provider string) string {
	if provider == "codex" {
		return filepath.Join(p.home, ".agents", "skills", "agent-bus", "SKILL.md")
	}
	return filepath.Join(p.tree, "skills", "agent-bus", "SKILL.md")
}

// place writes a file by hand, with its missing parents.
func (p *agentsProfile) place(t *testing.T, path, content string) {
	t.Helper()
	maintenanceOK(t, os.MkdirAll(filepath.Dir(path), 0700))
	writeTestFile(t, path, content, 0600)
}

func (p *agentsProfile) run(t *testing.T, want contract.Code) agentsOut {
	t.Helper()
	result, err := Configure(context.Background(), p.opts, nil)
	if err != nil || result.Code != want {
		t.Fatalf("install configure --agents = %s, %v, want %s", result.Code, err, want)
	}
	raw, err := json.Marshal(result.Data)
	maintenanceOK(t, err)
	var out agentsOut
	maintenanceOK(t, json.Unmarshal(raw, &out))
	if len(out.Skills) != strings.Count(p.opts["agents"], ",")+1 {
		t.Fatalf("skills in the result = %d, want one for each of %s", len(out.Skills), p.opts["agents"])
	}
	return out
}

// listing names every entry under the scratch home: a file by content and
// modification time, a link by its target, a directory by its presence.
func (p *agentsProfile) listing(t *testing.T) map[string]string {
	t.Helper()
	seen := map[string]string{}
	maintenanceOK(t, filepath.WalkDir(p.home, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == p.home {
			return err
		}
		rel, _ := filepath.Rel(p.home, path)
		rel = filepath.ToSlash(rel)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch {
		case entry.IsDir():
			seen[rel] = "dir"
		case info.Mode().IsRegular():
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			seen[rel] = fmt.Sprintf("file %x %s", sha256.Sum256(raw), info.ModTime())
		default:
			target, _ := os.Readlink(path)
			seen[rel] = "other " + target
		}
		return nil
	}))
	return seen
}

// changed names the entries that are new, gone or different since before.
func (p *agentsProfile) changed(t *testing.T, before map[string]string) []string {
	t.Helper()
	after := p.listing(t)
	var names []string
	for name, state := range after {
		if before[name] != state {
			names = append(names, name)
		}
	}
	for name := range before {
		if _, kept := after[name]; !kept {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// serveRegistration starts a scratch bus on the loopback that answers
// identity.register with status and reply, and points the profile at it. The
// trust root becomes the scratch authority's certificate.
func (p *agentsProfile) serveRegistration(t *testing.T, status int, code contract.Code) (requests *int) {
	t.Helper()
	requests = new(int)
	ca, cert, key, err := certificates(p.opts["hat"], p.opts["origin"])
	maintenanceOK(t, err)
	pair, err := tls.X509KeyPair(cert, key)
	maintenanceOK(t, err)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests++
		p.registered, _ = io.ReadAll(r.Body)
		if p.duringRegistration != nil {
			p.duringRegistration()
		}
		refusal := contract.Refuse(code)
		if code == contract.CodeBusy {
			refusal.RetryAfter = 7
		}
		reply := contract.RefusalEnvelope("identity.register", refusal)
		if code == contract.CodeOK {
			reply = contract.Envelope("identity.register", contract.Result{Code: contract.CodeOK, Data: map[string]any{
				"agent": map[string]any{"id": "a-" + strings.Repeat("4", 26), "machine": p.opts["machine"], "provider": "claude_code",
					"model": "example-model", "capabilities_declared": []string{}, "registered_at": "2026-01-01T00:00:00.000Z"},
				"base": map[string]any{"id": "c-" + strings.Repeat("3", 26), "audience": map[string]string{"origin": p.opts["origin"], "hat": p.opts["hat"]}},
			}})
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(reply)
	}))
	server.TLS = &tls.Config{Certificates: []tls.Certificate{pair}}
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	t.Cleanup(server.Close)
	writeTestFile(t, p.opts["trust-root-file"], string(ca), 0600)
	p.opts["connect"] = server.Listener.Addr().String()
	return requests
}

// Risk: the printed registration names another provider than the run itself
// would register, so a Codex agent is registered as Claude Code.
func TestConfigureAgentsHandoffProvider(t *testing.T) {
	for agents, provider := range map[string]string{"claude": "claude_code", "claude,codex": "claude_code", "codex": "codex"} {
		p := agentsFixture(t)
		p.opts["agents"] = agents
		p.serveRegistration(t, http.StatusCreated, contract.CodeOK)
		want := "agent-bus identity register --registration-secret-file <FILE> --provider " + provider + " --model <MODEL>"
		if out := p.run(t, contract.CodeOK); out.Registration != "missing" || out.Command != want {
			t.Errorf("--agents %s without a secret: %s with %q, want missing with %q", agents, out.Registration, out.Command, want)
		}
		writeTestFile(t, p.input("registration.secret"), "example-registration-0123456789abcdef\n", 0600)
		p.opts["registration-secret-file"], p.opts["model"] = p.input("registration.secret"), "example-model"
		var sent struct{ Provider string }
		if out := p.run(t, contract.CodeOK); out.Registration != "registered" || json.Unmarshal(p.registered, &sent) != nil || sent.Provider != provider {
			t.Errorf("--agents %s with a secret: %s as %q (%s), want registered as %q", agents, out.Registration, sent.Provider, p.registered, provider)
		}
	}
}

// Risk: a credential reaches a skill, a backup, the alias block or the output.
func TestConfigureAgentsHasNoSecrets(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the alias half needs a Unix rc file")
	}
	const operator, secret = "example-operator-0123456789abcdef", "example-registration-0123456789abcdef"
	var outputs bytes.Buffer
	var sentinels, paths []string
	profile := func(status int, code contract.Code) (*agentsProfile, []string) {
		p := agentsFixture(t)
		p.serveRegistration(t, status, code)
		writeTestFile(t, p.input("operator.bearer"), operator+"\n", 0600)
		writeTestFile(t, p.input("registration.secret"), secret+"\n", 0600)
		trust, err := os.ReadFile(p.opts["trust-root-file"])
		maintenanceOK(t, err)
		// The third sentinel is the trust root: its whole text and each line of its body.
		sentinels = append(sentinels, string(trust))
		for _, line := range strings.Split(strings.TrimSpace(string(trust)), "\n") {
			if !strings.HasPrefix(line, "-----") && len(line) > 30 {
				sentinels = append(sentinels, line)
			}
		}
		paths = append(paths, p.input("operator.bearer"), p.input("registration.secret"))
		p.place(t, p.skill("claude"), "a hand-made skill\n")
		args := []string{"install", "configure", "--origin", p.opts["origin"], "--hat", p.opts["hat"], "--machine", p.opts["machine"],
			"--trust-root-file", p.opts["trust-root-file"], "--connect", p.opts["connect"], "--operator-bearer-file", p.input("operator.bearer"),
			"--agents", "claude,codex", "--alias", "--registration-secret-file", p.input("registration.secret"), "--model", "example-model"}
		return p, args
	}
	run := func(args []string, want int) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if exit := cli.MainWithHandlers(args, nil, &stdout, &stderr, cli.Handlers{"install.configure": Configure}); exit != want {
			t.Fatalf("install configure exit = %d, want %d", exit, want)
		}
		outputs.Write(stdout.Bytes())
		outputs.Write(stderr.Bytes())
	}
	sentinels = append(sentinels, operator, secret)

	// One success, in text and in JSON form: a registration, a backup and the alias.
	p, args := profile(http.StatusCreated, contract.CodeOK)
	before := p.listing(t)
	run(args, 0)
	run(append(args, "--json"), 0)
	var store struct {
		Base *struct{ Bearer string } `json:"base"`
	}
	storePath := filepath.Join(p.client, "bearers.json")
	raw, err := os.ReadFile(storePath)
	if err != nil || json.Unmarshal(raw, &store) != nil || store.Base == nil || !strings.Contains(string(raw), operator) {
		t.Fatal("the success run did not register the agent and store the operator bearer")
	}
	// The base credential the registration made is a fourth secret value.
	sentinels = append(sentinels, store.Base.Bearer)
	backups, _ := filepath.Glob(filepath.Join(p.client, "skill-backups", "*"))
	rc, _ := os.ReadFile(p.rc)
	if len(backups) != 1 || !strings.Contains(string(rc), "alias claude=") {
		t.Fatal("the success run made no backup or wrote no alias block")
	}
	changed := p.changed(t, before)

	// One refusal, in both forms: the bus refuses the registration secret.
	refused, refusedArgs := profile(http.StatusUnauthorized, contract.CodeUnauthenticated)
	refusedBefore := refused.listing(t)
	run(refusedArgs, contract.ExitCode(contract.CodeUnauthenticated))
	run(append(refusedArgs, "--json"), contract.ExitCode(contract.CodeUnauthenticated))

	scan := func(where, text string, credentialPaths bool) {
		t.Helper()
		for i, sentinel := range sentinels {
			if strings.Contains(text, sentinel) {
				t.Errorf("%s holds secret value %d", where, i)
			}
		}
		for i, path := range paths {
			if credentialPaths && strings.Contains(text, path) {
				t.Errorf("%s names credential file %d", where, i)
			}
		}
	}
	scan("the output", outputs.String(), true)
	scan("the rc file", string(rc), true)
	scan("the backup name", backups[0], true)
	for _, provider := range []string{"claude", "codex"} {
		skill, err := os.ReadFile(p.skill(provider))
		maintenanceOK(t, err)
		scan("the "+provider+" skill", string(skill), true)
	}
	// Every other file either run made or changed. Only the bearer store may
	// hold a secret; the attempt record may name the secret file.
	for home, names := range map[*agentsProfile][]string{p: changed, refused: refused.changed(t, refusedBefore)} {
		for _, name := range names {
			path := filepath.Join(home.home, filepath.FromSlash(name))
			if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || name == "client/bearers.json" {
				continue
			}
			content, err := os.ReadFile(path)
			maintenanceOK(t, err)
			scan(name, string(content), false)
		}
	}
}

// Risk: a differing file is replaced without a verified backup (data loss), or
// a backup is listed as a second skill.
func TestConfigureAgentsBacksUp(t *testing.T) {
	const old = "a hand-made skill\n"
	p := agentsFixture(t)
	p.place(t, p.skill("claude"), old)
	out := p.run(t, contract.CodeOK)
	backupDir := filepath.Join(p.client, "skill-backups")
	want := filepath.Join(backupDir, "claude-"+fmt.Sprintf("%x", sha256.Sum256([]byte(old)))[:12]+".md")
	if out.Skills[0].Result != "replaced" || out.Skills[0].Backup != platform.ToContractPath(want) || out.Skills[1].Backup != "" {
		t.Fatalf("claude skill = %+v, want replaced with backup %s", out.Skills[0], want)
	}
	if kept, err := os.ReadFile(want); err != nil || string(kept) != old {
		t.Fatal("the backup does not hold the replaced file's bytes")
	}
	requireOwners(t, want)
	requireOwners(t, backupDir)
	for _, skills := range []string{p.tree, filepath.Join(p.home, ".agents")} {
		if strings.HasPrefix(want, skills+string(filepath.Separator)) {
			t.Errorf("the backup is under the skills tree %s", skills)
		}
	}
	entries, err := os.ReadDir(backupDir)
	if err != nil || len(entries) != 1 || entries[0].Name() == "SKILL.md" || entries[0].IsDir() {
		t.Error("the backup directory holds something a provider could list as a skill")
	}
	if now, _ := os.ReadFile(p.skill("claude")); string(now) == old {
		t.Error("the differing skill was not replaced")
	}

	// A skill edited while the agent registers: the backup holds the bytes replaced.
	const edited = "edited during the registration\n"
	p = agentsFixture(t)
	p.serveRegistration(t, http.StatusCreated, contract.CodeOK)
	p.place(t, p.skill("claude"), old)
	writeTestFile(t, p.input("registration.secret"), "example-registration-0123456789abcdef\n", 0600)
	p.opts["registration-secret-file"], p.opts["model"] = p.input("registration.secret"), "example-model"
	p.duringRegistration = func() { writeTestFile(t, p.skill("claude"), edited, 0600) }
	out = p.run(t, contract.CodeOK)
	native, err := platform.FromContractPath(out.Skills[0].Backup)
	maintenanceOK(t, err)
	if kept, _ := os.ReadFile(native); out.Skills[0].Result != "replaced" || string(kept) != edited {
		t.Fatalf("backup of a skill edited during registration holds %q, want the edited bytes", kept)
	}

	// The skill swapped for a link to a credential while the agent registers:
	// the link is not followed, backed up or replaced, and the text says what stands.
	const credential = "example-credential-0123456789abcdef"
	p = agentsFixture(t)
	p.serveRegistration(t, http.StatusCreated, contract.CodeOK)
	p.place(t, p.skill("claude"), old)
	writeTestFile(t, p.input("registration.secret"), "example-registration-0123456789abcdef\n", 0600)
	writeTestFile(t, p.input("credential"), credential, 0600)
	linked := true
	p.duringRegistration = func() {
		maintenanceOK(t, os.Remove(p.skill("claude")))
		linked = os.Symlink(p.input("credential"), p.skill("claude")) == nil
	}
	var stdout bytes.Buffer
	exit := cli.MainWithHandlers([]string{"install", "configure", "--origin", p.opts["origin"], "--hat", p.opts["hat"], "--machine", p.opts["machine"],
		"--trust-root-file", p.opts["trust-root-file"], "--connect", p.opts["connect"], "--agents", "claude,codex", "--registration-secret-file",
		p.input("registration.secret"), "--model", "example-model"}, nil, &stdout, io.Discard, cli.Handlers{"install.configure": Configure})
	if !linked {
		t.Skip("this account cannot make a symbolic link")
	}
	if exit != contract.ExitCode(contract.CodeUnsafeLocation) || !strings.Contains(stdout.String(), `"role": "skill"`) ||
		!strings.Contains(stdout.String(), "The client config and the agent's registration are in place") ||
		!strings.Contains(stdout.String(), "a re-run is safe") || strings.Contains(stdout.String(), "nothing was written") {
		t.Errorf("a skill swapped for a link: exit %d, output:\n%s\nwant a skill refusal that says what is in place", exit, stdout.String())
	}
	if info, err := os.Lstat(p.skill("claude")); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Error("the link at the skill file was replaced")
	}
	if kept, _ := os.ReadFile(p.input("credential")); string(kept) != credential {
		t.Error("the file the link points at changed")
	}
	backups, _ := filepath.Glob(filepath.Join(p.client, "skill-backups", "*"))
	for _, backup := range backups {
		if kept, _ := os.ReadFile(backup); strings.Contains(string(kept), credential) {
			t.Errorf("the backup %s holds the linked file's bytes", filepath.Base(backup))
		}
	}

	// A file with the backup's name and other bytes is kept, and the run refuses.
	p = agentsFixture(t)
	p.place(t, p.skill("claude"), old)
	maintenanceOK(t, platform.CreateOwnerOnlyDir(p.client))
	maintenanceOK(t, platform.CreateOwnerOnlyDir(filepath.Join(p.client, "skill-backups")))
	writeTestFile(t, filepath.Join(p.client, "skill-backups", filepath.Base(want)), "an earlier file\n", 0600)
	taken := p.listing(t)
	_, err = Configure(context.Background(), p.opts, nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "skill_backup"})
	if changed := p.changed(t, taken); len(changed) != 0 {
		t.Errorf("a taken backup name changed %v", changed)
	}

	// The backup cannot be written: the run refuses before it writes anything.
	p = agentsFixture(t)
	p.place(t, p.skill("claude"), old)
	maintenanceOK(t, platform.CreateOwnerOnlyDir(p.client))
	writeTestFile(t, filepath.Join(p.client, "skill-backups"), "not a directory", 0600)
	before := p.listing(t)
	_, err = Configure(context.Background(), p.opts, nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "skill_backup"})
	if changed := p.changed(t, before); len(changed) != 0 {
		t.Errorf("a refused backup changed %v", changed)
	}
}

// Risk: a written file or a created parent is readable by others.
func TestConfigureAgentsModes(t *testing.T) {
	p := agentsFixture(t)
	maintenanceOK(t, os.Mkdir(p.tree, 0755))
	maintenanceOK(t, os.Chmod(p.tree, 0755))
	p.run(t, contract.CodeOK)
	for _, provider := range []string{"claude", "codex"} {
		file := p.skill(provider)
		requireOwners(t, file)
		requireOwners(t, filepath.Dir(file))
		requireOwners(t, filepath.Dir(filepath.Dir(file)))
	}
	requireOwners(t, filepath.Join(p.home, ".agents"))
	if runtime.GOOS == "windows" {
		return // The mode cases below are POSIX modes.
	}
	if info, err := os.Stat(p.tree); err != nil || info.Mode().Perm() != 0755 {
		t.Error("an existing directory did not keep its mode")
	}

	// The right bytes with a loose mode are repaired, not left and not backed up.
	maintenanceOK(t, os.Chmod(p.skill("codex"), 0644))
	out := p.run(t, contract.CodeOK)
	if out.Skills[0].Result != "unchanged" || out.Skills[1].Result != "repaired" || out.Skills[1].Backup != "" {
		t.Fatalf("skills = %+v, want claude unchanged and codex repaired", out.Skills)
	}
	requireOwners(t, p.skill("codex"))
	requireMissing(t, filepath.Join(p.client, "skill-backups"))
}

// Risk: a write lands outside the target directories, or through a link.
func TestConfigureAgentsWritesOnlyTargets(t *testing.T) {
	p := agentsFixture(t)
	command := filepath.Join(p.tree, "commands", "agent-bus.md")
	p.place(t, command, "a hand-made command\n")
	before := p.listing(t)
	p.run(t, contract.CodeOK)
	// With codex named, the config.toml of the selected Codex home is a target (D134).
	// A run that replaces an entry also writes client/codex-config-backups (TestCodexConfigEntry).
	want := []string{
		".agents", ".agents/skills", ".agents/skills/agent-bus", ".agents/skills/agent-bus/SKILL.md",
		"claude-tree/skills", "claude-tree/skills/agent-bus", "claude-tree/skills/agent-bus/SKILL.md",
		"client", "client/client.json", "codex-home", "codex-home/config.toml",
	}
	if changed := p.changed(t, before); !slices.Equal(changed, want) {
		t.Fatalf("new or changed paths = %v, want %v", changed, want)
	}

	refused := func(name string, arrange func(p *agentsProfile)) {
		t.Helper()
		p := agentsFixture(t)
		arrange(p)
		before := p.listing(t)
		_, err := Configure(context.Background(), p.opts, nil)
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != contract.CodeUnsafeLocation || !reflect.DeepEqual(refusal.Data, map[string]string{"role": "skill"}) {
			t.Errorf("%s: got %v, want unsafe_location for the skill", name, err)
		}
		if changed := p.changed(t, before); len(changed) != 0 {
			t.Errorf("%s: the refused run changed %v", name, changed)
		}
	}
	// A link at each level of the chain below the selected root.
	for _, level := range []string{"skills", "skills/agent-bus", "skills/agent-bus/SKILL.md"} {
		for _, provider := range []string{"claude", "codex"} {
			refused("a link at "+level+" for "+provider, func(p *agentsProfile) {
				root := filepath.Dir(filepath.Dir(filepath.Dir(p.skill(provider))))
				link := filepath.Join(root, filepath.FromSlash(level))
				target := filepath.Join(p.home, "elsewhere")
				maintenanceOK(t, os.MkdirAll(filepath.Join(target, "agent-bus"), 0700))
				if strings.HasSuffix(level, "SKILL.md") {
					target = filepath.Join(target, "SKILL.md")
					writeTestFile(t, target, "a linked file\n", 0600)
				}
				maintenanceOK(t, os.MkdirAll(filepath.Dir(link), 0700))
				if err := os.Symlink(target, link); err != nil {
					t.Skip("this account cannot make a symbolic link")
				}
			})
		}
	}
	// A destination that overlaps the trust root or a secret input.
	refused("the trust root in a skill directory", func(p *agentsProfile) {
		p.opts["trust-root-file"] = filepath.Join(filepath.Dir(p.skill("codex")), "trust-root.crt")
		p.place(t, p.opts["trust-root-file"], "example trust root")
	})
	refused("the registration secret as a skill file", func(p *agentsProfile) {
		p.opts["registration-secret-file"], p.opts["model"] = p.skill("claude"), "example-model"
		p.place(t, p.skill("claude"), "example-registration-0123456789abcdef\n")
	})
	refused("the operator bearer in a skill directory", func(p *agentsProfile) {
		p.opts["operator-bearer-file"] = filepath.Join(filepath.Dir(p.skill("claude")), "operator.bearer")
		p.place(t, p.opts["operator-bearer-file"], "example-operator-0123456789abcdef\n")
	})
	refused("both skills in one directory", func(p *agentsProfile) {
		t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(p.home, ".agents"))
	})
	refused("the client directory in a skill directory", func(p *agentsProfile) {
		t.Setenv(platform.ClientDirVariable, filepath.Join(filepath.Dir(p.skill("claude")), "client"))
	})
}

// Risk: the rc file is changed without --alias.
func TestAliasOnlyWithFlag(t *testing.T) {
	p := agentsFixture(t)
	if runtime.GOOS == "windows" {
		if out := p.run(t, contract.CodeOK); out.Alias == nil || out.Alias.State != "unavailable" || out.Alias.Line != "" {
			t.Fatalf("alias = %+v, want unavailable with no line", out.Alias)
		}
		p.opts["alias"] = "true"
		_, err := Configure(context.Background(), p.opts, nil)
		requireRefusal(t, err, contract.CodeUsageInvalid, nil)
		return
	}
	const old = "export EXAMPLE=1\n"
	maintenanceOK(t, os.WriteFile(p.rc, []byte(old), 0644))
	maintenanceOK(t, os.Chmod(p.rc, 0644))
	before := snapshot(t, p.rc)
	out := p.run(t, contract.CodeOK)
	if out.Alias == nil || out.Alias.State != "offered" || out.Alias.RC != p.rc || !strings.HasPrefix(out.Alias.Line, "alias claude=") {
		t.Fatalf("alias without the flag = %+v, want offered for %s", out.Alias, p.rc)
	}
	requireUnchanged(t, p.rc, before)

	p.opts["alias"] = "true"
	out = p.run(t, contract.CodeOK)
	block := "# >>> agent-bus claude alias >>>\n" + out.Alias.Line + "\n# <<< agent-bus claude alias <<<\n"
	if now, _ := os.ReadFile(p.rc); out.Alias.State != "applied" || string(now) != old+block {
		t.Fatalf("alias with the flag = %s, rc file %q, want applied and one block at the end", out.Alias.State, now)
	}
	if info, err := os.Stat(p.rc); err != nil || info.Mode().Perm() != 0644 {
		t.Error("the rc file did not keep its mode")
	}
	before = snapshot(t, p.rc)
	if out = p.run(t, contract.CodeUnchanged); out.Alias.State != "unchanged" {
		t.Errorf("alias on a repeat = %s, want unchanged", out.Alias.State)
	}
	requireUnchanged(t, p.rc, before)

	// An rc file edited while the agent registers is not replaced: the edit survives.
	p = agentsFixture(t)
	p.serveRegistration(t, http.StatusCreated, contract.CodeOK)
	maintenanceOK(t, os.WriteFile(p.rc, []byte(old), 0644))
	writeTestFile(t, p.input("registration.secret"), "example-registration-0123456789abcdef\n", 0600)
	p.opts["registration-secret-file"], p.opts["model"], p.opts["alias"] = p.input("registration.secret"), "example-model", "true"
	p.duringRegistration = func() { maintenanceOK(t, os.WriteFile(p.rc, []byte(old+"export EDITED=1\n"), 0644)) }
	_, err := Configure(context.Background(), p.opts, nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "rc_file"})
	if now, _ := os.ReadFile(p.rc); string(now) != old+"export EDITED=1\n" {
		t.Errorf("the rc file edited during registration is now %q", now)
	}
}

// Risk: a skill lands in the wrong tree, or a second /agent-bus entry is written (FR-002).
func TestConfigureAgents(t *testing.T) {
	p := agentsFixture(t)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	p.tree = filepath.Join(p.home, ".claude")
	out := p.run(t, contract.CodeOK)
	executable, err := cli.InvokedExecutable()
	maintenanceOK(t, err)
	if out.Executable != platform.ToContractPath(executable) || out.Tree != platform.ToContractPath(p.tree) ||
		out.Registration != "missing" || out.Command != claudeRegisterCommand {
		t.Fatalf("result = %+v, want this executable, the default Claude tree and a missing registration", out)
	}
	for i, provider := range []string{"claude", "codex"} {
		skill := out.Skills[i]
		want, err := renderSkill(provider, p.opts["hat"], p.opts["origin"], executable)
		maintenanceOK(t, err)
		if got, _ := os.ReadFile(p.skill(provider)); skill.Provider != provider || skill.File != platform.ToContractPath(p.skill(provider)) ||
			skill.Result != "created" || !bytes.Equal(got, want) {
			t.Errorf("%s skill = %+v, want the render created at %s", provider, skill, p.skill(provider))
		}
	}
	requireMissing(t, filepath.Join(p.tree, "commands"))

	// The tree variable selects the one Claude tree; one provider gives one skill and no Claude members.
	p = agentsFixture(t)
	p.opts["agents"] = "codex"
	if out := p.run(t, contract.CodeOK); out.Skills[0].Provider != "codex" || out.Tree != "" || out.Alias != nil {
		t.Errorf("codex alone = %+v, want one skill and no Claude member", out)
	}
	requireMissing(t, p.tree)
	p.opts["agents"] = "codex,claude"
	if out := p.run(t, contract.CodeOK); out.Skills[0].File != platform.ToContractPath(p.skill("claude")) || out.Skills[1].Result != "unchanged" {
		t.Errorf("both, codex named first = %+v, want claude first in the selected tree", out.Skills)
	}

	// Refused before any write.
	for name, change := range map[string]func(p *agentsProfile){
		"an unknown provider":           func(p *agentsProfile) { p.opts["agents"] = "claude,example" },
		"an empty provider":             func(p *agentsProfile) { p.opts["agents"] = "" },
		"the alias without claude":      func(p *agentsProfile) { p.opts["agents"], p.opts["alias"] = "codex", "true" },
		"the alias for another shell":   func(p *agentsProfile) { t.Setenv("SHELL", "/bin/example"); p.opts["alias"] = "true" },
		"a relative Claude tree":        func(*agentsProfile) { t.Setenv("CLAUDE_CONFIG_DIR", "relative") },
		"a relative Codex home":         func(*agentsProfile) { t.Setenv("CODEX_HOME", "example-relative") },
		"a secret file without a model": func(p *agentsProfile) { p.opts["registration-secret-file"] = p.input("secret") },
		"a model without a secret file": func(p *agentsProfile) { p.opts["model"] = "example-model" },
		"the alias without --agents":    func(p *agentsProfile) { delete(p.opts, "agents"); p.opts["alias"] = "true" },
	} {
		p := agentsFixture(t)
		change(p)
		before := p.listing(t)
		_, err := Configure(context.Background(), p.opts, nil)
		requireRefusal(t, err, contract.CodeUsageInvalid, nil)
		if changed := p.changed(t, before); len(changed) != 0 {
			t.Errorf("%s: the refused run changed %v", name, changed)
		}
	}
}

// Risk: a repeat run rewrites files (FR-003, NFR-002).
func TestConfigureAgentsRepeat(t *testing.T) {
	p := agentsFixture(t)
	p.run(t, contract.CodeOK)
	before := p.listing(t)
	out := p.run(t, contract.CodeUnchanged)
	if out.Skills[0].Result != "unchanged" || out.Skills[1].Result != "unchanged" {
		t.Errorf("skills on a repeat = %+v, want unchanged", out.Skills)
	}
	if changed := p.changed(t, before); len(changed) != 0 {
		t.Errorf("a repeat run changed %v", changed)
	}
}

// Risk: a blank machine cannot join, or a registration use is spent twice.
func TestConfigureAgentsRegisters(t *testing.T) {
	p := agentsFixture(t)
	requests := p.serveRegistration(t, http.StatusCreated, contract.CodeOK)
	if out := p.run(t, contract.CodeOK); out.Registration != "missing" || out.Command != claudeRegisterCommand || *requests != 0 {
		t.Fatalf("no credential and no file: %+v after %d requests, want missing with the command", out, *requests)
	}
	secret := p.input("registration.secret")
	writeTestFile(t, secret, "example-registration-0123456789abcdef\n", 0600)
	p.opts["registration-secret-file"], p.opts["model"] = secret, "example-model"
	if out := p.run(t, contract.CodeOK); out.Registration != "registered" || out.Command != "" || *requests != 1 {
		t.Fatalf("no credential and a file: %+v after %d requests, want registered by one request", out, *requests)
	}
	local, err := cli.DefaultLocal()
	maintenanceOK(t, err)
	if base, err := local.HasBaseCredential(); err != nil || !base {
		t.Fatal("the registration left no base credential")
	}
	// A busy bus: the refusal keeps the delay the bus gave.
	busy := agentsFixture(t)
	busy.serveRegistration(t, http.StatusServiceUnavailable, contract.CodeBusy)
	writeTestFile(t, busy.input("registration.secret"), "example-registration-0123456789abcdef\n", 0600)
	var stdout bytes.Buffer
	exit := cli.MainWithHandlers([]string{"install", "configure", "--origin", busy.opts["origin"], "--hat", busy.opts["hat"], "--machine", busy.opts["machine"],
		"--trust-root-file", busy.opts["trust-root-file"], "--connect", busy.opts["connect"], "--agents", "claude", "--registration-secret-file",
		busy.input("registration.secret"), "--model", "example-model", "--json"}, nil, &stdout, io.Discard, cli.Handlers{"install.configure": Configure})
	var reply struct {
		Code  contract.Code
		Delay int `json:"retry_after_seconds"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &reply); err != nil || exit != contract.ExitCode(contract.CodeBusy) || reply.Code != contract.CodeBusy || reply.Delay != 7 {
		t.Errorf("a busy registration = exit %d, %s with delay %d, want busy with delay 7", exit, reply.Code, reply.Delay)
	}
	agentsFixtureEnv(t, p)

	// With a credential the file is not read: it is gone, and the run succeeds.
	maintenanceOK(t, os.Remove(secret))
	if out := p.run(t, contract.CodeUnchanged); out.Registration != "present" || *requests != 1 {
		t.Errorf("a credential present: %+v after %d requests, want present and no request", out, *requests)
	}
}

// Risk: on a profile whose rc file and work-tree skills folder are links, the
// installer replaces a link, writes through one, or registers the agent on a
// run that then refuses.
func TestConfigureAgentsLinkedLayout(t *testing.T) {
	const rcText = "export EXAMPLE=1\n"
	layout := func() (p *agentsProfile, rcLink, rcTarget string, requests *int) {
		p = agentsFixture(t)
		t.Setenv("CLAUDE_CONFIG_DIR", "")
		t.Setenv("ZDOTDIR", "")
		p.tree = filepath.Join(p.home, ".claude")
		rcLink, rcTarget = filepath.Join(p.home, ".zshrc"), filepath.Join(p.home, "dotfiles", "core", "zshrc")
		p.place(t, rcTarget, rcText)
		maintenanceOK(t, os.MkdirAll(filepath.Join(p.tree, "skills"), 0700))
		maintenanceOK(t, os.Mkdir(filepath.Join(p.home, ".claude-work"), 0700))
		if os.Symlink(rcTarget, rcLink) != nil || os.Symlink(filepath.Join(p.tree, "skills"), filepath.Join(p.home, ".claude-work", "skills")) != nil {
			t.Skip("this account cannot make a symbolic link")
		}
		requests = p.serveRegistration(t, http.StatusCreated, contract.CodeOK)
		writeTestFile(t, p.input("registration.secret"), "example-registration-0123456789abcdef\n", 0600)
		p.opts["registration-secret-file"], p.opts["model"] = p.input("registration.secret"), "example-model"
		return p, rcLink, rcTarget, requests
	}
	rcKept := func(name, rcLink, rcTarget string) {
		t.Helper()
		info, err := os.Lstat(rcLink)
		linked, _ := os.ReadFile(rcLink)
		target, _ := os.ReadFile(rcTarget)
		if err != nil || info.Mode()&os.ModeSymlink == 0 || string(linked) != rcText || string(target) != rcText {
			t.Errorf("%s: the rc link or its target changed", name)
		}
	}

	// The default install writes nothing under a linked path, and succeeds.
	// Windows has no rc file, so the alias is unavailable there (TestAliasOnlyWithFlag).
	wantAlias := "offered"
	if runtime.GOOS == "windows" {
		wantAlias = "unavailable"
	}
	p, rcLink, rcTarget, requests := layout()
	if out := p.run(t, contract.CodeOK); out.Registration != "registered" || out.Alias == nil || out.Alias.State != wantAlias || out.Skills[0].Result != "created" {
		t.Fatalf("default install = %+v (alias %+v), want registered, both skills created and the alias %s", out, out.Alias, wantAlias)
	}
	rcKept("default install", rcLink, rcTarget)

	// --alias with a linked rc file refuses before anything is written or registered.
	// On Windows --alias is refused as usage (TestAliasOnlyWithFlag), so there is no rc case.
	if runtime.GOOS != "windows" {
		p, rcLink, rcTarget, requests = layout()
		p.opts["alias"] = "true"
		before := p.listing(t)
		_, err := Configure(context.Background(), p.opts, nil)
		requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "rc_file"})
		if changed := p.changed(t, before); len(changed) != 0 || *requests != 0 {
			t.Errorf("--alias with a linked rc file changed %v after %d registration requests", changed, *requests)
		}
		rcKept("--alias", rcLink, rcTarget)
	}

	// The work tree, whose skills folder is a link: refused whole, before registration.
	p, rcLink, rcTarget, requests = layout()
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(p.home, ".claude-work"))
	before := p.listing(t)
	_, err := Configure(context.Background(), p.opts, nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "skill"})
	if changed := p.changed(t, before); len(changed) != 0 || *requests != 0 {
		t.Errorf("a linked skills folder changed %v after %d registration requests", changed, *requests)
	}
	rcKept("a linked skills folder", rcLink, rcTarget)
}
