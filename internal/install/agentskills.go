package install

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// registerCommand is the hand-back for a profile with no agent. One profile
// has one agent; its provider label is the first one named, in the printed
// command as in the registration the run makes itself.
func (p *agentsPlan) registerCommand() (provider, command string) {
	provider = map[string]string{"claude": "claude_code", "codex": "codex"}[p.providers[0]]
	return provider, "agent-bus identity register --registration-secret-file <FILE> --provider " + provider + " --model <MODEL>"
}

// agentsPlan is what install configure --agents will do, settled by checks
// that write nothing: the skills, the alias and the registration inputs.
type agentsPlan struct {
	providers                     []string // claude, then codex
	home, tree, executable        string
	secretFile, model, backupsDir string
	skills                        []*skillFile
	alias                         claudeAlias
	codexHome                     string      // with codex: the Codex home whose config.toml gets the server entry (D134)
	codex                         *codexEntry // settled by check
}

// skillFile is one provider's SKILL.md: its directory, the rendered bytes and
// what the run does to the file that is there.
type skillFile struct {
	provider, dir, result, backup string
	content, old                  []byte
}

func (s *skillFile) path() string { return filepath.Join(s.dir, "SKILL.md") }

// requestAgents reads the --agents options. It returns nil without --agents,
// and then the command is exactly what it was before these options.
func requestAgents(options map[string]string) (*agentsPlan, error) {
	usage := contract.Refuse(contract.CodeUsageInvalid)
	list, named := options["agents"]
	_, alias := options["alias"]
	secret, model := options["registration-secret-file"], options["model"]
	if (secret == "") != (model == "") || hasEmptyOption(options, "registration-secret-file") || hasEmptyOption(options, "model") ||
		!named && (alias || secret != "") {
		return nil, usage
	}
	if !named {
		return nil, nil
	}
	p := &agentsPlan{secretFile: secret, model: model}
	var claude, codex bool
	for _, name := range strings.Split(list, ",") {
		switch name {
		case "claude":
			claude = true
		case "codex":
			codex = true
		default:
			return nil, usage
		}
	}
	var err error
	if p.home, err = platform.ClientHome(); err != nil {
		return nil, unsafeLocation("config")
	}
	if p.executable, err = cli.InvokedExecutable(); err != nil {
		return nil, err
	}
	if claude {
		p.providers = append(p.providers, "claude")
		if p.tree = os.Getenv("CLAUDE_CONFIG_DIR"); p.tree == "" {
			p.tree = filepath.Join(p.home, ".claude")
		} else if !filepath.IsAbs(p.tree) {
			return nil, usage
		}
		if p.alias, err = planAlias(p.executable, p.home, alias); err != nil {
			return nil, err
		}
	} else if alias {
		return nil, usage
	}
	if codex {
		p.providers = append(p.providers, "codex")
		if p.codexHome = codexHome(p.home); !filepath.IsAbs(p.codexHome) {
			return nil, usage
		}
	}
	return p, nil
}

// check renders each skill and checks its destination: containment, overlap
// with the inputs and the client directories, and the file already there.
// Then it backs up the files the run will replace.
func (p *agentsPlan) check(cfg cli.Config, local *cli.Local, inputs ...string) error {
	client := local.ProtectedPaths()[:2] // the client config and state directories
	p.backupsDir = filepath.Join(client[1], "skill-backups")
	protected := append(append(inputs, p.secretFile), client...)
	for _, provider := range p.providers {
		content, err := renderSkill(provider, cfg.Hat, cfg.Origin, p.executable)
		if err != nil {
			return err
		}
		root := p.tree
		if provider == "codex" {
			root = filepath.Join(p.home, ".agents")
		}
		skill, err := planSkill(provider, root, content, protected)
		if err != nil {
			return err
		}
		p.skills = append(p.skills, skill)
		protected = append(protected, skill.dir)
	}
	if p.codexHome != "" {
		var err error
		if p.codex, err = planCodexEntry(p.codexHome, p.executable, codexEnv()); err != nil {
			return err
		}
	}
	if err := p.backUp(); err != nil || p.codex == nil {
		return err
	}
	return p.codex.backUp(filepath.Join(client[1], "codex-config-backups"))
}

func planSkill(provider, root string, content []byte, protected []string) (*skillFile, error) {
	s := &skillFile{provider: provider, dir: filepath.Join(root, "skills", "agent-bus"), content: content, result: "created"}
	for _, other := range protected {
		if other == "" {
			continue
		}
		if other, err := filepath.Abs(other); err != nil || overlaps(s.dir, other) {
			return nil, unsafeLocation("skill")
		}
	}
	// Every component below the root is a real directory and the file a real
	// file. os.Lstat reports a link, a junction or another reparse point as
	// neither, so nothing is read or written through one.
	for _, path := range []string{filepath.Dir(s.dir), s.dir, s.path()} {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return s, nil
		}
		if err != nil || info.IsDir() == (path == s.path()) || !info.IsDir() && !info.Mode().IsRegular() {
			return nil, unsafeLocation("skill")
		}
	}
	old, err := os.ReadFile(s.path())
	switch {
	case err != nil:
		return nil, unsafeLocation("skill")
	case !bytes.Equal(old, content):
		s.old, s.result = old, "replaced"
	case platform.CheckOwnerOnly(s.path()) != nil:
		s.result = "repaired"
	default:
		s.result = "unchanged"
	}
	return s, nil
}

