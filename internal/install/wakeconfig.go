package install

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type wakeConfig struct {
	Servers struct {
		AgentBus struct {
			Command string              `json:"command"`
			Args    []string            `json:"args"`
			Env     map[string]struct{} `json:"env"`
		} `json:"agent-bus"`
	} `json:"mcpServers"`
	// Workspace is the directory launch print last used for this conversation (D101).
	Workspace string `json:"workspace,omitempty"`
}

var (
	conversationShape = contract.PatternedString(`^[A-Za-z0-9._:-]{1,128}$`)
	wakeShape         = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
		contract.RequiredMember("mcpServers", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			contract.RequiredMember("agent-bus", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
				contract.RequiredMember("command", nativePathShape),
				contract.RequiredMember("args", &contract.Shape{Kind: contract.Array, Items: conversationShape, HasMinLen: true, MinLen: 3, HasMaxLen: true, MaxLen: 5}),
				contract.RequiredMember("env", &contract.Shape{Kind: contract.ObjectKind}),
			}}),
		}}),
		{Name: "workspace", Shape: nativePathShape},
	}}
)

type wakePublication struct {
	ref     string
	content []byte
	fresh   bool
	cfg     wakeConfig
}

var linkWakeConfig = os.Link

func prepareWake(path string) (wakePublication, error) {
	if err := checkWakeParent(path); err != nil {
		return wakePublication{}, err
	}
	var cfg wakeConfig
	var publication wakePublication
	conflict := contract.Refuse(contract.CodeStateConflict)
	entry := &cfg.Servers.AgentBus
	raw, err := platform.ReadOwnerFile(path)
	switch {
	case err == nil:
		if decodeMachine(raw, wakeShape, &cfg) != nil || len(entry.Args) != 3 || entry.Args[0] != "attach" || entry.Args[1] != "--conversation" {
			return publication, conflict
		}
	case errors.Is(err, os.ErrPermission), errors.Is(err, syscall.ELOOP):
		return publication, unsafeWake(path)
	case errors.Is(err, os.ErrNotExist):
		// A missing parent is created owner-only at publication.
		if parent, statErr := os.Stat(filepath.Dir(path)); statErr == nil && !parent.IsDir() ||
			statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
			return publication, conflict
		}
		entry.Args = []string{"attach", "--conversation", contract.NewConversationRef()}
		entry.Env = map[string]struct{}{}
		publication.fresh = true
	default:
		return publication, conflict
	}

	publication.ref = entry.Args[2]
	executable, err := os.Executable()
	if err != nil {
		return publication, err
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return publication, err
	}
	publication.cfg = cfg
	if entry.Command == executable {
		return publication, nil
	}
	publication.cfg.Servers.AgentBus.Command = executable
	return publication, publication.encode()
}

// publishSeatWake writes the seat-owned wake file for the conversation seat add
// recorded. A file that names another conversation is never replaced.
func publishSeatWake(path, conversation string) error {
	p, err := prepareWake(path)
	if err != nil {
		return err
	}
	if p.fresh {
		p.ref, p.cfg.Servers.AgentBus.Args[2] = conversation, conversation
		if err := p.encode(); err != nil {
			return err
		}
	}
	if p.ref != conversation {
		return contract.Refuse(contract.CodeStateConflict)
	}
	if p.content == nil {
		return nil
	}
	return p.publish(path)
}

// recordWorkspace stores an explicitly chosen workspace in the wake file (D101).
// An empty workspace records nothing.
func (p *wakePublication) recordWorkspace(workspace string) error {
	if workspace == "" || p.cfg.Workspace == workspace {
		return nil
	}
	p.cfg.Workspace = workspace
	return p.encode()
}

func (p *wakePublication) encode() error {
	data, err := json.Marshal(p.cfg)
	if err != nil {
		return err
	}
	if _, refusal := contract.Decode(data, wakeShape); refusal != nil {
		return contract.Refuse(contract.CodeStateConflict)
	}
	p.content = append(data, '\n')
	return nil
}

func unsafeWake(path string) *contract.Refusal {
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{
		"role": "wake_config", "path": platform.ToContractPath(path),
	})
}

func checkWakeParent(path string) error {
	if runtime.GOOS == "windows" {
		parent := filepath.Dir(path)
		if err := platform.CheckOwnerOnly(parent); err != nil && !errors.Is(err, os.ErrNotExist) {
			return unsafeWake(parent)
		}
	}
	return nil
}

// makeParents creates the missing directories above a wake file owner-only.
// Existing directories keep their mode.
func makeParents(dir string) error {
	if _, err := os.Stat(dir); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := makeParents(filepath.Dir(dir)); err != nil {
		return err
	}
	if err := platform.CreateOwnerOnlyDir(dir); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}

func (p wakePublication) publish(path string) error {
	if err := makeParents(filepath.Dir(path)); err != nil {
		return err
	}
	if err := checkWakeParent(path); err != nil {
		return err
	}
	if !p.fresh {
		err := platform.WriteAtomicStrict(path, p.content, 0600)
		// ERROR_SHARING_VIOLATION is 32 on Windows; keep this shared file portable.
		if runtime.GOOS == "windows" && (errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.Errno(32))) {
			refusal := contract.Refuse(contract.CodeBusy)
			refusal.RetryAfter = 1
			return refusal
		}
		return err
	}
	// Publish the first reference without replacing one installed concurrently.
	dir := filepath.Join(filepath.Dir(path), ".wake-"+rand.Text())
	if err := platform.CreateOwnerOnlyDir(dir); err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	staged := filepath.Join(dir, "config")
	if err := platform.WriteAtomic(staged, p.content, 0600); err != nil {
		return err
	}
	err := linkWakeConfig(staged, path)
	if errors.Is(err, os.ErrExist) {
		return contract.Refuse(contract.CodeStateConflict)
	}
	return err
}
