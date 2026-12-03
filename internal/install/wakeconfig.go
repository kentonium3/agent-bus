package install

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type wakeConfig struct {
	Servers struct {
		AgentBus struct {
			Command string              `json:"command"`
			Args    [3]string           `json:"args"`
			Env     map[string]struct{} `json:"env"`
		} `json:"agent-bus"`
	} `json:"mcpServers"`
}

var (
	conversationShape = pattern(`^[A-Za-z0-9._:-]{1,128}$`)
	wakeShape         = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
		required("mcpServers", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			required("agent-bus", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
				required("command", nativePathShape),
				required("args", &contract.Shape{Kind: contract.Array, Items: conversationShape, HasMinLen: true, MinLen: 3, HasMaxLen: true, MaxLen: 3}),
				required("env", &contract.Shape{Kind: contract.ObjectKind}),
			}}),
		}}),
	}}
)

type wakePublication struct {
	ref     string
	content []byte
	fresh   bool
}

var linkWakeConfig = os.Link

func prepareWake(path string) (wakePublication, error) {
	var cfg wakeConfig
	var publication wakePublication
	conflict := contract.Refuse(contract.CodeStateConflict)
	entry := &cfg.Servers.AgentBus
	raw, err := readOwnerFile(path)
	switch {
	case err == nil:
		if decodeMachine(raw, wakeShape, &cfg) != nil || entry.Args[0] != "attach" || entry.Args[1] != "--conversation" {
			return publication, conflict
		}
	case errors.Is(err, os.ErrNotExist):
		// A missing parent is created owner-only at publication.
		if parent, statErr := os.Stat(filepath.Dir(path)); statErr == nil && !parent.IsDir() ||
			statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
			return publication, conflict
		}
		ref, err := newConversationRef()
		if err != nil {
			return publication, err
		}
		entry.Args = [3]string{"attach", "--conversation", ref}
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
	if entry.Command == executable {
		return publication, nil
	}
	entry.Command = executable
	data, err := json.Marshal(cfg)
	if err != nil {
		return publication, err
	}
	if _, refusal := contract.Decode(data, wakeShape); refusal != nil {
		return publication, conflict
	}
	publication.content = append(data, '\n')
	return publication, nil
}

func newConversationRef() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	// Hexadecimal UUIDs cannot contain the reserved infix "example".
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:]), nil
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
	if !p.fresh {
		return platform.WriteAtomic(path, p.content, 0600)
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