// lateSkillRefusal refuses a skill after the client config and the
// registration are written. Its command, the run to repeat, is what tells the
// text output that this is not the refusal of the checks.
func lateSkillRefusal() *contract.Refusal {
	return unsafeLocation("skill").WithCommand("agent-bus install configure --origin <URL> --hat <HAT> --machine <MACHINE> --trust-root-file <FILE> --agents <LIST>")
}

// overlaps reports whether one path is the other or lies inside it.
func overlaps(a, b string) bool {
	inside := func(path, dir string) bool {
		rel, err := filepath.Rel(dir, path)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	return inside(a, b) || inside(b, a)
}

// backUp stores each file the run will replace under the client state
// directory, named by its content, and reads it back. It runs before the
// first write of the run, so a refusal here leaves everything as it was.
func (p *agentsPlan) backUp() error {
	for _, s := range p.skills {
		if err := p.backUpSkill(s); err != nil {
			return err
		}
	}
	return nil
}

// backUpSkill keeps s.old. The name comes from the content, so a file already
// there with the same bytes is the backup; one with other bytes is never replaced.
func (p *agentsPlan) backUpSkill(s *skillFile) error {
	if s.result != "replaced" {
		return nil
	}
	path := filepath.Join(p.backupsDir, s.provider+"-"+fmt.Sprintf("%x", sha256.Sum256(s.old))[:12]+".md")
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		if err = makeParents(p.backupsDir); err == nil {
			err = platform.WriteAtomic(path, s.old, 0600)
		}
		if err != nil {
			return unsafeLocation("skill_backup")
		}
	}
	if kept, err := platform.ReadOwnerFile(path); err != nil || !bytes.Equal(kept, s.old) {
		return unsafeLocation("skill_backup")
	}
	s.backup = path
	return nil
}

// apply runs after the client config is written: the registration, then the
// skills, then the alias. It returns the response data and whether anything changed.
func (p *agentsPlan) apply(ctx context.Context, local *cli.Local, base map[string]string) (map[string]any, bool, error) {
	data := map[string]any{"executable": platform.ToContractPath(p.executable), "registration": "present"}
	for name, value := range base {
		data[name] = value
	}
	changed := false
	provider, command := p.registerCommand()
	if registered, err := local.HasBaseCredential(); err != nil {
		return nil, false, err
	} else if !registered && p.secretFile == "" {
		data["registration"], data["registration_command"] = "missing", command
	} else if !registered {
		if err := cli.RegisterAgent(ctx, p.secretFile, provider, p.model); err != nil {
			return nil, false, err
		}
		data["registration"], changed = "registered", true
	}
	skills := make([]map[string]string, len(p.skills))
	for i, s := range p.skills {
		// The registration ran since the file was compared, so the entry is
		// looked at again. A link or other non-regular entry, or a file that
		// cannot be read, is refused and left alone. A file edited in that
		// time is backed up as it is now, before it is replaced.
		if s.result != "unchanged" {
			var now []byte
			info, err := os.Lstat(s.path())
			if err == nil && info.Mode().IsRegular() {
				now, err = os.ReadFile(s.path())
			} else if err == nil {
				err = os.ErrInvalid
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, false, lateSkillRefusal()
			}
			if err == nil && !bytes.Equal(now, s.content) && !bytes.Equal(now, s.old) {
				s.old, s.result = now, "replaced"
				if err := p.backUpSkill(s); err != nil {
					return nil, false, err
				}
			}
		}
		skills[i] = map[string]string{"provider": s.provider, "file": platform.ToContractPath(s.path()), "result": s.result}
		if s.backup != "" {
			skills[i]["backup"] = platform.ToContractPath(s.backup)
		}
		if s.result == "unchanged" {
			continue
		}
		err := makeParents(s.dir)
		if err == nil {
			err = platform.WriteAtomic(s.path(), s.content, 0600)
		}
		if err != nil {
			return nil, false, lateSkillRefusal()
		}
		changed = true
	}
	data["skills"] = skills
	if p.tree != "" {
		alias, err := p.alias.apply()
		if err != nil {
			return nil, false, err
		}
		data["claude_config_dir"], data["alias"] = platform.ToContractPath(p.tree), alias
		changed = changed || p.alias.state == "applied"
	}
	if p.codex != nil { // the last step: the Codex server entry, then its readback
		entry, wrote, err := p.codex.apply(ctx)
		if err != nil {
			return nil, false, err
		}
		data["codex_config"], changed = entry, changed || wrote
	}
	return data, changed, nil
}
